# nubeiro · brief

Fecha: 2026-12-04 · Sustituye al brief del día 3 (ver «Lo que cambió» al final).

> En la mitología gallega, el nubeiro es quien conduce las nubes y las tormentas.

## Objetivo

Una herramienta de terminal, de Samu y para Samu, para trabajar en la nube. Monta infraestructura pidiendo solo lo que cambia, deja ver y tocar lo que ya hay, comprueba que está bien, y enseña las órdenes de AWS CLI que usa cuando se le pide.

Nace de las prácticas del máster (todo lo hecho en MP5160–MP5164 tiene que estar dentro) y sigue creciendo después: con lo que Samu aprenda, con trabajo real y con otras nubes.

## Para quién y para qué

- **En una práctica o un examen:** leer el enunciado, elegir la receta, cambiar nombres y valores, ejecutar, y sacar las capturas en la consola.
- **Estudiando:** ver qué órdenes hace cada receta y por qué, o exportarlas como guion.
- **Trabajando:** mirar qué hay en una cuenta, cambiarlo, comprobarlo y limpiarlo.
- **Desde n_ein:** un agente usa nubeiro por línea de órdenes para montar y verificar infraestructura.

## Decisiones

| # | Decisión | Quién | Dónde |
|---|---|---|---|
| 1 | AWS CLI es el motor; nada de SDK | Samu | ADR 0002 |
| 2 | Recetas, piezas y recursos en archivos editables | Samu | ADR 0003 |
| 3 | Primero completo en Omarchy; otros sitios después | Samu | ADR 0004 |
| 4 | Sin recortes por plazo: entra todo el curso | Samu | catálogo |
| 5 | Se pueden ver las órdenes y las recetas, a petición | Samu | terminal · «ver órdenes» |
| 6 | Se llama nubeiro | Samu | — |
| 7 | TypeScript compilado con Bun; hasta la 0.1.0-alpha.9, Go | Samu, 2026-12-21 | ADR 0010 |
| 8 | Una nube es un programa oficial más sus archivos; sin capa común | propuesta | ADR 0005 |
| 9 | Estilo de terminal de n_ein | Samu | terminal |
| 10 | Solo nube: Docker, Git, KVM y cron quedan fuera | Samu | «Lo que queda fuera» |
| 11 | nubeiro también estima costes, con tarifas en archivo | Samu | catálogo · receta 12 |
| 12 | La IA puede ir dentro de nubeiro, y n_ein lo maneja con una skill | Samu, 2026-12-06 | ADR 0007 · `docs/work/closed/2026-12-06-enunciados-nuevos.md` |
| 13 | Dentro de las máquinas: entrar, copiar y piezas cortas; nada más | Samu, 2026-12-06 | «Lo que queda fuera» |
| 14 | Un apartado de opciones: identidades, nombres, etiquetas y valores por defecto, sin abrir archivos | Samu, 2026-12-06 | `docs/work/closed/2026-12-06-opciones-e-ia.md` |
| 15 | La IA se elige desde opciones: entrar con la suscripción de Claude y de OpenAI, modelo y esfuerzo | Samu, 2026-12-06 | ADR 0007 |
| 16 | Las recetas se pueden construir en pantalla, pieza a pieza, y el esquema sale de los pasos | Samu, 2026-12-25 | ADR 0011 |

Decisiones de diseño menores, propuestas aquí y abiertas a cambio:

- **Por defecto no enseña órdenes.** Hace el trabajo y enseña recursos y nombres. Las órdenes aparecen al pulsar `v`, y la explicación al pulsar `?`.
- **No repite lo hecho.** Antes de crear, cada paso mira si ya existe un recurso con ese nombre; si existe, lo reutiliza y lo dice.
- **Nada se borra al fallar.** Un fallo ofrece arreglos. Deshacer es una opción que hay que pedir.
- **Borrar siempre pide confirmación** escribiendo el nombre o el número de ejecución.
- **Todo queda apuntado.** Cada ejecución guarda sus valores, los ids creados y la lista exacta de órdenes lanzadas, en un guion que se puede leer y repetir.
- **Los contextos son perfiles de AWS CLI.** nubeiro no guarda credenciales propias.
- **La región es la del contexto, salvo que un paso diga otra.** Una receta puede trabajar en dos regiones a la vez (la de MP5162 lo hace); el explorador cambia de región sin cambiar de contexto.
- **La cuenta real avisa.** En un contexto marcado como real, la línea de contexto va en amarillo y crear también pide confirmación.

## Forma

### Las cinco cosas que hace

1. **Contextos.** Elegir dónde se trabaja: Learner Lab (pegando el bloque de credenciales), la cuenta del instituto por SSO, una cuenta propia, el emulador. Comprobar quién soy y cuánto queda de sesión.
2. **Recetas y piezas.** Montar una práctica entera o una sola cosa (en la pantalla, «Recetas» y «Acciones»). Valores por defecto, patrones de nombres, variantes guardadas, validación, ejecución con reanudación.
3. **Explorar.** Ver lo que hay en la cuenta por tipo de recurso, entrar en uno, ver con qué está relacionado, y actuar sobre él: cambiarlo, etiquetarlo, pararlo, borrarlo, abrirlo en la consola.
4. **Comprobar.** Pasar las comprobaciones de una ejecución o de una receta contra lo que hay en la cuenta, aunque se haya montado a mano. Dice qué está bien, qué falta y qué no puede mirar. Exporta un informe.
5. **Enseñar.** Ver las órdenes de cualquier paso o acción, leer la explicación, ver una receta entera como documento, exportarla como guion de bash, editarla o crear una nueva.

Y una sexta, más pequeña: **estimar costes.** Cantidades por tarifas de lista, en una tabla que compara alternativas. Empieza por S3, que es lo que se hizo en MP5162; cada servicio nuevo es un archivo de tarifas.

### Flujo principal

contexto → receta → variante y valores → lo que va a pasar → ejecutar → enlaces y comprobaciones → (más tarde) explorar, cambiar, limpiar.

### Piezas del programa

```
src/nubeiro.ts         entrada y subórdenes
src/hogar.ts, opciones.ts          carpetas, perfil, preferencias, identidades y opciones
src/contextos.ts, conectar.ts      perfiles de AWS CLI, pegar credenciales, sso, identidad, caducidad
src/lanzar.ts, orden.ts            lanzar un programa, recoger JSON, traducir errores, apuntar lo lanzado
src/catalogo.ts, validar.ts        leer y validar recetas, piezas, recursos, proveedores
src/yaml.ts, jmespath.ts           los dos lectores, portados de las librerías que usaba Go
src/valores.ts, sustituir.ts       tipos, patrones de nombres, variantes, validación de CIDR
src/esquema.ts, cajas.ts           de los pasos a su esquema, y cómo se dibuja
src/montaje.ts         construir una receta conectando piezas
src/motor.ts, seguir.ts, limpiar.ts    pasos, existe, guarda, espera, seguir, limpiar
src/bloqueo.ts         que dos nubeiro no toquen a la vez la misma ejecución
src/explorar.ts        listar, detalle, relaciones, acciones
src/comprobar.ts       comprobaciones e informe
src/encargos.ts        los encargos: qué ejecuciones van juntas y cuál está abierto
src/motores.ts, preguntar.ts       los motores de ia: lanzar sus órdenes de entrar, sesión, modelos y preguntar
skills/                la skill que enseña a un agente a manejar nubeiro, dentro del ejecutable
src/terminal.ts, vista-*.ts        vistas de pantalla completa
src/plano.ts           salida línea a línea y JSON
src/entrega.ts, instalar.ts        versiones, canales, instalar, actualizar y volver; instalar AWS CLI si falta (ADR 0006)
catalogo/aws/…         los archivos que trae nubeiro, metidos en el ejecutable
catalogo/ia.yaml       los motores de ia de serie
```

### Datos

```
~/.config/nubeiro/
  perfil.yaml            quién soy, patrones, etiquetas, valores por defecto
  preferencias.yaml      cómo se comporta nubeiro (ver_ordenes: a petición | siempre; recetas_por: tema | módulo | servicio; mirar_versiones: sí | no; ia: motor, modelo y esfuerzo; agente: una orden de ia escrita a mano, o nada)
  ia.yaml                motores de ia propios, si los hay
  ia/<motor>/            la carpeta de cada motor de ia: el sitio neutro desde el que se lanza y, en openai-pi, su sesión
  contextos.yaml         contexto → perfil de AWS CLI, región, si es real, endpoint
  aws/…                  recetas, piezas, variantes y tarifas propias o editadas
~/.local/state/nubeiro/
  novedad.json           lo último que se supo de las versiones publicadas en el canal
  encargos/              un encargo por archivo, y cuál está abierto
  ejecuciones/0007/
    ejecucion.json       receta, valores, pasos con estado e ids, horas
    ordenes.sh           las órdenes lanzadas, en orden, repetibles
    ficheros/            user-data y JSON con sus sustituciones hechas
    informe.md           si se pidió
~/.local/share/nubeiro/
  versiones/<versión>/   el programa instalado: la versión en uso y la anterior
  programas/aws/         AWS CLI, si lo instaló nubeiro porque faltaba
  instalacion.json       versión en uso, canal y anterior
~/.local/bin/nubeiro     enlace a la versión en uso
~/.aws/                  las credenciales, donde las pone AWS CLI
```

### Perfil

```yaml
alumno: samuel_l
nombre_completo: Samuel-Lopez-Lopez
region: us-east-1
etiquetas:
  Owner: "{alumno}"
patrones:
  vpc: "VPC-{alumno}"
  subred: "Subred-{papel}-{alumno}"
  instancia: "EC2-{papel}-{alumno}"
  grupo-seguridad: "SG-{papel}-{alumno}"
defecto:
  tipo: t3.micro
  ami: al2023
  clave: vockey
  disco: { gib: 8, tipo: gp3 }
```

La primera vez que se usa, nubeiro crea las carpetas y escribe `perfil.yaml` y `preferencias.yaml` desde las plantillas del catálogo (`catalogo/perfil.yaml`, con `alumno` = el usuario del sistema). Después solo los escribe cuando cambias una opción (`nubeiro opciones`, o la vista de opciones): toca la línea de esa clave y conserva el resto, comentarios incluidos.

El perfil puede guardar además varias identidades (`identidades:`, cada una con su `alumno`, su `nombre_completo` y sus `etiquetas`) y decir cuál está en uso (`identidad:`); lo que una no dice se queda como arriba.

Los patrones se pueden cambiar por receta y por ejecución: los módulos usan estilos distintos (`VPC-A2`, `cloud-publica`, `ec2-web-base`).

### Dependencias

Bun; OpenTUI para la pantalla; `yaml` para editar archivos sin perder comentarios. Leer YAML y evaluar JMESPath son ports propios (ADR 0010). Fuera del programa: `aws` siempre; `docker` y `curl` para las recetas que los declaran; y para el emulador, `ssh` y `curl` aquí y `docker` en el equipo del homelab donde corre (ADR 0008).

## Horizonte

No hay fechas. El orden es de dependencia: cada bloque se apoya en los anteriores.

### v1 · completo en mi sistema

Todo lo de «Forma», con el catálogo entero de AWS del curso (`catalogo.md`), los contextos de Learner Lab, SSO y perfil existente, la pantalla completa y el modo plano.

### Después

- **Emulador:** contexto con endpoint local, arrancarlo y pararlo, y usarlo para probar recetas sin gastar lab. Ya no es «después»: es el trabajo de `docs/work/closed/2026-12-06-emulador.md`. Hecho con AWS Emulator, el oficial, corriendo en el Mac mini del homelab (`nubeiro emulador arrancar`, ADR 0008; qué recetas pasan, en `docs/emulador.md`).
- **n_ein e IA dentro:** una skill que enseñe al agente a usar nubeiro, `--json` también al leer, y nubeiro llamando a un agente para montar recetas y resolver fallos. Ya no es «después»: es el trabajo de `docs/work/closed/2026-12-06-enunciados-nuevos.md`.
- **Second brain:** informes y notas de práctica hacia el vault.
- **Otras nubes:** Google Cloud cuando el máster llegue ahí; luego las que hagan falta.
- **Fuera de casa:** pendrive, o web en el VPS hablando con el Mac mini. Sin decidir.

### Nunca

- Una capa que haga parecer iguales a las nubes.
- Un motor de reconciliación tipo Terraform. Si hace falta infraestructura declarativa, se usa OpenTofu.

## Éxito de v1

- Cada práctica de AWS del curso se puede rehacer con una receta o con piezas, en Learner Lab, y limpiarse después.
- Con los valores por defecto, la receta «red pública y privada» se monta sin escribir nada más que la confirmación.
- Elegir la variante de una práctica anterior deja el formulario con los valores de aquella práctica.
- Pulsando `v` en cualquier paso o acción se ve la orden exacta de `aws`, y copiada a la terminal hace lo mismo.
- Una receta exportada como guion se ejecuta sola con bash y AWS CLI, sin nubeiro.
- Un fallo a mitad no borra nada, y tras corregir el valor la ejecución termina sin duplicar recursos.
- Desde el explorador se puede llegar a cualquier recurso creado, cambiarle algo (una regla, una etiqueta, el tipo de instancia) y borrarlo.
- «Comprobar» sobre una infraestructura montada a mano dice qué cumple y qué no de la receta.
- La calculadora, con «coste de s3» y la variante `ud2-costes`, da las mismas cifras que el ejercicio de MP5162, y `v` enseña cada cuenta.
- Añadir una receta nueva es crear un archivo; aparece en la lista sin recompilar.
- Todo lo anterior funciona también en modo plano.

## Lo que queda fuera, a propósito

- Gestionar la configuración de las máquinas. Las recetas dejan lo de dentro hecho por user-data cuando se puede; si basta con lanzar una orden y leer lo que contesta, se hace por SSM; y si no, lo señalan como paso manual. Desde el 2026-12-06 entran, y nada más: entrar por SSH, copiar ficheros y piezas cortas que corren dentro (montar un disco, crecer el sistema de archivos).
- Las capturas y la memoria. nubeiro da enlaces e informe.
- El gasto real. Los costes de nubeiro son una estimación con precios de lista; no lee la factura.
- Las prácticas del curso que no son de nube (Docker local, compose, Git, cron, KVM, subredes a mano). Decidido por Samu el 2026-12-04: solo nube. `docker` se usa únicamente donde una receta de nube lo necesita (subir una imagen a ECR).
- El script en Python de MP5160. nubeiro exporta guiones de bash con AWS CLI, no Boto3.

## Pendiente de saber

- **`aws pricing` en Learner Lab.** El lab no deja llamarla (AccessDenied, 2026-12-05). Las tarifas se refrescan desde otro contexto (`nubeiro tarifa actualizar s3 --contexto <otro>`, la cuenta del instituto) o se mantienen a mano.
- **La práctica de MP5162** (receta 11) está sacada de la memoria entregada, sin el enunciado: falta el grupo de seguridad de las máquinas.
- **La práctica de ECS** se hizo en la cuenta del instituto (SSO, eu-north-1) porque Learner Lab no deja crear roles. La receta tiene que valer en los dos sitios; hay que confirmar en el lab qué parte funciona con `LabRole`.

## Lo que cambió respecto al día 3

El primer brief tomaba por su cuenta decisiones que eran de Samu. Corregido el día 4:

| Antes | Ahora |
|---|---|
| SDK de Go | AWS CLI |
| Recetas en código Go | Archivos editables |
| Tres recetas para el examen, congelado el día 8 | Todo el curso, sin fechas |
| No enseñar nunca órdenes | Verlas y exportarlas a petición |
| Sin explorador ni edición | Explorar, cambiar, comprobar |
| Portable y Windows desde el principio | Primero Omarchy |
| kumo | nubeiro |
| Emulador «después, quizá» | Bloque siguiente a v1 |
