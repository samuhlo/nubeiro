#!/usr/bin/env bash
set -euo pipefail
# [CHECK] El recorrido público entero con los bytes candidatos, sin red ni nube:
# la orden de curl de verdad contra un servidor de este equipo, en un hogar
# vacío y con un PATH donde no están Bun ni Node.
#
#   installer-e2e.sh <carpeta de adjuntos> <versión candidata>
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
adjuntos="$(cd "${1:?carpeta de adjuntos}" && pwd -P)"
version="${2:?versión candidata}"
anterior=0.0.1-alpha.1
torcida=9.9.9
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) plataforma=darwin-arm64 ;;
  Linux-x86_64) plataforma=linux-amd64 ;;
  *) echo 'plataforma no soportada' >&2; exit 69 ;;
esac

area="$(mktemp -d)"
servidor=""
limpiar() { [[ -z "$servidor" ]] || { kill "$servidor" 2>/dev/null || true; wait "$servidor" 2>/dev/null || true; }; rm -rf "$area"; }
trap limpiar EXIT
paso() { printf '// %s\n' "$1"; }
falla() { printf 'FALLA: %s\n' "$1" >&2; [[ -z "${2:-}" ]] || printf '%s\n' "$2" >&2; exit 1; }
# tiene <texto> <trozo>: sin tubería, porque grep -q la cerraría y pipefail lo daría por fallo.
tiene() { [[ "$1" == *"$2"* ]]; }

# Lo que sirve el servidor: la candidata, la anterior de mentira y una versión
# cuyo binario no es el de su suma.
mkdir "$area/servido"
cp "$adjuntos"/nubeiro-* "$adjuntos/install.sh" "$adjuntos"/pruebas/nubeiro-* "$area/servido/"
cp "$area/servido/nubeiro-$version-$plataforma" "$area/servido/nubeiro-$torcida-$plataforma"
printf 'x' >> "$area/servido/nubeiro-$torcida-$plataforma"
sed "s/nubeiro-$version-$plataforma/nubeiro-$torcida-$plataforma/" "$area/servido/nubeiro-$version-$plataforma.sha256" > "$area/servido/nubeiro-$torcida-$plataforma.sha256"
publicar() { printf '%s\n' "$1" >> "$area/servido/publicadas"; }

python3 "$repo/tests/servidor-entregas.py" "$area/servido" "$area/puerto" &
servidor=$!
for ((intento = 0; intento < 300; intento++)); do
  [[ ! -s "$area/puerto" ]] || break
  kill -0 "$servidor" 2>/dev/null || falla 'el servidor de pruebas terminó antes de arrancar'
  sleep 0.1
done
[[ -s "$area/puerto" ]] || falla 'el servidor de pruebas no arrancó en 30 segundos'
base="http://127.0.0.1:$(cat "$area/puerto")"
export NUBEIRO_BOOTSTRAP_BASE_URL="$base/d" NUBEIRO_RELEASES_API="$base"

# Hogar vacío, con espacios en la ruta, y sin las carpetas XDG de quien prueba.
export HOME="$area/casa con espacios"
mkdir -p "$HOME"
unset XDG_CONFIG_HOME XDG_STATE_HOME XDG_DATA_HOME
# GUARD -> Solo lo que el instalador declara necesitar: si usa algo más, falla aquí.
mkdir "$area/path"
for herramienta in bash sh curl uname mktemp rm chmod cat sed grep head mkdir cp cmp env dirname sha256sum shasum find sort; do
  ruta="$(command -v "$herramienta" || true)"
  [[ -z "$ruta" || "$ruta" != /* ]] || ln -s "$ruta" "$area/path/$herramienta"
done
# AWS CLI de mentira: doctor solo le pregunta la versión.
printf '#!/bin/sh\necho "aws-cli/2.37.9 Python/3.14.0 prueba/x86_64"\n' > "$area/path/aws"
chmod 755 "$area/path/aws"
# El AWS CLI de mentira del paso 011 se hace con python3 y su instalador usa
# ln: se apuntan ahora y solo entran en el PATH en ese paso.
python3_real="$(command -v python3)"
ln_real="$(command -v ln)"
export PATH="$area/path:$HOME/.local/bin"
if command -v bun >/dev/null || command -v node >/dev/null || command -v nubeiro >/dev/null; then falla 'el entorno de la prueba no está limpio'; fi
if command -v sha256sum >/dev/null; then suma=(sha256sum); else suma=(shasum -a 256); fi

instalar() { curl -fsSL "$base/d/install.sh" | bash -s -- "$@"; }
en_uso() { nubeiro version; }
# foto: nombre y suma de cada archivo del usuario.
foto() { (cd "$HOME" && find .config/nubeiro .local/state/nubeiro -type f | sort | while IFS= read -r f; do "${suma[@]}" "$f"; done); }

publicar "$anterior"

paso '001 en seco: enseña el plan y no escribe'
salida="$(instalar --en-seco)"
tiene "$salida" 'en seco: no se ha descargado ni escrito nada' || falla 'el plan en seco no lo dice' "$salida"
[[ ! -e "$HOME/.local" ]] || falla 'en seco ha escrito en ~/.local'

paso '002 un instalador con bytes cambiados no se ejecuta'
set +e
salida="$(curl -fsSL "$base/d/install.sh" | NUBEIRO_BOOTSTRAP_BASE_URL="$base/roto" bash 2>&1)"
codigo=$?
set -e
[[ "$codigo" == 65 ]] || falla "código $codigo, se esperaba 65" "$salida"
tiene "$salida" 'SHA-256 incorrecto' || falla 'no dice que la suma es incorrecta' "$salida"
[[ ! -e "$HOME/.local" ]] || falla 'un instalador cambiado ha escrito en ~/.local'

paso '003 instalación en un hogar vacío'
salida="$(instalar)"
[[ "$(en_uso)" == "nubeiro $anterior" ]] || falla "en uso: $(en_uso)" "$salida"
tiene "$salida" 'aún no hay ninguna versión estable' || falla 'no avisa de que instala la preview' "$salida"
tiene "$salida" 'nubeiro · doctor' || falla 'no enseña doctor al terminar' "$salida"
tiene "$salida" '[ok]   aws' || falla 'doctor no ve AWS CLI' "$salida"
[[ -L "$HOME/.local/bin/nubeiro" ]] || falla 'no hay enlace en ~/.local/bin'

paso '004 primer uso: el catálogo que va dentro se lee entero'
nubeiro recetas > "$area/recetas.txt"
[[ -s "$area/recetas.txt" ]] || falla 'no lista ninguna receta'
nubeiro receta comprobar > "$area/comprobar.txt" || falla 'el catálogo del binario tiene errores' "$(cat "$area/comprobar.txt")"
[[ -f "$HOME/.config/nubeiro/perfil.yaml" ]] || falla 'el primer uso no dejó perfil.yaml'
foto > "$area/antes.txt"
[[ -s "$area/antes.txt" ]] || falla 'no hay nada del usuario que vigilar'

paso "005 actualizar de $anterior a $version"
publicar "$version"
salida="$(nubeiro actualizar)"
[[ "$(en_uso)" == "nubeiro $version" ]] || falla "en uso: $(en_uso)" "$salida"
tiene "$salida" "$anterior → $version" || falla 'no dice de qué versión a cuál' "$salida"
salida="$(nubeiro actualizar)"
tiene "$salida" 'al día' || falla 'la segunda vez no dice que está al día' "$salida"
nubeiro doctor > "$area/doctor.txt" || falla 'doctor falla tras actualizar' "$(cat "$area/doctor.txt")"

paso '006 repetir la instalación, con el canal dicho, no rompe nada'
salida="$(instalar --canal preview)"
[[ "$(en_uso)" == "nubeiro $version" ]] || falla "en uso: $(en_uso)" "$salida"

paso '007 una versión cuyo binario no es el de su suma no se instala'
publicar "$torcida"
set +e
salida="$(nubeiro actualizar --version "$torcida" 2>&1)"
codigo=$?
set -e
[[ "$codigo" == 1 ]] || falla "código $codigo, se esperaba 1" "$salida"
tiene "$salida" 'SUMA_INCORRECTA' || falla 'no dice que la suma es incorrecta' "$salida"
[[ "$(en_uso)" == "nubeiro $version" ]] || falla "en uso tras el fallo: $(en_uso)"

paso '008 volver a la anterior y regresar'
nubeiro volver > /dev/null
[[ "$(en_uso)" == "nubeiro $anterior" ]] || falla "tras volver, en uso: $(en_uso)"
nubeiro volver > /dev/null
[[ "$(en_uso)" == "nubeiro $version" ]] || falla "tras volver otra vez, en uso: $(en_uso)"

paso '009 lo del usuario sigue byte a byte'
foto > "$area/despues.txt"
cmp -s "$area/antes.txt" "$area/despues.txt" || falla 'cambió algo de ~/.config/nubeiro o ~/.local/state/nubeiro' "$(cat "$area/antes.txt" "$area/despues.txt")"

paso '010 desinstalar quita el programa y deja lo del usuario'
set +e
salida="$(nubeiro desinstalar --todo < /dev/null 2>&1)"
codigo=$?
set -e
[[ "$codigo" == 1 && -f "$HOME/.config/nubeiro/perfil.yaml" && -L "$HOME/.local/bin/nubeiro" ]] || falla 'desinstalar --todo sin confirmar ha quitado algo' "$salida"
nubeiro desinstalar > /dev/null
[[ ! -e "$HOME/.local/bin/nubeiro" && ! -L "$HOME/.local/bin/nubeiro" ]] || falla 'el enlace sigue'
[[ ! -e "$HOME/.local/share/nubeiro" ]] || falla 'las versiones siguen'
[[ -f "$HOME/.config/nubeiro/perfil.yaml" ]] || falla 'desinstalar borró el perfil'

paso '011 sin AWS CLI, instalar lo deja puesto y desinstalar se lo lleva'
if [[ "$plataforma" == linux-amd64 ]]; then
  rm "$area/path/aws"
  # El zip oficial, de mentira: su instalador deja «aws» donde le dicen.
  "$ln_real" -s "$ln_real" "$area/path/ln"
  "$python3_real" - "$area/servido/awscli-exe-linux-x86_64.zip" <<'PY'
import sys, zipfile
guion = """#!/bin/sh
set -e
[ "$1" = --install-dir ] && [ "$3" = --bin-dir ] || exit 64
mkdir -p "$2/v2/current/bin" "$4"
printf '#!/bin/sh\\necho "aws-cli/2.37.9 Python/3.14.0 prueba/x86_64"\\n' > "$2/v2/current/bin/aws"
chmod 755 "$2/v2/current/bin/aws"
ln -s "$2/v2/current/bin/aws" "$4/aws"
"""
info = zipfile.ZipInfo("aws/install")
info.external_attr = 0o100755 << 16
with zipfile.ZipFile(sys.argv[1], "w") as z:
    z.writestr(info, guion)
PY
  export NUBEIRO_PROGRAMAS_BASE_URL="$base/d"
  salida="$(instalar --version "$version")"
  tiene "$salida" 'no está instalado: se descarga y se instala' || falla 'no dice que instala AWS CLI' "$salida"
  tiene "$salida" '[ok]   aws' || falla 'doctor no ve el AWS CLI recién instalado' "$salida"
  [[ "$(command -v aws)" == "$HOME/.local/bin/aws" ]] || falla "aws no quedó en ~/.local/bin: $(command -v aws || true)"
  tiene "$(aws --version)" 'aws-cli/2.37.9' || falla 'el AWS CLI instalado no arranca'
  nubeiro desinstalar > /dev/null
  [[ ! -e "$HOME/.local/bin/aws" && ! -L "$HOME/.local/bin/aws" ]] || falla 'el enlace de aws sigue tras desinstalar'
  [[ ! -e "$HOME/.local/share/nubeiro" ]] || falla 'el AWS CLI instalado sigue tras desinstalar'
else
  # El instalador de macOS es un .pkg para «installer»: no se puede hacer uno de mentira aquí.
  echo '[--]   sin AWS CLI de mentira en esta plataforma: el paso 011 solo se prueba en Linux'
fi

printf '[ok]   instalación de %s en %s: 11 pasos\n' "$version" "$plataforma"
