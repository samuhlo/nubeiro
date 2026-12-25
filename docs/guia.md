# nubeiro · guía de uso

Lo que se puede hacer con nubeiro, orden por orden. `nubeiro ayuda` da la lista completa con todas las opciones; el significado exacto de cada palabra está en el [glosario](../GLOSSARY.md).

## Instalar

```bash
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash
```

Linux x86_64 y macOS arm64. Hace falta Bash y curl. Para trabajar hace falta [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) 2.15 o posterior: si no está, el instalador lo deja puesto con el instalador oficial, solo para tu usuario. El programa queda en `~/.local/share/nubeiro` con un enlace en `~/.local/bin/nubeiro`, sin sudo. Lo cuenta paso a paso y el último es el doctor, que dice si falta algo.

| Orden | Qué hace |
| :--- | :--- |
| `nubeiro doctor` | Mira AWS CLI y su versión, el reloj y las carpetas; si usas el emulador, también que se llega a su equipo, docker allí y su versión; y si hay una versión más nueva de nubeiro en tu canal. No crea nada. |
| `nubeiro instalar aws` | Instala AWS CLI si falta, en `~/.local/share/nubeiro/programas/aws` con su enlace en `~/.local/bin`. Si ya está, dice su versión. |
| `nubeiro actualizar` | Baja la versión más nueva de tu canal y la pone en uso. |
| `nubeiro actualizar --canal estable` | Cambia de canal. Un canal nunca baja de versión. |
| `nubeiro actualizar --version 0.1.0-alpha.1` | Una versión concreta, también si es anterior. No va junto a `--canal`. |
| `nubeiro actualizar --en-seco` | Enseña qué haría y no escribe. |
| `nubeiro novedades` | Las notas de las versiones publicadas después de la tuya; al día, las de la tuya. `--version 0.1.0-alpha.4`, las de esa. |
| `nubeiro volver` | Vuelve a la versión anterior. |
| `nubeiro desinstalar` | Quita el programa, y el AWS CLI si lo instaló nubeiro, y deja tu configuración y tus ejecuciones. |
| `nubeiro desinstalar --todo` | Las quita también, tras escribir `nubeiro` (`--confirmar nubeiro` sin teclado). |

Desde la pantalla no hace falta escribir nada de esto: al abrirla, nubeiro mira si hay una versión más nueva en tu canal y, si la hay, lo dice en el inicio (`▲ nueva versión 0.1.0 · u actualizar · n novedades`). Ahí mismo, `n` enseña qué trae y `u` la baja y la pone en uso, y nubeiro se vuelve a abrir ya en la versión nueva; en la vista de sistema, `a` vuelve a la anterior. Mira como mucho cada seis horas, sin parar la pantalla, y sin red no dice nada. Si prefieres que no mire, `nubeiro opciones mirar_versiones no`.

El detalle de versiones, canales y comprobaciones está en [distribucion.md](distribucion.md).

## Contextos: dónde caen las operaciones

Un contexto es un perfil de AWS CLI con su región. nubeiro no guarda credenciales: usa `~/.aws`.

```bash
nubeiro conectar academy          # pega el bloque de credenciales del Learner Lab y comprueba quién eres
nubeiro contexto                  # lista los contextos
nubeiro contexto instituto        # cambia de contexto
nubeiro contexto trabajo --real sí   # lo marca como real: avisa en amarillo y pide confirmación también al crear
nubeiro contexto quitar academy   # quita un contexto temporal: borra su perfil de ~/.aws, con sus credenciales
```

`--region` fija la región del contexto. Un contexto de SSO lanza `aws sso login` cuando la sesión caduca.

La lista separa los contextos **fijos** (un perfil tuyo, uno de sso, el emulador) de los **temporales**, los de usar y tirar: un Learner Lab, que se acaba. Solo los temporales se quitan, con `nubeiro contexto quitar <nombre>` o con `d` dos veces en la pantalla. Quitar uno borra su sección de `~/.aws/credentials` y de `~/.aws/config` y lo olvida; en la cuenta no borra nada, y si alguna ejecución lanzada en él sigue sin limpiar, lo dice. Uno fijo contesta `CONTEXTO_FIJO`. Qué es cada uno lo dice su clase; `nubeiro contexto <nombre> --temporal sí|no` lo cambia en uno (un perfil suelto con credenciales viejas de un lab, o un lab que quieres conservar).

### El emulador: ensayar sin gastar lab

`emulador` es un contexto que no es una cuenta: es [AWS Emulator](https://docs.aws.amazon.com/emulator/latest/userguide/what-is-service.html), el emulador oficial de AWS, en un contenedor. No corre en el equipo donde usas nubeiro, que puede no aguantarlo, sino en el Mac mini del homelab, y en ningún otro sitio. Hace falta entrar en él por ssh sin contraseña (`ssh macmini`); allí no hay que instalar nada de nubeiro.

```bash
nubeiro emulador arrancar         # unos cinco segundos; la primera vez construye allí la imagen (un minuto)
nubeiro emulador                  # su estado: en marcha o parado, el túnel, la salud y el contexto
nubeiro receta bucket --contexto emulador     # una orden suelta ahí…
nubeiro contexto emulador         # …o todo lo que lances a partir de ahora
nubeiro emulador vaciar           # lo deja como recién arrancado
nubeiro emulador parar            # lo creado se pierde: vive en memoria
```

- Mientras arranca se ve por dónde va: cada paso sale en cuanto termina (`[ok]`), y lo que va para largo se avisa antes (`[..] imagen construyendo…`). En la pantalla, `a` sobre el emulador hace lo mismo, paso a paso.
- Su estado está en `nubeiro emulador`, en `nubeiro contexto` («en marcha» o «parado»), en la lista de contextos de la pantalla y, si trabajas en él, en la línea de arriba de todas las vistas.
- El equipo lo dice el catálogo (`equipo: macmini` en `emulador.yaml`); no hay opción para llevarlo a otro.
- nubeiro lanza docker allí por ssh, se trae las claves y el certificado de ese arranque y abre un túnel: el emulador solo escucha en el `127.0.0.1` de su equipo, y aquí lo tienes en tu `127.0.0.1:9297`. `parar` cierra el túnel.
- Las órdenes son las mismas que en el lab; lo único que cambia es a dónde apunta el perfil `emulador` de AWS CLI, que nubeiro escribe en cada arranque. Si ese perfil no apunta a tu equipo, nubeiro no lanza nada.
- Arranca con lo que el Learner Lab trae puesto: `LabRole`, `LabInstanceProfile` y `vockey`.
- Se para solo tras una hora sin usarlo, y allí usa como mucho 1 GiB. Parado, las órdenes fallan con `EMULADOR_PARADO` y dicen cómo arrancarlo.
- No hay máquinas de verdad: las IP que da son inventadas y en internet son de otro. Por eso `entrar`, `copiar` y las comprobaciones que piden una web no se lanzan ahí: quedan «a mano».
- No niega nada por permisos ni separa regiones. Que algo pase en el emulador no prueba que el lab lo permita.
- Qué recetas pasan ahí enteras y por qué no las demás está en [`docs/emulador.md`](emulador.md). Para practicar sin lab, un simulacro también vale: `nubeiro simulacro red-con-bastion`, lo montas en el emulador y `--corregir` lo corrige ahí.

## Buscar

```bash
nubeiro buscar target group      # recetas, acciones y tipos de recurso que tienen que ver
nubeiro buscar ampliar disco
```

Vale con las palabras de la consola de AWS («target group», «launch template», «key pair») y con las del catálogo («grupo de destino»), sin mirar tildes ni mayúsculas. Cada línea dice cómo lanzarlo. En la pantalla, `f` busca igual en las listas.

## Recetas: una práctica entera

```bash
nubeiro recetas                                   # las que hay, por grupo
nubeiro receta red-publica-privada                # pregunta los valores, enseña lo que va a pasar y lo hace
nubeiro receta web-balanceada --variante a2       # con los valores de una práctica guardada
nubeiro receta servidor-web --valor tipo=t3.small --si   # sin preguntar: valores por defecto y sin confirmar
nubeiro receta peering --en-seco                  # lo que haría, con sus órdenes, sin lanzar nada
```

| Opción | Para qué |
| :--- | :--- |
| `--variante <v>` | Los valores de una práctica guardada. |
| `--valor clave=dato` | Cambia un valor; se puede repetir. |
| `--hoja <fichero>` | Los valores de una hoja de valores. Los `--valor` ganan. |
| `--hasta <paso>` | Para tras ese paso, para hacer algo a mano; `nubeiro seguir <n>` continúa. |
| `--si` | No pregunta. |
| `--en-seco` | Enseña lo que haría y no lanza nada. |
| `--ordenes` · `--explica` | Las órdenes de AWS CLI lanzadas · el porqué de cada paso. |
| `--json` | Una línea JSON por paso, para guiones y agentes. También vale al leer: `recetas`, `piezas`, `ver`, `ejecuciones`, `comprobar` y `--en-seco`. |
| `--contexto c` · `--region r` | Otro contexto u otra región para esta vez. |
| `--confirmar <contexto>` | La confirmación que pide un contexto real, sin teclado. |

Por defecto nubeiro no enseña órdenes: hace el trabajo y termina con nombres, ids y enlaces a la consola. Antes de crear, cada paso mira si ya existe un recurso con ese nombre y, si existe, lo reutiliza y lo dice.

Cuando un enunciado trae muchos nombres propios, la **hoja de valores** los pasa de una vez:

```bash
nubeiro receta hoja servidor-web --variante a1 -o a1.yaml   # todos sus valores, uno por línea, con qué es cada uno
nubeiro receta servidor-web --hoja a1.yaml --en-seco         # lo que haría con la hoja ya cambiada
```

Solo cuenta lo que cambias: una línea que dejas como salió se sigue calculando (si cambias el nombre de la máquina, lo que se llama como ella la sigue). La hoja puede traer solo unas pocas líneas.

Para estudiar o cambiar una receta:

```bash
nubeiro receta leer dos-regiones          # la receta como documento
nubeiro receta guion dos-regiones -o dos-regiones.sh   # como guion de bash, que corre sin nubeiro
nubeiro receta editar servidor-web        # la abre en nvim; de una de serie hace antes una copia propia
nubeiro receta nueva mi-receta            # una receta nueva desde la plantilla; nace borrador
nubeiro receta fijar mi-receta            # si te convence: pasa con las demás
nubeiro receta quitar mi-receta           # si no: la borra de tu equipo (nada de la cuenta)
nubeiro receta comprobar                  # revisa todo el catálogo sin llamar a la nube
```

nubeiro edita siempre con `nvim`, diga lo que diga `$EDITOR`; dentro de herdr lo abre en otra pestaña y sigue cuando lo cierras.

Tus recetas, piezas, variantes y tarifas viven en `~/.config/nubeiro/aws/` y ganan a las de serie si se llaman igual. Una receta recién creada es un **borrador** (`borradores/`): sale arriba en la lista y se usa como cualquiera, hasta que la fijas o la quitas. Quitar vale para cualquier receta tuya; si era tu copia de una de serie, vuelve la de serie. Una con una ejecución sin limpiar no se quita: límpiala antes. El formato está en [design/recetas.md](design/recetas.md) y lo que trae nubeiro, en [design/catalogo.md](design/catalogo.md).

## Ejecuciones: seguir y limpiar

Cada pasada de una receta es una ejecución con número. Guarda sus valores, los ids creados y las órdenes lanzadas en `~/.local/state/nubeiro/ejecuciones/<n>/`.

```bash
nubeiro ejecuciones          # las que hay y cómo quedaron
nubeiro seguir 7             # retoma la 7 desde el paso que falló (--valor para corregir un dato)
nubeiro limpiar 7            # borra, en orden inverso, lo que creó la 7 y nada más
```

Nada se borra al fallar, y limpiar pide escribir el número (`--confirmar 7` sin teclado).

Hay tres casos en los que nubeiro no toca una ejecución y lo dice:

| Código | Qué pasa | Qué hacer |
| :--- | :--- | :--- |
| `OTRA_CUENTA` | El perfil entra ahora en una cuenta que no es la de la ejecución. | Conéctate a la suya: en la otra, seguir crearía de más y limpiar daría por borrado lo que no encuentra. |
| `EN_MARCHA` | Otro nubeiro la tiene en marcha o abierta en pantalla. | Espera a que acabe o ciérralo. |
| `A_MEDIO_LIMPIAR` | Se empezó a limpiar y no llegó al final. | `nubeiro limpiar 7` termina; ya no se puede seguir. |

## Encargos: un ejercicio hecho con varias cosas

Un enunciado nuevo rara vez cabe en una sola receta: se resuelve con una receta y varias acciones sueltas, y cada una deja su ejecución. Un **encargo** las junta.

```bash
nubeiro encargo abrir a1 --etiqueta proyecto=MP5161-UD2   # lo que lances ahora queda dentro, con esas etiquetas
nubeiro receta servidor-web --hoja a1.yaml --si
nubeiro pieza alarma-cpu --valor maquina_id=i-0ab1 --si
nubeiro encargo ver                # sus ejecuciones, de la primera a la última
nubeiro encargo comprobar          # las comprobaciones de todas
nubeiro encargo guion -o a1.sh     # todas las órdenes lanzadas, en orden
nubeiro encargo limpiar            # borra lo de todas, de la última a la primera, tras escribir «a1»
nubeiro encargo cerrar             # lo siguiente ya no es suyo
```

Un encargo puede fijar su identidad: `nubeiro encargo abrir examen-redes --identidad examen` hace que todo lo que se lance dentro use ese sufijo y esas etiquetas, sea cual sea la identidad en uso, para que un examen no dependa de acordarse de cambiarla. La recuerda al reabrirlo, y `--identidad` en una orden suelta la gana.

Cada ejecución sigue siendo la que era: se puede seguir, comprobar o limpiar sola. Con un encargo abierto, una acción que pide un recurso (una máquina, una VPC) trae puesto el último de ese tipo que el encargo creó, con origen `[encargo]`: no hay que copiar el id, y `--valor` lo cambia.

Para lo que el catálogo no tiene, una **orden libre** lanza cualquier orden de `aws` y la deja apuntada como una ejecución más, dentro del encargo abierto:

```bash
nubeiro orden --deshace "aws rds delete-db-instance --db-instance-identifier bd --skip-final-snapshot" \
  -- aws rds create-db-instance --db-instance-identifier bd --db-instance-class db.t3.micro --engine mariadb …
```

Va al contexto y a la región de siempre (no hace falta `--profile` ni `--region`), con las opciones de una receta (`--si`, `--en-seco`, `--json`, `--region`). Con `--deshace`, `limpiar` sabe borrarla; sin él, queda apuntada pero se borra a mano.

## Explorar y actuar sobre lo que hay

```bash
nubeiro ver                       # los tipos de recurso
nubeiro ver vpc                   # las VPC de la cuenta
nubeiro ver vpc vpc-0a1b2c3d      # una, con lo que tiene relacionado
nubeiro ver maquina --mias        # solo lo que creó nubeiro
nubeiro piezas                    # las acciones sueltas, una por pieza
nubeiro pieza nat-crear           # una sola operación, con las mismas opciones que una receta
nubeiro etiquetar vpc vpc-0a1b2c3d Proyecto=web -Borrador   # pone y quita etiquetas
nubeiro borrar vpc vpc-0a1b2c3d   # tras escribir su nombre (--confirmar <nombre>)
```

## Entrar en una máquina

```bash
nubeiro entrar ec2-web                              # ssh con su clave, su usuario y su ip de ahora
nubeiro entrar ec2-web -- systemctl is-active httpd # lanza esa orden dentro y vuelve
nubeiro entrar ec2-privada --por ec2-publica        # sin ip pública: salta a través de otra
nubeiro copiar ec2-web index.html styles.css :/home/ec2-user/   # lo que está en la máquina empieza por «:»
nubeiro copiar ec2-web :/var/log/cloud-init-output.log .
```

Lo de dentro que piden los enunciados son piezas, que van por Systems Manager y enseñan lo que dice la máquina:

```bash
nubeiro pieza disco-montar --valor maquina_id=i-0ab1 --valor punto=/mnt/disco_aux --valor fs=ext4
nubeiro pieza disco-crecer --valor maquina_id=i-0ab1 --valor punto=/mnt/disco_aux   # tras ampliar el volumen
nubeiro pieza maquina-por-dentro --valor maquina_id=i-0ab1                          # cpu, memoria, discos, servicios
nubeiro entrar ec2-web --pieza disco-montar --valor punto=/mnt/disco_aux            # lo mismo por ssh, sin perfil de instancia
nubeiro entrar ec2-web --guion mi-guion.sh                                           # un guion tuyo, como root
```

Para contar un escalado, `nubeiro pieza auto-scaling-cronologia --valor asg_nombre=ASG-A2-Web` enseña en orden las actividades del grupo y los cambios de estado de las alarmas de su política, con sus horas en UTC.

La máquina se dice por su nombre o por su id. nubeiro busca el fichero de su par de claves en la carpeta en la que estás, en `~/.ssh`, en `~/Downloads` y en `~/Descargas` (el de `vockey` es `labsuser.pem`) y, antes de entrar, compara su huella con la del par de claves de la cuenta: de los que encuentra usa el que es (`es la de vockey`), y si ninguno lo es contesta `CLAVE_NO_VALE` en vez de dejar que ssh diga «Permission denied». Pasa con un `labsuser.pem` de otro lab, que se llama igual: baja el de este (AWS Details › Download PEM) o dilo con `--clave`. Al fichero le quita los permisos que ssh no acepta, y apunta la huella de cada máquina por su id en un fichero propio, para que una ip reutilizada no bloquee la entrada. `--usuario` y `--clave <fichero>` cambian lo que no acierte; `--ordenes` enseña el `ssh` y `--en-seco` lo enseña sin entrar. No deja ejecución: lo que hagas dentro es tuyo.

## ¿Por qué no llego?

```bash
nubeiro llega ec2-web --puerto 80     # a una máquina: encendida, ip pública, ruta, grupo de seguridad, nacl
nubeiro llega alb-web                 # a un balanceador: activo, listener, grupo de seguridad, destinos sanos
```

Recorre de fuera adentro lo que tiene que cumplirse y dice dónde se corta, con qué hacer en cada caso. Solo mira: no cambia nada. Si todo cumple y sigue sin contestar, lo que queda es de dentro de la máquina.

## Comprobar

```bash
nubeiro comprobar red-publica-privada     # las comprobaciones de la receta contra lo que hay en la cuenta
nubeiro comprobar 7 --informe             # las de la ejecución 7, con un informe en markdown
```

Vale aunque se haya montado a mano. Dice qué está bien, qué falta y qué tiene que mirar una persona.

## Simulacros: practicar sin instrucciones

```bash
nubeiro simulacros                                 # los enunciados que hay
nubeiro simulacro servidor-desde-imagen            # el enunciado: qué tiene que quedar, no cómo
nubeiro simulacro servidor-desde-imagen --corregir # mira lo que has montado y dice qué cumple
nubeiro simulacro servidor-desde-imagen --solucion # cómo lo haría nubeiro, sin lanzar nada
```

Un simulacro es un enunciado al estilo de los puntuables, con otros nombres y otros números. Móntalo como quieras (en la consola, con `aws` o con nubeiro): al corregir, nubeiro busca cada cosa por su nombre en la cuenta. Los tuyos van en `~/.config/nubeiro/aws/simulacros/`.

## Costes

```bash
nubeiro coste                                        # la calculadora: qué se puede estimar
nubeiro coste s3 --variante ud2-costes --si          # no toca la nube: cantidades por tarifa
nubeiro tarifa actualizar s3                          # pide los precios a la nube, enseña qué cambia y los guarda
```

## Desde un agente

nubeiro trae dentro la skill que enseña a un agente a manejarlo: partir un enunciado en requisitos, elegir receta y piezas, escribir la hoja de valores, enseñar el plan en seco, ejecutar tras tu sí, comprobar y decir cómo limpiar.

```bash
nubeiro skill                                          # la skill, por la salida
nubeiro skill --en ~/.n_ein/preview/claude/skills      # la deja donde n_ein lee sus skills
```

Después, en n_ein, basta con pegar el enunciado. El agente trabaja con la línea de órdenes de esta guía y con `--json`; las credenciales las pegas tú (`nubeiro conectar`), y en un contexto real la confirmación también es tuya. La skill es la de la versión instalada: tras actualizar nubeiro, vuelve a sacarla.

## Con IA

nubeiro puede pedir ayuda a una IA, con la suscripción que ya pagas. No inicia sesión por su cuenta ni guarda claves: lanza un programa que ya ha entrado. A eso lo llama **motor**, y de serie hay cuatro:

| Motor | Con qué sesión |
| :--- | :--- |
| `claude` | Claude, con la sesión de n_ein · de serie, `opus` a `medium` |
| `openai` | OpenAI (tu plan de ChatGPT), con la sesión de n_ein · de serie, `gpt-6.2-sol` a `medium` |
| `claude-code` | Claude, con un Claude Code suelto y su sesión |
| `openai-pi` | OpenAI, con un Pi suelto y una sesión propia de nubeiro |

Si trabajas con n_ein no hay que entrar en ningún sitio: los dos primeros usan la sesión que ya tiene abierta, por `nein -runtime`, sin tocar tus sesiones ni tu proyecto. Son los de diario, y por eso salen aparte: `nubeiro ia` y la lista de motores de opciones los ponen primero, bajo `por n_ein`, y los programas sueltos debajo, bajo `sueltos`. Basta con elegir uno:

```bash
nubeiro ia                      # los motores: si su programa está, si su sesión vale y cuál se usa
nubeiro ia entrar claude        # comprueba la sesión y lo deja elegido; solo si falta lanza el inicio de sesión
nubeiro ia motor openai         # con cuál se pregunta
nubeiro ia modelo               # los modelos del motor elegido
nubeiro ia modelo opus          # guarda uno; vale un trozo del nombre si solo hay uno así
nubeiro ia esfuerzo high        # cuánto piensa antes de contestar; sin nivel, lista los que hay
```

Motor, modelo y esfuerzo quedan en `preferencias.yaml` (`ia:`) y también se cambian desde opciones (`ia.motor`, `ia.modelo`, `ia.esfuerzo`). Sin elegir, cada motor pregunta con los suyos de serie: `claude` con `opus` (Opus 5.5) y `openai` con `gpt-6.2-sol`, los dos a esfuerzo `medium`. Lo que nubeiro pregunta son decisiones de arquitectura y cosas que se montan en la nube: de serie va un modelo capaz, no el más rápido. `nubeiro ia` dice cuáles son de serie y cuáles has elegido tú, y `nubeiro ia esfuerzo high` lo sube. Para una sola orden, `--modelo <m>` y `--esfuerzo <nivel>`:

```bash
nubeiro pregunta --modelo haiku --esfuerzo low cómo listo mis buckets
```

Los modelos de `openai` son los que lista Pi, y no todos entran en un plan de ChatGPT: si uno no vale, el fallo lo dice. Los de `claude` son sus alias (`fable`, `opus`, `sonnet`, `haiku`), y también vale un nombre entero. Si una orden con IA falla porque no hay sesión, lo dice y dice dónde se abre: la de `claude` con `nubeiro ia entrar claude`; la de `openai` por n_ein, dentro de n_ein (Pi, `/login`). La sesión de n_ein no se cierra desde nubeiro; `nubeiro ia salir` vale para los motores sueltos, y la de `openai-pi` vive en `~/.config/nubeiro/ia/openai-pi`.

Cada motor es un dato: su programa y sus órdenes están en un archivo. Para añadir otro (uno local, otro cliente) o cambiar uno, escribe el tuyo en `~/.config/nubeiro/ia.yaml` con la forma del de serie:

```yaml
motores:
  local:
    titulo: llama en casa
    programa: ollama
    pregunta: ollama run llama3      # recibe la petición por la entrada y contesta por la salida
```

Y si prefieres escribir tú la orden entera, sigue valiendo la línea `agente` de `preferencias.yaml`, que gana al motor:

```yaml
agente: claude -p --tools ""
```

```bash
nubeiro enunciado A1.pdf -o a1.yaml                    # qué receta lo cubre, qué queda fuera y su hoja de valores
nubeiro receta nueva cola-mensajes --desde una cola sqs con su cola de errores   # escribe la receta y la revisa
nubeiro pregunta cómo monto un bucket con versiones   # contesta con las órdenes de nubeiro
nubeiro arreglo 7                                      # por qué falló la ejecución 7 y cómo seguir
```

`enunciado` lee un enunciado (texto, o pdf si está `pdftotext`) y te deja una hoja de valores con sus nombres y números, más la lista de requisitos con cómo se hace cada uno (la receta, una pieza, dentro de la máquina, a mano). Lo que proponga y no valga para la receta se queda fuera y se dice. La hoja se mira y se lanza como cualquier otra.

`receta nueva --desde` le da al agente el formato, la plantilla y las piezas que hay, escribe lo que devuelve como borrador y la pasa por el mismo validador que `receta comprobar`; si sale con errores, sin su `describe`, sin el `explica` de algún paso o con uno que no dice qué pone en el esquema, se la devuelve una vez. Si aun así le falta algo de eso, la receta vale y lo dice (`[--]   le falta   su esquema entero`). Lo que pediste queda a su lado, en `enunciado.txt`. Queda sin lanzar: se mira, se ve en seco y, la primera vez, se prueba en un lab.

Desde la pantalla es lo mismo sin escribir la orden: en Recetas, `+ receta nueva` (o `n`), «con ia», el nombre, y pegas el enunciado o cuentas qué quieres montar; al acabar se abre la receta para leerla, con su esquema. Ahí mismo, «a mano» la crea desde la plantilla en nvim.

«Construir» es la tercera manera: vas añadiendo cosas (una vpc, una subred, una máquina…) y nubeiro las conecta o te da a elegir con cuál, sin escribir ids, mientras el esquema crece al lado. También puedes conectar con algo que ya está en la cuenta (la vpc por defecto, un grupo de seguridad), eligiéndolo de una lista. Le pone a cada una un nombre y una red que no se repitan, y ordena los pasos. `a` añade, `enter` abre lo señalado para cambiarlo, `d` quita, `g` guarda el borrador y `x` lo lanza. Si algo se queda cojo (una máquina en una subred sin salida a internet, un grupo que no deja entrar a nadie), lo avisa, y `o` lo arregla. Con `c`, en Recetas, se vuelve a abrir para seguir.

La IA propone y no lanza nada: si `arreglo` sugiere cambiar un valor, nubeiro mira que valga para la receta y te da la orden para seguir; seguir lo decides tú. No se le mandan credenciales ni nada de `~/.aws`. Sin motor elegido ni `agente`, nubeiro no llama a nadie. El porqué de esta forma está en [adr/0007-ia-como-programa.md](adr/0007-ia-como-programa.md).

## Opciones: personalizar sin abrir archivos

`perfil.yaml` (quién eres, cómo se llaman las cosas, qué etiquetas llevan, qué se usa por defecto) y `preferencias.yaml` (cómo se comporta nubeiro) se pueden editar a mano, y también desde nubeiro:

```bash
nubeiro opciones                          # todas, por apartados, con su origen
nubeiro opciones alumno                   # una sola
nubeiro opciones alumno samuel_lopez      # la cambia: los nombres nuevos acaban en samuel_lopez
nubeiro opciones defecto.disco.gib 20
nubeiro opciones ver_ordenes siempre
nubeiro opciones etiquetas.proyecto examen          # una etiqueta más en todo lo que se cree
nubeiro opciones etiquetas.Owner --renombrar Propietario
nubeiro opciones etiquetas.proyecto --quitar
nubeiro opciones patrones.vpc "red-{alumno}"        # cómo se llaman las VPC
nubeiro opciones patrones.bucket "cubo-{alumno}"    # un patrón para un tipo que no lo tenía
```

Cada clave es la del archivo, con puntos para lo de dentro de un grupo (`etiquetas.Owner`, `patrones.vpc`, `defecto.disco.gib`, `ia.modelo`). El origen dice de dónde sale el dato: `[perfil]`, `[preferencias]` o `[serie]` si no está escrito y vale el de nubeiro. `--quitar` borra una etiqueta, un patrón o un valor por defecto (o deja una preferencia como viene de serie) y `--renombrar` cambia el nombre de una etiqueta o de un patrón. Un dato que no vale no se guarda y se dice por qué; uno que empieza por guion va detrás de `--` (`nubeiro opciones etiquetas.x -- -dato`). Si el archivo es un enlace a otro sitio (unos dotfiles), se cambia el de verdad y el enlace se queda. Al cambiar una, nubeiro toca solo su línea: tus comentarios y el orden del archivo se quedan como estaban.

### Identidades: el sufijo de casa y el del examen

Una identidad es un juego con nombre: el sufijo de los nombres (`alumno`), el nombre completo y unas etiquetas. Lo escrito arriba en `perfil.yaml` es la de base y se llama como su `alumno`; las demás se guardan con nombre y una está en uso.

```bash
nubeiro identidad                                   # las que hay; ▸ la que está en uso
nubeiro identidad guardar examen --alumno samuel_lopez --nombre-completo Samuel-Lopez-Lopez --etiqueta proyecto=examen
nubeiro identidad examen                            # desde ahora, VPC-samuel_lopez y proyecto=examen
nubeiro identidad samuh                             # de vuelta a la de antes
nubeiro receta red-publica-privada --identidad examen   # solo para esta orden
nubeiro identidad quitar examen
```

Manda, por este orden: la `--identidad` de la orden, la del encargo abierto si fijó una (`encargo abrir <nombre> --identidad <identidad>`) y la que está en uso. Lo que una identidad guardada no dice se queda como en la de base, y sus etiquetas se suman a las del perfil. Con una guardada en uso, `nubeiro opciones alumno <sufijo>` cambia el suyo, no el de base. Una ejecución recuerda con qué identidad se lanzó: `nubeiro seguir` la usa aunque después hayas puesto otra.

## Pantalla completa

`nubeiro` sin argumentos abre el menú, en tres secciones: **montar** (recetas, acciones sueltas y la calculadora de costes), **revisar** (explorar, comprobar y ejecuciones) y **ajustes** (contexto, opciones y sistema). Todas las pantallas tienen la misma forma: la lista a la izquierda y, a la derecha, la **ficha** de lo que tienes señalado, que dice qué es sin pulsar nada. La de una receta lleva sus servicios (`VPC · EC2`), su esquema y qué monta; la de una acción, qué hace y qué pregunta; la de un tipo de recurso, qué es y cuáles hay; la de una ejecución, qué valores cambiaste y qué creó. Las acciones y el explorador van por servicio de AWS; en Recetas, `m` las agrupa por tema, por módulo o por servicio. `tab` y `shift+tab` cambian de vista, `j`/`k` mueven, `enter` abre, `esc` vuelve, `f` busca, `?` enseña la ayuda y `q` sale. En una receta o una acción, `v` enseña las órdenes y `?` la explicación. La vista de opciones (`o`) hace lo mismo que `nubeiro opciones`, `nubeiro identidad` y `nubeiro ia`: `enter` cambia un dato en su sitio o abre su lista, `n` añade una etiqueta o un patrón, y en el apartado de IA `enter` elige motor, modelo (con `f` para buscar) y esfuerzo, y `e` abre la sesión de un motor que no la tenga. La vista de sistema dice si falta AWS CLI y lo instala con `i`. Sin terminal, o con `-once`, la pinta una vez y sale. Las pantallas están descritas en [design/terminal.md](design/terminal.md).

## Dónde guarda cada cosa

| Carpeta | Qué hay |
| :--- | :--- |
| `~/.config/nubeiro/` | `perfil.yaml` (quién eres, patrones de nombres, valores por defecto), `preferencias.yaml`, `contextos.yaml`, tus archivos propios, y en `ia/` una carpeta por motor de IA: el sitio desde el que trabaja y, en `openai-pi`, su sesión. |
| `~/.local/state/nubeiro/` | Las ejecuciones, cada una con sus órdenes. |
| `~/.local/share/nubeiro/` | El programa: la versión en uso y la anterior. |
| `~/.aws/` | Las credenciales, donde las pone AWS CLI. |

La primera vez nubeiro escribe `perfil.yaml` y `preferencias.yaml`; después solo cambia la línea de la opción que tú cambies (`nubeiro opciones`), y al actualizar no los toca.

## Códigos de salida

`0` todo bien · `1` algo de lo mirado o hecho está mal · `2` la orden no se entiende. Los fallos salen por la salida de errores como `[ERR] :: CODIGO :: clave: valor · reason: …`.
