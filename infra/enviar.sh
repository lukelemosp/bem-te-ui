#!/usr/bin/env bash
# Envia as duas versões do site ao bucket. Uso: bash infra/enviar.sh nome-do-bucket
set -euo pipefail
BUCKET="${1:?informe o bucket}"
cd "$(dirname "$0")"
export AWS_REGION="${REGIAO:-us-east-2}"
test -f em-breve/index.html && test -f em-breve/entrar/index.html && test -f ../web/dist/index.html
# As duas versões têm endereços iguais, então o navegador precisa sempre conferir se mudou.
aws s3 sync em-breve "s3://$BUCKET/em-breve" --delete --no-progress --cache-control no-cache
# Em assets, o nome muda junto com o conteúdo. Vai primeiro para as páginas novas não ficarem sem estilo.
aws s3 sync ../web/dist/assets "s3://$BUCKET/site/assets" --no-progress --cache-control "public, max-age=31536000, immutable"
aws s3 sync ../web/dist "s3://$BUCKET/site" --exclude "assets/*" --no-progress --cache-control no-cache
aws s3 sync ../web/dist "s3://$BUCKET/site" --delete --no-progress --size-only
