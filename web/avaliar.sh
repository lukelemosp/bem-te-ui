#!/usr/bin/env bash
# Avalia todas as páginas de web/dist com o Bem-te-UI. Falha se alguma categoria medida ficar abaixo de 100.
set -euo pipefail
cd "$(dirname "$0")"
OFICINA="$(mktemp -d)"
(cd ../api && go build -o "$OFICINA/bemteui.exe" ./cmd/bemteui)
node node_modules/vite/bin/vite.js preview --port 4180 --strictPort >"$OFICINA/servidor.log" 2>&1 &
trap 'kill %1 2>/dev/null; rm -rf "$OFICINA"' EXIT
curl -fsS --retry 15 --retry-delay 1 --retry-connrefused -o /dev/null http://localhost:4180/ 2>/dev/null || { cat "$OFICINA/servidor.log"; exit 1; }

avaliar() { # página, como dist/sobre/index.html
  local caminho="${1#dist/}"; caminho="${caminho%index.html}"
  local pasta="$OFICINA/r/${caminho:-inicio}"
  mkdir -p "$pasta"
  "$OFICINA/bemteui.exe" -rede-local -formatos json -saida "$pasta" "http://localhost:4180/$caminho" >"$pasta.log" 2>&1 || { cat "$pasta.log"; return 1; }
  node conferir.mjs "$caminho" "$pasta"
}
export -f avaliar; export OFICINA
# Três por vez, para não disputar memória entre os navegadores.
# As partes do relatório ficam depois do "#", na mesma página.
{ find dist -name index.html | sort; printf 'dist/relatorio/#%s\n' testes TST-01 A11Y-color-contrast explica-ergonomia; } | xargs -P 3 -I{} bash -c 'avaliar "$1"' _ {}
