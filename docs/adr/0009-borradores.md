# 0009 · Lo creado nace borrador, y un borrador es un sitio

Fecha: 2026-12-07 · Estado: en vigor · Decide: Samu («Deberia poder borrarse las recetas creadas o fijarlas para queden en el catalogo si me gustan», y «Tu propuesta» a la forma, 2026-12-07); la forma, propuesta por Claude

## Decisión

Una receta creada desde nubeiro, a mano desde la plantilla o escrita por la IA, nace **borrador**: se guarda en `~/.config/nubeiro/<proveedor>/borradores/<nombre>/` y no en `recetas/`. Se carga con las demás y vale para todo (leer, editar, en seco, lanzar, comprobar); la pantalla la enseña arriba, en su grupo, y `nubeiro recetas` la marca `[borrador]`. **Fijarla** mueve su carpeta a `recetas/`. **Quitar** borra la carpeta de cualquier receta del usuario, borrador o fijada.

Un borrador no tapa a una receta que ya existe con su nombre, de serie o fijada: no se usa y `receta comprobar` lo dice.

Quitar se niega si una ejecución de esa receta está en marcha, a medias o hecha sin limpiar, salvo que debajo quede la de serie o la receta solo calcule.

## Por qué

- **Crear es barato y casi siempre de prueba.** Con la IA una receta sale de un enunciado pegado: se hacen varias hasta que una sirve. Mezcladas con las buenas desde el primer momento ensucian el catálogo, que era lo que pasaba (dos `prueba` entre las recetas de Samu).
- **Un sitio, no una clave.** Marcarlo dentro del archivo (`borrador: sí`) habría metido en el formato de receta algo que no es de la receta: el formato se le manda entero a la IA que las escribe y lo comprueba el validador. Con una carpeta, el archivo de un borrador es idéntico al de una receta fijada y fijar es mover una carpeta.
- **Fijar no es promover a serie.** Una receta de serie va dentro del binario y solo cuenta como hecha tras correr y limpiarse en una cuenta real. Eso es un trabajo en el repositorio, no una tecla.
- **Sin su receta, una ejecución no se sigue ni se limpia** (`ejecucion.Restaurar` la busca en el catálogo): quitarla con una ejecución viva dejaría recursos en la cuenta sin manera de borrarlos desde nubeiro.

## Lo que cuesta

Quien tenga guiones que crean una receta y la buscan en `recetas/` la encontrará en `borradores/`. Los nombres siguen siendo únicos entre las dos carpetas.
