// =============================================================================
// [DATA] EJECUCIÓN EN DISCO
// Una pasada de una receta, con número. ejecucion.json guarda los valores, el
// estado de cada paso y de sus tramos, lo guardado, las órdenes lanzadas y cómo
// se borra cada cosa creada, con sus ids. Se escribe tras cada cambio: si
// nubeiro se corta, la ejecución sigue donde estaba. Go lee el mismo archivo.
// =============================================================================

import { randomUUID } from 'node:crypto'
import { appendFileSync, closeSync, existsSync, mkdirSync, openSync, readdirSync, readFileSync, renameSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { applyEdits, modify, parseTree, type Node, type ParseError } from 'jsonc-parser'
import { guardarPrivado } from './configuracion'
import { estado, razonFichero } from './hogar'
import { escaparJSON } from './plano'

export type EstadoPaso = 'pendiente' | 'hecho' | 'reutilizado' | 'saltado' | 'fallado' | 'a mano'
export const terminado = (e: EstadoPaso) => ['hecho', 'reutilizado', 'saltado'].includes(e)
export type Guardados = Record<string, unknown>

export interface DatosFallo {
  codigo: string
  claro: string                 // qué pasó, en castellano si hay traducción
  mensaje?: string
  orden?: string
  caducada?: boolean
  arreglo?: { cambia?: string; dice?: string }
}

// Cómo se repite una orden de borrado hasta una respuesta. Las duraciones van
// en nanosegundos.
export interface Pregunta { extrae: string; hasta: string; falla_si?: string; cada?: number; maximo?: number }

// Cómo se borra una cosa creada. «hechas» cuenta las órdenes ya lanzadas.
export interface Deshacer { paso: string; titulo: string; ordenes: string[]; region: string; hechas?: number; preguntas?: Record<string, Pregunta> }

// Una unidad de un paso: el paso entero, un elemento de «repite» o un paso de la
// pieza que usa (o las dos cosas: «1/nat»).
export interface Tramo {
  clave: string
  titulo: string
  estado: EstadoPaso
  guardados: Guardados
  resumen?: string              // lo primero que guardó, casi siempre su id
  ficheros?: string[]           // donde escribió datos secretos
  ordenes: string[]
  deshacer: Deshacer[]
  esperando?: boolean           // la orden ya se lanzó y falta la espera
  error?: DatosFallo
}

export interface PasoHecho {
  id: string
  titulo: string
  region?: string
  estado: EstadoPaso
  // Se saltó porque su «cuando» no se cumplía, no porque lo saltara nadie.
  por_cuando?: boolean
  tramos: Tramo[]
  error?: DatosFallo            // un fallo antes de llegar a los tramos
  inicio?: string
  fin?: string
}

export interface ValorGuardado { nombre: string; dato: { texto?: string; lista?: string[]; es_lista?: boolean; hay?: boolean }; origen: string }

export interface Ejecucion {
  numero: string
  receta: string
  titulo: string
  proveedor: string
  contexto: string
  perfil: string
  region: string
  cuenta?: string
  variante?: string
  encargo?: string
  identidad?: string            // la que la lanzó: seguirla usa esa
  valores: ValorGuardado[]
  estado: 'sin empezar' | 'en marcha' | 'a medias' | 'hecha' | 'limpiada'
  inicio: string
  fin?: string
  pasos: PasoHecho[]
  guardados: Guardados
}

const carpeta = join(estado, 'ejecuciones')
export const carpetaDe = (e: Ejecucion) => join(carpeta, e.numero)
export const hechos = (e: Ejecucion) => e.pasos.filter(p => terminado(p.estado)).length

// Todas, de la más nueva a la más vieja. Una que no se lee no estorba a las demás.
export function leerEjecuciones() {
  const leidas = (existsSync(carpeta) ? readdirSync(carpeta) : []).filter(n => /^\d+$/.test(n)).flatMap(n => {
    try {
      const e = JSON.parse(readFileSync(join(carpeta, n, 'ejecucion.json'), 'utf8')) as Ejecucion
      return [{ ...e, pasos: e.pasos ?? [], guardados: e.guardados ?? {} }]
    } catch { return [] }
  })
  return leidas.sort((a, b) => a.numero < b.numero ? 1 : -1)
}

// «hoy 10:42», «ayer 18:03» o con su fecha.
export function cuando(iso: string) {
  const t = new Date(iso), dos = (n: number) => String(n).padStart(2, '0'), hora = `${dos(t.getHours())}:${dos(t.getMinutes())}`
  const ayer = new Date()
  ayer.setDate(ayer.getDate() - 1)
  if (t.toDateString() === new Date().toDateString()) return 'hoy ' + hora
  if (t.toDateString() === ayer.toDateString()) return 'ayer ' + hora
  return `${t.getFullYear()}-${dos(t.getMonth() + 1)}-${dos(t.getDate())} ${hora}`
}

// -----------------------------------------------------------------------------
// ESCRIBIR
// -----------------------------------------------------------------------------

// Las claves de cada forma, en el orden en que las escribe Go. Las que acaban en
// «?» no se escriben vacías.
const formas = {
  ejecucion: 'numero receta titulo proveedor contexto perfil region cuenta? variante? encargo? identidad? valores estado inicio fin? pasos guardados',
  valor: 'nombre dato origen',
  dato: 'texto? lista? es_lista? hay?',
  paso: 'id titulo region? estado por_cuando? tramos? error? inicio? fin?',
  tramo: 'clave titulo estado guardados? resumen? ficheros? ordenes? deshacer? esperando? calculo? error?',
  deshacer: 'paso titulo ordenes region hechas? preguntas?',
  pregunta: 'extrae hasta falla_si? cada? maximo?',
  fallo: 'codigo claro mensaje? orden? caducada? arreglo?',
}

const vacio = (v: unknown) => !v || typeof v === 'object' && !Object.keys(v).length

// Lo que esta versión no conoce se conserva, detrás de lo suyo.
function formar(forma: keyof typeof formas, dato: object) {
  const suyo = dato as Record<string, unknown>, claves = formas[forma].split(' ').map(k => k.replace('?', ''))
  const opcionales = new Set(formas[forma].split(' ').filter(k => k.endsWith('?')).map(k => k.slice(0, -1)))
  return Object.fromEntries([...claves, ...Object.keys(suyo).filter(k => !claves.includes(k))]
    .filter(k => suyo[k] !== undefined && !(opcionales.has(k) && vacio(suyo[k]))).map(k => [k, suyo[k]]))
}

function ordenado(v: unknown): unknown {
  if (Array.isArray(v)) return v.map(ordenado)
  if (!v || typeof v !== 'object') return v
  return Object.fromEntries(Object.entries(v).sort(([a], [b]) => a < b ? -1 : 1).map(([k, x]) => [k, ordenado(x)]))
}

const conFallo = (e?: DatosFallo) => e && formar('fallo', e)
const deshacerComo = (d: Deshacer) => formar('deshacer', {
  ...d, preguntas: d.preguntas && Object.fromEntries(Object.entries(d.preguntas).map(([i, p]) => [i, formar('pregunta', p)])),
})
const tramoComo = (t: Tramo) => formar('tramo', { ...t, guardados: ordenado(t.guardados), deshacer: t.deshacer?.map(deshacerComo), error: conFallo(t.error) })

// No es el fallo de ningún paso: lo último que se hizo no ha quedado apuntado.
export class NoSeGuarda extends Error {}

export function guardar(e: Ejecucion) {
  const datos = formar('ejecucion', {
    ...e, guardados: ordenado(e.guardados),
    valores: e.valores.length ? e.valores.map(v => formar('valor', { ...v, dato: formar('dato', v.dato) })) : null,
    pasos: e.pasos.length ? e.pasos.map(p => formar('paso', { ...p, tramos: p.tramos?.map(tramoComo), error: conFallo(p.error) })) : null,
  })
  const ruta = join(carpetaDe(e), 'ejecucion.json')
  try { guardarPrivado(ruta, escaparJSON(JSON.stringify(datos, null, 2)) + '\n') }
  catch (error) { throw new NoSeGuarda(razonFichero(error, ruta)) }
}

// Numera la ejecución con el siguiente y la deja en disco.
export function numerar(e: Omit<Ejecucion, 'numero'>): Ejecucion {
  mkdirSync(carpeta, { recursive: true, mode: 0o700 })
  for (let intento = 0; intento < 100; intento++) {
    const usados = readdirSync(carpeta, { withFileTypes: true }).filter(d => d.isDirectory() && /^\d+$/.test(d.name)).map(d => Number(d.name))
    const nueva = { ...e, numero: String(Math.max(0, ...usados) + 1).padStart(4, '0') }
    // BLINDAJE -> Otro nubeiro puede coger el mismo número a la vez.
    try { mkdirSync(carpetaDe(nueva), { mode: 0o700 }) }
    catch (error) { if ((error as NodeJS.ErrnoException).code === 'EEXIST') continue; throw error }
    guardar(nueva)
    return nueva
  }
  throw new Error('no se pudo numerar la ejecución')
}

// Da por saltado un paso que falló, para seguir sin él. Lo que ya hubiera creado
// se sigue borrando al limpiar.
export function saltarPaso(e: Ejecucion, id: string) {
  const paso = e.pasos.find(p => p.id === id)
  if (!paso) throw new Error(`no hay ningún paso «${id}»`)
  if (terminado(paso.estado)) throw new Error(`el paso «${id}» ya está ${paso.estado}`)
  paso.estado = 'saltado'
  delete paso.error
  for (const t of paso.tramos) delete t.error
  guardar(e)
}

// Apunta en ordenes.sh una orden lanzada, sin secretos y lista para copiar.
export function apuntar(e: Ejecucion, titulo: string, linea: string, nota = '') {
  const ruta = join(carpetaDe(e), 'ordenes.sh'), hora = new Date().toTimeString().slice(0, 8)
  const cabecera = existsSync(ruta) && statSync(ruta).size ? '' : '#!/usr/bin/env bash\n'
    + `# nubeiro · ejecución ${e.numero} · ${e.receta} · ${e.contexto}\n# las órdenes lanzadas, en orden; se pueden copiar a la terminal.\n`
  const texto = `${cabecera}\n# ${hora}${titulo && ' · ' + titulo}\n${linea}\n${nota && `# ${nota}\n`}`
  try { appendFileSync(ruta, texto, { mode: 0o600 }) }
  catch { /* no para la ejecución: ejecucion.json sigue llevando la cuenta */ }
}

// -----------------------------------------------------------------------------
// AVANCE MANUAL
// -----------------------------------------------------------------------------

function campo(objeto: Node, clave: string) {
  const campos = objeto.children?.filter(p => p.children?.[0].value === clave) ?? []
  if (objeto.type !== 'object' || campos.length > 1) throw new Error('Estado de ejecución ambiguo')
  return campos[0]?.children?.[1]
}

function pasoManual(datos: string, id: string) {
  const errores: ParseError[] = []
  const ejecucion = parseTree(datos, errores, { disallowComments: true })
  if (!ejecucion || errores.length) throw new Error('Estado de ejecución inválido')
  const pasos = campo(ejecucion, 'pasos')
  if (campo(ejecucion, 'estado')?.value !== 'a medias' || pasos?.type !== 'array') {
    throw new Error('La ejecución no está a medias')
  }
  const lista = pasos.children ?? []
  const candidatos = lista.filter(p => campo(p, 'id')?.value === id)
  const paso = candidatos[0]
  if (candidatos.length !== 1 || campo(paso, 'estado')?.value !== 'a mano' || campo(paso, 'fin')) {
    throw new Error('No hay un único paso a mano pendiente con ese id')
  }
  return lista.indexOf(paso)
}

export function completarPasoManual(directorio: string, id: string, fin: Date) {
  const archivo = join(directorio, 'ejecucion.json')
  const datos = readFileSync(archivo, 'utf8')
  const indice = pasoManual(datos, id)
  const hecho = applyEdits(datos, modify(datos, ['pasos', indice, 'estado'], 'hecho', {}))
  const avance = applyEdits(hecho, modify(hecho, ['pasos', indice, 'fin'], fin.toISOString(), {}))
  const temporal = join(directorio, `.ejecucion-${randomUUID()}`)
  const fd = openSync(temporal, 'wx', 0o600)
  try {
    try {
      writeFileSync(fd, avance)
    } finally {
      closeSync(fd)
    }
    renameSync(temporal, archivo)
  } catch (error) {
    rmSync(temporal, { force: true })
    throw error
  }
}
