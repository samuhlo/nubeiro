# Distribución y versiones

Cómo se numera, se instala, se comprueba y se publica nubeiro. La decisión de fondo está en el [ADR 0006](adr/0006-instalador.md).

## Versiones y canales

| Tipo | Ejemplo | Canal |
| :--- | :--- | :--- |
| Alpha | `0.1.0-alpha.1` | preview |
| Siguiente alpha, también para un arreglo | `0.1.0-alpha.2` | preview |
| Candidata | `0.1.0-rc.1` | preview |
| Estable | `0.1.0` | estable |
| Parche | `0.1.1` | estable |
| Construida en casa | `0.1.0-alpha.1+local.abc1234` | ninguno: no se publica |

SemVer con tres números; los tags llevan `v`. `VERSION` nombra la próxima entrega y el binario la recibe al construir. Un tag y sus adjuntos no se cambian después de publicados: un arreglo es la versión siguiente.

Quien sigue **preview** recibe también las estables; quien sigue **estable**, solo esas. Elegir por canal nunca baja de versión; `--version` sí puede, y no se combina con `--canal`. Bajar a una versión concreta no saca de preview: el siguiente `nubeiro actualizar` vuelve a la más nueva. Instalar una alpha por su número pasa la instalación a preview.

## Instalación

```bash
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash -s -- --en-seco
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash -s -- --canal preview
curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash -s -- --version 0.1.0-alpha.1
```

`install.sh` solo descarga el nubeiro de la release que lleva fijada, comprueba su SHA-256 y lo ejecuta con `instalar`. Todo lo demás lo hace ese binario, y es el mismo código de `nubeiro actualizar`:

```text
install.sh → nubeiro-<versión fijada> instalar --doctor
           → consulta las releases de GitHub (sin gh ni jq)
           → descarta borradores, tags que no son una versión y releases sin binario o sin suma para la plataforma
           → elige la más nueva del canal
           → descarga, comprueba el SHA-256 y que el binario arranca diciendo esa versión
           → cambia el enlace de ~/.local/bin
           → si falta AWS CLI, lo descarga y lo instala para este usuario
           → doctor: cómo ha quedado el equipo
```

En una terminal lo cuenta paso a paso, como el instalador de n_ein: el logo con su apertura, la cabecera y un paso por línea, con el indicador vivo mientras dura y su `✓` al acabar. El canal se mira mientras se abre el logo.

```text
                █              ▀
  █▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄
  █   █  █   █  █   █  █▀▀▀▀   █   █      █   █
  ▀   ▀   ▀▀▀▀  ▀▀▀▀    ▀▀▀   ▀▀▀  ▀       ▀▀▀

  instalador · preview · 0.1.0-alpha.5 → 0.1.0-alpha.6 · hogar ~/.local/share/nubeiro

  // 000  INSTALAR

  ✓ descarga   1/4  nubeiro-0.1.0-alpha.6-linux-amd64 · SHA-256 comprobado
  ✓ en uso     2/4  ~/.local/bin/nubeiro · la anterior, 0.1.0-alpha.5, vuelve con nubeiro volver
  ✓ aws        3/4  2.34.4 · ya está
  ✓ doctor     4/4  9 comprobaciones · todo listo

  listo. ábrelo con nubeiro
```

- El título es `INSTALAR`, `ACTUALIZAR` o, en seco, `PLAN`, con `·` en vez de `✓`. `nubeiro actualizar` al día no lleva más pasos que el doctor, si se pidió: `al día. 0.1.0-alpha.6 es la más nueva del canal preview`.
- `--doctor` es lo que pasa `install.sh`: el doctor como último paso. No va con `--en-seco`, que no instala nada que mirar. Si la descarga falla no se llega al doctor.
- Un paso que falla queda con `✗` y el fallo en pocas palabras, y debajo sale su `[ERR]` de siempre; el código de salida no cambia. Lo que el doctor encuentra mal sale bajo su paso y no cambia el código.
- Solo se escribe hacia delante, salvo durante la apertura del logo. Con `NO_COLOR` o `TERM=dumb` sale lo mismo sin color ni animación.
- **Sin terminal no hay nada de esto**: salen las filas planas (`[ok]   versión   …`), que son contrato, y con `--doctor`, detrás de una línea en blanco, las de `nubeiro doctor`.

Sin canal ni versión se instala la estable. Si la consulta contesta bien y aún no hay ninguna estable para la plataforma, se instala la preview y se dice. Un error de red no activa ese cambio.

| Qué | Dónde |
| :--- | :--- |
| Cada versión guardada | `~/.local/share/nubeiro/versiones/<versión>/nubeiro` |
| Versión en uso, canal y anterior | `~/.local/share/nubeiro/instalacion.json` |
| El enlace | `~/.local/bin/nubeiro` |
| AWS CLI, si lo instaló nubeiro | `~/.local/share/nubeiro/programas/aws`, con los enlaces `aws` y `aws_completer` en `~/.local/bin` |

Se guardan la versión en uso y la anterior; `nubeiro volver` las cambia. `nubeiro desinstalar` quita el programa, con el AWS CLI que instaló nubeiro, y deja lo del usuario; con `--todo` lo quita también, tras escribir `nubeiro`. No se usa sudo, no se tocan `~/.config/nubeiro`, `~/.local/state/nubeiro` ni `~/.aws`, y tampoco los archivos de arranque de la shell: si `~/.local/bin` no está en el PATH, se dice. Un `nubeiro` que ya estuviera en `~/.local/bin` sin haberlo puesto el instalador no se pisa.

### Actualizar desde la pantalla

La pantalla dice si hay versión nueva y la pone en uso sin salir a escribir la orden, como el launcher de n_ein.

- **Mirar.** Al abrir el inicio o la vista de sistema, nubeiro pregunta por la versión más nueva del canal de la instalación, con lo mismo que `nubeiro actualizar --en-seco` y cuatro segundos de espera como mucho. Va aparte de la pantalla, que se ve antes de que conteste. Lo que contesta queda en `~/.local/state/nubeiro/novedad.json` y vale seis horas (media hora si falló): mientras vale, no se sale a la red. `r` en la vista de sistema pregunta siempre.
- **Lo apuntado es de una instalación.** Lleva la versión en uso y el canal de cuando se miró; tras actualizar, volver o cambiar de canal ya no vale y se mira de nuevo.
- **Decir.** Con una más nueva, el inicio lleva la fila `▲ nueva versión 0.1.1 · u actualizar · n novedades`, que parpadea dos veces al aparecer y se queda, y la vista de sistema lleva la fila `actualizaciones`. Al día, la fila dice cuándo se miró; sin red, que no se pudo mirar, y el inicio no dice nada.
- **Hacer.** `u`, en el inicio o en la vista de sistema, suelta la terminal y lanza `nubeiro actualizar`; `a`, en la de sistema, `nubeiro volver`. Si al volver la versión en uso es otra y este proceso es el nubeiro instalado, sale y se lanza en su lugar el enlace `~/.local/bin/nubeiro -vista sistema`: se sigue ya en la versión nueva. Un nubeiro lanzado desde otro sitio (el de desarrollo) no se cambia por el instalado.
- **Leer qué trae.** `n` lanza `nubeiro novedades`: las notas de las versiones publicadas después de la que está en uso, de la más nueva a la más vieja. Son el cuerpo de cada release (su `docs/releases/<versión>.md`), leído con la misma consulta que elige la versión: no se pregunta a ningún sitio más.
- **Apagarlo.** `mirar_versiones: no` en las preferencias (o `nubeiro opciones mirar_versiones no`): no se pregunta al abrir; `r`, `u` y las órdenes siguen valiendo.
- Sin instalación del instalador no hay nada que mirar ni fila. Pintando una vez (`-once`, sin terminal) y en modo plano nunca se pregunta: sale solo lo apuntado.
- **`nubeiro doctor` es la excepción en modo plano.** Lleva la fila `actualizaciones`: usa lo que la pantalla apuntó si aún vale (seis horas) y, si no, pregunta al canal esperando cuatro segundos como mucho. Lo que pregunta no lo apunta: `doctor` no escribe nada. Con una versión más nueva dice `0.1.0-alpha.5 disponible · ponla con: nubeiro actualizar`, sin contarlo como fallo; al día, cuándo se miró. Respeta `mirar_versiones`.

### AWS CLI

`nubeiro instalar` mira si `aws` está en el PATH o en `~/.local/bin`. Si falta, lo instala con el instalador oficial y las opciones de «instalar sin sudo» de su documentación; cómo, lo dice `catalogo/aws/proveedor.yaml` (`instalacion`), por plataforma:

| Plataforma | Qué descarga | Cómo instala |
| :--- | :--- | :--- |
| `linux-amd64` | `awscli-exe-linux-x86_64.zip` | `aws/install --install-dir … --bin-dir ~/.local/bin` |
| `darwin-arm64` | `AWSCLIV2.pkg` | `installer -target CurrentUserHomeDirectory` con un fichero de opciones, y los enlaces |

Después comprueba que arranca y su versión. Un AWS CLI que ya esté no se toca, tampoco si es antiguo: `doctor` lo dice. Uno en `~/.local/bin` que no puso nubeiro no se pisa. Si la instalación de AWS CLI falla, nubeiro queda instalado, sale `[ERR] :: … :: programa: aws · reason: …` y el instalador termina con 1.

`nubeiro instalar --solo-nubeiro` no lo instala; `nubeiro instalar aws` instala solo AWS CLI, con cualquier nubeiro. La descarga se fía de HTTPS y de `awscli.amazonaws.com`: AWS no publica una suma que comparar y nubeiro no comprueba su firma PGP. nubeiro encuentra ese `aws` aunque `~/.local/bin` no esté en el PATH; para escribir `aws` a mano sí hace falta.

Plataformas: `linux-amd64` y `darwin-arm64`. Requisitos del instalador: Bash, curl, certificados y `sha256sum` o `shasum`. AWS CLI es un requisito de uso: si falta, se instala.

`NUBEIRO_BOOTSTRAP_BASE_URL`, `NUBEIRO_RELEASES_API` y `NUBEIRO_PROGRAMAS_BASE_URL` existen solo para las pruebas, que apuntan a un servidor de este equipo; fuera de HTTPS solo aceptan `127.0.0.1` y `localhost`.

## Comprobaciones

| Guion | Qué comprueba |
| :--- | :--- |
| `scripts/check.sh` | `VERSION` e `install.sh` dicen la misma versión, el Bun de `package.json`, tipos, pruebas, los avisos de licencia, el catálogo contra el AWS CLI instalado y los guiones de bash. |
| `scripts/build-release.sh <versión> [salida]` | Construye los adjuntos de la plataforma en que corre: su binario con su `.sha256`, el `install.sh` de esa versión y `LICENCIAS.txt`. Bun no compila para otro sistema. En `pruebas/` deja una versión anterior de mentira, que no se publica. |
| `scripts/juntar-release.sh <versión> <salida> <carpeta>…` | Une lo de las dos plataformas y comprueba sus sumas. Si falta una, falla. |
| `scripts/installer-e2e.sh <adjuntos> <versión>` | La orden de curl de verdad contra un servidor local, en un hogar vacío con espacios en la ruta y sin Bun ni Node en el PATH: en seco, instalador con bytes cambiados, instalar, primer uso, actualizar, repetir, versión con suma ajena, volver, lo del usuario byte a byte, desinstalar y, en Linux, instalar sin AWS CLI con un instalador oficial de mentira. |
| `scripts/check-catalogo-aws.sh` | Cada orden `aws …` del catálogo contra los modelos del AWS CLI instalado, sin red. |
| `scripts/paridad.sh` | La última alpha en Go, construida desde su commit, contra esta: salida, órdenes, archivos y pantallas. Media hora; pide Go y tmux. |

```bash
scripts/check.sh
scripts/build-release.sh "$(cat VERSION)"
scripts/installer-e2e.sh dist/releases "$(cat VERSION)"
```

En GitHub, `check.yml` llama a `candidate.yml` en cada push a `main`, en cada PR y una vez por semana:

| Trabajo | Dónde | Qué |
| :--- | :--- | :--- |
| Construir y probar | Ubuntu 24.04 y macOS 15 arm64 | `check.sh`, y cada una construye una sola vez los bytes de su plataforma. |
| Juntar | Ubuntu 24.04 | Une los dos y comprueba sus sumas. Sin las dos plataformas no hay candidata, y sin candidata no se publica. |
| Instalar | Ubuntu 24.04 y macOS 15 arm64 | La instalación de punta a punta con esos mismos bytes. |
| Paridad | Ubuntu 24.04 | `paridad.sh` entero, repartido en tres trabajos: seguido pasa de 50 minutos en una máquina lenta. |
| Sistema limpio | contenedores de Arch y Ubuntu 24.04 | El mismo binario de Linux, con un usuario sin privilegios. |
| Catálogo | contenedor de Arch | El catálogo contra el AWS CLI que instala Arch. |

La pasada semanal avisa cuando cambia algo de fuera: Arch, AWS CLI o la red.

## Publicación

1. Revisar la rama, las notas y la candidata instalada en un equipo real.
2. Integrar en `main`. `VERSION` y la línea `bootstrap_tag` de `install.sh` tienen que decir la versión que sale; `check.sh` lo exige.
3. Escribir `docs/releases/<versión>.md`: son las notas de la release.
4. Crear el tag `v<versión>` en el commit aprobado y subirlo.
5. `release.yml` comprueba que el tag es la versión de `VERSION` y que tiene notas, y repite la matriz entera. Si falla un trabajo, no se publica nada.
6. `publish.yml` toma los bytes que pasó esa matriz, vuelve a comprobar sus sumas, firma su procedencia y crea la release. Una alpha o una candidata sale como prerelease y nunca como `latest`.
7. Después se despliega en Pages el `install.sh` de esa release: la orden corta no cambia.

Cualquiera puede comprobar de dónde sale un binario descargado:

```bash
gh attestation verify nubeiro-0.1.0-alpha.1-linux-amd64 --repo samuhlo/nubeiro
```

Revisar una candidata no autoriza a publicarla: el tag lo pide Samu.

## Ajustes del repositorio

Lo que no está en los archivos y hay que repetir si se recrea el repositorio:

- Pages con origen «GitHub Actions», y en el entorno `github-pages` permiso de despliegue para la rama `main` y los tags `v*`.
- `main` protegida: para integrar exige «Construir y probar» en las dos plataformas, «Sistema limpio» en Arch y Ubuntu, y «Catálogo contra el AWS CLI de Arch». Van por nombre: si se renombra un trabajo de `candidate.yml`, hay que cambiarlo aquí o ninguna PR se podrá integrar.
- Aviso de secretos y bloqueo al subirlos, activados.
- Dependabot revisa cada semana las acciones y las dependencias de Bun (`.github/dependabot.yml`). Al subir una hay que poner su licencia en `LICENCIAS.txt`: `check.sh` lo exige.

## Más adelante

Homebrew, AUR y mise, como envoltorios de este mismo instalador. Windows y los paquetes `.deb` y `.rpm` no están previstos.
