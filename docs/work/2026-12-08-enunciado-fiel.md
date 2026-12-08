# Que un enunciado pegado dé la receta que pide

Estado: activo · Rama: feat/enunciado-fiel · Tests: `scripts/check.sh`
Autorización: construir lo pedido («me gustaria que si pego en la practica algo asi, que me lo pueda resolver la app […] Necesito que esto vaya fino», Samu, 2026-12-08). Fusionar, etiquetar y publicar esperan a que lo pida.
Objetivo: que «receta nueva · con ia» sobre un enunciado como el de la U02-T04 (Docker, ECR y AWS Batch sobre EC2) dé una receta que monta lo que el enunciado pide, que los ficheros del .zip no bloqueen y que `limpiar` deje la cuenta como estaba.
Siguiente: T4.

## Pedidos

1. «me gustaria que si pego en la practica algo asi, que me lo pueda resolver la app» → la petición de `crearConIA` (`cmd/nubeiro/nueva.go`), que usan la pantalla (016) y `nubeiro receta nueva <n> --desde`; `catalogoParaAgente` (`nubeiro enunciado`); las piezas de Batch de `catalogo/aws/piezas/` → la IA sabe qué hace cada pieza y hay piezas para Batch sobre EC2. Probar: prueba que mira la petición que recibe el agente (lleva la descripción de la pieza y sus valores), y una generación de verdad desde el enunciado guardado: los pasos de entorno y definición son de EC2 y sus títulos dicen lo que hacen.
2. «Lo de los ficheros, es porq hay un zip para bajar con la tarea, igual estaria bien que me dijera donde copiar los archivos y listo ( ponerme el comando para que sea mas rapido incluso )» → el tipo `carpeta` (`internal/valores/tipos.go`), el formulario 003, el paso a mano en todo lo que lo enseña (plan 004, ejecución 005, modo plano, `--json`, guion, documento de la receta), `docs/design/recetas.md`, `docs/design/terminal.md`, `skills/nubeiro/SKILL.md` → con una carpeta que la receta pide llenar, el formulario no bloquea, la carpeta existe al llegar al paso a mano y el paso dice dónde copiar con la orden en su línea. Probar: pruebas del formulario, del motor y de cada salida; sigue igual: una `carpeta` sin `crea` que no existe se rechaza con «no hay ninguna carpeta» (`web-estatica`).
3. «todo lo que haga, despues de sacar las fotos para el pdf, tendria que borrarlo. Hay alguna opcion rapida ??» → ya existe (`L` en ejecuciones, `nubeiro limpiar <n>`, `nubeiro encargo limpiar`); falta que alcance el grupo de registros que el enunciado manda borrar (8.6) → pieza que crea el grupo, de modo que `limpiar` lo borra si lo creó esta ejecución. Probar: ensayo con `tests/aws-falso/aws`: tras limpiar, las órdenes lanzadas incluyen `delete-log-group`.
4. «Necesito que esto vaya fino» → la prueba de aceptación entera: generar con el motor de IA desde `~/.config/nubeiro/aws/borradores/trabajo-lotes/enunciado.txt`, `receta comprobar` sin errores, `--en-seco`, y ensayo con el `aws` falso hasta el paso a mano y después.

## Decisiones

- **Causa (leída en el código):** la IA recibe de cada pieza su título y los nombres de sus valores. `batch-entorno` es «crear un entorno de cómputo de batch»: no dice que es de Fargate, y la petición manda usar piezas siempre que haya una. La descripción de cada pieza, que sí lo dice (y que dice lo de Learner Lab: `LabRole`, no se crean roles), no se le manda.
- **La IA ve la pieza como es:** descripción, y de cada valor su tipo, sus opciones y su defecto. Y la regla: una pieza se usa solo si hace lo pedido; si no, la orden a mano. Los títulos y el `explica` cuentan lo que el paso hace.
- **Batch sobre EC2, en piezas aparte** (`batch-entorno-ec2`, `batch-definicion-ec2`) y no con un interruptor en las de Fargate: los JSON no comparten campos y `lotes` no se toca. El rol de instancia vale por defecto `LabInstanceProfile`: es para Learner Lab («En cuanto la receta, es para un learner lab», Samu, 2026-12-08), donde `ecsInstanceRole` no se puede crear.
- **`crea: sí` en un valor de tipo `carpeta`:** puede no existir; nubeiro la crea al empezar la ejecución (no en seco ni al comprobar) y `limpiar` no la toca, porque lo de dentro es tuyo. Explícito y no deducido del primer paso a mano: `web-estatica` sube una carpeta que tiene que existir.
- **`sugiere:` en un paso a mano:** una orden que se enseña en su línea, con `$`, para copiarla. No se lanza. El .zip se queda a mano, como pidió Samu: su nombre y su forma por dentro no se saben.
- **El grupo de registros se crea antes del trabajo.** Batch lo crea solo al primer trabajo; creándolo la receta, `limpiar` lo borra, y si ya estaba de otra práctica se reutiliza y se queda.
- Fuera: una receta de serie para la U02-T04; crear `ecsInstanceRole` en una cuenta que deje crear roles; descomprimir el .zip desde nubeiro; una segunda vuelta de la IA que audite la receta contra el enunciado.

## Tareas

- [x] T1 · La IA ve qué hace cada pieza — `TestALaIALeLlegaQueHaceCadaPieza` (la petición lleva «sobre Fargate», `vcpu (eleccion: 0.25, 0.5, 1 · defecto 0.25)` y la regla) y `TestPreguntaUsaElMotorElegido` (el resumen del catálogo lleva la descripción).
- [x] T2 · Carpeta que la receta pide llenar — `TestUnaCarpetaQueSeCreaNoBloqueaYElPasoAManoSugiereLaOrden` (la carpeta está al llegar al paso, la orden sale en su línea, limpiar no la toca), `TestLaOrdenSugeridaEnJSON`, `TestLaOrdenSugeridaEnSecoAlLeerYEnElGuion` (en seco no se crea), `TestElValidadorConoceCreaYSugiere`, `TestUnaCarpetaConCreaPuedeNoExistirTodavia` y la parada en pantalla; sin `crea` sigue rechazándose (`TestUnaCarpetaSeLeeConElHomeYTieneQueExistir`).
- [x] T3 · Batch sobre EC2 y grupo de registros — las tres piezas pasan `go test ./catalogo` (validador y AWS CLI instalado) y un ensayo con `tests/aws-falso/aws`, que ahora sabe de Batch, ECR y Logs: entorno EC2 (`minvCpus` 0, `LabInstanceProfile`), cola, definición sin orden y con ella, trabajo; `encargo limpiar` lanza `delete-log-group`. Sin correr en una cuenta real.
- [ ] T4 · Aceptación — generación de verdad desde el enunciado guardado, en seco y ensayo con el `aws` falso. Blocked by: T1, T2, T3.
- [ ] T5 · La receta generada corre y se limpia en un Learner Lab — espera: Samu, con una sesión de lab.

## Registro

- 2026-12-08 · Petición: Samu pega el enunciado de la U02-T04 y la vista 003 de la receta que escribió la IA: «parece que la ia lo interpreto mas o menos bien, hasta me hizo el esquema. Pero luego cuando pasamos a las variantes, me pone: carpeta del proyecto: no hay ninguna carpeta «/home/samuh/empresa-samuel-l-batch». Y no deja continuar. Y por otro lado, todo lo que haga, despues de sacar las fotos para el pdf, tendria que borrarlo. Hay alguna opcion rapida ??»
- 2026-12-08 · Corrección a la propuesta de arreglar solo esa receta: «No, me gustaria que si pego en la practica algo asi, que me lo pueda resolver la app. Lo de los ficheros, es porq hay un zip para bajar con la tarea, igual estaria bien que me dijera donde copiar los archivos y listo ( ponerme el comando para que sea mas rapido incluso ). Necesito que esto vaya fino. En cuanto la receta, es para un learner lab, pero como no la iba hacer que estaba de pruebas tenia el emulador de contextto.»
- Visto en el ensayo y no tocado (ya pasaba con la de Fargate): lanzando piezas sueltas dentro de un encargo, `batch-cola` no encuentra el entorno recién creado («el encargo abierto no lo trae») y hay que darle el ARN. Dentro de una receta no afecta: va por `con`.
- El enunciado entero está en `~/.config/nubeiro/aws/borradores/trabajo-lotes/enunciado.txt`, junto a la receta que salió mal (pasos «ec2» sobre piezas de Fargate).
