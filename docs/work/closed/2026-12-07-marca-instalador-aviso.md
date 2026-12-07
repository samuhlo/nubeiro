# Marca, instalador con marca y aviso de versión

Estado: cerrado · Rama: feat/marca-instalador-aviso · Tests: `scripts/check.sh`
Autorización: construir los tres pedidos («Me gustaría que me diseñaras algún logo y animación… que el installer tuviera algo más de chicha… y meterle como nein un aviso de que hay nueva versión», 2026-12-07). Samu eligió el logo: «Vamos con la recomendada» (01 Chuvia, 2026-12-07). Tag, release y fusión a `main` esperan a que Samu los pida.
Objetivo: que nubeiro tenga marca propia con la gramática de n_ein (logo con una animación de apertura), un instalador que enseñe lo que hace paso a paso y un aviso de versión nueva que se vea y se atienda desde la portada.
Siguiente: nada de este trabajo. Publicado en la 0.1.0-alpha.6.

## Pedidos

1. «diseñaras algún logo y animación para nubeiro, como el de n_ein pero que tenga que ver con la app, manteniendo el estilo» → portada (`internal/pantalla/inicio.go`), instalador, `docs/design/terminal.md` → cuatro propuestas animadas en `docs/design/marca/` (vista de diseños de n_ein); la elegida se dibuja en Go una sola vez al abrir y queda quieta; probar: `nubeiro` en una terminal de 30 filas anima el logo y lo deja como el fotograma final de la propuesta; con `-once`, sin TTY o con `NO_COLOR`, sale el fotograma final sin animar.
2. «que el installer tuviera algo más de chicha como el de nein que es muy chulo cuando está instalando» → `nubeiro instalar|actualizar` (`cmd/nubeiro/entrega.go`), `install.sh` → con terminal: marca, `// 000  INSTALAR` y un paso por línea con indicador vivo y `✓`; probar: `scripts/installer-e2e.sh` sigue pasando (sin terminal, las filas planas de siempre) y, en una terminal, la instalación en un hogar vacío enseña los pasos.
3. «meterle como nein un aviso de que hay nueva versión» → portada, vista de sistema, orden nueva `nubeiro novedades` → fila propia `▲ nueva versión X · u actualizar · n novedades` que parpadea dos veces y se queda; `u` actualiza desde la portada y `n` enseña las notas; probar: pruebas de la pantalla con una novedad y `nubeiro novedades` contra un servidor de releases de prueba.

Lo que comparte código y tiene que seguir igual: las filas planas de `instalar`, `actualizar` y `doctor` sin terminal (contrato); el aviso `falta aws cli · s para instalarlo`; `u` y la fila `actualizaciones` de la vista de sistema; que el inicio nunca espere a la red.

## Decisiones

- El aviso tiene fila propia y sale aunque falte el programa de la nube: son dos cosas distintas y la de la versión no debe taparse.
- Las novedades se leen del cuerpo de las releases de GitHub (son `docs/releases/<versión>.md`), con la misma consulta que ya hace `actualizar`: ningún servidor nuevo.
- La superficie del instalador sale solo con terminal (sin color, la misma sin animar); sin terminal, las filas planas, que son contrato.
- `install.sh` ya no lanza `doctor`: pasa `--doctor` a `instalar`, que lo cuenta como último paso (o lo escribe plano sin terminal). Así el doctor entra en la superficie.
- La marca vive en `internal/marca`: colores, letras, lienzo de medios bloques y la propuesta elegida. Es la 01 Chuvia; las otras tres quedan en `docs/design/marca/`.
- Fuera: marca pequeña distinta para el instalador (usa la grande), sonido, y animaciones en bucle salvo el indicador de trabajo.

## Tareas

- [x] T0 · Propuestas de marca — cuatro páginas animadas en `docs/design/marca/`, vistas en chromium asentadas y sus fotogramas comprobados como texto. `b4a7b1f`
- [x] T1 · Aviso de versión como el de n_ein — pruebas de la pantalla (fila, parpadeo, `u`/`n`, los dos avisos a la vez) y de `nubeiro novedades` contra el canal de prueba; la orden, además, contra las releases publicadas (`0.1.0-alpha.5 · al día`). `31fc40c`
- [x] T2 · Instalador con marca — pruebas con la salida exacta sin color (plan, instalar, al día, actualizar con doctor, suma torcida, sin red); `installer-e2e.sh` 11 pasos sin terminal; y en una terminal (tmux), `curl … | bash` en un hogar vacío contra un servidor local y `actualizar --doctor`, con el logo animado. `2a1ee8d`
- [x] T3 · Logo elegido en la portada — 01 Chuvia: apertura única, lema y avisos al asentarse, sin repetirse al volver (pruebas de la pantalla, el fixture contra la propuesta y vista en tmux a mitad y asentada). `2c74901`

## Registro

- Petición (2026-12-07): «Me gustaria que me diseñaras algun logo y animacion para nubeiro, como el de n_ein pero que tenga que ver con la app, manteniendo el estilo. Tambien me gustaria que el installer tuviera algo mas de chicha como el de nein que es muy chulo cuando esta instalando, y meterle como nein un aviso de que hay nueva version.» Elección del logo: «Vamos con la recomendada».
- Resultado: los tres pedidos hechos en la rama `feat/marca-instalador-aviso`. Comprobación final sobre el último código: `scripts/check.sh` y `scripts/build-release.sh` + `scripts/installer-e2e.sh` (11 pasos), los dos bien.
- Del repaso antes de cerrar salieron tres fallos, corregidos con su prueba en `2c74901`: los tics del inicio se perdían con la ayuda encima, el aviso volvía a parpadear al regresar al inicio y `--doctor` se ignoraba con un programa suelto y al estar al día.
- Sin comprobar: un paso fallido con color; macOS; `shellcheck` (no está aquí, lo pasa la CI). La aceptación visual de la propuesta en la vista de diseños queda para Samu.
- Publicado en la 0.1.0-alpha.6 («Venga, fusiona y saca version», 2026-12-07): PR #11 fusionada (`9bb52d0`), tag `v0.1.0-alpha.6`, prerelease con sus cinco adjuntos y Pages sirviendo su `install.sh`. Comprobado después: la orden pública de curl en un hogar vacío, en una terminal, instala la alpha.6 por pasos; y antes de publicar, contra un servidor local, el aviso con `n` y `u` hasta reabrirse en la versión nueva. El aviso contra el canal publicado se verá con la versión siguiente.
