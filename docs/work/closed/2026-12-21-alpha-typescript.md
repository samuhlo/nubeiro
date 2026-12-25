# nubeiro · primera alpha en TypeScript

Estado: cerrado · Rama: feat/alpha-typescript (integrada en `main` con la PR #15) · Tests: comparación de ejecutables, terminal, Bun, controles de Go e instalación de extremo a extremo
Autorización: implementar la migración, probarla en el emulador, en la cuenta del instituto y en un Learner Lab, e integrar, etiquetar y publicar la 0.1.1-alpha.1 («Venga, haz lo necesario para publicar todo», 2026-12-24).
Objetivo: sustituir el ejecutable Go por uno en TypeScript compilado con Bun que se instale, se maneje y permita seguir trabajando igual que la alpha actual, incluida la vuelta atrás.
Siguiente: nada de este trabajo. Publicado en la 0.1.1-alpha.1.

## Pedidos

- P1 · «lanzar la nueva version alpha en typescript» → un único ejecutable de nubeiro por plataforma, con catálogo y skill dentro, sin delegar funciones en Go ni exigir Bun, Node o Go instalados. Probar desde una carpeta vacía en Linux amd64 y macOS arm64, instalar de cero, actualizar desde la alpha anterior, volver y actualizar otra vez. Verificar los adjuntos publicados y el canal preview.
- P2 · «que funcione todo igual que en la version actual» → la referencia es `v0.1.0-alpha.9` (`fa9e99e`), no solo la ayuda. Inventariar órdenes, alias, opciones, combinaciones rechazadas, vistas, atajos, consumidores, archivos y efectos observables. Vincular cada caso a una tarea, la prueba de referencia y el resultado en TypeScript. Cero casos sin cubrir o diferencias sin resolver antes de publicar.

### Cómo demostrar la paridad

- Usar dos ejecutables y hogares temporales separados, con las mismas entradas y sin los directorios XDG del usuario. Congelar respuestas, reloj e identificadores donde proceda. Comparar stdout y stderr por separado, espacios, JSON por línea, códigos 0/1/2, argumentos y orden de los procesos, archivos y permisos. Solo normalizar diferencias inevitables identificadas individualmente, como versión y rutas temporales. Conservar pruebas negativas: una orden rechazada no produce efectos.
- Partir de las 658 declaraciones de pruebas Go, del despachador, los guiones, la skill, las vistas 000–016 y las que aparezcan en el código. Cada garantía recibe prueba externa o equivalente de módulo; no basta con contar pruebas. Contrastar las vistas deterministas y conducir una pseudoterminal con las mismas teclas, tamaños, interrupciones y comprobaciones de restauración. Revisar visualmente las diferencias antes de aceptarlas.
- Comparar también versiones en serie sobre una misma copia de estado: Go → TypeScript → Go y al revés. No usar credenciales reales en capturas. Repetir con fallos entre pasos y durante la limpieza. Verificar que no se repiten creaciones ni se borran recursos ajenos.
- Usar primero `tests/aws-falso`, dobles de programas y servidor local de entregas. Nunca comparar dos motores lanzando la misma operación real. Ensayar después, con permiso, en el emulador solo en `macmini` y en una cuenta de pruebas acotada. Registrar receta, variante, resultado, comprobación y limpieza. Un ensayo falso o emulado no acredita una receta en AWS. No ocultar bloqueos por permisos o por limitaciones conocidas del emulador.

## Decisiones

- Entrega elegida: `0.1.1-alpha.1` en preview. Alinear ahora VERSION y el instalador; comprobar de nuevo en T34. Si hay otra entrega Go antes, actualizar la referencia e incorporar las diferencias. Conservar intactos los tags y adjuntos anteriores.
- Desarrollar en paralelo al Go de referencia, no dos programas instalados permanentemente. Mantener Go operativo hasta demostrar paridad. Cerrar cada tarea con pruebas, documentación afectada y un commit. Empezar cada comportamiento por una prueba que pase en Go y revele su ausencia o diferencia en TypeScript. Mantener un informe acumulativo de casos pendientes, no una segunda lista de tareas.
- TypeScript estricto y Bun fijado con dependencias bloqueadas. Separar el motor de las dos interfaces. Mantener el proveedor como datos y cada operación de nube como proceso `aws`, sin SDK. Conservar los formatos de configuración y estado, sin conversión irreversible ni escritura simultánea de los dos motores. No rediseñar pantallas, añadir funciones ni corregir comportamientos históricos a escondidas.
- Probar AOT y OpenTUI antes de extender la pantalla. Compilar en cada destino; medir tamaño, arranque y memoria en el ejecutable real. Usar recorte solo si pasa los mismos controles. Si falla AOT, comparar con JIT para diagnosticar; no cambiar el objetivo de entrega ni quitar una plataforma sin acordarlo. La [investigación](../../research/2026-12-21-bun-compile.md) no demuestra todavía la compatibilidad de la pantalla.
- Mantener las comprobaciones existentes mientras haya Go. Antes de retirarlo, trasladar sus garantías a los controles de TypeScript y conservar la referencia reproducible desde el tag. Revisar especialmente perfiles, datos, concurrencia, confirmaciones, contratos de agentes y distribución. Una diferencia de seguridad bloquea el avance aunque la referencia también falle.
- La [distribución](../../distribucion.md) conserva canales, nombres de adjuntos, sumas, procedencia y publicación de los mismos bytes comprobados en la matriz del tag. El instalador puede elegir preview si no hay estable: la alpha no es un entorno aislado. La candidata interna no se publica hasta superar todas las puertas y contar con la petición expresa de Samu.

## Tareas

### A · Demostrar viabilidad antes de trasladar el motor

- [x] T00 · Fijar 0.1.1-alpha.1 en versión e instalador — build-release e installer-e2e con el binario Go: 11 pasos en Linux amd64.
- [x] T01 · Fijar la referencia — scripts/check.sh pasó en fa9e99e; [inventario](../../../tests/paridad/README.md) contrastado con 45 entradas del despachador, 17 vistas y 658 declaraciones de pruebas.
- [x] T02 · Comparar ejecutables — `bun check` y 4 pruebas con diferencias deliberadas
- [x] T03 · Primera consulta en TypeScript — bun check y bun run paridad: 14 pruebas con AOT Linux, versión, ayuda y alias, errores y las 13 recetas de serie en JSON idénticas a Go.
- [x] T04 · Primera pantalla — 24 pruebas con Bun y AOT: vista única idéntica en hogar sin aws, recorrido de lista y ficha en tmux 110×32 → 56×25 → 110×32, terminal restaurada con q y Ctrl+C en Go y TypeScript.
- [x] T05 · Primera orden cancelable — 3 pruebas con bun test y bun test --aot: consulta STS falsa, rechazo 254, cancelación antes y durante la orden con comprobación del PID. Sin exponer órdenes libres desde la CLI.
- [x] T06 · Probar los dos destinos — Linux amd64 y macOS arm64, AOT normal y recortado: 24/24 por combinación, bun check y consulta STS falsa del lanzador compilado aparte con PATH mínimo.
- [x] T07 · Ensayar la vuelta temprana — Go alpha.9 pausó una receta con AWS falso

### B · Recuperar la experiencia local y los límites de seguridad

- [x] T08a · Entrada y navegación compartida — diez comparaciones sin terminal y recorrido recetas → inicio → ayuda → inicio → recetas en tmux contra Go.
- [x] T08 · Inicio y navegación — todas las vistas tecla a tecla y color a color contra Go, incluida la 001 (`contexto-vistas.test.ts`). En macOS lo mira la matriz (T31)
- [x] T09a · Listas y búsqueda — 22 comparaciones de fase B, catálogo propio y borrador en hogar temporal y 7 pruebas de terminal con filtro y cambio de agrupación.
- [x] T09b · Leer recetas y piezas — comparación de los 14 documentos de receta y 107 de pieza de serie con Go y navegación por la vista 008 con tmux
- [x] T09c · Prioridad y variantes de las recetas — 21 aserciones contra Go con colisiones, copias rotas, variantes externas, borradores y preferencias de agrupación válidas e inválidas.
- [x] T09d · Comprobar el catálogo en modo plano — 124 comparaciones de `receta comprobar` con Go y 19 aserciones sobre archivos propios
- [x] T09e · Comprobar proveedor y emulador propios — 12 contrastes con Go para claves, servicios, clases, programas, equipo, tipos, puertos y campos obligatorios.
- [x] T09f · Diagnósticos de YAML — 25 pruebas de hogar, 235 aserciones; 13 archivos mal formados contrastados en una pasada con la referencia, incluidos varios errores en el mismo archivo.
- [x] T09g · Parámetros del emulador propio — 13 pruebas y 57 aserciones de vista, planes con puerto, región, memoria y reposo y rechazos sin procesos. Se bloquean equipos, programas y ficheros distintos.
- [x] T09h · Contextos del proveedor propio — 4 casos y 22 aserciones de origen, clasificación de temporales en modo plano y vista 001 y guardia inalterable ante cambios de clase o de destino.
- [x] T09i · Identidad, errores y entorno del proveedor propio — 489 pruebas de paridad y tipos correctos; 60 contrastes sueltos de respuestas y errores sin diferencias
- [x] T09j · Órdenes del proveedor propio — 20 proveedores propios contrastados con Go en cuatro entradas; 15 protecciones anuladas una a una y todas detectadas; suite de paridad, tipos y scripts/check.sh correctos
- [x] T09k · Leer YAML y JMESPath con las reglas de Go — 8.791 archivos rotos y 48.386 expresiones al azar contrastados con Go
- [x] T10e · Configuración con erratas — 583 pruebas de paridad, tipos y scripts/check.sh correctos; 459 lecturas de archivos con erratas y 15.000 cambios de opciones al azar sin diferencias con Go
- [x] T09l · Siembra y espera propias del emulador — 594 pruebas de paridad, tipos y scripts/check.sh correctos
- [x] T09m · Vista 011 — pantallas idénticas a Go tras cada tecla en cuatro tamaños; suite de paridad, tipos y scripts/check.sh correctos
- [x] T09 · Catálogo completo — cerrada con T09a–T09m; las escrituras van con quien las usa: variantes en T13, tarifas en T14, copiar recetas en T25
- [x] T10a · Opciones e identidades en modo plano — 12 comparaciones en fase B y 5 pruebas de hogar con vuelta a Go, XDG, permisos, comentarios y rechazos sin escritura.
- [x] T10b · Estrenar el hogar con opciones e identidad — tres pruebas contra Go: plantillas, carpetas y permisos XDG, rechazo de `--mal` sin crearlas y perfil previo sin etiquetas conservado con su JSON.
- [x] T10c · Selección por orden y sintaxis de opciones e identidad — 85 pruebas de paridad, incluidas 16 combinaciones adicionales y cuatro consultas sobre el mismo perfil sin persistir la selección.
- [x] T10d · Opciones de IA en modo plano — 67 aserciones con Go y programas simulados
- [x] T10 · Opciones e identidades — comparación directa de la vista 015 y recorrido en tmux en ambos ejecutables
- [x] T11a · Consultar, elegir y quitar contextos en modo plano — pruebas con AWS falso, intercambio Go ↔ TypeScript, permisos, perfil compartido y rechazo de borrado de un perfil fijo aunque falle o salga vacía la lista.
- [x] T11b · Conectar en modo plano — ocho secuencias con el programa falso, cinco contrastes de argumentos y ausencia de aws, pegado en tmux sin eco de secretos y restauración en los dos ejecutables.
- [x] T11c · Vista 001 — comparar salida y órdenes de dos hogares y navegar con tmux, elegir, mostrar la orden y rechazar la conexión al emulador y la retirada de un fijo.
- [x] T11 · Contextos — T11a–c y recorrido en tmux en ambos ejecutables
- [x] T12a · Guardia de consulta del contexto — 10 casos y 46 aserciones: IPv4, IPv6 y localhost contra Go; ni una consulta de cuenta con destinos ambiguos, externos o anulados por el entorno, incluido un alias del perfil.
- [x] T12b · Emulador en seco — 13 comparaciones con Go de planes, opciones y ausencia de ssh, sin ejecutar programas ni escribir en el hogar.
- [x] T12c · Estado y parada en modo plano — 55 pruebas de emulador, contextos y lanzador con 317 aserciones
- [x] T12d · Arrancar y vaciar en modo plano — contraste con Go de imagen, túnel, espera agotada, perfil, siembra, contexto y fallos con dobles. Comprobados permisos 0600 y conservación del contexto elegido.
- [x] T12e · Emulador en la vista 001 — tmux en Go y TypeScript: 28 aserciones de progreso, cuenta actualizada, órdenes ocultando claves, selección, parada y fallo parcial.
- [x] T12 · Guardia y emulador — 84 pruebas dirigidas y 512 aserciones de contexto
- [x] T13a · Preparar en modo plano — en seco, JSON y hoja idénticos en 138 recetas, variantes y piezas, y en 2.500 combinaciones al azar de una receta que lo usa todo
- [x] T13b · Guion — 138 guiones idénticos a los de Go y 430 más con valores al azar
- [x] T13c · Vistas 003 y 004 — la misma pantalla que Go tras cada tecla en varios tamaños, con cuenta real, sin sesión y sin aws; más de 3.000 teclas al azar
- [x] T13 · Preparar una receta — cerrada con T13a–T13c; en Go el dato de un recurso también se escribe a mano: la lista de la cuenta que dice terminal.md no existe
- [x] T14 · Calculadora — `calculadora.test.ts`: cifras, informes, tarifas y vista 006 iguales que Go; no deja ejecuciones

### C · Ejecutar, seguir y limpiar sin perder trabajo

- [x] T15a · Ejecutar en modo plano — `correr.test.ts`: 136 recetas, variantes y piezas iguales que Go; Go sigue y limpia lo que deja TypeScript
- [x] T15b · Vistas 005 y 006 — `ejecutar-vistas.test.ts`: 12 recorridos en tmux, con lo guardado y lo lanzado iguales que Go
- [x] T15 · Primera ejecución completa — T15a y T15b
- [x] T16 · Seguir — `seguir.test.ts`: las recetas de serie y los casos de corte, empezando y siguiendo en cualquiera de las dos versiones, con salida, órdenes y estado iguales
- [x] T17 · Limpiar — `limpiar.test.ts` y `ejecutar-vistas.test.ts`: recetas y piezas de serie, fallos, cortes y deshacer en la vista 005, iguales que Go creando y limpiando con cualquiera de las dos versiones
- [x] T18 · Historial y comprobaciones — `comprobar.test.ts` e `historial-vistas.test.ts`: recetas, variantes y piezas contra nada y contra lo que dejó una ejecución, y las vistas 009 y 010
- [x] T19 · Explorador — `explorar.test.ts` y `explorar-vistas.test.ts`: los 38 tipos de serie, uno propio, lo mío y la vista 007
- [x] T20 · Acciones — `explorar.test.ts` y `explorar-vistas.test.ts`: piezas, orden libre, etiquetar y borrar, con la misma salida y las mismas órdenes que Go
- [x] T21 · Acceso y copia — `entrar.test.ts`: ssh y scp de mentira con los mismos argumentos, claves, permisos, guiones y rechazos que Go; en el emulador, nada
- [x] T22 · Encargos — `encargo.test.ts`: abrir, ver, comprobar, exportar y limpiar cruzando las dos versiones, con su identidad, sus etiquetas y los valores que propone
- [x] T23 · Prácticas — `practicas.test.ts`: simulacros, corrección, solución y `llega`; el enunciado usa la ia y va en T24
- [x] T24 · Motores de IA — `ia.test.ts` y `opciones-vistas.test.ts` con programas de mentira
- [x] T25 · Recetas propias — `propias.test.ts` y `propias-vistas.test.ts`: crear a mano y con ia, editar, fijar, quitar, ejecuciones sin limpiar y editor dentro y fuera de herdr
- [x] T26 · Agentes externos — `agente.test.ts`: la skill nombra solo lo que existe y una práctica entera, con un fallo y su arreglo, cruzando las dos versiones

### D · Instalar y poder volver

- [x] T27 · Sistema y doctor — `entrega.test.ts`: doctor en 19 equipos distintos, sin crear nada, y la vista 012
- [x] T28 · Instalación limpia — `entrega.test.ts` e `installer-e2e.sh` con los adjuntos de TypeScript: canales, versiones, sumas, AWS CLI y lo ajeno sin pisar
- [x] T29 · Actualización reversible — `reversible.test.ts`: Go → TypeScript → Go → TypeScript con los dos ejecutables y una ejecución a medias; descargas torcidas y binarios que no arrancan dejan la de antes
- [x] T30 · Actualizar desde la pantalla — `entrega.test.ts`: aviso, novedades, caché, sin red, preferencia, volver y reapertura en la versión nueva
- [x] T31 · Preparar la matriz — matriz entera en verde en la PR #15 (`8aef69a`, ejecución 51585818146), con macOS y 1245 pruebas de paridad

### E · Cerrar paridad y lanzar solo con autorización

- [x] T32 · Auditoría de paridad — `auditoria.test.ts`, todo el catálogo ejecutado, comprobado y limpiado cruzando versiones, y `heredadas.test.ts`, 317 casos sacados de las pruebas de Go; las diferencias, en tests/paridad/README.md
- [x] T33 · Sustituir Go en la entrega — sin código Go en la rama; `check.sh`, `paridad.sh` y el ensayo del emulador construyen TypeScript, el control del catálogo da los mismos avisos que el de Go sobre las mismas erratas, ADR 0010 y `LICENCIAS.txt` en la entrega
- [x] T34 · Preparar la candidata — instalada desde los bytes de la matriz en Linux y macOS (`installer-e2e.sh`); reversibilidad con la alpha.9 real, solo en Linux
- [x] T35 · Ensayo del emulador — `scripts/ensayo-emulador.sh` entero en el Mac mini: 15 de 29, con los mismos pasos, comprobaciones, limpieza y motivos que la tabla hecha con Go; ninguna regresión
- [x] T39 · Hallazgos del revisor — ctrl+c con la terminal cedida ya no cierra nubeiro (prueba roja y verde contra Go; 109 de pantallas y entrega, y `check.sh`); la biblioteca de Bun en TMPDIR no se da: descarta la de otro usuario y sus enlaces, visto en un contenedor
- [x] T36 · Validación real — 27 de 29 pasadas creadas, comprobadas sin ningún «mal» y limpiadas (24 en el Learner Lab, 3 en la cuenta del instituto); inventario idéntico antes y después en las dos regiones del lab. Sin probar: `bucket-compartido`, `web-estatica` y las piezas de IAM
- [x] T37 · Dictamen de salida — se puede publicar en preview con la matriz del commit final en verde; riesgos y huecos, en el registro
- [x] T38 · Publicar preview — matriz del tag en verde (ejecución 51681020467), sumas y procedencia de los dos ejecutables, Pages con el `install.sh` de la release, instalación en un hogar vacío y alpha.9 → 0.1.1-alpha.1 → alpha.9 → 0.1.1-alpha.1 en el equipo de Samu

## Registro

- Petición (2026-12-21): «Tengo ahora mismo tiempo y suscripciones de IA para hacer las migraciones. Por lo que me gustaria empezar. Monta un plan para lanzar la nueva version alpha en typescript y que funcione todo igual que en la version actual.»
- 2026-12-21: «Cambia la version, a 0.1.1 porque es un salgo gordo, y empieza a trabajar.» Elección: `0.1.1-alpha.1`.
- 2026-12-23: Samu decide que `seguir` y `limpiar` rechacen otra cuenta y que un bloqueo impida dos nubeiro sobre la misma ejecución, y acepta que una copia propia no pueda cambiar el equipo del emulador (ADR 0008).
- 2026-12-24: «Venga, haz lo necesario para publicar todo».
- Resultado: nubeiro es un ejecutable TypeScript por plataforma, publicado en preview el 2026-12-25 desde `0817fba`, con seis adjuntos. Las diferencias con Go, casi todas de seguridad, están en `tests/paridad/README.md`; lo que cambia para quien actualiza, en `docs/releases/0.1.1-alpha.1.md`.
- Comprobación final (2026-12-25), con lo publicado: `gh attestation verify` da el tag y `0817fba` en los dos ejecutables. En el equipo de Samu, historial, encargos, opciones, contexto, recetas y piezas salen iguales en las dos versiones, y configuración, estado y `~/.aws` quedan byte a byte como estaban. Lo mismo en el Mac mini (macOS 26.3, arm64), desde su alpha.9 real, con vuelta atrás.
- Queda pendiente: probar en AWS `bucket-compartido`, `web-estatica` y las piezas de IAM, y subir `yaml` a 2.9.1 (PR #16, falla porque falta su licencia en `LICENCIAS.txt`): el aviso GHSA-48c2-rrv3-qjmp no alcanza a nubeiro, porque antes lee `src/yaml.ts`, que corta a 10.000 niveles.
- Commits: T00 `cf46d25` · T01 `6dea0ff` · T02 `8ff5267` · T03 `41714ca` · T04 `2bbdf84` · T05 `160369a` · T06 `44217c9` · T07 `536ee98` · T08a `6d72184` · T08 `326dc50` · T09a `296b177` · T09b `99435b5` · T09c `cf9bd14` · T09d `55f9ca5` · T09e `dc3c24c` · T09f `1b8babc` · T09g `fe360ae` · T09h `8c48af3` · T09i `e3b4fce` · T09j `9cce3ca` · T09k `4448e71` · T09l `3eb5b46` · T09m y T09 `701c260` · T10a `5f09842` · T10b `87368ce` · T10c `46a9d87` · T10d `8acd773` · T10 `d16b30a` · T10e `2ff066e` · T11a `0b0351d` · T11b `0ae6530` · T11c `bff2a7f` · T11 `c358818` · T12a `98d09a9` · T12b `5b070c1` · T12c `28396b3` · T12d `93dd6ea` · T12e `44753ca` · T12 `0b3ab49` · T13a y T13b `cc4734f` · T13c y T13 `2e3b0e9` · T14 `e8098d4` · T15a `efb9f94` · T15b y T15 `679886e` · T16 `6de1b6a` · T17 `28fddb4` · T18 `56b98ee` · T19, T20 y T21 `6a2f555` · T22 `72156a5` · T23 `c88f6bf` · T24 y T25 `79cc6b9` · T26 a T30 y T32 `326dc50` · T33 `8344df0` · T31 y T34 `0decf50`, `8aef69a` y `e738f7d` · T35 `b0fd035` · T39 `32a6523` · T36 `3593c14` y `8b86327` · T37 `afa4a30` · T38 `28de176`, `26c2744`, `4fe12ed`, `4607b71` y el tag en `0817fba`.
