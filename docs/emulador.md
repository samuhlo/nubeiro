# nubeiro · qué pasa en el emulador

Qué recetas se pueden ensayar en AWS Emulator, el emulador oficial de AWS que nubeiro arranca en el Mac mini del homelab con `nubeiro emulador arrancar` (ADR 0008), y por qué no las demás. La tabla la escribe `scripts/ensayo-emulador.sh`; lo de alrededor, a mano.

Que una receta pase aquí dice que el emulador acepta sus pasos en ese orden. No dice que AWS los acepte: el emulador no niega nada por permisos, no separa regiones y no tiene máquinas de verdad. Una receta sigue estando hecha solo cuando corrió y se limpió en una cuenta real.

<!-- ensayo:inicio · lo escribe scripts/ensayo-emulador.sh -->
Ensayo del 2026-12-06 con AWS Emulator 1.0.1046, en macmini: pasan 15 de 29 pasadas (cada receta con sus valores por defecto y con cada variante). `servidor-web` y `web-balanceada` se repasaron el 2026-12-07, tras cambiar sus pasos: sus filas son las de ese día.

| Receta · variante | Veredicto | Ejecutar | Comprobar | Limpiar | Por qué no |
| --- | --- | --- | --- | --- | --- |
| `red-publica-privada` | pasa | hecha · 48/48 | 22 bien · 2 a mano | sí |  |
| `red-publica-privada` · `lab-9-pasos` | pasa | hecha · 48/48 | 31 bien · 4 a mano | sí |  |
| `red-publica-privada` · `practica-2.5` | pasa | hecha · 48/48 | 9 bien | sí |  |
| `peering` | pasa | hecha · 27/27 | 12 bien · 1 a mano | sí |  |
| `peering` · `practica-2.6` | pasa | hecha · 27/27 | 12 bien · 1 a mano | sí |  |
| `servidor-web` | pasa | hecha · 30/30 | 4 bien · 1 a mano | sí |  |
| `servidor-web` · `practica-02` | no pasa | cortada · — | 5 bien · 2 mal · 2 a mano | sí | sigue esperando a los 240 s en «agrandar la raíz por dentro · la máquina está en ssm» |
| `servidor-web` · `a1` | no pasa | a medias · 20/30 | 10 bien · 4 mal · 1 a mano | sí | paso «copia_disco2»: Invalid value '/dev/sdf' for blockDeviceMapping.deviceName. The instance 'i-036aa4c2f7c82a6a0' holds no volume at that device |
| `web-balanceada` | pasa | hecha · 32/32 | 23 bien · 2 a mano | sí |  |
| `web-balanceada` · `practica-03` | pasa | hecha · 32/32 | 22 bien · 2 a mano | sí |  |
| `web-balanceada` · `practica-05` | pasa | hecha · 32/32 | 14 bien · 2 a mano | sí |  |
| `web-balanceada` · `a2` | no pasa | cortada · — | 23 bien · 3 a mano | sí | sigue esperando a los 240 s en «prueba de carga · las máquinas del grupo están en ssm» |
| `windows-rdp` | no pasa | a medias · 5/7 | 4 bien · 1 mal · 1 a mano | sí | paso «maquina»: The following aliases are invalid: /aws/service/ami-windows-latest/Windows_Server-2025-English-Full-Base |
| `windows-rdp` · `acmecorp` | no pasa | a medias · 5/7 | 4 bien · 1 mal · 1 a mano | sí | paso «maquina»: The following aliases are invalid: /aws/service/ami-windows-latest/Windows_Server-2025-English-Full-Base |
| `fargate` | no pasa | a medias · 7/20 | 5 bien · 2 mal | sí | paso «imagen»: aquí no se lanza «docker»: el registro de imágenes sería el de aws de verdad, no el del emulador |
| `fargate` · `ud3-pi` | no pasa | a medias · 7/20 | 5 bien · 5 mal · 1 a mano | sí | paso «imagen»: aquí no se lanza «docker»: el registro de imágenes sería el de aws de verdad, no el del emulador |
| `lotes` | no pasa | a medias · 6/11 | 5 bien · 1 mal | sí | paso «trabajo»: la espera terminó en «FAILED» |
| `lotes` · `t01` | no pasa | a medias · 6/11 | 5 bien · 1 mal | sí | paso «trabajo»: la espera terminó en «FAILED» |
| `lotes` · `t02` | no pasa | a medias · 6/11 | 5 bien · 3 mal · 1 a mano | sí | paso «trabajo»: la espera terminó en «FAILED» |
| `lotes` · `t03` | no pasa | a medias · 6/11 | 5 bien · 2 mal | sí | paso «trabajo»: la espera terminó en «FAILED» |
| `bucket` | pasa | hecha · 3/3 | 3 bien | sí |  |
| `dos-regiones` | no pasa | cortada · — | 34 bien · 3 mal · 1 a mano | sí | sigue esperando a los 240 s en «la réplica llega a la región b» |
| `dos-regiones` · `ud2-mrap` | no pasa | cortada · — | 34 bien · 3 mal · 1 a mano | sí | sigue esperando a los 240 s en «la réplica llega a la región b» |
| `bucket-compartido` | no pasa | hecha · 5/5 | 3 bien · 2 mal · 3 a mano | sí | no cumple: hay imágenes en images/ (es «» y se esperaba «true»); el correo confirmó la suscripción (es «false» y se esperaba «true») |
| `web-estatica` | pasa | hecha · 11/11 | 13 bien · 3 a mano | sí |  |
| `presupuesto` | pasa | hecha · 2/2 | 3 bien · 1 a mano | sí |  |
| `presupuesto` · `acmecorp` | pasa | hecha · 2/2 | 3 bien · 1 a mano | sí |  |
| `etiquetar` | pasa | hecha · 5/5 | 2 bien | sí |  |
| `etiquetar` · `ud4` | pasa | hecha · 5/5 | 2 bien | sí |  |
<!-- ensayo:fin -->

## Cómo se lee

- Una **pasada** es una receta con sus valores por defecto o con una variante, de punta a punta: en seco, ejecutar, comprobar y limpiar, con el emulador recién vaciado.
- **Pasa** si se ejecuta entera, comprobar no da ningún «mal» y limpiar lo borra todo.
- **A mano**, en comprobar, es lo que ya era a mano en el lab más lo que pide una web o una sesión: en el emulador esas órdenes no se lanzan, porque sus direcciones son inventadas y en internet son de otro.
- Lo «a mano» que manda entrar en una máquina tampoco se puede hacer aquí: no hay máquina, y la IP que sale en la instrucción es inventada.
- **Cortada** es una pasada que a los cuatro minutos seguía esperando. En el emulador lo que termina, termina en segundos: lo que espera más, espera algo que el emulador no hace.
- El ensayo da hecho lo que una receta pide y sus valores no crean: un correo para `presupuesto` y `bucket-compartido`, dos VPC para `peering` y `etiquetar`, y las carpetas con la web y las imágenes de `web-estatica` y `bucket-compartido`.

## Por qué no pasan

### Por el emulador

- **Lo de dentro de una máquina.** No hay máquina: el agente de Systems Manager nunca se registra, y la receta se queda esperando a que «la máquina esté en ssm». Afecta a `servidor-web · practica-02` (agrandar el disco por dentro) y a `web-balanceada · a2` (la prueba de carga). Hasta ese paso, todo lo anterior pasa. Por lo mismo, las comprobaciones que miran dentro por Systems Manager (el disco montado, el sistema de archivos agrandado) salen «mal» aquí: en `servidor-web · a1` son dos de las cuatro.
- **Los trabajos de Batch no corren.** El entorno, la cola y la definición se crean; el trabajo enviado acaba en `FAILED` porque no hay contenedor que lo ejecute. Afecta a `lotes` y a sus tres variantes.
- **docker no se lanza.** Subir la imagen iría al registro de AWS de verdad, así que el paso se niega con `NO_SE_LANZA`. Afecta a `fargate`; lo anterior (repositorio, clúster, EFS) pasa.
- **Falta la imagen de Windows Server 2025.** De los parámetros públicos de Windows el emulador solo trae el de 2022. Afecta a `windows-rdp`.
- **La réplica entre regiones no llega.** El emulador no separa regiones ni mueve objetos de un bucket a otro, y la receta espera a que «la réplica llegue a la región b». Afecta a `dos-regiones`; después vendría el punto de acceso multirregión, que es S3 Control y tampoco llega al emulador.
- **La imagen de una máquina no recoge su segundo disco.** En el lab la AMI lleva también el disco añadido (la receta lo dice, visto con `a1`); en el emulador la copia lanzada desde ella no lo tiene, y el paso que lo cambia falla. Afecta a `servidor-web · a1`, en el paso 20 de 30.
- **Listar un bucket no trae la cuenta de objetos, y nadie confirma un correo.** La respuesta de `list-objects-v2` llega sin `KeyCount`, que es lo que mira «hay imágenes en images/» (las imágenes están); y la suscripción de SNS se queda pendiente porque no sale ningún correo que confirmar. Afecta a `bucket-compartido`, que se ejecuta entera y solo falla en esas dos comprobaciones.

## Lo que no se ha ensayado

- Las piezas sueltas, salvo las que usan las recetas de arriba y las de IAM, que el Learner Lab no deja probar: `iam-usuario-crear`, `iam-grupo-crear`, `iam-usuario-a-grupo`, `iam-politica-a-grupo` y `rol-tarea-crear` se hicieron aquí el 2026-12-07, se vieron en el explorador y se limpiaron. El emulador no niega nada por permisos.
- De los simulacros, solo `red-con-bastion`, a mano: montado con lo que dice su `--solucion`, `--corregir` da 26 bien y 3 a mano. Los otros dos son al estilo de A1 y A2, las variantes que arriba no pasan.
- Las recetas grandes no han pasado de su tope de memoria: las 29 pasadas corrieron en el Mac mini con 1 GiB. El mismo ensayo con el emulador en main-pc (x86_64, 2 GiB) dio los mismos veredictos.
