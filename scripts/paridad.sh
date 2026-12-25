#!/usr/bin/env bash
set -euo pipefail
# [CHECK] El ejecutable en TypeScript contra la última alpha en Go, en hogares
# desechables. La referencia se construye desde su commit, nunca desde la rama.
# Pide Go, tmux y python3. No va en check.sh: dura unos 20 minutos.
#
#   scripts/paridad.sh                                    todo
#   scripts/paridad.sh tests/paridad/correr.test.ts -t x  lo que se pase a «bun test»
#   PARIDAD=<carpeta> scripts/paridad.sh …                reutiliza la referencia ya construida
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
referencia=fa9e99e9748800115c1bf7ef07b17f88e869bcdb # v0.1.0-alpha.9
for programa in bun tmux python3; do
  command -v "$programa" >/dev/null || { echo "falta $programa" >&2; exit 69; }
done
if [[ -z "${PARIDAD:-}" ]]; then
  PARIDAD="$(mktemp -d)"
  trap 'rm -rf "$PARIDAD"' EXIT
fi
export PARIDAD
if [[ ! -x "$PARIDAD/go9" ]]; then
  command -v go >/dev/null || { echo 'falta go para construir la referencia' >&2; exit 69; }
  mkdir -p "$PARIDAD/base"
  git archive "$referencia" | tar -xf - -C "$PARIDAD/base"
  (cd "$PARIDAD/base" && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags '-s -w -X main.inyectada=0.1.0-alpha.9' -o "$PARIDAD/go9" ./cmd/nubeiro)
fi
bun install --frozen-lockfile >/dev/null
# MOTIVO -> El catálogo sigue creciendo y Go no conoce sus claves nuevas: se compara el
# programa de ahora con el catálogo de la última versión que dio lo mismo, y con los
# esquemas de entonces.
catalogo=0817fba1d4db397ba9df4214eaf8457f43edf1d7 # v0.1.1-alpha.1
rm -rf "$PARIDAD/ts"
mkdir -p "$PARIDAD/ts"
cp -r src skills docs package.json tsconfig.json VERSION LICENCIAS.txt "$PARIDAD/ts"
git archive "$catalogo" catalogo | tar -xf - -C "$PARIDAD/ts"
for antes in tests/paridad/antes/*.ts; do
  sed "s#'../../../src/#'./#" "$antes" >"$PARIDAD/ts/src/${antes##*/}"
done
ln -s "$repo/node_modules" "$PARIDAD/ts/node_modules"
(cd "$PARIDAD/ts" && bun compile src/nubeiro.ts --outfile "$PARIDAD/nubeiro-ts")
if (($# == 0)); then set -- tests/paridad; fi
# MOTIVO -> Los 5 s que da Bun por defecto no llegan en una máquina de CI cargada.
bun test --timeout 60000 "$@"
