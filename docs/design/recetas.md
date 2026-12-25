# nubeiro · formato de los archivos

Lo que nubeiro sabe hacer está en cinco tipos de archivo. Este documento fija su forma. Es una propuesta de partida: los nombres de las claves pueden afinarse al implementar, la estructura no.

```
aws/
  proveedor.yaml               qué programa es, cómo saber quién soy, enlaces a la consola
  emulador.yaml                cómo se construye, se arranca y se para su emulador, si lo tiene
  recursos/vpc.yaml            cómo listar, ver y qué se le puede hacer a un tipo de recurso
  listas/zonas.yaml            de dónde salen las opciones de un valor «eleccion»
  piezas/vpc-crear.yaml        una operación
  tarifas/s3.yaml              precios de lista, con fecha y fuente
  recetas/red-publica-privada/
    receta.yaml                una práctica entera
    user-data.sh               ficheros que la receta usa
```

Los de serie van dentro del ejecutable (`catalogo/`); los propios, con la misma forma, en `~/.config/nubeiro/`. Uno propio con el mismo nombre gana al de serie; si el propio está roto, no se usa ninguno de los dos y `receta comprobar` lo dice. Dentro de un archivo, otro se nombra entero (`aws/piezas/nat-crear`) o solo por su nombre (`nat-crear`).

Las claves que el formato no conoce son un error con su línea, también dentro de pasos, valores y esperas.

## Sustituciones

Dentro de cualquier orden o fichero, `{…}` se sustituye antes de ejecutar:

| Forma | Qué pone |
|---|---|
| `{vpc_cidr}` | un valor de la receta o algo guardado por un paso anterior |
| `{perfil.alumno}` | un dato de `perfil.yaml` |
| `{patron:vpc}` | el nombre que sale del patrón de ese tipo de recurso |
| `{etiquetas:vpc}` | el `--tag-specifications` completo: `Name`, las etiquetas del perfil y las de la receta. `Name` sale del valor `vpc_nombre`; `{etiquetas:subnet:publica_nombre}` dice de qué valor sale. La forma la pone `proveedor.yaml` (`etiquetas`) |
| `{fichero:user-data.sh}` | la ruta a ese fichero, ya con sus propias sustituciones hechas |
| `{fichero64:user-data.sh}` | el contenido de ese fichero, con sus sustituciones, en base64 (el user-data de una plantilla de lanzamiento). Vale también dentro de otro fichero (`plantilla.json` lleva `"UserData": "{fichero64:user-data-web.sh}"`); es lo único que vale dentro de un fichero, además de valores y guardados |
| `{mi_ip}` | la IP pública desde la que se trabaja, con `/32`. Se pregunta una vez, con la orden `mi_ip` de `proveedor.yaml`, y solo si hace falta |
| `{cuenta}` | el número de cuenta del contexto; `{cuenta.fin}` son sus cuatro últimas cifras |
| `{region}` | la región en la que cae el paso |
| `{patron:subred:Publica}` | el patrón con su `{papel}` puesto |
| `{elemento}`, `{elemento.Key}` | solo en un paso con `repite` |
| `{escenario}` | solo en las líneas de un `calcula` |

Lo sustituido se escribe como en bash según dónde caiga: fuera de comillas, citado si lleva espacios o símbolos (`Values='cloud samu'`); dentro de comillas, solo escapado. Un valor de tipo lista da varios argumentos fuera de comillas y va separado por comas dentro. Mientras se enseña lo que va a pasar, lo que un paso todavía no ha guardado sale como `<vpc_id>`.

En los ficheros (user-data, JSON) la regla es más laxa: solo es sustitución `{nombre}` con un nombre limpio (letras, cifras, `_`, y `.` o `:` para las partes); las demás llaves son del fichero y `${…}` es de bash.

Un valor por defecto puede usar otros valores (`"SG-{vpc_nombre}"`), el perfil, los patrones, `{cuenta}` y `{region}` (la del contexto: `"proba-{cuenta}-{region}"`); `{mi_ip}` no, que se pregunta al lanzar la orden. Si cambias un valor, se recalculan los que salen de él y no has tocado tú; lo que has escrito tú y lo detectado no se recalculan.

nubeiro añade por su cuenta `--profile`, `--region`, `--output json` y `--no-cli-pager`. La región es la del contexto, salvo que el paso diga otra (ver «Varias regiones»).

Las llaves son de nubeiro. Cuando una orden necesita JSON o la forma abreviada de AWS con llaves propias (`Regions=[{Bucket=…}]`), ese trozo va en un fichero de la receta y se pasa con `file://{fichero:…}`.

## Receta

```yaml
receta: red-publica-privada
titulo: red pública y privada
servicios: [vpc, ec2]         # los que usa, de proveedor.yaml; el principal primero
proveedor: aws
origen: MP5163 · laboratorio VPC en 9 pasos
programas: [aws, curl]
describe: >
  Una VPC con una subred que sale a internet y otra que no,
  y una máquina en cada una.

valores:
  vpc_nombre:   { titulo: vpc · nombre,    defecto: "{patron:vpc}" }
  vpc_cidr:     { titulo: vpc · cidr,      tipo: cidr, defecto: 10.0.0.0/16 }
  publica_cidr: { titulo: pública · cidr,  tipo: cidr, dentro_de: vpc_cidr, defecto: 10.0.1.0/24 }
  zona:         { titulo: zona,            tipo: eleccion, de: aws/zonas }
  nat:          { titulo: nat gateway,     tipo: si_no, defecto: no }
  tipo:         { titulo: tipo,            tipo: eleccion, de: aws/tipos-instancia, defecto: "{perfil.defecto.tipo}" }
  dns_nombres:  { titulo: nombres dns,     tipo: si_no, defecto: sí, avanzado: sí }

variantes:
  lab-9-pasos:
    describe: los valores del laboratorio de MP5163
    vpc_nombre: cloud-samu
    publica_nombre: cloud-publica
    ip_fija_publica: 10.0.1.10
  practica-2.5:
    describe: la VPC de la práctica por CLI
    vpc_nombre: Cloud-Samuel-2
    vpc_cidr: 192.168.0.0/16

pasos:
  - id: vpc
    titulo: vpc
    explica: >
      Una VPC es tu red privada dentro de AWS. El bloque CIDR dice cuántas
      direcciones tiene; de él salen después las subredes.
    existe: >
      aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: >
      aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    guarda: { vpc_id: Vpc.VpcId }
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
    consola: vpc

  - id: nat
    titulo: nat gateway
    cuando: nat
    usa: aws/piezas/nat-crear
    con: { subred_id: "{publica_id}" }

comprobaciones:
  - titulo: la pública responde por http
    orden: curl -s -m 5 http://{publica_ip}
    contiene: "{perfil.alumno}"
  - titulo: la privada no tiene ip pública
    orden: aws ec2 describe-instances --instance-ids {privada_id}
    extrae: "Reservations[0].Instances[0].PublicIpAddress"
    es: null
  - titulo: ssh a la privada desde la pública
    manual: entra por ssh a la pública y desde ahí a la privada
```

Una receta (y una pieza) puede llevar además `resumen` (lo que lleva, en pocas palabras: «vpc, subredes, igw, máquinas», para la lista), `grupo` (el apartado en la lista de recetas: redes, cómputo…), `orden` (su sitio dentro del grupo: el número del catálogo; sin él, detrás y por nombre), `patrones` propios que se suman a los del perfil y `etiquetas` propias.

### El esquema

El esquema es el dibujo, en texto, de lo que monta la receta: qué va dentro de qué, quién habla con quién y con qué nombres. nubeiro lo saca de los pasos y de los valores, así que cambia con lo que se elige. **No se escribe a mano:** un paso con `usa` ya se sabe dibujar por su pieza, y a uno con su propia `orden` se le pone `dibuja`:

```yaml
  - id: vpc
    titulo: vpc por defecto
    dibuja: { es: vpc, nombre: por defecto }
    orden: aws ec2 describe-vpcs --filters Name=is-default,Values=true
    guarda: { vpc_id: "Vpcs[0].VpcId" }
```

`dibuja` es una cosa, una lista de ellas, o `"no"` si el paso no cambia nada que se vea (leer una ip):

| Clave | Qué pone |
|---|---|
| `es`, `nombre`, `dentro` | un recurso creado o encontrado, su nombre y, si no se deduce, dónde está. Un paso con `consola` ya lo es, de ese tipo, y se llama como el primer valor acabado en `_nombre`. Lo que el paso guarda pasa a ser ese recurso |
| `nota`, `en` | una línea dentro de su caja: `{ nota: versionado }`, `{ en: "{recurso_id}", nota: "{clave}={valor}" }` |
| `de`, `a`, `texto` | una flecha con su rótulo: `{ de: "{alb_arn}", a: "{tg_arn}", texto: "{puerto}" }`. Con `fuera: sí`, una punta puede no ser un recurso (`de: internet`, `a: "{correo}"`) |
| `lleva`, `en` · `va_en` | algo que otro lleva puesto: `{ en: "{subred_id}", lleva: "{tabla_id}" }`, o este recurso en otro, `{ va_en: "{maquina_id}" }` |
| `quita` | un recurso que deja de estar |
| `cuando` | solo si ese sí/no se cumple |

- Sin `en`, `de` o `a` es el recurso del paso o, si no crea ninguno, aquel sobre el que actúa la pieza.
- Una flecha a algo que se lleva puesto (un grupo de seguridad, una tabla de rutas) sale en quien lo lleva: una regla entre dos grupos se ve entre sus máquinas.
- Lo que no cabe como línea se dice debajo, con palabras.
- `esquema: |2` escribe el dibujo a mano. Solo se usa si algún paso lanza una orden que no dice qué monta; hasta 44 columnas cabe en la ficha de una terminal de 80, y `receta comprobar` da error por encima de 72.

### Claves de un valor

`titulo`, `explica`, `tipo` (`texto`, `cidr`, `numero`, `si_no`, `eleccion`, `recurso`, `lista`, `region`, `tamaño`, `carpeta`), `defecto`, `avanzado`, `cuando` (solo se pregunta si otro valor está a sí; un sí/no que no se pregunta cuenta como no: el NAT, si no hay subred privada; y cualquier otro que no se pregunta vale su defecto, aunque la variante diga otro: con «claves propias» a no, las máquinas usan `vockey`), `de` (de dónde sale la lista de opciones), `dentro_de` y `sin_solape` para CIDR, y `crea` para una carpeta que puede no existir todavía.

Un valor de tipo `tamaño` se escribe con su unidad (`500 GB`, `5 TB`) y se guarda en GB; cuántos GB tiene un TB lo dice la tarifa.

Un valor de tipo `recurso` se elige entre lo que hay en la cuenta de ese tipo, por nombre, o se escribe su id.

Un valor de tipo `texto` puede llevar `de` con un tipo de recurso: es un texto que puede ser el nombre o el id de uno (la `clave` de una máquina, su `ami`). Vale cualquier cosa, y si coincide con algo que crea la receta, el esquema los une.

Un valor que pide varios recursos puede llevar `distintas: zona`: al construir en pantalla se avisa si todos tienen el mismo dato en ese valor suyo (las dos subredes de un balanceador, en la misma zona).

### Claves de un paso

| Clave | Para qué |
|---|---|
| `id`, `titulo` | nombre del paso |
| `explica` | el porqué, para el modo instructivo |
| `cuando` | solo se hace si ese valor está a sí; `cuando: no nat`, si está a no. Una lista (`cuando: [privada, maquinas]`) tiene que cumplirse entera. Vale igual en las comprobaciones |
| `region` | en qué región cae este paso, si no es la del contexto. Un valor (`"{region_b}"`) o una región fija |
| `repite` | se hace una vez por cada elemento de un valor de tipo lista, o de una lista guardada por un paso anterior (`{elemento}`, `{elemento.Key}`) |
| `existe` + `guarda_si_existe` | cómo saber si ya está hecho; si lo está, se reutiliza y se salta |
| `orden` | lo que se ejecuta |
| `entrada` | otra orden cuya salida le llega a `orden` por la entrada estándar, sin enseñarse ni apuntarse: `entrada: aws ecr get-login-password` con `orden: docker login --password-stdin …`. En el guion es una tubería |
| `opciones` | trozos que se añaden a la orden según un sí/no: `ip_fija: --private-ip-address {ip_privada}`, o `no perfil_lab: …` si está a no; varios separados por comas tienen que cumplirse todos (`"con_clave, no perfil_lab": …`). Así una orden no se escribe una vez por combinación. En el guion van a un array de bash que se llena con `if` |
| `guarda` | qué se saca de la respuesta para pasos posteriores, con expresiones JMESPath (el dialecto de `aws --query`). Una expresión puede llevar un valor o algo guardado entre llaves, que entra como texto de un literal: `"NetworkAcls[0].Associations[?SubnetId=='{subred_id}'].NetworkAclAssociationId \| [0]"`. Vale igual en `guarda_si_existe`, en la espera y en `extrae`; `comprobar` mira que compilen y que lo de entre llaves se sepa ahí |
| `espera` | orden que no vuelve hasta que el recurso está listo; o, si AWS CLI no tiene `wait` para eso, una pregunta que se repite (ver «Esperas sin `wait`») |
| `deshace` | cómo se borra; lo usa «limpiar», en orden inverso. Una orden o una lista de órdenes que se lanzan en orden (`[terminate-instances …, wait instance-terminated …]`). `deshace: "no"` dice que no hay nada que deshacer (subir un fichero que se va con el bucket, una etiqueta). Un elemento de la lista puede ser una pregunta que se repite hasta una respuesta, con la forma de una espera (`{ orden: …, extrae: …, hasta: DISABLED }`): para lo que AWS CLI no sabe esperar, como deshabilitar una cola de Batch antes de borrarla |
| `etiquetas` | etiquetas de lo que crea este paso, además de las del perfil y las de la receta (`funcion: web`). Las de la receta llegan también a lo que crean sus piezas; una etiqueta que queda vacía no se pone |
| `consola` | qué página de la consola abre el enlace de este recurso: el tipo de recurso que el paso crea. Ese paso tiene que guardar, en su `guarda`, lo que el tipo usa de `id` en su lista (el nombre, si se lista por nombre, aunque guarde también el ARN): por eso el explorador marca el recurso como «mío» y, dentro de un encargo, la acción siguiente lo trae puesto. Si la respuesta no trae el nombre, vale el que se dio, como literal: `"'{programacion_nombre}'"` |
| `usa` + `con` | en vez de `orden`: ejecuta una pieza con esos valores. Aquí `guarda` renombra lo que guarda la pieza (`guarda: { publica_id: subred_id }`), para usar la misma pieza dos veces: con `guarda`, a la receta solo le llega lo renombrado; sin él, todo lo que guarda la pieza. La pieza solo ve sus valores y lo que guardan sus pasos, no lo guardado por la receta; sus ficheros van junto a la pieza. El `cuando` de un paso de la pieza se mira con los valores de la pieza, los que le da el `con`: una pieza con dos formas de hacer lo mismo (`cuando: con_orden` y `cuando: no con_orden`) hace solo la que toca |
| `manual` | en vez de `orden`: algo que haces tú (entrar en una máquina y montar un disco). La ejecución para ahí, dice el texto con sus datos puestos (`ssh ec2-user@{base_ip}`) y, al seguir, lo da por hecho. Solo lleva su texto, su `sugiere`, su `cuando` y su `explica`. En el guion es un `echo` y una espera a que pulses enter; en `comprobar` sale «a mano» |
| `sugiere` | solo en un paso `manual`: una orden que se enseña en su propia línea, con sus datos puestos, para copiarla (`unzip {zip} -d {proyecto}`). nubeiro no la lanza ni mira que su programa esté declarado |
| `calcula` | en vez de `orden`: multiplica cantidades por una tarifa y enseña la tabla (ver «Tarifa y cálculo»). No toca la nube |
| `guarda_en_fichero` | un dato secreto de la respuesta (una clave privada, una contraseña) va a un fichero que solo lees tú, y no a lo guardado: `{ ruta: "~/.ssh/{clave_nombre}.pem", extrae: KeyMaterial }`. Si el fichero ya existe, no se pisa y el paso falla antes de lanzar nada; si el dato viene vacío (la contraseña de Windows tarda unos minutos), falla sin escribir nada y se puede volver a intentar. La línea del paso dice dónde quedó. «limpiar» lo borra al terminar, cuando ya no queda nada en la nube para lo que sirva |
| `dibuja` | qué pone el paso en el esquema (ver «El esquema»). Hace falta en un paso con su propia `orden`; uno con `usa` ya lo sabe por su pieza |
| `si_falla` | arreglos propuestos por código de error: `UnauthorizedOperation: { cambia: tipo, dice: este lab no deja usar ese tipo }` |

### Varias regiones

Una receta puede trabajar en más de una región (la 11, «bucket en dos regiones»). Las regiones son valores de tipo `region` y cada paso que no cae en la del contexto lo dice con `region`. Las piezas llamadas con `usa` heredan la región del paso. No hay bucles nuevos: lo que se hace en las dos regiones se escribe dos veces, una por región, y así se lee igual que se ejecuta.

```yaml
valores:
  region_a: { titulo: región a, tipo: region, defecto: "{perfil.region}" }
  region_b: { titulo: región b, tipo: region, defecto: us-west-2 }
  apodo_b:  { titulo: región b · apodo, defecto: Oregon }

pasos:
  - id: bucket_b
    titulo: bucket de la región b
    region: "{region_b}"
    existe: aws s3api head-bucket --bucket {bucket_b}
    orden: >
      aws s3api create-bucket --bucket {bucket_b}
      --create-bucket-configuration LocationConstraint={region_b}
    deshace: aws s3api delete-bucket --bucket {bucket_b}
```

Las comprobaciones admiten `region` igual que los pasos, y también `usa` + `con` para lanzar una pieza (por ejemplo «orden por ssm» dentro de una máquina) y mirar su respuesta.

### Esperas sin `wait`

Hay servicios sin subórdenes `wait` (S3 Control, Batch). Para esos, `espera` es una pregunta que se repite hasta la respuesta buscada:

```yaml
  - id: mrap
    titulo: punto de acceso multirregión
    region: us-west-2          # las órdenes del MRAP van siempre a esta región
    explica: >
      Un punto de acceso multirregión es una sola dirección para varios buckets.
      Manda cada petición al bucket más cercano; no copia nada, de eso se
      encarga la replicación.
    existe: >
      aws s3control get-multi-region-access-point
      --account-id {cuenta} --name {mrap_nombre}
    guarda_si_existe: { mrap_alias: AccessPoint.Alias }
    orden: >
      aws s3control create-multi-region-access-point --account-id {cuenta}
      --details file://{fichero:mrap.json}
    espera:
      orden: >
        aws s3control get-multi-region-access-point
        --account-id {cuenta} --name {mrap_nombre}
      extrae: AccessPoint.Status
      hasta: READY
      cada: 30s
      maximo: 40m
      guarda: { mrap_alias: AccessPoint.Alias }
    deshace: >
      aws s3control delete-multi-region-access-point --account-id {cuenta}
      --details Name={mrap_nombre}
```

`hasta` es el valor que se busca; `falla_si`, opcional, uno que corta la espera con error; `dice`, opcional, una expresión que saca de la respuesta qué pasó, para contarlo en ese error (su primera línea en la razón y todo en el mensaje). Si se pausa o se cae la sesión, `seguir` retoma la espera sin repetir la orden.

### Dentro de una máquina

Lo que se hace dentro de una máquina (formatear y montar un disco, agrandar un sistema de archivos) son piezas como las demás: su guion de bash va en un fichero junto a la pieza, con sus valores entre llaves, y la pieza lo manda por Systems Manager y enseña lo que dijo.

```yaml
# disco-crecer.json
{"commands": ["echo {fichero64:disco-crecer.sh} | base64 -d | bash"]}
```

```yaml
  - id: enviar
    orden: >
      aws ssm send-command --instance-ids {maquina_id} --document-name AWS-RunShellScript
      --parameters file://{fichero:disco-crecer.json}
    guarda: { comando_id: Command.CommandId }
    espera:
      orden: aws ssm get-command-invocation --command-id {comando_id} --instance-id {maquina_id}
      extrae: Status
      hasta: Success
      falla_si: Failed
      dice: "join(' ', [StandardOutputContent, StandardErrorContent])"
    deshace: "no"
```

- El guion se llama como la pieza (`disco-crecer.sh`). Así `nubeiro entrar <máquina> --pieza disco-crecer --valor punto=/` manda el mismo guion por ssh, para una máquina sin perfil de instancia.
- Dentro del guion, las llaves son de nubeiro: `${VARIABLE}` y `$(orden)` valen; un `{ …; }` de bash o un `awk '{print $1}'`, no.
- Corre como root, por los dos caminos.
- Lo que un paso guarda con varias líneas (la salida de la máquina) se enseña entero: la primera línea en su fila y el resto debajo.

### Variantes

Un juego de valores con nombre. Sirve para guardar «lo que me pidieron en la práctica X»: se elige la variante y el formulario sale relleno con esos valores, que se pueden seguir cambiando. Samu puede guardar una variante nueva desde la pantalla de valores.

Las variantes guardadas desde nubeiro van aparte, en `~/.config/nubeiro/aws/variantes/<receta>.yaml`, con la misma forma (`nombre: { describe, valor: dato… }`). Así no se toca el archivo de la receta, que puede ser de serie. Se juntan con las de la receta al cargar; una guardada con el mismo nombre gana. Se guardan los valores de la variante elegida y los que has escrito tú.

### Hoja de valores

Los valores de una receta en un fichero suelto, para rellenarlos de una vez con lo que pide un enunciado. Tiene la forma de una variante sin nombre: `valor: dato` por línea, con una lista entre corchetes.

```yaml
# hoja de valores · servidor web · variante a1
maquina_nombre: ec2-base # máquina · nombre [variante]
segundo_disco: sí # segundo disco [variante]
puertos_copia: [22, 80, 443] # puertos de la copia [variante] · solo si copia
```

`nubeiro receta hoja <nombre>` la escribe con todos los valores, también los avanzados y los que un sí/no deja fuera; el comentario dice qué es cada uno, de dónde sale y cuándo cuenta. `--hoja <fichero>` la aplica después de la variante y antes de los `--valor`.

- Solo se fija lo que la hoja cambia respecto a lo que había antes de leerla: esas líneas pasan a `[tú]`. Una línea igual a lo que ya había, o borrada, se sigue calculando, así que lo que sale de otro valor (`cpu-alta-{maquina_nombre}`) lo sigue.
- Una hoja puede traer solo algunas líneas. Es lo que escribe un agente a partir de un enunciado.
- Un valor que la receta no tiene, o un dato que no vale para su tipo, es un error con su línea y no se lanza nada.

### Tipos de valor

| Tipo | Qué vale |
|---|---|
| `texto` | cualquier cosa |
| `cidr` | IPv4 con su máscara, empezando la red (`10.0.1.5/24` no vale: sería `10.0.1.0/24`); `dentro_de` y `sin_solape` |
| `numero` | un número (`8`, `0,5`) |
| `si_no` | `sí`, `si`, `s`, `no`, `n` |
| `eleccion` | si `de` es una lista fija, uno de ellos; si es una lista o un tipo de recurso, lo que haya en la cuenta |
| `recurso` | un recurso que ya existe, o crear uno nuevo |
| `lista` | varios separados por comas |
| `region` | una de las `regiones` del proveedor |
| `tamaño` | un número con `MB`, `GB` o `TB` (`500 GB`, `5 TB`) |
| `carpeta` | una carpeta de tu equipo que existe; `~` al principio es tu home (AWS CLI no lo entiende y le llega la ruta entera). Con `crea: sí` puede no existir: es la carpeta que la receta pide llenar (los ficheros de un adjunto del enunciado); nubeiro la crea al empezar a ejecutar y nunca la borra |

### Cómo se ejecuta

- Los pasos van en orden. Un paso con `cuando` a no se salta.
- **Existe.** Si la orden de `existe` contesta bien y trae todo lo de `guarda_si_existe`, el recurso ya está: se reutiliza, se guarda lo suyo y no se lanza `orden`. Lo reutilizado no lo borra «limpiar»: no lo creó esta ejecución. Un paso cuyo `existe` es su misma orden (leer las ips de una máquina) solo lee: sale como hecho, no como reutilizado, y el guion y `receta leer` no enseñan su `existe`. Si `existe` falla en la nube, es que no está; si falla porque la sesión caducó, el paso falla (no se crea nada a ciegas).
- **Tramos.** Un paso se hace en tramos: uno solo, uno por elemento de `repite`, uno por paso de la pieza de `usa`, o los dos (`1/nat`). Cada tramo apunta su estado, lo guardado, las órdenes lanzadas y su `deshace` ya sustituido con los ids reales.
- **Guardados.** Lo que guarda un paso sirve a los siguientes. En un `repite`, cada cosa guardada pasa a ser la lista de lo que guardó cada elemento, en orden. Lo que guarda una pieza sirve igual que si lo guardara el paso.
- **Espera.** Tras la orden (o al reutilizar), la espera: `aws … wait` o preguntar cada `cada` (15 s si no se dice) hasta `hasta`, como mucho `maximo` (10 min si no se dice). La primera pregunta se apunta en `ordenes.sh`; las demás son la misma.
- **Fallo.** Un fallo para la ejecución, que queda «a medias»; no se borra nada. Si el código está en `si_falla`, se guarda el arreglo propuesto. Si la orden ya se lanzó y faltaba la espera, al seguir se retoma la espera sin repetir la orden.
- **Programas.** Antes de empezar se mira que estén instalados los de `programas`; una orden de un programa no declarado no se lanza.
- **Ficheros.** Un `{fichero:…}` se escribe, con sus sustituciones, en `ficheros/` de la ejecución.
- **Carpetas.** Una carpeta con `crea: sí` que no existe se crea antes del primer paso (no en seco ni al comprobar). Así un primer paso `manual` puede pedir que se copien ahí unos ficheros, con la orden en su `sugiere`. `limpiar` no la toca: lo de dentro es tuyo.

- **Parar donde se dice.** Con `--hasta <paso>` la ejecución para tras ese paso aunque queden más, y un paso `manual` la para siempre. No es un fallo: queda «a medias», sale con 0 y `seguir` continúa. Sirve para hacer algo a mano en mitad de una receta: montar hasta la máquina, hacer lo de dentro, y seguir con la AMI.
- **Seguir.** Es volver a ejecutar con los valores que tenía la ejecución (se pueden corregir antes): lo terminado no se repite; un paso que se saltó porque su `cuando` no se cumplía y que con los valores corregidos ya toca, se hace (uno que saltó una persona sigue saltado); y una espera a medias se retoma sin lanzar otra vez su orden.
- **Limpiar.** Solo tras escribir el número de la ejecución. Borra lo que creó, en orden inverso y cada cosa en su región; las órdenes de un mismo `deshace` van en el orden escrito. Si un borrado falla, para; lo hecho queda apuntado y al volver a limpiar sigue por ahí. Lo que ya no existe (códigos de `errores.no_existe` del proveedor, `*NotFound` vale para todos los que acaban así) cuenta como borrado. Al terminar, la ejecución queda «limpiada».

`~/.local/state/nubeiro/ejecuciones/0007/ejecucion.json` lleva: receta, contexto, perfil, región, cuenta, variante, los valores con su origen, el estado (`sin empezar`, `en marcha`, `a medias`, `hecha`, `limpiada`), los pasos con sus tramos y lo guardado. Se reescribe entero tras cada cambio.

## Pieza

Una operación suelta. Misma forma que una receta, normalmente con un solo paso. Declara además sobre qué tipo de recurso actúa, para que aparezca como acción en el explorador.

```yaml
pieza: grupo-regla-anadir
titulo: añadir regla de entrada
sobre: grupo-seguridad
valores:
  grupo_id: { tipo: recurso, de: grupo-seguridad }
  puerto:   { tipo: numero, defecto: 80 }
  origen:   { tipo: eleccion, de: [todos, mi ip, otro grupo, una ip] }
pasos:
  - id: regla
    explica: Los grupos de seguridad tienen estado, así que la respuesta sale sola.
    orden: >
      aws ec2 authorize-security-group-ingress --group-id {grupo_id}
      --protocol tcp --port {puerto} --cidr {origen_cidr}
    deshace: >
      aws ec2 revoke-security-group-ingress --group-id {grupo_id}
      --protocol tcp --port {puerto} --cidr {origen_cidr}
```

## Tipo de recurso

Lo que necesita el explorador para enseñar y manejar una clase de recurso.

```yaml
recurso: vpc
titulo: vpc
plural: vpc
grupo: redes                  # apartado en el explorador; los grupos van en el orden de proveedor.yaml
orden: 1                      # posición dentro del grupo
servicio: EC2                 # la columna de origen
lista:
  orden: aws ec2 describe-vpcs
  elementos: "Vpcs[]"
  id: VpcId
  nombre: "Tags[?Key=='Name']|[0].Value"
  columnas:
    cidr: CidrBlock
    por defecto: IsDefault
ver:                          # uno solo: su orden, el elemento, sus campos y sus listas
  orden: aws ec2 describe-vpcs --vpc-ids {id}
  elemento: "Vpcs[0]"
  campos:
    - { titulo: cidr, valor: CidrBlock }
    - { titulo: etiquetas, valor: "join(' · ', Tags[].join('=', [Key, Value]))" }
detalle:                      # lo relacionado: la lista de ese tipo con este filtro añadido
  - { titulo: subredes, recurso: subred, filtro: "--filters Name=vpc-id,Values={id}" }
  - { titulo: tablas de rutas, recurso: tabla-rutas, filtro: "--filters Name=vpc-id,Values={id}" }
consola: "vpcconsole/home?region={region}#VpcDetails:VpcId={id}"
dibujo: { nombre: vpc }       # cómo sale en un esquema
borrar: aws ec2 delete-vpc --vpc-id {id}            # o una lista de órdenes
etiquetar: aws ec2 create-tags --resources {id} --tags Key={clave},Value={valor}
desetiquetar: aws ec2 delete-tags --resources {id} --tags Key={clave}
```

- `entrar` dice cómo se entra por ssh a un recurso de ese tipo; solo lo lleva la máquina. Sus datos son expresiones sobre el elemento de la lista:

  ```yaml
  entrar:
    usuario: ec2-user
    direccion: PublicIpAddress
    privada: PrivateIpAddress        # para entrar a través de otra máquina
    clave: KeyName                   # el nombre de su par de claves
    estado: State.Name
    encendida: running               # el estado en el que se puede entrar
    ficheros: ["./{clave}.pem", "~/.ssh/{clave}.pem", "~/Downloads/{clave}.pem"]   # dónde buscar la clave privada
    alias: { vockey: labsuser }      # un par cuyo fichero se llama de otra manera
    huella:                          # cómo se pregunta la huella del par, para saber si un fichero es el suyo
      orden: aws ec2 describe-key-pairs --key-names {clave}
      extrae: "KeyPairs[0].KeyFingerprint"
    si_parada: "arráncala con: nubeiro pieza maquina-arrancar --valor maquina_id={id} --si"
    si_no_conecta: mira que su grupo de seguridad deje el 22 desde tu ip
    si_otra_clave: baja la de este lab (AWS Details › Download PEM) o di cuál es con --clave <fichero>
  ```

  Con eso `nubeiro entrar` y `nubeiro copiar` arman el `ssh` y el `scp`. El motor no sabe nada de máquinas de AWS: solo de ssh. Con `huella`, antes de entrar compara la del par con la de cada fichero que encuentra (y la del que se diga con `--clave`): usa el que coincide y, si ninguno coincide, falla con `CLAVE_NO_VALE` y la pista de `si_otra_clave`. Sabe hacer las dos cuentas con las que se dan esas huellas (sha1 de la clave privada en pkcs8, la de un par creado por la nube, y md5 de la clave pública, la de uno subido) sobre claves rsa en pem; lo que no sabe leer, o una huella de otra forma, no lo da por malo: sigue con el primer fichero que exista.
- `dibujo` dice cómo sale en un esquema: `nombre`, el rótulo de su caja (sin él, su `titulo`); `dentro_de`, los tipos que pueden contenerlo, del preferido al último (`[subred, vpc]`); y `puesto: sí` para lo que no es una caja sino algo que otro lleva (un grupo de seguridad, una tabla de rutas, un par de claves): sale como una línea dentro de quien lo lleva, o en su caja si no lo lleva nadie.
- `conviene` dice, para quien construye en pantalla, qué le suele hacer falta a un recurso recién creado: `{ pieza: [regla-mi-ip, regla-anadir], dice: "no deja entrar a nadie" }`. Si ninguna de esas piezas actúa sobre él, el montaje avisa y las ofrece, en ese orden. Con `si_dentro: [maquina]` solo cuenta si lleva dentro alguno de esos tipos; con `si_abierto: sí`, si a algo de dentro se llega desde fuera de la nube; con `en_nuevo: sí`, si lo que lo contiene también se crea en el montaje (de una vpc de la cuenta no se sabe qué rutas tiene).
- `llega: maquina-llega` señala la pieza que mira por qué no se llega a un recurso de ese tipo. Es una pieza cuyos pasos solo leen (`existe` igual a `orden`, para recoger la subred y los grupos) y cuyo trabajo está en sus `comprobaciones`, cada una con su `pista`. `nubeiro llega <recurso>` la pasa con el recurso puesto en el valor que es de su tipo.
- Un campo con `recurso: subred` lleva a ese recurso con `→` (su valor es el id).
- Una lista dentro de un recurso (`listas`) escribe cada elemento con `texto` (JMESPath, por ejemplo las reglas de un grupo).
- `lista.desde: cluster-ecs` es para lo que AWS solo lista dentro de otro recurso (tareas por clúster, trabajos por cola): el explorador lista cada clúster y, dentro de cada uno, sus tareas con el filtro del `detalle` del clúster, que tiene que existir.
- `lista.region: us-west-2` fija la región de un tipo que solo vive en una (el punto de acceso multirregión); `global: sí` dice que no es de una región (buckets).
- En las órdenes de un tipo valen `{id}`, `{nombre}`, `{region}`, `{cuenta}`, y en etiquetar `{clave}` y `{valor}`.
- Ojo con `--filters` en la orden de lista: las relaciones añaden el suyo y AWS CLI se queda con el último; un filtro propio del tipo va en `elementos` (`Reservations[].Instances[?State.Name != 'terminated'][]`).

El catálogo trae los tipos de `catalogo.md`; una prueba compila todas sus expresiones.

Las acciones de un recurso son las piezas que declaran `sobre:` ese tipo, más etiquetar y borrar.

## Simulacro

Un enunciado para practicar sin instrucciones. Dice qué tiene que quedar montado y no cómo; lo corrige la receta que lo resolvería, con los valores del simulacro, sobre lo que haya en la cuenta.

```yaml
simulacro: servidor-desde-imagen
titulo: un servidor web lanzado desde una imagen
origen: al estilo de MP5161 · A1
tiempo: 60 min
receta: servidor-web          # con qué se corrige y cuál es su solución
variante: a1                  # opcional: de qué variante parte
valores:                      # los nombres y números del enunciado, en el orden en que se ponen
  maquina_nombre: srv-molde
  ami: sí
  copia: sí
enunciado: |
  ENCARGO …
  REQUISITOS
  01 …
```

- Vive en `<proveedor>/simulacros/<nombre>.yaml`. `receta comprobar` mira que la receta exista y tenga esa variante y esos valores.
- Los valores van en orden: un sí/no antes que lo que depende de él (`ami` antes que `copia`).
- El enunciado no nombra la receta ni las órdenes. Los nombres que fija son los que busca la corrección, así que tienen que estar todos en `valores`.

## Tarifa y cálculo

Para estimar costes. Una tarifa es un archivo con precios de lista; un paso `calcula` multiplica cantidades por esos precios. Una receta cuyos pasos son todos `calcula` es un cálculo: sale en la calculadora (`nubeiro coste`), no en la lista de recetas, y no deja ejecución. No hay fórmulas en las recetas: lo único que el motor sabe hacer es cantidad × precio por tramos, y sumar.

```yaml
tarifa: s3
titulo: precios de s3
moneda: USD
fecha: 2026-12-04
fuente: https://aws.amazon.com/s3/pricing/
tb_en_gb: 1024
regiones: [us-east-1, us-west-2]        # las mismas cifras en las dos
conceptos:
  almacenamiento.standard:
    unidad: GB-mes
    tramos: [{ gb: 51200, precio: 0.023 }]
  almacenamiento.standard-ia: { unidad: GB-mes, precio: 0.0125 }
  almacenamiento.deep-archive: { unidad: GB-mes, precio: 0.00099 }
  entrada: { unidad: GB, precio: 0 }
  salida:
    unidad: GB
    de_la_cuenta: sí                    # los tramos se gastan entre todas las líneas, no en cada una
    tramos:
      - { gb: 100,   precio: 0 }
      - { gb: 10240, precio: 0.09 }
      - { gb: 40960, precio: 0.085 }
  recuperacion.standard:    { unidad: GB, precio: 0 }
  recuperacion.standard-ia: { unidad: GB, precio: 0.01 }
```

- Los tramos van en orden y cada uno dice cuántos GB abarca. Si una cantidad se sale del último tramo escrito, nubeiro no inventa el precio: lo dice.
- `de_la_cuenta` es para franquicias y tramos compartidos (los 100 GB gratis de salida): se van gastando en el orden de las líneas.
- Un `calcula` puede llevar `cuenta_por_grupo: "{valor}"`: con sí, cada grupo gasta sus propios tramos, como si fueran cuentas distintas.
- La fecha sale siempre junto al resultado. Los precios cambian; el archivo se edita como cualquier otro, o lo refresca `nubeiro tarifa actualizar <tarifa>`.
- Un tramo sin `gb` no tiene límite; solo puede ser el último.

Para refrescarla desde la nube, la tarifa dice cómo se piden los precios (`actualiza`) y cada concepto que se pide, con qué (`pide`):

```yaml
actualiza:
  orden: aws pricing get-products --service-code {servicio} --filters
  region: us-east-1                     # a dónde se pregunta
  fuente: aws pricing get-products      # lo que se escribe en «fuente»
  productos: PriceList                  # la lista; un producto que es texto con JSON se abre
  tramos: "values(terms.OnDemand)[].values(priceDimensions)[]"
  desde: beginRange                     # en GB
  hasta: endRange                       # «Inf»: sin límite
  precio: pricePerUnit.USD
conceptos:
  salida:
    …
    pide:
      servicio: AWSDataTransfer
      filtros: ["Type=TERM_MATCH,Field=fromRegionCode,Value={region}", …]
      antes: [{ gb: 100, precio: 0 }]   # tramos que el producto no trae y van delante
```

- Cada filtro es un argumento detrás de la orden; `{region}` es cada región de la tarifa. Los filtros tienen que dar un solo producto; si dan varios o ninguno, ese concepto falla y se queda como está.
- Un concepto tiene un precio para todas las regiones de la tarifa: si dos regiones contestan distinto, falla y lo dice.
- Lo que no se pide (`entrada`, gratis) se queda igual. Lo pedido cambia solo su precio o sus tramos; la unidad, `de_la_cuenta` y los comentarios del archivo se quedan.
- Nada se escribe sin enseñar antes, concepto a concepto, lo de antes y lo de ahora. Una tarifa de serie no se toca: se guarda una copia propia, que gana al cargar.

```yaml
  - id: coste
    titulo: coste al mes
    explica: >
      En S3 se paga por tener los datos guardados y por sacarlos a internet.
      Meterlos es gratis. En Standard-IA guardar cuesta menos, pero leer se paga.
    calcula:
      tarifa: aws/tarifas/s3
      escenarios: "{clases}"            # una columna por clase; son alternativas, no se suman
      lineas:
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: "almacenamiento.{escenario}", cantidad: "{b1_almacenado}" }
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: entrada, cantidad: "{b1_entrada}" }
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: salida,  cantidad: "{b1_salida}" }
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: "recuperacion.{escenario}", cantidad: "{b1_salida}", cuando: recuperacion }
        - { grupo: "{b2_nombre}", region: "{b2_region}", concepto: "recuperacion.{escenario}", cantidad: "{b2_salida}", cuando: [segundo, recuperacion] }
```

En las líneas de un `calcula`, como en los pasos, `cuando` puede ser una lista: la línea cuenta si todos están a sí (el bucket 2, si lo hay, con recuperación).

Cómo calcula: por cada escenario, cada línea se resuelve (`{escenario}`, valores), su cantidad pasa a GB con `tb_en_gb` y se le aplica su concepto. Con precio fijo, cantidad × precio. Con tramos, se gastan en orden; si el concepto es `de_la_cuenta`, lo gastado sigue de una línea a la siguiente (de un bucket al siguiente), y con `cuenta_por_grupo` a sí cada grupo empieza de cero. Cada escenario se calcula aparte: las columnas no se suman. Los importes se redondean a céntimos en cada cuenta. La tabla, con las cuentas de cada celda (`5 TB = 5.120 GB · 5.120 × 0,023 = 117,76`), queda guardada en la ejecución. Una receta en la que todos los pasos calculan no necesita ni AWS CLI ni sesión.

Una comprobación con `variante: ud2-costes` solo se pasa con esa variante elegida: así una receta guarda las cifras de un ejercicio ya corregido sin que fallen cuando se cambian los valores.

En una receta de cálculo, las comprobaciones comparan un total con una cifra esperada (`total: { grupo: …, escenario: … }` + `es:`). Así los resultados de un ejercicio ya corregido sirven de prueba.

## Proveedor

```yaml
proveedor: aws
programa: aws
version_minima: "2.15"
version:
  orden: aws --version
  patron: 'aws-cli/([0-9.]+)'      # el primer grupo es la versión
quien_soy:
  orden: aws sts get-caller-identity
  cuenta: Account
  identidad: Arn
consola: "https://{region}.console.aws.amazon.com/"
regiones: [us-east-1, us-west-2, …]   # las que un paso puede escribir tal cual
guion:                                # en un guion de bash, cómo sacar un dato de la respuesta
  extrae: [--query, "{consulta}", --output, text]
  quita: [--output, json]             # lo que sobra de «anade.siempre» al hacerlo
  nulo: None                          # cómo escribe el programa «no hay nada»
  si: "True"                          # y un sí y un no: una espera que busca «true» los compara con esto
  no: "False"
entorno:                              # variables que lleva cada orden del programa
  AWS_EC2_METADATA_DISABLED: "true"   # sin credenciales, no pierde 2 s buscando las de una EC2
  TZ: UTC                             # todas las horas que escribe aws, en utc: las de dos servicios no se mezclan
anade:                                # lo que se pone al final de cada orden de este programa
  perfil: [--profile, "{perfil}"]     # si el contexto tiene perfil
  region: [--region, "{region}"]      # la del contexto, o la del paso
  siempre: [--output, json, --no-cli-pager]
errores:
  forma: 'An error occurred \(([^)]+)\)(?: when calling the ([A-Za-z0-9]+) operation)?: ?(.*)'   # código, operación, mensaje
  textos:                             # fallos sin código: nubeiro les pone uno
    - { contiene: "Unable to locate credentials", codigo: NoCredentials }
  caducada: [ExpiredToken, RequestExpired, SesionSSOCaducada]    # se ofrece reconectar
  claros:                             # qué quiere decir cada código, en castellano
    UnauthorizedOperation: no tienes permiso para esto en esta cuenta
```

Qué órdenes solo preguntan también lo dice el proveedor, con una expresión regular sobre la orden:

```yaml
solo_lee: '^aws \S+ (describe|get|list)-'
```

Sirve a `comprobar` cuando no hay ejecución (algo montado a mano, un simulacro): un paso de la receta sin `existe`, con `deshace: "no"` y con una orden que solo pregunta (leer la vpc por defecto) se repite para encontrar lo que guarda, y lo que depende de él deja de salir «no se puede». No sale como línea salvo que lo que busca no esté. Sin `solo_lee` no se repite ningún paso.

Y cómo ve nubeiro los perfiles del programa, que son la base de los contextos:

```yaml
contextos:
  donde: ~/.aws                                   # para la columna de origen
  perfiles: aws configure list-profiles           # un perfil por línea
  region: aws configure get region --profile {perfil}
  sso:                                            # si alguna contesta algo, el perfil es de sso
    - aws configure get sso_session --profile {perfil}
  clases:
    learner lab: { dura: 4h, temporal: sí }       # la sesión dura eso desde que se pegan las credenciales; es de usar y tirar
  quitar:                                         # de dónde se borra el perfil de un contexto temporal que se quita
    - { archivo: ~/.aws/credentials, variable: AWS_SHARED_CREDENTIALS_FILE, seccion: "{perfil}" }
    - { archivo: ~/.aws/config, variable: AWS_CONFIG_FILE, seccion: "profile {perfil}" }
    - { archivo: ~/.aws/config, variable: AWS_CONFIG_FILE, seccion: "{perfil}", solo: default }
errores:
  sin_conectar: [NoCredentials, PerfilNoExiste]   # el perfil no tiene credenciales que valgan
```

Una clase con `temporal: sí` hace temporales sus contextos: salen aparte de los fijos y se pueden quitar (`nubeiro contexto quitar`). Quitar uno borra su perfil del programa, y como AWS CLI no tiene orden para eso, `quitar` dice de qué archivos se quita su sección (`[{perfil}]`, con todo lo que hay hasta la sección siguiente): `variable` es la del entorno que cambia el archivo de sitio y `solo` limita la línea al perfil que se llama así (en `config`, `default` no lleva `profile` delante). Es lo único que nubeiro escribe en `~/.aws` sin pasar por `aws` (ADR 0002).

Una clase puede llevar `limites`: un texto con lo que una receta tiene que saber de sus cuentas, lo que no dejan hacer y lo que traen en su lugar (en un Learner Lab no se crean roles: están `LabRole` y `LabInstanceProfile`). Cuando la IA escribe una receta nueva, se le dice la clase del contexto actual, su región y esos límites, para que la receta se pueda lanzar ahí aunque el enunciado pida otra cosa.

Conectar pegando credenciales (Learner Lab) también se declara en el proveedor: qué claves trae el bloque, cuántos caracteres de cada una se pueden enseñar, cómo se escriben en el perfil y qué se comprueba según la clase.

```yaml
quien_soy:
  corta: ':(?:assumed-role|user|federated-user)/(.+)$'   # «voclabs/user3141592»
  origen: STS
contextos:
  clases:
    learner lab:
      dura: 4h
      pega: sí
      como: pega el bloque de «AWS Details › AWS CLI › Show» y pulsa enter dos veces
      comprueba:
        - { titulo: LabRole, orden: aws iam get-role --role-name LabRole, origen: IAM }
        - { titulo: vockey, orden: aws ec2 describe-key-pairs --key-names vockey, origen: EC2 }
  conectar:
    donde: ~/.aws/credentials
    claves:
      - { nombre: aws_access_key_id, muestra: 4 }
      - { nombre: aws_secret_access_key }
      - { nombre: aws_session_token }
    escribe:
      - aws configure set aws_access_key_id {aws_access_key_id} --profile {perfil}
      - aws configure set region {region} --profile {perfil}
```

Un emulador es otra clase de contexto (ADR 0008). No es una cuenta: es un programa que corre en el equipo del homelab y cuyo puerto llega a este por un túnel; a ese puerto, en el `127.0.0.1` de aquí, apunta el perfil. El proveedor dice cómo se pregunta a dónde apunta, qué dice el programa cuando no contesta nadie y qué programas no se lanzan ahí:

```yaml
contextos:
  clases:
    emulador:
      emulador: sí
      endpoint: aws configure get endpoint_url --profile {perfil}   # si no es este equipo, no se lanza nada
      parado:                                                      # los textos de «no contesta nadie»
        - Could not connect to the endpoint URL
        - Connection was closed before we received a valid response    # por un túnel, sin nadie al otro lado
      de_otro: ["SSL validation failed"]                           # contesta uno que no es el del perfil
      no_lanza:                                                    # programa, o programa y orden: por qué no
        curl: la dirección que da el emulador es inventada y en internet es de otro
        aws configure: el perfil lo escribe nubeiro al arrancarlo
```

- La sesión de un contexto así dice `en marcha`, `parado`, `perfil de otro arranque` o `sin endpoint`, y no se conecta: `nubeiro conectar` contesta `NO_SE_CONECTA`.
- Antes de cada orden del programa que nombre ese perfil, nubeiro pregunta el `endpoint`. Si no es `127.0.0.1`, `localhost` o `::1`, la orden no sale. Lo mirado vale diez segundos. Si `contextos.yaml` no se puede leer, no sale ninguna orden que nombre un perfil.
- Sin sesión, el fallo es `EMULADOR_PARADO` (no contesta) o `EMULADOR_SIN_PERFIL` (las claves o el certificado son de otro arranque, o el perfil no tiene endpoint), y los dos dicen cómo arrancarlo.
- Un paso cuya orden empieza por un programa de `no_lanza` falla con `NO_SE_LANZA` y su porqué. Una comprobación así no falla: queda «a mano». `nubeiro entrar` y `copiar` contestan `NO_SE_LANZA`.

Las órdenes de `escribe` se lanzan tal cual (sin `anade`). Los valores pegados son secretos: en pantalla salen como `ASIA············` y en «ver órdenes» como `<oculto>`; no se apuntan en ningún registro. Si quién soy no contesta, se para ahí y el contexto no queda conectado. Si falta LabRole o vockey, queda conectado y lo dice.

Una clase que inicia sesión con una orden propia lo dice con `inicia`; esa orden se lanza conectada a la terminal (abre el navegador, enseña un código) y después se comprueba igual:

```yaml
    sso:
      inicia: aws sso login --profile {perfil}
```

Si cualquier orden falla con un código de `errores.caducada`, nubeiro avisa (`[..]   sesión   la sesión ha caducado en «academy» · pega las credenciales otra vez`), vuelve a conectar ese contexto (pegando o con `inicia`) y repite la misma orden: la ejecución sigue donde estaba. Sin terminal no se puede pegar; entonces dice «conéctate con «nubeiro conectar academy» y sigue», y la ejecución queda para `nubeiro seguir`.

`contextos.yaml` (en `~/.config/nubeiro`) solo guarda lo que nubeiro sabe de más: el contexto actual y, de cada uno, perfil, región elegida, clase, si es real, cuándo se conectó y la última cuenta. Un perfil que no está ahí sale igual, con clase `perfil` o `sso` y la región que tenga el perfil o, si no tiene, la de `perfil.yaml`.

Solo las órdenes del programa del proveedor llevan lo de `anade`; `curl` o `docker` se lanzan tal cual. Cada orden lanzada se apunta en `ordenes.sh` de su ejecución, con hora y título, tal como se enseña: citada como en bash y con los secretos cambiados por `<oculto>`. Si falla, debajo va `# ✗ salida 254 · UnauthorizedOperation`.

`nubeiro doctor` lanza `version.orden`, saca la versión con `patron` y la compara con `version_minima`. Así el motor no sabe cómo escribe su versión cada programa.

`servicios` son los servicios de la nube como los enseña su consola, en el orden en que se listan. VPC va aparte de EC2 aunque las órdenes de los dos sean `aws ec2 …`: por eso se declaran y no se sacan de la orden.

```yaml
servicios:
  - servicio: vpc          # como se escribe en recetas y piezas
    titulo: VPC            # como se enseña
    grupo: redes           # apartado del menú de acciones
    que_es: >              # qué es, en una o dos frases
      Tu red privada dentro de aws. Dentro van las subredes…
    recursos: [vpc, subred, tabla-rutas]   # sus tipos de recurso
```

Con los servicios va lo que hace didáctico al catálogo, y `receta comprobar` avisa de lo que falta: una pieza sin `describe` (qué hace y cuándo se usa, para su ficha en Acciones), un tipo de recurso sin `que_es` (qué es, para su ficha en Explorar) y una receta con una orden suelta que no dice qué dibuja. Son avisos y solo en un proveedor que declara servicios: una pieza propia sin ellos funciona igual.

Una receta o una pieza dice los que usa con `servicios: [vpc, ec2]`, el principal primero. Una pieza con `sobre` que no los dice lleva el del tipo de recurso sobre el que actúa; si es de otro (lanzar una máquina es `sobre: subred`, pero es de EC2), lo dice. `receta comprobar` da error con un servicio que no existe, con un tipo de recurso en dos servicios o con un servicio sin `titulo`, `grupo` o `que_es`, y avisa de la receta o la pieza a la que no se le conoce ninguno y del tipo de recurso que ningún servicio lleva.

`instalacion` dice cómo instala nubeiro el programa cuando falta (`nubeiro instalar`), por plataforma (`linux-amd64`, `darwin-arm64`), como usuario y sin sudo:

```yaml
instalacion:
  linux-amd64:
    descarga: https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip   # solo HTTPS; un .zip se descomprime
    escribe: …             # opcional: un fichero de opciones para el instalador
    ordenes:               # se lanzan en orden, tal cual, sin lo de «anade»
      - "{descarga}/aws/install --install-dir {carpeta} --bin-dir {enlaces}"
```

En `escribe` y en `ordenes`, `{descarga}` es lo descargado (la carpeta, si era un zip), `{carpeta}` donde queda instalado (`~/.local/share/nubeiro/programas/<programa>`), `{enlaces}` donde van los enlaces (`~/.local/bin`) y `{fichero}` el fichero de `escribe`. Al terminar tiene que haber en `{enlaces}` un enlace con el nombre del programa que apunte a `{carpeta}`; si no, la instalación cuenta como fallida y no deja nada.

Cómo se dicen en un esquema algunos textos suyos, con expresiones regulares que se aplican en orden:

```yaml
dibujo:
  cambia:
    - { si: '\b0\.0\.0\.0/0$', pon: internet }
    - { si: '^tcp ', pon: "" }
```

Y cómo llama su consola a las cosas, para buscar con esas palabras:

```yaml
palabras:
  target group: grupo de destino
  launch template: plantilla
  key pair: par de claves
```

Al buscar, cada palabra de la izquierda que esté en lo buscado se cambia por la de la derecha, que es como lo dice el catálogo. Sin tildes ni mayúsculas.

## Emulador

El formato de `emulador.yaml` está en [`emulador.md`](emulador.md).

## Cómo se comprueba

«Comprobar» (de una ejecución o de una receta contra lo que hay, aunque se montara a mano):

1. Cada paso con `existe` (y sin `repite` ni `calcula`) se mira con esa orden, que solo lee. Si está, sale `✓` con su id y lo que guarda en `guarda_si_existe` queda para lo siguiente; si no, `✗ no está`. Un paso con `usa` mira así cada paso de la pieza, con lo que le da `con`, y lo encontrado pasa a la receta con los nombres de `guarda`; los pasos de la pieza que no crean nada (`deshace: "no"`, como leer las ips) solo recogen datos y no salen como línea. En una ejecución se parte de lo que guardó, y se vuelve a mirar.
2. Después, las comprobaciones de la receta, en orden, saltando las de otra variante y las que un sí/no deja fuera:
   - `manual`: sale «a mano» con su texto, con los datos que se saben puestos (`ssh ec2-user@{publica_ip}`);
   - `orden` (o `usa` una pieza que solo mira): falla → `✗` con el error; si no, se mira lo de `extrae` (o la salida entera) con `contiene`, con `es` (`es: null` quiere decir «que no haya nada») o, sin ninguno, que responda;
   - `total`: el total de ese grupo y escenario del cálculo, con `es` (a medio céntimo).
3. Lo que depende de algo que no se ha encontrado sale «no se puede» y dice de qué depende. Nunca sale `✓` sin haberlo mirado.

Una comprobación puede llevar `pista`: qué hacer si no cumple. Se añade a su razón, con sus datos puestos (`pista: "ábrelo: nubeiro pieza regla-mi-ip --valor grupo_id={grupo_id} --si"`).

## Comprobar un archivo

`nubeiro receta comprobar <nombre>` lee el archivo y avisa de: claves desconocidas, sustituciones que no existen, pasos que usan algo que ningún paso anterior guarda, pasos sin `deshace`, regiones que no son un valor ni una región conocida, llaves sueltas en una orden, y programas no declarados. No llama a AWS.

Además: el nombre del archivo y el de dentro no coinciden; ids de paso vacíos o repetidos; un paso sin orden, usa, calcula ni espera, o con más de uno; `cuando` (o una clave de `opciones`) que no es un valor sí/no; `repite` que no es una lista ni algo guardado; `{elemento}` fuera de un `repite`; tipos de valor que no existen; `dentro_de` o `sin_solape` que no son cidr; `de` que no es una lista ni un tipo de recurso; variantes con valores que la receta no tiene; patrones que no están ni en el perfil ni en la receta; ficheros que no existen (y las sustituciones de dentro de cada fichero); `consola` que no es un tipo de recurso; piezas que no existen, `con` que la pieza no tiene o que le falta un valor sin defecto (salvo uno que solo se pregunta bajo un `cuando`), y piezas con un paso que repite (el `repite` va en el paso de la receta); tarifas y conceptos que no existen; comprobaciones sin orden, manual, usa ni total. Lo que impide usar el archivo es `[ERR]`; lo demás (un paso sin `deshace`, una tarifa sin fecha) es un aviso `[--]`.

Sin nombre, `nubeiro receta comprobar` revisa todo el catálogo, de serie y propio, incluidos los archivos que no se pudieron leer.

## Lista

De dónde salen las opciones de un valor `eleccion` cuando no son fijas:

```yaml
lista: zonas
titulo: zonas de la región
orden: aws ec2 describe-availability-zones
elementos: "AvailabilityZones[]"
valor: ZoneName
```

`de: aws/zonas` busca primero una lista y después un tipo de recurso con ese nombre.
