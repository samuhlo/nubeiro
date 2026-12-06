#!/usr/bin/env bash
set -euo pipefail
# [CHECK] Cada orden «aws …» del catálogo contra los modelos del AWS CLI
# instalado, sin red. La prueba se salta sola si no encuentra los modelos;
# NUBEIRO_EXIGE_AWS=1 convierte esa ausencia en fallo.
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
salida="$(go test -tags aws -v ./catalogo 2>&1)" || { printf '%s\n' "$salida" >&2; echo 'FALLA: el catálogo no casa con el AWS CLI instalado' >&2; exit 1; }
if [[ "$salida" == *'--- SKIP'* ]]; then
  if [[ "${NUBEIRO_EXIGE_AWS:-0}" == 1 ]]; then echo 'FALLA: no se encuentran los modelos de AWS CLI' >&2; exit 1; fi
  echo '[--]   sin los modelos de AWS CLI: el catálogo queda sin mirar contra él'
else
  echo '[ok]   catálogo contra AWS CLI'
fi
