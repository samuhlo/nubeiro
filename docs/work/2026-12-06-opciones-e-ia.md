# nubeiro · opciones, e IA con tu suscripción

Estado: en espera · Rama: opciones-e-ia · Tests: `scripts/check.sh`
Autorización: implementación de todo el plan y del actualizador (Samu, 2026-12-06: «Dale con las opciones e ia. Tambien quiero que pongas un updater en el propio nubeiro, como en el launcher de nein para que sea mas comodo actualizar, pero eso para el final»). Fusionar en `main` y publicar la 0.1.0-alpha.4 (Samu, 2026-12-06: «Creo que toca fusionar todo con main, tambien el worktree de nubeiro-emulador, y sacar una nueva version. Luego, hacemos las pruebas con el lab porque ahora no tengo acceso a ninguno»).
Objetivo: un apartado de opciones para personalizar nubeiro sin abrir archivos (quién eres, cómo se llaman las cosas, qué etiquetas llevan, qué se usa por defecto) y, sobre todo, elegir la IA desde ahí: entrar con la suscripción de Claude o de OpenAI, y elegir modelo y esfuerzo.
Siguiente: T11, con Samu: abrir un lab y hacer un enunciado de principio a fin. La IA ya está lista sin entrar en ningún sitio: `nubeiro ia motor claude` (u `openai`) y a preguntar.

Brief: `docs/design/nubeiro.md` · Pantallas: `docs/design/terminal.md` · IA: ADR 0007 · Trabajo anterior, en espera de lab: `docs/work/2026-12-06-enunciados-nuevos.md`.

## Pedidos

1. «un apartado de opciones nubeiro, para personalizar ciertas cosas, como comandos por defecto ( por ejemplo, el nombre de tags, o sufijos para las nomclaturas de tareas como samuh, o si me pide el examen, samuel_lopez ... esas cosas )» → `perfil.yaml`, `preferencias.yaml`, la pantalla de ajustes y una orden `nubeiro opciones` → cambiar el sufijo de `samuh` a `samuel_lopez` desde opciones hace que `nubeiro receta red-publica-privada --en-seco` nombre la VPC `VPC-samuel_lopez`, sin editar ningún archivo; añadir una etiqueta por defecto (`proyecto=examen`) la lleva a todo lo que se crea; volver a la identidad de antes es una orden.
2. «la mas importante, una que me permita como Pi, hacer login a mi suscripcion de OpenAI y de Claude, seleccionar el modelo y el esfuerzo» y, corregido el 2026-12-06, «Pero no puede usar la de nein ?? Si no uso ni claude ni pi ni codex si me apuras, solo uso nein y es mi herramienta principal de trabajo» → opciones · IA, `agente` en `preferencias.yaml`, `nubeiro pregunta|arreglo|enunciado|receta nueva --desde` → con la sesión que n_ein ya tiene abierta y sin entrar en ningún sitio más, desde opciones se ve si la sesión vale, se elige motor, modelo de una lista y esfuerzo; después `nubeiro pregunta hola` contesta con ese modelo, con Claude y con OpenAI. Sin sesión, las órdenes con IA dicen dónde se abre. Las de antes siguen valiendo con la línea `agente:` escrita a mano.
3. «Luego montare un lab y podras hacer las pruebas pertinentes, para ver si funciona un flujo completo» → todo lo de este trabajo y lo del anterior que espera lab → un enunciado real, de principio a fin, en Learner Lab: conectar, `nubeiro enunciado`, hoja, en seco, encargo, receta, piezas de máquina, `comprobar`, `entrar`, `llega` y `encargo limpiar` sin restos; cada tropiezo, una tarea.
4. «un updater en el propio nubeiro, como en el launcher de nein para que sea mas comodo actualizar, pero eso para el final» → la pantalla (inicio y vista de sistema), la opción `mirar_versiones`, `nubeiro actualizar` y `volver` → con una versión más nueva publicada en el canal, nubeiro lo dice al abrirse y se actualiza desde dentro con una tecla, sin salir a escribir la orden, y sigue ya en la versión nueva; sin red o sin versión nueva, no molesta ni tarda. `nubeiro actualizar` y `volver` siguen como están.

Lo que ya existe y este trabajo toca, cada cosa con sus pruebas en verde: `perfil.yaml` y `preferencias.yaml` escritos a mano siguen leyéndose igual, con sus comentarios; los patrones de nombres y las etiquetas del perfil; las etiquetas de un encargo (ganan a las del perfil con la misma clave); la línea `agente:` de ADR 0007 y las cuatro órdenes con IA; la vista de sistema (012) y el menú de ajustes.

Costuras de prueba:
- El doble de «lanzar programa»: `claude`, `pi` y `codex` son procesos, como `aws`. Entrar, mirar la sesión, listar modelos y preguntar se prueban con respuestas grabadas.
- Las opciones se prueban por la línea de órdenes sobre un hogar temporal: cambiar una opción y leer el efecto en `--en-seco`, y el archivo con sus comentarios intactos.
- Las pantallas, pintadas una vez (`-once`).
- Lo que solo confirma una cuenta de IA o de AWS de verdad va al ensayo con Samu (T9) y se apunta en su tarea.

## Decisiones

De Samu (2026-12-06):

- Hay un apartado de opciones dentro de nubeiro.
- Entre ellas, quién eres y cómo se nombra: varios sufijos guardados (`samuh` en casa, `samuel_lopez` si lo pide el examen) y los nombres de las etiquetas.
- La IA se elige desde opciones: entrar con la suscripción de OpenAI y con la de Claude, modelo y esfuerzo. Como en Pi.
- Un actualizador dentro de nubeiro, como el del launcher de n_ein; al final.
- Después de construirlo, un lab para probar el flujo completo.

Propuestas aquí, abiertas a cambio:

- **El actualizador mira solo, y se puede apagar.** Al abrir la pantalla pregunta al canal como mucho cada seis horas, sin pararla, y lo apunta; `mirar_versiones: no` lo apaga. Tras actualizar desde la vista, nubeiro se reabre en la versión nueva. En modo plano nunca pregunta: no es sitio para avisos.
- **Una ejecución recuerda su identidad.** `seguir` usa la identidad con la que se lanzó, para que lo que queda por crear no cambie de nombre a medias.
- **El motor `openai` usa los modelos del proveedor `openai` de Pi** («Sign in with ChatGPT»), que es con el que entra el launcher; es una línea de `catalogo/ia.yaml`.

- **nubeiro no inicia sesión por su cuenta: lanza un programa que ya entró, y de serie ese programa es n_ein** (corregido por Samu el 2026-12-06: usa n_ein y nada más). `claude` y `openai` van por `nein -runtime claude|pi -- …`, con la sesión de n_ein; quedan `claude-code` y `openai-pi` para los programas sueltos (`claude auth login`, `pi auth login openai`…). Mirado el 2026-12-06 en este equipo: n_ein 0.10, claude 2.1 y pi 1.8.0. Razones: es la forma de ADR 0007 (un programa, sin SDK ni claves en nubeiro); los inicios de sesión de una suscripción son del cliente oficial de cada una y cambian sin avisar, así que rehacerlos dentro de nubeiro sería mantener dos flujos frágiles y guardar tokens con código propio; y la documentación del Pi instalado lista el plan de ChatGPT entre las suscripciones con las que se entra (`openai`, `openai-codex`) pero no la de Claude, que va por Claude Code.
- **Cada motor de IA es un dato**, no código: un archivo del catálogo dice, por motor, su programa y sus órdenes para entrar, salir, ver la sesión, listar modelos y preguntar, y qué esfuerzos admite. Añadir otro (Codex CLI, uno local) es añadir una entrada. La línea `agente:` escrita a mano sigue valiendo como motor «a medida» y gana si está puesta.
- **La sesión es la de n_ein, pedida por su interfaz** (`nein -runtime`), no leyendo sus carpetas; desde una carpeta neutra (`-project`) para que no indexe la de trabajo, y sin guardar sesión. No se cierra desde nubeiro. Solo el Pi suelto (`openai-pi`) lleva sesión propia en su carpeta. — antes: «la sesión de Pi para nubeiro va en su propia carpeta», descartada por la corrección de Samu.
- **Modelo y esfuerzo se guardan en `preferencias.yaml`** (`ia: { motor, modelo, esfuerzo }`) y se pueden cambiar para una sola orden (`--modelo`, `--esfuerzo`). Sin elegir, cada motor pregunta con los suyos de serie, que Samu fijó el 2026-12-06: `opus` (Opus 5.5) y `gpt-6.2-sol`, a `medium`.
- **Sigue sin herramientas.** Elegir motor, modelo y esfuerzo no cambia ADR 0007: la IA propone, nubeiro valida y lanza quien confirma.
- **Opciones es un editor de los dos archivos que ya hay**, no un tercero. Cambia la regla «nubeiro no los vuelve a escribir»: los escribe solo cuando cambias una opción, tocando esa clave y conservando comentarios y orden.
- **Una identidad es un juego con nombre**: sufijo (`alumno`), nombre completo y etiquetas. Se guardan varias y una está en uso. Un encargo puede fijar la suya (`encargo abrir examen --identidad examen`), para que un examen no dependa de acordarse de cambiarla.
- **En la pantalla, opciones es una vista de ajustes** (015), con la forma de las demás: la lista a la izquierda y la ficha a la derecha.

Fuera de este trabajo: iniciar sesión dentro de nubeiro sin pasar por un programa; guardar claves de API en archivos de nubeiro; herramientas para la IA; otras nubes.

Pendiente de saber, se mira al construir: si Learner Lab o el examen dejan usar IA es cosa de Samu; cómo se llama cada modelo en cada motor sale de su lista, no de una tabla fija; `codex` está instalado pero no se han mirado sus opciones.

## Tareas

### B1 · opciones
- [x] T1 · Opciones en modo plano — `go test ./cmd/nubeiro -run TestOpciones` y `./internal/archivo -run "Poner|Quitar|Renombrar"`: cambiar `alumno` deja `perfil.yaml` igual salvo esa línea y el `--en-seco` de la red nombra `VPC-samuel_lopez`.
- [x] T2 · Identidades — `go test ./cmd/nubeiro -run "TestIdentidad|TestOpcionesCambiaLoDeLaIdentidad|TestSeguirUsaLaIdentidad"`: guardar `examen`, ponerla y el `--en-seco` nombra `VPC-samuel_lopez` con `proyecto=examen`; `nubeiro identidad samuh` vuelve; `--identidad` vale para una orden.
- [x] T3 · Etiquetas, patrones y valores por defecto — `go test ./cmd/nubeiro -run "TestOpcionesPoner|TestOpcionesCambiaPatrones"`: `etiquetas.proyecto examen` sale en cada `--tag-specifications` del `--en-seco`; `--renombrar` y `--quitar`; patrones y `defecto.*` llegan a la red y al servidor web en seco.
- [x] T4 · La identidad de un encargo — `go test ./cmd/nubeiro -run TestEncargo`: con `encargo abrir examen-redes --identidad examen`, el `--en-seco` nombra `VPC-samuel_lopez` aunque la identidad en uso sea `samuh`; cerrado, vuelve; reabierto, la recuerda.

### B2 · la IA, con tu suscripción
- [x] T5 · Los motores de IA como datos — `go test ./internal/ia` y `./cmd/nubeiro -run "TestIA|TestDoctorDice"`: `catalogo/ia.yaml` declara `claude` y `openai`; `nubeiro ia` dice programa, sesión y cuál se usa; `doctor` lo incluye; `agente:` a mano sigue ganando. La línea de claude, probada de verdad; la de pi espera a que Samu entre.
- [x] T6 · Entrar y salir — `go test ./cmd/nubeiro -run "TestIAEntrar|TestIASalir|TestPreguntaUsa|TestSinSesion|TestSinAgente"`: `ia entrar claude` lanza `claude auth login` en la terminal, mira la sesión y lo deja elegido; sin sesión, `pregunta` dice `SIN_SESION … entra con «nubeiro ia entrar claude»`. Entrar de verdad con el navegador: espera a Samu (T11).
- [x] T7 · Modelo y esfuerzo — `go test ./cmd/nubeiro -run "TestIAModel|TestSinMotorNoHay|TestModeloYEsfuerzo"`: con `ia modelo opus` e `ia esfuerzo high`, `pregunta` lanza `claude -p --tools "" --no-session-persistence --model opus --effort high`; `--modelo`/`--esfuerzo` valen para una orden en las cuatro; los modelos de openai salen de `pi --list-models`.

### B3 · en la pantalla
- [x] T8 · Vista de opciones (015) — `go test ./internal/pantalla -run "TestOpciones|TestLasPestanas"` y `./cmd/nubeiro -run TestLaVistaDeOpciones`: `nubeiro -once -vista opciones` pinta los apartados con su ficha; con teclas, `alumno` se cambia en su sitio, `ver_ordenes` se elige de su lista, y `n`, `r`, `d` añaden, renombran y quitan; lo cambiado queda en `perfil.yaml` igual que con la orden. Con nueve vistas, las pestañas van en ventana a 80 columnas.
- [x] T9 · IA en la vista de opciones — `go test ./internal/pantalla -run TestOpcionesIA` y `./cmd/nubeiro -run TestLaVistaDeOpcionesConLaIA`; y en una terminal de verdad (tmux): la lista de motores con su sesión, y la de modelos de claude con `f on` deja `sonnet`, `enter` lo guarda en `preferencias.yaml`. `e` (entrar con el navegador) espera a Samu (T11).

### B4 · cierre
- [x] T12 · Actualizador dentro de nubeiro — `go test ./internal/pantalla -run "TestSistemaDice|TestSistemaAlDia|TestElInicioAvisa"` y `./cmd/nubeiro -run "TestNovedad|TestVolverYReabrir"` contra un servidor de releases de prueba: sale una versión, el inicio la avisa, `u` la instala y nubeiro se reabre en ella; sin red no tarda ni insiste. Contra el canal de verdad, la vista de sistema dijo `al día · mirado hoy 20:39`. Actualizar de verdad a una versión nueva espera a que se publique la siguiente.
- [x] T10 · Documentos — `rg` de lo cambiado en README, `docs/` y la skill: guía (opciones, identidades, con IA, pantalla, instalar), `terminal.md` (nueve vistas, 012, 015, tabla de órdenes), `motores.md` (formato de `ia.yaml`), brief, glosario, ADR 0007, `distribucion.md`, AGENTS y la skill; `go test ./cmd/nubeiro -run "TestLaSkill|TestAyuda"` en verde.
- [ ] T11 · Ensayo en el lab, flujo completo — con la IA elegida y un lab abierto: un enunciado real de principio a fin, y lo que el trabajo anterior dejó esperando lab. Cada tropiezo, una tarea aquí. Pedidos: P3. Blocked by: T7 — espera: lab de Samu.

## Orden sugerido

T1 y T5 primero, que no dependen de nada. Después T6 y T7, lo que Samu pidió como más importante. Luego T2, T3, T4, y la pantalla (T8, T9) al final, cuando lo de debajo ya no cambia. T11 cuando haya lab.

## Registro

- 2026-12-06 · Petición: «Me gustaria que tuviera un apartado de opciones nubeiro, para personalizar ciertas cosas, como comandos por defecto ( por ejemplo, el nombre de tags, o sufijos para las nomclaturas de tareas como samuh, o si me pide el examen, samuel_lopez ... esas cosas ). Pero la mas importante, una que me permita como Pi, hacer login a mi suscripcion de OpenAI y de Claude, seleccionar el modelo y el esfuerzo. Monta el plan, saca version, hago clear y montamos todo esto. Luego montare un lab y podras hacer las pruebas pertinentes, para ver si funciona un flujo completo.»
- 2026-12-06 · La versión que Samu pidió sacar, la 0.1.0-alpha.3, está publicada con el trabajo de `docs/work/2026-12-06-enunciados-nuevos.md` (PR #8, `1c828b6`). Este trabajo parte de ahí: la próxima entrega es la 0.1.0-alpha.4, y `VERSION` y `bootstrap_tag` cambian juntos cuando Samu la pida.
- 2026-12-06 · Pendiente de que Samu confirme: que la IA entre con el programa de cada suscripción (Claude Code y Pi) y no con un inicio de sesión propio de nubeiro. Es la primera de «Propuestas» y condiciona T5, T6 y T7.
- 2026-12-06 · Samu: «Dale con las opciones e ia. Tambien quiero que pongas un updater en el propio nubeiro, como en el launcher de nein para que sea mas comodo actualizar, pero eso para el final». Da paso a la implementación con las propuestas tal como están (la IA entra con el programa de cada suscripción) y añade el pedido 4 (T12).
- 2026-12-06 · Mirado al construir: el Pi del launcher entra con el proveedor `openai` («Sign in with ChatGPT»), no `openai-codex`; el motor `openai` usa ese. Claude Code no tiene orden para listar modelos: sus alias van escritos en el archivo del motor.
- 2026-12-06 · Revisión antes de cerrar (`review`, de `84ae94d` a la rama): tres defectos encontrados probando y corregidos con su prueba. Ir y volver de identidad dejaba una línea en blanco más cada vez al final de `perfil.yaml`; una identidad guardada con el nombre de la de base la tapaba sin vuelta atrás; y un `perfil.yaml` enlazado (dotfiles) se cambiaba por un archivo suelto. De paso: quitar una opción en la pantalla pide `d` dos veces, y el fallo de un motor se lee también de su salida (claude dice ahí «Not logged in»).
- 2026-12-06 · Sin comprobar de verdad, y por qué: preguntar con `openai` (hay que entrar con el navegador en la carpeta de nubeiro; las órdenes de Pi están sacadas de su `--help` y de su documentación 1.8.0, y `auth check` y `--list-models` probados sin sesión); `e` en la pantalla hasta el final (mismo motivo); actualizar a una versión nueva desde la pantalla (no hay ninguna más nueva publicada: probado contra un servidor de releases de prueba, y contra el canal de verdad solo «al día»).
- 2026-12-06 · Corrección de Samu: «Pero no puede usar la de nein ?? Si no uso ni claude ni pi ni codex si me apuras, solo uso nein y es mi herramienta principal de trabajo». Cambia de dónde sale la sesión (decisión reescrita arriba) y el pedido 2; lo demás de B2 se queda. Los motores `claude` y `openai` pasan a ir por `nein -runtime`; los de antes siguen como `claude-code` y `openai-pi`. `entrar` ya no lanza nada si la sesión vale.
- 2026-12-06 · Probado de verdad tras la corrección, con el binario construido y un entorno sin nada de n_ein ni `claude` ni `pi` en el PATH: `nubeiro ia` da los dos motores con sesión abierta; `nubeiro pregunta` contesta por Claude (haiku, 2,1 s) y por OpenAI (`gpt-6-luna`, 2,9 s); la lista de sesiones de n_ein no cambia y en la carpeta de trabajo no queda nada. Deja sin efecto lo apuntado antes sobre `openai` sin comprobar. Sigue sin probar: `nein -runtime claude -- auth login` (hay sesión; no se cerró para probarlo), los motores sueltos entrando de verdad, y actualizar a una versión nueva.
- 2026-12-06 · Corrección de Samu: «Son decisiones de arquitectura y cosas para montar en la nube, minimo 6.2 sol y 5.5 opus en medio los dos, si no high, por defecto.» Cada motor lleva ahora su modelo y su esfuerzo de serie (`de_serie` en `catalogo/ia.yaml`): `opus` y `gpt-6.2-sol`, a `medium`, que es el que nombra primero; `high` queda a una orden. Interpretación mía de «si no high»: medio como partida y alto como alternativa, no al revés. Probado de verdad: con solo elegir el motor, `pregunta` contesta «Opus 5.5 (claude-opus-5-5)» en 1,4 s y, con openai, por `gpt-6.2-sol` en 2,4 s.
- 2026-12-06 · El formato de `ia.yaml` pasa de `recetas.md` a `docs/design/motores.md`: `recetas.md` va entero al agente que escribe una receta (`receta nueva --desde`) y los motores le sobraban. Lo destapó una prueba que falló tras el commit `e2736fd`, hecho con una comprobación mal encadenada; corregido en el siguiente.
- 2026-12-06 · Samu: «Creo que toca fusionar todo con main, tambien el worktree de nubeiro-emulador, y sacar una nueva version. Luego, hacemos las pruebas con el lab porque ahora no tengo acceso a ninguno.» La rama `emulador` se fusiona en esta y las dos salen juntas en la 0.1.0-alpha.4. Al juntarlas, el formato de `emulador.yaml` pasa de `recetas.md` a `docs/design/emulador.md`, por lo mismo que los motores. T11 sigue esperando lab.
