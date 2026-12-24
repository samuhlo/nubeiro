# 0006 · nubeiro se instala a sí mismo

Fecha: 2026-12-06 · Estado: en vigor · Decide: Samu («crearle un instalador como con nein»); la forma, propuesta por Claude

## Decisión

nubeiro se reparte como un único binario por plataforma, publicado en las releases de GitHub con su SHA-256 y su procedencia firmada. `install.sh` solo descarga el binario de una release fijada, comprueba la suma y lo ejecuta con `instalar`. Elegir versión, descargar, comprobar, cambiar de versión y volver atrás lo hace nubeiro, con pruebas, y es el mismo código de `nubeiro actualizar`.

Se instala como usuario en `~/.local/share/nubeiro`, con un enlace en `~/.local/bin`. Hay dos canales, preview y estable, y las versiones siguen SemVer.

## Por qué

- En n_ein el reparto es el mismo (`install.sh` → `n-ein-install fetch`), pero con un ejecutable aparte porque el paquete lleva Node, Bun y más programas. nubeiro es un solo binario con el catálogo dentro: no necesita ni paquete ni segundo ejecutable.
- La lógica que puede fallar (ordenar versiones, descartar releases incompletas, no bajar de versión, deshacer si el binario nuevo no arranca) queda en un sitio que se puede probar sin red. En bash quedan cuarenta líneas que solo descargan y comparan una suma.
- Actualizar no toca lo del usuario porque no hay nada que mezclar: las recetas de serie van dentro del binario y las propias, en `~/.config/nubeiro`, ganan al cargar (ADR 0003).

## Consecuencias

- El binario se descarga dos veces en una instalación nueva: el de la release fijada en `install.sh` y el de la versión elegida. Son unos 110 MB cada vez (12 cuando era Go, ADR 0010).
- AWS CLI es un requisito de uso (ADR 0002) y `doctor` dice si falta. Al principio nubeiro no lo instalaba; desde el 2026-12-06 lo instala cuando falta (ver «Después»).
- El ADR 0004 sigue en vigor: nubeiro se hace primero para Omarchy. Publicarlo añade macOS arm64 como plataforma comprobada en cada cambio, sin uso diario; nada se diseña para Windows.
- Publicar pide que pase la matriz entera en GitHub. No hay camino para subir un binario construido a mano.

## Lo que se descartó

- **`go install` como única vía.** Funcionaba cuando nubeiro era Go (hasta la 0.1.0-alpha.9), pero exige Go y no da canales, comprobación ni vuelta atrás.
- **Paquetes del sistema** (`.deb`, `.rpm`, AUR, Homebrew). Más adelante, como envoltorios de este instalador.

## Después

- 2026-12-06 · Decide: Samu, al instalar nubeiro en el portátil («no instala AWS CLI, y debería si no está instalado»). `nubeiro instalar` instala también AWS CLI cuando falta: con el instalador oficial, como usuario y sin sudo, en `~/.local/share/nubeiro/programas/aws` y con sus enlaces en `~/.local/bin`. Cómo se instala es un dato del proveedor (`proveedor.yaml` · `instalacion`), no del motor. Sigue la misma regla que el resto: la lógica va en nubeiro y con pruebas, y `install.sh` no crece. No se comprueba la firma PGP de AWS CLI: pediría `gpg` o una dependencia nueva y mantener su clave pública, que caduca; la descarga se fía de HTTPS y del servidor oficial. `nubeiro desinstalar` se lleva ese AWS CLI; uno que ya estuviera no se toca.
