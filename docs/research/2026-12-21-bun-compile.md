# Bun 1.5 y nubeiro: ¿compensa pasar de Go a TypeScript?

21 de diciembre de 2026 · Código observado: `fa9e99e` · Investigación, no cambio del [ADR 0001](../adr/0001-go.md).

**Para un proyecto nuevo de terminal de Samu empezaría probando TypeScript con Bun. Para nubeiro mantendría Go de momento.** La diferencia es lo que ya está construido y probado. El mejor argumento para cambiar es que Samu pueda mantener y extender el programa con más facilidad en su idioma principal. La compilación anticipada elimina parte del coste de elegirlo, pero no demuestra que compense la mudanza.

## Qué cambió realmente

[Bun 1.5.0](https://github.com/oven-sh/bun/releases/tag/bun-v1.5.0) se publicó el 18 de diciembre. La [tarjeta](https://bun.com/#tool-compile) anuncia `bun compile`, abreviatura de `bun build --compile --aot`. No es simplemente otra forma de empaquetar:

- [El ejecutable anterior](https://bun.com/docs/compiler/executables) ya permitía repartir un archivo sin instalar Bun. Con `bun compile --no-aot` el código se ejecuta con el compilador en tiempo de ejecución (JIT). Admite compilación cruzada.
- [El nuevo compilador](https://bun.com/docs/compiler/aot) analiza los tipos y las llamadas, genera código máquina para las funciones alcanzables, incluidas las de paquetes npm, y lo une a una copia del entorno de ejecución de Bun sin JIT. No convierte TypeScript en Go ni elimina el entorno de ejecución. Solo genera para la plataforma donde compila. La documentación lo marca como **experimental**, igual que [el recorte `--trim`](https://bun.com/docs/compiler/size).
- El compilador puede optimizar accesos cuando conoce la forma de los objetos. No siempre puede demostrarla al leer JSON o YAML. `bun compile --explain` sirve para localizar esos casos. No usaría la compilación como única comprobación: por defecto deja fuera funciones no alcanzadas y no verifica tipos de JavaScript. Probaría `bun check`, `bun test` y `bun test --aot`, además del ejecutable final. [Comprobaciones y excepciones](https://bun.com/docs/compiler/aot#type-errors-stop-the-build).
- [Compatibilidad](https://bun.com/docs/compiler/compatibility): cambian, entre otras cosas, la modificación de objetos integrados, el código generado a partir de cadenas y la resolución de archivos. Importar datos no los convierte en rutas legibles por `aws` u otro proceso. Hay que probar fuera del árbol de fuentes. [Recorte](https://bun.com/docs/compiler/size): usar código nativo puede impedir que se eliminen partes del entorno. No extrapolar el tamaño de una prueba mínima a una aplicación con pantalla completa.

El [anuncio y las medidas de Bun](https://bun.com/1.5) ofrecen una referencia más cercana que Express: en Claude Code 2.1.339 declaran un 40 % menos de memoria y CPU, un arranque un 20 % más rápido y un binario un 22 % menor. Comparan sesiones de versiones distintas frente a Bun con JIT, no frente a Go. En Express los 22 frente a 78 ms son hasta la primera respuesta HTTP. Son evidencia a favor de probar AOT en aplicaciones que ya usan Bun, no una estimación del ahorro de nubeiro.

## Prueba local: separar el lenguaje del compilador

Linux x86-64, Ryzen 7 7800X3D, Go 1.27.5, Bun 1.5.0 de mise (no el 1.3.14 que aparecía primero en `PATH`). Dos programas temporales equivalentes, uno en Go y otro en TypeScript compilado de tres maneras. Sin red, cuenta, emulador ni instalación. Medianas en ms, salvo las columnas de tamaño y memoria. MiB sin comprimir.

| Programa de prueba | Archivo (MiB) | Imprimir `v1` | 10 procesos y JSON | 172 YAML | Pico RSS con YAML (MiB) |
|---|---:|---:|---:|---:|---:|
| Go | 3,58 | 1,15 | 6,10 | 18,66 | 10,79 |
| Bun JIT | 154,44 | 2,48 | 7,34 | 8,53 | 23,71 |
| Bun AOT | 69,54 | 2,34 | 7,14 | 8,05 | 22,22 |
| Bun AOT con `--trim` | 38,41 | 2,29 | 7,07 | 8,12 | 21,58 |

Cómo repetir la comparación:

1. En `fa9e99e`, tomar en orden `git ls-files 'catalogo/*.yaml'` (172 archivos, 387 859 bytes originales). Incluir el mismo array JSON de textos UTF-8 en ambos programas, con `go:embed` e importación `with {type:'text'}`. No leer del disco en la prueba. Cada programa tiene las tres rutas, elegidas por argumento.
2. En la primera imprimir una línea fija sin analizar datos. En la segunda lanzar diez veces en serie `/usr/bin/printf` con argumentos `%s` y `{"id":"abc"}`, sin intérprete de órdenes, comprobar la salida del proceso, decodificar JSON e imprimir `id`. Usar `exec.Command(...).Output()` y `Bun.spawnSync`. En la tercera decodificar el array, analizar cada texto con `go.yaml.in/yaml/v3` 3.0.6 a `any` o con `Bun.YAML.parse`, conservar los resultados e imprimir el número de documentos. No hay validación de recetas ni construcción de índices.
3. `CGO_ENABLED=0 go build -trimpath -ldflags '-s -w'` y `bun compile` con `--no-aot`, sin opciones y con `--trim`. Ejecutar desde otra carpeta con `HOME` vacío y `PATH=/usr/bin`. Cronometrar cada proceso de principio a fin con `perf_counter_ns` y `subprocess.check_output`, alternando el orden al azar, tres rondas de calentamiento y 31 medidas por caso. Para RSS, otras 11 ejecuciones por caso con `fork`, `execv` y `wait4` desde C, mediana de `ru_maxrss`. No es un arranque con caché de disco fría ni una prueba de sesiones largas.
4. Comparar además los documentos serializados a JSON y decodificados. En los tres Bun solo difirió `fecha` de [la tarifa de S3](../../catalogo/aws/tarifas/s3.yaml): `2026-12-04`, frente a `2026-12-04T00:00:00Z` en Go genérico. El [tipo real de Go](../../internal/archivo/receta.go) es `string` y [su prueba](../../internal/archivo/receta_test.go) espera la fecha corta. **No es un fallo de nubeiro**. Es una razón para comparar los valores que usa el programa, no solo si el analizador acepta el archivo.

**Lectura:** el gran ahorro de AOT aquí es el tamaño frente a Bun JIT. La mayor parte de la ventaja en YAML ya existe con JIT; se comparan bibliotecas y representaciones distintas. Las décimas entre variantes de Bun no justifican elegir una. En un programa corto no vi una ventaja de arranque o de lanzamiento de procesos sobre Go. No medí AWS CLI ni la red: [cada operación sigue siendo un proceso externo](../adr/0002-aws-cli.md).

Como referencia aparte, el **nubeiro completo** compilado con los mismos ajustes de Go pesó **12,21 MiB** y `nubeiro version` tardó **40,39 ms** de mediana, 16,01 MiB de pico RSS. No hace el mismo trabajo que imprimir `v1`: en [main.go](../../cmd/nubeiro/main.go), `main` llama a `proveedores()` y después `conGuardia` vuelve a llamar a `proveedores()`. Cada llamada pasa por `catalogo()` y [archivo.Cargar](../../internal/archivo/catalogo.go) antes de despachar `version`. Mediría el efecto de evitar esa doble lectura en el arranque y de resolver la versión sin catálogo. No atribuyo los 40 ms enteros a ese trabajo. No conservaría una copia indefinidamente: las recetas propias pueden cambiar durante la sesión.

## Qué hay que volver a demostrar si se cambia

En `fa9e99e`, `git ls-files '*.go'` y `wc -l` dan 32 847 líneas en 109 archivos fuera de pruebas y 20 995 en 88 archivos de prueba. Hay 658 declaraciones `func Test…`. Solo [cmd/nubeiro](../../cmd/nubeiro) e [internal/pantalla](../../internal/pantalla) suman 17 254 líneas fuera de pruebas. Los recuentos orientan sobre la superficie, no estiman horas. El [catálogo](../../catalogo) se puede conservar como datos; las pruebas Go de interfaces internas no se trasladan solas.

| Parte | Qué aprovechar y qué comprobar |
|---|---|
| Catálogo y opciones | [Bun.YAML](https://bun.com/docs/runtime/yaml) permite leer el catálogo. Validar entradas externas al cargarlas, respetar la prioridad de las propias y conservar comentarios y formato al tocar una clave, como [archivo.Poner](../../internal/archivo/editar.go). Contrastar expresiones JMESPath con el motor actual, no solo con ejemplos sencillos. |
| Órdenes y estado | [Bun.spawn](https://bun.com/docs/runtime/child-process) ofrece argumentos, flujos y cancelación. Pedir `stderr` explícitamente. Reproducir el [lanzador](../../internal/orden/lanzar.go), interrupciones, órdenes parcialmente fallidas, [seguir y limpiar en orden inverso](../../internal/ejecucion/seguir_test.go) con ejecuciones antiguas. Un error aquí puede dejar recursos de pago o borrar los equivocados. |
| Seguridad y agentes | Misma negativa antes de crear el proceso si falla el [guardia del emulador](../adr/0008-el-emulador-es-un-contexto.md), misma separación de perfiles, sin registrar secretos. Comparar bytes de salida, errores, códigos 0/1/2 y JSON por línea de [la CLI](../../cmd/nubeiro/main.go) consumida por [agentes](../../skills/nubeiro/SKILL.md). |
| Pantalla completa | No hay traducción directa de Bubble Tea y Lip Gloss. [OpenTUI](https://github.com/anomalyco/opentui) ofrece una vía TypeScript, pero el motor gráfico es Zig con API C. Probar el binario AOT empaquetado con esa dependencia, teclado, caracteres anchos, redimensionado, editor externo y restauración de la terminal al interrumpir. No se ha verificado esa combinación. |
| Entrega | `file` mostró Go estático y los tres Bun dinámicos; `readelf -d` confirmó dependencias de Linux como `libc.so.6` y `libm.so.6` en el recortado. Un archivo no equivale a enlazado estático. [Hoy se construyen ambos destinos en Linux](../../scripts/build-release.sh). AOT exige construir también en macOS arm64; [ya hay un ejecutor Mac para comprobar](../../.github/workflows/candidate.yml). Conservar la [candidata](../distribucion.md), comprobación, actualización y vuelta atrás. El [instalador descarga dos binarios](../adr/0006-instalador.md) en una instalación nueva. |

## Decisión que propondría

1. **Si lo que molesta es la espera**, medir y mejorar el arranque Go antes de plantear un cambio de lenguaje. En una aplicación que ya es TypeScript probaría AOT y JIT sobre el mismo código; ese experimento es mucho más barato que reescribir.
2. **Si lo que cuesta es desarrollar en Go**, probar aparte una sección vertical: `recetas --json` con catálogo de serie y propio, una lista interactiva con ficha, y una consulta cancelable a [aws-falso](../../tests/aws-falso/aws). Mismo conjunto de entradas válidas y erróneas en los dos programas. Ejecutar fuera del repositorio en Linux y Mac, sin Bun instalado en el destino. Medir también cuánto cuesta añadir el mismo cambio y sus pruebas en ambos lenguajes. Esa es la ventaja personal que ningún dato de Express puede medir.
3. **Solo plantearía migrar** si la pantalla y el reparto funcionan, el tamaño resulta aceptable y la mejora al mantenerlo es clara. Primero equivalencia desde fuera; después, ensayos de interrupción, reanudación, limpieza y vuelta a la versión Go sobre copias de estado. No haría que dos motores escribiesen sobre las mismas ejecuciones ni mantendría dos instalaciones permanentes. Si solo falla AOT, probar el mismo TypeScript con JIT para aislar la causa.

Quedan sin medir macOS, la pantalla, el coste de mantenimiento y una receta completa. No se ejecutó nada en AWS ni en el emulador. Las páginas de documentación enlazadas son vivas; las medidas y las limitaciones anotadas corresponden a la consulta del 21 de diciembre de 2026.
