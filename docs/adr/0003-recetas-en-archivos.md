# 0003 · Recetas, piezas y recursos son archivos

Fecha: 2026-12-04 · Estado: en vigor · Decide: Samu

## Decisión

Lo que nubeiro sabe hacer no está en el código Go sino en archivos YAML editables: recetas, piezas, tipos de recurso y comprobaciones. El programa es el motor que los lee, pregunta los valores, lanza las órdenes y lleva la cuenta.

## Por qué

- **Se leen.** Una receta es la lista de órdenes de `aws` con su explicación. Es a la vez lo que se ejecuta y lo que se enseña.
- **Se editan y se añaden sin recompilar.** Samu quiere ir ampliando la herramienta con lo que aprenda.
- **Sirven para cualquier CLI.** Una receta de Google Cloud será otro archivo con órdenes de `gcloud`.
- **n_ein puede escribirlas.** Añadir una práctica nueva es pedirle un archivo, no un cambio en el programa.

## Dónde viven

- Las que trae nubeiro van dentro del ejecutable.
- Las de Samu, y las copias editadas de las que trae, en `~/.config/nubeiro/`. Una con el mismo nombre tiene preferencia.

## Límite, para que no crezca solo

El formato tiene valores, pasos, una condición simple por paso (`cuando`) y una repetición simple (`repite`). No tiene funciones, ni variables calculadas, ni bucles anidados. Si una receta necesita más que eso, se parte en piezas o se revisa esta decisión. El formato está en `docs/design/recetas.md`.
