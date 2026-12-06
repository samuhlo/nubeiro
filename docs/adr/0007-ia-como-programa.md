# 0007 · La IA de dentro es un programa que propone

Fecha: 2026-12-06 · Estado: en vigor · Decide: Samu (que la IA pueda ir dentro, y entrar con su suscripción de Claude y de OpenAI eligiendo modelo y esfuerzo); la forma, propuesta por Claude · Sustituye al «Nunca: IA dentro de nubeiro» del brief

## Decisión

nubeiro puede pedir ayuda a una IA. Lo hace como hace todo lo demás: lanzando un programa que recibe una petición de texto por la entrada y contesta texto por la salida, sin herramientas. Ese programa es el **motor de IA** elegido, con su modelo y su esfuerzo (`ia:` en `preferencias.yaml`), o una orden escrita a mano (`agente: claude -p --tools ""`), que gana si está puesta.

nubeiro tampoco inicia sesión en ninguna IA: un motor es un programa que ya ha entrado con una suscripción. De serie, `claude` y `openai` van por n_ein (`nein -runtime claude|pi -- …`) y usan su sesión, que es la herramienta con la que Samu trabaja; `claude-code` y `openai-pi` son esos programas sueltos, para un equipo sin n_ein. Cada uno es un dato de `catalogo/ia.yaml`: su programa y sus órdenes para entrar, salir, mirar la sesión, listar modelos y preguntar. Uno propio en `~/.config/nubeiro/ia.yaml` gana o se suma.

El agente propone y nubeiro decide. Lo que vuelve es texto que nubeiro trata como si lo hubiera escrito una persona: una hoja de valores, una receta, un valor que cambiar. Pasa por el validador de siempre y lo lanza quien confirma, con la confirmación de siempre. El agente no lanza órdenes a la nube.

## Por qué

- **Samu lo quiere dentro.** «En ningun momento pone que no pueda usar la IA en ningun lado por lo que restringirla dentro de una herramienta que podria beneficiarse muchisimo de ella, es tonteria» (2026-12-06). Lo que más cuesta de un enunciado nuevo es pasar sus frases a las palabras de nubeiro, y eso es justo lo que una IA hace bien.
- **Un programa, como `aws`** (ADR 0002 y 0005). nubeiro sigue siendo un binario sin SDK ni claves de API propias: usa la sesión que el programa del agente ya tenga. Cambiar de IA es cambiar una línea.
- **La sesión es la de n_ein.** «Pero no puede usar la de nein ?? […] solo uso nein y es mi herramienta principal de trabajo» (Samu, 2026-12-06). Quien trabaja con n_ein ya entró con sus dos cuentas: pedirle que entre otra vez para nubeiro, con programas que no usa sueltos, era un paso de más. nubeiro se lo pide a n_ein por su interfaz (`nein -runtime`), no leyendo sus carpetas: dónde guarda n_ein sus sesiones y qué versión de cada programa usa es cosa suya.
- **Entrar es cosa del programa de cada suscripción.** El inicio de sesión de una suscripción es del cliente oficial de cada una y cambia sin avisar: rehacerlo dentro de nubeiro sería mantener dos flujos frágiles y guardar tokens con código propio. `nubeiro ia entrar` comprueba la sesión y, solo si falta y el motor tiene cómo, suelta la terminal a su inicio de sesión.
- **De serie, un modelo capaz a esfuerzo medio.** «Son decisiones de arquitectura y cosas para montar en la nube, minimo 6.2 sol y 5.5 opus en medio los dos, si no high, por defecto» (Samu, 2026-12-06). Cada motor lleva en su archivo con qué pregunta mientras no se elija otra cosa (`de_serie`): `opus` y `gpt-6.2-sol`, a `medium`. Una respuesta floja aquí acaba en una receta o en una hoja de valores que se lanza contra una cuenta: no se deja al modelo más rápido ni al reparto de otro programa.
- **Un motor es un dato, no código.** Las opciones de `claude` y de `pi` cambian con sus versiones; estando en un archivo, arreglarlas o añadir otro motor no pide recompilar. El motor del programa no sabe nada de ninguno.
- **Por n_ein, desde una carpeta neutra y sin dejar rastro.** Las órdenes van con `-project` a la carpeta del motor (vacía, en `~/.config/nubeiro/ia/<motor>`), para que n_ein no mire ni indexe la carpeta desde la que se lanza nubeiro, y sin guardar sesión (`--no-session-persistence`, `--no-session`): las preguntas de nubeiro no salen en la lista de sesiones de n_ein. La sesión de n_ein tampoco se cierra desde nubeiro.
- **Los sueltos, cada uno con la suya.** `claude-code` usa la del propio `claude`; `openai-pi`, una propia de nubeiro (`--agent-dir`, en su carpeta), para no mezclarla con la de otro Pi.
- **Sin herramientas, la IA no puede romper nada.** Lo que diga pasa por `receta comprobar`, por `--en-seco` y por el «¿crear?». Una orden equivocada de una IA en una cuenta de verdad cuesta dinero o un examen; un texto equivocado se ve antes de lanzarlo.
- **Lo que no vale se dice.** Si propone un valor que la receta no tiene o una receta con errores, nubeiro lo enseña con su razón en vez de usarlo.

## Lo que se manda y lo que no

- Se manda lo que cada orden arma: el enunciado o la pregunta que le das, el resumen del catálogo (recetas, piezas, valores con su título), el formato de los archivos, y de un fallo, la orden lanzada tal como se enseña y el error que dio la nube.
- No se mandan credenciales, ni nada de `~/.aws`, ni claves privadas, ni lo que una receta guarda en un fichero secreto.
- Un mensaje de error de la nube puede traer dentro el número de cuenta o un id: eso sí viaja, porque es el error.
- Todo ello sale del equipo hacia quien dé servicio al programa del agente. Sin motor elegido ni `agente` en las preferencias, nubeiro no llama a nadie: de serie vienen vacíos.
- Los tokens de la sesión los guarda el programa del motor, no nubeiro: n_ein los suyos, Claude Code donde los tenga, y el Pi suelto en la carpeta del motor, que solo lee su dueño.

## Otra dirección, otra cosa

Que un agente de fuera (n_ein) maneje nubeiro es lo contrario y no pasa por aquí: ese agente usa la línea de órdenes con la skill (`nubeiro skill`) y sí lanza órdenes, con las confirmaciones de nubeiro delante.

## Coste asumido

- Cada petición es un proceso que tarda segundos y gasta de la cuenta del agente.
- La respuesta es texto libre: nubeiro pide una forma fija y la lee con tolerancia; si no la sigue, enseña lo que dijo tal cual.
- Las órdenes con IA no se pueden probar contra una IA de verdad en las pruebas: se prueban con respuestas grabadas, igual que las de `aws`.
- Las órdenes de cada motor son las de una versión de su programa (mirado el 2026-12-06: n_ein 0.10 con su Claude 2.1 y su Pi 1.7; sueltos, Claude Code 2.1 y Pi 1.8). Si el programa las cambia, el motor falla hasta corregir su archivo.
- Por n_ein, la sesión de `openai` no se abre ni se mira con una orden de sesión: n_ein pone sus opciones delante y las subórdenes de Pi (`auth …`) no valen. Se da por abierta si entre los modelos que lista están los de openai, y se entra dentro de n_ein. La lista trae modelos que un plan de ChatGPT no deja usar; el fallo lo dice al preguntar.
- Con n_ein, lo que contesta pasa por su Claude y su Pi con lo que n_ein les ponga delante (su reparto de modelos, sus avisos por la salida de errores). nubeiro quita las herramientas y de un fallo enseña una línea sin los avisos.
- Sin herramientas depende de que la orden de preguntar de cada motor las quite (`--tools ""`, `--no-tools --no-mcp`); una prueba mira las de serie. Un motor propio que no las quite es responsabilidad de quien lo escribe.
