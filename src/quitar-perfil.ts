import { existsSync, readFileSync, realpathSync, statSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { guardarPrivado } from './configuracion'

interface Sitio {
  archivo: string
  variable?: string
  seccion: string
  solo?: string
}

function sinSeccion(datos: Buffer, nombre: string) {
  let dentro = false, inicio = 0
  const resto: Buffer[] = []
  while (inicio < datos.length) {
    const salto = datos.indexOf(10, inicio)
    const fin = salto === -1 ? datos.length : salto + 1
    const linea = datos.subarray(inicio, fin)
    const texto = linea.toString().trim()
    if (texto.startsWith('[') && texto.endsWith(']')) dentro = texto.slice(1, -1).trim() === nombre
    if (!dentro) resto.push(linea)
    inicio = fin
  }
  return Buffer.concat(resto)
}

export function quitarPerfil(sitios: Sitio[], perfil: string, temporal: boolean) {
  const archivos = new Map<string, { original: Buffer; datos: Buffer; permisos: number }>()
  const tocados = new Set<string>()
  for (const sitio of sitios) {
    if (sitio.solo && sitio.solo !== perfil) continue
    const base = sitio.archivo.startsWith('~/') ? join(homedir(), sitio.archivo.slice(2)) : sitio.archivo
    const camino = (sitio.variable && process.env[sitio.variable]) || base
    if (!existsSync(camino)) continue
    const ruta = realpathSync(camino)
    let archivo = archivos.get(ruta)
    if (!archivo) {
      const info = statSync(ruta)
      if (!info.isFile()) throw new Error('se esperaba un archivo de perfiles')
      const original = readFileSync(ruta)
      archivo = { original, datos: original, permisos: info.mode & 0o777 }
      archivos.set(ruta, archivo)
    }
    const limpio = sinSeccion(archivo.datos, sitio.seccion.replaceAll('{perfil}', () => perfil))
    if (limpio.length !== archivo.datos.length) tocados.add(sitio.archivo)
    archivo.datos = limpio
  }
  if (tocados.size && !temporal) throw new Error('el perfil sigue en los archivos y no es temporal')
  for (const [ruta, archivo] of archivos) {
    if (archivo.datos.length === archivo.original.length) continue
    if (!readFileSync(ruta).equals(archivo.original)) throw new Error('el archivo de perfiles cambió mientras se leía')
    guardarPrivado(ruta, archivo.datos, archivo.permisos)
  }
  return [...tocados]
}
