# 0006 · nubeiro se instala a sí mismo

Fecha: 2026-12-06 · Estado: en vigor · Decide: Samu («crearle un instalador como con nein»); la forma, propuesta por Claude

## Decisión

nubeiro se reparte como un único binario por plataforma, publicado en las releases de GitHub con su SHA-256 y su procedencia firmada. `install.sh` solo descarga el binario de una release fijada, comprueba la suma y lo ejecuta con `instalar`. Elegir versión, descargar, comprobar, cambiar de versión y volver atrás lo hace nubeiro, en Go y con pruebas, y es el mismo código de `nubeiro actualizar`.

Se instala como usuario en `~/.local/share/nubeiro`, con un enlace en `~/.local/bin`. Hay dos canales, preview y estable, y las versiones siguen SemVer.

## Por qué

- En n_ein el reparto es el mismo (`install.sh` → `n-ein-install fetch`), pero con un ejecutable aparte porque el paquete lleva Node, Bun y más programas. nubeiro es un solo binario con el catálogo dentro: no necesita ni paquete ni segundo ejecutable.
- La lógica que puede fallar (ordenar versiones, descartar releases incompletas, no bajar de versión, deshacer si el binario nuevo no arranca) queda en un sitio que se puede probar sin red. En bash quedan cuarenta líneas que solo descargan y comparan una suma.
- Actualizar no toca lo del usuario porque no hay nada que mezclar: las recetas de serie van dentro del binario y las propias, en `~/.config/nubeiro`, ganan al cargar (ADR 0003).

## Consecuencias

- El binario se descarga dos veces en una instalación nueva: el de la release fijada en `install.sh` y el de la versión elegida. Son unos 10 MB cada vez.
- AWS CLI sigue siendo un requisito que nubeiro no instala (ADR 0002). `doctor` dice si falta.
- El ADR 0004 sigue en vigor: nubeiro se hace primero para Omarchy. Publicarlo añade macOS arm64 como plataforma comprobada en cada cambio, sin uso diario; nada se diseña para Windows.
- Publicar pide que pase la matriz entera en GitHub. No hay camino para subir un binario construido a mano.

## Lo que se descartó

- **`go install` como única vía.** Funciona (`go install github.com/samuhlo/nubeiro/cmd/nubeiro@latest`), pero exige Go y no da canales, comprobación ni vuelta atrás.
- **Paquetes del sistema** (`.deb`, `.rpm`, AUR, Homebrew). Más adelante, como envoltorios de este instalador.
