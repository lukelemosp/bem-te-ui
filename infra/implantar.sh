#!/usr/bin/env bash
# Cria ou atualiza a infraestrutura e publica as duas versões do site:
# infra/em-breve, para todos, e web/dist, só para quem entra na área restrita (ver acesso.sh).
# Uso: DOMINIO=exemplo.com ZONA_ID=Z123 bash infra/implantar.sh
# Para levar outro endereço ao principal: DOMINIO_REDIRECIONADO=... ZONA_REDIRECIONADA_ID=...
# Usa as credenciais e o perfil já configurados na AWS CLI.
set -euo pipefail
: "${DOMINIO:?informe DOMINIO}" "${ZONA_ID:?informe ZONA_ID}"
REGIAO="${REGIAO:-us-east-2}"
cd "$(dirname "$0")"
(cd ../web && npm ci --no-fund --no-audit && npm run build)

DOMINIOS=("Dominio=$DOMINIO" "ZonaId=$ZONA_ID"
  "DominioRedirecionado=${DOMINIO_REDIRECIONADO:-}" "ZonaRedirecionadaId=${ZONA_REDIRECIONADA_ID:-}")

implantar() { # região, pilha, modelo, parâmetros...
  local regiao="$1" pilha="$2" modelo="$3"; shift 3
  aws cloudformation deploy --region "$regiao" --stack-name "$pilha" --template-file "$modelo" \
    --no-fail-on-empty-changeset --tags projeto=bem-te-ui ${1:+--parameter-overrides "$@"}
}
saida() { # região, pilha, chave
  aws cloudformation describe-stacks --region "$1" --stack-name "$2" \
    --query "Stacks[0].Outputs[?OutputKey=='$3'].OutputValue" --output text | tr -d '\r'
}

# Uma pilha de certificado por conjunto de domínios: o antigo só pode ser apagado depois de sair de uso.
CERTIFICADO="bem-te-ui-certificado-${DOMINIO//./-}"
implantar us-east-1 "$CERTIFICADO" certificado.yml "${DOMINIOS[@]}"
implantar us-east-1 bem-te-ui-firewall firewall.yml
CERTIFICADO_ARN="$(saida us-east-1 "$CERTIFICADO" CertificadoArn)"
FIREWALL_ARN="$(saida us-east-1 bem-te-ui-firewall FirewallArn)"
# Em uma pilha que já existe, os arquivos vão antes da função que os procura.
BUCKET="$(saida "$REGIAO" bem-te-ui-site BucketNome 2>/dev/null || true)"
if [ -n "$BUCKET" ]; then bash enviar.sh "$BUCKET"; fi
implantar "$REGIAO" bem-te-ui-site site.yml "Dominio=$DOMINIO" "ZonaId=$ZONA_ID" \
  "CertificadoArn=$CERTIFICADO_ARN" "FirewallArn=$FIREWALL_ARN"
if [ -n "${DOMINIO_REDIRECIONADO:-}" ]; then
  implantar "$REGIAO" bem-te-ui-redirecionamento redirecionamento.yml "Dominio=$DOMINIO" \
    "DominioRedirecionado=$DOMINIO_REDIRECIONADO" "ZonaRedirecionadaId=${ZONA_REDIRECIONADA_ID:?informe ZONA_REDIRECIONADA_ID}" \
    "CertificadoArn=$CERTIFICADO_ARN" "FuncaoArn=$(saida "$REGIAO" bem-te-ui-site FuncaoArn)"
fi

# Plano Free do CloudFront: sem cobrança de excedente. O CloudFormation não assina planos.
CONTA="$(aws sts get-caller-identity --query Account --output text | tr -d '\r')"
DISTRIBUICAO="$(saida "$REGIAO" bem-te-ui-site DistribuicaoId)"
DISTRIBUICAO_ARN="arn:aws:cloudfront::$CONTA:distribution/$DISTRIBUICAO"
if ! aws pricing-plan-manager list-subscriptions --region us-east-1 --output text | grep -q "$DISTRIBUICAO_ARN"; then
  aws pricing-plan-manager create-subscription --region us-east-1 --plan-family CloudFront --plan-tier FREE \
    --resource-arns "$DISTRIBUICAO_ARN" "$FIREWALL_ARN" --output json
fi

if [ -z "$BUCKET" ]; then bash enviar.sh "$(saida "$REGIAO" bem-te-ui-site BucketNome)"; fi
# MSYS_NO_PATHCONV evita que o Git Bash do Windows troque /* por um caminho local.
MSYS_NO_PATHCONV=1 aws cloudfront create-invalidation --distribution-id "$DISTRIBUICAO" \
  --paths '/*' --query Invalidation.Status --output text
echo "Pronto: $(saida "$REGIAO" bem-te-ui-site Url)"
