#!/usr/bin/env bash
# Cria uma senha nova para a área restrita e encerra as sessões abertas.
# A senha aparece só neste terminal, uma vez. Guarde-a no gerenciador de senhas.
# Uso: bash infra/acesso.sh [usuario]
set -euo pipefail
[ -t 1 ] || { echo "Rode direto no seu terminal: a senha não pode ir para arquivo, log ou conversa." >&2; exit 1; }
USUARIO="${1:-ninho}"
[[ "$USUARIO" =~ ^[A-Za-z0-9._-]{1,40}$ ]] || { echo "Use só letras sem acento, números, ponto, hífen e sublinhado no usuário." >&2; exit 1; }
cd "$(dirname "$0")"
SENHA="$(openssl rand -base64 24 | tr '+/' '-_')"
HASH="$(printf '%s' "$USUARIO:$SENHA" | openssl base64 -A | openssl dgst -sha256 -r | cut -c1-64)"
# Os outros parâmetros da pilha mantêm o valor atual.
aws cloudformation deploy --region "${REGIAO:-us-east-2}" --stack-name bem-te-ui-site --template-file site.yml \
  --tags projeto=bem-te-ui --parameter-overrides "AcessoHash=$HASH" "AcessoChave=$(openssl rand -hex 32)"
printf '\nUsuário: %s\nSenha:   %s\n\n' "$USUARIO" "$SENHA"
