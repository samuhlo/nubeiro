#!/usr/bin/env bash
set -euo pipefail
# [BUILD] Une lo que build-release.sh dejó en cada plataforma y comprueba que no
# falta ninguna: sin las dos no hay candidata, y sin candidata no se publica.
#
#   juntar-release.sh <versión> <salida> <carpeta de una plataforma>...
version="${1:?versión}"
salida="${2:?carpeta de salida}"
shift 2
(($# > 0)) || { echo 'faltan las carpetas de cada plataforma' >&2; exit 64; }
if command -v sha256sum >/dev/null; then suma=(sha256sum)
else suma=(shasum -a 256); fi

rm -rf "$salida"
mkdir -p "$salida/pruebas"
for carpeta in "$@"; do
  cp "$carpeta"/nubeiro-* "$salida/"
  cp "$carpeta"/pruebas/nubeiro-* "$salida/pruebas/"
  for comun in install.sh LICENCIAS.txt; do
    [[ ! -e "$salida/$comun" ]] || cmp "$carpeta/$comun" "$salida/$comun"
    cp "$carpeta/$comun" "$salida/"
  done
done
chmod 755 "$salida/install.sh"
for plataforma in linux-amd64 darwin-arm64; do
  for adjunto in "$salida/nubeiro-$version-$plataforma" "$salida/pruebas/nubeiro-0.0.1-alpha.1-$plataforma"; do
    [[ -s "$adjunto" && -s "$adjunto.sha256" ]] || { echo "falta $(basename "$adjunto") o su suma" >&2; exit 1; }
    (cd "$(dirname "$adjunto")" && "${suma[@]}" -c "$(basename "$adjunto").sha256" >/dev/null)
    chmod 755 "$adjunto"
  done
done
(($(find "$salida" -maxdepth 1 -name 'nubeiro-*' | wc -l) == 4)) || { echo 'hay adjuntos de otra versión' >&2; exit 1; }
echo "candidata de $version en $salida"
