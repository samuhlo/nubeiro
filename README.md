<div align="center">
  <br />
  <h1><code>./NUBEIRO.sh</code></h1>

**Monta infraestructura de AWS desde la terminal pidiendo solo lo que cambia, deja ver y cambiar lo que hay, comprueba que está bien y enseña las órdenes de AWS CLI que usa cuando se le pide.**
<br /><br />

  <img src="https://img.shields.io/badge/STATUS-ALPHA-FFCA40?style=for-the-badge&labelColor=000000" alt="Status" />
  <br/>
  <img src="https://img.shields.io/badge/TypeScript-0C0011?style=for-the-badge&logo=typescript&logoColor=FFCA40&labelColor=000000" alt="TypeScript" />
  <img src="https://img.shields.io/badge/AWS_CLI-0C0011?style=for-the-badge&labelColor=000000" alt="AWS CLI" />
  <img src="https://img.shields.io/badge/Bun-0C0011?style=for-the-badge&logo=bun&logoColor=FFCA40&labelColor=000000" alt="Bun" />
  <br/><br/>

[Releases](https://github.com/samuhlo/nubeiro/releases) ·
[Guía de uso](docs/guia.md) ·
[Distribución](docs/distribucion.md) ·
[Diseño](docs/design/nubeiro.md)

  <code style="color:#737373;">// el que lleva las nubes //</code>

  <br /><br />
  <img src="docs/assets/portada.svg" alt="Inicio de nubeiro: a la izquierda el menú (recetas, acciones, calculadora, explorar, comprobar, ejecuciones, contexto y sistema) con el estado de cada entrada; a la derecha, la ficha de la señalada" width="560" />

  <br />
</div>

---

## // 00_ QUICK_START

```bash
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash
nubeiro
```

Linux x86_64 y macOS arm64. Requisitos: Bash y curl. [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) 2.15 o posterior hace falta para trabajar: si no está, el instalador lo deja puesto, solo para tu usuario. El instalador comprueba el SHA-256 antes de ejecutar nada e instala como usuario, sin sudo, en `~/.local/share/nubeiro` con un enlace en `~/.local/bin`. Al terminar sale `nubeiro doctor`, que dice si falta algo.

```bash
nubeiro coste s3 --variante ud2-costes --si          # sin cuenta de AWS: una estimación de costes
nubeiro conectar academy                             # pega las credenciales del Learner Lab
nubeiro receta red-publica-privada                   # pregunta los valores, enseña lo que va a pasar y lo hace
```

> _note: `curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash -s -- --en-seco` enseña el plan sin escribir. `nubeiro actualizar` baja la versión nueva de tu canal y `nubeiro volver` regresa a la anterior. Tu configuración y tus ejecuciones no se tocan._

---

## // 01_ LA_FRICCIÓN

Una práctica de nube se monta con decenas de órdenes de AWS CLI donde solo cambian unos nombres y un CIDR. Hechas a mano, cada vez hay que recordar el orden, copiar ids de una salida a la siguiente, y al terminar acordarse de qué se creó para borrarlo.

nubeiro guarda cada práctica como una receta. Pide solo lo que cambia, hace el resto y deja apuntado lo que creó. Y como se usa para aprender, no esconde nada: cada paso enseña sus órdenes y su porqué cuando se le pide.

---

## // 02_ QUÉ_HACE

| PIEZA | QUÉ ES |
| :--- | :--- |
| **Contextos** | Dónde caen las operaciones: un perfil de AWS CLI con su región. Learner Lab pegando las credenciales, SSO o una cuenta propia. Un contexto real avisa y pide confirmación. |
| **Recetas y acciones** | Una práctica entera o una sola operación, ordenadas por servicio de AWS. Cada receta dice qué servicios usa y dibuja su esquema con tus valores; cada acción, qué hace. Valores por defecto, patrones de nombres, variantes guardadas y reanudación desde el paso que falló. |
| **Construir** | Una receta tuya, eligiendo cosas de AWS en pantalla y conectándolas sin escribir ids, mientras su esquema crece al lado. Avisa de lo que falta y lo pone si quieres. |
| **Explorar** | Lo que hay en la cuenta por servicio y tipo de recurso, con qué es cada cosa, lo que tiene relacionado y acciones sobre ello: etiquetar, cambiar, borrar. |
| **Comprobar** | Las comprobaciones de una receta contra lo que hay en la cuenta, aunque se haya montado a mano. Con informe. |
| **Enseñar** | Las órdenes de cualquier paso, su explicación, la receta como documento o como guion de bash que corre sin nubeiro. |
| **Calculadora** | Cuánto cuesta algo al mes: cantidades por tarifas de lista, comparando alternativas. No toca la nube. Empieza por S3. |

---

## // 03_ EL_FLUJO

```text
contexto → receta → variante y valores → lo que va a pasar → ejecutar
         → enlaces y comprobaciones → explorar · cambiar · limpiar
```

Antes de crear, cada paso mira si ya existe un recurso con ese nombre y lo reutiliza. Nada se borra al fallar: `seguir` retoma desde el paso que falló y `limpiar` borra, en orden inverso, lo que creó esa ejecución y nada más.

```text
$ nubeiro receta red-publica-privada --en-seco --si
nubeiro · academy · us-east-1 · 1111…3333 · 3 h 59 min · red-publica-privada
en seco · no se lanza nada
    1  vpc
       $ aws ec2 describe-vpcs --filters Name=tag:Name,Values=VPC-samuh …
       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications … …
       $ aws ec2 wait vpc-available --vpc-ids '<vpc_id>' …
    2  nombres dns
       $ aws ec2 modify-vpc-attribute --vpc-id '<vpc_id>' --enable-dns-hostnames …
    3  subred pública
       …
```

> _note: las líneas están cortadas con «…» para que quepan; nubeiro escribe cada orden entera, con su perfil y su región._

---

## // 04_ COMMAND_DECK

```bash
nubeiro                          # pantalla completa
nubeiro doctor                   # AWS CLI, reloj y carpetas
nubeiro conectar <contexto>      # pega credenciales y comprueba quién eres
nubeiro emulador arrancar        # el emulador de AWS, en el Mac mini del homelab, para ensayar sin gastar lab; parar, vaciar, estado
nubeiro buscar <texto>           # recetas, acciones y tipos de recurso; vale «target group»
nubeiro recetas                  # las recetas, por grupo
nubeiro receta <nombre>          # montar; --variante, --valor, --hoja, --hasta, --si, --en-seco, --ordenes, --explica, --json
nubeiro receta hoja <nombre>     # sus valores en un fichero, para rellenarlos de una vez
nubeiro receta leer <nombre>     # la receta como documento
nubeiro receta guion <nombre>    # la receta como guion de bash
nubeiro pieza <nombre>           # una sola acción
nubeiro orden -- aws …           # una orden libre, apuntada como una ejecución
nubeiro encargo abrir <nombre>   # juntar lo que se lance: comprobar, guion y limpiar de todo
nubeiro ejecuciones              # lo que se ha ejecutado
nubeiro seguir <n>               # retomar una ejecución a medias
nubeiro limpiar <n>              # borrar lo que creó
nubeiro ver [tipo] [id]          # explorar lo que hay
nubeiro comprobar <receta|n>     # ¿está bien?
nubeiro llega <recurso>          # por qué no llego a una máquina o a un balanceador
nubeiro entrar <máquina>         # ssh con su clave y su ip; copiar <máquina> … hace el scp
nubeiro simulacro <nombre>       # un enunciado para practicar; --corregir, --solucion
nubeiro enunciado <fichero>      # con ia: de un enunciado, su receta y su hoja de valores
nubeiro pregunta <texto>         # con ia: cómo hacer algo; arreglo <n>, por qué falló
nubeiro ia motor <motor>         # con qué ia pregunta: claude u openai, con la sesión de n_ein; ia modelo, ia esfuerzo
nubeiro opciones [clave] [dato]  # tu perfil y tus preferencias, sin abrir archivos
nubeiro identidad [nombre]       # el sufijo y las etiquetas de casa, o los del examen
nubeiro skill --en <carpeta>     # la skill para que un agente (n_ein) maneje nubeiro
nubeiro actualizar               # la versión nueva de tu canal
nubeiro novedades                # qué traen las versiones publicadas después de la tuya
```

`nubeiro ayuda` da todas las órdenes con sus opciones, y la [guía de uso](docs/guia.md) las explica una a una.

---

## // 05_ CATÁLOGO

14 recetas con 19 variantes, dentro del binario. Las tuyas van en `~/.config/nubeiro/aws/` y ganan a las de serie.

| GRUPO | RECETAS |
| :--- | :--- |
| **Redes** | red pública y privada · peering entre dos VPC |
| **Cómputo** | servidor web · web balanceada · windows con RDP |
| **Contenedores y lotes** | contenedor en Fargate · trabajos por lotes |
| **Almacenamiento** | bucket con ficheros · bucket en dos regiones · bucket compartido con aviso · web estática en S3 |
| **Costes** | coste de S3 |
| **Varios** | presupuesto · etiquetar y verificar |

El formato de los archivos está en [docs/design/recetas.md](docs/design/recetas.md) y el catálogo entero, en [docs/design/catalogo.md](docs/design/catalogo.md).

---

## // 06_ STACK

| CAPA | TECNOLOGÍA |
| :--- | :--- |
| **Lenguaje** | TypeScript, compilado con Bun 1.5 en un único ejecutable por plataforma |
| **Nube** | AWS CLI 2.15 o posterior como motor; ningún SDK |
| **Pantalla** | OpenTUI |
| **Archivos** | YAML para recetas, piezas, recursos y tarifas; JMESPath para leer las respuestas |
| **Entrega** | GitHub Releases con SHA-256 y procedencia firmada; `install.sh` servido por Pages |

---

## // 07_ BLUEPRINT

```text
src/nubeiro.ts       # entrada y subórdenes
src/                 # el motor: contextos, valores, ejecución, explorar, comprobar, modo plano
src/vista-*.ts       # una por pantalla
src/entrega.ts       # versiones, canales, instalar, actualizar y volver
catalogo/aws/        # recetas, piezas, tipos de recurso y tarifas que van dentro del binario
install.sh           # la entrada pública del instalador
scripts/             # comprobaciones, construcción de la release y prueba de instalación
docs/                # guía, diseño, decisiones, distribución y notas de cada versión
```

---

## // 08_ DESARROLLO

```bash
make                    # construye dist/nubeiro (necesita Bun 1.5.0: mise use --global bun@1.5.0)
make test               # las pruebas de tests/
scripts/check.sh        # tipos, pruebas, el catálogo contra el AWS CLI instalado y los guiones
scripts/paridad.sh      # la última alpha en Go contra esta, media hora (necesita Go y tmux)
scripts/build-release.sh "$(cat VERSION)"                  # los adjuntos de una versión
scripts/installer-e2e.sh dist/releases "$(cat VERSION)"    # instalarla en un hogar vacío, sin red
```

Cada push y cada PR repiten esas comprobaciones en Ubuntu, macOS y contenedores limpios de Arch y Ubuntu. Para seguir el trabajo con n_ein: abrirlo en esta carpeta y decirle «continúa donde lo dejamos».

---

## // 09_ DOCS

| DOCUMENTO | PARA QUÉ |
| :--- | :--- |
| [docs/guia.md](docs/guia.md) | Cómo se usa, orden por orden |
| [docs/distribucion.md](docs/distribucion.md) | Versiones, canales, instalador, comprobaciones y cómo se publica |
| [docs/releases/](docs/releases/) | Las notas de cada versión |
| [docs/design/nubeiro.md](docs/design/nubeiro.md) | Objetivo, decisiones, forma, horizonte y criterios de éxito |
| [docs/design/terminal.md](docs/design/terminal.md) | Cómo se ve cada pantalla |
| [docs/design/recetas.md](docs/design/recetas.md) | El formato de los archivos de recetas, piezas y recursos |
| [docs/design/motores.md](docs/design/motores.md) | El formato de los motores de IA (`ia.yaml`) |
| [docs/design/emulador.md](docs/design/emulador.md) | El formato del emulador (`emulador.yaml`) |
| [docs/design/catalogo.md](docs/design/catalogo.md) | Todo el curso convertido en recetas, variantes y piezas |
| [docs/adr/](docs/adr/) | TypeScript · AWS CLI · archivos · primero mi sistema · proveedores · instalador |
| [docs/work/](docs/work/) | Los trabajos abiertos, tarea a tarea |
| [GLOSSARY.md](GLOSSARY.md) · [AGENTS.md](AGENTS.md) | Vocabulario y reglas para agentes |

---

## // 10_ ESTADO · LICENCIA

Alpha. Las [notas de cada versión](docs/releases/) dicen qué recetas se han ejecutado y limpiado en una cuenta real y cuáles solo están comprobadas sin nube. macOS se comprueba en cada cambio, pero no tiene uso diario todavía.

[MIT](LICENSE). Lo que va dentro del ejecutable y no es de nubeiro, con sus licencias: [LICENCIAS.txt](LICENCIAS.txt).

---

<div align="center">
<br />

<code>DESIGNED & CODED BY <a href="https://github.com/samuhlo">samuhlo</a></code>

</div>
