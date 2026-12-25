import deSerie from '../catalogo/aws/proveedor.yaml'
import emuladorSerie from '../catalogo/aws/emulador.yaml'

import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { configuracion } from './hogar'
import { clavesDe, decodificar, unir } from './decodificar'
import { formatos } from './formato'

export const erroresCatalogo: { ruta: string; razon: string }[] = []
const proveedor = definicion('proveedor', deSerie)?.dato ?? deSerie
const [roto] = erroresCatalogo
export const errorProveedor = roto && `${roto.ruta.replace(homedir() + '/', '~/')}: ${roto.razon}`
export const clasesCatalogo = proveedor.contextos?.clases ?? {}
export const origenPerfiles: string = proveedor.contextos?.donde ?? ''
const quien = proveedor.quien_soy ?? {}
export const consultaIdentidad = {
  cuenta: String(quien.cuenta ?? ''), identidad: String(quien.identidad ?? ''),
  corta: String(quien.corta ?? ''), origen: String(quien.origen ?? ''),
}

interface Sitio { archivo: string; variable?: string; seccion: string; solo?: string }
export interface Nube {
  programa: string
  consola: string
  identidad: string
  anade: { perfil: string[]; region: string[]; siempre: string[] }
  perfiles: string
  region: string
  sso: string[]
  conectar: { donde: string; claves: { nombre: string; muestra?: number }[]; escribe: string[] }
  quitar: Sitio[]
}

const textos = (lista?: unknown[]) => (lista ?? []).map(v => String(v ?? ''))

function leerNube(p: any): Nube {
  const { contextos: c, anade: a, quien_soy: q } = p
  return {
    programa: p.programa ?? '', consola: p.consola ?? '', identidad: q?.orden ?? '',
    anade: { perfil: textos(a?.perfil), region: textos(a?.region), siempre: textos(a?.siempre) },
    perfiles: c?.perfiles ?? '', region: c?.region ?? '', sso: textos(c?.sso),
    conectar: { donde: c?.conectar?.donde ?? '', claves: c?.conectar?.claves ?? [], escribe: textos(c?.conectar?.escribe) },
    quitar: c?.quitar ?? [],
  }
}

// GUARD -> Las cuentas siguen al proveedor propio; los contextos de emulador,
// siempre al de serie: sus órdenes no pueden cambiar de programa ni de destino.
export const nubePropia = leerNube(proveedor), nubeSerie = leerNube(deSerie)

export const entornoNube: Record<string, string> = Object.fromEntries(
  Object.entries(proveedor.entorno ?? {}).map(([k, v]) => [k, String(v ?? '')]))
export const erroresNube: {
  forma?: string
  textos?: { contiene?: string; codigo?: string }[]
  caducada?: string[]
  sin_conectar?: string[]
  no_existe?: string[]
  claros?: Record<string, string>
} = proveedor.errores ?? {}
export const etiquetasNube: { opcion: string; forma: string; una: string } = { opcion: '', forma: '', una: '', ...proveedor.etiquetas }
export const guionNube: { extrae?: string[]; quita?: string[]; nulo?: string; si?: string; no?: string } = proveedor.guion ?? {}
export const ordenVersion = { orden: String(proveedor.version?.orden ?? ''), patron: String(proveedor.version?.patron ?? ''), minima: String(proveedor.version_minima ?? '') }
// Cómo se instala su programa, por plataforma.
export const instalacionNube: Record<string, { descarga?: string; escribe?: string; ordenes?: string[] } | undefined> = proveedor.instalacion ?? {}
export const ordenMiIP: string = proveedor.mi_ip ?? ''
// Si una orden solo pregunta. Sin «solo_lee», ninguna: ante la duda no se repite.
export function ordenSoloLee(orden: string) {
  try { return !!proveedor.solo_lee && new RegExp(proveedor.solo_lee).test(orden.trim().split(/\s+/).join(' ')) } catch { return false }
}
export const regiones: string[] = proveedor.regiones ?? []
export const fuentes = new WeakMap<object, { ruta: string; declarado: string }>()

type Espera = string | { orden: string; extrae: string; hasta: string; cada?: string; maximo?: string; guarda?: Record<string, string>; falla_si?: string; dice?: string }
// Lo que un paso pone en el esquema: algo creado o encontrado («es»), una nota, algo que se
// lleva puesto, una línea, o algo que se quita. Sin «en», «de» o «a», es lo del paso.
export interface Dibuja {
  es?: string; nombre?: string; dentro?: string; nota?: string; lleva?: string; va_en?: string; en?: string
  de?: string; a?: string; texto?: string; fuera?: string | boolean; quita?: string; cuando?: string | string[]
}
export interface Paso {
  id: string
  dibuja?: 'no' | Dibuja | Dibuja[]
  titulo?: string
  explica?: string
  cuando?: string | string[]
  repite?: string
  region?: string
  usa?: string
  con?: Record<string, string | string[]>
  existe?: string
  entrada?: string
  orden?: string
  opciones?: Record<string, string>
  espera?: Espera
  deshace?: Espera | Espera[]
  manual?: string
  sugiere?: string
  guarda?: Record<string, string>
  guarda_si_existe?: Record<string, string>
  etiquetas?: Record<string, string>
  consola?: string
  si_falla?: Record<string, { cambia?: string; dice?: string }>
  guarda_en_fichero?: { ruta?: string; extrae?: string }
  calcula?: { tarifa: string; escenarios: string; cuenta_por_grupo?: string; lineas?: { cuando?: string | string[]; concepto: string; grupo?: string; region?: string; cantidad?: string }[] }
}

interface Cabecera {
  variantes?: Record<string, { describe?: string }>
  origen?: string
  esquema?: string
  programas?: string[]
  patrones?: Record<string, string>
  etiquetas?: Record<string, string>
  valores?: Record<string, { titulo?: string; tipo?: string; defecto?: string | string[]; cuando?: string; crea?: string | boolean; avanzado?: string | boolean; explica?: string; dentro_de?: string; distintas?: string; sin_solape?: string | string[]; de?: string | string[] }>
  pasos: Paso[]
  comprobaciones?: { titulo: string; cuando?: string | string[]; pista?: string; variante?: string; region?: string; contiene?: string; extrae?: string; con?: Record<string, string>; orden?: string; usa?: string; manual?: string; total?: { grupo: string; escenario: string }; es?: unknown }[]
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
}

const serie = import.meta.glob<Receta>('../catalogo/aws/recetas/*/receta.yaml', {
  eager: true,
  import: 'default',
})

export const programa: string = proveedor.programa ?? ''
export const nombreProveedor: string = proveedor.proveedor ?? ''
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

export const serviciosNube: { servicio: string; titulo: string; recursos?: string[]; grupo: string; que_es: string }[] = proveedor.servicios ?? []
// Cómo se dicen en un esquema algunos textos: «tcp 80» es «80».
// Las que no valen como expresión se dejan fuera, y «receta comprobar» las dice.
export const cambiosDibujo: { si: RegExp; pon: string }[] = [], cambiosRotos: string[] = []
for (const { si = '', pon = '' } of (proveedor.dibujo?.cambia ?? []) as { si?: string; pon?: string }[]) {
  try { cambiosDibujo.push({ si: new RegExp(si || '$^'), pon }) } catch { cambiosRotos.push(si) }
}
export const palabras: Record<string, string> = proveedor.palabras ?? {}
export const grupos: string[] = proveedor.grupos ?? []
const servicios = new Map<string, string>()
for (const { servicio, titulo } of serviciosNube) if (!servicios.has(servicio)) servicios.set(servicio, titulo)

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

export interface Recurso {
  recurso: string; titulo: string; plural?: string; que_es?: string; grupo?: string; servicio?: string; orden?: number
  detalle?: { titulo: string; recurso?: string; filtro?: string }[]
  lista?: { desde?: string; orden?: string; region?: string; elementos?: string; id?: string; nombre?: string; columnas?: Record<string, string> }
  ver?: {
    orden?: string; elemento?: string; campos?: { titulo: string; valor?: string; recurso?: string }[]
    listas?: { titulo?: string; elementos?: string; texto?: string }[]
  }
  // Lo que le suele hacer falta en un montaje: alguna de esas piezas, sobre él.
  conviene?: { pieza?: string[]; dice?: string; si_dentro?: string[]; si_abierto?: string | boolean; en_nuevo?: string | boolean }[]
  dibujo?: { nombre?: string; dentro_de?: string[]; puesto?: string | boolean }
  consola?: string; borrar?: string | string[]; etiquetar?: string; desetiquetar?: string; llega?: string
  // Cómo se entra por ssh. Sin él, a los de este tipo no se entra.
  entrar?: {
    usuario?: string; direccion?: string; privada?: string; clave?: string; estado?: string; encendida?: string; ficheros?: string[]; alias?: Record<string, string>
    huella?: { orden?: string; extrae?: string }; si_parada?: string; si_no_conecta?: string; si_otra_clave?: string
  }
}
const tipos = Object.values(import.meta.glob<Recurso>('../catalogo/aws/recursos/*.yaml', {
  eager: true, import: 'default',
}))

function definicion(nombre: 'proveedor' | 'emulador', serie: Record<string, unknown>) {
  const archivo = join(deSerie.proveedor, `${nombre}.yaml`)
  const ruta = join(configuracion, archivo)
  if (!existsSync(ruta)) return { dato: serie, ruta: join('catalogo', archivo) }
  try { return { dato: decodificar(readFileSync(ruta, 'utf8'), formatos[nombre]), ruta } }
  catch (e) { erroresCatalogo.push({ ruta, razon: (e as Error).message }) }
}

type Clase = 'receta' | 'pieza' | 'recurso' | 'lista' | 'tarifa' | 'simulacro'

function leer(texto: string, clase: Clase, ruta: string) {
  const dato = decodificar(texto, formatos[clase])
  fuentes.set(dato, { ruta, declarado: dato[clase] ?? '' })
  return dato
}

// Donde está lo tuyo de esta nube.
export const carpetaPropia = join(configuracion, deSerie.proveedor)
export const recetaDeSerie = (nombre: string) => Object.values(serie).find(r => r.receta === nombre)

function propios<T>(carpeta: string, clase: Clase, base: T[], nombre: (x: T) => string) {
  const mapa = new Map(base.map(v => [nombre(v), v]))
  const dir = join(carpetaPropia, carpeta)
  const borrador = carpeta === 'borradores'
  if (existsSync(dir)) for (const entrada of readdirSync(dir, { withFileTypes: true }).sort((a, b) => comparar(a.name, b.name))) {
    const receta = clase === 'receta'
    if (receta ? !entrada.isDirectory() : !entrada.isFile() || !entrada.name.endsWith('.yaml')) continue
    const clave = receta ? entrada.name : entrada.name.slice(0, -5)
    const ruta = join(dir, entrada.name, receta ? 'receta.yaml' : '')
    if (!existsSync(ruta)) continue
    if (borrador && mapa.has(clave)) {
      erroresCatalogo.push({ ruta, razon: `ya hay una receta «${clave}»: este borrador no se usa` })
      continue
    }
    try {
      const dato = leer(readFileSync(ruta, 'utf8'), clase, ruta)
      dato[clase] = clave
      if (receta || clase === 'pieza') Object.assign(dato, { fuente: 'propia', borrador })
      mapa.set(clave, dato)
    } catch (e) {
      mapa.delete(clave)
      erroresCatalogo.push({ ruta, razon: (e as Error).message })
    }
  }
  return [...mapa.values()].sort((a, b) => comparar(nombre(a), nombre(b)))
}

export const origenVariante = new WeakMap<object, string>()
function conVariantes(r: Receta): Receta {
  const ruta = join(carpetaPropia, 'variantes', r.receta + '.yaml')
  if (!existsSync(ruta)) return r
  try {
    const variantes = decodificar(readFileSync(ruta, 'utf8'), formatos.variantes)
    for (const v of Object.values<object>(variantes)) origenVariante.set(v, ruta)
    const combinada = { ...r, variantes: unir(r.variantes, variantes) }
    const fuente = fuentes.get(r)
    if (fuente) fuentes.set(combinada, fuente)
    return combinada
  } catch (e) {
    erroresCatalogo.push({ ruta, razon: (e as Error).message })
    return r
  }
}

interface Lista { lista: string; orden: string }
interface Simulacro { simulacro: string; titulo: string; origen?: string; tiempo?: string; enunciado: string; receta: string; variante?: string; valores?: Record<string, unknown> }
interface TramoTarifa { gb?: number; precio?: number }
export interface Tarifa {
  tarifa: string
  titulo?: string
  moneda?: string
  fecha?: string
  tb_en_gb?: number
  regiones?: string[]
  conceptos?: Record<string, {
    precio?: number; tramos?: TramoTarifa[]; de_la_cuenta?: string | boolean
    pide?: { servicio?: string; filtros?: string[]; antes?: TramoTarifa[] }
  }>
  actualiza?: Record<string, string>
}
const listasSerie = Object.values(import.meta.glob<Lista>('../catalogo/aws/listas/*.yaml', { eager: true, import: 'default' }))
const tarifasSerie = Object.values(import.meta.glob<Tarifa>('../catalogo/aws/tarifas/*.yaml', { eager: true, import: 'default' }))
const simulacrosSerie = Object.values(import.meta.glob<Simulacro>('../catalogo/aws/simulacros/*.yaml', { eager: true, import: 'default' }))
export const emuladorCatalogo = definicion('emulador', emuladorSerie)

export let recursos: Recurso[], piezas: Pieza[], listas: Lista[], tarifas: Tarifa[], simulacros: Simulacro[]
export let todas: Receta[]              // recetas, borradores y cálculos, con sus variantes
export let calculos: Receta[]

// Lee otra vez lo tuyo: la pantalla lo llama cuando ha escrito algo del catálogo. El
// proveedor y el emulador se leen una sola vez, al empezar.
const alEmpezar = [...erroresCatalogo]
export function recargar() {
  erroresCatalogo.splice(0, Infinity, ...alEmpezar)
  const recetas = propios('recetas', 'receta', Object.values(serie), r => r.receta)
  const conBorradores = propios('borradores', 'receta', recetas, r => r.receta)
  piezas = propios('piezas', 'pieza', piezasSerie, p => p.pieza)
  recursos = propios('recursos', 'recurso', tipos, r => r.recurso)
  listas = propios('listas', 'lista', listasSerie, l => l.lista)
  tarifas = propios('tarifas', 'tarifa', tarifasSerie, t => t.tarifa)
  simulacros = propios('simulacros', 'simulacro', simulacrosSerie, s => s.simulacro)
  todas = conBorradores.map(conVariantes)
  calculos = todas.filter(soloCalcula)
}
recargar()

export const esCalculo = (r: Receta | Pieza) => soloCalcula(r as Receta)

// Una referencia vale con su proveedor y su carpeta delante o sin ellos.
export const local = (ref: string, carpeta: string) => String(ref).replace(new RegExp(`^${nombreProveedor}/`), '').replace(new RegExp(`^${carpeta}/`), '')
export const buscarTarifa = (ref: string) => tarifas.find(t => t.tarifa === local(ref, 'tarifas'))
export const buscarRecurso = (ref: string) => recursos.find(r => r.recurso === local(ref, 'recursos'))

export function buscarPieza(ref: string) {
  return piezas.find(p => p.pieza === local(ref, 'piezas'))
}

export function ejecutable(nombre: string) {
  return todas.find(r => r.receta === nombre) ?? buscarPieza(nombre)
}

export function grupo(r: Receta, por: string) {
  if (por === 'módulo') return r.origen?.split(' · ')[0] || 'sin módulo'
  if (por === 'servicio') return servicios.get(r.servicios?.[0]) ?? 'sin servicio'
  return r.grupo || 'sin grupo'
}

export function listaDeSerie(por = 'tema', deCalculos = false) {
  const indice = (r: Receta) => por === 'módulo' ? Number(!r.origen) : por === 'servicio'
    ? (r.servicios?.length ? serviciosNube.findIndex(s => s.servicio === r.servicios[0]) : servicios.size)
    : posicion(r.grupo)
  return todas
    .filter(r => soloCalcula(r) === deCalculos)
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
    variantes: clavesDe(r.variantes).map(nombre => ({ describe: r.variantes![nombre].describe ?? '', nombre })),
  }
}

export function recetasDeSerie() {
  return listaDeSerie().map(resumen)
}
