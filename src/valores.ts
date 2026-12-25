// =============================================================================
// [CORE] VALORES
// El formulario de una receta: cada valor con su dato y su origen. Los que no
// has tocado se calculan de su plantilla (defecto, variante, patrón, perfil) y
// se recalculan cuando cambia algo de lo que dependen; los tuyos y los
// detectados se quedan como están.
// =============================================================================

import { statSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { completa } from './adjuntos'
import { nombreProveedor, regiones, type Pieza, type Receta } from './catalogo'
import { leerSiNo } from './decodificar'
import { leerMarcas, trocear, type Marca } from './marcas'
import type { hogar } from './opciones'

export type Dato = string | string[]
export type Origen = 'perfil' | 'receta' | 'variante' | 'patrón' | 'detectado' | 'tú' | 'encargo'
export type Perfil = ReturnType<typeof hogar>['perfil']
type Definicion = NonNullable<Receta['valores']>[string]

const lista = (d?: Dato | null) => Array.isArray(d) ? d : d ? [d] : []
const si = (v: unknown) => leerSiNo(String(v ?? '')) === true
export const comoTexto = (d: Dato) => Array.isArray(d) ? d.join(', ') : d

export class Valor {
  plantilla: Dato
  dato: Dato = ''
  escrita: boolean              // la plantilla está puesta, aunque sea vacía
  hay = false                   // y por tanto el dato
  origen: Origen
  fijo = false                  // tuyo o detectado: no se recalcula

  constructor(readonly nombre: string, readonly def: Definicion) {
    this.plantilla = def.defecto ?? ''
    this.escrita = def.defecto != null
    this.origen = origenDe(this.plantilla)
  }

  get texto() { return comoTexto(this.dato) }
  get titulo() { return this.def.titulo || this.nombre }
  get avanzado() { return si(this.def.avanzado) }

  porDefecto() {
    this.plantilla = this.def.defecto ?? ''
    this.escrita = this.def.defecto != null
    this.origen = origenDe(this.plantilla)
    this.fijo = false
  }

  fijar(dato: Dato, origen: Origen) {
    this.plantilla = this.dato = dato
    this.origen = origen
    this.fijo = this.escrita = this.hay = true
  }
}

// De un patrón si es solo eso, del perfil si solo usa el perfil y, si no, de la
// receta.
function origenDe(d: Dato): Origen {
  if (Array.isArray(d) || !d) return 'receta'
  let marcas: Marca[]
  try { marcas = leerMarcas(d) } catch { return 'receta' }
  if (!marcas.length) return 'receta'
  if (marcas.length === 1 && marcas[0].clase === 'patron' && d === `{${marcas[0].texto}}`) return 'patrón'
  return marcas.every(m => !m.clase && m.nombre === 'perfil') ? 'perfil' : 'receta'
}

// Un «cuando»: el sí/no del que depende y si va negado.
export function condicion(cuando: string) {
  const c = cuando.trim(), negada = c.startsWith('no ')
  return { valor: negada ? c.slice(3).trim() : c, negada }
}

// Un dato del perfil por su camino con puntos, como está escrito en el archivo.
export function datoDePerfil(perfil: Perfil, camino: string) {
  let actual: any = { ...perfil.datos, alumno: perfil.alumno, nombre_completo: perfil.nombre_completo ?? '' }
  for (const parte of camino.split('.')) {
    if (!actual || typeof actual !== 'object' || Array.isArray(actual) || !Object.hasOwn(actual, parte)) return
    actual = actual[parte]
  }
  if (typeof actual === 'boolean') return actual ? 'sí' : 'no'
  if (typeof actual === 'number') return Number.isInteger(actual) ? BigInt(actual).toString() : String(actual)
  if (typeof actual === 'string') return actual
}

export class Formulario {
  variante = ''
  readonly receta: Receta | Pieza
  readonly valores: Valor[]
  private por: Map<string, Valor>
  private cuenta = ''
  private region = ''
  private mirando = new Set<string>()

  constructor(receta: Receta | Pieza, readonly perfil: Perfil) {
    this.receta = completa(receta)
    this.valores = Object.entries(this.receta.valores ?? {}).map(([k, def]) => new Valor(k, def))
    this.por = new Map(this.valores.map(v => [v.nombre, v]))
    this.recalcular()
  }

  valor(nombre: string) { return this.por.get(nombre) }

  // Fija un valor con otro origen: lo que un paso le da a una pieza.
  poner(nombre: string, texto: string, origen: Origen) {
    const v = this.por.get(nombre)
    if (!v) throw new Error(`no hay ningún valor «${nombre}»`)
    v.fijar(leer(v, texto), origen)
    this.recalcular()
  }

  cambiar(nombre: string, texto: string) {
    const v = this.por.get(nombre)
    if (!v) throw new Error(`la receta no tiene ningún valor «${nombre}»`)
    const dato = leer(v, texto)
    this.relacionar(v, dato)
    v.fijar(dato, 'tú')
    this.recalcular()
  }

  // Lo que nubeiro averigua no pisa lo que has escrito tú.
  detectar(nombre: string, texto: string) {
    const v = this.por.get(nombre)
    if (!v || v.origen === 'tú') return
    v.fijar(leer(v, texto), 'detectado')
    this.recalcular()
  }

  ponerContexto(cuenta: string, region: string) {
    this.cuenta = cuenta
    this.region = region
    this.recalcular()
  }

  // Los que la variante no dice vuelven a su defecto, salvo los tuyos y los
  // detectados.
  elegirVariante(nombre: string) {
    const { variantes = {} } = this.receta
    if (!Object.hasOwn(variantes, nombre)) throw new Error(`la receta no tiene ninguna variante «${nombre}»`)
    for (const v of this.valores) if (v.origen === 'variante') v.porDefecto()
    for (const [k, dato] of Object.entries(variantes[nombre])) {
      const v = k === 'describe' ? undefined : this.por.get(k)
      if (v) Object.assign(v, { plantilla: (dato as Dato | null) ?? '', escrita: dato != null, origen: 'variante', fijo: false })
    }
    this.variante = nombre
    this.recalcular()
  }

  // Un sí/no que no se pregunta no activa nada: el nat sin subred privada no
  // está a sí.
  si(nombre: string) {
    const v = this.por.get(nombre)
    return !!v && this.visible(nombre) && !Array.isArray(v.dato) && si(v.dato)
  }

  visible(nombre: string): boolean {
    const v = this.por.get(nombre)
    // GUARD -> «a cuando b, b cuando a» no se cumple nunca, y no cuelga.
    if (!v || this.mirando.has(nombre)) return false
    this.mirando.add(nombre)
    try { return this.cumple(v.def.cuando) }
    finally { this.mirando.delete(nombre) }
  }

  cumple(cuando: string | string[] | null = ''): boolean {
    return lista(cuando).every(c => {
      if (!c.trim()) return true
      const { valor, negada } = condicion(c)
      return this.si(valor) !== negada
    })
  }

  validar() {
    const errores: string[] = []
    for (const v of this.valores) {
      if (!this.visible(v.nombre)) continue
      try {
        leer(v, v.texto)
        this.relacionar(v, v.dato)
      } catch (e) { errores.push((e as Error).message) }
    }
    return errores
  }

  // Las carpetas con «crea» que se preguntan: tienen que estar antes de empezar.
  carpetasPorCrear() {
    return this.valores.filter(v => v.def.tipo === 'carpeta' && si(v.def.crea) && this.visible(v.nombre) && v.texto).map(v => v.texto)
  }

  // Como quedan apuntados en una ejecución.
  apuntados() {
    return this.valores.map(({ nombre, dato, hay, origen }) => ({
      nombre, origen, dato: Array.isArray(dato) ? { lista: dato, es_lista: true, hay } : { texto: dato, hay },
    }))
  }

  // Lo que se guardaría como variante: los de la elegida y los tuyos.
  paraVariante() {
    return Object.fromEntries(this.valores.filter(v => v.origen === 'variante' || v.origen === 'tú').map(v => [v.nombre, v.plantilla]))
  }

  // Un texto con los valores de ahora, el perfil y los patrones.
  resolver(texto: string) {
    const hechos = new Set(this.valores.map(v => v.nombre))
    return this.reemplazar(texto, m => this.esAlumno(m) ? this.perfil.alumno : this.marca(m, hechos, new Set()))
  }

  // Un cidr tiene que caber en el que dice «dentro_de» y no pisar a los de
  // «sin_solape». Lo que todavía no se sabe no se compara.
  private relacionar(v: Valor, dato: Dato) {
    if (v.def.tipo !== 'cidr' || Array.isArray(dato)) return
    const suyo = leerCidr(dato)
    if (!suyo) return
    const padre = this.por.get(v.def.dentro_de ?? '')
    if (padre && !cabe(dato, padre.texto)) {
      throw new Error(`${v.titulo}: ${dato} no cabe en ${padre.titulo} (${padre.texto})`)
    }
    for (const nombre of lista(v.def.sin_solape)) {
      const otro = this.por.get(nombre)
      if (otro && this.visible(nombre) && solapa(otro.texto, dato)) throw new Error(`${v.titulo}: ${dato} pisa a ${otro.titulo} (${otro.texto})`)
    }
  }

  // ---------------------------------------------------------------------------
  // CALCULAR
  // ---------------------------------------------------------------------------

  private recalcular() {
    const hechos = new Set(this.valores.filter(v => v.fijo).map(v => v.nombre))
    for (const v of this.valores) this.calcular(v, hechos, new Set())
    // MOTIVO -> Un valor que no se pregunta vale su defecto, no lo que diga la
    // variante. Se mira después, con los sí/no ya calculados; la plantilla de la
    // variante se queda para guardarla.
    for (const v of this.valores) {
      if (v.origen !== 'variante' || !v.def.cuando || this.visible(v.nombre)) continue
      const { plantilla, escrita } = v
      Object.assign(v, { plantilla: v.def.defecto ?? '', escrita: v.def.defecto != null })
      hechos.delete(v.nombre)
      try { this.calcular(v, hechos, new Set()) }
      finally { Object.assign(v, { plantilla, escrita }) }
    }
  }

  private calcular(v: Valor, hechos: Set<string>, visitando: Set<string>) {
    if (hechos.has(v.nombre)) return
    if (visitando.has(v.nombre)) throw new Error(`el valor «${v.nombre}» depende de sí mismo`)
    visitando.add(v.nombre)
    try {
      const resolver = (texto: string) => this.reemplazar(texto, m => this.marca(m, hechos, visitando))
      let dato: Dato = Array.isArray(v.plantilla) ? v.plantilla.map(resolver) : resolver(v.plantilla)
      if (typeof dato === 'string') {
        if (v.def.tipo === 'lista') dato = partirLista(dato)
        else if (v.def.tipo === 'carpeta') dato = conHome(dato)
        else if (v.def.tipo === 'si_no') dato = siNo(dato) ?? dato
      }
      v.dato = dato
      v.hay = v.escrita || Array.isArray(dato)
      hechos.add(v.nombre)
    } finally { visitando.delete(v.nombre) }
  }

  private reemplazar(texto: string, cambiar: (m: Marca) => string) {
    return trocear(texto).map(t => typeof t === 'string' ? t : cambiar(t)).join('')
  }

  private esAlumno(m: Marca) { return !m.clase && m.nombre === 'alumno' && !this.por.has('alumno') }

  // Una marca dentro de la plantilla de un valor. Lo que todavía no se sabe (la
  // cuenta sin conectar) sale como «<cuenta>».
  private marca(m: Marca, hechos: Set<string>, visitando: Set<string>): string {
    if (m.clase === 'patron') {
      const patron = [this.receta.patrones, this.perfil.patrones].find(p => p && Object.hasOwn(p, m.nombre))?.[m.nombre]
      if (patron === undefined) throw new Error(`no hay ningún patrón «${m.nombre}» en el perfil ni en la receta`)
      return this.reemplazar(patron, dentro => !dentro.clase && dentro.nombre === 'papel' ? m.papel
        : this.esAlumno(dentro) ? this.perfil.alumno : this.marca(dentro, hechos, visitando))
    }
    if (m.clase) return `{${m.texto}}`
    if (m.nombre === 'perfil') return datoDePerfil(this.perfil, m.campo) ?? sinDato(m.campo)
    if (m.nombre === 'cuenta') return !this.cuenta ? `<${m.texto}>` : m.campo === 'fin' ? this.cuenta.slice(-4) : this.cuenta
    if (m.nombre === 'region') return this.region || '<region>'
    const otro = this.por.get(m.nombre)
    if (!otro) return `{${m.texto}}`
    this.calcular(otro, hechos, visitando)
    return otro.texto
  }
}

export function sinDato(campo: string): never { throw new Error(`el perfil no tiene «${campo}»`) }

// -----------------------------------------------------------------------------
// TIPOS
// -----------------------------------------------------------------------------

const tamaño = /^\s*([0-9]+(?:[.,][0-9]+)?)\s*(MB|GB|TB)\s*$/i
const siNo = (texto: string) => ({ true: 'sí', false: 'no' })[String(leerSiNo(texto))]

export function esNumero(texto: string) {
  return /^[-+]?(inf|infinity|nan)$/i.test(texto) || /^[-+]?0x([\da-f_]+\.?[\da-f_]*|\.[\da-f_]+)p[-+]?\d+$/i.test(texto)
    || (/^[-+]?(\d+\.?\d*|\.\d+)(e[-+]?\d+)?$/i.test(texto) && Number.isFinite(Number(texto)))
}

// Lo escrito a mano, como dato de su tipo. Falla diciendo por qué no vale.
function leer(v: Valor, escrito: string): Dato {
  const texto = escrito.trim(), mal = (razon: string): never => { throw new Error(`${v.titulo}: ${razon}`) }
  const { tipo, de } = v.def
  if (tipo === 'cidr') {
    const red = leerCidr(texto) ?? mal(`«${texto}» no es un cidr`)
    const inicio = base(red.ip, red.bits)
    if (inicio !== red.ip) mal(`«${texto}» no empieza la red; sería ${[24, 16, 8, 0].map(n => inicio >>> n & 255).join('.')}/${red.bits}`)
  } else if (tipo === 'numero') {
    if (!esNumero(texto.replace(',', '.'))) mal(`«${texto}» no es un número`)
  } else if (tipo === 'si_no') return siNo(texto) ?? mal(`«${texto}» no es sí ni no`)
  else if (tipo === 'region') {
    if (regiones.length && !regiones.includes(texto)) mal(`«${texto}» no es una región de ${nombreProveedor}`)
  } else if (tipo === 'eleccion') {
    if (Array.isArray(de) && !de.includes(texto)) mal(`«${texto}» no es una de: ${de.join(', ')}`)
  } else if (tipo === 'tamaño') {
    const [, n, unidad] = tamaño.exec(texto) ?? mal(`«${texto}» no es un tamaño; escribe por ejemplo 500 GB o 5 TB`)
    return `${n} ${unidad.toUpperCase()}`
  } else if (tipo === 'lista') return partirLista(texto)
  else if (tipo === 'carpeta') {
    const ruta = conHome(texto)
    let carpeta: boolean | undefined
    try { carpeta = statSync(ruta).isDirectory() }
    catch (e) {
      // Con «crea», la carpeta puede faltar: se crea al empezar a ejecutar.
      if (si(v.def.crea) && (e as NodeJS.ErrnoException).code === 'ENOENT') return ruta
      mal(`no hay ninguna carpeta «${texto}»`)
    }
    if (!carpeta) mal(`«${texto}» no es una carpeta`)
    return ruta
  }
  return texto
}

function partirLista(texto: string) { return texto.split(',').map(e => e.trim()).filter(Boolean) }

// Los programas que se lanzan sin shell no entienden «~».
export function conHome(ruta: string) { return ruta === '~' || ruta.startsWith('~/') ? join(homedir(), ruta.slice(1)) : ruta }

export function gigas(texto: string, tbEnGB: number) {
  const [, n, unidad] = tamaño.exec(texto) ?? []
  if (!n) throw new Error(`«${texto}» no es un tamaño`)
  const cantidad = Number(n.replace(',', '.'))
  return { TB: cantidad * tbEnGB, MB: cantidad / tbEnGB }[unidad.toUpperCase()] ?? cantidad
}

function leerCidr(texto: string) {
  const partes = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/.exec(texto)?.slice(1)
  if (!partes || partes.some(p => p.length > 1 && p[0] === '0')) return
  const [bits, ...octetos] = [Number(partes[4]), ...partes.slice(0, 4).map(Number)]
  if (bits > 32 || octetos.some(o => o > 255)) return
  return { ip: octetos.reduce((ip, o) => ip * 256 + o, 0), bits }
}

const base = (ip: number, bits: number) => bits ? (ip & (0xffffffff << (32 - bits))) >>> 0 : 0

// Si una red va dentro de otra. Lo que no es una red no se compara.
export function cabe(red: string, padre: string) {
  const suya = leerCidr(red), otra = leerCidr(padre)
  return !suya || !otra || suya.bits >= otra.bits && base(suya.ip, otra.bits) === base(otra.ip, otra.bits)
}

// La siguiente red libre dentro de otra, empezando por «desde» si cabe en ella.
export function redLibre(padre: string, desde: string, ocupadas: string[]) {
  const red = leerCidr(padre), primera = leerCidr(desde)
  if (!red || !primera) return
  const bits = Math.max(primera.bits, red.bits), paso = 2 ** (32 - bits), dentro = (ip: number) => base(ip, red.bits) === base(red.ip, red.bits)
  const escrita = (ip: number) => `${[24, 16, 8, 0].map(n => ip >>> n & 255).join('.')}/${bits}`
  const cuantas = 2 ** (bits - red.bits)
  // La de serie (10.0.1.0/24) lleva la misma posición a otra red: 192.168.1.0/24.
  const salto = dentro(primera.ip) ? (primera.ip - base(red.ip, red.bits)) / paso : Math.min(1, cuantas - 1)
  for (let i = 0; i < Math.min(cuantas, 4096); i++) {
    const libre = escrita(base(red.ip, red.bits) + (Math.floor(salto) + i) % cuantas * paso)
    if (!ocupadas.some(o => solapa(o, libre))) return libre
  }
}

export function solapa(a: string, b: string) {
  const x = leerCidr(a), y = leerCidr(b)
  if (!x || !y) return false
  const bits = Math.min(x.bits, y.bits)
  return base(x.ip, bits) === base(y.ip, bits)
}
