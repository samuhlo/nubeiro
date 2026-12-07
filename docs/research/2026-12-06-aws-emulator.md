# AWS Emulator: lo que hay que saber para usarlo desde nubeiro

Fecha: 2026-12-06 · Para: `docs/work/closed/2026-12-06-emulador.md` · Fuentes: la guía oficial y el repositorio de AWS, leídos hoy. Probado ese mismo día en main-pc y en el Mac mini (ver «Probado en main-pc» y «Probado en el Mac mini»).

AWS Emulator es el emulador oficial de las API de AWS. Salió el 11 de noviembre de 2026. Es un programa local, sin cuenta y sin coste, escrito en Rust, con licencia CC0-1.0 [blog, repo].

## Hechos comprobados en la fuente

### Cómo se instala

- En Linux, paquete RPM o Debian, para x86_64 y aarch64. No hay otro formato [qué es].
- En macOS y Windows, solo en Docker. **AWS no publica imagen**: se construye con este Dockerfile, que instala el RPM [docker]:

  ```dockerfile
  FROM public.ecr.aws/amazonlinux/amazonlinux:2023-minimal
  ADD https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/latest/aws-emulator-x86_64.rpm /tmp/aws-emulator.rpm
  RUN rpm -i /tmp/aws-emulator.rpm && rm /tmp/aws-emulator.rpm \
      && mkdir -p /home/emulator && chown 1000 /home/emulator
  USER 1000
  ENV HOME=/home/emulator EMULATOR_BIND_ADDRESS=0.0.0.0
  ENTRYPOINT ["aws-emulator"]
  ```

  En Apple silicon se cambia `aws-emulator-x86_64.rpm` por `aws-emulator-aarch64.rpm`. Se construye con `docker build -t aws-emulator .`.
- Compilarlo desde el código pide Rust, un compilador de C y al menos 100 GB libres [repo]. No es un camino para casa.

### Cómo se arranca y se para

- La orden es `aws-emulator [opciones]`, sin subórdenes. Corre en primer plano hasta que se para [órdenes].
- En contenedor [docker]:

  ```bash
  mkdir -p ~/.aws/emulator
  PORT=9297
  docker run --rm --memory=2g --memory-swap=2g -p 127.0.0.1:$PORT:$PORT \
    -e HOME="$HOME" -v "$HOME/.aws/emulator:$HOME/.aws/emulator" \
    aws-emulator -p $PORT
  ```

  El puerto tiene que ser el mismo en los tres sitios. En Linux se añade `--user "$(id -u):$(id -g)"`. Si pasa de 2 GiB el contenedor muere con código 137 y se pierde todo.
- Opciones [órdenes]: `-p/--port` (9297), `-b/--bind` (127.0.0.1; una IP, no un nombre), `-a/--auth on|off` (on), `-t/--telemetry on|off` (**on de serie**), `--idle-timeout <segundos>` (se para solo tras ese tiempo sin llamadas), `-v`, `-h`.
- Se para con Ctrl+C o `SIGTERM`; parada limpia [órdenes]. `docker stop` manda `SIGTERM`.
- Listo cuando `GET /__admin/health` contesta 200 con `ok`, por HTTPS y en el mismo puerto [órdenes].
- **Todo el estado vive en memoria.** No hay ruta para vaciar: vaciar es reiniciar [órdenes].
- Los recursos con endpoint propio (bases de datos, WebSocket) abren otro puerto; en contenedor se publican con un rango y `EMULATOR_LISTENER_PORT_RANGE` [docker].

### Cómo se le habla

- HTTPS en `https://127.0.0.1:9297`, con un certificado propio **nuevo en cada arranque** [órdenes].
- Al arrancar escribe en `~/.aws/emulator/<puerto>/`, con permisos 0600, y lo borra al parar limpio [órdenes]:
  - `emulator_credentials`: clave de acceso y clave secreta **de este arranque** (la de acceso empieza por `EMULATOR`).
  - `config`: un perfil `[default]` con `region = us-east-1`, `endpoint_url`, `ca_bundle` y `signature_version = s3v4` para S3.
  - `ca.pem` y `truststore.p12`.
- Las peticiones van firmadas con las claves de ese arranque; con otras da `AccessDenied` («Sign the request with the emulator credentials») o `SignatureDoesNotMatch` [órdenes]. Unas claves `EMULATOR…` no valen en AWS de verdad.
- La guía lo configura con variables de entorno [apuntar]:

  ```bash
  export AWS_ENDPOINT_URL=https://127.0.0.1:9297
  export AWS_SHARED_CREDENTIALS_FILE=~/.aws/emulator/9297/emulator_credentials
  export AWS_CONFIG_FILE=~/.aws/emulator/9297/config
  export AWS_CA_BUNDLE=~/.aws/emulator/9297/ca.pem
  export AWS_EC2_METADATA_DISABLED=true
  export AWS_DISABLE_HOST_PREFIX_INJECTION=true
  export AWS_REGION=us-east-1
  export AWS_DEFAULT_REGION=us-east-1
  ```

  `AWS_DISABLE_HOST_PREFIX_INJECTION` solo debe ir puesta al hablar con el emulador: en AWS rompe las operaciones que usan prefijo.
- Hay que dejar `127.0.0.1` en el endpoint: así S3 lleva el nombre del bucket en la ruta, que es lo único que el emulador acepta [apuntar].
- Para saber que se habla con él: `aws sts get-caller-identity` da la cuenta `000000000000` y `arn:aws:iam::000000000000:user/emulator` [apuntar].

### Lo que no hace

- **Es sobre todo plano de control.** Donde más se parece a AWS es en crear, ver, cambiar, borrar y listar. El plano de datos varía por servicio [fidelidad]. Una operación sin hacer contesta HTTP 501 `NotImplemented` [fidelidad].
- **Una región y una cuenta por emulador.** Acepta cualquier región en la petición pero no separa los recursos por región. Para dos regiones, dos emuladores en dos puertos [qué es].
- **No evalúa permisos como AWS.** Nunca niega una petición firmada con su clave; no mira políticas de bucket ni de KMS. Algo que AWS niega puede pasar aquí [seguridad].
- **S3 Control no llega**: el SDK mete el número de cuenta en el nombre del host y no se puede quitar [apuntar].
- **No es para dejarlo encendido.** Arrancar para las pruebas y parar, o `--idle-timeout` [qué es].
- Su comportamiento se compara con AWS solo en `us-west-2`, y en `us-east-1` para los servicios globales [qué es].
- Cubre los servicios que tienen modelo en `aws/api-models-aws`. La fidelidad de cada uno se publica como «pasa N de M pruebas» con cada versión, en la página de versiones del repositorio [fidelidad].

### Lo que AWS pide a quien lo usa

- Que siga privado: los puertos, solo en `127.0.0.1`; `0.0.0.0` solo dentro del contenedor. Los puertos de los recursos con endpoint propio no miran la firma [seguridad].
- No correrlo en un equipo donde entren otras personas: cualquier programa de ese equipo llega a sus puertos [seguridad].
- Dejar la autenticación encendida; `--auth off` es «a tu riesgo» [seguridad].
- El código que el emulador ejecuta por ti (el de una función) corre con tus permisos, sin aislar [seguridad].
- Los arreglos de seguridad salen solo en la última versión [seguridad].

### Además

- Trae una skill para agentes: `aws agent-toolkit add-skill --skill-name aws-emulator --region us-east-1`, con AWS CLI 2.35.0 o posterior [repo, empezar].
- Se actualiza varias veces al día, con agentes de IA; el paquete se baja de `…/LTS/latest/` [qué es, docker].

## Lo que sale de ahí para nubeiro (deducido, sin probar)

- **En el Mac mini va en contenedor**, construido allí con el paquete aarch64. No pide el socket de docker: es un contenedor corriente con tope de memoria, al lado de los que ya hay.
- **En main-pc también en contenedor**: Omarchy es Arch y no hay paquete para Arch.
- **Desde main-pc al Mac mini, por túnel ssh** (`ssh -L 9297:127.0.0.1:9297 macmini`). El endpoint sigue siendo `https://127.0.0.1:9297` en los dos sitios, el emulador no se abre a la red y S3 sigue yendo por ruta.
- **Tras cada arranque hay que traer las claves y el certificado** del Mac mini y dejarlos en el perfil de AWS CLI del contexto. El `config` oficial enseña qué lleva ese perfil: `endpoint_url`, `ca_bundle`, región y `s3 signature_version`.
- **«No siempre levantado» ya viene hecho**: `--idle-timeout`.
- **Lo que una receta no podrá hacer ahí**: entrar en una máquina o copiarle ficheros, mirar si una web contesta, lo de dentro por SSM, los access point multirregión (S3 Control), y la receta de MP5162 con sus dos regiones salvo con dos emuladores.
- **Pasar en el emulador no dice que el lab lo permita**: no reproduce los permisos de `LabRole`.

## Probado en main-pc

El 2026-12-06, con la versión 1.0.1046 (del 2026-12-04) en contenedor, Docker 29.9.2 sobre Linux x86_64, AWS CLI 2.37.9 y nubeiro tal como estaba en `6444d80`, con un perfil de AWS CLI hecho a mano en un `HOME` de ensayo.

### La imagen y el arranque

- Construir la imagen tarda 41 s y ocupa 2,39 GB; el paquete son 212 MB. `aws-emulator -v` da versión, fecha y commit.
- Con `docker run -d --rm --name … --user "$(id -u):$(id -g)"` y lo demás como en la guía, `/__admin/health` contesta `ok` a los 0,5 s.
- En reposo usa 218 MiB. Con las tres recetas de abajo y unas cuarenta órdenes sueltas se movió entre 220 y 400 MiB: lejos del tope de 2 GiB.
- `--telemetry off` queda dicho en el registro: «telemetry: disabled».
- `docker stop` tarda 0,2 s: parada limpia, el contenedor desaparece (`--rm`) y los ficheros de `~/.aws/emulator/9297/` se borran. La carpeta queda, vacía.
- `--idle-timeout 20` lo paró solo a los 21 s de la última llamada, igual de limpio. **Mirar `/__admin/health` no cuenta como llamada**: una pantalla puede preguntar el estado sin mantenerlo despierto.
- Cada arranque nace vacío: lo creado antes ya no está.

### El certificado y el perfil

- El certificado es autofirmado (`CN=rcgen self signed cert`) y vale para `localhost`, `127.0.0.1` y `::1`, nada más. **Desde otro equipo, el túnel es el único camino.**
- Un perfil con `region`, `endpoint_url`, `ca_bundle` y `s3.signature_version = s3v4` en `~/.aws/config`, y las dos claves en `~/.aws/credentials`, basta. Las órdenes de nubeiro, con su `--profile emulador --region us-east-1` de siempre, funcionan sin tocar nada, y copiadas a la terminal también.
- nubeiro lo lista como un contexto más, «conectado», con la cuenta `000000000000`.
- Las dos variables de la guía no hacen falta para el catálogo. `AWS_EC2_METADATA_DISABLED` ya va en todas las órdenes de nubeiro. `AWS_DISABLE_HOST_PREFIX_INJECTION` no cambia nada de lo que el catálogo usa: ni la variable ni `disable_host_prefix_injection` en el perfil hacen llegar S3 Control, que sigue saliendo hacia `https://000000000000.127.0.0.1:9297` y da «Could not connect to the endpoint URL».

### Las recetas

| Receta | Ejecutar | Comprobar | Limpiar |
| --- | --- | --- | --- |
| `bucket` | 3 de 3, 2,5 s | 3 bien | todo borrado |
| `red-publica-privada` | 48 de 48, tras crear a mano lo del lab | 22 bien, 1 mal (http), 1 a mano | todo borrado |
| `servidor-web` | 30 de 30, 21 s | 4 bien, 1 mal (http) | todo borrado |

El guion de `bucket` (`nubeiro receta guion bucket`) corre tal cual.

- **Una máquina pasa de `pending` a `running`** en unos 15 s y `aws ec2 wait instance-running` termina. Los `wait` de VPC y subred también.
- **Está el parámetro público de SSM** de Amazon Linux 2023 (`/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-x86_64`) y `resolve:ssm:` vale en `run-instances`. De Windows solo hay `Windows_Server-2022-English-Full-Base`; el catálogo pide la de 2025.
- **Hay VPC por defecto**, con una subred por zona (`us-east-1a` a `us-east-1f`).
- **No está lo que el lab trae puesto**: ni `LabRole`, ni `LabInstanceProfile`, ni el par de claves `vockey`. `run-instances` mira que el perfil de instancia exista y falla con `InvalidParameterValue`. Hay que crearlos tras cada arranque.
- **Las IP públicas son inventadas** (`3.0.0.2`, `3.0.0.3`) y en internet son de otro. La comprobación «responde por http» sale hacia ahí y falla a los 5 s (`salida 28`); `nubeiro entrar`, `copiar` y `llega` irían a una máquina ajena.
- **No separa regiones**: con `--region eu-south-2` se ve la misma VPC.
- Los 18 servicios del catálogo contestan a una orden de listar; `pricing` también.
- Una operación sin hacer: `An error occurred (NotImplemented) when calling the GetCostAndUsage operation: operation GetCostAndUsage is scaffolded but not implemented in this emulator`.

### Parado, o con claves viejas

- Parado, AWS CLI dice `Could not connect to the endpoint URL: "https://127.0.0.1:9297/"`, también si falta el certificado. nubeiro lo da por «desconocido» y aconseja `nubeiro conectar emulador`, que no arregla nada.
- Con las claves de otro arranque: `InvalidClientTokenId`. nubeiro dice «sin conectar» y aconseja lo mismo.

### El Mac mini, mirado sin tocar

- macOS arm64, Docker 29.5.2 sobre colima. La máquina de colima tiene 4 CPU y **3 GiB**, y lo que ya corre allí usa unos 660 MiB: el tope de 2 GiB de la guía no cabe con holgura.
- `docker` está en `/usr/local/bin`, que no está en el `PATH` de una orden lanzada por ssh.
- El puerto 9297 está libre y no hay `~/.aws`.

## Probado en el Mac mini

El 2026-12-06, a mano y por ssh desde main-pc, con la misma versión 1.0.1046.

- La imagen arm64 se construye igual, con el paquete `aarch64`: 41 s, 2,21 GB.
- Arranca sin `--user` y contesta en un segundo. Los ficheros que deja el emulador (usuario 1000 del contenedor) quedan en la carpeta montada de macOS a nombre de quien lo arranca, con permisos 0600.
- Con tope de 1 GiB: 376 MiB al arrancar y 414 MiB tras `bucket` y `servidor-web`. Lo demás que corre allí no se movió.
- Solo escucha en el `127.0.0.1` del Mac mini (lo publica colima).
- El túnel (`ssh -f -N -L 127.0.0.1:9297:127.0.0.1:9297 macmini`) se abre en 130 ms. Por él, la salud contesta con el certificado traído de allí, y nubeiro tal como está pasa `bucket` (3,3 s) y `servidor-web` (22 s): lo mismo que con el emulador aquí.
- Las claves y el certificado se traen con `ssh macmini cat`. Con ellos en la misma ruta de aquí, el perfil es idéntico al de un emulador local.
- `docker stop` allí lo deja sin contenedor y sin ficheros; `ssh -O exit` cierra el túnel y el puerto queda libre aquí.
- Tres trampas: `docker` está en `/usr/local/bin`, que no está en el `PATH` de una orden por ssh; la shell de entrada es fish, así que lo seguro es mandar un guion a `sh -s` por la entrada; y la ruta del zócalo de control de ssh no puede pasar de 108 bytes.

## Sin saber

- Las puntuaciones de fidelidad por servicio de la página de versiones. Lo que importa aquí, qué recetas pasan, lo dirá el ensayo del catálogo (T6).
- Cuánta memoria pide con las recetas grandes (fargate, lotes, web balanceada).
- Cada cuánto conviene reconstruir la imagen: el paquete de `LTS/latest` del día 6 era del día 4.

## Fuentes

- [blog] https://aws.amazon.com/blogs/aws/test-your-applications-against-aws-locally-with-aws-emulator/ (solo el título; la fecha, por The Register: https://www.theregister.com/off-prem/2026/11/12/aws-distills-its-cloud-into-a-local-emulator-that-runs-on-your-pc/5309251)
- [qué es] https://docs.aws.amazon.com/emulator/latest/userguide/what-is-service.html
- [empezar] https://docs.aws.amazon.com/emulator/latest/userguide/getting-started.html
- [docker] https://docs.aws.amazon.com/emulator/latest/userguide/getting-started-docker.html
- [órdenes] https://docs.aws.amazon.com/emulator/latest/userguide/cli-reference.html
- [apuntar] https://docs.aws.amazon.com/emulator/latest/userguide/point-sdk-to-emulator.html
- [seguridad] https://docs.aws.amazon.com/emulator/latest/userguide/security.html
- [fidelidad] https://docs.aws.amazon.com/emulator/latest/userguide/fidelity.html
- [repo] https://github.com/aws/aws-emulator · pruebas: https://github.com/aws/aws-emulator-evaluation-suite
