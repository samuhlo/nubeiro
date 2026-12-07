# nubeiro · repositorio, instalador y primera alpha

Estado: cerrado · Rama: distribucion (integrada en `main` con la PR #1; T15, en `ensayo-lab`) · Tests: `scripts/check.sh` y `scripts/installer-e2e.sh`
Autorización: implementación del plan (Samu, 2026-12-06: «1 publico 2 lo que recomiendes 3 lo que recomiendes 4 lo que recomiendes […] Hazlo») y, el mismo día, «Integra y publica».
Objetivo: nubeiro como producto instalable igual que n_ein: repositorio en GitHub, versiones y canales, instalador comprobado en sistemas limpios, README y documentación con el estilo de la casa, y la `0.1.0-alpha.1` publicada.
Siguiente: nada de este trabajo. T15 sale en la 0.1.0-alpha.5.

Referencia: n_ein (`install.sh`, `docs/11-distribucion.md`, `.github/workflows/{check,candidate,release,publish}.yml`, `scripts/installer-e2e.sh`). Trabajo de v1, que sigue abierto por su lado: `docs/work/closed/2026-12-04-nubeiro-v1.md`.

## Pedidos

1. «tener esto en un repo de github» → `samuhlo/nubeiro`, rama `main`, ajustes del repositorio → `gh repo view samuhlo/nubeiro` lo enseña con `main` por defecto y protegida; `git log origin/main` no contiene el número de cuenta real (`git log --all -p | rg <número>` vacío antes del primer push).
2. «crearle un instalador como con nein» → `install.sh`, órdenes `instalar`, `actualizar`, `volver`, `desinstalar`, paquete `internal/entrega` → en un contenedor limpio de Arch y otro de Ubuntu, con usuario sin privilegios, `curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash` deja `nubeiro version` respondiendo `0.1.0-alpha.1`; una descarga corrupta no se ejecuta; repetir no rompe nada; actualizar y volver atrás conservan `~/.config/nubeiro` y `~/.local/state/nubeiro` byte a byte.
3. «meterle ya la documentacion y el README con mi estilo» → `README.md`, `docs/guia.md`, `docs/distribucion.md`, `AGENTS.md`, ADR 0006, `GLOSSARY.md` → README con la gramática de la skill `readme` y los de n_ein; cada enlace relativo existe y cada orden del README se ejecuta tal cual contra el binario publicado.
4. «control de versiones» → `VERSION`, tags `v…`, canales, `docs/releases/` → `nubeiro version` dice la versión del tag; un tag que no coincide con `VERSION` no publica; una alpha sale como prerelease y nunca como `latest`.
5. «pruebas de instalacion» → `scripts/installer-e2e.sh`, `candidate.yml` → la matriz corre en cada push y PR, y una vez por semana; ningún adjunto se publica si falla un trabajo.
6. «que sea un producto como nein» → todo lo anterior más procedencia firmada de los adjuntos, notas por versión y aviso de versión nueva → `gh attestation verify` acepta el binario descargado.
7. «sacamos la primera alpha» → tag `v0.1.0-alpha.1` → release en GitHub con sus adjuntos y notas; instalada desde la URL real en un contenedor limpio y en el Omarchy de Samu.

Lo que ya existe y este trabajo toca: `nubeiro version` (pasa de constante a versión inyectada), `doctor` (enseña la versión; gana una fila de versión disponible en T14), `AbrirEnlace` (`xdg-open`, solo Linux) y el reparto de órdenes de `cmd/nubeiro/main.go`. Cada uno conserva sus pruebas y `go test ./...` entero sigue en verde.

## Decisiones

De Samu (2026-12-06):

- **D1 · Visibilidad:** público. Con el repositorio privado los adjuntos no se descargan sin token y no hay instalador de una línea.
- **D2 · El número de cuenta del instituto:** sustituido por `<cuenta>` en todo el historial antes del primer push. La copia de antes está en `.git/nubeiro-antes-de-reescribir.bundle`, solo en este equipo.
- **D3 · Plataformas de la alpha:** `linux-amd64` y `darwin-arm64`, como n_ein. macOS se publica como «comprobado en CI, sin uso diario». El ADR 0004 sigue valiendo: nada se diseña para Windows.
- **D4 · Licencia:** MIT, también en n_ein («metele el MIT a nein de paso»).
- **D5 · Cuándo entra v1 en `main`:** ahora, por PR, sin esperar a T51 ni T38 («Integra y publica»). Las notas de la alpha dicen qué está ejecutado en una cuenta real y qué no; lo pendiente de v1 se hace en ramas desde `main`.

Técnicas, decididas aquí:

- **El instalador es nubeiro.** `install.sh` solo descarga un binario de una release fijada, comprueba su SHA-256 y lo ejecuta con `instalar`. Canales, orden de versiones, descarga, comprobación y cambio de versión están en Go, con pruebas, y son el mismo código que usa `actualizar`. Es el reparto de n_ein (`install.sh` → `n-ein-install fetch`) sin segundo ejecutable, porque nubeiro es un único binario con el catálogo dentro. Va al ADR 0006.
- **Dónde se instala.** `~/.local/share/nubeiro/versiones/<versión>/nubeiro` y un enlace en `~/.local/bin/nubeiro`. Sin sudo. No se toca `~/.config/nubeiro`, `~/.local/state/nubeiro` ni `~/.aws`, ni los archivos de arranque de la shell: si `~/.local/bin` no está en el PATH, se dice. Se guardan la versión en uso y la anterior.
- **AWS CLI no se instala.** Es un requisito, como en clase. Al terminar, el instalador enseña `nubeiro doctor`, que ya dice qué falta y cómo ponerlo; que falte no hace fallar la instalación.
- **Versiones.** SemVer con tres números. `0.1.0-alpha.N` y `-rc.N` van al canal `preview`; `0.1.0` al `estable`. Los tags llevan `v`. Tags y adjuntos no se cambian una vez publicados: un arreglo es la alpha siguiente. `VERSION` nombra la próxima entrega; el binario la recibe al construir (`-ldflags -X`), y una construcción local se llama `<VERSION>+local.<commit>`. Elegir por canal nunca baja de versión; `--version` sí puede.
- **Adjuntos de cada release.** `nubeiro-<versión>-<plataforma>` y su `.sha256` por plataforma, más `install.sh` con su tag fijado. Sin tarball: no hay más archivos que el binario.
- **Ruta del módulo.** De `nubeiro` a `github.com/samuhlo/nubeiro`, antes de publicar. Es un cambio mecánico de imports y deja funcionar `go install`.
- **URL corta.** `https://samuhlo.github.io/nubeiro/install.sh`, servida por Pages solo después de existir la release, como en n_ein.
- **Opciones en castellano**, como el resto de la herramienta: `--canal preview|estable`, `--version` y `--en-seco`, que es como ya se llama en `receta`.
- **Variables solo para pruebas:** `NUBEIRO_BOOTSTRAP_BASE_URL` y `NUBEIRO_RELEASES_API`, que apuntan a un servidor local de adjuntos; solo aceptan HTTPS o `127.0.0.1`.

Fuera de este trabajo: Homebrew, AUR y mise (envoltorios del mismo instalador, más adelante); Windows; `.deb`/`.rpm`; un vigía de dependencias que publique solo, como el de runtimes de n_ein (aquí basta Dependabot); y lo pendiente de v1.

## Tareas

Orden de dependencia. De T2 a T7 no sale nada de este equipo.

- [x] T1 · Lo que no debe salir — `git log --all -p | rg <número>` vacío en `main`, `v1` y `distribucion` tras reescribir 99 commits; los demás números de cuenta del árbol son de prueba y el correo de los commits es el `noreply` de GitHub.
- [x] T2 · Versión inyectada — `make && dist/nubeiro version` da `0.1.0-alpha.1+local.<commit>` y `doctor` la misma; `go test ./...` en verde con el módulo `github.com/samuhlo/nubeiro`.
- [x] T3 · Versiones y canales — `go test ./internal/entrega`: orden SemVer (`alpha.2` antes que `alpha.10`, `rc.1` antes que la estable), y la elección descarta borradores, tags que no son versión y releases sin binario o sin suma para la plataforma. El canal preview incluye las estables.
- [x] T4 · `nubeiro instalar` — `go test -race ./internal/entrega ./cmd/nubeiro`: instala contra un servidor de pruebas, deja el enlace y `instalacion.json`; suma torcida, binario que no arranca o que dice otra versión, enlace ajeno y descarga sin HTTPS no instalan nada; `--en-seco` no escribe en `~/.local`.
- [x] T5 · `actualizar`, `volver` y `desinstalar` — mismas pruebas: al día no descarga, el canal no baja de versión sin `--version`, se guardan la versión en uso y la anterior, `volver` las cambia, y `desinstalar` deja `~/.config/nubeiro` y `~/.local/state/nubeiro` salvo con `--todo`.
- [x] T6 · macOS — `open` en vez de `xdg-open`; el trabajo «Probar (darwin-arm64)» pasa `check.sh` y la instalación de punta a punta en macOS 15 (run 47640223257).
- [x] T7 · Paquete y prueba de instalación en local — `scripts/build-release.sh 0.1.0-alpha.1 && scripts/installer-e2e.sh dist/releases 0.1.0-alpha.1` pasa sus 10 pasos en Omarchy (en seco, instalador con bytes cambiados, hogar vacío con espacios, catálogo del binario, actualizar, repetir, versión con suma ajena, volver, lo del usuario byte a byte, desinstalar); `scripts/check.sh` en verde, sin shellcheck en este equipo.
- [x] T8 · Documentación — `docs/guia.md`, `docs/distribucion.md`, ADR 0006 y nota en el 0004, `AGENTS.md`, cinco términos en `GLOSSARY.md` y `LICENSE` MIT; todos los enlaces relativos existen y los ejemplos de la guía están en el catálogo.
- [x] T9 · README con el estilo de la casa — cabecera `./NUBEIRO.sh`, once secciones y `docs/assets/portada.svg`, sacada de la pantalla real con `scripts/captura.py`; enlaces relativos comprobados. La captura de una receta en pantalla queda para Samu: pide una terminal de verdad.
- [x] T10 · Repositorio en GitHub — https://github.com/samuhlo/nubeiro público, `main` por defecto, temas, Pages con origen Actions y tags `v*` permitidos en su entorno, aviso de secretos y bloqueo al subir, Dependabot. `LICENSE` MIT en n_ein: PR samuhlo/n_ein#40.
- [x] T11 · Comprobaciones en GitHub — run 47641101775 de la PR #1 en verde: Ubuntu 24.04 (con shellcheck), macOS 15 arm64, contenedores limpios de Arch y Ubuntu con el mismo binario, y el catálogo contra AWS CLI 2.37.9 de Arch; `main` exige esos cinco trabajos.
- [x] T12 · Publicación — run 47641693834 del tag `v0.1.0-alpha.1`: la matriz entera, `publish` y `pages` en verde; la release salió como prerelease y no como `latest`, con cinco adjuntos.
- [x] T13 · Candidata — PR #1 integrada en `main` (`cea3165`) con sus cinco comprobaciones en verde, tras la revisión y sus correcciones. El recorrido en el Omarchy de Samu se hace ya con la versión publicada.
- [x] T14 · `0.1.0-alpha.1` — https://github.com/samuhlo/nubeiro/releases/tag/v0.1.0-alpha.1; `curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash` instala la `0.1.0-alpha.1` en un hogar vacío de Omarchy y en un contenedor limpio de Arch con usuario sin privilegios (allí `doctor` dice que falta AWS CLI y la instalación termina bien); `gh attestation verify` acepta el binario, firmado por `publish.yml@refs/tags/v0.1.0-alpha.1`. Falta instalarla en el hogar real de Samu: lo hace él.
- [x] T15 · Aviso de versión nueva — la portada lo hace desde la 0.1.0-alpha.4 (el actualizador de `docs/work/closed/2026-12-06-opciones-e-ia.md`, T12: inicio y vista de sistema, con lo apuntado seis horas). Faltaba `doctor`: `go test ./cmd/nubeiro -run "TestDoctorDiceSiHay|TestDoctorSinInstalador"` contra un servidor de releases de prueba: lleva la fila `actualizaciones`, mira el canal solo si lo apuntado por la pantalla ha caducado y sin apuntar nada (`scripts/installer-e2e.sh` lo exige: instalar no toca lo del usuario), dice `0.1.0-alpha.4 disponible · ponla con: nubeiro actualizar` sin contarlo como fallo, y con `mirar_versiones: no` no sale a la red.

## Registro

- 2026-12-06 · Petición de Samu: «Creo que deberiamos ir pensando en tener esto en un repo de github, y crearle un instalador como con nein. Tambien meterle ya la documentacion y el README con mi estilo. Monta un plan profesional para esto, control de versiones, pruebas de instalacion ... Vamos, que sea un producto como nein.. Y sacamos la primera alpha.»
- 2026-12-06 · Estado de partida: sin remoto ni tags; `main` tiene solo la documentación inicial y `v1` va 98 commits por delante; versión `0.1.0` escrita a mano en `cmd/nubeiro/main.go`; sin `LICENSE` ni `AGENTS.md`; `go vet` y `go test ./...` en verde; sin claves reales en el árbol ni en el historial (lo único que casa con un patrón de clave es un dato de prueba).
- 2026-12-06 · Samu: «1 publico 2 lo que recomiendes 3 lo que recomiendes  4 lo que recomiendes ( metele el MIT a nein de paso ). Hazlo». La quinta decisión quedó sin respuesta.
- 2026-12-06 · Revisión propia antes de la candidata: `--canal` con `--version` se ignoraba en silencio, `desinstalar --todo` borraba lo del usuario sin confirmar, bajar a una versión concreta sacaba de preview y `docs/design/` describía órdenes y carpetas de antes. Corregido en `5df1b93`.
- 2026-12-06 · Sin comprobar hasta que exista un tag: `release.yml`, `publish.yml`, la procedencia firmada y el despliegue de Pages. No hay forma de ensayarlos sin publicar.
- 2026-12-06 · Samu: «Integra y publica». Publicada la `0.1.0-alpha.1`. Dependabot abrió las PR #2 a #6 con subidas de versión mayor de acciones; cuatro de ellas (attest, configure-pages, upload-pages-artifact, deploy-pages) solo se ejercitan al publicar, así que su comprobación en verde no las prueba.
- 2026-12-07 · Samu: «Soluciona lo pendiente y sacamos la alpha.5». T15 se cierra con la fila de `doctor`. Las PR #2 a #6 de Dependabot se integran después de publicar la alpha.5 y no antes: cuatro solo se ejercitan al publicar, y la versión que hace falta para los exámenes sale con las acciones ya probadas.
- Resultado: los pedidos hechos. nubeiro se instala con una orden, se actualiza y se vuelve atrás; cada versión sale con su matriz, sus sumas y su procedencia. Comprobación final: `scripts/check.sh`, `scripts/installer-e2e.sh` y la publicación de cada alpha.
- 2026-12-07 · Publicada la 0.1.0-alpha.5 con las acciones de siempre. Las PR #2 a #6 de Dependabot siguen abiertas: integrarlas en `main` queda para cuando Samu lo diga; cuatro solo se ejercitan al publicar, así que su primera prueba de verdad será la versión siguiente.
