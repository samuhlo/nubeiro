# 0005 · Un proveedor es un programa oficial y sus archivos

Fecha: 2026-12-04 · Estado: en vigor (propuesto por Claude como consecuencia de 0002 y 0003)

## Decisión

Para nubeiro, una nube es: el programa oficial que la maneja (`aws`, más adelante `gcloud`, `az`), cómo se comprueba quién eres en ella, cómo se forman los enlaces a su consola, y una carpeta con sus recetas, piezas y tipos de recurso.

No hay una capa común que haga parecer iguales a las nubes. `nubeiro` enseña cada una con sus nombres.

## Por qué

- Samu quiere añadir otras nubes más adelante. Así, añadir una es escribir archivos y una definición corta de proveedor, sin tocar el motor.
- Ocultar las diferencias entre proveedores estorba cuando se están aprendiendo, y una herramienta de trabajo necesita las opciones propias de cada uno.

## Otros programas

Algunas prácticas necesitan algo más que `aws`: `docker` para subir una imagen a ECR, `curl` para comprobar una web. Una receta declara qué programas usa y nubeiro comprueba que están antes de empezar. Solo puede lanzar los que la receta declara.
