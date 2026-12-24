# nubeiro · primera alpha en TypeScript

Estado: activo · Rama: feat/alpha-typescript · Tests: comparación de ejecutables, terminal, Bun, controles de Go e instalación de extremo a extremo
Autorización: implementar la migración, probarla en el emulador, en la cuenta del instituto y en un Learner Lab, e integrar, etiquetar y publicar la 0.1.1-alpha.1 («Venga, haz lo necesario para publicar todo», 2026-12-24).
Objetivo: sustituir el ejecutable Go por uno en TypeScript compilado con Bun que se instale, se maneje y permita seguir trabajando igual que la alpha actual, incluida la vuelta atrás.
Siguiente: T38. Con la matriz de este commit en verde, macOS incluido, integrar la PR #15, etiquetar `v0.1.1-alpha.1` y comprobar lo publicado.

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
- Probar AOT y OpenTUI antes de extender la pantalla. Compilar en cada destino; medir tamaño, arranque y memoria en el ejecutable real. Usar recorte solo si pasa los mismos controles. Si falla AOT, comparar con JIT para diagnosticar; no cambiar el objetivo de entrega ni quitar una plataforma sin acordarlo. La [investigación](../research/2026-12-21-bun-compile.md) no demuestra todavía la compatibilidad de la pantalla.
- Mantener las comprobaciones existentes mientras haya Go. Antes de retirarlo, trasladar sus garantías a los controles de TypeScript y conservar la referencia reproducible desde el tag. Revisar especialmente perfiles, datos, concurrencia, confirmaciones, contratos de agentes y distribución. Una diferencia de seguridad bloquea el avance aunque la referencia también falle.
- La [distribución](../distribucion.md) conserva canales, nombres de adjuntos, sumas, procedencia y publicación de los mismos bytes comprobados en la matriz del tag. El instalador puede elegir preview si no hay estable: la alpha no es un entorno aislado. La candidata interna no se publica hasta superar todas las puertas y contar con la petición expresa de Samu.

## Tareas

### A · Demostrar viabilidad antes de trasladar el motor

- [x] T00 · Fijar 0.1.1-alpha.1 en versión e instalador — build-release e installer-e2e con el binario Go: 11 pasos en Linux amd64.
- [x] T01 · Fijar la referencia — scripts/check.sh pasó en fa9e99e; [inventario](../../tests/paridad/README.md) contrastado con 45 entradas del despachador, 17 vistas y 658 declaraciones de pruebas.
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
- [ ] T38 · Publicar preview — solo por petición expresa, integrar el commit revisado, etiquetar, verificar matriz, adjuntos, procedencia, prerelease, Pages e instalación desde la release; si falla, volver y preparar otra versión sin sobrescribir. Pedidos: P1, P2. Blocked by: T37.

## Registro

2026-12-24 · T38: las matrices de `afa4a30` y `28de176` dieron 3 y 4 fallos de 1246 en máquinas más lentas. Eran de las pruebas, que iban por reloj, y de teclas que Go pierde: reproducidos ahogando los núcleos y corregidos en `tests/paridad`. Las dos últimas carreras: pulsar mientras las dos pantallas cargan, y escribir antes de que el programa tenga la terminal. La batería se reparte en tres trabajos. Después, la de `4fe12ed` dio con dos roturas de YAML que TypeScript diagnosticaba distinto: la prueba dependía del orden del disco y en cada máquina miraba casos nuevos. Romper 324.000 archivos sacó seis diferencias, todas en catálogos propios mal escritos, salvo que Go admite `{:valor}`; corregidas en `yaml.ts`, `marcas.ts`, `jmespath.ts`, `validar.ts`, `comprobar-catalogo.ts` y `decodificar.ts`. Es lo único que cambia desde lo probado en AWS (`32a6523`).

2026-12-24 · T37, dictamen: sin diferencias de paridad por resolver (1246 pruebas), sin limpieza pendiente y con los datos de la alpha.9 utilizables en los dos sentidos. Se aceptan, y están en las notas: el ejecutable de unos 110 MB; en macOS, no haber actualizado desde la alpha.9 real; y sin probar en AWS `bucket-compartido`, `web-estatica` e IAM. `yaml` 2.8.2 tiene un aviso moderado (GHSA-48c2-rrv3-qjmp, desbordar la pila con YAML muy anidado): no alcanza, porque antes lee `src/yaml.ts`, que corta a 10.000 niveles; subirla en la siguiente. La protección de `main` pedía un trabajo con su nombre antiguo: cambiado con permiso de Samu.

2026-12-24 · «Aplica lo que tu veas necesario. Cuenta, puedes usar la del instituto, para hacer las pruebas, intentando no gastar nada o casi nada y siempre todo lo hecho en las pruebas. Luego, si necesitas un lab, lo monto y lo pruebas tambien». Se entiende que hay que borrar siempre todo lo creado. La cuenta del instituto la comparten otros alumnos y el rol solo llega a eu-south-2: allí ni máquinas, ni balanceadores, ni usuarios o roles de IAM, y solo se borra lo creado en las pruebas.

2026-12-24 · T36: con recursos de verdad, `limpiar` sin confirmar no borra, `EN_MARCHA` para al segundo nubeiro, `OTRA_CUENTA` impide limpiar en la del instituto lo creado en el lab, y la alpha.9 limpia una VPC creada por TypeScript. `fargate ud3-pi` falló la primera vez porque AWS estaba creando en ese segundo la clave de EFS de la cuenta; repetida, 19 bien. Lo que las recetas dejan a mano no se ha hecho.

2026-12-24 · T31: la primera matriz destapó un fallo de nubeiro al pegar credenciales y dos de las pruebas (`8aef69a`). `check.sh`, construir e instalar pasan también en el Mac mini, con permiso de Samu y sin emulador. En macOS quedan sin mirar el catálogo contra AWS CLI, la instalación de AWS CLI y la paridad.

2026-12-24 · T31: `candidate.yml` pedía `oven-sh/setup-bun@v3`, que no existe; la última es v2. Los demás tags de acciones se han comprobado contra GitHub.

2026-12-24 · T08: conducir la vista 001 destapó cuatro diferencias que las pruebas de vista única no veían (cuenta real sin amarillo en la cabecera, pie cortado en terminales estrechas, sitio del aviso y marca de «caduca»). Se reescribe como las demás vistas.

2026-12-24 · Para T34 y T37: el actualizador de la alpha.9 corta toda descarga a los 5 minutos y el adjunto pasa de unos 10 MB a 111 MB. Con menos de 3 Mbit/s, `nubeiro actualizar` falla con `SIN_RED` sin tocar nada; la salida es `install.sh`, que espera 10. No se puede arreglar en lo ya publicado: va en las notas.

2026-12-23 · «Continua hasta acabar la migracion. Ve haciendo los commits de lo que vayas haciendo, pero continua hasta el final.»

2026-12-23 · T25: diferencias para T32: crear una receta con el nombre de otra que no se lee se rechaza (Go pisa lo escrito), y editar una pieza la copia a `piezas/` (Go la copia mal, como receta, y no la abre).

2026-12-23 · T19–T21: diferencias para T32: un id con espacios es un solo argumento (Go lo parte y borraría dos recursos), `ver <tipo> ""` se rechaza, y una acción lanzada desde el explorador cae en la región que se mira (Go, en la del contexto).

2026-12-23 · T18: ensayado que Go, tras un borrado a medias, sigue y da por hecho lo borrado; TypeScript responde `A_MEDIO_LIMPIAR`. Diferencia de seguridad para T32 y T37.

2026-12-23 · T17: Samu decide que `seguir` y `limpiar` rechacen una cuenta distinta de la de la ejecución y que un bloqueo impida dos nubeiro sobre la misma. Go no hace ninguna de las dos: diferencias de seguridad para T32 y T37.

2026-12-23 · T16: diferencias para T32: `seguir --en-seco` se rechaza (Go crea) y una lista de piezas con `guarda` se puede seguir (Go se cae).

2026-12-23 · T15b: `d` deshacer avisa de que falta (T17). El inicio ya cuenta las ejecuciones, adelantado de T18. Dos fallos propios corregidos al revisar: crear tras cerrar la pantalla y contar como fallo del paso no poder apuntarlo.

2026-12-23 · T15a: `receta <nombre>` ya crea. Con un encargo abierto o una receta que calcula, se niega antes de crear (T22, T14). Diferencia de seguridad para T32 y T37: en el emulador se rechaza una orden con otro `--endpoint-url` o que cambie el perfil; Go la lanza.

2026-12-23 · T13c: la pantalla pasa a una pila de vistas (`src/terminal.ts`), con la línea de contexto común (`src/linea.ts`), que antes decía siempre «sin conectar». La sonda destapó tres fallos de Go que no se copian: ver tests/paridad/README.md.

2026-12-23 · T09l: la guardia dejaba pasar `aws configure set endpoint_url` sobre el perfil del emulador; se veta en `no_lanza`. Siguen rechazados en una definición propia el equipo, la imagen, el contenedor, el túnel, el perfil y los nombres. El ADR 0008 prevé cambiar el nombre del equipo en una copia propia y Go lo admite; Samu acepta mantener el rechazo (2026-12-23, «Lo que recomiendes»).

2026-12-23 · T10e: TypeScript ignoraba las claves desconocidas de perfil y preferencias, rechazaba archivos vacíos y editaba con una aproximación de `editar.go` sin comprobar que solo cambiara lo pedido. Se porta. Diferencia de seguridad para T32 y T37: un contexto con el perfil vacío o que empieza por guion se rechaza; Go lo usa.

2026-12-23 · T09k: con las librerías `yaml` y `@jmespath-community/jmespath`, 184 de 453 archivos rotos daban otra línea u otra razón, y se aceptaban expresiones que Go rechaza (`a.mi-clave` como resta). Se portan los analizadores que usa Go. `yaml` queda solo para escribir y editar sin perder comentarios. Diferencia aceptada para T32: Go puede cortar una letra con tilde al citar un texto largo.

2026-12-23 · T09j: diferencia de seguridad para T32 y T37. En Go, un contexto de emulador sigue al proveedor propio; con otro programa, otro nombre u otra forma de `--profile`, la guardia deja de reconocerlo (leído en `internal/contexto/emulador.go`, sin ensayar). TypeScript usa siempre lo de serie en esos contextos y evita el proxy del entorno.

2026-12-23 · T09i: al contrastar respuestas raras aparecieron huecos en T11, ya cerrada: `conectar` y `contexto` no daban el motivo en castellano, las órdenes no llevaban el entorno del proveedor y una respuesta sin JSON impedía conectar. Corregidos. Las tareas cerradas no garantizan los casos de error: repetir ese contraste en T32.

2026-12-22 · T12d: en hogares temporales sin contexto guardado, Go alpha.9 siembra y consulta STS sin verificar el destino recién escrito. TypeScript exige la comprobación adicional y revisa también los perfiles ya conocidos antes de reponerlos. Conservar estas diferencias de seguridad para el dictamen de T32 y T37.

2026-12-22 · T11a: reproducido en hogares desechables que Go alpha.9 borra la sección de un perfil fijo si `aws configure list-profiles` falla. TypeScript debe rechazarlo; también comprueba que no quede la sección si el listado está vacío. Diferencia de seguridad explícita para T32 y T37: no igualar el borrado ni cambiar el tag. Queda pendiente el dictamen de paridad.

2026-12-21 · «Tengo ahora mismo tiempo y suscripciones de IA para hacer las migraciones. Por lo que me gustaria empezar. Monta un plan para lanzar la nueva version alpha en typescript y que funcione todo igual que en la version actual.»

2026-12-21 · T06: AOT normal en los dos destinos, sin recorte: ahorra 2 MB y no acelera. Linux 106,60 MB y 4,46 ms; macOS 87,52 MB y 7,62 ms.

2026-12-21 · «Cambia la version, a 0.1.1 porque es un salgo gordo, y empieza a trabajar.» Elección: «0.1.1-alpha.1». Sustituye la propuesta 0.1.0-alpha.10; no cambia el canal ni la referencia.
