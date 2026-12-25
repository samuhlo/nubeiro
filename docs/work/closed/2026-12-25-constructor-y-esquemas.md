# nubeiro · construir recetas y esquemas que se dibujan solos

Estado: cerrado · Rama: feat/esquemas-automaticos (sin integrar) · Tests: `scripts/check.sh`, `scripts/paridad.sh` y `tests/aws-falso`
Autorización: construir las dos partes, seguidas («Sí, las dos partes seguidas», 2026-12-25). Integrar, etiquetar y publicar, solo cuando Samu lo pida. El lab lo monta Samu cuando toque T10.
Objetivo: montar una receta en pantalla, pieza a pieza y conectando lo que se crea, viendo crecer su esquema; y que todas las recetas enseñen un esquema sacado de sus pasos.
Siguiente: nada de este trabajo. Subir la rama, integrar y publicar, cuando Samu lo pida.

## Pedidos

- P1 · «Modo construir o creacion de recetas : Poder ir seleccionando manualmente paso a paso lo que quiero ir construyendo entre las opciones de amazon, seleccionando sus propiedades / caracteristicas y ir formando una receta» → vista 016 (receta nueva), Recetas, borradores, 003–006 y modo plano → un montaje de red con dos máquinas hecho solo con teclas se comprueba sin errores, se lanza y se limpia con `tests/aws-falso`.
- P2 · «Asi puedo ir conectando las cosas que vaya creando» → cada valor que pide un recurso → se elige entre lo del montaje, uno nuevo o uno de la cuenta, sin escribir ids; quitar algo dice qué depende de ello.
- P3 · «Algo que pinte los esquemas en la terminal de forma consistente y buena» → ficha de Recetas (002), valores (003), leer (008 y `receta leer`), informe → las recetas de serie salen de sus pasos, sin perder una línea ni cortar un texto, a 44, 76 y 120 columnas.
- P4 · «segun vaya metiendo cosas y conectandolas, podria irme haciendo el esquema e ir viendo que conecta con que, que esta dentro de que» → la vista del constructor → tras cada tecla que cambia el montaje, el esquema lo enseña con lo señalado marcado.
- P5 · «me gustaria que estuviera mas integrado» → todo dentro de la terminal; sin navegador.

Sondas de lo que ya funciona: las recetas de serie lanzan las mismas órdenes que antes; una receta tuya con su `esquema` a mano se sigue leyendo; crear con ia y a mano sigue igual.

## Decisiones

- **Pieza a pieza, y ofrece lo que falta** (Samu, 2026-12-25). Avisa y lo añade solo si se acepta. Fuera: bloques ya hechos.
- **Conectar con lo que ya hay en la cuenta, en la primera entrega** (Samu, 2026-12-25).
- **Los esquemas de serie, todos automáticos** (Samu, 2026-12-25). Sustituye a «El esquema es texto dibujado a mano en la receta» (2026-12-06).
- **Un `esquema` a mano vale cuando los pasos no bastan:** si alguno lanza una orden suelta que no dice qué monta. Las recetas ya escritas no se rompen.
- **Un montaje se guarda como receta normal, en borrador.** El motor, seguir, limpiar y el guion no cambian ni saben que se hizo en pantalla. Probado en el prototipo.
- **Cómo se dibuja cada cosa es un dato del catálogo.** El motor sigue sin saber nada de AWS.
- **Dibujante propio, sin dependencias.** Lo que no quepa como línea se dice debajo con palabras; nunca se pierde.
- Fuera: navegador, ratón, y dibujar lo que hay en la cuenta.

Investigación: [constructor y esquemas](../../research/2026-12-25-constructor-y-esquemas.md). Prototipo: rama local `prototipo/constructor-y-esquemas`.

## Tareas

### A · Esquemas

- [x] T1 · Dibujante — `tests/cajas.test.ts`: 120 montajes al azar a 44, 76 y 120 columnas, siguiendo cada flecha en el texto; nada se pierde ni se sale
- [x] T2 · De los pasos al esquema — `tests/esquema.test.ts`: las recetas de serie, con cada variante y con todo activado, completas a 44, 76 y 120 columnas; `catalogo.test.ts` exige que cada pieza y orden suelta diga qué dibuja
- [x] T3 · Esquemas en su sitio — `tests/esquema.test.ts`, vistas 002, 003 y 017 miradas en tmux y 336 pruebas de paridad de listas, lectura y recetas propias; las órdenes de los 216 archivos del catálogo, iguales que en la 0.1.1-alpha.1
- [x] T4 · Cierre de los esquemas — paridad entera con Go, 1246 pruebas sin fallos (`ee800a2`, con el catálogo de la 0.1.1-alpha.1), formato, ADR 0011 y revisión: las erratas de `dibuja` se dicen y no dejan sin esquemas

### B · Constructor

- [x] T5 · Montaje — `tests/montaje.test.ts`: una red con dos máquinas sin escribir ids, las 106 piezas que caben en una receta conectadas con todo lo que piden, y 60 montajes al azar que se vuelven a abrir igual
- [x] T6 · Construir en pantalla — `tests/construir.test.ts`: una vpc, su subred, una máquina, su grupo y su regla solo con teclas; se guarda, se comprueba sin avisos, se lanza (5 de 5) y se limpia con el aws falso; vista a 56, 80 y 120 columnas en tmux
- [x] T7 · Lo que falta — `tests/montaje.test.ts` y `tests/construir.test.ts`: de una máquina en una subred sin salida a una red completa solo con `o`; nada que avisar en lo que ya viene hecho; 26 avisos del catálogo que apuntan a piezas que existen
- [x] T8 · Lo de la cuenta — `tests/construir.test.ts`: una subred en una vpc que ya existía, lanzada sin escribir ids y limpiada sin tocar la vpc; con `c`, en los valores de una acción; huecos libres entre las subredes que ya hay
- [x] T9 · Cierre del constructor — `check.sh` e `installer-e2e.sh`; el ejecutable compilado, de «receta nueva» a hecha en tmux; tres recetas construidas en el emulador; guía, README, glosario y ADR 0011. La skill no cambia: no hay órdenes nuevas
- [x] T10 · Prueba real — Learner Lab, 2026-12-25: una red pública y privada con nat y dos máquinas, construida y lanzada solo con teclas (18 de 18, la web responde y llega a la privada); un balanceador con auto scaling (19 de 19, responde); y una máquina en la vpc de la cuenta. Todo limpiado, inventario idéntico

## Registro

- Petición (2026-12-25): «tengo dos feats que me parecerian una subida de nivel a la app y necesito que investigues como hacerlas bien, y que queden perfectamente integradas : - Modo construir o creacion de recetas : Poder ir seleccionando manualmente paso a paso lo que quiero ir construyendo entre las opciones de amazon, seleccionando sus propiedades / caracteristicas y ir formando una receta digamos. Asi podre hacer cosas mas especificas manualmente todo junto en vez de crear primero una VPC, luego, grupo de seguridad, luego la ec2, luego conexionnes ... Asi puedo ir conectando las cosas que vaya creando. - Esquemas : Algo que pinte los esquemas en la terminal de forma consistente y buena. Esto junto con lo anterior podria estar genial, porque segun vaya metiendo cosas y conectandolas, podria irme haciendo el esquema e ir viendo que conecta con que, que esta dentro de que ... Si es muy complciado dentro de la terminal, siempre podria abrir una pestaña de navegador e ir pintando ahi en vivo, pero me gustaria que estuviera mas integrado.»
- Resultado: todas las recetas dibujan su esquema desde sus pasos, y una receta se construye en pantalla conectando piezas. Lo que manda, en el ADR 0011; la vista, en `docs/design/terminal.md` (017 y 018).
- Comprobación final: `scripts/check.sh` (80 pruebas, 655 órdenes contra AWS CLI), `installer-e2e.sh`, paridad entera (1246, `ee800a2`; después no cambia nada de lo que compara) y las pasadas de T10.
- Lo que solo se vio fuera de las pruebas: en el emulador, el balanceador se creaba antes que la salida de sus subredes (`26392b1`); en el lab, no se limpiaba a la primera porque AWS lo da por borrado antes de quitar sus tarjetas de red (`c0ce41b`), y se afirmaba que una vpc de la cuenta no sale a internet.
- Para las notas de la versión: una receta o pieza de serie copiada con `editar` lleva claves que la 0.1.1-alpha.1 no conoce; tras `nubeiro volver`, esa copia sale como rota hasta actualizar otra vez.
- Queda fuera, visto y sin tocar: nubeiro reutiliza por nombre, así que dos recetas construidas con los nombres de serie no pueden estar montadas a la vez en vpc distintas: la segunda coge el internet gateway de la primera y falla sin dañarlo.
- Commits: T1 `05ef3bf` y `e51e6fe` · T2 `8afe32a` · T3 `af63082` · T4 `62b9f23` · T5 `e214784` y `26392b1` · T6 `a457a2b` · T7 `c6e30a1` · T8 `99ac460` · T9 `ee800a2` · T10 `c0ce41b` y el siguiente.
