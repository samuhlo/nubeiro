import proveedor from '../catalogo/aws/proveedor.yaml'

import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { configuracion } from './hogar'

type Espera = string | { orden: string; extrae: string; hasta: string }
export interface Paso {
  id: string
  titulo?: string
  explica?: string
  cuando?: string | string[]
  repite?: string
  region?: string
  usa?: string
  con?: Record<string, string>
  existe?: string
  entrada?: string
  orden?: string
  opciones?: Record<string, string>
  espera?: Espera
  deshace?: Espera | Espera[]
  manual?: string
  sugiere?: string
  calcula?: { tarifa: string; escenarios: string }
}

interface Cabecera {
  origen?: string
  esquema?: string
  valores?: Record<string, { titulo?: string }>
  pasos: Paso[]
  comprobaciones?: { titulo: string; orden?: string; usa?: string; manual?: string; total?: { grupo: string; escenario: string }; es?: unknown }[]
}

export interface Receta extends Cabecera {
  fuente?: string
  borrador?: boolean
  resumen?: string
  receta: string
  titulo: string
  grupo: string
  orden?: number
  origen: string
  describe?: string
  esquema?: string
  servicios: string[]
  variantes?: Record<string, { describe?: string }>
}

const serie = import.meta.glob<Receta>('../catalogo/aws/recetas/*/receta.yaml', {
  eager: true,
  import: 'default',
})

export const programa: string = proveedor.programa
export const nombreProveedor: string = proveedor.proveedor
export interface Pieza extends Cabecera {
  fuente?: string
  pieza: string
  titulo: string
  sobre?: string
  servicios?: string[]
  describe?: string
  resumen?: string
}

const piezasSerie = Object.values(import.meta.glob<Pieza>('../catalogo/aws/piezas/*.yaml', {
  eager: true, import: 'default',
})).sort((a, b) => comparar(a.pieza, b.pieza))

export const serviciosNube: { servicio: string; titulo: string; recursos?: string[]; grupo: string; que_es: string }[] = proveedor.servicios
export const palabras: Record<string, string> = proveedor.palabras
export const grupos: string[] = proveedor.grupos
const servicios = new Map<string, string>()
for (const { servicio, titulo } of proveedor.servicios) servicios.set(servicio, titulo)

export function soloCalcula(r: Receta) {
  return r.pasos.length > 0 && r.pasos.every(p => p.calcula != null)
    && !r.comprobaciones?.some(c => c.orden || c.usa)
}

function posicion(grupo: string) {
  const indice = grupos.indexOf(grupo)
  return indice < 0 ? grupos.length : indice
}

export function comparar(a: string, b: string) {
  return a < b ? -1 : a > b ? 1 : 0
}

function orden(r: Receta) {
  return r.orden && r.orden > 0 ? r.orden : 1 << 30
}

interface Recurso { recurso: string; titulo: string; plural?: string; que_es?: string }
const tipos = Object.values(import.meta.glob<Recurso>('../catalogo/aws/recursos/*.yaml', {
  eager: true, import: 'default',
}))

function propios<T>(carpeta: string, clase: string, base: T[], nombre: (x: T) => string) {
  const mapa = new Map(base.map(v => [nombre(v), v]))
  const dir = join(configuracion, nombreProveedor, carpeta)
  const borrador = carpeta === 'borradores'
  if (existsSync(dir)) for (const entrada of readdirSync(dir, { withFileTypes: true })) {
    const receta = clase === 'receta'
    if (receta ? !entrada.isDirectory() : !entrada.isFile() || !entrada.name.endsWith('.yaml')) continue
    const clave = receta ? entrada.name : entrada.name.slice(0, -5)
    if (borrador && mapa.has(clave)) continue
    const ruta = join(dir, entrada.name, receta ? 'receta.yaml' : '')
    if (!existsSync(ruta)) continue
    const dato = Bun.YAML.parse(readFileSync(ruta, 'utf8'))
    if (!dato || typeof dato !== 'object' || !('titulo' in dato) || typeof dato.titulo !== 'string') continue
    mapa.set(clave, { ...dato, [clase]: clave, fuente: 'propia', borrador } as T)
  }
  return [...mapa.values()].sort((a, b) => comparar(nombre(a), nombre(b)))
}

export const piezas = propios('piezas', 'pieza', piezasSerie, p => p.pieza)
export const recursos = propios('recursos', 'recurso', tipos, r => r.recurso)
const propias = propios('recetas', 'receta', Object.values(serie), r => r.receta)
export const todas = propios('borradores', 'receta', propias, r => r.receta)
export const calculos = todas.filter(soloCalcula)

export function buscarPieza(ref: string) {
  const local = ref.startsWith(nombreProveedor + '/') ? ref.slice(nombreProveedor.length + 1) : ref
  return piezas.find(p => p.pieza === local.replace(/^piezas\//, ''))
}

export function ejecutable(nombre: string) {
  return todas.find(r => r.receta === nombre) ?? buscarPieza(nombre)
}

export function grupo(r: Receta, por: string) {
  if (por === 'módulo') return r.origen?.split(' · ')[0] || 'sin módulo'
  if (por === 'servicio') return servicios.get(r.servicios?.[0]) ?? 'sin servicio'
  return r.grupo || 'sin grupo'
}

export function listaDeSerie(por = 'tema') {
  const indice = (r: Receta) => por === 'módulo' ? Number(!r.origen) : por === 'servicio'
    ? (r.servicios?.length ? serviciosNube.findIndex(s => s.servicio === r.servicios[0]) : servicios.size)
    : posicion(r.grupo)
  return todas
    .filter(r => !soloCalcula(r))
    .sort((a, b) => indice(a) - indice(b)
      || comparar(grupo(a, por), grupo(b, por)) || orden(a) - orden(b) || comparar(a.receta, b.receta))
}

export function resumen(r: Receta) {
  return {
    borrador: r.borrador || undefined,
    describe: r.describe?.trim().replace(/\s+/g, ' ') || undefined,
    fuente: r.fuente ?? 'serie',
    grupo: r.grupo ?? '',
    modulo: r.origen?.split(' · ', 1)[0] ?? '',
    nombre: r.receta,
    origen: r.origen ?? '',
    servicios: (r.servicios ?? []).map(id => servicios.get(id) || id),
    tipo: 'receta',
    titulo: r.titulo,
    variantes: Object.entries(r.variantes ?? {}).map(([nombre, v]) => ({
      describe: v.describe ?? '', nombre,
    })),
  }
}

export function recetasDeSerie() {
  return listaDeSerie().map(resumen)
}
