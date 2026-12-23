import { chmodSync, existsSync, mkdirSync, realpathSync, renameSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { userInfo } from 'node:os'
import { join } from 'node:path'
import { decodificar, leerTexto, libre, mapa } from './decodificar'
import { poner, quitar, renombrar } from './editar-yaml'
import { formatos } from './formato'
import perfil from '../catalogo/perfil.yaml' with { type: 'text' }
import preferencias from '../catalogo/preferencias.yaml' with { type: 'text' }
import { configuracion, estado } from './hogar'

const plantillas = { perfil: String(perfil).replace('{usuario}', userInfo().username), preferencias: String(preferencias) }
export class NoSeCambia extends Error {}

export type Archivo = keyof typeof plantillas
export type Cambio = { ruta: string[]; dato?: string; nuevo?: string }

export function prepararHogar() {
  for (const dir of [configuracion, join(estado, 'ejecuciones')]) mkdirSync(dir, { recursive: true, mode: 0o700 })
  for (const [nombre, datos] of Object.entries(plantillas)) {
    try {
      writeFileSync(join(configuracion, nombre + '.yaml'), datos, { flag: 'wx', mode: 0o600 })
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code !== 'EEXIST') throw e
    }
  }
}

// Lee y comprueba un archivo. «datos» es lo escrito tal cual, para saber qué
// claves están puestas.
function revisar(archivo: Archivo, texto: string) {
  const leido = decodificar(texto, formatos[archivo])
  if (archivo === 'perfil' && !leido.alumno?.trim()) throw new Error('falta «alumno», que es la base de los nombres')
  if (archivo === 'preferencias') {
    leido.ver_ordenes ||= 'a petición'
    leido.recetas_por ||= 'tema'
    if (!['a petición', 'siempre'].includes(leido.ver_ordenes)) throw new Error(`ver_ordenes «${leido.ver_ordenes}» no vale; es «a petición» o «siempre»`)
    if (leido.recetas_por === 'modulo') leido.recetas_por = 'módulo'
    if (!['tema', 'módulo', 'servicio'].includes(leido.recetas_por)) throw new Error(`recetas_por «${leido.recetas_por}» no vale; es «tema», «módulo» o «servicio»`)
  }
  return { ...leido, datos: decodificar(texto, mapa(libre), true) }
}

const rutaDe = (archivo: Archivo) => join(configuracion, archivo + '.yaml')

export function leer<T>(archivo: Archivo): T & { datos: Record<string, unknown> } {
  const ruta = rutaDe(archivo)
  try { return revisar(archivo, existsSync(ruta) ? leerTexto(ruta) : plantillas[archivo]) }
  catch (e) { throw new Error(`${ruta}: ${(e as Error).message}`) }
}

// GUARD -> Lo nuevo pasa por el lector de siempre antes de pisar lo de antes.
// Si el archivo es un enlace, se escribe el de verdad y con sus permisos.
export function cambiar(archivo: Archivo, cambios: Cambio[]) {
  const ruta = realpathSync(rutaDe(archivo)), anterior = leerTexto(ruta)
  let datos: string
  try {
    datos = cambios.reduce((texto, { ruta, dato, nuevo }) => nuevo !== undefined ? renombrar(texto, ruta, nuevo) : dato !== undefined ? poner(texto, ruta, dato) : quitar(texto, ruta), anterior)
    revisar(archivo, datos)
  } catch (e) { throw new NoSeCambia((e as Error).message) }
  if (datos !== anterior) guardarPrivado(ruta, datos, statSync(ruta).mode & 0o777)
}

export function guardarPrivado(ruta: string, datos: string | Uint8Array, permisos = 0o600) {
  const temporal = ruta + '.' + crypto.randomUUID()
  try {
    writeFileSync(temporal, datos, { flag: 'wx', mode: 0o600 })
    if (permisos !== 0o600) chmodSync(temporal, permisos)
    renameSync(temporal, ruta)
  } finally { rmSync(temporal, { force: true }) }
}
