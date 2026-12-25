# 0011 · Construir es conectar piezas, y el esquema sale de ellas

Fecha: 2026-12-25 · Estado: en vigor · Decide: Samu («Modo construir… ir conectando las cosas que vaya creando», «pieza a pieza, y ofrece lo que falta», «cambiarlos todos por el automático», 2026-12-25); la forma, propuesta por Claude

## Decisión

**Lo que se construye en pantalla se guarda como una receta normal**, hecha solo de pasos con `usa`. No hay otro formato, ni una marca en el archivo, y el motor no sabe de dónde salió. Se vuelve a abrir para construir si, al leerla y escribirla, queda igual; si no, se dice por qué y se edita en `nvim`.

**El esquema de una receta sale de sus pasos y sus valores.** Se deja de dibujar a mano. Un `esquema` escrito solo se usa si algún paso lanza una orden que no dice qué monta.

**Qué se conecta con qué, cómo se dibuja cada cosa y qué le suele faltar son datos del catálogo** (`de`, `dibuja`, `dibujo`, `conviene`). El programa no sabe qué es una subred.

## Por qué

- El catálogo ya decía qué pide y qué crea cada pieza: faltaba usarlo. Con un formato propio, seguir, limpiar, comprobar y el guion habrían necesitado una segunda versión.
- Un esquema a mano no cambia con los valores ni con lo que se activa, y una receta de la IA o construida no tendría quien lo dibujara. Hasta aquí mandaba lo contrario (2026-12-06, «uno generado desde los pasos no explica la arquitectura»): era cierto mientras los pasos no decían qué unían.
- El dibujante es propio porque las librerías miradas no colocan bien cajas dentro de cajas (`docs/research/2026-12-25-constructor-y-esquemas.md`).

## Lo que cuesta

- Una pieza nueva tiene que decir qué dibuja; una prueba lo exige.
- El esquema es más grande que los de a mano y en la ficha de 80×24 no cabe: se lee con `l`.
- Lo que en una receta es condicional (`cuando`), se repite o va a otra región no se construye en pantalla.
- Las claves nuevas no las conocen las versiones hasta la 0.1.1-alpha.1: tras `nubeiro volver`, una copia propia de una pieza de serie hecha después sale como rota.
