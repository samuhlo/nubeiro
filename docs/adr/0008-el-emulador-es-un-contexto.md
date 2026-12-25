# 0008 · El emulador es un contexto con su propio perfil de AWS CLI

Fecha: 2026-12-06 · Estado: en vigor · Decide: Samu (que haya emulador y que sea AWS Emulator, el oficial); la forma, propuesta por Claude tras ensayarla a mano (`docs/research/2026-12-06-aws-emulator.md`)

## Decisión

El emulador es un **contexto** más: clase `emulador`, `real: no`, cuenta `000000000000`. Lo que lo hace emulador vive en su perfil de AWS CLI, no en las órdenes: el perfil lleva `endpoint_url`, `ca_bundle`, la región y las claves del arranque. nubeiro arma cada orden como siempre, con `--profile` y `--region`, y no añade ni una opción ni una variable.

Tres reglas van con él:

- **Sin endpoint en el perfil, no se lanza nada.** Un contexto de emulador cuyo perfil no apunta a `127.0.0.1` falla antes de llamar a `aws`.
- **Cada arranque siembra lo que el lab trae puesto**: `LabRole`, `LabInstanceProfile` y el par de claves `vockey`. El emulador nace vacío y las recetas dan esos nombres por hechos.
- **Lo que sale hacia una dirección que dio el emulador no se lanza.** Entrar en una máquina, copiarle ficheros, mirar por dónde se corta o pedirle una web son operaciones «a mano» en este contexto, con su razón.

## Dónde corre

En el Mac mini del homelab y en ningún otro sitio: el equipo donde se usa nubeiro, un portátil, no lo aguanta (Samu, 2026-12-06, dos veces). El equipo es un dato del catálogo (`equipo: macmini` en `emulador.yaml`), no una opción: no hay manera de arrancarlo en el equipo donde se usa nubeiro. `nubeiro emulador arrancar` lanza allí por `ssh` las órdenes de la imagen y del contenedor, se trae las claves y el certificado, y abre un túnel que deja el puerto del emulador en el `127.0.0.1` de este equipo.

El perfil no cambia según dónde corra: siempre apunta a `127.0.0.1`, y por eso el guardia sigue valiendo tal cual.

## Por qué

- **La tecla `v` sigue diciendo la verdad.** Con el endpoint en el perfil, la orden que se enseña es la que se lanza, y copiada a la terminal hace lo mismo. Con `--endpoint-url` en cada orden o con variables de entorno, lo enseñado y lo lanzado se separan.
- **Los demás contextos no cambian.** No hay opción nueva en `anade` ni variable nueva en `entorno`: las órdenes de un contexto de verdad son las mismas, byte a byte. Las dos variables que la guía de AWS añade no hacen falta para el catálogo: una ya la pone nubeiro siempre y la otra no hace llegar S3 Control.
- **Nada del emulador puede caer en una cuenta de verdad.** Sus claves empiezan por `EMULATOR` y AWS no las acepta. La regla del endpoint cubre el caso contrario: un perfil con claves de verdad marcado como emulador por error.
- **Las IP públicas del emulador son inventadas y en internet son de otro.** En el ensayo dio `3.0.0.2`: un `curl` o un `ssh` a esa dirección sale de casa hacia una máquina ajena. No es un fallo que se pueda dejar pasar como «no contesta».
- **Sembrar es más honrado que cambiar las recetas.** Las recetas siguen siendo las del lab; lo que se añade es lo que el lab ya trae, dicho en un archivo del catálogo.

## Coste asumido

- El perfil se rehace en cada arranque: las claves y el certificado son nuevos cada vez. Con las de otro arranque AWS CLI da `InvalidClientTokenId`, y parado da «Could not connect to the endpoint URL»; nubeiro traduce los dos a «arráncalo».
- El certificado solo vale para `localhost` y `127.0.0.1`, y el emulador solo escucha en el `127.0.0.1` de su equipo, como pide AWS: desde otro equipo se llega por un túnel, nunca abriendo el puerto. El túnel es un proceso de `ssh` que queda abierto hasta `parar`; si el emulador se para solo, el túnel sigue ahí hasta entonces y nubeiro lo da por parado.
- Pasar en el emulador no prueba el lab: no niega nada por permisos, no separa regiones, y las comprobaciones que piden una web o una sesión quedan a mano. La regla de `AGENTS.md` sigue: una receta está hecha cuando corrió y se limpió en una cuenta real.
- nubeiro usa dos programas más fuera: `ssh` aquí y `docker` en el equipo del emulador. En ese equipo no se instala nada de nubeiro.
- Si el nombre del equipo cambia, se cambia en el catálogo de serie. Una copia propia de `emulador.yaml` con otro equipo se rechaza (Samu, 2026-12-23): así ninguna definición propia lo arranca en otro sitio.
