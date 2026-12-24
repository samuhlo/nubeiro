// =============================================================================
// [DATA] ENCARGOS
// Un encargo junta las ejecuciones de un mismo ejercicio: lo que se lanza mientras
// está abierto queda dentro, con sus etiquetas y su identidad. Cada ejecución sigue
// siendo la que era: solo guarda el nombre del encargo.
// =============================================================================

import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { guardarPrivado } from './configuracion'
import { estado } from './hogar'
import { escaparJSON } from './plano'

export interface Encargo {
  nombre: string
  creado: string
  etiquetas?: { clave: string; valor: string }[]
  identidad?: string            // la de lo que se lance dentro, sea cual sea la que esté en uso
}

const carpeta = join(estado, 'encargos'), abierto = join(carpeta, '.abierto')
const rutaDe = (nombre: string) => join(carpeta, nombre + '.json')
export const nombreVale = (nombre: string) => /^[a-z0-9][a-z0-9-]*$/.test(nombre)

// Nada si no existe; falla si no se deja leer.
export function leerEncargo(nombre: string): Encargo | undefined {
  if (!nombreVale(nombre) || !existsSync(rutaDe(nombre))) return
  try { return JSON.parse(readFileSync(rutaDe(nombre), 'utf8')) as Encargo }
  catch (e) { throw new Error(`${rutaDe(nombre)}: ${(e as Error).message}`) }
}

// Del más nuevo al más viejo. Uno que no se lee no estorba a los demás.
export function leerEncargos() {
  const leidos = (existsSync(carpeta) ? readdirSync(carpeta) : []).filter(n => n.endsWith('.json')).sort().flatMap(n => {
    try { return leerEncargo(n.slice(0, -5)) ?? [] } catch { return [] }
  })
  return leidos.sort((a, b) => Date.parse(b.creado) - Date.parse(a.creado))
}

// El nombre del encargo abierto, o vacío. Uno borrado a mano no se queda abierto.
export function encargoAbierto() {
  const nombre = existsSync(abierto) ? readFileSync(abierto, 'utf8').trim() : ''
  return existsSync(rutaDe(nombre)) ? nombre : ''
}

export function abrirEncargo({ nombre, creado, etiquetas, identidad }: Encargo) {
  mkdirSync(carpeta, { recursive: true, mode: 0o700 })
  guardarPrivado(rutaDe(nombre), escaparJSON(JSON.stringify({ nombre, creado, etiquetas: etiquetas?.length ? etiquetas : undefined, identidad: identidad || undefined }, null, 2)) + '\n')
  guardarPrivado(abierto, nombre + '\n')
}

export function cerrarEncargo() { rmSync(abierto, { force: true }) }
