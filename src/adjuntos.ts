// =============================================================================
// [DATA] RECETAS ENTERAS
// Una receta o pieza de serie leída con el lector de los archivos propios, para
// que sus datos sean los escritos («010» es un texto), y los ficheros que lleva
// al lado.
// =============================================================================

import { readFileSync, realpathSync, statSync } from 'node:fs'
import { basename, dirname, isAbsolute, join, normalize, relative } from 'node:path'
import { fuentes, nombreProveedor, origenVariante, type Pieza, type Receta, type Tarifa } from './catalogo'
import { laxa } from './marcas'
import { clavesDe, decodificar, ordenar, unir } from './decodificar'
import { formatos } from './formato'

const deSerie = import.meta.glob<string>(['../catalogo/aws/recetas/*/*', '../catalogo/aws/piezas/*', '../catalogo/aws/tarifas/*'], { eager: true, import: 'default', query: '?raw' })
const fuera = (ruta: string) => isAbsolute(ruta) || ruta === '..' || ruta.startsWith('../')
const leidas = new WeakMap<object, Receta | Pieza>()

export const esReceta = (r: Receta | Pieza): r is Receta => 'receta' in r
export const nombreDe = (r: Receta | Pieza) => esReceta(r) ? r.receta : r.pieza

export function rutaDe(r: Receta | Pieza) {
  return fuentes.get(r)?.ruta ?? `catalogo/${nombreProveedor}/` + (esReceta(r) ? `recetas/${r.receta}/receta.yaml` : `piezas/${r.pieza}.yaml`)
}

export function completa<T extends Receta | Pieza>(r: T): T {
  if (fuentes.has(r)) return r
  let leida = leidas.get(r) as T | undefined
  if (!leida) {
    leida = decodificar(deSerie['../' + rutaDe(r)], formatos[esReceta(r) ? 'receta' : 'pieza']) as T
    // Las variantes guardadas aparte ya vienen leídas así.
    const guardadas = clavesDe(r.variantes).map(k => [k, r.variantes![k]] as const).filter(([, v]) => origenVariante.has(v))
    if (guardadas.length) leida.variantes = unir(leida.variantes, ordenar(Object.fromEntries(guardadas), guardadas.map(([k]) => k)))
    leidas.set(r, leida)
  }
  return leida
}

// Una tarifa como está escrita, con sus comentarios.
export function textoDeTarifa(t: Tarifa) {
  const propia = fuentes.get(t)?.ruta, ruta = propia ?? `catalogo/${nombreProveedor}/tarifas/${t.tarifa}.yaml`
  return { ruta, texto: propia ? readFileSync(propia, 'utf8') : deSerie['../' + ruta] }
}

// El archivo de una receta o pieza de serie y todos los ficheros que se llevan con él,
// él incluido: los de la carpeta de la receta, o los que nombra la pieza, que comparte
// la suya con las demás. De una propia, solo el archivo.
export function ficherosDe(r: Receta | Pieza) {
  const archivo = rutaDe(r), propia = fuentes.has(r), dir = '../' + dirname(archivo) + '/'
  const junto = new Map([[basename(archivo), propia ? readFileSync(archivo, 'utf8') : deSerie['../' + archivo]]])
  if (propia) return { archivo, junto }
  if (esReceta(r)) for (const [ruta, texto] of Object.entries(deSerie)) if (ruta.startsWith(dir)) junto.set(ruta.slice(dir.length), texto)
  // Un Map se recorre también por lo que se le añade: un fichero puede nombrar otro.
  if (!esReceta(r)) for (const [, texto] of junto) for (const [, marca] of texto.matchAll(laxa)) {
    const nombre = /^fichero(?:64)?:(.+)$/.exec(marca)?.[1], suyo = nombre && fichero(archivo, nombre)
    if (nombre && suyo !== undefined && !junto.has(nombre)) junto.set(nombre, suyo)
  }
  return { archivo, junto }
}

// Un fichero de junto a una receta, sin salir de su carpeta.
export function fichero(ruta: string, nombre: string) {
  const limpio = normalize(nombre)
  if (fuera(limpio)) return
  const dir = dirname(ruta)
  if (!isAbsolute(dir)) return deSerie['../' + join(dir, limpio)]
  try {
    const base = realpathSync(dir), destino = realpathSync(join(base, limpio))
    if (!fuera(relative(base, destino)) && statSync(destino).isFile()) return readFileSync(destino, 'utf8')
  } catch { return }
}
