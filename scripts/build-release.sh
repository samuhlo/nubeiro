#!/usr/bin/env bash
set -euo pipefail
# [BUILD] Los adjuntos de una release: un binario por plataforma con su .sha256
# y el install.sh que fija esa versión. En pruebas/ deja una versión anterior
# de mentira, que no se publica, para probar la actualización.
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
version="${1:?uso: build-release.sh <versión> [carpeta de salida]}"
salida="${2:-$repo/dist/releases}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then echo "versión inválida: $version" >&2; exit 64; fi
plataformas=(linux-amd64 darwin-arm64)
anterior=0.0.1-alpha.1
if command -v sha256sum >/dev/null; then suma=(sha256sum)
else suma=(shasum -a 256); fi

rm -rf "$salida"
mkdir -p "$salida/pruebas"
salida="$(cd "$salida" && pwd -P)"

# construir <versión> <carpeta>: los binarios de todas las plataformas.
construir() {
  local v="$1" carpeta="$2" p nombre
  for p in "${plataformas[@]}"; do
    nombre="nubeiro-$v-$p"
    # MOTIVO -> Sin cgo el binario no depende de nada del sistema y se construye
    # para cualquier plataforma desde cualquiera.
    (cd "$repo" && GOOS="${p%-*}" GOARCH="${p#*-}" CGO_ENABLED=0 \
      go build -trimpath -ldflags "-s -w -X main.inyectada=$v" -o "$carpeta/$nombre" ./cmd/nubeiro)
    (cd "$carpeta" && "${suma[@]}" "$nombre" > "$nombre.sha256")
  done
}
construir "$version" "$salida"
construir "$anterior" "$salida/pruebas"

sed "s/^bootstrap_tag=.*/bootstrap_tag=\"v$version\"/" "$repo/install.sh" > "$salida/install.sh"
chmod 755 "$salida/install.sh"
grep -q "^bootstrap_tag=\"v$version\"$" "$salida/install.sh" || { echo 'install.sh no quedó fijado a la versión' >&2; exit 1; }
echo "adjuntos de $version en $salida"
