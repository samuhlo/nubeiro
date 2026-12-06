#!/usr/bin/env python3
"""Convierte una pantalla de terminal con colores en un SVG para el README.

    script -qfec "nubeiro -once" /dev/null | scripts/captura.py > docs/assets/portada.svg

Entiende el color de texto de 24 bits y el reinicio, que es lo que emite
nubeiro. El fondo es el carbón de la casa.
"""
import re
import sys
from xml.sax.saxutils import escape

FONDO, TEXTO = "#0B0B0B", "#FAF3F0"
ANCHO_LETRA, ALTO_LINEA, TAMANO, MARGEN = 8.4, 18, 14, 20
CODIGO = re.compile(r"\x1b\[([0-9;?]*)([A-Za-z])")


def tramos(linea):
    """Parte una línea en (columna, color, texto)."""
    color, columna, pos, salida = TEXTO, 0, 0, []
    for m in CODIGO.finditer(linea):
        texto = linea[pos:m.start()]
        if texto:
            salida.append((columna, color, texto))
            columna += len(texto)
        pos = m.end()
        if m.group(2) != "m":
            continue
        partes = m.group(1).split(";")
        if partes[:2] == ["38", "2"] and len(partes) >= 5:
            color = "#%02X%02X%02X" % tuple(int(n) for n in partes[2:5])
        elif m.group(1) in ("", "0", "39"):
            color = TEXTO
    if linea[pos:]:
        salida.append((columna, color, linea[pos:]))
    return salida


lineas = sys.stdin.read().replace("\r", "").split("\n")
while lineas and not CODIGO.sub("", lineas[-1]).strip():
    lineas.pop()
limpias = [CODIGO.sub("", linea) for linea in lineas]
# MOTIVO -> La pantalla viene centrada para el ancho de la terminal: se quita
# la sangría común para que la imagen quede centrada también.
sangria = min(len(l) - len(l.lstrip()) for l in limpias if l.strip())
columnas = max(len(l) for l in limpias) - sangria
ancho = round(columnas * ANCHO_LETRA + 2 * MARGEN)
alto = len(lineas) * ALTO_LINEA + 2 * MARGEN

print(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {ancho} {alto}" width="{ancho}" height="{alto}" role="img">')
print(f'<rect width="{ancho}" height="{alto}" rx="8" fill="{FONDO}"/>')
print(f'<g font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, \'DejaVu Sans Mono\', monospace" font-size="{TAMANO}" xml:space="preserve">')
for fila, linea in enumerate(lineas):
    y = MARGEN + fila * ALTO_LINEA + TAMANO
    for columna, color, texto in tramos(linea):
        # GUARD -> Cada trozo se coloca por su columna y los espacios no se
        # pintan: así la rejilla no depende de lo que mida un espacio en la
        # fuente de quien lo mira.
        for m in re.finditer(r"\S+", texto):
            x = MARGEN + (columna + m.start() - sangria) * ANCHO_LETRA
            largo = len(m.group()) * ANCHO_LETRA
            print(f'<text x="{x:.1f}" y="{y}" fill="{color}" textLength="{largo:.1f}" lengthAdjust="spacingAndGlyphs">{escape(m.group())}</text>')
print("</g></svg>")
