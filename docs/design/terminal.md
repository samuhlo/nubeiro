# nubeiro · diseño de la terminal

Cómo se ve y se maneja nubeiro. Sigue a n_ein 0.9 tal como está instalado (mirado con `nein -once -view …`).

## Reglas heredadas de n_ein

- **Idioma y tono.** Español, minúsculas, frases cortas.
- **Cuatro colores**, los de `brand.json` de n_ein, y ninguno más:

  | Nombre | Hex | Uso |
  |---|---|---|
  | carbon | `#0B0B0B` | fondo |
  | concrete | `#FAF3F0` | texto |
  | structure | `#737373` | origen `[…]`, ayudas del pie, pasos pendientes, órdenes mostradas |
  | yellow | `#FFCA40` | cursor `▸`, marcas `//`, logo, y lo que pide atención (fallos, cuenta real) |

  No hay verde ni rojo. Un fallo se distingue por `✗` y por el amarillo.
- **Cabecera de vista:** `  nubeiro   <vista>   <contexto>` y debajo `  // 00N  TÍTULO`.
- **Filas de tres columnas:** `clave   valor   [origen]`. El origen dice de dónde sale el dato: `[perfil]`, `[receta]`, `[variante]`, `[patrón]`, `[detectado]`, `[tú]`, o el servicio que lo dio (`[STS]`, `[EC2]`).
- **Pie con las teclas**, separadas por ` · `. Las de n_ein: `tab` vistas, `j/k` mover, `g/G` extremos, `f` buscar, `enter` abrir, `q` salir. Si no caben en la terminal, siguen en la línea de debajo.
- **Estados sin dramatismo:** `ninguno`, `desconocido`, `no disponible`. Lo que nubeiro no sabe, lo dice.
- **Errores en modo plano:** `[ERR] :: CODIGO :: reason: …`.
- **Sin TTY** pinta una vez y sale (`-once`).

## Estructura

El programa tiene nueve vistas de arriba, en tres secciones, y el inicio las enseña en ese orden, que es también el de `tab`:

| Sección | Vista | Para qué | Atajo |
|---|---|---|---|
| montar | recetas | una práctica entera, paso a paso | `r` |
| montar | acciones | una sola operación, sin receta | `a` |
| montar | calculadora | cuánto cuesta, antes de montar | `p` |
| revisar | explorar | lo que hay en la cuenta, y cambiarlo | `x` |
| revisar | comprobar | una receta contra lo que hay | `b` |
| revisar | ejecuciones | lo hecho: ver, seguir y limpiar | `e` |
| ajustes | contexto | la cuenta y la región de trabajo | `c` |
| ajustes | opciones | tu perfil y tus preferencias, sin abrir archivos | `o` |
| ajustes | sistema | aws cli, versión, actualizar y volver | `s` |

Reglas de todas las vistas:

- **Pestañas.** Una vista de arriba lleva, debajo de la cabecera, las nueve vistas con la actual en claro: `recetas · acciones · calculadora · explorar · comprobar · ejecuciones · contexto · opciones · sistema`; si no caben con el punto, van separadas por un espacio, y si así tampoco caben en la terminal (80 columnas), se ven la actual y las vecinas que quepan, con `…` por donde sigue. `tab` pasa a la siguiente y `shift+tab` a la anterior. Dentro de una vista (los valores de una receta, una ejecución en marcha, un recurso) no hay pestañas y `tab` no hace nada: no se pierde lo que se está haciendo.
- **`esc` vuelve.** Dentro de una vista, a la anterior; en una vista de arriba, al inicio; en el inicio, sale.
- **Las flechas van y vuelven.** `←` hace lo que `esc` donde `esc` vuelve, y `→` lo que `enter` donde `enter` abre lo señalado; en los valores de una receta, `→` pasa a lo que va a hacer, como `x`. Ninguna hace nada con consecuencias: `→` no usa un contexto, no crea ni confirma, y `←` no sale de nubeiro (en el inicio y en una ejecución terminada no hace nada). Escribiendo en un campo, tampoco. Los pies siguen diciendo `enter` y `esc`.
- **`?` es la ayuda** en el inicio y en las vistas de arriba (013). Dentro de una receta sigue siendo «explica».
- **Las listas largas van en ventana.** Se ve lo que cabe en la terminal, con el cursor siempre a la vista, y lo que queda fuera se dice: `↑ 12 más`, `↓ 30 más`. Vale para recetas, acciones, tipos y recursos del explorador y ejecuciones.
- **Lista y ficha.** Las listas llevan a la derecha la ficha de lo señalado: qué es, sin pulsar nada. La lista ocupa lo suyo y deja a la ficha al menos 34 columnas; en una terminal de menos de 70 columnas la ficha va debajo, corta.
- **Nada se sale del ancho.** La cabecera acorta el nombre del contexto si no cabe (`Permisos-Alum… · eu-south-2 · 9666…8967`); el resumen del explorador se corta para que quepa el servicio; lo demás se corta con `…`.
- **Pintando una vez** (`-once`, o sin terminal) no hay ventana ni recorte: sale todo, para leerlo o para un guion.

## Dos teclas que valen en todas partes

- **`v` · ver órdenes.** Enseña, debajo de la fila en la que estás, la orden exacta de `aws` que hay detrás, con los valores ya puestos. Otra vez `v` la esconde. `V` las enseña todas. Vale en una receta antes de ejecutar, durante, después, y en cualquier acción del explorador.
- **`?` · explica.** Enseña el texto `explica` de ese paso: qué es y por qué se hace.

Por defecto nubeiro no enseña ni una cosa ni la otra. Si prefieres verlas siempre, se fija en preferencias (`ver_ordenes: siempre`): las vistas empiezan con todas a la vista (`V` las esconde) y en modo plano es como poner `--ordenes`.

Dónde está cada una: 001 contexto (`v`, `V`: la orden de quién soy de cada uno; al pegar, las de escribir el perfil), 003 valores (`?`: el `explica` del valor), 004 lo que va a pasar (`v`, `V`, `?`), 005 ejecutando (`v`/`V`: lo lanzado de verdad; `?`: el porqué de cada paso), 006 hecho (`v`, `V`: lo lanzado por cada fila).

## La línea de contexto

Con un encargo abierto, la línea de contexto de todas las vistas termina en `· encargo a1`: lo que se lance desde cualquiera queda dentro. En ejecuciones (010), la ficha de cada una dice su encargo y `e` deja a la vista solo las del encargo abierto.

Va en la cabecera de todas las vistas. Dice dónde va a caer lo que hagas.

```
academy · us-east-1 · 4712…8830 · 3 h 12 min
```

Contexto, región, cuenta (cuatro primeras y cuatro últimas cifras) y tiempo de sesión que queda. Sin sesión: `sin conectar`. Un emulador en marcha enseña su cuenta, `0000…0000`; si no, `parado`. En un contexto marcado como real, toda la línea va en amarillo.

## 000 · inicio

El menú a la izquierda y, a la derecha, la ficha de la entrada señalada: qué es y lo que hay ahora mismo.

```
  nubeiro   inicio          academy · us-east-1 · 4712…8830 · 3 h 12 min

  montar                                   │  RECETAS
  ▸ r  Recetas       14 · 16 variantes     │  una práctica entera, paso a paso:
    a  Acciones      88 · 15 servicios     │  eliges la receta, cambias lo que
    p  Calculadora   s3                    │  pide el enunciado y nubeiro la
  revisar                                  │  monta. cada una dice qué servicios
    x  Explorar      us-east-1             │  usa y lleva su esquema.
    b  Comprobar     14 recetas            │
    e  Ejecuciones   1 a medias            │  lo último  red pública y privada ·
  ajustes                                  │             ayer 12:49
    c  Contexto      academy · conectado   │             servidor web · ayer 11:01
    o  Opciones      samuh · claude        │  módulos    AWS Academy 2 · MP5160 1
    s  Sistema       listo                 │             · MP5161 3 · MP5162 2 · …
                                           │  servicios  VPC 3 · ELB 1 · EC2 5 · …

  j/k mover · enter abrir · tab vistas · ? ayuda · q salir
  nubeiro 0.1.0 · el que lleva las nubes
```

- Cada entrada lleva su atajo delante, su nombre y cómo está ahora: cuántas recetas y variantes, cuántas acciones y en cuántos servicios, los cálculos que hay, la región que mira el explorador, las ejecuciones a medias, el contexto y su sesión, la identidad en uso con la ia elegida, y si el equipo está listo.
- La ficha sigue al cursor. Dice qué es esa parte de nubeiro y lo que hay ahora, sin llamar a la nube:

  | Entrada | Lo que dice su ficha |
  |---|---|
  | Recetas | las últimas recetas que ejecutaste y cuándo; cuántas hay por módulo y por servicio |
  | Acciones | las últimas acciones que lanzaste; cuántas hay por servicio |
  | Calculadora | los cálculos que hay y la fecha de sus tarifas |
  | Explorar | en qué contexto y región va a mirar |
  | Comprobar | cuántas recetas se pueden comprobar |
  | Ejecuciones | las que están a medias, con sus pasos hechos, y las tres últimas con su estado |
  | Contexto | el contexto actual, de qué clase es, su sesión y la cuenta |
  | Opciones | la identidad en uso con su sufijo y sus etiquetas, cómo se llama una vpc, y la ia con su modelo y su esfuerzo |
  | Sistema | si está AWS CLI y la versión de nubeiro |

- «Lo último» va delante en la ficha: es lo que ayuda a acordarse, y lo que no debe quedar fuera si la ficha no cabe.
- Con 30 filas o más, arriba van el logo, el lema y la línea de contexto centrados, como en n_ein; con menos, la cabecera de una línea de las demás vistas y el lema en el pie, para que quepan el menú y su ficha. Pintando una vez (`-once`) va siempre con logo.
- Si falta el programa de la nube, debajo de la línea de contexto sale en amarillo `falta aws cli · s para instalarlo`, y el estado de Sistema dice `falta aws cli`.
- Si hay una versión más nueva en el canal, debajo tiene su fila, como en n_ein: `▲ nueva versión 0.1.1 · u actualizar · n novedades`, con el aviso en amarillo y las teclas en gris. Al aparecer parpadea dos veces (1,2 s) y se queda; apagada deja su hueco y el menú no se mueve. Sale también si falta el programa de la nube: son dos avisos. `u` suelta la terminal y lanza `nubeiro actualizar`; `n`, `nubeiro novedades`, las notas de lo publicado después de tu versión; sin versión nueva esas dos teclas no hacen nada. El estado de Sistema dice `hay 0.1.1` si no falta nada. El inicio pregunta por la versión aparte y solo si lo que sabía tiene más de seis horas: nunca espera a la red, y sin red no dice nada.
- Mientras mira la sesión, la línea de contexto dice `mirando el contexto…`. La pantalla no llama a la nube al pintar: la sesión se mira al cargar cada vista y al conectar.
- El logo usa la gramática de medios bloques del de n_ein; la `n`, la `e` y la `i` son las suyas. Es el nombre en claro con un único amarillo, el punto de la `i`. Lo dibuja `src/logo.ts`, que es también lo que usa el instalador; las propuestas entre las que se eligió, con su fuente, están en `docs/design/marca/`, y una prueba obliga a que dibuje lo mismo que la propuesta, fotograma a fotograma. El lema es una propuesta.
- **La apertura.** La primera vez que se entra al inicio en una sesión, el logo se abre: una nube gris cruza de lado a lado y llueve el nombre, y la última gota, la amarilla, cae sola en la `i`. Dura 2,4 s y no se repite: al volver al inicio el logo está quieto. Mientras dura, el menú ya está y se puede usar; el lema, la línea de contexto y los avisos dejan su hueco y entran cuando el logo se asienta, y el aviso de versión nueva empieza entonces su parpadeo. Es la única animación de la pantalla, con ese parpadeo. Pintando una vez, sin terminal, con `NO_COLOR` o con `TERM=dumb` no hay apertura: sale el logo quieto.
- El logo ocupa seis filas: las dos de arriba son por donde pasa la nube y quietas van vacías.
- Una versión construida en casa sale con su commit: `0.1.1-alpha.1+local.abc1234`.

## 001 · contexto

```
  nubeiro   contexto        academy · us-east-1 · 4712…8830 · 3 h 12 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 001  CONTEXTO

  fijos
    instituto     sso · eu-north-1              sesión caducada          [~/.aws]
    personal      perfil · eu-west-1 · real     sin usar                 [~/.aws]
    emulador      emulador · us-east-1          parado                   [~/.aws]
  temporales
  ▸ academy       learner lab · us-east-1       conectado · 3 h 12 min   [~/.aws]

  enter usar · p pegar credenciales · d quitar · n nuevo · v ver órdenes · esc inicio · q salir
```

### Fijos y temporales

- Los contextos salen en dos grupos: los **fijos** (un perfil propio, uno de sso, el emulador) y, debajo, los **temporales**, los de usar y tirar: un Learner Lab. Qué es cada uno lo dice su clase en `proveedor.yaml`; `nubeiro contexto <nombre> --temporal sí|no` lo cambia en uno.
- Con el cursor en uno temporal, el pie ofrece `d quitar` en lugar de `s iniciar sso`. La primera `d` pregunta (`d otra vez para quitar «academy»: se borra su perfil, con sus credenciales`); la segunda, sin otra tecla por medio, lo quita: borra su perfil de AWS CLI y lo olvida. En la cuenta no borra nada; si queda alguna ejecución suya sin limpiar, el aviso lo dice.
- `d` en uno fijo contesta `«instituto» es fijo y no se quita`, con la orden que lo pasaría a temporal; en el emulador, que se para con `x`.
- `nubeiro contexto` lista igual, con los rótulos `fijos` y `temporales`, y `nubeiro contexto quitar <nombre>` hace lo que la tecla.

### El emulador

El emulador sale siempre en la lista, aunque no se haya arrancado nunca: entonces dice `sin arrancar · en macmini` y su origen es `[catálogo]`. Después es un contexto más y dice `en marcha` o `parado`. Con el cursor en él, el pie cambia:

```
    emulador      emulador · us-east-1          parado                   [~/.aws]

  enter usar · a arrancar · x parar · n nuevo · v ver órdenes · esc inicio · q salir
```

- `a` lo arranca y `x` lo para, en el Mac mini del homelab: no hay otro sitio. Al pulsar `a` la vista dice `arrancando… la primera vez construye la imagen y tarda un minuto` y va sumando cada paso en cuanto termina (`✓ imagen`, `✓ emulador`, `✓ túnel`…), con lo que está haciendo en ese momento debajo (`· salud   esperando a que conteste`). Son las mismas filas que `nubeiro emulador arrancar`, con `v` para ver las órdenes (las claves, ocultas).
- No se conecta: `p` y `s` en él contestan `«emulador» no se conecta: a lo arranca y x lo para`. `a` y `x` en una cuenta contestan que es una cuenta, no un emulador.
- Arrancarlo no lo elige: se trabaja en él con `enter`, como en cualquier otro.

### Pegar las credenciales del lab

```
  // 001  CONTEXTO · academy · pegar credenciales

  pega el bloque de «AWS Details › AWS CLI › Show» y pulsa enter dos veces

  │ [default]
  │ aws_access_key_id=ASIA············
  │ aws_secret_access_key=············
  │ aws_session_token=············

  ✓ credenciales      guardadas en el perfil «academy»     [~/.aws/credentials]
  ✓ identidad         voclabs/user3141592                  [STS]
  ✓ cuenta            4712 0000 8830                       [STS]
  ✓ región            us-east-1                            [perfil]
  ✓ LabRole           existe                               [IAM]
  ✓ vockey            existe                               [EC2]
  · caduca            en unas 4 h, contadas desde ahora

  enter seguir · r pegar otra vez · v ver órdenes · q salir
```

Con `v` en «identidad»:

```
  ✓ identidad         voclabs/user3141592                  [STS]
      $ aws sts get-caller-identity --profile academy
```

- Lo pegado se enmascara al instante. Se escribe en el perfil de AWS CLI, que es donde lo pondría `aws configure`.
- `s` sobre un contexto de sso suelta la terminal para `aws sso login` (abre el navegador y enseña un código) y, al volver, comprueba igual que al pegar.
- `n` pide el nombre de un contexto nuevo (será el del perfil de AWS CLI) y pasa a pegar sus credenciales.
- Las claves no salen nunca en «ver órdenes», ni en el registro, ni en los guiones.

## 002 · recetas

```
  nubeiro   recetas         academy · us-east-1 · 4712…8830 · 3 h 11 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 002  RECETAS · por tema

    + receta nueva               │  RED PÚBLICA Y PRIVADA              VPC · EC2
    redes                        │  MP5163 · laboratorio VPC en 9 pasos ·
  ▸ red pública y privada        │  práctica 2.5
    peering entre dos vpc        │
    cómputo                      │  una vpc con una subred que sale a internet y
    servidor web                 │  otra que no, y una máquina en cada una.
    web balanceada               │
    windows con rdp              │  esquema    entero con l
    contenedor en fargate        │  pasos      48
    trabajos por lotes           │  variantes  lab-9-pasos, practica-2.5
    almacenamiento               │
    bucket con ficheros          │  sin pantalla
    ↓ 6 más                      │  nubeiro receta red-publica-privada
                                 │
                                 │  …

  enter abrir · l leer · e editar · n nueva · m agrupar · f buscar · esc inicio
  q salir
```

- **Borradores.** Lo que creas desde nubeiro, a mano o con la IA, nace borrador y sale arriba del todo, en el grupo `borradores`, se agrupe como se agrupe; su ficha lo dice (`borrador · F lo fija con las demás · d lo quita`). Se abre, se lee, se edita y se lanza como cualquier receta. `F` lo fija: pasa a su grupo, con las demás. `d` quita una receta tuya, borrador o fijada: pregunta (`quitar «cola»: se borra de este equipo, y nada de la cuenta · enter quitarla · esc dejarla`) y solo `enter` la quita. El pie enseña `d quitar` y `F fijar` solo sobre una receta en la que valen. Una de serie no se quita; si era tu copia de una de serie, vuelve la de serie. No se quita una receta con una ejecución a medias o sin limpiar: seguirla y limpiarla necesitan la receta, y el aviso dice cuál. En la calculadora valen las dos teclas sobre un cálculo tuyo; en comprobar, ninguna.
- La lista lleva solo los títulos; la ficha de la receta señalada dice sus servicios, de qué práctica sale, qué monta (`describe`), cuántos pasos tiene, sus variantes, cómo lanzarla sin pantalla y, al final, su esquema con los valores de serie. Si no cabe entero en el alto de la terminal, la ficha lo dice (`esquema    entero con l`). Uno escrito a mano va delante de la explicación, que es corto.
- `m` cambia cómo se agrupan: **por tema** (redes, cómputo…), **por módulo** (MP5160… AWS Academy; al final, «sin módulo») y **por servicio** (una receta sale en cada servicio que usa). El cursor sigue en la misma receta. La manera elegida vale mientras dure la sesión; la de partida se fija en preferencias (`recetas_por: tema|módulo|servicio`).
- `l` abre la receta como documento (pantalla 008). `e` la abre en `nvim`; si es de serie, antes hace una copia propia, con sus ficheros, en `~/.config/nubeiro/aws/recetas/<nombre>/`, que gana a la de serie. Al cerrar el editor, la comprueba y lo dice encima del pie (`«red»: sin errores · sin avisos`, o el primer error con su línea).
- **El editor es `nvim` y nada lo cambia.** nubeiro no mira `$VISUAL` ni `$EDITOR` ni tiene opción para otro; sin `nvim` lo dice (`SIN_EDITOR`). Dentro de herdr (`HERDR_ENV=1`) lo abre en otra pestaña, `nvim · <receta>`, y espera: al cerrar el editor la pestaña se cierra sola, herdr vuelve a la de nubeiro y se sigue como siempre. Si herdr no deja abrirla, `nvim` se abre en esta terminal. Vale igual para `e` en acciones y al leer, para la receta nueva a mano y para `nubeiro receta editar|nueva`.
- **Crear una receta está a la vista.** La primera fila, en amarillo y fuera de los grupos, es `+ receta nueva`; su ficha dice las tres maneras de hacerla. El cursor empieza en la primera receta, no en ella: está a un `g` o a una flecha, y `n` la abre desde cualquier fila. Abre la pantalla 016. Buscando no sale, y en comprobar y en la calculadora tampoco: esas listas son para elegir.
- En modo plano: `nubeiro recetas --por tema|modulo|servicio`, `nubeiro receta editar <nombre>` y `nubeiro receta nueva <nombre>`, que al cerrar el editor escriben lo mismo que `receta comprobar`; y `nubeiro receta fijar <nombre>` y `nubeiro receta quitar <nombre>`.
- `f` filtra mientras escribes, también por módulo y por servicio (`f` `s3`); `enter` deja el filtro y `esc` lo quita.

## 003 · receta: los valores

```
  nubeiro   receta          academy · us-east-1 · 4712…8830 · 3 h 10 min

  // 003  RECETA · red pública y privada

    variante          lab en 9 pasos (MP5163)           [receta]
    alumno            samuel_l                          [perfil]
  ▸ vpc · nombre      cloud-samu                        [variante]
    vpc · cidr        10.0.0.0/16                       [receta]
    pública · nombre  cloud-publica                     [variante]
    pública · cidr    10.0.1.0/24                       [receta]
    privada · nombre  cloud-privada                     [variante]
    privada · cidr    10.0.2.0/24                       [receta]
    zona              us-east-1a                        [detectado]
    máquinas          pública y privada                 [receta]
    ip fija           10.0.1.10 · 10.0.2.10             [variante]
    tipo              t3.micro                          [perfil]
    ami               Amazon Linux 2023, la última      [detectado]
    clave             vockey                            [detectado]
    nat gateway       no                                [receta]
    nacl propias      no                                [receta]
    bucket y endpoint no                                [receta]
    etiquetas         Owner=samuel_l                    [perfil]

  18 valores · 0 cambiados
  enter cambiar · a avanzado · g guardar variante · ? explica · x seguir · esc volver
```

- Todo viene relleno. Si el enunciado coincide, `x`.
- La primera fila elige una **variante**: los valores de una práctica anterior. Sin variante, los nombres salen de los patrones del perfil (`VPC-samuel_l`…).
- `enter` edita en el sitio, o abre la lista si solo valen unos cuantos. Lo que cambias pasa a `[tú]`.
- `c` **elige de la cuenta**: sobre un valor que pide un recurso (una vpc, una subred, la clave de una máquina) lista los que hay, por nombre e id. Donde caben varios, se suma a los que ya están. El pie lo enseña solo ahí. Es la única tecla de esta vista que pregunta a la nube.
- Cambiar `alumno` recalcula los nombres que salen de `[patrón]` y no has tocado.
- Los CIDR se validan al escribir: válidos, la subred dentro de la VPC, sin pisarse entre sí ni con lo que ya hay.
- Los «sí/no» abren o cierran sus propios valores: poner `nat gateway` a sí añade las filas del NAT.
- `g` guarda los valores actuales como variante nueva, con nombre.
- **El esquema va con los valores.** Si a la derecha quedan al menos 44 columnas, se ve ahí y cambia con cada valor: poner `nat gateway` a sí añade el NAT. `e` lo abre a pantalla completa (017), quepa o no.

## 004 · receta: lo que va a pasar

```
  // 004  VA A CREAR · en academy · cuenta 4712…8830

    1  vpc                  cloud-samu · 10.0.0.0/16
    2  subred pública       cloud-publica · 10.0.1.0/24 · us-east-1a
    3  subred privada       cloud-privada · 10.0.2.0/24 · us-east-1a
    4  internet gateway     IGW-samuel_l → vpc
    5  tabla de rutas       RT-Publica-samuel_l · 0.0.0.0/0 → igw
    6  grupos de seguridad  SG-cloud-publica · Sg-cloud-privada
    7  máquina pública      EC2-Publica-samuel_l · t3.micro · 10.0.1.10
    8  máquina privada      EC2-Privada-samuel_l · t3.micro · 10.0.2.10
    9  comprobaciones       3

  ya existe: nada · 9 pasos · unos 2 min

  x crear · v ver órdenes · ? explica · s exportar guion · esc cambiar valores
```

Con `v` y `?` sobre el paso 1:

```
  ▸ 1  vpc                  cloud-samu · 10.0.0.0/16

       una vpc es tu red privada dentro de aws. el bloque cidr dice cuántas
       direcciones tiene; de él salen después las subredes.

       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16 \
           --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=cloud-samu},{Key=Owner,Value=samuel_l}]'
       $ aws ec2 wait vpc-available --vpc-ids <vpc>
```

- Lo que todavía no se sabe (un id que saldrá del paso anterior) se enseña como `<vpc>`.
- Si algo con ese nombre ya existe, la fila dice `ya existe · se reutiliza`.
- `s` escribe la receta entera, con estos valores, como guion de bash.
- Si la receta trabaja en más de una región, la cabecera dice `en academy · us-east-1 y us-west-2` y cada fila termina con la suya:

```
    9  bucket               virginia-samuel-l-4822 · versionado       us-east-1
   10  bucket               oregon-samuel-l-4822 · versionado         us-west-2
   11  replicación          datos/ → oregon-samuel-l-4822             us-east-1
   12  punto multirregión   mrap-virginia-oregon-samuel-l · unos min  us-west-2
```

## 005 · receta: ejecutando

```
  // 005  EJECUTANDO · red pública y privada · ejecución 0007

  ✓ vpc                  vpc-0a1b2c3d                           1 s
  ✓ subred pública       subnet-0c4d5e6f                        1 s
  ✓ subred privada       subnet-0d7e8f9a                        1 s
  ✓ internet gateway     igw-07a8b9c0 · asociado                2 s
  ✓ tabla de rutas       rtb-0e1f2a3b · 0.0.0.0/0 → igw         1 s
  ✓ grupos de seguridad  sg-0f4a5b6c · sg-0a7b8c9d              2 s
  ⠹ máquina pública      i-0ab1cd2ef · esperando «running»     38 s
  · máquina privada
  · comprobaciones

  7 de 9 · si algo falla no se borra nada · v ver órdenes · ctrl+c pausa
```

Con las órdenes a la vista (`V`), cada paso enseña lo que se lanzó de verdad:

```
  ✓ internet gateway     igw-07a8b9c0 · asociado                2 s
      $ aws ec2 create-internet-gateway --tag-specifications '…'
      $ aws ec2 attach-internet-gateway --internet-gateway-id igw-07a8b9c0 --vpc-id vpc-0a1b2c3d
```

Las esperas largas dicen qué se espera y cuánto llevan (`⠹ punto multirregión   esperando «READY»   6 min`). `ctrl+c` pausa: nunca corta una orden a mitad (el recurso quedaría creado sin apuntar), se para al terminar lo que está haciendo o en la espera; al seguir (`x`), se retoma la espera sin repetir la orden.

Un paso a mano también para, sin ser un fallo: su línea dice `a mano`, debajo sale lo que hay que hacer y `x` lo da por hecho y sigue. Si el paso sugiere una orden (`sugiere`), sale debajo en su propia línea, entera y con `$`, para copiarla; nubeiro no la lanza.

```
  ✓ máquina          i-0ab1cd2ef   38 s
  · montar el disco  a mano

  a mano · montar el disco
    entra en la máquina (ssh ec2-user@54.91.155.98) y monta el disco en
    /mnt/disco_aux

    $ sudo mount /dev/nvme1n1 /mnt/disco_aux

  ejecución 0007 guardada · x hecho, sigue · d deshacer · q salir
```

En «lo que va a pasar» (004) un paso a mano enseña siempre su texto y la orden que sugiere, para saberlo antes de crear.

En los valores (003), una carpeta que no existe para con `no hay ninguna carpeta «…»`, salvo la que la receta declara con `crea: sí`: esa es la que un paso a mano pide llenar, nubeiro la crea al empezar a ejecutar y el formulario la deja pasar.

En la pantalla completa, si la sesión caduca a mitad, el paso falla con «la sesión ha caducado»: se conecta en la vista de contexto y `r` reintenta. (En modo plano, nubeiro reconecta solo.)

### Cuando falla un paso

```
  ✗ máquina pública      este lab no deja usar t3.large
                         UnauthorizedOperation · aws ec2 run-instances

  lo creado se queda como está · ejecución 0007 guardada

  ▸ cambiar el tipo y reintentar      t
    reintentar igual                  r
    saltar este paso                  s
    ver la orden y el error entero    v
    guardar y salir                   q
    deshacer lo creado                d
```

- Primera línea: qué pasó, en claro. Segunda: el código de AWS y la orden.
- La primera opción es el arreglo más probable para ese error.
- `d` pide escribir el número de ejecución antes de borrar nada.
- `t` abre el valor que propone el arreglo de `si_falla`; al cambiarlo, sigue la ejecución con el valor nuevo. `s` da el paso por saltado y sigue.

## 006 · receta: hecho

```
  // 006  HECHO · 9 de 9 · 1 min 52 s

  para las capturas
  ▸ vpc                  cloud-samu              vpc-0a1b2c3d    ↗
    subred pública       cloud-publica           subnet-0c4d5e6f ↗
    subred privada       cloud-privada           subnet-0d7e8f9a ↗
    tabla de rutas       RT-Publica-samuel_l     rtb-0e1f2a3b    ↗
    grupo de seguridad   SG-cloud-publica        sg-0f4a5b6c     ↗
    máquina pública      EC2-Publica-samuel_l    54.211.9.14     ↗
    máquina privada      EC2-Privada-samuel_l    10.0.2.10       ↗

  comprobado
  ✓ la pública responde por http con «samuel_l»
  ✓ la privada no tiene ip pública
  · ssh a la privada desde la pública: a mano

  enter abrir en la consola · v ver órdenes · x explorar · c copiar ids · m informe · o órdenes · esc inicio
```

- `↗` abre la página de ese recurso en la consola de AWS.
- `x` salta al explorador sobre ese recurso, para cambiarle algo.
- `o` abre `ordenes.sh` de la ejecución: todo lo que se lanzó, en orden.
- `m` escribe un informe en Markdown: qué monta la receta, su esquema y cómo quedó la ejecución.

### El resultado de un cálculo

Es la pantalla a la que llega la calculadora (014). No hay «va a crear» ni nada que limpiar: de los valores se pasa al resultado. Vale sin conectar y no deja ninguna ejecución.

```
  // 006  CALCULADO · coste de s3 · al mes · tarifas del 2026-12-04

                                          standard     standard-ia
    bucket 1 · us-east-1
      almacenamiento      500 GB           11,50 $          6,25 $
      entrada              50 GB            0,00 $          0,00 $
      salida              100 GB            0,00 $          0,00 $
      total                                11,50 $          6,25 $
    bucket 2 · us-west-2
      almacenamiento        5 TB          117,76 $         64,00 $
      entrada               3 TB            0,00 $          0,00 $
      salida               10 TB          921,60 $        921,60 $
      total                             1.039,36 $        985,60 $

  los 100 gb gratis de salida son de la cuenta: se gastaron en el bucket 1
  sin contar: recuperación de standard-ia · peticiones · impuestos

  r con recuperación · v ver cuentas · ? explica · t tarifas · a actualizar tarifas · m informe · esc inicio
```

- Desde los valores, `x` pasa directamente aquí: no hay «va a crear». La cabecera dice `calculadora` y `cálculo` en lugar del contexto, porque no toca la nube.
- `v` aquí enseña las cuentas en vez de órdenes: `5 TB = 5.120 GB · 5.120 × 0,023 = 117,76`.
- En modo plano, `nubeiro coste s3 --variante ud2-costes --si` pinta la misma tabla; `--ordenes` añade las cuentas y `--informe` escribe el informe.
- `m` escribe el informe en `~/.local/state/nubeiro/calculos/<cálculo>.md`; el siguiente del mismo cálculo lo pisa.
- `r` añade la fila de recuperación y recalcula. `t` abre el archivo de tarifas. `a` lanza en la terminal `nubeiro tarifa actualizar` con el contexto de la receta: enseña qué cambia, pregunta antes de guardar y, al volver con enter, la tabla se calcula con lo guardado.
- Las columnas son alternativas; no hay total de totales entre clases.
- Si las tarifas tienen más de unos meses, la fecha de la cabecera va en amarillo.

## 007 · explorar

### Tipos de recurso

```
  nubeiro   explorar        academy · us-east-1 · 4712…8830 · 2 h 58 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 007  EXPLORAR · us-east-1

    VPC                        │  GRUPOS DE SEGURIDAD                  VPC
    vpc                    2   │  el cortafuegos de una máquina: qué puertos
    subredes               8   │  deja entrar y desde dónde. recuerda las
    tablas de rutas        3   │  conexiones, así que las respuestas pasan
  ▸ grupos de seguridad    3   │  solas.
    ELB                        │
    balanceadores          0   │  hay        3
    EC2                        │  SG-cloud-publica · Sg-cloud-privada · default
    máquinas               2   │  origen     [EC2]
    volúmenes              2   │
    ↓ 24 más                   │  con uno se puede (enter, y luego a)
                               │  abrir un puerto a mi ip
                               │  añadir regla de entrada

  mías = creadas en una ejecución de nubeiro
  enter ver · f buscar · r refrescar · R región · m solo las mías
  v ver órdenes · esc inicio · q salir
```

- Los tipos van por servicio, en el orden del proveedor. La lista lleva el plural y cuántos hay; la ficha del tipo señalado dice qué es (`que_es`), cuántos hay y cuáles —enteros, sin cortar los nombres ni los ARN—, quién contestó (`[EC2]`) y qué acciones tiene.
- Un tipo que no se puede mirar lleva `·` en amarillo en lugar del número, y su ficha dice por qué.
- `R` cambia la región que se mira, sin cambiar de contexto: abre la lista de regiones del proveedor y recarga. Lo que no es de una región (buckets, puntos de acceso multirregión) sale siempre.
- `m` deja solo las mías en las listas (ids que guardó alguna ejecución que no se ha limpiado).
- Desde la lista de un tipo, `enter` abre el recurso; en un recurso, el cursor recorre los campos que llevan a otro recurso y lo relacionado, y `enter` (o `→`) salta allí. `o` abre su página en la consola.
- En modo plano: `nubeiro ver` (tipos), `nubeiro ver subred` (la lista; también vale el título o el plural), `nubeiro ver vpc vpc-0a1b2c3d` (uno, con lo relacionado y el enlace a la consola); `--region`, `--mias`, `--ordenes`.

### Un recurso

```
  // 007  EXPLORAR · grupo de seguridad · SG-cloud-publica

    id                sg-0f4a5b6c                              [EC2]
    vpc               cloud-samu  →                            [EC2]
    creado por        ejecución 0007  →                        [nubeiro]
    etiquetas         Name · Owner=samuel_l                    [EC2]

    entrada
  ▸ tcp 22            desde 83.44.12.7/32 (mi ip)
    tcp 80            desde todos
    salida
    todo              hacia todos

    lo usan
    EC2-Publica-samuel_l  →

  a añadir regla · d quitar regla · t etiquetas · → ir · ↗ consola · v ver órdenes
  B borrar · esc volver
```

- `→` salta al recurso relacionado. Así se recorre una infraestructura sin copiar ids.
- `e` entra por ssh en el recurso, si su tipo dice cómo (una máquina): suelta la terminal, y al salir se vuelve aquí. Con las órdenes a la vista (`v`), al volver enseña el `ssh` que se usó. El pie solo ofrece `e entrar por ssh` en esos tipos.
- Las acciones son las piezas que actúan sobre ese tipo de recurso. Cada tipo tiene las suyas:

  | Recurso | Acciones |
  |---|---|
  | máquina | parar, arrancar, reiniciar, cambiar tipo, añadir disco, crear imagen, cambiar grupos, ver user-data |
  | volumen | ampliar, adjuntar, soltar |
  | grupo de seguridad | añadir y quitar reglas |
  | tabla de rutas | añadir y quitar rutas, asociar subred |
  | subred | ip pública automática, cambiar tabla |
  | auto scaling | cambiar mínimo, deseado y máximo; política |
  | definición de tarea | nueva revisión cambiando variables |
  | bucket | versionado, subir fichero, regla de replicación, vaciar |
  | punto de acceso multirregión | copiar el ARN, leer un objeto por él |
  | todos | etiquetas, abrir en consola, borrar |

### Una acción

Una acción es un formulario corto, igual que una receta de un paso:

```
  // 007  EXPLORAR · SG-cloud-publica · añadir regla de entrada

    protocolo         tcp                               [pieza]
  ▸ puerto            443                               [tú]
    origen            todos                             [pieza]

  x hacerlo · v ver órdenes · ? explica · esc volver
      $ aws ec2 authorize-security-group-ingress --group-id sg-0f4a5b6c \
          --protocol tcp --port 443 --cidr 0.0.0.0/0
```

Borrar pide escribir el nombre del recurso. Si otros lo usan, lo dice antes.

- `a` lista las acciones del tipo (las piezas con `sobre:` ese tipo); al elegir una, se abren sus valores con el recurso ya puesto, y sigue como una receta: lo que va a pasar, ejecutar, y queda su ejecución (que se puede limpiar: deshace la acción).
- `t` pide `clave=valor` para poner una etiqueta, o `-clave` para quitarla (con las órdenes `etiquetar`/`desetiquetar` del tipo).
- `B` mira qué lo usa, lo avisa en amarillo y pide escribir el nombre (o el id, si no tiene).
- En modo plano: `nubeiro piezas`, `nubeiro pieza <nombre> [--valor k=v] [--si]`, `nubeiro etiquetar <tipo> <id> clave=valor|-clave`, `nubeiro borrar <tipo> <id> [--confirmar <nombre>]`.

## 008 · leer una receta

La receta como documento, para estudiar. Con `l` desde la lista de recetas.

```
  // 008  RECETA · red pública y privada · MP5163, laboratorio en 9 pasos

  una vpc con una subred que sale a internet y otra que no,
  y una máquina en cada una.

  1 · vpc
      una vpc es tu red privada dentro de aws. el bloque cidr dice cuántas
      direcciones tiene; de él salen después las subredes.

      $ aws ec2 create-vpc --cidr-block {vpc_cidr} --tag-specifications …
      $ aws ec2 wait vpc-available --vpc-ids {vpc_id}

  2 · subred pública
      …

  j/k mover · e editar · s exportar guion · x ejecutar · esc volver
```

- Debajo de la descripción va el esquema de la receta, sacado de sus pasos (`recetas.md`, «El esquema»).
- Aquí las órdenes van con los valores sin sustituir, para ver la forma general.
- Cada paso dice, si los tiene, cuándo se hace (`solo si «nat gateway» está a sí`), cuántas veces (`una vez por cada uno de «puertos»`), en qué región y qué pieza usa; debajo, su `existe` (`mira si ya existe; si existe, se reutiliza`), su orden, su espera y `para borrarlo: …`. De una pieza se ven sus órdenes. Al final, las comprobaciones.
- `j/k` recorren, `espacio` avanza una página, `x` pasa a los valores para ejecutarla.
- En modo plano: `nubeiro receta leer <nombre>` escribe el mismo documento, sin colores.
- `s` exporta un guion con variables arriba, al estilo de `crear_infra.sh`.

### El guion

`s` (en 004 y 008) lo deja en `~/.local/state/nubeiro/guiones/<receta>.sh`; en modo plano, `nubeiro receta guion <nombre> [--variante v] [--valor k=v] [-o fichero]` lo escribe en la salida o en un fichero ejecutable. Corre solo, con bash y AWS CLI:

- arriba, `PERFIL`, `REGION` y cada valor como variable (las listas, como array y como `X_COMAS`); las sustituciones de las órdenes pasan a ser esas variables, bien citadas;
- comprueba que están los programas, y saca `CUENTA` y `MI_IP` solo si hacen falta;
- cada paso mira si ya existe y, si existe, reutiliza sus ids (`ok 'vpc' "vpc-… · ya existía, se reutiliza"`); si no, crea y guarda lo suyo con `--query … --output text`;
- `cuando` es un `if`, `repite` un `for ELEMENTO in …`, la espera un `wait` o un bucle que pregunta hasta el estado buscado;
- los ficheros (user-data, JSON) se escriben con un heredoc en `<receta>-ficheros/`, con el `$` de bash protegido;
- al final, cómo borrarlo, comentado y en orden inverso.

Repetir sobre algo guardado se hace con un bucle: sobre una lista de ids, `for ELEMENTO in ${NACLS}`; si el paso usa campos del elemento (`{elemento.Key}`, `{elemento.VersionId}`), la consulta que lo guarda saca una fila por elemento con esos campos en orden y el bucle la lee con `while IFS=$'\t' read -r EL_KEY EL_VERSIONID`. Lo que un guion no puede hacer (un paso que calcula) lo dice con un comentario y sigue.

## 009 · comprobar

```
  nubeiro   comprobar       academy · us-east-1 · 4712…8830 · 2 h 40 min

  // 009  COMPROBAR · red pública y privada · contra lo que hay en la cuenta

  ✓ vpc cloud-samu                    10.0.0.0/16
  ✓ subred cloud-publica              10.0.1.0/24 · us-east-1a
  ✓ subred cloud-privada              10.0.2.0/24 · us-east-1a
  ✓ internet gateway                  asociado a la vpc
  ✓ ruta pública                      0.0.0.0/0 → igw
  ✗ ruta privada                      tiene salida a internet y no debería
  ✓ la pública responde por http
  · ssh a la privada desde la pública   a mano

  6 bien · 1 mal · 1 a mano

  enter ver el recurso · v ver órdenes · r repetir · m informe · esc volver
```

- Se puede comprobar una ejecución, o una receta con unos valores contra una infraestructura hecha a mano.
- Desde el inicio (`b`) sale la lista de recetas; al elegir una se ven sus valores y `x` comprueba con ellos. Desde las ejecuciones (010), `b` comprueba esa ejecución.
- El cursor va en el sangrado (`▸ ✓ vpc …`) para no tapar la marca.
- `m` escribe el informe: en la carpeta de la ejecución (`comprobar.md`) o en `~/.local/state/nubeiro/comprobaciones/`.

En modo plano: `nubeiro comprobar <receta|n> [--variante v] [--valor k=v] [--ordenes] [--informe]`. Lo que cumple sale `[ok]`; lo que no, `[ERR] :: NO_CUMPLE :: comprobación: … · reason: …`; lo que es a mano o no se puede, `[--]`. Sale con 1 si algo no cumple. Con una receta que tiene variantes y sin `--variante`, una línea avisa de que mira los valores por defecto y cuáles hay; con ella, la cabecera dice cuál.
- Solo sale `✓` en lo que nubeiro ha mirado. Lo que no puede mirar sale como «a mano».
- `enter` sobre un `✗` lleva al recurso en el explorador, para arreglarlo.

## 010 · ejecuciones y limpiar

```
  // 010  EJECUCIONES

    0034  reiniciar la máquina             │  RED PÚBLICA Y PRIVADA
  ▸ 0033  red pública y privada            │  ejecución  0033 · ayer 12:49
    0032  bucket con ficheros              │  estado     limpiada
    0031  abrir un puerto a mi ip          │  dónde      academy · us-east-1 ·
    0030  windows con rdp                  │             1373…8140
    ↓ 29 más                               │  variante   lab-9-pasos
                                           │  cambiaste  privada=no · bucket=no
                                           │
                                           │  lo que hizo
                                           │  ✓ vpc · vpc-01f37268b4a5f8a55
                                           │  ✓ subred pública · subnet-0286950…
                                           │  …

  enter ver · s seguir · b comprobar · o órdenes · L limpiar · esc inicio
  q salir
```

- La lista lleva el número y la receta; una a medias va en amarillo. La ficha es para acordarse de qué se hizo: cuándo, cómo quedó, en qué contexto, región y cuenta, con qué variante, **qué valores cambiaste tú** y lo que hizo cada paso, con sus ids (`✓` hecho, `✗` falló, `·` pendiente).
- Los cálculos de la calculadora no salen aquí: no son ejecuciones.
- `enter` en una hecha abre su 006 (para las capturas); en una a medias, sus pasos con el fallo (`s` la sigue desde ahí).
- `s` sigue con los valores que tenía; `o` abre su `ordenes.sh` en el paginador (`$PAGER`, o `less`).

```
  // 010  LIMPIAR · ejecución 0007 · red pública y privada

  se borra, en este orden
    1  máquina privada      i-0cd3ef4ab
    2  máquina pública      i-0ab1cd2ef
    3  grupos de seguridad  sg-0f4a5b6c · sg-0a7b8c9d
    4  tabla de rutas       rtb-0e1f2a3b
    5  internet gateway     igw-07a8b9c0
    6  subredes             2
    7  vpc                  vpc-0a1b2c3d

  no se toca: nada que esta ejecución no haya creado

  escribe 0007 para borrar · v ver órdenes · esc volver
```

- Al lado de cada cosa salen sus ids, sacados de sus órdenes de borrado; `V` enseña las órdenes enteras.
- Si no se escribe el número exacto, no se borra nada.

## 011 · acciones

Las piezas, vistas como lo que hacen: una sola operación, sin receta. Van por servicio de AWS, en dos niveles: primero el servicio y, dentro, sus acciones. A la derecha, la ficha de lo señalado.

```
  // 011  ACCIONES · por servicio

    redes                       │  VPC
  ▸ VPC                     28  │  tu red privada dentro de aws. dentro van las
    ELB                      4  │  subredes, las tablas de rutas que dicen por
    cómputo                     │  dónde sale el tráfico, las puertas a internet
    EC2                     21  │  y las reglas de quién entra y quién sale.
    Auto Scaling             4  │
    Systems Manager          3  │  de cero
    contenedores y lotes        │  crear una subred
    ECS · Fargate            6  │  crear una vpc
    ECR                      2  │  reservar una ip elástica
    Batch                    6  │
    almacenamiento              │  sobre lo que ya hay
    S3                      14  │  abrir un puerto a mi ip
    ↓ 5 más                     │  …

  enter abrir · f buscar en todas · esc inicio · q salir
```

```
  // 011  ACCIONES · EC2

    sobre máquinas                         │  REINICIAR LA MÁQUINA           EC2
    alarma de cpu                          │  apaga y enciende la máquina sin
    arrancar la máquina                    │  cambiarle la ip ni el disco.
    parar la máquina                       │
  ▸ reiniciar la máquina                   │  parte de   máquinas, ya creado
    sobre subredes                         │  pregunta   máquina
    lanzar una máquina                     │  pasos      1
    …                                      │
                                           │  sin pantalla
                                           │  nubeiro pieza maquina-reiniciar
                                           │  en explorar: a, sobre el recurso

  enter abrir · l leer · e editar · f buscar · esc volver
```

- Los servicios y sus apartados salen de `proveedor.yaml` (`servicios`), en su orden; solo los que tienen alguna acción. La ficha de un servicio dice qué es y lista sus acciones enteras: las que parten de cero y las que actúan sobre algo que ya existe.
- Una acción de dos servicios («avisar por sns de los cambios de un bucket») sale en los dos. Una pieza propia que no dice su servicio va al final, en «sin servicio».
- Dentro de un servicio, las acciones van por el tipo de recurso del que parten. La ficha de una acción dice qué hace (`describe`), de qué parte, qué pregunta y cómo lanzarla sin pantalla.
- La lista nunca lleva un texto cortado en el primer nivel. Dentro, un título que no cabe en su hueco se corta en la lista y se lee entero en la ficha.
- `enter` en un servicio abre sus acciones; `enter` en una acción abre sus valores y sigue como una receta: lo que va a pasar, ejecutar, y queda su ejecución.
- `f` en el primer nivel busca en todas las acciones a la vez. `esc` quita el filtro.
- `l` lee la pieza como documento (008) y `e` la abre en el editor, igual que una receta.
- En el explorador, las mismas acciones salen sobre el recurso elegido (`a`), con el recurso ya puesto.
- `-vista piezas`, el nombre que tuvo esta vista, la sigue abriendo.

## 012 · sistema

Lo que mira `nubeiro doctor`, en pantalla, y cómo arreglarlo sin salir.

```
  nubeiro   sistema         academy · us-east-1 · 4712…8830 · 2 h 30 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 012  SISTEMA

  ✓ nubeiro           0.1.0 · canal estable · anterior 0.1.0-rc.1   [~/.local/share/nubeiro]
  · actualizaciones   0.1.1 disponible · u para actualizar          [canal estable]
  ✗ aws               no instalado                                  [aws --version]
      aws no está instalado o no está en PATH; instálalo con: nubeiro instalar aws
  ✓ reloj             sincronizado · 18:00                          [timedatectl]
  ✓ configuración     ~/.config/nubeiro                             [hogar]
  ✓ estado            ~/.local/state/nubeiro                        [hogar]
  ✓ perfil            alumno samuel_l · región us-east-1            [perfil]
  ✓ preferencias      ver órdenes a petición                        [hogar]
  ✓ ia                claude · sesión abierta · pro · modelo opus

  1 cosa pide arreglo

  i instalar aws · r repetir · u actualizar a 0.1.1 · n novedades · a volver a 0.1.0-rc.1 · esc inicio · q salir
```

- La primera fila es la instalación de nubeiro: versión, canal y la anterior guardada; si no viene del instalador, `· nubeiro   0.1.0-alpha.2 · en desarrollo   [sin instalador]`.
- Debajo de lo que está mal sale qué pasa y cómo se arregla. Sin nada mal, `todo listo`.
- `i` solo sale si falta el programa de la nube: suelta la terminal, lanza `nubeiro instalar aws` y, al volver con enter, mira otra vez.
- La segunda fila, `actualizaciones`, solo sale si nubeiro viene del instalador. Dice si hay una versión más nueva en el canal: `0.1.1 disponible · u para actualizar` en amarillo, `al día · mirado hoy 10:42`, `no se pudo mirar · sin red`, `no se mira: mirar_versiones está en «no»`, o `mirando si hay versión nueva…` mientras pregunta. Preguntar va aparte: la vista se pinta con lo que se sabía y la fila cambia cuando llega la respuesta. Lo sabido vale seis horas; `r` pregunta siempre (`docs/distribucion.md`, «Actualizar desde la pantalla»).
- `u` solo sale si nubeiro viene del instalador: suelta la terminal y lanza `nubeiro actualizar`; con una versión nueva, el pie dice a cuál y lleva además `n novedades`, que lanza `nubeiro novedades`. `a` solo sale si hay una versión anterior guardada: lanza `nubeiro volver`.
- Si al volver de `u` o de `a` la versión en uso es otra, nubeiro sale y se abre la nueva en esta misma vista: no hace falta cerrar y volver a entrar.
- La última fila es la ia elegida: el motor con su sesión, su modelo y su esfuerzo; sin sesión o sin motor va con `·` y dice cómo entrar, que no es un fallo del equipo.
- Esta vista no llama a la nube.

## 013 · ayuda

Con `?` desde el inicio y desde las vistas de arriba; `esc` vuelve a donde se estaba.

```
  // 013  AYUDA

  moverse
    j/k · flechas            mover el cursor; g y G van al primero y al último
    enter · →                abrir lo señalado
    esc · ←                  volver; en una vista de arriba, al inicio
    tab · shift+tab          vista siguiente y anterior, entre las de arriba
    f                        buscar mientras escribes; enter deja el filtro y esc lo quita
    q · ctrl+c               salir; con una ejecución en marcha, ctrl+c la pausa

  en cualquier receta o acción
    v · V                    ver la orden de aws de esa fila · de todas
    …

  j/k mover · espacio página · esc volver · q salir
```

Cuatro secciones: moverse, las teclas de una receta o acción, las vistas y por dónde seguir sin pantalla (`nubeiro ayuda`, `nubeiro doctor`, `nubeiro -vista <vista>`).

## 014 · calculadora

Los costes son una herramienta propia, no una receta: cuánto cuesta algo al mes, con precios de lista, antes de montarlo. No crea nada ni llama a la nube.

```
  nubeiro   calculadora     academy · us-east-1 · 4712…8830 · 2 h 30 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 014  CALCULADORA · cuánto cuesta, con precios de lista

  ▸ coste de s3  │  COSTE DE S3                                               S3
                 │  MP5162 · estimación de costes de S3
                 │
                 │  lo que cuesta al mes guardar datos en s3 y sacarlos a
                 │  internet, por bucket y por clase de almacenamiento.
                 │
                 │  variantes  ud2-costes, ud2-costes-recuperacion,
                 │             ud2-costes-franquicia
                 │
                 │  sin pantalla
                 │  nubeiro coste s3

  no crea nada ni llama a la nube: multiplica cantidades por una tarifa
  enter calcular · l leer · e editar · f buscar · esc inicio · q salir
```

- `enter` abre las cantidades (los valores, con sus variantes) y `x` calcula: la tabla de «El resultado de un cálculo» (006).
- Un cálculo no es una ejecución: no sale en Ejecuciones, no se sigue ni se limpia. Solo queda el informe, si se pide con `m`.
- En el catálogo, un cálculo es un archivo de receta cuyos pasos son todos `calcula`: tiene valores y variantes, se lee con `l` y se edita con `e` igual. Lo que lo saca de Recetas y lo trae aquí es eso, no su carpeta. Cada servicio nuevo que se quiera estimar es un archivo así con su tarifa.
- En modo plano: `nubeiro coste` lista los cálculos y `nubeiro coste s3 [--variante v] [--valor k=v] [--si] [--ordenes] [--informe]` calcula; el nombre se escribe sin el `coste-` de su archivo. `nubeiro receta coste-s3`, la orden de la 0.1.0-alpha.1, sigue valiendo una versión más y avisa por la salida de errores de cuál es la nueva.

## 015 · opciones

Tu perfil y tus preferencias, sin abrir archivos. Lo mismo que `nubeiro opciones`, con la forma de las demás listas.

```
  nubeiro   opciones        academy · us-east-1 · 4712…8830 · 2 h 30 min
  … calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 015  OPCIONES

  identidad                                 │  ALUMNO
    identidad         samuh                 │  el sufijo de tus nombres: es el
  ▸ alumno            samuh                 │  {alumno} de los patrones y de las
    nombre_completo   —                     │  etiquetas. cambiarlo cambia cómo se
  etiquetas                                 │  llama todo lo que se cree después.
    Owner             {alumno}              │
  nombres                                   │  ahora   samuh
    grupo-seguridad   SG-{papel}-{alumno}   │  origen  perfil · perfil.yaml
    instancia         EC2-{papel}-{alumno}  │
    subred            Subred-{papel}-{alu…  │
    vpc               VPC-{alumno}          │
  por defecto                               │
    region            us-east-1             │
    ↓ 12 más                                │

  j/k mover · enter cambiar · esc inicio · q salir
```

- **Apartados**, en este orden: identidad, etiquetas, nombres (los patrones), por defecto, comportamiento e ia. Dentro de su apartado, una etiqueta, un patrón o un valor por defecto se llama por lo suyo (`Owner`, `vpc`, `disco.gib`), sin el grupo delante.
- **La lista** lleva la opción y su dato, cortado a veinte columnas; un dato sin poner sale como `—`. **La ficha** dice qué es y dónde se usa, el dato entero (`ahora`), lo que puede valer si son pocas cosas (`vale`) y de dónde sale (`origen`: el archivo donde está escrito, la identidad en uso, o `de serie` si no está escrito). El origen va en la ficha y no en una tercera columna porque la lista no tiene ancho para las dos cosas.
- **`enter` cambia en su sitio.** El dato se edita en su misma línea, con el cursor al final; `enter` lo guarda y `esc` lo deja como estaba. Si la opción solo admite unas pocas cosas (la identidad, `ver_ordenes`, `recetas_por`), `enter` abre debajo la lista para elegir. Un dato que no vale se dice en amarillo y se sigue escribiendo: lo tecleado no se pierde.
- **`n` añade** en el apartado del cursor: una etiqueta (`clave=valor`), un patrón (`tipo=patrón`) o un valor por defecto (`clave=dato`). **`r` renombra** una etiqueta o un patrón. **`d` quita** una etiqueta, un patrón o un valor por defecto: la primera vez avisa (`d otra vez para quitar etiquetas.proyecto`) y la segunda lo quita y dice lo que quitó con el dato que tenía, para poder volver a ponerlo; cualquier otra tecla en medio lo deja. El pie enseña solo las teclas que valen en la línea del cursor.
- Cada cambio se guarda al momento, tocando solo la línea de esa clave en su archivo, y la lista se vuelve a leer con el cursor en la opción cambiada.
- Mientras se escribe, `q`, `tab` y `?` son letras.
- Esta vista no llama a la nube.

### La ia

El apartado `ia` hace lo mismo que `nubeiro ia`: con qué motor se pregunta, con qué modelo y con cuánto esfuerzo, y entrar con la cuenta.

```
  ia                                        │  IA.MOTOR
  ▸ motor             claude                │  con qué programa de ia pregunta nubeiro
    modelo            opus                  │  (nubeiro ia). vacío: no llama a ninguno.
    esfuerzo          high                  │
    agente            —                     │  ahora   claude
                                            │  origen  preferencias · preferencias.yaml
                                            │
                                            │  por n_ein
                                            │  claude       en uso · sesión abierta · pro
                                            │  openai       sesión abierta
                                            │  sueltos
                                            │  claude-code  sin sesión
                                            │  openai-pi    sin sesión

  j/k mover · enter cambiar · e entrar · s salir · esc inicio · q salir
```

- **La ficha de las cuatro líneas** termina con cómo está cada motor: `sesión abierta` con lo que el motor diga de ella (el plan), `sin sesión` (y dónde se abre, si no es desde aquí) o `falta el programa nein`, y `en uso` en el elegido. `claude` y `openai` usan la sesión de n_ein: con n_ein abierto alguna vez, salen listos sin hacer nada. Se mira al abrir la vista y después de tocar algo de la ia, sin parar la pantalla; mientras, dice `mirando la sesión de los motores…`.
- **Los de n_ein, aparte de los sueltos.** En la ficha y en la lista, los motores que usan la sesión de n_ein van primero, bajo `por n_ein`, y los programas sueltos debajo, bajo `sueltos`: así se ve cuáles son los de diario. En la lista el rótulo lo explica (`por n_ein · con su sesión, sin entrar en ningún sitio más`, `sueltos · cada programa con su propia sesión`) y `ninguno` va al final, bajo `sin ia`. Los rótulos no se eligen: el cursor salta de motor en motor. Qué motor va por quién lo dice `por:` en `ia.yaml`.
- **`enter` en `motor`** abre la lista de motores, cada uno con su estado, y `ninguno` al final. Elegir uno sin sesión lo deja elegido y dice `claude-code no tiene sesión: pulsa e para entrar`. Al cambiar de motor se quita el modelo, que era del otro.
- **`e` abre la sesión de un motor que no la tiene.** Suelta la terminal al inicio de sesión de su programa (se abre el navegador o se enseña un código) y, al volver, mira la sesión y dice cómo quedó: `claude-code · en uso · sesión abierta · pro`, o que el inicio no terminó. Con la sesión ya abierta no lanza nada y lo dice (`claude ya tiene la sesión abierta`); con un motor que no se abre desde aquí, dice dónde (`openai no se abre desde aquí: abre n_ein, entra en Pi y escribe /login`). Sobre una línea de `ia` va con el motor elegido; con la lista de motores abierta, con el señalado. El primero con el que se entra queda elegido. **`s` cierra** la sesión del elegido, si es de un programa suelto: la de n_ein no se cierra desde nubeiro.
- **`enter` en `modelo`** pide los modelos al motor (`pidiendo los modelos…`) y abre su lista, con el cursor en el de ahora. `f` busca mientras escribes, como en las demás listas: deja solo los que casan; `enter` deja el filtro y `esc` lo quita. Arriba va `el de serie`, que quita el modelo elegido; si los modelos del motor son alias (claude), al final va `otro…`, que abre la línea para escribir un nombre entero. Si la lista no llega porque no hay sesión, se dice y no se abre nada.
- **`enter` en `esfuerzo`** abre los niveles del motor, con `el de serie` arriba.
- **Sin elegir, se ve lo de serie.** Un `modelo` o un `esfuerzo` sin poner sale en gris con el de serie del motor (`opus`, `medium`), la ficha dice `sin elegir · de serie, opus`, y en las listas la línea `el de serie` lleva al lado cuál es.
- Sin motor elegido, `modelo`, `esfuerzo`, `e` y `s` dicen `elige antes un motor: enter en «motor»`.
- `agente` se edita como cualquier dato: una orden escrita a mano que, si está puesta, gana al motor.

## 016 · receta nueva

Desde la lista de recetas, con `enter` sobre `+ receta nueva` o con `n`.

```
  nubeiro   recetas         academy · us-east-1 · 4712…8830 · 3 h 11 min

  // 016  RECETA NUEVA

  ▸ con ia       pegas un enunciado o cuentas qué quieres montar, y la ia la escribe
    construir    eliges cosas de la nube y las conectas, viendo crecer el esquema
    a mano       parte de la plantilla y se abre en nvim

  nace borrador: la pruebas y, si te convence, la fijas; si no, la quitas

  j/k mover · enter elegir · esc volver · q salir
```

- Las tres maneras piden después el nombre (minúsculas, cifras y guiones) y dejan un borrador en `~/.config/nubeiro/aws/borradores/<nombre>/`.
- **Construir** abre la vista 018 con ese nombre. No escribe nada hasta que se guarda.
- **A mano** crea la receta desde la plantilla del proveedor (`catalogo/aws/plantilla-receta.yaml`), que ya pasa `comprobar`, y la abre en el editor. Al cerrarlo se vuelve a la lista, con cómo quedó encima del pie.
- **Con ia** abre un cuadro para el texto:

```
  // 016  RECETA NUEVA · con ia · cola-sqs

  pega el enunciado o cuenta con tus palabras qué quieres montar.
  también vale la ruta de un fichero con él: .txt, .md o .pdf

  │ Práctica 7 · Mensajería
  │
  │ Crea una cola SQS estándar llamada pedidos con una cola de errores (DLQ)
  │ y un tema SNS que avise por correo cuando un mensaje caiga en la DLQ.
  │ ▏

  4 líneas · 32 palabras

  enter línea nueva · enter en una línea vacía: pedirla · ctrl+u vaciar
  esc cambiar el nombre
```

- Se pega (con sus saltos de línea) o se escribe; se ven las últimas líneas que caben. Una sola línea que es la ruta de un fichero que existe (`~/` vale) manda lo que dice el fichero; un pdf pide `pdftotext`.
- `enter` en una línea vacía la pide. La pantalla no se para: `⠹ la ia está escribiendo «cola-sqs» · 42 s`, y `esc` deja de esperar sin perder el texto ni dejar nada escrito. Puede tardar unos minutos.
- Es lo mismo que `nubeiro receta nueva <nombre> --desde`: el agente recibe el formato, la plantilla, las piezas y lo pedido; lo que devuelve pasa por el validador y, con errores, sin `describe` o `explica`, o con un paso que no dice qué dibuja, se le devuelve una vez. No lanza nada (ADR 0007).
- Al acabar se vuelve a la lista con la receta señalada, arriba, en `borradores`, y abierta para leerla (008); encima del pie, cómo quedó: `«cola-sqs» escrita · corregida una vez · sin errores · sin avisos`, o los errores con la línea del primero, o `le falta su esquema entero`.
- Si falla (no hay motor elegido, la sesión se acabó, ya hay una receta con ese nombre), lo dice y el texto se queda para volver a pedirla; `esc` vuelve al nombre.
- Si lo que devuelve no se lee como receta, no entraría en la lista: se dice ahí mismo, con `r pedirla otra vez · d quitarla · esc dejarla`.

## 017 · esquema

El esquema a pantalla completa. Con `e` desde los valores de una receta.

```
  // 017  ESQUEMA · servidor web

  internet     ┌ vpc · por defecto ───────┐
         │     │ ┌ subred · por defecto ┐ │
   22, 80│     │ │ ┌ ec2 ────────────┐  │ │
         └─────┼─┼►│ EC2-Web-samuel_l│  │ │
               │ │ │ t3.micro        │  │ │
               │ │ └─────────────────┘  │ │
               │ └──────────────────────┘ │
               └──────────────────────────┘

  j/k mover · esc volver
```

- Una caja es un recurso; dentro van sus datos y lo que contiene. Una flecha une dos, con su puerto o su destino al lado. Una línea que cruza un borde lo hace con `┼`.
- Lo que un recurso lleva puesto va escrito dentro: su grupo de seguridad (`sg`), su tabla de rutas, su clave. Una regla entre dos grupos se ve entre las máquinas que los llevan.
- nubeiro prueba varias maneras de colocar las cajas y se queda con la que menos se enreda en el ancho que hay. Una unión que no cabe como línea sale debajo, con palabras: `web ──► bd · 3306`.
- Los bordes y las líneas van en gris; el texto, en claro.

## 018 · construir

Una receta hecha eligiendo acciones del catálogo y conectándolas. Desde «receta nueva», o con `c` sobre una receta tuya hecha así. No crea nada en la nube.

```
  // 018  CONSTRUIR · tienda · sin guardar

    vpc VPC-samuel_l                   │  ┌ vpc · VPC-samuel_l ───────────────┐
      subred Subred-Publica-samuel_l   │  │ 10.0.0.0/16                       │
  ▸     máquina EC2-Web-samuel_l       │  │ ┌ subred · Subred-Publica-samuel… │
      grupo de seguridad SG-Web-samue… │  │ │ 10.0.1.0/24                   │ │
                                       │  │ │      ┌ ec2 ────────────┐      │ │
                                       │  │ │      │ EC2-Web-samuel_l│      │ │
                                       │  │ │      │ sg SG-Web-…     │      │ │
                                       │  │ │      └─────────────────┘      │ │
                                       │  │ └───────────────────────────────┘ │
                                       │  └───────────────────────────────────┘

  a añadir · enter abrir · d quitar · e esquema · g guardar · x lanzar
  esc salir
```

- **A la izquierda, lo que lleva**, cada cosa dentro de la que la contiene; lo que no crea nada (una regla, una ruta), bajo aquello sobre lo que actúa. `✗` es que le falta algo, `!` que hay un aviso; con el cursor encima se dice cuál, debajo.
- **A la derecha, su esquema**, que cambia con cada tecla. Lo señalado va en amarillo y siempre a la vista. En menos de 70 columnas no cabe: se ve con `e` (017).
- `a` **añade**. Primero salen las acciones que se conectan con lo señalado y, debajo, los servicios, que se abren con `enter`; con el montaje vacío, las que no necesitan nada. `f` busca en todas. Al añadir una se abren sus datos.
- `enter` abre los **datos** de una cosa: arriba, con qué se conecta; debajo, sus valores, ya rellenos. `enter` cambia uno, `s` lo devuelve a lo de serie y `a` enseña los avanzados. En la clave o la ami de una máquina, que son un texto, `c` la conecta con una del montaje.
- **Conectar no pide ids.** Se elige entre las del montaje que valen o se crea una nueva ahí mismo, que se conecta sola. Lo que solo puede ser una cosa se conecta al añadirla; si hay varias, se pregunta. `buscar en la cuenta…` enseña las que ya existen y se conecta con una, que `limpiar` no tocará; es lo único que pregunta a la nube. Una subred nueva dentro de una vpc de la cuenta usa su red y evita las que ya hay. Donde caben varias (las subredes de un balanceador), `espacio` las marca.
- **nubeiro pone los nombres y las redes** sin repetirlos: la segunda subred es `…-2` y ocupa el siguiente hueco de su vpc. Si cambia la vpc, la siguen las que no hayas tocado.
- **Lo que falta se avisa** (`!`): una subred sin salida con una máquina dentro, un grupo que no deja entrar a nadie, un balanceador sin listener. `o` lo pone, con todo lo que necesite; debajo dice antes qué va a añadir. Si se arregla de varias maneras, se elige. No impide guardar ni lanzar: puede ser a propósito.
- También se avisa de dos cosas que la nube tomaría por la misma, porque la segunda se daría por hecha.
- `d` quita, y antes dice qué depende de ella: `enter` quita solo eso y lo demás queda por conectar; `t` lo quita todo.
- `g` **guarda** un borrador, aunque le falte algo. `x` guarda y pasa a sus valores (003), como cualquier receta; si falta algo, lo dice y lleva a ello. Al salir con cambios pregunta.
- El orden de los pasos lo pone nubeiro: lo que prepara una red (rutas, tablas, reglas) va antes que las máquinas de dentro, se añada cuando se añada.
- `c`, en la lista de recetas, vuelve a abrir una tuya. Solo si está hecha de piezas y al guardarla saldría igual; si no (una orden suelta, un `cuando`, comentarios entre los pasos), dice por qué, y se edita con `e`. Lo escrito a mano fuera de los pasos y los valores se conserva. Si el archivo ha cambiado desde que se abrió, no se pisa.

## Modo plano

El mismo motor, línea a línea. Para scripts, para agentes y para cuando no apetece pantalla completa.

```
$ nubeiro receta red-publica-privada --variante lab-9-pasos --si
nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0007
[ok]   vpc                  vpc-0a1b2c3d   cloud-samu
[ok]   subred pública       subnet-0c4d5e6f
[..]   máquina pública      esperando «running»
[ERR] :: PASO_FALLO :: paso: máquina pública · reason: UnauthorizedOperation (aws ec2 run-instances)
lo creado se queda como está · sigue con: nubeiro seguir 0007
```

Con `--ordenes`:

```
[ok]   vpc                  vpc-0a1b2c3d   cloud-samu
       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications '…'
```

- Sin `--si` pregunta los valores uno a uno, con el valor por defecto entre corchetes (`vpc · cidr [10.0.0.0/16]: `); enter lo deja. Los avanzados y los que un sí/no deja fuera no se preguntan. Un valor que no vale sale como `[ERR] :: VALOR_NO_VALE :: …` y se vuelve a preguntar. Después enseña lo que va a crear y pide `¿crear? [s/N]`.
- `--valor clave=dato` cambia un valor (se puede repetir). `--hoja <fichero>` pone los de una hoja de valores (`nubeiro receta hoja <nombre> [-o fichero]` la escribe); va después de la variante y antes de los `--valor`. Una hoja con un valor que la receta no tiene, o con un dato que no vale, sale como `[ERR] :: HOJA_NO_VALE :: hoja: … · línea: … · reason: …` y no se lanza nada. `--explica` añade el porqué de cada paso, en minúsculas, debajo de su línea. `--json` saca una línea JSON por evento, empezando por `{"tipo":"inicio",…}` y terminando por `{"tipo":"fin","ejecucion":"0007","estado":"hecha",…}`.
- `--hasta <paso>` para tras ese paso (su `id`, que sale en `--en-seco --json`): `parada tras «ami» · 15 de 25 · sigue con: nubeiro seguir 0007`, con salida 0. Un paso a mano para igual: `[--]   montar el disco   a mano: …`, debajo y sangrada la orden que sugiere si la tiene (`       $ sudo mount …`), y `parada en «montar el disco» · hazlo y sigue con: nubeiro seguir 0007`; al seguir sale `[ok]   montar el disco   hecho a mano`. Un `--hasta` que no es de la receta es `[ERR] :: PASO_NO_EXISTE` y no crea ejecución.
- `--en-seco` enseña lo que haría, con sus órdenes, y no lanza nada. No hace falta estar conectado: lo que aún no se sabe sale como `<vpc_id>`.
- En un contexto real, crear pide escribir el nombre del contexto; `--si` no se lo salta, `--confirmar <contexto>` sí.
- Si un paso falla sin arreglo en la receta, debajo del `[ERR]` sale `la receta no trae arreglo para esto · pregunta: nubeiro arreglo 0007`.
- Si un paso falla con un arreglo en `si_falla`, debajo del `[ERR]` sale `arreglo: este lab no deja usar ese tipo · cambia «tipo»: nubeiro seguir 0007 --valor tipo=…`.
- Lo que un paso guarda con varias líneas (lo que dijo una orden lanzada dentro de una máquina) sale entero: la primera línea en la fila y el resto debajo, sangrado como las órdenes.
- Lo que ya existía sale `[ok]   vpc   vpc-0a1b2c3d · ya existía, se reutiliza`; lo que un sí/no deja fuera, `[--]   nat gateway   no se hace`.

```
$ nubeiro limpiar 7
nubeiro · academy · us-east-1 · 4712…8830 · limpiar ejecución 0007 · red pública y privada
se borra, en este orden
    1  máquina privada   aws ec2 terminate-instances --instance-ids i-0cd3ef4ab · aws ec2 wait instance-terminated …
    …
no se toca: nada que esta ejecución no haya creado
escribe 0007 para borrar: 0007
[..]   máquina privada   borrando
[ok]   máquina privada   borrado
…
[ok]   limpiada · ejecución 0007
```

Cada cosa sale una vez como `borrando`, aunque se borre con varias órdenes (terminar y esperar), y como `borrado` al acabar; con `--ordenes`, sus órdenes van debajo.

### `--json`

Para guiones y agentes. Con `--json` cada cosa es una línea JSON con su `tipo` y por la salida no sale nada más; los fallos siguen saliendo como `[ERR]` por la salida de errores y los códigos de salida no cambian. Lo admiten las órdenes que leen o ejecutan; las que borran (`limpiar`, `borrar`) no.

| Orden | Líneas |
|---|---|
| `recetas --json` | `{"tipo":"receta","nombre","titulo","grupo","modulo","origen","fuente","servicios":[…],"variantes":[{"nombre","describe"}],"describe"}`; un borrador lleva además `"borrador":true` (su `fuente` es `propia`) |
| `buscar <texto> --json` | `{"tipo":"receta"\|"pieza"\|"tipo_recurso","nombre","titulo","lanzar"}` |
| `piezas --json` | `{"tipo":"pieza","nombre","titulo","servicios":[…],"sobre","describe","fuente"}` |
| `receta <n> --en-seco --json` | una `{"tipo":"plan","numero","paso","titulo","hace","explica","ordenes":[…]}` por paso (`"manual"` en vez de `ordenes` si es a mano, y `"sugiere"` si el paso sugiere una orden) y `{"tipo":"fin","estado":"en seco","receta","contexto","region","pasos"}` |
| `receta <n> --json` · `pieza` · `seguir` | `{"tipo":"inicio",…}`, una por evento del motor (`tipo`, `paso`, `titulo`, `orden`, `texto`, `region`; el de un paso a mano, `sugiere` si lo tiene) y `{"tipo":"fin","ejecucion","estado","hechos","pasos","error","paso","arreglo":{"cambia","dice","sigue"},"parada":{"paso","manual","sugiere","sigue"}}`; `paso` y `arreglo` solo si falló; `parada`, si paró tras `--hasta` o en un paso a mano (no es un fallo: sin `error`, salida 0) |
| `ejecuciones --json` | `{"tipo":"ejecucion","numero","receta","titulo","estado","hechos","pasos","contexto","region","inicio","encargo"}` |
| `ver --json` | `{"tipo":"tipo_recurso","nombre","titulo","plural","grupo","servicio","cuenta","error"}` |
| `ver <tipo> --json` | `{"tipo":"recurso","recurso","id","nombre","columnas":{…},"ejecucion"}` |
| `ver <tipo> <id> --json` | una sola: `{"tipo":"recurso","recurso","id","nombre","campos":[{"titulo","valor","recurso"}],"listas":[…],"relacionados":[{"titulo","recurso","elementos":[{"id","nombre"}]}],"consola","ejecucion"}` |
| `encargo comprobar --json` | por cada ejecución, `{"tipo":"ejecucion","numero","receta","titulo","comprobaciones"}` (`false` en una orden libre, que no trae) y después las líneas de su `comprobar` |
| `comprobar <receta\|n> --json` | una `{"tipo":"comprobacion","estado","titulo","detalle","paso","id"}` por comprobación (`estado`: `bien`, `mal`, `a mano`, `no se puede`) y `{"tipo":"fin","bien","mal","a_mano","no_se_puede"}` |

Una clave sin dato no sale (`sobre` en una pieza que parte de cero, `ejecucion` en un recurso que no creó nubeiro). `ejecucion` es el número de la ejecución que lo creó.

`--confirmar 0007` sirve para no tener que escribirlo (scripts, agentes). Si un borrado falla, lo borrado queda apuntado y `nubeiro limpiar 0007` sigue por ahí.

## Órdenes

Con `flag` de la librería estándar y subórdenes a mano, como n_ein.

| Orden | Qué hace |
|---|---|
| `nubeiro [-once] [-vista <vista>]` | abre el inicio (o esa vista: `inicio`, `recetas`, `acciones`, `explorar`, `comprobar`, `ejecuciones`, `contexto`, `opciones`, `sistema`, `ayuda`). Sin terminal, o con `-once`, la pinta una vez, sin colores, y termina con `[terminal] vista única · sin TTY`, como n_ein |
| `nubeiro contexto [nombre] [--real sí\|no] [--temporal sí\|no] [--region r]` | lista (fijos y temporales) o cambia de contexto; marca uno como real o temporal, o le fija la región |
| `nubeiro contexto quitar <nombre>` | quita un contexto temporal: borra su perfil de AWS CLI y lo olvida |
| `nubeiro conectar [contexto] [--region r] [--ordenes]` | pega credenciales o inicia SSO, y comprueba. En modo plano lee el bloque sin eco y enseña cada línea enmascarada; con la entrada redirigida, la lee entera |
| `nubeiro buscar <texto…> [--json]` | busca a la vez en recetas (también en lo que hacen sus pasos), acciones y tipos de recurso, sin mirar tildes ni mayúsculas y con las palabras de la consola del proveedor (`palabras` en `proveedor.yaml`: «target group» encuentra «grupo de destino»). Cada línea dice cómo lanzarlo. Sin nada, lo dice y sale con 0. En la pantalla, `f` busca igual |
| `nubeiro recetas [--por tema\|modulo\|servicio] [--json]` | lista las recetas agrupadas (por tema si no se dice): nombre, título, servicios (`VPC · EC2`), variantes, origen y `[serie]`, `[propia]` o `[borrador]`. Cada receta sale una vez; por servicio, bajo el primero de los suyos |
| `nubeiro receta <nombre>` | valores, confirmación y ejecución |
| `nubeiro receta leer\|editar\|nueva\|comprobar\|guion <nombre>` | la receta como documento, en el editor, plantilla nueva, validación, o guion de bash |
| `nubeiro receta comprobar` | sin nombre, valida todo el catálogo, de serie y propio |
| `nubeiro receta fijar <nombre>` | pasa un borrador, con sus ficheros, a `~/.config/nubeiro/aws/recetas/`: `[ok]   fijada   <carpeta> · ya está con las demás`. `YA_FIJADA` si no es un borrador, `DE_SERIE` si es de serie, `NO_EXISTE` si no hay ninguna |
| `nubeiro receta quitar <nombre>` | borra la carpeta de una receta tuya, borrador o fijada, y sus variantes guardadas: `[ok]   quitada   <carpeta>`. No toca la cuenta ni pregunta: el nombre va escrito. Si era tu copia de una de serie, vuelve la de serie y sus variantes se quedan. También quita la carpeta de un borrador que el catálogo no usa, porque no se lee o porque ya hay una receta con su nombre (`· no se usaba`). `DE_SERIE` con una de serie; `TIENE_EJECUCIONES` si una ejecución suya está en marcha, a medias o hecha sin limpiar, con la orden que la limpia |
| `nubeiro receta hoja <nombre>` | escribe la hoja de valores de una receta o pieza, con `--variante` y `--valor` ya puestos; `-o fichero` |
| `nubeiro piezas` | lista las piezas por servicio, cada una una vez, bajo el primero de los suyos: nombre, título, servicios, `sobre <tipo>` y `[serie]` o `[propia]` |
| `nubeiro pieza <nombre>` | una sola operación; deja su ejecución, como una receta |
| `nubeiro entrar <máquina> [--por <máquina>] [--usuario u] [--clave f] [-- orden…]` | entra por ssh en una máquina, dicha por su nombre o su id, con el fichero de su par de claves, su usuario y su ip de ahora; con `--por`, a través de otra que sí tiene ip pública; con `-- orden`, lanza esa orden dentro y vuelve; con `--pieza <pieza> [--valor k=v]`, el guion de una pieza de máquina, y con `--guion <fichero>`, uno tuyo, los dos como root y enseñando lo que dicen. `--ordenes` enseña el `ssh`; `--en-seco` no entra. No deja ejecución |
| `nubeiro copiar <máquina> <origen>… <destino>` | copia por scp con las mismas opciones; lo que está en la máquina empieza por `:` |
| `nubeiro orden [--deshace "aws …"]… -- aws <servicio> <operación> …` | una orden libre: lanza esa orden tal cual, en el contexto y la región de siempre, y la deja como una ejecución más (apuntada, dentro del encargo abierto). Cada `--deshace` es una orden que `limpiar` lanzará para borrarla. Con las opciones de una receta. Solo lanza el programa de la nube |
| `nubeiro llega <máquina o balanceador> [--puerto n]` | por qué no llego: busca el recurso por su nombre o su id y pasa las comprobaciones de la pieza que su tipo señala (`llega` en su archivo), de fuera adentro. Lo que no cumple sale como `[ERR] :: NO_CUMPLE` con su pista de qué hacer. Solo lee. `--ordenes`, `--json` |
| `nubeiro etiquetar <tipo> <id> clave=valor\|-clave` | pone o quita una etiqueta |
| `nubeiro borrar <tipo> <id>` | borra un recurso tras escribir su nombre |
| `nubeiro coste [nombre]` | la calculadora: sin nombre lista los cálculos; con nombre pide las cantidades y calcula, con las opciones de una receta. No toca la nube ni deja ejecución |
| `nubeiro tarifa actualizar <tarifa>` | pide los precios a la nube, enseña qué cambia concepto a concepto y, tras escribir «sí» (o con `--si`), guarda la tarifa como propia en `~/.config/nubeiro/<nube>/tarifas/`; `--contexto`, `--ordenes` |
| `nubeiro enunciado <fichero\|-> [--receta r] [--variante v] [-o hoja]` | con el agente, pasa un enunciado (texto, pdf con `pdftotext`, o la entrada) a las palabras de nubeiro: una petición elige la receta y dice cómo se hace cada requisito; otra rellena su hoja de valores. Cada línea propuesta pasa por lo mismo que un `--valor`; lo que no vale se le devuelve una vez para que lo corrija y, si sigue sin valer, se queda fuera y se dice. Escribe la hoja y la orden para verla en seco. No lanza nada |
| `nubeiro receta nueva <nombre> --desde <descripción o fichero>` | el agente escribe la receta: recibe el nombre, la descripción, las piezas (con lo que piden y lo que guardan), la plantilla, una receta de ejemplo y el formato. Lo que devuelve se guarda como borrador con ese nombre y pasa por el validador; con errores, o sin esquema, `describe` o el `explica` de algún paso, se le devuelve una vez. Lo pedido queda en su carpeta (`enunciado.txt`). Sale con 1 si quedan errores; si solo le falta esquema o explicación, sale con 0 y lo dice en una fila `le falta`. No pisa una receta que ya existe ni lanza nada |
| `nubeiro pregunta <texto…>` | pregunta al agente cómo hacer algo con nubeiro; le manda la pregunta, cómo se usa nubeiro y el resumen del catálogo, y enseña lo que contesta. Sin motor elegido ni `agente` en las preferencias: `[ERR] :: SIN_AGENTE` con la orden para entrar; con motor y sin sesión, `[ERR] :: SIN_SESION` |
| `nubeiro ia [--json]` | los motores de IA: una fila por motor con si su programa está, si su sesión vale, y en el elegido «en uso» con su modelo y su esfuerzo (`de serie: opus · medium` si no se ha elegido ninguno; si se ha elegido uno, el otro lleva `(de serie)`); `[ok]` si está para preguntar, `[--]` si no |
| `nubeiro ia entrar <motor>` · `salir [motor]` | entrar deja el motor con sesión: si ya la tiene (la de n_ein), solo lo comprueba; si no, suelta la terminal al inicio de sesión de su programa, enseña la orden y, al volver, comprueba. Un motor que no se abre desde nubeiro dice dónde (`SIN_SESION`). El primero con el que se entra queda elegido. Salir cierra la sesión del que se diga o del elegido, si es de un programa suelto |
| `nubeiro ia motor <nombre>` · `modelo [<modelo>]` · `esfuerzo [<nivel>]` | elige con qué motor se pregunta; lista los modelos o los niveles del elegido (`▸` el guardado) o guarda uno. Un modelo se dice entero o con un trozo que solo tenga uno. En `pregunta`, `arreglo`, `enunciado` y `receta nueva --desde`, `--modelo` y `--esfuerzo` valen para esa sola orden |
| `nubeiro arreglo <n>` | pregunta al agente por qué falló la ejecución y cómo seguir: `causa`, `arreglo` y, si propone un valor, una fila que dice si vale para la receta y la orden `nubeiro seguir <n> --valor …`. No sigue por su cuenta |
| `nubeiro simulacros` | lista los simulacros: nombre, título, tiempo, a qué práctica se parece |
| `nubeiro simulacro <nombre> [--corregir\|--solucion]` | el enunciado, sin su solución; con `--corregir`, las comprobaciones de su receta con los valores del simulacro sobre lo que haya en la cuenta (como `comprobar`: `--json`, `--ordenes`, sale con 1 si algo no cumple); con `--solucion`, la receta en seco y la orden para que la monte nubeiro |
| `nubeiro ver [tipo] [nombre]` | explorar: lista de tipos, de recursos, o un recurso |
| `nubeiro comprobar <receta\|ejecución>` | pasa las comprobaciones |
| `nubeiro ejecuciones` | lista las ejecuciones: número, receta, cuándo (`hoy 10:42`, `ayer 18:03`), estado con pasos hechos, contexto |
| `nubeiro encargo abrir <nombre> [--etiqueta k=v]…` | abre un encargo (lo crea si es nuevo): las ejecuciones que se lancen quedan dentro, sus etiquetas se suman a las del perfil, y un valor que pide un recurso y está vacío trae el último de ese tipo que el encargo creó (`[encargo]`). La cabecera de cada ejecución lo dice: `· ejecución 0007 · encargo a1` |
| `nubeiro encargo` · `cerrar` · `ver [nombre]` | lista los encargos (`▸` el abierto), cierra el abierto, o lista las ejecuciones de uno |
| `nubeiro encargo comprobar\|guion\|limpiar [nombre]` | sobre todas sus ejecuciones: pasa sus comprobaciones; junta sus órdenes lanzadas en un guion (`-o fichero`); o las limpia de la última a la primera, tras escribir el nombre del encargo (`--confirmar <nombre>`). Sin nombre, el abierto |
| `nubeiro seguir <n>` | retoma una a medias |
| `nubeiro limpiar <n>` | borra lo que creó |
| `nubeiro opciones [<clave> [<dato>\|--quitar\|--renombrar <nombre>]] [--json]` | sin nada, todas las opciones por apartados (`// identidad`, `// etiquetas`…) con su origen; con una clave, esa; con dato, la cambia tras validarlo, tocando solo su línea del archivo. `--quitar` borra una etiqueta, un patrón o un valor por defecto; `--renombrar`, el nombre de una etiqueta o de un patrón |
| `nubeiro identidad [<nombre>\|guardar <nombre> …\|quitar <nombre>] [--json]` | lista las identidades (`▸` la que está en uso), pone una en uso, guarda una (`--alumno`, `--nombre-completo`, `--etiqueta k=v`) o la quita. `--identidad <nombre>` en cualquier orden la usa solo esa vez, y en `encargo abrir` la fija para el encargo |
| `nubeiro doctor` | aws cli, versión, sesión, reloj, carpetas y la ia elegida; y, solo si hay un contexto de emulador, que se llega a su equipo, docker allí y la versión del emulador de la imagen |
| `nubeiro emulador [estado\|arrancar\|parar\|vaciar]` | el emulador de AWS, que corre en el Mac mini del homelab y en ningún otro sitio: `arrancar` lo arranca allí por ssh, abre el túnel y deja su perfil y su contexto al día, sacando cada paso según termina (`--reconstruir` rehace la imagen); `parar` lo para y cierra el túnel; `vaciar` lo para y lo arranca vacío; sin nada, su estado. `--ordenes`, `--en-seco` |
| `nubeiro skill [--en <carpeta>]` | escribe la skill que enseña a un agente a manejar nubeiro, o la deja en `<carpeta>/nubeiro/SKILL.md`. Va dentro del ejecutable: es siempre la de esa versión |
| `nubeiro instalar\|actualizar [--canal preview\|estable] [--version v] [--en-seco] [--doctor]` | baja la versión del canal, comprueba su SHA-256 y la pone en uso; `actualizar` exige estar instalado y dice «al día» si no hay nada nuevo. `--canal` y `--version` no van juntos. `instalar` deja además AWS CLI si falta (`--solo-nubeiro` no). `--doctor` pasa el doctor al acabar, también si ya estaba al día, sin cambiar el código de salida; no va con `--en-seco` ni al instalar un programa suelto. En una terminal lo cuenta paso a paso, con el logo (`docs/distribucion.md`); sin ella, filas planas |
| `nubeiro instalar <programa> [--en-seco]` | instala solo el programa de una nube (`aws`) si falta, como usuario; si ya está, dice su versión |
| `nubeiro novedades [--canal preview\|estable] [--version v]` | las notas de las versiones publicadas después de la que está en uso, de la más nueva a la más vieja (diez como mucho); al día, las de la que está en uso; con `--version`, las de esa. Son el cuerpo de cada release |
| `nubeiro volver` | pone en uso la versión anterior |
| `nubeiro desinstalar [--todo]` | quita el programa, con el AWS CLI que instaló nubeiro; con `--todo`, también configuración y ejecuciones, tras escribir `nubeiro` (o `--confirmar nubeiro`) |

Opciones comunes: `--si`, `--valor k=v`, `--hoja f`, `--hasta paso`, `--variante`, `--ordenes`, `--explica`, `--en-seco`, `--json`, `--contexto`, `--region`, `-once`.
