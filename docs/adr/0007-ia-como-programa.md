# 0007 · La IA de dentro es un programa que propone

Fecha: 2026-12-06 · Estado: en vigor · Decide: Samu (que la IA pueda ir dentro); la forma, propuesta por Claude · Sustituye al «Nunca: IA dentro de nubeiro» del brief

## Decisión

nubeiro puede pedir ayuda a una IA. Lo hace como hace todo lo demás: lanzando un programa. El **agente** es una orden escrita en `preferencias.yaml` (`agente: claude -p --tools ""`) que recibe una petición de texto por la entrada y contesta texto por la salida, sin herramientas.

El agente propone y nubeiro decide. Lo que vuelve es texto que nubeiro trata como si lo hubiera escrito una persona: una hoja de valores, una receta, un valor que cambiar. Pasa por el validador de siempre y lo lanza quien confirma, con la confirmación de siempre. El agente no lanza órdenes a la nube.

## Por qué

- **Samu lo quiere dentro.** «En ningun momento pone que no pueda usar la IA en ningun lado por lo que restringirla dentro de una herramienta que podria beneficiarse muchisimo de ella, es tonteria» (2026-12-06). Lo que más cuesta de un enunciado nuevo es pasar sus frases a las palabras de nubeiro, y eso es justo lo que una IA hace bien.
- **Un programa, como `aws`** (ADR 0002 y 0005). nubeiro sigue siendo un binario sin SDK ni claves de API propias: usa la sesión que el programa del agente ya tenga. Cambiar de IA es cambiar una línea.
- **Sin herramientas, la IA no puede romper nada.** Lo que diga pasa por `receta comprobar`, por `--en-seco` y por el «¿crear?». Una orden equivocada de una IA en una cuenta de verdad cuesta dinero o un examen; un texto equivocado se ve antes de lanzarlo.
- **Lo que no vale se dice.** Si propone un valor que la receta no tiene o una receta con errores, nubeiro lo enseña con su razón en vez de usarlo.

## Lo que se manda y lo que no

- Se manda lo que cada orden arma: el enunciado o la pregunta que le das, el resumen del catálogo (recetas, piezas, valores con su título), el formato de los archivos, y de un fallo, la orden lanzada tal como se enseña y el error que dio la nube.
- No se mandan credenciales, ni nada de `~/.aws`, ni claves privadas, ni lo que una receta guarda en un fichero secreto.
- Un mensaje de error de la nube puede traer dentro el número de cuenta o un id: eso sí viaja, porque es el error.
- Todo ello sale del equipo hacia quien dé servicio al programa del agente. Sin `agente` en las preferencias, nubeiro no llama a nadie: de serie viene vacío.

## Otra dirección, otra cosa

Que un agente de fuera (n_ein) maneje nubeiro es lo contrario y no pasa por aquí: ese agente usa la línea de órdenes con la skill (`nubeiro skill`) y sí lanza órdenes, con las confirmaciones de nubeiro delante.

## Coste asumido

- Cada petición es un proceso que tarda segundos y gasta de la cuenta del agente.
- La respuesta es texto libre: nubeiro pide una forma fija y la lee con tolerancia; si no la sigue, enseña lo que dijo tal cual.
- Las órdenes con IA no se pueden probar contra una IA de verdad en las pruebas: se prueban con respuestas grabadas, igual que las de `aws`.
