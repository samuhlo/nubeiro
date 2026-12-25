# Paridad con la última alpha Go

Referencia inmutable: `v0.1.0-alpha.9` (`fa9e99e9748800115c1bf7ef07b17f88e869bcdb`). Se construye desde su commit, nunca desde la rama:

```bash
scripts/paridad.sh                                    # todo: unos 25 minutos
scripts/paridad.sh tests/paridad/correr.test.ts -t x  # lo que se pase a «bun test»
PARIDAD=<carpeta> scripts/paridad.sh …                # reutiliza la referencia ya construida
```

**Se compara el programa de ahora con el catálogo de la 0.1.1-alpha.1** (`0817fba`), que dio lo mismo que Go. El catálogo sigue cambiando y Go rechaza las claves que no conoce (`dibuja`, desde los esquemas automáticos), así que `paridad.sh` compila una copia de `src/` con aquel catálogo, y las pruebas lo leen de `$PARIDAD/ts/catalogo`. Una receta o pieza nueva se prueba en `tests/`, no aquí.

**Diferencia con Go: los esquemas.** Go enseña el escrito a mano en cada receta; ahora salen de los pasos (Samu, 2026-12-25). Para que las vistas se sigan comparando enteras, en esa copia `antes/ver-esquema.ts` ocupa el sitio de `src/ver-esquema.ts` y enseña los de entonces. Los de ahora, el esquema al lado de los valores y la vista 017 se prueban en `tests/esquema.test.ts` y `tests/cajas.test.ts`.

Pide Bun (la versión de `package.json`), Go, `tmux` y `python3`. Compila el ejecutable de esta rama y lo compara con la referencia, cada proceso en un hogar y una carpeta vacíos, sin heredar perfiles, rutas de herramientas ni variables XDG.

La prueba de terminal usa su propio servidor tmux y compara la misma secuencia en Go y TypeScript, incluidos los ajustes de `stty` antes y después. Para abrir solo la lista y la ficha de serie: `"$PARIDAD/nubeiro-ts" -vista recetas`. Flechas, `j/k`, `g/G`, Inicio y Fin mueven el cursor; `q` o Ctrl+C cierran la pantalla. La prueba sin terminal compara el hogar sin `aws`.

En macOS, solo para la referencia Go, se compara `stty -a` sin distinguir `pendin` de `-pendin`: después de redimensionar y salir con `q` o Ctrl+C, la alpha.9 deja activo ese indicador de entrada pendiente. Se comprobó que solo cambiaba ese bit (`lflag` de `5cb` a `200005cb`). TypeScript debe restaurar `stty -g` sin excepciones en los dos sistemas.

Para ensayar el lanzador compilado sin habilitar órdenes en la CLI, desde la raíz y con el directorio temporal anterior:

```bash
mkdir -p "$PARIDAD/falso"
cp tests/aws-falso/aws "$PARIDAD/falso/aws"
bun compile tests/paridad/consulta.ts --outfile "$PARIDAD/falso/consulta"
(cd "$PARIDAD/falso" && env -i HOME="$PWD" PATH=/usr/bin:/bin AWS_FALSO_DIR="$PWD" ./consulta)
```

Repetir con `--trim` en cada plataforma. La consulta ejecuta el doble por ruta absoluta; requiere Python 3, no una cuenta. Es una prueba del lanzador por separado, no de la integración con la vista.

`seguir.test.ts` para una ejecución y la retoma con `seguir`, cruzando las dos versiones: la empieza Go o TypeScript y la sigue Go o TypeScript. Las cuatro combinaciones tienen que dar la misma salida, las mismas órdenes y el mismo estado guardado. Cubre todas las recetas de serie paradas por la mitad, un valor corregido, una hoja, un sí/no cambiado, el paso a mano, una lista y una pieza a medias, una espera cortada, nubeiro muerto a mitad de una orden, la identidad, el contexto y la región con que se lanzó, y los rechazos. Diferencias con Go: `seguir --en-seco` se rechaza, porque Go ignora la opción y **crea de verdad**; y al seguir una lista de piezas con `guarda`, Go se cae (`assignment to entry in nil map`) y TypeScript termina con cada id una sola vez. 

`limpiar.test.ts` cruza igual quién crea y quién limpia, con todas las recetas y piezas de serie, borrados que fallan, recursos que ya no existen, preguntas hasta una respuesta, ficheros secretos, confirmaciones, una receta que ya no está, un contexto que cambió de perfil y nubeiro muerto a mitad. TypeScript consulta la cuenta otra vez justo antes de borrar, al reintentar y al deshacer en pantalla: el comparador deja fuera esa consulta.

**Diferencias de seguridad al seguir y limpiar** (decididas por Samu, 2026-12-23): si el perfil entra ahora en una cuenta que no es la de la ejecución, TypeScript responde `OTRA_CUENTA` y no toca nada, también si la sesión caduca a mitad y se conecta otra; Go sigue, y al limpiar daría por borrado lo que no encuentra allí. Mientras un nubeiro tiene una ejecución en marcha o abierta en pantalla, los demás responden `EN_MARCHA`; Go lanza dos veces lo que falta. El bloqueo es un archivo `.en-marcha-<proceso>-<arranque>` en la carpeta de la ejecución: el de un proceso muerto se retira solo. Go no lo conoce, así que no protege frente a un Go a la vez. En macOS usa `/bin/ps` y está sin probar.

`bun test tests/paridad/hogar.test.ts` intercambia perfiles entre los dos ejecutables en hogares temporales, también con `XDG_CONFIG_HOME` y `XDG_STATE_HOME` aparte. Al estrenar el hogar con `opciones` o `identidad`, compara el contenido de las plantillas y los permisos de archivos y carpetas. Comprueba la selección de identidad, los rechazos sin escritura, los permisos y la conservación de comentarios y claves vecinas. Las consultas de `opciones` con `--identidad` usan la selección temporal sin guardarla; una escritura sigue cambiando la identidad persistente como en Go. Para las opciones de IA compara cambios de motor, modelo y esfuerzo con programas simulados en el PATH temporal. No inicia sesiones ni envía preguntas. Compara la vista 015 sin terminal y recorre con tmux la edición, cancelación, validación, elección, alta, cambio de nombre y doble confirmación de borrado. Los selectores y el estado de sesión de IA están en `opciones-vistas.test.ts`.

`hogar.test.ts` también superpone recetas propias, borradores y variantes externas sobre el catálogo de serie. Contrasta nombres, colisiones y copias rotas sin ejecutar pasos. La pantalla usa la agrupación de las preferencias; la orden `recetas` sigue partiendo del tema.

`fase-b.test.ts` compara el documento de `receta leer` para cada carpeta de recetas y cada pieza YAML de serie, incluida la expansión de sus pasos. En tmux se abre la vista 008 con `l`, se recorren sus páginas y se vuelve a la lista. Con `aws` ausente se contrasta el aviso; con el doble se prueba la lectura, no el estado del contexto ni las acciones de editar, exportar o ejecutar.

`fase-b.test.ts` contrasta también `receta comprobar` para todo el catálogo, cada receta y pieza de serie, un nombre ausente y una referencia con ruta. `hogar.test.ts` compara el estreno del hogar y los avisos y errores por línea de recetas propias, variantes externas, borradores, piezas, ficheros enlazados entre sí, recursos, listas, tarifas y simulacros. La validación no lanza las órdenes que lee. Para el proveedor y el emulador propios compara también servicios repetidos o ausentes, campos obligatorios, tipos, claves desconocidas, equipo, programas y clase del emulador. Una definición propia del emulador puede cambiar título, región, puerto, memoria, reposo, siembra y espera de la salud. El plan en seco contrasta el puerto, la región y los límites con Go. Si cambia el equipo, las órdenes o los ficheros, se rechaza la definición antes de lanzar procesos: comprobar un archivo no autoriza a ejecutar sus programas ni a cambiar de equipo.

`yaml.test.ts` compara el diagnóstico de archivos rotos: un caso por cada forma de YAML incorrecto o dato de otro tipo, y 300 roturas al azar, con semilla fija, de recetas, piezas, recursos y tarifas de serie. `src/yaml.ts` y `src/jmespath.ts` son ports de las librerías que usa Go, para dar la misma línea, la misma razón y el mismo dato. Los resultados de `jmespath.json` salen de `go-jmespath` v0.4.0. Comprueba también `perfil.yaml`, `preferencias.yaml`, `contextos.yaml` e `ia.yaml`: una errata se dice con su línea y no se toca el archivo, y cambiar, quitar o renombrar una opción deja el mismo texto que Go, también a través de un enlace. **Diferencia de seguridad:** un contexto guardado con el perfil vacío o que empieza por guion se rechaza; Go lo usa. Única diferencia aceptada al leer: al citar un texto largo, Go puede cortar una letra con tilde por la mitad.

`receta.test.ts` prepara todas las recetas, variantes y piezas en las dos versiones: en seco, en JSON, la hoja y el guion, y también `receta-rara/`, que junta lo que las de serie no usan. Compara valores que valen y que no, preguntas, confirmaciones, sesiones caducadas y el emulador. Diferencia con Go: una hoja con un texto de varias líneas lo escribe entre comillas; Go mete el comentario dentro del texto y al releerla cambia.

`correr.test.ts` ejecuta todas las recetas, variantes y piezas en las dos versiones contra programas de mentira, y compara la salida, las órdenes en el orden en que salen, `ejecucion.json`, `ordenes.sh`, los ficheros escritos y sus permisos. Solo se normalizan las horas y la carpeta temporal. Hay casos aparte para lo que guarda un paso y usa el siguiente, las piezas, las esperas, los secretos, los pasos a mano, la sesión que caduca a mitad (con y sin terminal) y el emulador. Go sigue y limpia lo que TypeScript deja a medias. `casa.ts` monta cada casa desechable. El `AWS_FALSO_FALLA` del doble no escribe el error como AWS CLI y sale sin código: para probar un código se usa un guion propio. **Diferencia de seguridad:** en el emulador, TypeScript rechaza también `aws configure`, `sso`, `login` y `logout`, y una orden con su propio `--endpoint-url`; Go las lanza. En los dos, un programa declarado por una receta propia que no esté en `no_lanza` sí se lanza.

`vistas.test.ts` conduce las vistas en las dos versiones con las mismas teclas y compara la pantalla entera tras cada una, en varios tamaños: inicio, ayuda, recetas, acciones, comprobar y calculadora como listas, los valores (003), lo que va a crear (004) y leer (008), con cuenta real, sin sesión y sin `aws`. Comprueba también las variantes guardadas. `conducir.ts` es el conductor: compara el texto y también el color de cada letra. Una máquina de CI puede ir lenta: si la tecla siguiente depende de algo que tarda, espéralo con «=texto», no con el reloj. Si la referencia no hace caso a una tecla o se queda en blanco y TypeScript no, la escena se repite hasta cinco veces y sale «[otra vez]»: una diferencia de verdad falla igual. Diferencias con Go, que falla en las tres: calcula el plan dos veces a la vez, y entonces la 004 a veces se cae (la escena se repite) o cuenta un paso de menos (la prueba falla: repítela y compara con `--en-seco`); no deja elegir la primera variante que guardas en una receta que no traía ninguna; y pierde las teclas que llegan mientras abre una receta.

`calculadora.test.ts` compara los cálculos y las tarifas: cifras, cuentas, informe, tramos y franquicias de una tarifa propia, lo que se pide a la nube, la copia que se escribe y la vista 006 de un cálculo. Con su visor se prueba también que ctrl+c, con la terminal cedida a otro programa, no cierra nubeiro. Go calcula en `calculos/.trabajo` y TypeScript en memoria. Diferencias aceptadas: al escribir una tarifa actualizada, TypeScript conserva las líneas en blanco y baja a la línea siguiente un comentario puesto al lado de una clave con más claves dentro; un cálculo que falla no escribe informe.

`ejecutar-vistas.test.ts` lleva una ejecución por las vistas 005 y 006 en las dos versiones: arreglo, reintento, salto, pausa, paso a mano, espera, sesión caducada, cuenta real, copiar los ids, abrir la consola y ver las órdenes. Compara cada pantalla y, al final, lo guardado y lo lanzado. El giro y los segundos se normalizan. Incluye deshacer lo creado (`d`), con su confirmación. Solo en TypeScript se prueba que, si la terminal se cierra a mitad, acaba la orden en curso, la apunta y no lanza más, y que cerrar mientras se prepara el plan no crea nada. Diferencias con Go: a veces deja girando un paso ya hecho, al reintentar cuenta segundos negativos, abre vacío el valor que hay que corregir hasta la siguiente tecla y no dice nada si falta el programa de `PAGER`.

`comprobar.test.ts` compara `comprobar` con todas las recetas, variantes y piezas de serie, contra nada montado y contra lo que dejó una ejecución de cada versión, y `ejecuciones`. `historial-vistas.test.ts` conduce las vistas 009 y 010 sobre ejecuciones hechas por Go: ficha, detalle, seguir, comprobar, órdenes y limpiar. **Diferencia de seguridad:** si limpiar no llegó al final, `seguir` responde `A_MEDIO_LIMPIAR`; Go sigue y deja la ejecución «hecha» con recursos ya borrados. Si otro nubeiro cambia la ejecución mientras se confirma el borrado, la pantalla vuelve a enseñar lo que se borra. Por qué no vale una expresión lo dice cada versión con sus palabras. Fallo de Go que se conserva: en el emulador, una comprobación con una pieza que no se lanza allí sale «mal» en vez de «a mano».

`explorar.test.ts` compara `ver` con todos los tipos de recurso de serie y uno propio, en texto y en JSON, y `etiquetar`, `borrar`, `pieza` y `orden`. `explorar-vistas.test.ts` conduce la vista 007: tipos, lista, un recurso, saltos, regiones, etiquetas, borrado, acciones y entrar. `entrar.test.ts` compara los argumentos de ssh y scp, los permisos de la clave, su huella y cada rechazo; los dos programas son de mentira. Diferencias con Go: un id con espacios es un solo argumento, y Go lo parte, así que `borrar maquina "i-1 i-2"` le daría dos máquinas a la orden; `ver <tipo> ""` se rechaza en vez de preguntar por todos; una acción lanzada desde el explorador cae en la región que se está mirando, y Go la lanza en la del contexto; y sobre un recurso que no se ha podido ver no se actúa.

`encargo.test.ts` cruza las dos versiones: uno abre el encargo y el otro lanza, comprueba, exporta y limpia. Diferencias con Go: un encargo abierto que no se deja leer para la orden, y Go lanza sin sus etiquetas ni su identidad; una identidad del encargo que ya no está se puede guardar sin cerrarlo; y una etiqueta que el encargo cambia sale una vez en `opciones`, con su valor. Comportamiento de Go que se conserva: `seguir` pone las etiquetas del encargo abierto ahora, aunque la ejecución sea de otro.

`practicas.test.ts` compara los simulacros (enunciado, corrección y solución) y `llega`, que no crean nada.

`ia.test.ts` pregunta a programas de mentira: motores, sesión, modelos, esfuerzo, `pregunta`, `arreglo` y `enunciado`, con la misma petición letra a letra y sin herramientas. `opciones-vistas.test.ts` recorre la 015 entera, con el apartado de ia. Única diferencia: Go vuelve a mirar el contexto al pedir la corrección de una hoja.

`propias.test.ts` y `propias-vistas.test.ts` crean, editan, fijan y quitan recetas, a mano y con una ia de mentira, dentro y fuera de herdr. Lo que se manda a la ia se compara entero menos el documento del formato, que ha cambiado. Dos diferencias: crear una receta con el nombre de otra que no se lee se rechaza (Go la pisa), y una pieza de serie se copia a `piezas/` con los ficheros que nombra (Go copia la carpeta entera como si fuera una receta y abre un archivo que no existe).

`conectar.test.ts` usa datos ficticios y un programa local para comparar el pegado, el inicio de sesión simulado, las comprobaciones y los fallos sin revelar lo pegado. Contrasta la identidad y la cuenta que extrae el proveedor propio, el motivo en claro de cada rechazo, las respuestas que no son JSON, la duración de la clase y un perfil que hay que reponer. Solo se normaliza la fecha de conexión. En tmux se comprueba que la entrada no hace eco de los valores y que la terminal se restaura. El doble registra los argumentos en su hogar desechable: nunca le des credenciales reales.

`contexto-vistas.test.ts` conduce la vista 001 entera en tres tamaños: recorrer, ver órdenes, elegir, crear, pegar, iniciar sesión y quitar; y que un bloque que falla no se enseñe hasta que se puede pegar otro. Diferencias con Go: de una línea pegada que no se reconoce no asoma nada, y Go la enseña entera; un bloque pegado con retornos de carro se parte en líneas, y Go lo junta en una; si el inicio de sesión falla se dice qué orden y con qué salida, y Go solo dice «exit status 1»; y no se puede elegir un emulador que nunca se arrancó, que Go apunta como actual sin que exista.

`entrega.test.ts` compara `doctor`, `instalar`, `actualizar`, `volver`, `desinstalar`, `novedades`, la vista 012 y el aviso del inicio contra un servidor de este equipo que publica binarios de mentira: canales, versiones que no valen, descargas torcidas, sin red, redirecciones, AWS CLI desde un zip oficial falso y los que intentan salir de su carpeta. `doctor` no crea nada. Diferencia con Go: se avisa si `~/.local/bin` no está en el PATH; Go lo añade antes de mirarlo y no lo dice nunca. `reversible.test.ts` hace el camino de quien usa nubeiro con los dos ejecutables de verdad: instalar Go, actualizar a TypeScript, volver y actualizar otra vez, con una ejecución a medias que pasa de una versión a otra y se limpia desde Go sin crear ni borrar nada dos veces.

`agente.test.ts` mira nubeiro como un agente de fuera: la skill solo nombra órdenes y opciones que existen, y una práctica entera, con un fallo a mitad y su arreglo, da lo mismo la conduzca quien la conduzca.

`auditoria.test.ts` recorre la vida entera de cada receta, variante y pieza de serie (ejecutar, comprobar, limpiar), creando con una versión y limpiando con la otra: tiene que acabar bien y no dejar nada. `heredadas.test.ts` saca las recetas, piezas, recursos y tarifas escritos dentro de las pruebas de Go, con cada variación que esas pruebas hacen de ellos, y pasa cada una por los dos ejecutables: más de trescientos casos.

La vista 001 se contrasta también con `-vista contexto` en los dos grupos y con el emulador sin arrancar. En `emulador.test.ts`, tmux pulsa `a` y `x` sobre una cuenta y sobre el emulador. Comprueba el progreso de construcción y de salud, la cabecera actualizada, las órdenes sin claves con `v`, la selección al volver y los pasos que siguen visibles si falla la siembra. La prueba de terminal comprueba también la orden de identidad, el aviso al intentar quitar un fijo y la selección con `enter`. En el mismo recorrido se crea un temporal, se rechaza un bloque incompleto, se repite el pegado con `r` y se quita con dos pulsaciones de `d`. El inicio de sesión SSO se prueba con el doble en modo plano y desde la vista, incluida la recuperación de la terminal al volver y salir.

`contexto.test.ts` usa exclusivamente perfiles de prueba en hogares desechables y `tests/aws-falso`. Compara las órdenes de consulta, sesiones, selección en ambas direcciones, enlaces, permisos y retirada de perfiles compartidos. No uses `contexto quitar` con perfiles reales. **Diferencia de seguridad:** si falla `configure list-profiles`, Go alpha.9 puede considerar desaparecido un perfil fijo y borrar su sección. TypeScript rechaza la operación; tampoco borra la sección de un perfil fijo si el listado tiene éxito pero sale vacío. La referencia publicada no se ha modificado.

`contexto.test.ts` compara el origen de los perfiles y la clasificación de temporales del proveedor propio en modo plano y en la vista 001, y también cómo lee la cuenta, los errores y el entorno de cada orden. Un estado desconocido dice su motivo en castellano. El entorno propio no puede cambiar el destino del emulador. Una clase propia marcada como emulador recibe la misma guardia que la de serie; ni cambiar la consulta del destino ni quitar la marca en una copia de la clase de serie permite saltársela.

`proveedor.test.ts` sustituye el proveedor entero y compara `contexto`, la vista 001, `conectar` y `contexto quitar`: programa, consultas de perfiles, clases, inicio de sesión, escritura y retirada de credenciales, opciones añadidas, un archivo roto y otro nombre de proveedor. **Diferencia de seguridad:** en Go, un contexto de emulador también sigue al proveedor propio. En TypeScript usa siempre el programa, las órdenes y las opciones de serie; la guardia lo reconoce por su perfil aunque cambien el nombre del proveedor o la forma de escribirlo. Además, sus órdenes no pasan por el proxy del entorno, y ninguna orden propia de conexión puede nombrar un perfil distinto del que se conecta.

Para el emulador, `contexto.test.ts` contrasta IPv4, IPv6 y `localhost`. Comprueba además que ni un alias del mismo perfil pueda consultar la cuenta si la dirección es ambigua, el perfil devuelve dos destinos o el entorno de AWS CLI sustituye o ignora el destino configurado. Son rechazos de seguridad de TypeScript, no una garantía de la alpha Go. `lanzar.test.ts` prueba la guardia que usan la sesión y la siembra con procesos aislados: perfil separado o con `=`, perfiles incompatibles, sustitución del destino, caducidad de la comprobación, cambios en `contextos.yaml` y rechazo de `curl`, `ssh`, `scp` y `docker` en el contexto de emulador. Comprueba también que las órdenes de una cuenta siguen pasando.

`emulador.test.ts` contrasta los planes `--en-seco` con la referencia, incluidos el túnel, el perfil, las claves ocultas y la siembra. En seco, los dobles del PATH delatan cualquier lanzamiento. Para `estado` y `parar` se comparan los argumentos, el guion enviado a ssh, la consulta de salud en loopback, la sesión, los fallos y los archivos que quedan en un hogar temporal. Para `arrancar` y `vaciar` se comprueban también la construcción de la imagen, la apertura del túnel, la espera del certificado, la escritura del perfil con claves ocultas, la siembra y el contexto guardado. La prueba que agota la espera tarda un minuto: 30 segundos por ejecutable. No se ejecutan los guiones recibidos ni se conecta con el homelab. 

Un contexto de emulador no lanza `aws configure`, `sso`, `login` ni `logout`: podrían llevar el perfil a otro destino o salir de este equipo, y la guardia de Go solo mira el destino. Se vetan en `no_lanza` de `proveedor.yaml`, y una siembra propia que los use se rechaza antes de conectar.

Hay dos diferencias de seguridad respecto a Go: antes de reponer un perfil ya conocido, TypeScript comprueba también que todavía sea local y rechaza el arranque si no puede listar los perfiles. Además, aunque el contexto no esté guardado todavía, comprueba el destino recién escrito antes de sembrar o consultar la cuenta. El comparador exige esa consulta adicional, no la descarta.

Diferencias de seguridad con Go: `estado` comprueba el destino incluso antes de guardar el contexto y aísla la consulta local de salud de proxies y preferencias de curl. `parar` rechaza la retirada de archivos a través de una carpeta enlazada y avisa si falla el cierre del túnel en vez de darlo por cerrado.

## Inventario de contratos

Cada garantía se identifica por **paquete y nombre** de prueba en el tag (hay nombres repetidos entre paquetes). La tabla asigna sus fuentes por familia, no da por probada la implementación nueva. Incluye los subcasos de cada prueba. Para obtener la lista exacta de las 658 declaraciones, opciones de cada orden y teclas de cada vista sin mantener una copia de Go:

```bash
git grep -n '^func Test' v0.1.0-alpha.9 -- '*_test.go'
git grep -nE 'NewFlagSet|\.(String|Bool|Int|Var)\(' v0.1.0-alpha.9 -- cmd/nubeiro
git show v0.1.0-alpha.9:docs/design/terminal.md
```

En cada fila se compara también el rechazo de entradas inválidas y la ausencia de efectos tras un rechazo. Las pruebas sin otra indicación son las de `cmd/nubeiro` del tag, por nombre de archivo sin `_test.go`. Los paquetes se refieren a `internal/`. Los casos transversales se comprueban en cada familia afectada, no solo en el primer uso.

| Tarea | Entrada y efecto que conservar | Pruebas Go de referencia |
|---|---|---|
| T02–03 | `version`, `-version`, `--version`, `ayuda`, `-h`, `-help`, `--help`, orden desconocida, `recetas --json` | main, version, json |
| T04, T08 | Sin orden, `-vista`, `--vista`, `-once`, `--once`, inicio 000, ayuda 013, navegación, marca, terminal y modo plano | main, pantalla; paquetes pantalla, marca, plano |
| T05 | Procesos, códigos, flujos y cancelación | paquete orden |
| T07, T16–17 | Intercambiar ejecuciones pausadas entre versiones, continuar y deshacer | ejecutar, tramos; paquete ejecucion |
| T09 | `recetas`, `receta`, `piezas`, `buscar`, vistas 002 y 008, catálogo propio y de serie | buscar, receta, fuente_receta, json; catalogo y paquete archivo |
| T10 | `opciones`, `identidad`, vista 015, perfil y preferencias, hogares XDG | opciones, identidad; paquetes hogar, clave y archivo/editar |
| T11 | `contexto`, `conectar`, vista 001 y perfiles de AWS CLI | contexto, conectar; paquete contexto |
| T12 | `emulador`, aislamiento de contexto y túnel | emulador; archivo/emulador, contexto/emulador y pantalla/emulador |
| T13 | `receta`, valores, hojas, variantes, guion, vistas 003 y 004 | hoja, receta, ejecutar; paquetes valores y guion |
| T14 | `coste`, `tarifa`, vista 014 y cálculo sin ejecución | tarifa, pantalla; paquetes calculo, ejecucion/calcula |
| T15–17 | `receta`, `seguir`, `limpiar`, vistas 005, 006 y 010, regiones, errores y recuperación | ejecutar, tramos, json, identidad; paquetes orden y ejecucion |
| T18 | `ejecuciones`, `comprobar`, vistas 009 y 010, informes | cronologia, comprobar, json; paquetes comprobar y documento |
| T19–21 | `ver`, `pieza`, `etiquetar`, `borrar`, `orden`, `entrar`, `copiar`, vistas 007 y 011 | ver, acciones, basesdatos, dentro, orden, entrar; paquete explorar |
| T22 | `encargo`, lotes, identidad y recursos creados | encargo |
| T23 | `llega`, `enunciado`, `simulacros`, `simulacro` | llega, enunciado, simulacro |
| T24 | `ia`, `pregunta`, `arreglo`, motores sin herramientas | ia, agente; paquetes ia y pantalla/opciones_ia |
| T25 | `receta`, `_editar`, vista 016, borradores y editor | nueva, editar, editor, borrador; paquete pantalla/nueva |
| T26 | `skill`, consumidor externo, filas y JSON por línea | skill, json; `skills/nubeiro/SKILL.md` |
| T27–31 | `doctor`, `instalar`, `actualizar`, `novedades`, `volver`, `desinstalar`, vista 012, caché y enlace | main, entrega, novedad; paquetes doctor, entrega, pantalla/novedad y `scripts/installer-e2e.sh` |

T32 cruza los resultados con el inventario del tag, incluidos los casos de varios paquetes. T34–37 verifican los binarios instalados y la matriz de recetas; las pruebas locales no sustituyen esa evidencia.
