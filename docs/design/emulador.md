# nubeiro · formato del emulador

Cómo se construye, se arranca y se para el emulador de una nube, y cómo se llega a él. La decisión y sus razones están en el ADR 0008; qué recetas pasan por él, en `docs/emulador.md`; aquí, la forma del archivo.

Va aparte de `recetas.md` a propósito: ese documento entero se le da al agente cuando escribe una receta, y esto no le hace falta. Lo que sí toca a una receta, la clase de contexto `emulador` de `proveedor.yaml` y lo que en ella no se lanza, sigue allí («Proveedor»).

`emulador.yaml` dice en qué equipo del homelab corre el emulador de una nube (ADR 0008), cómo corre y cómo se llega a él. El emulador no corre en el equipo donde se usa nubeiro, y no hay opción que lo cambie: el equipo es un dato de este archivo. El motor que lo arranca no sabe nada de docker, de ssh ni de AWS: lanza estas órdenes.

```yaml
emulador: aws-emulator
titulo: AWS Emulator
contexto: emulador            # el contexto que crea y el perfil que escribe
clase: emulador               # su clase en proveedor.yaml: tiene que ser una con «emulador: sí»
region: us-east-1
equipo: macmini               # el equipo donde corre, con el nombre con el que se entra por ssh
puerto: 9297
programas: [docker, curl, mkdir, ssh, cat]   # los únicos que sus órdenes pueden lanzar, además del de la nube
carpeta: "{home}/.aws/emulator"    # donde el emulador deja sus ficheros
ficheros: "{carpeta}/{puerto}"     # los de este puerto: claves y certificado de cada arranque

imagen:                       # se construye en ese equipo
  nombre: nubeiro-aws-emulator
  paquete: { amd64: "https://…x86_64.rpm", arm64: "https://…aarch64.rpm" }   # {paquete}, por arquitectura
  dockerfile: |               # entra por la entrada estándar de «construye»
    FROM …
    ADD {paquete} /tmp/aws-emulator.rpm
  hay: docker image inspect {imagen}          # sale bien si ya está construida
  construye: docker build -t {imagen} -
  version: { orden: "docker run --rm {imagen} -v", patron: 'Version: ([0-9.]+)' }

contenedor:
  nombre: nubeiro-emulador
  memoria: 2g
  reposo: 3600                # segundos sin llamadas tras los que se para solo
  corre: docker ps -q --filter name=^{contenedor}$      # contesta algo si está en marcha
  prepara: [mkdir -p {carpeta}]                         # antes de arrancar
  arranca: docker run -d --rm --name {contenedor} --memory={memoria} {usuario} … {imagen} -p {puerto}
  usuario: { linux: "--user {uid}:{gid}" }              # lo que «{usuario}» añade según el sistema
  para: docker stop {contenedor}
  queda: docker ps -aq --filter name=^{contenedor}$     # contesta algo mientras el parado sigue ahí
  registro: docker logs --tail 5 {contenedor}           # su última línea va a la razón si no contesta

salud:
  orden: curl -s -m 2 --cacert {ficheros}/ca.pem https://127.0.0.1:{puerto}/__admin/health
  dice: ok
  espera: 30s

perfil:                       # se rehace en cada arranque
  donde: ~/.aws
  credenciales: "{ficheros}/emulator_credentials"       # fichero «clave = valor» que deja el emulador
  claves: [{ nombre: aws_access_key_id, muestra: 8 }, { nombre: aws_secret_access_key }]
  escribe:
    - aws configure set endpoint_url https://127.0.0.1:{puerto} --profile {perfil}
    - aws configure set aws_access_key_id {aws_access_key_id} --profile {perfil}

siembra:                      # lo que se crea tras cada arranque: el emulador nace vacío
  - { titulo: vockey, origen: EC2, orden: aws ec2 create-key-pair --key-name vockey }

remoto:                       # cómo se llega al equipo
  lanza: ssh -o BatchMode=yes -o ConnectTimeout=10 {equipo} sh -s   # la orden va por su entrada, como guion de sh
  camino: /usr/local/bin:/opt/homebrew/bin     # delante del PATH de ese guion
  como_es: 'echo "$HOME"; uname -s; uname -m; id -u; id -g'  # contesta cómo es el equipo
  memoria: 1g                                  # el tope allí, si no es el de «contenedor»
  trae: [emulator_credentials, ca.pem]         # los ficheros que se traen a «{ficheros}» de aquí
  lee: cat {fichero}
  tunel:
    abre: ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -M -S {zocalo} -f -N -L 127.0.0.1:{puerto}:127.0.0.1:{puerto} {equipo}
    esta: ssh -S {zocalo} -O check {equipo}    # sale bien si está abierto
    cierra: ssh -S {zocalo} -O exit {equipo}
```

Lo que va a cada equipo:

- Las órdenes de `imagen` y `contenedor` se lanzan en `equipo`, con su home, su sistema y su arquitectura (lo que contesta `remoto.como_es`): cada una va como guion por la entrada de `remoto.lanza`, con `camino` delante de su `PATH`. Así da igual qué shell tenga el equipo y dónde tenga docker.
- `salud`, `perfil`, `siembra` y el quién soy salen del equipo donde se usa nubeiro, por el túnel.
- Tras arrancar se abre el túnel (o se deja el que hay) y se traen los ficheros de `trae` a la misma ruta de aquí, con permisos 0600. `parar` cierra el túnel y los borra.
- Si el túnel no abre, lo recién arrancado se para: no queda un emulador encendido al que no se llega.
- `{zocalo}` va en la carpeta de ejecución del usuario (`$XDG_RUNTIME_DIR`): ssh no admite una ruta de más de unos cien bytes.
- `equipo` solo vale si es un nombre de equipo (el de `~/.ssh/config`, o `usuario@equipo`): acaba como argumento de ssh. En una copia propia tiene que ser el de serie: con otro, `CATALOGO_ROTO`.
- `arrancar` saca cada paso según termina, y avisa antes de lo que tarda (construir la imagen, esperar a la salud) con `[..]`.
- Fallos propios: `EQUIPO_NO_CONTESTA` (ssh no llega o no entra), `TUNEL_NO_ABRE` (el puerto de aquí está cogido), y `FALTA_PROGRAMA` dice en qué equipo falta.

- En las órdenes se cambian `{home}`, `{carpeta}`, `{ficheros}`, `{puerto}`, `{imagen}`, `{contenedor}`, `{memoria}`, `{reposo}`, `{paquete}`, `{perfil}`, `{region}`, `{uid}`, `{gid}` y `{usuario}`, y en las de `remoto` también `{equipo}`, `{zocalo}` y `{fichero}`; en `perfil.escribe`, además, cada clave de `credenciales`. Se sustituye argumento a argumento: una ruta con espacios sigue siendo un argumento.
- `nubeiro emulador arrancar` hace, por este orden: `corre`; si no corría, `imagen.hay` (y `construye` si falta o con `--reconstruir`), `prepara` y `arranca`; el túnel y traer los ficheros; `salud` hasta que diga lo suyo o pase `espera`; `perfil.escribe`; `siembra`, solo si lo arrancó él; y quién soy. Deja el contexto en `contextos.yaml` sin elegirlo.
- Las órdenes del emulador y las que escriben el perfil no pasan por el guardia de los contextos de emulador (son las que dejan el perfil apuntando aquí); la siembra y el quién soy, sí.
- Si AWS CLI ya tiene un perfil con el nombre de `contexto` que no apunta a este equipo y nubeiro no lo conoce como emulador, `arrancar` se niega (`EMULADOR_SIN_PERFIL`): es de otra cosa y no se pisa.
- Las claves de un arranque son secretas: con `--ordenes` salen como `<oculto>`.
- `siembra` se escribe como las órdenes de una receta: nubeiro les añade el perfil y la región.
- Sus fallos: `FALTA_PROGRAMA`, `EMULADOR_NO_SE_MIRA`, `EMULADOR_NO_SE_CONSTRUYE`, `EMULADOR_NO_ARRANCA`, `EMULADOR_NO_CONTESTA` (para lo que arrancó y dice lo último del registro), `EMULADOR_SIN_PERFIL`, `EMULADOR_SIN_SEMBRAR` y `EMULADOR_NO_PARA`.
- Uno propio en `~/.config/nubeiro/aws/emulador.yaml` sustituye entero al de serie.
