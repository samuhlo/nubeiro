# nubeiro · catálogo del curso

Todo lo de AWS hecho en el máster, convertido en recetas, variantes y piezas. Sacado de `~/CLASES`, de los scripts sueltos de `~` y del vault (repasado el 2026-12-03; MP5162 añadido el 2026-12-04). Entra todo; lo redundante se junta en una receta con variantes.

## De práctica a receta

| Módulo | Práctica | Receta | Variante |
|---|---|---|---|
| MP5160 | UD4 lab puntuable (etiquetas en una VPC) | 10 etiquetar y verificar | `ud4` |
| MP5161 | 02 guiada EC2 → AMI | 3 servidor web | `practica-02` |
| MP5161 | A1 puntuable EC2, EBS, AMI | 3 servidor web | `a1` |
| MP5161 | 03 ALB | 4 web balanceada | `practica-03` |
| MP5161 | 05 guiada Auto Scaling + ALB | 4 web balanceada | `practica-05` |
| MP5161 | A2 puntuable Auto Scaling + ALB | 4 web balanceada | `a2` |
| MP5161 | UD3 puntuable ECS, ECR, EFS | 6 contenedor en fargate | `ud3-pi` |
| MP5162 | UD2 puntuable: replicación entre regiones y punto de acceso multirregión | 11 bucket en dos regiones | `ud2-mrap` |
| MP5162 | Estimación de costes de S3 (cálculo, no crea nada) | 12 coste de s3 | `ud2-costes` |
| MP5163 | Lab VPC en 9 pasos (con NAT y bucket) | 1 red pública y privada | `lab-9-pasos` |
| MP5163 | 2.5 VPC por CLI | 1 red pública y privada | `practica-2.5` |
| MP5163 | 2.6 Peering | 2 peering entre dos vpc | `practica-2.6` |
| MP5164 | Windows Server desde Marketplace | 5 windows con rdp | `acmecorp` |
| MP5164 | U02 T01–T03 Batch | 7 trabajos por lotes | `t01`, `t02`, `t03` |
| MP5164 | Presupuesto de 1 USD | 9 presupuesto | `acmecorp` |
| AWS Academy | Module 8 Activity 8: Work with Amazon S3 | 13 bucket compartido con aviso | — |
| AWS Academy | Challenge Lab: web estática del café | 14 web estática en s3 | — |

Redundancias juntadas: la red de cada región de la receta 11 es la mitad pública de la receta 1; la 2.5 también; las prácticas 03, 05 y A2 son la misma arquitectura con o sin auto scaling; la 02 y la A1 son el mismo ciclo de vida con distintos nombres.

## Recetas

### 1 · red pública y privada
VPC, subredes, internet gateway y su ruta, grupos de seguridad, una máquina en cada subred.
Sí/no: subred privada · máquinas · IP privada fija · bastión (SSH e ICMP a la privada solo desde la pública) · NAT gateway con IP elástica y ruta en la privada · NACL propias (sin estado: vuelta y puertos efímeros 1024-65535) · bucket S3 privado con un fichero · endpoint de S3 (interfaz con SG 443, o gateway) · `LabInstanceProfile` en las máquinas · claves propias en vez de `vockey`.
- `lab-9-pasos`: `cloud-samu` 10.0.0.0/16 · `cloud-publica` 10.0.1.0/24 · `cloud-privada` 10.0.2.0/24 · us-east-1a · t3.micro · IP 10.0.1.10 y 10.0.2.10 · `SG-cloud-publica`, `Sg-cloud-privada` · NAT `ng-samu` · bucket con `proba.txt` · claves `clave-cloud-publica`, `clave-cloud-privada`.
- `practica-2.5`: `Cloud-Samuel-2` 192.168.0.0/16 · `Subred-CLI-Publica` 192.168.1.0/24 · `IGW-CLI` · `RT-CLI-Publica` · sin privada ni máquinas.

### 2 · peering entre dos vpc
Conexión, aceptación, etiqueta, rutas en los dos sentidos, reglas de SG y NACL para 22 e ICMP. Las dos VPC se eligen de lo que hay.
- `practica-2.6`: `Peering-VPC1-a-VPC2` entre `cloud-samu` y `cloud-samu-2`.

### 3 · servidor web
Máquina con Apache por user-data, grupo de seguridad y etiquetas.
Sí/no, y también como piezas sueltas después: segundo disco (creado, adjuntado y, en una máquina nueva, formateado y montado por user-data, con xfs o ext4 y donde se diga) · ampliar un volumen · cambiar el tipo (parar, cambiar, arrancar) · crear una AMI · lanzar una copia desde la AMI · alarma de CPU en CloudWatch.
Ampliar los discos y cambiar el tipo cae en la máquina, antes de la AMI, o en la copia, después de lanzarla (`cambios_en_copia`).
Con el perfil de instancia, tras ampliar un disco su sistema de archivos se agranda por dentro (pieza `disco-crecer`) y, si los cambios van en la copia, al final se enseña por dentro: cpu, memoria, discos y Apache. También las comprobaciones de dentro van por Systems Manager: que el segundo disco está montado y que el sistema de archivos de la copia ocupa el disco ampliado. Sin perfil, eso queda como comprobación a mano.
Antes de crear la AMI y antes de parar una máquina para cambiarle el tipo se espera a que haya terminado de arrancar (sus comprobaciones de estado en `ok`): el user-data solo corre una vez, y parada a medias la copia se quedaba con la página de la máquina de la que salió (visto en el lab, 2026-12-07). Son un par de minutos más en la copia.
- `practica-02`: `ec2-web-base` · AL2023 · t3.micro · `vockey` · SG 22 y 80 · disco raíz 8→10 GiB · `ami-web-apache` · `ec2-web-copia` con `SG-web` (AWS no deja que un grupo se llame `sg-…`).
- `a1`: `ec2-base` t2.micro en us-east-1d · `disco_aux` gp3 de 8 GiB con ext4 en `/mnt/disco_aux` · `ami-servidor-web` · `ec2-web`, y en ella, como dice el enunciado («En ec2-web ampliar disco_aux de 8 a 12 GiB y cambiar a un tipo con más vCPU y RAM»), el disco a 12 GiB y t2.micro→t2.medium · `SG-EC2-Base` (22), `SG-EC2-Web` (22, 80, 443) · etiquetas `proyecto=MP5161-UD2`, `funcion=…`, `responsable=Samuel-Lopez-Lopez` · alarma CPU > 80 %.

### 4 · web balanceada
Dos subredes públicas en dos zonas (en VPC nueva o en la por defecto), grupo del balanceador y grupo de los servidores encadenados (80 a los servidores solo desde el SG del ALB), plantilla de lanzamiento, grupo de destino, ALB con su listener.
Elección: máquinas fijas desde la plantilla, o grupo de auto scaling.
Sí/no: política target tracking de CPU · IMDSv2 obligatorio · `LabInstanceProfile` · sin puerto 22 ni clave · prueba de carga por SSM · cambiar la capacidad deseada.
- `practica-03`: VPC por defecto 172.31.0.0/16 · `subred-alb-01` 172.31.128.0/24 (1a), `subred-alb-02` 172.31.129.0/24 (1b) · `rt-alb` · `alb-web`, `servidores-web` · `web-template` · `ec2-subred-01/02` · `tg-web` · `alb-web-balancer` · máquinas fijas.
- `practica-05`: `lt-web-ud2` · `asg-web` 1/2/3 · gracia 300 s · `tg-web` · `alb-web` · sin política.
- `a2`: `VPC-A2` 10.0.0.0/16 · `Subnet-A2-Public-A/B` · `IGW-A2` · `RT-A2-Public` · `SG-A2-ALB`, `SG-A2-EC2` · `LT-A2-Web` · `TG-A2-Web` · `ALB-A2` · `ASG-A2-Web` 2/2/4 · `CPU-A2-Target50` al 50 % · IMDSv2 · etiquetas `Project=A2` · carga por SSM 600 s.

Aprendido en la 03: la guía daba un CIDR que se solapaba. Se comprueba el solape con lo que ya hay antes de crear.

### 5 · windows con rdp
Máquina Windows, SG 3389 solo desde mi IP, disco gp3, par de claves propio y obtención de la contraseña.
- `acmecorp`: Windows Server 2025 · t3.micro · `acmecorp-windows-rdp` · 30 GiB.

### 6 · contenedor en fargate
Repositorio ECR con etiquetas inmutables, construir y subir la imagen (necesita `docker`), clúster, definición de tarea, ejecutar la tarea en subred pública con IP pública, SG con 80 desde mi IP.
Sí/no: nueva revisión cambiando variables de entorno · EFS con access point, SG 2049 solo desde la tarea y montaje con TLS · parar y relanzar para ver la persistencia.
- `ud3-pi`: `ud3-pi-web` · tag `pi-v1` · 256 CPU, 512 memoria, X86_64 · `APP_TITULO`, `APP_VERSION=config-A` → `config-B` · EFS en `/datos`, UID/GID 1000, 0755 · nombres `ud3-pi-<id>-cluster`, `-task-role`.

Se hizo en la cuenta del instituto (SSO, eu-north-1) y creando un rol propio. En Learner Lab no se pueden crear roles: la receta pregunta si crea el rol o usa `LabRole`.

### 7 · trabajos por lotes
Entorno de cómputo Fargate, cola, definición de trabajo, envío.
Sí/no: programación con EventBridge Scheduler · trabajo que falla, con reintentos · ver el resultado en CloudWatch Logs.
- `t01`: `samuh-batch-fargate-env` máx. 1 vCPU · `samuh-batch-queue` prioridad 100 · `samuh-procesar-pedidos` · `public.ecr.aws/amazonlinux/amazonlinux:latest` · 0,25 vCPU, 512 MiB · `sleep 15; exit 0` · `LabRole`.
- `t02`: lo anterior más `rate(5 minutes)`, Europe/Madrid.
- `t03`: `samuh-procesar-pedidos-fallo` · `exit 1` · 2 intentos.

Trampa conocida: con cola FIFO la prioridad de programación del trabajo va vacía.

### 8 · bucket con ficheros
Bucket privado, subir ficheros, y opcionalmente versionado. Es parte de las recetas 1 y 11 y también va suelta.

### 9 · presupuesto
Presupuesto mensual con aviso. En Learner Lab no se puede verificar el correo; se avisa.
- `acmecorp`: `AcmeCorp-Windows-Pruebas` · 1 USD.

### 10 · etiquetar y verificar
Sobre un recurso que ya existe: comprobar identidad, poner una etiqueta, cambiarla, quitarla, enseñando el estado tras cada paso. No crea nada.
- `ud4`: perfil `ud4` · VPC existente · `LabUD4=<id>` → `<id>-Verificado` → quitada.

### 11 · bucket en dos regiones
Dos buckets privados con versionado, uno en cada región; una regla que replica de uno al otro; un punto de acceso multirregión (MRAP) con los dos; y ficheros de prueba. Para probarlo desde dentro, en cada región una VPC con subred pública, internet gateway, ruta y una máquina con `LabInstanceProfile`.
Es la primera receta que trabaja en dos regiones a la vez: cada paso dice en cuál cae (ver `recetas.md`, «Varias regiones»).
Sí/no: red y máquina en cada región · replicación · prefijo de la regla, o todo el bucket · replicar también de vuelta (no se hizo en la práctica) · replicar los marcadores de borrado · punto de acceso multirregión · ficheros de prueba.
- `ud2-mrap`: regiones us-east-1 («Virginia») y us-west-2 («Oregon»).
  - Virginia: `LabVPC-Virginia-samuel_l` 10.0.0.0/24 · `SubRed-Host-Virginia-samuel_l` 10.0.0.0/28 en us-east-1a · `ig-Virginia-samuel_l` · `tr-pública-Virginia-samuel_l` · `Host-PC-Virginia-samuel_l` t3.micro, AL2023, IP pública, `LabRole`, IMDSv2, clave `vockey` · le tocó la 10.0.0.10.
  - Oregón: `LabVPC-Oregon-samuel_l` 10.0.1.0/24 · `SubRed-Host-Oregon-samuel_l` 10.0.1.0/28 en us-west-2a · `ig-Oregon-samuel_l` · `tr-pública-Oregón-samuel_l` · `Host-PC-Oregón-samuel_l`, igual que la otra pero con clave `OregonKeys` · le tocó la 10.0.1.5.
  - Buckets `virginia-samuel-l-4822` y `oregon-samuel-l-4822` (las cuatro últimas cifras de la cuenta), privados, con versionado.
  - Regla «Replicar datos en Oregon»: de Virginia a Oregón, prioridad 1, solo el prefijo `datos/`, misma clase de almacenamiento, rol `LabRole`, sin KMS, sin control de tiempo, sin marcadores de borrado.
  - MRAP `mrap-virginia-oregon-samuel-l`.
  - Ficheros: `info.txt` distinto en cada bucket («Servidor de Virginia», «Servidor de Oregón») y `datos/fichero.txt` («Bienvenid@s») subido solo en Virginia.

Los nombres están tal cual salen en la memoria: unos llevan «Oregon» y otros «Oregón».

Comprobaciones: versionado activo en los dos · la regla está activa y con su prefijo · `datos/fichero.txt` está en el destino y marcado como réplica · `info.txt` es distinto en cada bucket (queda fuera del prefijo) · el MRAP está listo y tiene los dos buckets · por el MRAP se lee `datos/fichero.txt` desde aquí · desde cada máquina, el MRAP devuelve el `info.txt` de su región (por SSM; si no contesta, a mano por SSH, que es como se hizo).

Aprendido en la práctica y en la ayuda de AWS CLI:
- Un bucket no admite `_` ni mayúsculas y su nombre es único en todo AWS: `samuel_l` pasa a `samuel-l` y se le añade algo de la cuenta.
- En us-east-1 el bucket se crea sin `LocationConstraint`; en cualquier otra región es obligatorio.
- La replicación exige versionado en los dos buckets, y solo copia lo que se sube después de crear la regla.
- El rol de la replicación es `LabRole`: en el lab no se puede crear otro.
- `vockey` solo existe en us-east-1. En la otra región hay que crear un par de claves. La AMI también tiene un id distinto en cada región.
- Las órdenes del MRAP son de `aws s3control`, piden el número de cuenta y van siempre a us-west-2, estén donde estén los buckets. Crear y borrar no terminan al volver la orden y no tienen `wait`: hay que preguntar el estado hasta que diga `READY`. Tarda minutos.
- El MRAP no copia nada: manda cada petición al bucket más cercano. Sin replicación, cada región devuelve lo suyo; eso es lo que enseña `info.txt`.
- Por el MRAP se lee con su ARN en lugar del nombre del bucket: `aws s3 cp s3://arn:aws:s3::<cuenta>:accesspoint/<alias>.mrap/info.txt -`.
- Para limpiar: primero el MRAP, después vaciar cada bucket con todas sus versiones y marcadores de borrado (`aws s3 rm` no basta con versionado), y al final los buckets.

No sale en la memoria y falta por saber: el grupo de seguridad de las máquinas (nombre y reglas) y el enunciado original.

### 12 · coste de s3
No es una receta para quien usa nubeiro: sale en la calculadora (`nubeiro coste s3`), no entre las recetas. No crea nada: calcula. Pide, por bucket, la región y cuánto se guarda, cuánto entra y cuánto sale al mes; y qué clases comparar. Enseña la tabla por bucket y clase, con el total. No necesita estar conectado.
Sí/no: segundo bucket · contar la recuperación de Standard-IA (lo leído se paga aparte) · cada bucket con su propia franquicia, como si fueran cuentas distintas · añadir Glacier Deep Archive como referencia.
- `ud2-costes`: bucket 1 en us-east-1 con 500 GB guardados, 50 GB de entrada y 100 GB de salida · bucket 2 en us-west-2 con 5 TB, 3 TB y 10 TB · clases Standard y Standard-IA · 1 TB = 1.024 GB · tarifas del 2026-12-04.
- `ud2-costes-recuperacion` y `ud2-costes-franquicia`: lo mismo con la recuperación contada, o con 100 GB gratis por bucket. Son los otros dos casos del ejercicio; así cada variante lleva sus cifras esperadas.

Glacier Deep Archive no es un sí/no: se escribe `deep-archive` en las clases que se comparan (la tarifa no trae precio de recuperación de Deep Archive; con la recuperación a sí, nubeiro lo dice en vez de inventarlo).

Comprobaciones (los resultados del ejercicio, que sirven de prueba de la calculadora): bucket 1, 11,50 $ en Standard y 6,25 $ en Standard-IA · bucket 2, 1.039,36 $ y 985,60 $ · con recuperación, 7,25 $ y 1.088,00 $ · con franquicia propia, el bucket 2 baja a 1.030,36 $ y 976,60 $.

Tarifas de partida, de la nota del ejercicio (iguales en Virginia y Oregón): Standard 0,023 $/GB-mes en los primeros 50 TB · Standard-IA 0,0125 · Glacier Deep Archive 0,00099 · entrada 0 · salida a internet: 100 GB gratis al mes para toda la cuenta, 0,09 $/GB los 10 TB siguientes y 0,085 los 40 TB siguientes · recuperación de Standard-IA 0,01 $/GB.

Lo que hay que saber:
- Los 100 GB gratis de salida son de la cuenta entera, no de cada bucket. Se gastan en el orden en que se escriben los buckets.
- Las clases son alternativas: la tabla compara, no suma columnas.
- No cuenta peticiones, impuestos, mínimos de Standard-IA (128 KB y 30 días) ni replicación. La pantalla lo dice.
- `nubeiro tarifa actualizar s3` pide los precios con `aws pricing get-products`, que solo responde en unas pocas regiones (us-east-1 entre ellas) y devuelve cada producto como un texto con JSON dentro. Learner Lab no la deja usar (AccessDenied, 2026-12-05); la cuenta del instituto sí. Sin permiso, se queda el archivo con su fecha.

### 13 · bucket compartido con aviso
Bucket `mompopcafe-<cuenta>` (la política de mediacouser solo deja tocar `mompopcafe-*`), las imágenes de una carpeta tuya en `images/`, el tema `s3NotificationTopic` con la política que deja publicar a S3 desde ese bucket, la suscripción de un correo y el aviso de `s3:ObjectCreated:*` y `s3:ObjectRemoved:*` bajo `images/`.
Lo de IAM y la consola (revisar mompopuser, el grupo mediaco y mediacouser; entrar como mediacouser) y las pruebas como mediacouser van como comprobaciones a mano. Las imágenes del ejercicio están en el CLI Host: se traen con `scp`.

### 14 · web estática en s3
Bucket en us-east-1 sin el bloqueo de acceso público, con ACLs (BucketOwnerPreferred), alojamiento de web con `index.html` y política de lectura pública; la web de una carpeta tuya; versionado; dos reglas de ciclo de vida separadas para las versiones anteriores (Standard-IA a los 30 días, borrar a los 365); un segundo bucket con versionado en otra región y replicación de todo el bucket con `CafeRole`, sin lo que ya había.
Al limpiar, lo que subió nubeiro se borra por su versión; lo que se suba después a mano (y sus réplicas) se borra antes con la acción «vaciar un bucket».

## Piezas

Cada receta se compone de piezas. Cada pieza se puede lanzar sola, y aparece como acción en el explorador sobre su tipo de recurso.

| Grupo | Piezas |
|---|---|
| red | vpc · subred · ip pública automática · internet gateway · nat gateway · ip elástica · tabla de rutas · ruta · asociar tabla · grupo de seguridad · regla (añadir, quitar) · nacl · regla de nacl (y de ping) · asociar nacl · endpoint (de gateway o de interfaz) · peering (crear, aceptar) |
| cómputo | máquina · parar, arrancar, reiniciar · cambiar tipo · par de claves · contraseña de windows · volumen · adjuntar, soltar · ampliar volumen · imagen · plantilla de lanzamiento · nueva versión de plantilla · máquina desde plantilla · máquina windows |
| balanceo | grupo de destino · registrar una máquina · balanceador · listener · auto scaling · capacidad · política de escalado · la cronología de un auto scaling (sus actividades y los cambios de sus alarmas, en orden) |
| almacenamiento | bucket · subir fichero · subir una carpeta · web estática · lectura pública · ciclo de vida de las versiones viejas · aviso de cambios a sns · versionado · vaciar bucket (con sus versiones) · regla de replicación · punto de acceso multirregión (crear, borrar) · leer por el punto de acceso · sistema efs · destino de montaje · access point |
| contenedores | repositorio ecr · construir y subir imagen · clúster · definición de tarea · nueva revisión · ejecutar tarea · parar tarea · rol de tareas (fuera de Learner Lab) |
| bases de datos | grupo de subredes de rds · base de datos en rds (mariadb, mysql o postgresql; la contraseña la gestiona rds en secrets manager) · tabla de dynamodb (con o sin clave de ordenación) · poner un elemento. **Sin pasar por un lab** |
| identidad | usuario de iam · grupo de iam · meter un usuario en un grupo · dar una política a un grupo. En Learner Lab IAM está cerrado: valen en la cuenta del instituto. **Sin pasar por un lab** |
| lotes | entorno de cómputo · cola · definición de trabajo · enviar trabajo · leer sus logs · programación |
| dentro de la máquina | formatear y montar un disco (fstab por UUID) · agrandar el sistema de archivos tras ampliar un disco · ver la máquina por dentro (cpu, memoria, discos, servicios) · cargar la cpu un rato. Van por Systems Manager; el mismo guion entra por ssh con `nubeiro entrar --pieza` |
| por qué no llego | a una máquina (encendida y sana, ip pública, ruta a internet, grupo de seguridad, nacl) · a un balanceador (activo, de cara a internet, listener, grupo de seguridad, destinos sanos). Solo miran; son lo que pasa `nubeiro llega` |
| varios | quién soy · etiquetas (poner, cambiar, quitar) · alarma · orden por ssm (en una máquina o en las de un auto scaling) · presupuesto · tema de sns · correo al tema |

## Tipos de recurso del explorador

vpc · subred · tabla de rutas · internet gateway · nat gateway · ip elástica · grupo de seguridad · nacl · endpoint · peering · máquina · volumen · instantánea · imagen · par de claves · plantilla de lanzamiento · grupo de destino · balanceador · auto scaling · bucket · punto de acceso multirregión · efs · base de datos · tabla de dynamodb · repositorio ecr · clúster ecs · definición de tarea · tarea · entorno batch · cola · definición de trabajo · trabajo · programación · alarma · presupuesto · tema de sns · usuario de iam · grupo de iam · rol de iam

## Simulacros

Enunciados al estilo de los puntuables, con otros nombres y otros números, para practicar sin instrucciones. Cada uno se corrige con la receta que lo resolvería.

| Simulacro | Se parece a | Receta |
|---|---|---|
| `servidor-desde-imagen` | MP5161 · A1 | 3 servidor web |
| `web-que-escala` | MP5161 · A2 | 4 web balanceada |
| `red-con-bastion` | MP5163 · laboratorio de VPC | 1 red pública y privada |

## Valores que cambian entre enunciados

Son los que el formulario pone delante. El resto va en «avanzado».

- **Quién eres:** `samuel_l`, `samu`, `samuh`, `ue566714`, `Samuel-Lopez-Lopez`. Cambia según el profesor.
- **Prefijo de la práctica:** `A2`, `ud3-pi`, `cloud-`, `acmecorp-`.
- **Nombres:** de un patrón por tipo de recurso, o de la variante.
- **Etiquetas:** `Name` siempre; además `Project`, o `proyecto` / `funcion` / `responsable`, o la que diga el enunciado.
- **Dónde:** la región, y el apodo que entra en los nombres (`Virginia`, `Oregon`). Hasta MP5162 siempre fue una sola.
- **Red:** CIDR, zonas, IP privada fija.
- **Almacenamiento:** nombre del bucket (único en todo AWS, sin `_`), prefijo que se replica, sentido de la replicación.
- **Máquina:** tipo, AMI, clave (`vockey`, propia o ninguna), disco, user-data.
- **Acceso:** puertos (22, 80, 443, 3389, 2049, ICMP) y origen (todos, mi IP, otro grupo, una IP).
- **Escalado:** mínimo, deseado, máximo, objetivo de CPU.
- **Contenedores y lotes:** CPU, memoria, imagen, comando, variables, intentos.
- **Costes:** región, GB o TB guardados, de entrada y de salida, y las clases que se comparan.

## Lo que hay que saber de cada sitio

**Learner Lab**
- Regiones `us-east-1` y `us-west-2`, las dos usadas en MP5162; el lab no deja otras. Sesión de unas horas; al reiniciar el lab cambian las credenciales.
- Tres credenciales: access key, secret key y session token, de «AWS Details».
- `vockey` ya existe (se descarga como `labsuser.pem`), pero solo en us-east-1. En us-west-2 se crea un par propio.
- `LabRole` y `LabInstanceProfile` ya existen y son los únicos roles: **no se pueden crear roles**. `LabRole` sirvió también como rol de replicación de S3.
- Solo algunos tipos de instancia. Vistos: t2.micro, t2.medium, t3.micro.
- La IP pública cambia al parar y arrancar.
- Budgets no deja verificar correos.

**Cuenta del instituto**
- Entrada por SSO. Usada en eu-north-1; un rol del instituto estaba limitado a eu-south-2.
- Aquí sí se pueden crear roles.

## Lo que falta de MP5162

- El módulo se llama de bases de datos, pero lo guardado hasta ahora es almacenamiento (S3). Para cuando llegue una práctica de RDS o DynamoDB ya hay piezas y tipos de recurso (2026-12-06), escritos contra los modelos de AWS CLI y sin pasar por un lab: la primera práctica dirá qué les falta, y de ella saldrá la receta.
