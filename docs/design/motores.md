# nubeiro · formato de los motores de IA

Con qué programas de IA puede preguntar nubeiro, y con qué órdenes. La decisión y sus razones están en el ADR 0007; aquí, la forma del archivo.

Va aparte de `recetas.md` a propósito: ese documento entero se le da al agente cuando escribe una receta, y esto no le hace falta.

Fuera de la carpeta de cada nube, `ia.yaml` dice con qué programas de IA puede preguntar nubeiro. Los de serie van en `catalogo/ia.yaml`; uno propio con el mismo nombre en `~/.config/nubeiro/ia.yaml` gana entero, y uno con otro nombre se suma.

```yaml
motores:
  claude:
    titulo: Claude, con la sesión de n_ein
    programa: nein
    por: n_ein
    entrar: nein -project {carpeta} -runtime claude -- auth login
    sesion:
      orden: nein -project {carpeta} -runtime claude -- auth status --json
      vale: loggedIn
      dice: subscriptionType
    modelos:
      lista: [fable, opus, sonnet, haiku]
    esfuerzos: [low, medium, high, xhigh, max]
    pregunta: nein -project {carpeta} -runtime claude -- -p --tools "" --no-session-persistence
    con_modelo: --model {modelo}
    con_esfuerzo: --effort {esfuerzo}
    de_serie: { modelo: opus, esfuerzo: medium }
```

| Clave | Qué es |
|---|---|
| `programa` | el programa que tiene que estar instalado. Obligatoria |
| `por` | a través de qué programa va, cuando usa la sesión de otro y no una suya (`n_ein`). Los motores con el mismo `por` salen juntos y primero, bajo `por n_ein`, en `nubeiro ia` y en la lista de opciones; los que no lo llevan salen después, como `sueltos`. Solo agrupa: no cambia ninguna orden |
| `pregunta` | la orden que recibe la petición por la entrada y contesta por la salida, sin herramientas. Obligatoria |
| `con_modelo` · `con_esfuerzo` | lo que se añade a `pregunta` cuando hay modelo o esfuerzo elegidos. Sin `con_esfuerzo`, el motor no tiene esfuerzo que elegir |
| `entrar` · `salir` | abren y cierran la sesión con la cuenta. `entrar` va a la terminal: abre el navegador o pide un código, y solo se lanza si la sesión no vale. Sin `salir`, la sesión no se cierra desde nubeiro (es de otro programa) |
| `como_entrar` | cómo se entra cuando no hay orden que lanzar: la sesión se abre dentro de otro programa. Es lo que se dice cuando falta |
| `sesion.orden` | la orden que dice si la sesión vale. Sin ella, se da por buena |
| `sesion.vale` | expresión JMESPath sobre el JSON que contesta: verdadera si hay sesión |
| `sesion.contiene` | expresión regular que tiene que casar con lo que contesta la orden, cuando no es JSON. Sin `vale` ni `contiene`, basta con que la orden termine bien |
| `sesion.dice` | expresión JMESPath con algo que enseñar de la sesión (el plan) |
| `modelos.lista` | los modelos, escritos: alias del programa. Con una lista escrita vale además cualquier nombre entero |
| `modelos.orden` | la orden que los lista, uno por línea; `modelos.columna` dice en qué columna va el nombre (1 si no se dice) y `modelos.solo`, una expresión regular, qué líneas se quedan |
| `esfuerzos` | los niveles que admite, de menos a más |
| `de_serie` | `modelo` y `esfuerzo` con los que se pregunta mientras no se elija otro; el esfuerzo tiene que ser uno de `esfuerzos`. Sin esto, decide el programa. Manda, por este orden: lo de la orden (`--modelo`, `--esfuerzo`), lo elegido en las preferencias y lo de serie |
| `titulo` | cómo se presenta |

En las órdenes, `{carpeta}` es la carpeta del motor en la configuración de nubeiro (`~/.config/nubeiro/ia/<motor>`): un sitio neutro desde el que lanzar el programa, o donde guarda su sesión el que no usa la suya de siempre. Se crea, solo para su dueño, al lanzar una orden que la nombra. `{modelo}` y `{esfuerzo}` son los elegidos. Se sustituyen después de partir la orden: una carpeta con espacios sigue siendo un solo argumento.
