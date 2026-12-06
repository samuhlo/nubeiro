# Menú por servicios, fichas didácticas y calculadora

Estado: cerrado · Rama: interfaz-y-aws-cli · Tests: `scripts/check.sh`
Autorización: construir el plan entero, T1 a T8 («Creo que todo lo que dices va por buen camino. Dale», 2026-12-06). Tags, release y fusión a `main` siguen esperando a que Samu los pida.
Objetivo: que la pantalla de nubeiro se entienda sin tener fresco qué es cada cosa: organizada por servicio de AWS, con una ficha que explica lo señalado (qué es, qué crea, su esquema) y con los costes como herramienta propia.
Siguiente: nada de este trabajo. Publicado en la 0.1.0-alpha.2.

## Pedidos

1. «No hay ni una referencia a que servicio de AWS usan, como EC2, Fargate, S3, VPC» → listas de recetas y acciones, ficha, explorador y `nubeiro recetas|piezas` → cada receta y cada acción enseña sus servicios (`VPC · EC2`); probar: en la lista de recetas, «red pública y privada» dice `VPC · EC2`.
2. «Igual habría que poner las acciones por servicio de AWS que usan» → vista 011 y `nubeiro piezas` → el primer nivel de Acciones son servicios (VPC, EC2, S3, ECS · Fargate…), no tipos de recurso; probar: «arrancar la máquina» está en EC2 y «crear una subred» en VPC.
3. «Las descripciones en acciones de lo que hay en cada grupo se cortan y no se ven. Debería ser más resumido, o tener otra forma de verlas» → vista 011 a 80 columnas → ninguna fila lleva un texto cortado con `…`; lo que hay en un grupo se lee entero en la ficha de la derecha; probar: a 80×24 no sale `…` en la lista de servicios.
4. «las recetas podríamos poner dos vistas, una agrupadas por módulo, y otra como está» → vista 002 y `nubeiro recetas` → una tecla cambia entre «por tema» (la de ahora) y «por módulo» (MP5160… AWS Academy, sin módulo); la elegida vale toda la sesión y la de partida se fija en preferencias (`recetas_por`); probar: por módulo, «servidor web» sale bajo MP5161.
5. «no hay ninguna explicación digamos de qué hace con sus esquemas de cada receta para entenderla» → ficha de la receta, `receta leer` (008) y el informe → cada receta de serie tiene su esquema dibujado y su explicación a la vista sin pulsar nada; probar: al señalar «red pública y privada» se ve el dibujo de la VPC con sus dos subredes.
6. «Quiero que en general todo sea algo más didáctico (porque no siempre voy a tener fresco lo que hice, o qué es cada cosa)» → todas las listas → lo señalado siempre tiene al lado qué es y para qué sirve (servicio, tipo de recurso, acción, receta, ejecución); probar: ninguna pieza de serie sin `describe`, ningún servicio ni tipo de recurso sin `que_es`, y una ejecución enseña qué receta fue, con qué valores cambiados y qué creó.
7. «La receta de los precios no debería ser una receta, debería ser una opción de nubeiro propia, una calculadora de gastos» → menú, vista nueva, `nubeiro coste`, catálogo → «Calculadora» es una entrada del menú; «coste de s3» no sale en Recetas ni deja ejecuciones; probar: las cifras del ejercicio de MP5162 salen iguales desde la calculadora.
8. «Necesito un menú muchísimo más funcional y bien presentado, que me sea mucho más fácil de usar y que sea profesional» → inicio y marco común → una sola forma de pantalla en todas las vistas (lista a la izquierda, ficha a la derecha); probar: Samu aprueba las maquetas antes de construir y las compara con lo construido al cerrar.

Lo que comparte código y no se pidió, y tiene que seguir igual: el modo plano (`nubeiro receta|pieza|piezas|recetas`, sus códigos y su `--json`), las acciones del explorador (`a` sobre un recurso), la ventana y el recorte de la alpha.2, y `nubeiro receta coste-s3`, que es de la versión publicada.

## Forma

Tres maquetas a 80 columnas. Son la propuesta que hay que aprobar o corregir antes de T2.

Inicio: el menú a la izquierda y, a la derecha, la ficha de lo señalado con datos de verdad.

```
  nubeiro                        academy · us-east-1 · 4712…8830 · 3 h 12 min

  montar                    │  RECETAS
  ▸ Recetas          14     │  una práctica entera: eliges la receta, cambias
    Acciones         88     │  lo que pide el enunciado y nubeiro la monta.
    Calculadora      s3     │
  revisar                   │  por módulo    MP5160 1 · MP5161 3 · MP5162 3
    Explorar                │                MP5163 2 · MP5164 3 · Academy 2
    Comprobar               │  por servicio  VPC 4 · EC2 6 · S3 5 · ECS 1 · …
    Ejecuciones   1 a medias│
  ajustes                   │  lo último     red pública y privada · ayer 12:49
    Contexto                │                servidor web · ayer 11:01
    Sistema        listo    │

  j/k mover · enter abrir · tab vistas · ? ayuda · q salir      nubeiro 0.1.0
```

Acciones: servicios a la izquierda, sin textos cortados; a la derecha, qué es el servicio y sus acciones enteras.

```
  // 011  ACCIONES · por servicio

    red                     │  VPC · tu red privada dentro de aws
  ▸ VPC              22     │  subredes, tablas de rutas, puertas a internet
    ELB               3     │  y reglas de quién entra y quién sale.
    cómputo                 │
    EC2              19     │  crear                    sobre lo que hay
    Auto Scaling      4     │  una vpc                  activar nombres dns
    contenedores            │  una subred               conectar dos vpc
    ECS · Fargate     6     │  un internet gateway      asociar una tabla
    ECR               2     │  un nat gateway           añadir ruta a internet
    Batch             5     │  una tabla de rutas       abrir un puerto a mi ip
    almacenamiento          │  un grupo de seguridad    …  12 más
    S3               11     │

  enter abrir · f buscar en todas · esc inicio
```

Receta: la lista corta a la izquierda; a la derecha, la ficha con explicación, esquema, servicios y lo que crea.

```
  // 002  RECETAS · por tema                                  m por módulo

    redes                   │  RED PÚBLICA Y PRIVADA        VPC · EC2
  ▸ red pública y privada   │  MP5163 · laboratorio VPC en 9 pasos
    peering entre dos vpc   │
    cómputo                 │  una vpc con una subred que sale a internet
    servidor web            │  y otra que no, y una máquina en cada una.
    web balanceada          │
    windows con rdp         │   internet ── igw ──┐      vpc 10.0.0.0/16
    contenedores y lotes    │              ┌──────┴───────┬──────────────┐
    contenedor en fargate   │              │ pública      │ privada      │
    trabajos por lotes      │              │ ec2 · web    │ ec2          │
    …                       │              └──────────────┴──────────────┘
                            │  crea 9 cosas · unos 2 min · 3 variantes

  enter abrir · l leer · e editar · m agrupar · f buscar · esc inicio
```

## Decisiones

- **Una ficha al lado de cada lista** (lista a la izquierda, ficha a la derecha) es la respuesta única a «se cortan», «no hay explicación» y «más didáctico». En menos de unas 76 columnas la ficha pasa debajo de la lista. Razón: los textos largos dejan de competir con la lista por el ancho, y explicar no pide pulsar nada.
- **Los servicios son los de la consola de AWS, no los de la CLI**: VPC va aparte de EC2 aunque sus órdenes sean `aws ec2 …`. Razón: es como Samu los nombra y como salen en los enunciados.
- **El servicio se declara en el catálogo**, no se adivina: lista ordenada de servicios con su `que_es` en `proveedor.yaml`; cada servicio lista sus tipos de recurso; una pieza con `sobre` hereda el de su tipo salvo que diga otro; las 25 piezas sin `sobre` y las 14 recetas lo escriben. Razón: de la orden no se puede sacar (`aws ec2` es VPC y es EC2), y el motor sigue sin saber nada de AWS. El `[EC2]` de la columna de origen del explorador no cambia: dice quién contestó.
- **El esquema es texto dibujado a mano en la receta** (`esquema:`, hasta 72 columnas), no generado. Razón: un dibujo generado desde los pasos no explica la arquitectura; catorce dibujos se mantienen.
- **Lo didáctico falta en el catálogo, no solo en la pantalla**: hoy ninguna de las 88 piezas tiene `describe` y 61 no tienen `resumen`. `nubeiro receta comprobar` avisará de una pieza sin `describe`, una receta sin `esquema` y un servicio o tipo sin `que_es`.
- **La calculadora es una cosa propia**: entrada «Calculadora» en «montar», vista 014 y orden `nubeiro coste [nombre]`. No deja ejecuciones; el informe se guarda aparte (`~/.local/state/nubeiro/calculos/`) si se pide. `nubeiro receta coste-s3` sigue funcionando en la 0.1.0-alpha.2 con un aviso de cuál es la orden nueva, y se quita en la siguiente. Razón: es de la versión publicada. En el catálogo un cálculo sigue siendo un archivo de receta cuyos pasos son todos `calcula`, en `recetas/`: lo que lo lleva a la calculadora es eso, no una carpeta `calculos/` (ver Registro).
- **Recetas agrupadas de tres maneras**, con `m`: por tema, por módulo y por servicio. Se pidieron dos; la tercera sale sola una vez declarados los servicios. Si no se quiere, se quita.
- **El inicio conserva logo y lema cuando hay alto** (30 filas o más); en 24 filas va la cabecera compacta de la maqueta.
- Fuera de alcance: cambiar el motor, las recetas en sí o el formato de `--json`; tocar la instalación.

## Tareas

- [x] T1 · Servicios en el catálogo — 15 servicios con su «qué es» en `proveedor.yaml`; `nubeiro recetas` dice `VPC · EC2` en «red pública y privada» y `nubeiro piezas` va por servicio («lanzar una máquina» en EC2 aunque sea `sobre subred`); catálogo de serie sin errores ni avisos; `check.sh`.
- [x] T2 · Ficha y Acciones por servicio — a 80×24 con la cuenta real: 15 servicios por apartado sin un `…` en la lista, la ficha dice qué es VPC y sus acciones; «lanzar una máquina» sale en EC2; a 44 columnas la ficha va debajo; pruebas de `pantalla`.
- [x] T3 · Recetas con ficha y agrupación — la ficha dice servicios, práctica, qué monta, pasos y variantes; `m` recorre tema, módulo y servicio con el cursor en la misma receta («servidor web» bajo MP5161); `nubeiro recetas --por modulo`; pruebas de `pantalla`, `hogar` y `cmd`.
- [x] T4 · Esquemas — 13 dibujos de hasta 44 columnas (todas las recetas que montan algo); a 80×24 la ficha de «red pública y privada» enseña la VPC con sus dos subredes; salen en `receta leer` y en `informe.md`; `receta comprobar` avisa de la que no lo tiene.
- [x] T5 · Textos del catálogo — `describe` en las 88 piezas y `que_es` en los 34 tipos de recurso, contrastados con las órdenes de cada pieza; catálogo de serie sin avisos; Explorar va por servicio y la ficha del tipo dice qué es, cuáles hay enteros y qué se puede hacer (visto a 80×24 con la cuenta real).
- [x] T6 · Calculadora — entrada «Calculadora» (`p`) y vista 014; `nubeiro coste s3 --variante ud2-costes --si` da 1.039,36 $ y 985,60 $; «coste de s3» ya no sale en Recetas ni en `nubeiro recetas`, y no queda ninguna ejecución; `nubeiro receta coste-s3` sigue valiendo con aviso.
- [x] T7 · Inicio y «qué hice» — a 80×24 el inicio es menú más ficha con «lo último» delante, y con 30 filas o más lleva el logo; en Ejecuciones la ficha de la 0033 dice variante, `cambiaste privada=no…` y cada paso con su id; pruebas de `pantalla` y `cmd`.
- [x] T8 · Cierre — `terminal.md`, glosario (servicio, ficha, esquema, módulo, calculadora), guía, README con la portada nueva y notas de la 0.1.0-alpha.2; vistas a 80×24 y a 120×40 contra las maquetas; `scripts/check.sh` y sondas del modo plano (`--json`, `ejecuciones` tras calcular, `recetas --por`).

Commits: T1 `67627a5` · T2 `a898915` · T3 `8d05e4f` · T4 `577b16f` · T5 `a78c4cf` · T6 `9d569c3` · T7 `72ee8c1` · T8, el que cierra este documento.

## Registro

- Petición (2026-12-06), tras ver la primera vuelta del menú: «Sigue sin gustarme nada el menu, aunq esta mejor. No hay ni una referencia a que servicio de AWS usan, como EC2, Fargate, S3, VPC ... Deberian estar mejor organizado. Lo veo muy muy poco intuitivo para su uso. Igual abria que poner las acciones por servicio de AWS que usan. Las descripciones en acciones de lo que hay en cada grupo se cortan y no se ven. Deberia ser mas resumido, o tener otra forma de verlas. Luego por ejemplo, tambien las recetas podriamso poner dos vistas, una agrupadas por modulo, y otra como esta. Ademas, no hay ninguna explicacion digamos de que hace con sus esquemas de cada receta para entenderla. Quiero que en general todo, sea algo mas didactico ( porque no siempre voy tener fresco lo que hice, o que es cada cosa ). La receta de los precios, no deberia ser una receta, deberia ser una opcion de nubeiro propia, una calculadora de gastos... Necesito un menu muchisimo mas funcional y bien presentado, que me sea mucho mas facil de usar y que sea profesional. Hazme un plan para incorporar todas estas mejoras». Visto bueno al plan: «Creo que todo lo que dices va por buen camino. Dale».
- Resultado: los ocho pedidos hechos. Comprobación final: `scripts/check.sh` en verde y las ocho vistas recorridas a mano a 80×24 con una cuenta real.
- Decisión cambiada en T6: los cálculos se quedan en `recetas/` en vez de ir a `catalogo/aws/calculos/`. Variantes, copia propia al editar, validación y motor cuelgan de la lista de recetas; para quien usa nubeiro el cálculo ya no es una receta en ningún sitio, solo lo es su archivo.
- Decisión cambiada en T4: en la ficha el esquema va delante de la explicación, porque en 24 filas es lo que no debe cortarse.
- Queda pendiente, fuera de este trabajo: que Samu repase los textos del catálogo (88 descripciones, 34 «qué es», 13 esquemas), que no se han contrastado con él; el detalle de un recurso en Explorar sigue sin ficha ni ventana; `nubeiro ver` en modo plano sigue por grupo y no por servicio; la instalación de AWS CLI en macOS sigue sin ejecutarse en un Mac.
- 2026-12-06 · Samu: «Ahora si que si. Fusiona a main y saca nueva version.» PR #7 integrada en `main` (`0f5aa63`) con sus seis comprobaciones en verde; antes hubo que arreglar una prueba que en macOS no encontraba `mkdir` (`0895e95`). Publicada la `0.1.0-alpha.2`: https://github.com/samuhlo/nubeiro/releases/tag/v0.1.0-alpha.2. Comprobado con lo publicado: su `install.sh` instala la `0.1.0-alpha.2` y AWS CLI 2.43.3 en un hogar vacío sin `aws`, `doctor` sale limpio, y la procedencia del binario verifica con `gh attestation verify`. El despliegue de Pages falló tres veces seguidas con «Deployment failed, try again later» y pasó al cuarto intento, minutos después, sin cambiar nada; para reintentar hubo que borrar antes el artefacto `github-pages` de la misma ejecución, que si no choca por nombre.
