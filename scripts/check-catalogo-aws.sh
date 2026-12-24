#!/usr/bin/env bash
set -euo pipefail
# [CHECK] Cada orden «aws …» del catálogo contra los modelos del AWS CLI
# instalado, sin red. Si no encuentra los modelos se salta y lo dice;
# NUBEIRO_EXIGE_AWS=1 convierte esa ausencia en fallo.
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
# GUARD -> Se mira el catálogo de serie, no el de quien lo lanza.
vacio="$(mktemp -d)"
trap 'rm -rf "$vacio"' EXIT
codigo=0
salida="$(XDG_CONFIG_HOME="$vacio" XDG_STATE_HOME="$vacio" XDG_DATA_HOME="$vacio" bun scripts/catalogo-aws.ts 2>&1)" || codigo=$?
case "$codigo" in
  0) echo "[ok]   catálogo contra AWS CLI · $salida" ;;
  3)
    if [[ "${NUBEIRO_EXIGE_AWS:-0}" == 1 ]]; then echo 'FALLA: no se encuentran los modelos de AWS CLI' >&2; exit 1; fi
    echo '[--]   sin los modelos de AWS CLI: el catálogo queda sin mirar contra él' ;;
  *) printf '%s\n' "$salida" >&2; echo 'FALLA: el catálogo no casa con el AWS CLI instalado' >&2; exit 1 ;;
esac
