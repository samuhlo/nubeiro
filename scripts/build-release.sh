#!/usr/bin/env bash
set -euo pipefail
# [BUILD] Los adjuntos de una release para la plataforma en la que corre: su
# binario con su .sha256, el install.sh que fija esa versión y los avisos de
# licencia. En pruebas/ deja
# una versión anterior de mentira, que no se publica, para probar la
# actualización. Bun compila a código máquina solo para el sistema en que
# corre: juntar-release.sh une lo de las dos plataformas.
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
version="${1:?uso: build-release.sh <versión> [carpeta de salida]}"
salida="${2:-$repo/dist/releases}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then echo "versión inválida: $version" >&2; exit 64; fi
# MOTIVO -> «baseline» no pide AVX2: arranca en cualquier Linux de 64 bits.
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) plataforma=darwin-arm64 destino=bun-darwin-arm64 ;;
  Linux-x86_64) plataforma=linux-amd64 destino=bun-linux-x64-baseline ;;
  *) echo 'plataforma no soportada: Linux x86_64 o macOS arm64' >&2; exit 69 ;;
esac
anterior=0.0.1-alpha.1
if command -v sha256sum >/dev/null; then suma=(sha256sum)
else suma=(shasum -a 256); fi

cd "$repo"
bun="$(sed -n 's/.*"packageManager": "bun@\([^"]*\)".*/\1/p' package.json)"
[[ "$(bun --version)" == "$bun" ]] || { echo "hace falta Bun $bun y hay $(bun --version)" >&2; exit 69; }
bun install --frozen-lockfile >/dev/null

rm -rf "$salida"
mkdir -p "$salida/pruebas"
salida="$(cd "$salida" && pwd -P)"

# construir <versión> <carpeta>
construir() {
  local nombre="nubeiro-$1-$plataforma"
  bun compile src/nubeiro.ts --target="$destino" --define "VERSION_CONSTRUIDA=\"$1\"" --outfile "$2/$nombre"
  [[ "$(env -i HOME=/nada "$2/$nombre" version)" == "nubeiro $1" ]] || { echo "$nombre no dice su versión" >&2; exit 1; }
  (cd "$2" && "${suma[@]}" "$nombre" >"$nombre.sha256")
}
construir "$version" "$salida"
construir "$anterior" "$salida/pruebas"

sed "s/^bootstrap_tag=.*/bootstrap_tag=\"v$version\"/" install.sh >"$salida/install.sh"
chmod 755 "$salida/install.sh"
cp LICENCIAS.txt "$salida/"
grep -q "^bootstrap_tag=\"v$version\"$" "$salida/install.sh" || { echo 'install.sh no quedó fijado a la versión' >&2; exit 1; }
echo "adjuntos de $version para $plataforma en $salida"
