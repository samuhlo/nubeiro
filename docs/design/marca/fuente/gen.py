#!/usr/bin/env python3
"""Monta las propuestas de marca: una página suelta por propuesta, sin nada de fuera."""
import json
import pathlib
import sys

aqui = pathlib.Path(__file__).parent
destino = pathlib.Path(sys.argv[1])
plantilla = (aqui / "plantilla.html").read_text()
motor = (aqui / "motor.js").read_text()

propuestas = [
    ("01", "chuvia", "CHUVIA",
     "Una nube cruza la pantalla y llueve el nombre: cada letra cae en su sitio. La última gota, la única amarilla, es el punto de la i.",
     "45 × 6 celdas, 2,4 s, una sola vez. Quieto queda el nombre limpio con el punto amarillo. Indicador de trabajo: una gota que cae.",
     "El logo quieto no lleva nube: la nube solo se ve al abrir."),
    ("02", "panel", "PANEL",
     "El tablero de n_ein con otra palabra: siete palas giran hasta asentarse en nubeiro. El amarillo, el punto de la i.",
     "55 × 6 celdas, 2,2 s. Lleva los dos tonos de pala de n_ein, que nubeiro no usa en ningún otro sitio. Indicador: una pala girando.",
     "Hermano de n_ein, pero no dice nada de nubes ni de montar; es el más ancho."),
    ("03", "pasos", "PASOS",
     "El nombre se monta como una receta: primero el plan en gris, como en seco, y luego paso a paso tras un cursor amarillo que acaba detrás.",
     "52 × 4 celdas, 2,1 s. Quieto queda «nubeiro_»: el cursor de una terminal que espera, y un guiño al _ de n_ein. Indicador: el cursor.",
     "Cuenta lo que hace la app, no su nombre; el _ final puede leerse como parte del nombre."),
    ("04", "tronante", "TRONANTE",
     "El nubeiro lleva su nube de lado a lado: a su paso queda el nombre y, al parar, cae un rayo, que es el amarillo.",
     "59 × 4 celdas, 2 s. Es la única con dibujo además de letras: la nube con su rayo se queda a la derecha. Indicador: el rayo.",
     "La más literal y la que más ocupa a lo ancho; el dibujo pesa junto al nombre."),
]

tablas = []
for numero, nombre, titulo, idea, detalle, pega in propuestas:
    variante = (aqui / f"v{numero}.js").read_text()
    pagina = (plantilla.replace("{{NUMERO}}", f"0{numero}").replace("{{TITULO}}", titulo)
              .replace("{{IDEA}}", idea).replace("{{DETALLE}}", detalle)
              .replace("/*MOTOR*/", motor).replace("/*VARIANTE*/", variante))
    archivo = f"{numero}-{nombre}.html"
    (destino / archivo).write_text(pagina)
    tablas.append({"file": archivo, "title": titulo.capitalize(), "tradeoff": pega})

(destino / "design.json").write_text(json.dumps({
    "schema": 1,
    "title": "Marca de nubeiro",
    "brief": "Qué logo y qué animación de apertura lleva nubeiro, con la gramática de n_ein y algo que hable de la app; cómo queda en la portada y en el instalador.",
    "artboards": tablas,
}, ensure_ascii=False, indent=2) + "\n")
