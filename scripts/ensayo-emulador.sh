#!/usr/bin/env bash
set -euo pipefail
# [CHECK] Ensayo del catálogo en el emulador: pasa cada receta por AWS Emulator
# (en seco, ejecutar, comprobar, limpiar), con sus valores por defecto y con
# cada variante, con el emulador vacío para cada pasada, y escribe la tabla en
# docs/emulador.md. Pide docker, así que no va en check.sh ni en CI. Trabaja
# en un home propio: no toca ~/.aws ni tus ejecuciones.
#
#   ENSAYO_EN=macmini scripts/ensayo-emulador.sh                todas las recetas y variantes
#   ENSAYO_EN=macmini scripts/ensayo-emulador.sh bucket lotes   solo esas; la tabla no se escribe
#   ENSAYO_TOPE=600                                             segundos por pasada (240)
#
# ENSAYO_EN es el equipo donde corre el emulador, con el nombre con el que se
# entra por ssh; «aqui» es este, y entonces hace falta docker.
#
# Prueba que el emulador acepta los pasos, no que AWS los acepte: una receta
# sigue estando hecha solo cuando corrió y se limpió en una cuenta real.
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
cd "$repo"
falla() { printf 'FALLA: %s\n' "$1" >&2; exit 1; }
# MOTIVO -> En el emulador todo lo que termina, termina en segundos: lo que
# pasa del tope está esperando algo que el emulador no hace.
tope="${ENSAYO_TOPE:-240}"   # segundos por pasada

en="${ENSAYO_EN:?di en qué equipo corre el emulador: ENSAYO_EN=<equipo de ssh>, o ENSAYO_EN=aqui}"
[[ "$en" != aqui ]] || command -v docker >/dev/null || falla 'hace falta docker'
# El puerto del emulador cogido aquí es un emulador o su túnel: el ensayo
# arranca el suyo y lo vacía a cada pasada, así que no se mete con otro.
if (exec 3<>/dev/tcp/127.0.0.1/9297) 2>/dev/null; then
  falla 'ya hay un emulador en marcha y el ensayo arranca el suyo: páralo antes con «nubeiro emulador parar»'
fi

area="$(mktemp -d)"
nubeiro="$area/nubeiro"
go build -o "$nubeiro" ./cmd/nubeiro
export HOME="$area/casa"
unset XDG_CONFIG_HOME XDG_STATE_HOME XDG_DATA_HOME XDG_CACHE_HOME
mkdir -p "$HOME"
# BLINDAJE -> Pase lo que pase, el emulador del ensayo no se queda encendido.
trap '"$nubeiro" emulador parar >/dev/null 2>&1 || true; rm -rf "$area"' EXIT

# campo saca un campo de la última línea json de la entrada («fin»).
campo() { python3 -c 'import json,sys
ls=[l for l in sys.stdin.read().splitlines() if l.startswith("{")]
print(json.loads(ls[-1]).get(sys.argv[1],"") if ls else "")' "$1"; }
# variantes lista «receta» y «receta variante», una pasada por línea.
variantes() { python3 -c 'import json,sys
pedidas=sys.argv[1:]
for l in sys.stdin:
    d=json.loads(l)
    if pedidas and d["nombre"] not in pedidas: continue
    print(d["nombre"])
    for v in d.get("variantes") or []:
        print(d["nombre"], v["nombre"])' "$@"; }

# Lo que dos recetas dan por bajado del laboratorio: la web estática y las
# imágenes del bucket compartido. Con un fichero basta para ensayar.
mkdir -p "$HOME/Descargas/static-website" "$HOME/initial-images"
printf '<h1>ensayo</h1>\n' >"$HOME/Descargas/static-website/index.html"
printf 'ensayo\n' >"$HOME/initial-images/imagen.txt"

# Lo que una receta da por hecho y sus valores no crean. «antes» lo monta con
# piezas en el emulador recién vaciado; «mas» son los valores que sus defectos
# dejan vacíos o que apuntan a lo montado antes.
antes() {
  case "$1" in
    peering | etiquetar)
      "$nubeiro" pieza vpc-crear --si --valor vpc_nombre=ensayo-a --valor vpc_cidr=10.0.0.0/16
      "$nubeiro" pieza vpc-crear --si --valor vpc_nombre=ensayo-b --valor vpc_cidr=10.1.0.0/16
      ;;
  esac >/dev/null 2>&1 || true
}
mas() {
  case "$1" in
    presupuesto | bucket-compartido) echo --valor correo=ensayo@example.com ;;
    peering) echo --valor vpc_a=ensayo-a --valor vpc_b=ensayo-b ;;
    etiquetar) echo --valor vpc=ensayo-a ;;
  esac
}

mapfile -t pasadas < <("$nubeiro" recetas --json | variantes "$@")
((${#pasadas[@]} > 0)) || falla "no hay ninguna receta: $*"

"$nubeiro" emulador arrancar --en "$en" >"$area/arranque" 2>&1 || { cat "$area/arranque" >&2; falla 'el emulador no arranca'; }
if grep -q 'ya estaba en marcha' "$area/arranque"; then
  # GUARD -> Corría en ese equipo sin túnel aquí: es de otro, y no se para.
  trap 'rm -rf "$area"' EXIT
  falla "ya hay un emulador en marcha en $en y el ensayo arranca el suyo: páralo antes con «nubeiro emulador parar»"
fi
"$nubeiro" contexto emulador >/dev/null
version="$(sed -n 's/.*en marcha · \([^·]*[0-9]\) .*/\1/p' "$area/arranque" | head -1)"
donde='en este equipo'
[[ "$en" == aqui ]] || donde="en $en"

filas=()
pasan=0
for pasada in "${pasadas[@]}"; do
  read -r receta variante <<<"$pasada"
  read -r -a opciones <<<"--si $(mas "$receta")"
  nombre="\`$receta\`"
  if [[ -n "$variante" ]]; then
    opciones+=(--variante "$variante")
    nombre+=" · \`$variante\`"
  fi
  printf '// %s\n' "$pasada"
  "$nubeiro" emulador vaciar >/dev/null 2>&1 || falla 'el emulador no se vacía'
  antes "$receta"

  seco='sí'
  "$nubeiro" receta "$receta" "${opciones[@]}" --en-seco >/dev/null 2>"$area/err" || seco="no: $(head -1 "$area/err")"

  # MOTIVO -> Una receta con un paso a mano para ahí: se sigue hasta el final
  # o hasta que deje de avanzar.
  salida="$(timeout "$tope" "$nubeiro" receta "$receta" "${opciones[@]}" --json 2>&1 || true)"
  n="$(campo ejecucion <<<"$salida")"
  for _ in 1 2 3 4 5; do
    [[ -n "$n" && "$(campo estado <<<"$salida")" == 'a medias' && -z "$(campo error <<<"$salida")" ]] || break
    salida="$(timeout "$tope" "$nubeiro" seguir "$n" --json 2>&1 || true)"
  done
  estado="$(campo estado <<<"$salida")"
  hechos="$(campo hechos <<<"$salida")/$(campo pasos <<<"$salida")"
  razon="$(campo error <<<"$salida")"
  if [[ -z "$estado" ]]; then
    # Sin línea de fin: o no llegó a empezar, o el tope la cortó esperando.
    if razon="$(grep -m1 '^\[ERR\]' <<<"$salida")"; then
      estado='no corre'
      hechos='0'
      razon="${razon#\[ERR\] :: }"
    else
      estado='cortada'
      hechos='—'
      n="$(ls "$HOME/.local/state/nubeiro/ejecuciones" 2>/dev/null | sort | tail -1)"
      razon="sigue esperando a los $tope s en «$(campo titulo <<<"$salida")»"
    fi
  fi

  comprueba='—'
  limpia='—'
  if [[ -n "$n" ]]; then
    c="$("$nubeiro" comprobar "$n" --json 2>&1 || true)"
    comprueba="$(campo bien <<<"$c") bien"
    mal="$(campo mal <<<"$c")"
    [[ "$mal" == 0 || -z "$mal" ]] || comprueba+=" · $mal mal"
    a_mano="$(campo a_mano <<<"$c")"
    [[ "$a_mano" == 0 || -z "$a_mano" ]] || comprueba+=" · $a_mano a mano"
    if [[ "$mal" != 0 && -n "$mal" && -z "$razon" ]]; then
      razon="no cumple: $(python3 -c 'import json,sys
print("; ".join(d["titulo"]+" ("+d.get("detalle","")+")" for d in map(json.loads,(l for l in sys.stdin if l.startswith("{"))) if d.get("estado")=="mal"))' <<<"$c")"
    fi
    if "$nubeiro" limpiar "$n" --confirmar "$n" >"$area/limpia" 2>&1; then
      limpia='sí'
    else
      limpia="no: $(grep -m1 'ERR' "$area/limpia" | sed 's/^\[ERR\] :: //')"
    fi
  fi

  veredicto='no pasa'
  [[ "$seco" == 'sí' ]] || razon="en seco $seco${razon:+ · $razon}"
  if [[ "$seco" == 'sí' && "$estado" == 'hecha' && "$limpia" == 'sí' && "$comprueba" != *mal* ]]; then
    veredicto='pasa'
    pasan=$((pasan + 1))
  fi
  # las rutas del home del ensayo no dicen nada fuera de él
  razon="${razon//$HOME/~}"
  razon="${razon//|/\\|}"
  printf '   %s · %s · %s · comprobar: %s · limpiar: %s%s\n' "$veredicto" "$estado" "$hechos" "$comprueba" "$limpia" "${razon:+ · $razon}"
  filas+=("| $nombre | $veredicto | $estado · $hechos | $comprueba | $limpia | ${razon:-} |")
done

printf '%s de %s pasan\n' "$pasan" "${#pasadas[@]}"
(($# == 0)) || exit 0

# Solo se rehace el bloque marcado: lo escrito a mano alrededor se queda.
doc="docs/emulador.md"
bloque="$area/bloque"
{
  printf '<!-- ensayo:inicio · lo escribe scripts/ensayo-emulador.sh -->\n'
  printf 'Ensayo del %s con %s, %s: pasan %s de %s pasadas (cada receta con sus valores por defecto y con cada variante).\n\n' "$(date +%F)" "${version:-AWS Emulator}" "$donde" "$pasan" "${#pasadas[@]}"
  printf '| Receta · variante | Veredicto | Ejecutar | Comprobar | Limpiar | Por qué no |\n| --- | --- | --- | --- | --- | --- |\n'
  printf '%s\n' "${filas[@]}"
  printf '<!-- ensayo:fin -->\n'
} >"$bloque"
if [[ -f "$doc" ]] && grep -q '^<!-- ensayo:inicio' "$doc"; then
  python3 - "$doc" "$bloque" <<'PY'
import re, sys
doc, bloque = sys.argv[1], open(sys.argv[2]).read()
texto = open(doc).read()
texto = re.sub(r'<!-- ensayo:inicio.*?<!-- ensayo:fin -->\n', lambda _: bloque, texto, flags=re.S)
open(doc, 'w').write(texto)
PY
else
  { printf '# nubeiro · qué pasa en el emulador\n\n'; cat "$bloque"; } >"$doc"
fi
echo "[ok]   $doc"
