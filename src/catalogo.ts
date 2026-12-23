import deSerie from '../catalogo/aws/proveedor.yaml'
import emuladorSerie from '../catalogo/aws/emulador.yaml'

import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { configuracion } from './hogar'
import { isMap, LineCounter, parseDocument, visit } from 'yaml'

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
    programa: p.programa ?? '', identidad: q?.orden ?? '',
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
  claros?: Record<string, string>
} = proveedor.errores ?? {}
export const regiones: string[] = proveedor.regiones ?? []
export const fuentes = new WeakMap<object, { ruta: string; declarado: string; linea: (...camino: (string | number)[]) => number }>()

type Espera = string | { orden: string; extrae: string; hasta: string; guarda?: Record<string, string>; falla_si?: string; dice?: string }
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
  guarda?: Record<string, string>
  guarda_si_existe?: Record<string, string>
  etiquetas?: Record<string, string>
  consola?: string
  si_falla?: Record<string, { cambia?: string }>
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
  valores?: Record<string, { titulo?: string; tipo?: string; defecto?: string | string[]; cuando?: string; crea?: string; dentro_de?: string; sin_solape?: string | string[]; de?: string | string[] }>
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
export const palabras: Record<string, string> = proveedor.palabras ?? {}
export const grupos: string[] = proveedor.grupos ?? []
const servicios = new Map<string, string>()
for (const { servicio, titulo } of serviciosNube) servicios.set(servicio, titulo)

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

interface Recurso {
  recurso: string; titulo: string; plural?: string; que_es?: string
  detalle?: { titulo: string; recurso?: string; filtro?: string }[]
  lista?: { desde?: string; orden?: string }
  ver?: { orden?: string; campos?: { titulo: string; recurso?: string }[] }
  consola?: string; borrar?: string | string[]; etiquetar?: string; desetiquetar?: string
}
const tipos = Object.values(import.meta.glob<Recurso>('../catalogo/aws/recursos/*.yaml', {
  eager: true, import: 'default',
}))

function definicion(nombre: 'proveedor' | 'emulador', serie: Record<string, unknown>) {
  const archivo = join(deSerie.proveedor, `${nombre}.yaml`)
  const ruta = join(configuracion, archivo)
  if (!existsSync(ruta)) return { dato: serie, ruta: join('catalogo', archivo) }
  try {
    const { dato, revisar, linea, comprobarClaves } = documentoYaml(readFileSync(ruta, 'utf8'))
    type Ruta = (string | number)[]
    function invalido(camino: Ruta, valor: unknown, tipo: string): never {
      const razon = typeof valor === 'object' ? `cannot unmarshal ${Array.isArray(valor) ? '!!seq' : '!!map'} into ${tipo}` : `«${valor}» no vale aquí`
      throw new Error(`línea ${linea(...camino)}: ${razon}`)
    }
    function lista(camino: Ruta, valor: unknown, tipo = 'string') {
      if (valor != null && !Array.isArray(valor)) invalido(camino, valor, '[]' + tipo)
    }
    if (dato != null && (Array.isArray(dato) || typeof dato !== 'object')) invalido([], dato, nombre)
    revisar([], new Set(Object.keys(serie)))
    if (nombre === 'emulador') {
      for (const [camino, valor] of [[['puerto'], dato?.puerto], [['contenedor', 'reposo'], dato?.contenedor?.reposo]] as const) {
        if (valor != null && !Number.isSafeInteger(valor)) invalido([...camino], valor, 'int')
      }
      lista(['programas'], dato?.programas)
      lista(['perfil', 'escribe'], dato?.perfil?.escribe)
      lista(['remoto', 'trae'], dato?.remoto?.trae)
      lista(['contenedor', 'prepara'], dato?.contenedor?.prepara)
    } else {
      lista(['regiones'], dato?.regiones)
      lista(['grupos'], dato?.grupos)
    }
    const campos = nombre === 'proveedor' ? ['servicios', 'version', 'quien_soy', 'anade', 'contextos']
      : ['imagen', 'imagen.version', 'contenedor', 'salud', 'perfil', 'perfil.claves', 'siembra', 'remoto', 'remoto.tunel']
    for (const campo of campos) {
      const camino = campo.split('.')
      const modelo = camino.reduce<unknown>((obj, k) => (obj as Record<string, unknown>)[k], serie)
      const valor = camino.reduce((obj, k) => obj?.[k], dato)
      if (valor == null) continue
      if (Array.isArray(modelo)) {
        const tipo = campo === 'servicios' ? 'Servicio' : campo === 'siembra' ? 'ComprobacionClase' : 'ClaveCredencial'
        lista(camino, valor, 'archivo.' + tipo)
        const claves = new Set(modelo.flatMap(fila => Object.keys(fila)))
        for (const [i, fila] of valor.entries()) {
          if (!fila || typeof fila !== 'object' || Array.isArray(fila)) invalido([...camino, i], fila, 'archivo.' + tipo)
          revisar([...camino, i], claves)
          if (campo === 'servicios') lista([...camino, i, 'recursos'], fila.recursos)
        }
      } else {
        if (typeof valor !== 'object' || Array.isArray(valor)) invalido(camino, valor, campo)
        revisar(camino, new Set(Object.keys(modelo as object)))
      }
    }
    comprobarClaves()
    return { dato: dato ?? {}, ruta }
  } catch (e) { erroresCatalogo.push({ ruta, razon: (e as Error).message }) }
}

const cabecera = new Set('titulo grupo proveedor origen programas describe resumen esquema servicios orden patrones etiquetas valores variantes pasos comprobaciones'.split(' '))
const camposPaso = new Set('id titulo explica cuando region repite existe guarda_si_existe orden manual sugiere opciones entrada etiquetas guarda guarda_en_fichero espera deshace consola usa con calcula si_falla'.split(' '))

export function documentoYaml(texto: string) {
  const contador = new LineCounter()
  const doc = parseDocument(texto, { lineCounter: contador })
  const error = doc.errors[0]
  if (error) {
    let numero = contador.linePos(error.pos[0]).line
    let razon: string = error.code
    if (error.code === 'DUPLICATE_KEY') {
      visit(doc, { Map(_, mapa) {
        const vistas = new Map<string, number>()
        for (const { key } of mapa.items) {
          const pos = (key as { range?: number[] })?.range?.[0]
          if (pos == null) continue
          const nombre = String(key)
          if (pos === error.pos[0] && vistas.has(nombre)) throw new Error(`línea ${numero}: mapping key ${JSON.stringify(nombre)} already defined at line ${vistas.get(nombre)}`)
          vistas.set(nombre, contador.linePos(pos).line)
        }
      } })
    }
    if (error.code === 'TAB_AS_INDENT') razon = 'found character that cannot start any token'
    if (error.code === 'BLOCK_AS_IMPLICIT_KEY') razon = 'mapping values are not allowed in this context'
    if (error.code === 'MISSING_CHAR' && error.message.startsWith('Missing closing')) {
      numero = texto.trimEnd().split('\n').length
      razon = 'found unexpected end of stream'
    }
    if (error.code === 'BAD_INDENT' && /[\[{]\s*$/.test(texto)) {
      numero = texto.trimEnd().split('\n').length
      razon = 'did not find expected node content'
    } else if (error.code === 'BAD_INDENT' && error.message.startsWith('Flow ')) {
      const lista = error.message.startsWith('Flow sequence')
      const inicio = texto.lastIndexOf(lista ? '[' : '{', error.pos[0])
      numero = Math.max(1, contador.linePos(inicio).line - 1)
      razon = `did not find expected ',' or '${lista ? ']' : '}'}'`
    }
    throw new Error(`línea ${numero}: el yaml no se entiende (${razon})`)
  }
  function linea(...camino: (string | number)[]) {
    const nodo = doc.getIn(camino, true) as { range?: number[] } | undefined
    return contador.linePos(nodo?.range?.[0] ?? 0).line
  }
  const errores: { pos: number; texto: string }[] = []
  function revisar(camino: (string | number)[], permitidas: Set<string>) {
    const nodo = doc.getIn(camino, true)
    if (!isMap(nodo)) return
    for (const { key } of nodo.items) {
      const nombre = String(key)
      if (permitidas.has(nombre)) continue
      const pos = (key as { range?: number[] }).range?.[0] ?? 0
      const pista = /[ ()«»]/.test(nombre) ? ': ¿una coma dentro de un texto sin comillas? ponlo entre comillas' : ''
      errores.push({ pos, texto: `línea ${contador.linePos(pos).line}: clave desconocida «${nombre}»${pista}` })
    }
  }
  function comprobarClaves() {
    if (errores.length) throw new Error(errores.sort((a, b) => a.pos - b.pos).map(e => e.texto).join('; '))
  }
  return { dato: doc.toJS({ maxAliasCount: 50 }), linea, revisar, comprobarClaves }
}

const camposValor = new Set('titulo tipo defecto avanzado cuando de dentro_de sin_solape explica crea'.split(' '))
const camposEspera = new Set('orden extrae hasta falla_si dice cada maximo guarda'.split(' '))
const camposComprobacion = new Set('titulo orden region extrae contiene manual usa con cuando variante pista total es'.split(' '))

function decodificar(texto: string, clase: string, ruta: string) {
  const { dato, linea, revisar, comprobarClaves } = documentoYaml(texto)
  if (!dato || typeof dato !== 'object' || Array.isArray(dato)) throw new Error('se esperaba un mapa')
  fuentes.set(dato, { ruta, declarado: String(dato[clase] ?? ''), linea })
  type Camino = (string | number)[]
  function invalido(camino: Camino, valor: unknown): never {
    const texto = Array.isArray(valor) ? '!!seq' : typeof valor === 'object' ? '!!map' : valor
    throw new Error(`línea ${linea(...camino)}: «${texto}» no vale aquí`)
  }
  function objeto(camino: Camino, valor: unknown) {
    if (!valor || typeof valor !== 'object' || Array.isArray(valor)) invalido(camino, valor)
  }
  function filas(camino: Camino, valor: unknown) {
    if (valor == null) return
    if (!Array.isArray(valor)) invalido(camino, valor)
    for (const i of valor.keys()) objeto([...camino, i], valor[i])
  }
  function campos(camino: Camino, claves: string) {
    revisar(camino, new Set(claves.split(' ')))
  }
  if (clase === 'recurso') {
    campos([], 'recurso titulo plural que_es grupo orden servicio global lista detalle ver consola borrar etiquetar desetiquetar explica entrar llega')
    campos(['lista'], 'orden region desde elementos id nombre columnas')
    campos(['entrar'], 'usuario direccion privada clave estado encendida ficheros alias huella si_parada si_no_conecta si_otra_clave')
    campos(['entrar', 'huella'], 'orden extrae')
    campos(['ver'], 'orden elemento campos listas')
    filas(['detalle'], dato.detalle)
    filas(['ver', 'campos'], dato.ver?.campos)
    filas(['ver', 'listas'], dato.ver?.listas)
    for (const i of Object.keys(dato.detalle ?? [])) campos(['detalle', Number(i)], 'titulo recurso filtro')
    for (const i of Object.keys(dato.ver?.campos ?? [])) campos(['ver', 'campos', Number(i)], 'titulo valor recurso')
    for (const i of Object.keys(dato.ver?.listas ?? [])) campos(['ver', 'listas', Number(i)], 'titulo elementos texto')
    if (dato.que_es != null) dato.que_es = String(dato.que_es)
  }
  if (clase === 'lista') campos([], 'lista titulo orden region elementos valor texto')
  if (clase === 'simulacro') campos([], 'simulacro titulo origen tiempo receta variante valores enunciado')
  if (clase === 'tarifa') {
    campos([], 'tarifa titulo moneda fecha fuente tb_en_gb regiones actualiza conceptos')
    campos(['actualiza'], 'orden region fuente productos tramos desde hasta precio')
    for (const k of Object.keys(dato.conceptos ?? {})) {
      const c = dato.conceptos[k] ??= {}
      objeto(['conceptos', k], c)
      campos(['conceptos', k], 'unidad precio tramos de_la_cuenta pide')
      campos(['conceptos', k, 'pide'], 'servicio filtros antes')
      filas(['conceptos', k, 'tramos'], c.tramos)
      for (const i of Object.keys(c.tramos ?? [])) campos(['conceptos', k, 'tramos', Number(i)], 'gb precio')
    }
  }
  if (clase === 'simulacro') for (const k of ['titulo', 'enunciado']) dato[k] = String(dato[k] ?? '')
  if (clase !== 'receta' && clase !== 'pieza') { comprobarClaves(); return dato }
  revisar([], new Set([...cabecera, clase, ...(clase === 'pieza' ? ['sobre'] : [])]))
  for (const clave of ['valores', 'variantes']) {
    if (dato[clave] == null) continue
    objeto([clave], dato[clave])
    for (const k of Object.keys(dato[clave])) {
      objeto([clave, k], dato[clave][k] ??= {})
      if (clave === 'valores') revisar([clave, k], camposValor)
    }
  }
  for (const clave of ['pasos', 'servicios', 'comprobaciones', 'programas']) {
    dato[clave] ??= []
    if (!Array.isArray(dato[clave])) {
      if (typeof dato[clave] === 'object') {
        const tipo = clave === 'pasos' ? 'archivo.Paso' : clave === 'comprobaciones' ? 'archivo.Comprobacion' : 'string'
        throw new Error(`línea ${linea(clave)}: cannot unmarshal !!map into []${tipo}`)
      }
      invalido([clave], dato[clave])
    }
  }
  for (const clave of ['pasos', 'comprobaciones']) {
    filas([clave], dato[clave])
    for (const [i, entrada] of dato[clave].entries()) {
      revisar([clave, i], clave === 'pasos' ? camposPaso : camposComprobacion)
      if (entrada.usa != null) entrada.usa = String(entrada.usa)
      if (clave === 'pasos') {
        revisar(['pasos', i, 'espera'], camposEspera)
        campos(['pasos', i, 'calcula'], 'tarifa escenarios cuenta_por_grupo lineas')
        campos(['pasos', i, 'guarda_en_fichero'], 'ruta extrae')
        for (const k of Object.keys(entrada.si_falla ?? {})) campos(['pasos', i, 'si_falla', k], 'cambia dice')
        filas(['pasos', i, 'calcula', 'lineas'], entrada.calcula?.lineas)
        for (const j of Object.keys(entrada.calcula?.lineas ?? [])) campos(['pasos', i, 'calcula', 'lineas', Number(j)], 'grupo region concepto cantidad cuando')
      } else campos(['comprobaciones', i, 'total'], 'grupo escenario')
    }
  }
  comprobarClaves()
  for (const campo of ['titulo', 'origen', 'grupo', 'describe', 'resumen', 'esquema']) {
    if (typeof dato[campo] === 'object' && dato[campo] !== null) throw new Error(`«${campo}» tiene que ser un texto`)
    dato[campo] = String(dato[campo] ?? '')
  }
  return dato
}

function propios<T>(carpeta: string, clase: string, base: T[], nombre: (x: T) => string) {
  const mapa = new Map(base.map(v => [nombre(v), v]))
  const dir = join(configuracion, deSerie.proveedor, carpeta)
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
      const dato = decodificar(readFileSync(ruta, 'utf8'), clase, ruta)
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

const propias = propios('recetas', 'receta', Object.values(serie), r => r.receta)
const conBorradores = propios('borradores', 'receta', propias, r => r.receta)
export const piezas = propios('piezas', 'pieza', piezasSerie, p => p.pieza)
export const recursos = propios('recursos', 'recurso', tipos, r => r.recurso)
export const origenVariante = new WeakMap<object, { ruta: string; linea: number }>()
function conVariantes(r: Receta): Receta {
  const ruta = join(configuracion, deSerie.proveedor, 'variantes', r.receta + '.yaml')
  if (!existsSync(ruta)) return r
  try {
    const { dato: variantes, linea } = documentoYaml(readFileSync(ruta, 'utf8'))
    const mapa = (v: unknown) => v && typeof v === 'object' && !Array.isArray(v)
    if (!mapa(variantes) || !Object.values(variantes).every(mapa)) throw new Error('una variante son pares «valor: dato»')
    for (const k of Object.keys(variantes)) origenVariante.set(variantes[k], { ruta, linea: linea(k) })
    const combinada = { ...r, variantes: { ...r.variantes, ...variantes } }
    const fuente = fuentes.get(r)
    if (fuente) fuentes.set(combinada, fuente)
    return combinada
  } catch (e) {
    erroresCatalogo.push({ ruta, razon: (e as Error).message })
    return r
  }
}

interface Lista { lista: string; orden: string }
interface Simulacro { simulacro: string; titulo: string; enunciado: string; receta: string; variante?: string; valores?: Record<string, unknown> }
interface Tarifa {
  tarifa: string
  fecha?: string
  conceptos?: Record<string, { precio?: number; tramos?: { gb?: number }[]; pide?: { servicio?: string } }>
  actualiza?: Record<string, string>
}
export const listas = propios('listas', 'lista', Object.values(import.meta.glob<Lista>('../catalogo/aws/listas/*.yaml', { eager: true, import: 'default' })), l => l.lista)
export const tarifas = propios('tarifas', 'tarifa', Object.values(import.meta.glob<Tarifa>('../catalogo/aws/tarifas/*.yaml', { eager: true, import: 'default' })), t => t.tarifa)
export const simulacros = propios('simulacros', 'simulacro', Object.values(import.meta.glob<Simulacro>('../catalogo/aws/simulacros/*.yaml', { eager: true, import: 'default' })), s => s.simulacro)
export const emuladorCatalogo = definicion('emulador', emuladorSerie)
export const todas = conBorradores.map(conVariantes)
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
