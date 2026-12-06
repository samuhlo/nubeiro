#!/usr/bin/env bash
set -euo pipefail
# [FLOW] ENTRADA PÚBLICA
# Solo descarga un nubeiro de una release fijada y comprueba su SHA-256. Ese
# binario elige la versión del canal, la baja, la comprueba y la instala, y
# deja también AWS CLI si falta.
bootstrap_tag="v0.1.0-alpha.1"
canal=""
version=""
seco=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --canal) [[ $# -ge 2 ]] || { echo 'falta el canal' >&2; exit 64; }; canal="$2"; shift 2 ;;
    --version) [[ $# -ge 2 ]] || { echo 'falta la versión' >&2; exit 64; }; version="$2"; shift 2 ;;
    --en-seco) seco=1; shift ;;
    --help|-h) echo 'nubeiro: install.sh [--canal preview|estable] [--version 0.1.0-alpha.1] [--en-seco]  (sin canal: estable, o preview si aún no hay estable)'; exit 0 ;;
    *) echo "opción desconocida: $1" >&2; exit 64 ;;
  esac
done
case "$canal" in ''|preview|estable) ;; *) echo 'el canal es preview o estable' >&2; exit 64 ;; esac
if [[ -n "$version" && ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then echo 'versión inválida' >&2; exit 64; fi
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) plataforma=darwin-arm64 ;;
  Linux-x86_64) plataforma=linux-amd64 ;;
  *) echo 'plataforma no soportada: Linux x86_64 o macOS arm64' >&2; exit 69 ;;
esac
command -v curl >/dev/null || { echo 'falta curl' >&2; exit 69; }
if command -v sha256sum >/dev/null; then suma=(sha256sum)
elif command -v shasum >/dev/null; then suma=(shasum -a 256)
else echo 'falta sha256sum o shasum' >&2; exit 69; fi
# La otra base permite probar estos mismos bytes contra un servidor de este equipo.
base="${NUBEIRO_BOOTSTRAP_BASE_URL:-https://github.com/samuhlo/nubeiro/releases/download/$bootstrap_tag}"
case "$base" in https://*|http://127.0.0.1:*|http://localhost:*) ;; *) echo 'se requiere HTTPS' >&2; exit 64 ;; esac
area="$(mktemp -d)"
trap 'rm -rf "$area"' EXIT
adjunto="nubeiro-${bootstrap_tag#v}-$plataforma"
curl --fail --silent --show-error --location --retry 2 --connect-timeout 15 --max-time 180 "$base/$adjunto" -o "$area/$adjunto"
curl --fail --silent --show-error --location --retry 2 --connect-timeout 15 --max-time 30 "$base/$adjunto.sha256" -o "$area/suma"
read -r esperada nombre sobra < "$area/suma" || true
if [[ ! "$esperada" =~ ^[0-9a-f]{64}$ || "$nombre" != "$adjunto" || -n "${sobra:-}" ]]; then echo 'suma inválida' >&2; exit 65; fi
real="$("${suma[@]}" "$area/$adjunto")"
if [[ "${real%% *}" != "$esperada" ]]; then echo 'SHA-256 incorrecto; no se ejecuta el instalador' >&2; exit 65; fi
chmod 700 "$area/$adjunto"
args=(instalar)
[[ -z "$canal" ]] || args+=(--canal "$canal")
[[ -z "$version" ]] || args+=(--version "$version")
[[ "$seco" == 0 ]] || args+=(--en-seco)
# «instalar» deja también AWS CLI si falta. Si eso falla, nubeiro queda
# instalado igual: sale doctor y el código de salida lo dice.
estado=0
"$area/$adjunto" "${args[@]}" || estado=$?
if [[ "$seco" == 0 && -x "$HOME/.local/bin/nubeiro" ]]; then
  echo
  "$HOME/.local/bin/nubeiro" doctor || true
fi
exit "$estado"
