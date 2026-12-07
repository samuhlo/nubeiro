# 0002 · AWS CLI es el motor

Fecha: 2026-12-04 · Estado: en vigor · Decide: Samu · Sustituye a la propuesta anterior de usar el SDK

## Decisión

Todo lo que nubeiro hace en AWS lo hace lanzando `aws …`. No usa el SDK.

## Por qué

- **Es lo que Samu estudia.** El curso enseña AWS CLI. Una herramienta montada sobre el SDK escondería justo lo que hay que aprender.
- **Se puede enseñar.** Cada paso es una orden real que nubeiro puede mostrar, explicar y exportar como guion. Con el SDK habría que inventarse una «orden equivalente».
- **Lo que hace nubeiro se puede repetir a mano**, copiando la orden a la terminal.
- **Vale para otras nubes.** `gcloud` y `az` funcionan igual: un programa oficial que recibe argumentos y devuelve JSON. Ver ADR 0005.
- **Contextos gratis.** Perfiles, SSO, región y emulador (`--endpoint-url`) ya los resuelve AWS CLI.

## Cómo se usa

- nubeiro añade siempre `--profile`, `--region`, `--output json` y `--no-cli-pager`. La receta no los escribe. Lo que se añade, y cómo se leen los errores, lo dice `catalogo/aws/proveedor.yaml` (`anade`, `errores`); el motor no lo sabe.
- Los datos de salida se extraen con expresiones JMESPath, las mismas de `--query`.
- Las esperas son `aws … wait …`.
- Los errores se leen del código de salida y del texto de error de AWS CLI, que incluye el código (`UnauthorizedOperation`, `InvalidSubnet.Conflict`…).
- `nubeiro doctor` comprueba que `aws` está instalado y su versión (hoy 2.37.9 en esta máquina).
- Quitar un perfil es la excepción (2026-12-07): AWS CLI no tiene orden para borrar uno. Al quitar un contexto temporal, nubeiro quita la sección de ese perfil de `~/.aws/credentials` y de `~/.aws/config`, que `proveedor.yaml` declara en `contextos.quitar`. No es una operación en la nube y es lo único que nubeiro escribe en `~/.aws` sin pasar por `aws`.

## Coste asumido

- nubeiro necesita AWS CLI instalado donde corra. En el sistema de Samu ya lo está. En otros equipos lo instala `nubeiro instalar` cuando falta (ADR 0006, «Después», 2026-12-06).
- Lanzar un proceso por orden es más lento que una llamada directa. Frente a lo que tarda AWS en crear un recurso, no se nota.
