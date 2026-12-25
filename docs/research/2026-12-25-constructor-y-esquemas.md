# Construir recetas conectando piezas, y esquemas que se dibujan solos

Fecha: 2026-12-25 · Código observado: `0817fba` (0.1.1-alpha.1) · Investigación, sin decidir. Prototipo desechable: rama local `prototipo/constructor-y-esquemas` (`d8154dc`).

Lo pide Samu: ir eligiendo recursos de AWS, darles sus propiedades y conectarlos hasta formar una receta; y ver el esquema crecer mientras tanto, a poder ser dentro de la terminal.

## En corto

- **El constructor no necesita otro motor.** Un montaje de piezas conectadas se puede escribir como una receta normal, con `usa`, `con` y `guarda`. Comprobar, lanzar, seguir, limpiar, el guion y los borradores ya valen para ella.
- **El esquema puede salir de esas mismas conexiones**, en la terminal y con caracteres. No hace falta navegador.
- **Conviene un dibujante propio.** Las librerías miradas no colocan bien las cajas anidadas, que aquí son lo principal.

## Lo comprobado

### El catálogo ya es casi un grafo

Contado sobre `catalogo/aws`: 107 piezas y 39 tipos de recurso.

- Una pieza dice qué recursos necesita (`tipo: recurso`, `de: vpc`) y qué crea (`consola: subred`). Con eso se sabe qué se puede conectar con qué.
- 35 de los 39 tipos tienen una pieza que los crea. Faltan `instantanea`, `mrap`, `trabajo` y `rol-iam`: el MRAP y el rol sí se crean (`mrap-crear`, `rol-tarea-crear`), pero sus piezas no lo declaran.
- 25 piezas parten de cero; las demás piden algún recurso.

### Una receta generada corre en el motor publicado

El prototipo parte de 19 piezas (VPC, dos subredes, internet gateway, NAT, tablas, grupos con sus reglas y dos máquinas) y escribe un borrador. Con el ejecutable 0.1.1-alpha.1, un hogar vacío y `tests/aws-falso`:

- `receta comprobar`: sin errores y un aviso, el del esquema de más de 44 columnas;
- `receta --si`: hecha, 19 de 19, con los ids de cada paso en los siguientes;
- `limpiar`: limpiada, en orden inverso.

No prueba que AWS lo acepte: eso pide un Learner Lab.

### El esquema se dibuja solo

- «Red pública y privada» sale entera de sus pasos, sin tocar su archivo: sus 19 pasos activos, con la VPC, las subredes dentro, las máquinas dentro de ellas y las reglas como líneas con su puerto.
- La receta de la prueba anterior ocupa 71 columnas. La de serie sale en 98, 69 o 46, según el ancho que se le dé.
- Tarda entre 1 y 210 ms sin optimizar; en la pantalla habría que calcularlo solo cuando cambia algo.

Lo que salió mal, y qué lo arregla:

| Fallo | Causa | Arreglo |
|---|---|---|
| En «web balanceada» faltan 2 de 4 líneas de unión | unas cajas quedan sin sitio libre por donde salir | dejar siempre un pasillo entre cajas |
| Algún puerto se lee cortado | el rótulo cae encima de otra línea | reservar su hueco, o llevarlo a una leyenda |
| «Peering» sale casi vacío | 6 de sus 13 pasos activos son órdenes sueltas, sin pieza | conservar su esquema a mano |

## Alternativas para dibujar

| Opción | Lo visto | Veredicto |
|---|---|---|
| Dibujante propio | 65 líneas en el prototipo; sin dependencias | recomendado |
| `beautiful-mermaid` 1.1.3 (MIT) | probado con el mismo caso: mete «internet» y «mi ip» dentro de la VPC y repite la subred privada como una caja suelta fuera. Trae `elkjs` [1] | no |
| D2, salida de texto | su documentación la llama alpha y avisa de sus límites [2]; es otro programa que instalar | no |
| `elkjs` 0.12.2 | solo coloca, no dibuja [3]; EPL-2.0 o GPL-3.0; 1,6 MB el archivo de la 0.11 | solo si el propio se queda corto |
| Imagen en la terminal | OpenTUI 0.9.19 trae imágenes por Kitty y Sixel; depende de la terminal y del multiplexor. Sin probar en herdr | no como base |
| Navegador en vivo | dibujo más fino, pero otra ventana, un servidor local y otra interfaz que mantener | más adelante, como exportación |

## Cómo lo resuelve AWS

- La consola, al crear una VPC con «VPC and more», enseña al lado una vista previa de cómo se relacionan los recursos [4]. Es la idea del esquema vivo.
- Infrastructure Composer une tarjetas por sus puertos y dice cuándo una unión no vale. Solo lo hace con algunas; en las demás hay que escribir la relación a mano [5]. nubeiro puede hacerlo con todas las que declaran su tipo.

## Propuesta

### Qué se ve

- **Entrada:** «receta nueva» gana una tercera manera, `construir`, junto a «con ia» y «a mano».
- **Pantalla:** a la izquierda lo que llevas; a la derecha el esquema. En 80 columnas quedan unas 44 para él; una tecla lo pone a pantalla completa, con desplazamiento.
- **Añadir:** se elige de las acciones que ya existen, por servicio. Primero salen las que encajan con lo señalado.
- **Conectar:** al pedir un recurso, ofrece los de ese tipo que ya están en el montaje, o crear uno ahí mismo. No se escriben ids.
- **Quitar:** dice qué depende de ello antes de quitarlo.
- **Guardar:** queda como borrador (ADR 0009) y se lanza como cualquier receta.

### Qué cambia por dentro

- **Tipos de recurso:** una clave nueva que diga cómo se dibuja cada uno: caja que contiene, caja dentro de otra, o nota. Es un dato del catálogo, así que el motor sigue sin saber nada de AWS.
- **Piezas que unen** (reglas, rutas, asociaciones): qué une con qué y qué rótulo lleva.
- **Piezas por ajustar:** 15 guardan más de un dato o ninguno en el paso que crea, y hay que decir cuál es el id. Varias piden como texto algo que es un recurso, como la clave de una máquina o el grupo de subredes de RDS.
- **La receta no cambia de forma.** Volver a abrir en el constructor vale para las hechas solo con piezas.

### Lo que hay que revisar

- El 2026-12-06 se decidió que el esquema se dibuja a mano porque uno generado no explica la arquitectura (`docs/work/closed/2026-12-06-menu-didactico.md`). Con las conexiones declaradas ya se puede generar uno útil, pero los de serie, a mano, siguen siendo más cortos y claros.
- Elegir un recurso que ya está en la cuenta no existe en los valores: hoy se escribe su id. Haría falta esa lista.
- `receta comprobar` no mira si el montaje tiene sentido: una subred «pública» sin ruta a internet pasa. Avisar de lo que falta es parte de lo que haría útil al constructor.

## Fuentes

1. <https://github.com/lukilabs/beautiful-mermaid> y su ficha en npm.
2. <https://d2lang.com/blog/ascii/>
3. <https://github.com/kieler/elkjs> y su ficha en npm.
4. <https://docs.aws.amazon.com/vpc/latest/userguide/create-vpc.html>
5. <https://docs.aws.amazon.com/infrastructure-composer/latest/dg/using-composer-connecting.html>

Todas leídas el 2026-12-25.
