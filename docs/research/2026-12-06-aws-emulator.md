# AWS Emulator: lo que hay que saber para usarlo desde nubeiro

Fecha: 2026-12-06 · Para: `docs/work/2026-12-06-emulador.md` · Fuentes: la guía oficial y el repositorio de AWS, leídos hoy. Nada de esto está probado en casa todavía: lo prueba la tarea T1.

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

## Sin saber

- Para qué nombres vale el certificado. Si solo vale para `127.0.0.1`, el túnel es el único camino desde otro equipo.
- Qué servicios del catálogo pasan y cuánto: no he podido leer las puntuaciones de la página de versiones. Son `ec2`, `s3api`, `batch`, `elbv2`, `ssm`, `iam`, `ecs`, `efs`, `dynamodb`, `rds`, `autoscaling`, `ecr`, `sns`, `scheduler`, `budgets`, `cloudwatch`, `logs`, `sts`.
- Si una máquina pasa de `pending` a `running` y si `aws ec2 wait` termina.
- Si están las imágenes (AMI) y los parámetros públicos de SSM que usan las recetas.
- Si `AWS_DISABLE_HOST_PREFIX_INJECTION` y `AWS_EC2_METADATA_DISABLED` tienen equivalente en el perfil o tienen que ir en el entorno de cada orden.
- Cuánta memoria pide con una receta entera montada.
- Qué versión es la última y cada cuánto conviene reconstruir la imagen.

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
