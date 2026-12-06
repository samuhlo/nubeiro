# nubeiro · repositorio, instalador y primera alpha

Estado: activo · Rama: distribucion · Tests: `go test ./...` (`make test`); al cerrar T7, `scripts/check.sh` y `scripts/installer-e2e.sh`
Autorización: solo el plan (Samu, 2026-12-06). Construir espera a que Samu cierre las decisiones abiertas; reescribir el historial, crear el repositorio, integrar en `main` y publicar la alpha piden su visto bueno cada una.
Objetivo: nubeiro como producto instalable igual que n_ein: repositorio en GitHub, versiones y canales, instalador comprobado en sistemas limpios, README y documentación con el estilo de la casa, y la `0.1.0-alpha.1` publicada.
Siguiente: Samu responde a las decisiones abiertas; después, T1.

Referencia: n_ein (`install.sh`, `docs/11-distribucion.md`, `.github/workflows/{check,candidate,release,publish}.yml`, `scripts/installer-e2e.sh`). Trabajo de v1, que sigue abierto por su lado: `docs/work/2026-12-04-nubeiro-v1.md`.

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

Abiertas, con lo que recomiendo. Son de Samu.

- **D1 · Visibilidad.** Público. Con el repositorio privado los adjuntos no se descargan sin token y no hay instalador de una línea.
- **D2 · El número de cuenta del instituto.** Está en el documento de v1 (T6) y en el historial. Recomiendo sustituirlo por `<cuenta>` en todo el historial antes del primer push: no hay remoto, así que no rompe nada, y se guarda antes una copia (`git bundle`). La alternativa es publicar desde un commit inicial nuevo y perder los 99 commits.
- **D3 · Plataformas de la alpha.** `linux-amd64` y `darwin-arm64`, como n_ein. Hoy compila para las dos y para `linux-arm64` y `darwin-amd64` (probado el 2026-12-06). macOS pide un solo cambio (`open` en vez de `xdg-open`) y se publicaría como «comprobado en CI, sin uso diario». El ADR 0004 sigue valiendo: nada se diseña para Windows.
- **D4 · Licencia.** MIT. n_ein no tiene archivo de licencia; sin él, nadie más puede usarlo legalmente.
- **D5 · Cuándo entra v1 en `main`.** Ahora, por PR, sin esperar a T51 ni T38 (necesitan los labs). Una alpha admite eso si las notas dicen qué está ejecutado en una cuenta real y qué no. El documento de v1 sigue abierto y sus tareas pendientes se hacen en ramas desde `main`.

Técnicas, decididas aquí:

- **El instalador es nubeiro.** `install.sh` solo descarga un binario de una release fijada, comprueba su SHA-256 y lo ejecuta con `instalar`. Canales, orden de versiones, descarga, comprobación y cambio de versión están en Go, con pruebas, y son el mismo código que usa `actualizar`. Es el reparto de n_ein (`install.sh` → `n-ein-install fetch`) sin segundo ejecutable, porque nubeiro es un único binario con el catálogo dentro. Va al ADR 0006.
- **Dónde se instala.** `~/.local/share/nubeiro/versiones/<versión>/nubeiro` y un enlace en `~/.local/bin/nubeiro`. Sin sudo. No se toca `~/.config/nubeiro`, `~/.local/state/nubeiro` ni `~/.aws`, ni los archivos de arranque de la shell: si `~/.local/bin` no está en el PATH, se dice. Se guardan la versión en uso y la anterior.
- **AWS CLI no se instala.** Es un requisito, como en clase. Al terminar, el instalador enseña `nubeiro doctor`, que ya dice qué falta y cómo ponerlo; que falte no hace fallar la instalación.
- **Versiones.** SemVer con tres números. `0.1.0-alpha.N` y `-rc.N` van al canal `preview`; `0.1.0` al `estable`. Los tags llevan `v`. Tags y adjuntos no se cambian una vez publicados: un arreglo es la alpha siguiente. `VERSION` nombra la próxima entrega; el binario la recibe al construir (`-ldflags -X`), y una construcción local se llama `<VERSION>+local.<commit>`. Elegir por canal nunca baja de versión; `--version` sí puede.
- **Adjuntos de cada release.** `nubeiro-<versión>-<plataforma>` y su `.sha256` por plataforma, más `install.sh` con su tag fijado. Sin tarball: no hay más archivos que el binario.
- **Ruta del módulo.** De `nubeiro` a `github.com/samuhlo/nubeiro`, antes de publicar. Es un cambio mecánico de imports y deja funcionar `go install`.
- **URL corta.** `https://samuhlo.github.io/nubeiro/install.sh`, servida por Pages solo después de existir la release, como en n_ein.
- **Opciones en castellano**, como el resto de la herramienta: `--canal preview|estable`, `--version`, `--simular`.
- **Variables solo para pruebas:** `NUBEIRO_BOOTSTRAP_BASE_URL` y `NUBEIRO_RELEASES_API`, que apuntan a un servidor local de adjuntos; solo aceptan HTTPS o `127.0.0.1`.

Fuera de este trabajo: Homebrew, AUR y mise (envoltorios del mismo instalador, más adelante); Windows; `.deb`/`.rpm`; un vigía de dependencias que publique solo, como el de runtimes de n_ein (aquí basta Dependabot); y lo pendiente de v1.

## Tareas

Orden de dependencia. De T2 a T7 no sale nada de este equipo.

- [ ] T1 · Lo que no debe salir — sustituir el número de cuenta en el historial (según D2) con copia previa, y repasar `docs/` y las pruebas por otros datos personales. Blocked by: D2.
- [ ] T2 · Versión inyectada — `VERSION`, `Makefile` con `-ldflags`, ruta del módulo nueva; `nubeiro version` y `doctor` dicen versión y commit. Blocked by: none.
- [ ] T3 · Versiones y canales — `internal/entrega`: leer, ordenar y clasificar versiones; elegir la release de un canal de una lista con borradores e incompletas. Con pruebas primero. Blocked by: T2.
- [ ] T4 · `nubeiro instalar` — descarga, SHA-256, colocación, enlace y `--simular`, contra un servidor de pruebas. Blocked by: T3.
- [ ] T5 · `actualizar`, `volver` y `desinstalar` — el cambio de versión se deshace si el binario nuevo no arranca; `desinstalar` deja la configuración salvo que se pida. Blocked by: T4.
- [ ] T6 · macOS — `open` en vez de `xdg-open` y lo que salga al compilar y probar allí. Blocked by: D3.
- [ ] T7 · Paquete y prueba de instalación en local — `install.sh`, `scripts/build-release.sh`, `scripts/check.sh` y `scripts/installer-e2e.sh`: hogar limpio con espacios en la ruta, PATH sin Go, `aws` de mentira, instalar, repetir, rechazar bytes corruptos, actualizar desde una versión anterior, volver y desinstalar. Blocked by: T5.
- [ ] T8 · Documentación — `docs/guia.md` (uso, orden por orden), `docs/distribucion.md` (versiones, instalación, comprobaciones, cómo se publica), ADR 0006, nota en el ADR 0004, `AGENTS.md` (el README lo enlaza y no existe), términos nuevos en `GLOSSARY.md`, `LICENSE` según D4. Blocked by: T5.
- [ ] T9 · README con el estilo de la casa — cabecera `./NUBEIRO.sh`, `QUICK_START`, la fricción, qué hace, las órdenes, requisitos, estructura y estado; capturas de la portada y de una receta en `docs/assets/`. Blocked by: T7, T8.
- [ ] T10 · Repositorio en GitHub — crear `samuhlo/nubeiro`, subir, descripción y temas, Pages con origen Actions, Dependabot para Go y Actions, aviso de secretos al subir. Blocked by: T1, D1 — espera: visto bueno de Samu.
- [ ] T11 · Comprobaciones en GitHub — `check.yml` y `candidate.yml`: Ubuntu 24.04 y macOS 15 nativos, contenedores limpios de Arch y Ubuntu con el mismo binario, `go test -tags aws ./catalogo` donde haya AWS CLI, disparo semanal. `main` protegida exigiendo esos trabajos. Blocked by: T7, T10.
- [ ] T12 · Publicación — `release.yml` y `publish.yml`: el tag tiene que coincidir con `VERSION`, se publican los mismos bytes que pasó la matriz, con procedencia firmada, prerelease si es alpha, y Pages después. Blocked by: T11.
- [ ] T13 · Candidata — v1 a `main` por PR (D5), notas en `docs/releases/0.1.0-alpha.1.md` con lo comprobado en cuenta real y lo que no, y recorrido en el Omarchy de Samu con el binario candidato. Blocked by: T9, T12 — espera: visto bueno de Samu para integrar.
- [ ] T14 · `0.1.0-alpha.1` — tag, release, e instalación desde la URL real en contenedor limpio y en el equipo de Samu; `gh attestation verify` sobre lo descargado. Blocked by: T13 — espera: petición explícita de Samu.
- [ ] T15 · Aviso de versión nueva — la portada y `doctor` consultan las releases del canal sin bloquear, con caché de seis horas, y ofrecen actualizar. Sale en la alpha.2. Blocked by: T14.

## Registro

- 2026-12-06 · Petición de Samu: «Creo que deberiamos ir pensando en tener esto en un repo de github, y crearle un instalador como con nein. Tambien meterle ya la documentacion y el README con mi estilo. Monta un plan profesional para esto, control de versiones, pruebas de instalacion ... Vamos, que sea un producto como nein.. Y sacamos la primera alpha.»
- 2026-12-06 · Estado de partida: sin remoto ni tags; `main` tiene solo la documentación inicial y `v1` va 98 commits por delante; versión `0.1.0` escrita a mano en `cmd/nubeiro/main.go`; sin `LICENSE` ni `AGENTS.md`; `go vet` y `go test ./...` en verde; sin claves reales en el árbol ni en el historial (lo único que casa con un patrón de clave es un dato de prueba).
