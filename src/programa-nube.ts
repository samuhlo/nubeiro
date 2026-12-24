// =============================================================================
// [FLOW] EL PROGRAMA DE LA NUBE
// nubeiro instala el programa oficial de la nube cuando falta: como usuario, sin sudo, en
// su propia raíz y con los enlaces junto al de nubeiro. Cómo se instala lo dice
// proveedor.yaml (instalacion). La descarga se fía de HTTPS y del servidor que declara el
// proveedor: no publica una suma que comparar.
//
//   <raíz>/programas/<programa>/   lo instalado
//   <enlaces>/<programa>           enlace que deja su instalador
// =============================================================================

import { existsSync, mkdirSync, rmSync, unlinkSync, writeFileSync } from 'node:fs'
import { basename, dirname, join } from 'node:path'
import { instalacionNube, programa } from './catalogo'
import { bajar, enArea, enlaceDentro, enlacesHacia, falla, plataforma } from './entrega'
import { enlaces, raiz } from './hogar'
import { hayPrograma, lanzar, ProgramaAusente } from './lanzar'
import { partir } from './orden'
import { descomprimir } from './zip'

const como = instalacionNube[plataforma] ?? {}
// MOTIVO -> La otra base permite probar la instalación contra un servidor de este equipo.
const base = process.env.NUBEIRO_PROGRAMAS_BASE_URL
export const descargaNube = base && como.descarga ? `${base.replace(/\/+$/, '')}/${basename(como.descarga)}` : como.descarga ?? ''
const enlace = join(enlaces, programa), programas = join(raiz, 'programas'), carpeta = join(programas, programa)

// Ni en el PATH ni junto al enlace de nubeiro.
export const faltaPrograma = () => !hayPrograma(programa) && !existsSync(enlace)

const noSale = (razon: string) => falla('PROGRAMA_NO_SE_INSTALA', razon)

// Lo instala y devuelve el enlace que queda. Si algo falla, no deja nada a medias.
export async function instalarPrograma() {
  if (!descargaNube || !como.ordenes?.length) noSale(`nubeiro no sabe instalar ${programa} en ${plataforma}; instálalo a mano`)
  const { existe, propio } = enlaceDentro(enlace, programas)
  // GUARD -> Un programa puesto por otro camino no se pisa.
  if (existe && !propio) falla('ENLACE_AJENO', `${enlace} no lo puso nubeiro; quítalo o muévelo y repite`)
  // Lo que dejó una instalación anterior, entera o a medias, es de nubeiro.
  const limpiar = () => { enlacesHacia(carpeta).forEach(e => unlinkSync(e)); rmSync(carpeta, { recursive: true, force: true }) }
  limpiar()
  mkdirSync(dirname(carpeta), { recursive: true })
  await enArea(async area => {
    let descarga = join(area, basename(descargaNube))
    await bajar(descargaNube, descarga)
    if (descarga.endsWith('.zip')) {
      const sacado = join(area, 'descomprimido')
      try { descomprimir(descarga, sacado) } catch (e) { noSale(`lo descargado de ${descargaNube} no se puede descomprimir: ${(e as Error).message}`) }
      descarga = sacado
    }
    const datos: Record<string, string> = { descarga, carpeta, enlaces, fichero: join(area, 'fichero') }
    const cambiar = (texto: string) => texto.replace(/\{(descarga|carpeta|enlaces|fichero)\}/g, (_, k) => datos[k])
    if (como.escribe) writeFileSync(datos.fichero, cambiar(como.escribe), { mode: 0o600 })
    mkdirSync(enlaces, { recursive: true })
    try {
      for (const linea of como.ordenes!) await correr(linea, cambiar)
      if (!enlaceDentro(enlace, programas).propio) noSale(`el instalador de ${programa} terminó sin dejar ${enlace}`)
    } catch (e) { limpiar(); throw e }
  })
  return enlace
}

async function correr(linea: string, cambiar: (texto: string) => string) {
  let args: string[] = []
  // MOTIVO -> Se parte antes de cambiar: una ruta con espacios es un solo argumento.
  try { args = partir(linea).map(cambiar) } catch { /* se dice debajo */ }
  if (!args.length) noSale(`la orden «${linea}» del proveedor no se entiende`)
  const nombre = basename(args[0]), ultima = (texto: string) => texto.trim().split('\n').at(-1)!.trim()
  const r = await lanzar({ args }, AbortSignal.timeout(600_000))
    .catch(e => noSale(`${nombre}: ${e instanceof ProgramaAusente ? `exec: "${args[0]}": executable file not found in $PATH` : (e as Error).message}`))
  if (r.codigo) noSale(`${nombre}: ${ultima(r.error) || ultima(r.salida) || (r.codigo < 0 ? 'signal: killed' : `exit status ${r.codigo}`)}`)
}
