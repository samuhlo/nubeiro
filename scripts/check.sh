#!/usr/bin/env bash
set -euo pipefail
# [CHECK] Todo lo que se comprueba sin red ni nube: versión, tipos, pruebas,
# el catálogo contra AWS CLI y los guiones de bash. Van aparte la instalación
# de punta a punta (installer-e2e.sh) y la paridad con Go (paridad.sh).
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
paso() { printf '// %s\n' "$1"; }
falla() { printf 'FALLA: %s\n' "$1" >&2; exit 1; }

paso 'versión'
version="$(cat VERSION)"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || falla "VERSION no es una versión: $version"
grep -q "^bootstrap_tag=\"v$version\"$" install.sh || falla "install.sh no fija la versión de VERSION ($version)"

paso 'dependencias'
bun="$(sed -n 's/.*"packageManager": "bun@\([^"]*\)".*/\1/p' package.json)"
[[ "$(bun --version)" == "$bun" ]] || falla "hace falta Bun $bun y hay $(bun --version)"
bun install --frozen-lockfile >/dev/null

paso 'tipos'
bun check

paso 'pruebas'
bun test ./tests/*.test.ts

paso 'catálogo contra el AWS CLI instalado'
scripts/check-catalogo-aws.sh

paso 'guiones'
for guion in install.sh scripts/*.sh; do bash -n "$guion"; done
python3 -m py_compile tests/servidor-entregas.py
rm -rf tests/__pycache__
if command -v shellcheck >/dev/null; then
  shellcheck install.sh scripts/*.sh
else
  echo '[--]   sin shellcheck: los guiones solo pasan bash -n'
fi

echo '[ok]   comprobaciones'
