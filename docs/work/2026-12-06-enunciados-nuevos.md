# nubeiro · resolver enunciados nuevos, con agentes y con IA dentro

Estado: activo · Rama: enunciados-nuevos · Tests: `scripts/check.sh`
Autorización: implementación del plan entero (Samu, 2026-12-06: «Dale con todo»). Fusionar en `main`, tags y publicar siguen esperando a que Samu lo pida.
Objetivo: que nubeiro sirva para resolver un enunciado que no se ha visto antes, y no solo para repetir una práctica hecha: a mano, pieza a pieza; desde n_ein, pegando el enunciado; y con IA dentro de nubeiro para montar recetas y resolver fallos.
Siguiente: T19 (piezas de RDS, DynamoDB e IAM) y T8 (el encargo en la pantalla). Lo demás espera a Samu: el ensayo en el lab (T3 y cada «en el lab» de arriba), poner `agente` en sus preferencias y una versión instalada que traiga todo esto.

Brief: `docs/design/nubeiro.md` (decisiones 12 y 13) · Formato: `docs/design/recetas.md` · Pantallas: `docs/design/terminal.md` · El trabajo de v1 sigue abierto por su lado (`docs/work/2026-12-04-nubeiro-v1.md`: T51 y T38 esperan lab).

## Pedidos

1. «que tan bueno va ser la herramienta para poder hacer ejercicios del estilo, sin instrucciones cuando me lo pidan en la practica» y «un plan de que pondrias para ayudar a montar y resolver estos ejercicios ( esto tambien valdra para casos reales )» → recetas, piezas, ejecuciones, limpiar, comprobar → el enunciado original de A1 (`MP5161_UD2_Actividad_A1_Enunciado.pdf`) se resuelve entero en el lab sin editar ningún YAML: «En ec2-web ampliar disco_aux de 8 a 12 GiB y cambiar a un tipo con más vCPU y RAM» cae en `ec2-web` y no en `ec2-base`; todo lo creado, con recetas y con piezas sueltas, se limpia con una sola orden y no queda nada.
2. «Del 11 me parece muy importante ir haciendo una integracion entre nein y nubeiro, un mcp o una skill y que sepa como usarlo nein perfectamente, para desde nein pegarle un enunciado y que me sepa hacerlo» → modo plano, `--json`, una skill de n_ein → en n_ein, con el texto de un enunciado pegado, el agente lo parte en requisitos, enseña en seco qué receta, variante, valores y piezas usa para cada uno y qué queda a mano; tras el sí de Samu lo ejecuta, pasa `comprobar` y dice cómo limpiar. Probado con A1, el lab de UD4 («El lab es no guiado: el enunciado indica resultados y evidencias, no los comandos exactos») y A2. En un contexto real el agente no confirma por Samu.
3. «podemos integrar la IA dentro de nubeiro, para ayudarme a montar recetas y resolver cosas» → `receta nueva`, la pantalla de valores, el fallo de un paso → desde un enunciado o una descripción, nubeiro propone una hoja de valores o una receta que pasa `receta comprobar`; ante un paso que falla, propone un arreglo. Nada se lanza sin la confirmación de siempre.
4. «y en general, para facilitar la vida de uso» → explorador, acciones, búsqueda, catálogo → entrar en una máquina y copiarle ficheros con una orden; lo de dentro de la máquina que piden los enunciados (montar con fstab, crecer el sistema de archivos, carga de CPU) como piezas; «¿por qué no llego?» dice dónde se corta; se encuentra una acción buscando «target group».
5. Practicar sin instrucciones (de la valoración, aceptado con «me parecen bien tus recomendaciones») → `comprobar` → un enunciado escrito como archivo, sin receta detrás, corrige lo montado a mano, por consola, por CLI o con nubeiro.

Lo que ya existe y este trabajo toca, cada cosa con sus pruebas en verde: la salida plana (`[ok]   clave   valor   [origen]`, `[ERR] :: CODIGO :: …`, salida 0, 1 o 2) y los eventos de `--json` al ejecutar; que una pieza deja su ejecución y `limpiar <n>` borra solo lo de esa; `comprobar <receta|n>`; la pieza `ssm-orden`; la búsqueda `f`; y la receta `servidor-web` con sus variantes `practica-02` y `a1`, que tienen que seguir dando lo que dieron en el lab.

Costuras de prueba:
- El doble de «lanzar programa» de `internal/orden`. `ssh`, `scp` y el programa del agente son procesos, igual que `aws`: se prueban con respuestas grabadas, sin red.
- El validador sobre el catálogo entero y `go test -tags aws ./catalogo` para toda pieza o receta nueva.
- Las pantallas, pintadas una vez (`-once`).
- La skill se prueba con un `aws` falso en el `PATH` (como ya se hizo con `a1`): el agente recorre un enunciado y se mira qué órdenes de nubeiro lanzó. Lo que solo confirma AWS va al lab de Samu y se apunta en la tarea.

## Decisiones

De Samu (2026-12-06):

- nubeiro se usa en las prácticas y en los exámenes. La comprobación en la consola y las capturas son de Samu: nubeiro no las hace.
- **La IA puede ir dentro de nubeiro.** «En ningun momento pone que no pueda usar la IA en ningun lado por lo que restringirla dentro de una herramienta que podria beneficiarse muchisimo de ella, es tonteria». Sale de «Nunca» en el brief.
- La integración con n_ein es prioritaria: skill o MCP, lo que haga que n_ein lo maneje bien.
- Se abre «lo que pasa dentro de las máquinas», solo para entrar, copiar y lanzar piezas cortas. nubeiro sigue sin gestionar la configuración de una máquina.
- «encargo» para el conjunto de ejecuciones de un mismo ejercicio. Entra en el glosario con la tarea que lo construye.

Propuestas aquí, abiertas a cambio:

- **Dos sentidos, y se construyen por separado.** Un agente maneja nubeiro (n_ein → nubeiro) por la línea de órdenes, que ya es contrato. nubeiro llama a un agente (nubeiro → IA) para que le escriba archivos.
- **Primero skill, y MCP solo si hace falta.** La salida plana y `--json` ya son el contrato para agentes; un MCP sería un segundo contrato que mantener. Se decide tras el ensayo con enunciados reales (T3): entra si el ensayo enseña algo que la skill no resuelve.
- **La skill vive en este repositorio** y se instala en n_ein por enlace, como la del second brain: cambia con nubeiro y se prueba con él.
- **El agente siempre va en seco primero.** Enseña el plan, espera el sí, ejecuta, comprueba. En un contexto real no pasa `--confirmar` por su cuenta.
- **La lectura también en JSON.** Hoy `--json` solo vale al ejecutar una receta: `ver --json` da `OPCION_NO_VALE`, y `recetas` y `--en-seco` lo ignoran (mirado el 2026-12-06).
- **La IA de dentro propone y nubeiro decide.** Lo que devuelve es un archivo (hoja de valores, receta, arreglo) que pasa el validador y `--en-seco`, y lo lanza la confirmación de siempre. No lanza órdenes a la nube por su cuenta. No se le mandan credenciales, claves privadas ni el contenido de `~/.aws`.
- **El agente de dentro es un programa declarado**, como `aws` (ADR 0002 y 0005): nubeiro lo lanza como proceso y sigue siendo un binario sin SDK. Cuál y cómo, en T13, con su ADR.
- **Lo de dentro de la máquina son piezas**, no un tipo de archivo nuevo: piezas cuya orden corre dentro, por SSM o por SSH. «guion» sigue siendo solo la receta exportada.
- **El encargo no cambia qué es una ejecución.** Agrupa ejecuciones; cada una sigue pudiendo limpiarse sola.
- **Diagnósticos y enunciados son comprobaciones en archivos**, sobre un recurso o sobre la cuenta. El motor sigue sin saber nada de AWS.

Fuera de este trabajo: el emulador (tendrá su documento, como dice el de v1); las capturas y la memoria; un motor de reconciliación; cualquier cosa que haga parecer iguales a las nubes.

## Tareas

### B1 · un agente maneja nubeiro
- [x] T1 · Skill de nubeiro para n_ein — `go test ./cmd/nubeiro -run 'Skill|ArregloDeUnFallo'` en verde: `nubeiro skill [--en carpeta]` saca la skill que va dentro del ejecutable; una prueba mira que cada orden y opción que nombra existe; el arreglo de un fallo sale también en la línea `fin` de `--json`. Sus pasos, seguidos a mano con el enunciado de A1 contra `tests/aws-falso`: hoja escrita desde el enunciado, plan en seco y 25 de 25. Sin instalar en n_ein: la versión instalada (0.1.0-alpha.2) no trae `--hoja` ni `skill`; va con la próxima versión, o con `dist/nubeiro skill --en ~/.n_ein/preview/claude/skills`. Con un agente de verdad, en T3.
- [x] T2 · Lectura en JSON — `go test ./cmd/nubeiro -run 'EnJSON|NoAdmiteJSON|OpcionQueNoExiste'` en verde: `recetas`, `piezas`, `ver` en sus tres niveles, `ejecuciones`, `comprobar` y `--en-seco` dan una línea JSON por cosa y nada más; `limpiar` la sigue rechazando; las formas, en `terminal.md`, «`--json`».
- [ ] T3 · Ensayo con enunciados reales — A1, UD4 y A2 pegados en n_ein contra el lab; cada tropiezo queda como línea de la skill o como tarea nueva, y aquí se decide el MCP. Pedidos: P2. Blocked by: T1 — espera: lab de Samu.

### B2 · un enunciado nuevo, a mano
- [x] T4 · Hoja de valores — `go test ./cmd/nubeiro -run 'Hoja|ValorGana'` en verde: `receta hoja` escribe todos los valores con qué es cada uno; `--hoja` los aplica en receta, pieza, seguir, comprobar y guion; lo que la hoja no cambia se sigue calculando; clave o dato que no vale da `HOJA_NO_VALE` con su línea; ida y vuelta con `servidor-web --variante a1` deja el mismo plan; `limpiar` la sigue rechazando.
- [x] T5 · Receta por tramos — `go test ./cmd/nubeiro -run 'Hasta|AMano'` y `./internal/pantalla -run AMano` en verde: `--hasta <paso>` para tras ese paso con salida 0 y `seguir` termina sin repetir nada; un paso `manual` para, dice su texto con los datos puestos y al seguir queda hecho; sale en seco, en `--json` (`parada`), al leer, en el guion (pasa `bash -n`), en `comprobar` y en la pantalla 005, sin contar como fallo; un `--hasta` que no existe no crea ejecución.
- [x] T6 · Encargo en modo plano — `go test ./cmd/nubeiro -run Encargo` en verde: `encargo abrir` deja dentro lo que se lance (la cabecera y `ejecuciones --json` lo dicen) y suma sus etiquetas a lo que se crea; `encargo`, `ver`, `cerrar`; `comprobar` pasa las de todas; `guion` junta sus órdenes en orden; `limpiar` borra de la última a la primera solo tras escribir su nombre.
- [x] T7 · Lo recién creado se propone — `go test ./cmd/nubeiro -run TraeLoRecienCreado` en verde: con un encargo abierto, un valor que pide un recurso y está vacío trae el último de ese tipo que el encargo creó, con origen `[encargo]` (se ve en la hoja); `--valor` gana y sin encargo no se propone nada. En modo plano; en la pantalla, con T8.
- [ ] T8 · Encargo en pantalla — el encargo abierto en la línea de contexto, su ficha y su entrada en ejecuciones. Pedidos: P1. Blocked by: T6.
- [x] T9 · Orden libre apuntada — `go test ./cmd/nubeiro -run OrdenLibre` en verde: `nubeiro orden [--deshace "aws …"] -- aws …` lanza la orden tal cual (un JSON con llaves y espacios llega entero), queda como ejecución, entra en el encargo abierto y en su guion, y `limpiar` lanza su `--deshace`; `encargo comprobar` la salta sin fallar; solo lanza `aws`.
- [x] T10 · A1 fiel a su enunciado — `go test ./catalogo -run 'A1|ServidorWeb'` y `-tags aws` en verde: con `cambios_en_copia` el disco se amplía y el tipo se cambia en la copia, después de lanzarla; el segundo disco se monta donde se diga, con xfs o ext4. `a1` contra `tests/aws-falso`: 25 de 25, `comprobar` da 12 GiB y t2.medium en la copia, y se limpia. `practica-02`, los valores por defecto y `a1` con los cambios en la base lanzan las mismas órdenes que antes. En el lab — espera: lab de Samu.

### B3 · dentro de la máquina
- [x] T11 · Entrar y copiar — `go test ./cmd/nubeiro -run 'Entrar|Copiar|SiSsh'` y `./internal/pantalla -run Entrar` en verde: `nubeiro entrar <máquina>` arma el ssh con el fichero de su par de claves (el de `vockey`, `labsuser.pem`; le cierra los permisos), su usuario y su ip; `--por` salta por otra; `-- orden` la lanza dentro; `nubeiro copiar` hace el scp; `e` en el explorador entra desde un recurso. Dice por qué no puede: parada, sin ip pública, sin clave, varias con ese nombre, ssh no conecta. Cómo se entra va en el tipo de recurso (`entrar:`), no en el motor. Contra una máquina de verdad — espera: lab de Samu.
- [x] T12 · Piezas de máquina — `go test ./cmd/nubeiro -run 'Dentro|DeMaquina|MontarUnDisco|EntrarConElGuion|EntrarConUnGuion'`, `./internal/ejecucion -run EsperaQueFalla` y `-tags aws ./catalogo` en verde: `disco-montar`, `disco-crecer`, `maquina-por-dentro` y `maquina-carga` mandan su guion por Systems Manager y enseñan entero lo que dice la máquina; si falla dentro, el error cuenta lo que dijo (`dice` en la espera); `nubeiro entrar --pieza` manda el mismo guion por ssh y `--guion` uno propio. `servidor-web` agranda por dentro lo que amplía y enseña la copia por dentro: `a1` contra `tests/aws-falso`, 30 de 30 y limpiada; `practica-02` gana el paso que agranda la raíz. `volumen-ampliar` espera a que el tamaño nuevo se vea. Dentro de una máquina de verdad — espera: lab de Samu.

### B4 · IA dentro de nubeiro
- [x] T13 · Cómo llama nubeiro a un agente — ADR 0007 y `go test ./cmd/nubeiro -run 'Agente|Pregunta'` en verde: el agente es la orden de `agente` en `preferencias.yaml` (texto por la entrada, texto por la salida, sin herramientas; vacío de serie); `nubeiro pregunta <texto>` le manda la pregunta, cómo se usa nubeiro y el catálogo; sin agente dice qué línea poner; una prueba mira que no le llegan credenciales. Con un agente de verdad — espera: que Samu ponga `agente: claude -p --tools ""`.
- [x] T14 · Del enunciado a la hoja de valores — `go test ./cmd/nubeiro -run Enunciado` en verde: `nubeiro enunciado <fichero>` pide al agente la receta y el reparto de requisitos, y después su hoja de valores; cada línea pasa por lo que un `--valor`, lo que no vale se corrige una vez y si no se queda fuera y se dice; una receta inventada no se usa; la hoja resultante vale para `receta --hoja --en-seco`; no lanza nada. Con un agente y un enunciado de verdad — espera: que Samu ponga `agente`.
- [x] T15 · Receta nueva desde una descripción — `go test ./cmd/nubeiro -run RecetaNueva` en verde: `receta nueva <nombre> --desde <descripción o fichero>` manda al agente el formato (que va dentro del ejecutable), la plantilla, un ejemplo y las piezas con lo que piden y guardan; guarda lo que vuelve con el nombre pedido, lo pasa por el validador, devuelve los errores una vez y, si quedan, sale con 1 y lo dice; la receta buena se ve en seco; no pisa una que existe. Con un agente de verdad — espera: que Samu ponga `agente`.
- [x] T16 · Arreglo ante un fallo — `go test ./cmd/nubeiro -run Arreglo` en verde: un fallo sin arreglo en la receta dice `pregunta: nubeiro arreglo <n>`; `arreglo` manda al agente el paso, la orden y el error, enseña causa y arreglo y, si propone un valor, mira que valga para la receta antes de ofrecer `seguir --valor`; no sigue solo.

### B5 · resolver y encontrar
- [x] T17 · «¿Por qué no llego?» — `go test ./cmd/nubeiro -run Llega` y `-tags aws ./catalogo` en verde: `nubeiro llega <máquina> --puerto n` dice dónde se corta (encendida, sana, ip pública, ruta al internet gateway por la tabla de su subred o la principal, grupo de seguridad, nacl de ida y de vuelta) y `nubeiro llega <balanceador>` lo suyo (activo, listener, grupo, destinos sanos, contesta); cada fallo trae su pista con la orden que lo arregla. Son piezas que solo leen, señaladas desde el tipo de recurso (`llega:`). Contra una cuenta de verdad — espera: lab de Samu.
- [x] T18 · Buscar con las palabras de AWS — `go test ./cmd/nubeiro -run Buscar` y `./internal/pantalla -run Buscar` en verde: `nubeiro buscar target group` da la receta `web-balanceada` (por lo que hacen sus pasos), la acción y el tipo de recurso, cada uno con cómo lanzarlo; sin tildes ni mayúsculas; `f` en la pantalla busca igual. Las palabras de la consola van en `proveedor.yaml`.
- [ ] T19 · Catálogo de lo que viene — piezas y tipos de recurso básicos de RDS, DynamoDB e IAM. Pedidos: P4. Blocked by: none — en vivo espera: lab de Samu.

### B6 · practicar
- [x] T20 · Simulacros — `go test ./cmd/nubeiro -run Simulacro` en verde: `nubeiro simulacros` los lista; `simulacro <nombre>` enseña el enunciado sin nombrar receta ni órdenes; `--corregir` pasa las comprobaciones de su receta con los valores del simulacro sobre lo que haya en la cuenta (se busca por nombre: da igual cómo se montó); `--solucion` enseña la receta en seco. Tres de serie: `servidor-desde-imagen` (A1), `web-que-escala` (A2) y `red-con-bastion` (lab de VPC). Cambio sobre el plan: el simulacro no trae comprobaciones propias, usa las de una receta; así no hay dos sitios que mantener. Corregir uno montado a mano — espera: lab de Samu.
- [x] T21 · Cronología de un escalado — `go test ./cmd/nubeiro -run Cronologia` y `-tags aws ./catalogo` en verde: la pieza `auto-scaling-cronologia` enseña la capacidad del grupo, sus actividades y los cambios de estado de las alarmas de su política, de la más vieja a la más nueva y solo las de ese grupo. Con un escalado de verdad — espera: lab de Samu.

## Orden sugerido

T1, T4 y T10 primero: son lo que más acerca a «pegar un enunciado y que lo haga» con lo que ya hay. Después T3 en el lab, que dice qué falta de verdad. Luego T11, T5 y T6, y el resto por la frontera. El documento de v1 anota exámenes el 9 y 10 de diciembre: antes de esa fecha caben T1, T4, T10 y quizá T11; lo demás, después.

## Registro

- 2026-12-06 · Petición: «Quiero que mires las practicas que hice para el master en el secondbrain. De ellas salen las recetas. Pero me gustaria que me hicieras una valoracion, de que tan bueno va ser la herramienta para poder hacer ejercicios del estilo, sin instrucciones cuando me lo pidan en la practica. Quiero que me hagas un plan de que pondrias para ayudar a montar y resolver estos ejercicios ( esto tambien valdra para casos reales ) y en general, para facilitar la vida de uso.»
- 2026-12-06 · Corrección: «Si, vamos suponer que se puede usar, es en parte porque lo estoy montando. Los ejercicios luego siempre piden comprobacion en consola, pero de eso ya me encargo yo. Por otro la me parecen bien tus recomendaciones. Del 11 me parece muy importante ir haciendo una integracion entre nein y nubeiro, un mcp o una skill y que sepa como usarlo nein perfectamente, para desde nein pegarle un enunciado y que me sepa hacerlo. Y por cierto, podemos integrar la IA dentro de nubeiro, para ayudarme a montar recetas y resolver cosas. En ningun momento pone que no pueda usar la IA en ningun lado por lo que restringirla dentro de una herramienta que podria beneficiarse muchisimo de ella, es tonteria». Cambia: la IA dentro pasa de «Nunca» a pedido; la integración con n_ein sube al principio; las evidencias de consola salen del plan y queda solo la cronología (T21).
- 2026-12-06 · «Dale con todo»: autoriza la implementación del plan entero.
- 2026-12-06 · Valoración de partida, leyendo enunciados y memorias del vault (`07_Clases/02_Master_Nube`): nubeiro repite bien una práctica hecha y resuelve mal un enunciado nuevo. La receta es una secuencia fija (la variante `a1` amplía y cambia el tipo en la base, no en `ec2-web`, y monta en `/datos` en vez de `/mnt/disco_aux`: leído, no ejecutado); tres de los nueve requisitos de A1 se hacen dentro de la máquina; y la teoría nombra IAM, Lambda, CloudFront, DynamoDB, Route 53 y RDS, de los que el catálogo no tiene nada.
