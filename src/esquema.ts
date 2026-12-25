// =============================================================================
// [CORE] ESQUEMA
// De los pasos de una receta y sus valores, qué recursos quedan, dentro de qué va cada
// uno y qué los une. Qué es cada cosa lo dice el catálogo: «dibujo» en el tipo de recurso
// y «dibuja» en el paso. Pintarlo es de src/cajas.ts.
// =============================================================================

import { dibujar, type Caja, type Union } from './cajas'
import { buscarPieza, buscarRecurso, cambiosDibujo, type Dibuja, type Paso, type Pieza, type Receta } from './catalogo'
import { leerSiNo } from './decodificar'
import { leerMarcas, type Marca } from './marcas'
import { Formulario } from './valores'

interface Nodo {
  id: string
  tipo: string                  // vacío: algo de fuera (internet, tu ip)
  nombre: string
  region: string
  paso: string                  // el que lo crea; vacío si solo se nombra
  madre?: Nodo
  lleva: Set<Nodo>
  notas: Set<string>
}
interface Hilo { de: Nodo; a: Nodo; texto: string }
type Definicion = NonNullable<Receta['valores']>[string]
interface Resuelto { texto: string; nodos: Nodo[] }

export interface Esquema {
  cajas: Caja[]
  uniones: Union[]
  donde: Map<string, string>    // cada paso, la caja en la que se ve lo que hace
}

const si = (v: unknown) => leerSiNo(String(v ?? '')) === true
const lista = <T>(d?: T | T[] | null): T[] => Array.isArray(d) ? d : d == null ? [] : [d]
const dibujoDe = (tipo: string) => buscarRecurso(tipo)?.dibujo ?? {}
const rotulo = (tipo: string) => dibujoDe(tipo).nombre || buscarRecurso(tipo)?.titulo || tipo
const puesto = (n: Nodo) => si(dibujoDe(n.tipo).puesto)
const cambiar = (texto: string) => cambiosDibujo.reduce((t, { si, pon }) => t.replace(si, pon), texto.trim().replace(/\s+/g, ' '))
const guardados = (p: Paso) => [...Object.keys(p.guarda ?? {}), ...Object.keys(p.guarda_si_existe ?? {}), ...typeof p.espera === 'object' ? Object.keys(p.espera?.guarda ?? {}) : []]

// Lo que se ve desde una receta, o desde una pieza a la que se le han dado sus valores.
class Alcance {
  readonly datos = new Map<string, Nodo[]>()                  // lo guardado por los pasos y lo que se le da a la pieza
  elemento?: Resuelto

  constructor(readonly form: Formulario, readonly montaje: Montaje) {}

  private poner(m: Marca, nodos: Nodo[]) {
    if (nodos.length) return nodos.map(n => n.nombre).join(', ')
    if (!m.clase && m.nombre === 'elemento') return this.elemento?.texto ?? ''
    if (m.texto === 'mi_ip') return 'mi ip'
    try { return this.form.resolver(`{${m.texto}}`).replace(/^\{(\w+)\}$/, '') } catch { return '' }
  }

  private nodos(m: Marca) {
    if (m.clase) return []
    if (m.nombre === 'elemento') return this.elemento?.nodos ?? []
    return this.datos.get(m.nombre) ?? []
  }

  // Un texto con lo suyo puesto y los recursos que nombra. «def» es el valor al que va: si
  // pide un recurso, se busca por su nombre y, si no es de aquí, ya estaba en la cuenta.
  resolver(texto = '', def?: Definicion): Resuelto {
    let marcas: Marca[]
    try { marcas = leerMarcas(texto) } catch { return { texto, nodos: [] } }
    const nodos = marcas.flatMap(m => this.nodos(m))
    let i = 0
    const puesto = texto.replace(/\{[^{}]*\}/g, () => { const m = marcas[i++]; return this.poner(m, this.nodos(m)) })
    if (nodos.length) return { texto: puesto, nodos }
    const unica = marcas.length === 1 && texto.trim() === `{${marcas[0].texto}}` ? this.form.valor(marcas[0].nombre)?.def : undefined
    const suya = [def, unica].find(d => typeof d?.de === 'string' && buscarRecurso(d.de)), tipo = suya && buscarRecurso(suya.de as string)!.recurso
    if (!tipo) return { texto: puesto, nodos }
    const dicho = puesto.trim(), hay = this.montaje.llamado(tipo, dicho)
    if (hay) return { texto: puesto, nodos: [hay] }
    // Lo que guardó un paso que no dice qué es no se inventa.
    const deUnPaso = marcas.some(m => !m.clase && !this.form.valor(m.nombre) && !['perfil', 'cuenta', 'region', 'elemento'].includes(m.nombre))
    if (suya.tipo !== 'recurso' && suya.tipo !== 'lista' || deUnPaso) return { texto: puesto, nodos }
    return { texto: puesto, nodos: dicho || suya.tipo === 'recurso' ? [this.montaje.nuevo(tipo, dicho || 'sin elegir')] : [] }
  }
}

class Montaje {
  nombres = new Map<string, string>()                           // cómo se llama lo que ya estaba en la cuenta, por su id
  nodos: Nodo[] = []
  hilos: Hilo[] = []
  region = ''
  paso = ''
  readonly tocan = new Map<string, Nodo>()                      // los pasos que no crean nada, y sobre qué actúan

  llamado(tipo: string, id: string) { const nombre = this.nombres.get(id) ?? id; return nombre ? this.nodos.findLast(n => n.tipo === tipo && n.nombre === nombre && (!n.region || !this.region || n.region === this.region)) ?? this.nodos.findLast(n => n.tipo === tipo && n.nombre === nombre) : undefined }

  nuevo(tipo: string, nombre: string, paso = '') {
    const n: Nodo = { id: paso || `${tipo}:${nombre}`, tipo, nombre: this.nombres.get(nombre) ?? nombre, region: this.region, paso, lleva: new Set(), notas: new Set() }
    for (let i = 2; this.nodos.some(o => o.id === n.id); i++) n.id = `${paso || `${tipo}:${nombre}`}:${i}`
    this.nodos.push(n)
    return n
  }

  // Lo de fuera de la nube, o un recurso que tiene ese texto a la vista: su cidr.
  fuera(texto: string) {
    return this.nodos.find(n => n.tipo && n.notas.has(texto)) ?? this.nodos.find(n => !n.tipo && n.nombre === texto) ?? Object.assign(this.nuevo('', texto), { region: '' })
  }

  // El primer sitio, por orden de preferencia, al que se llega desde lo que usa.
  sitio(tipo: string, desde: Nodo[]) {
    for (const t of dibujoDe(tipo).dentro_de ?? []) {
      const vistos = new Set(desde)
      for (const n of vistos) { if (n.tipo === t) return n; if (n.madre) vistos.add(n.madre) }
    }
  }

  quitar(n: Nodo) {
    this.nodos = this.nodos.filter(o => o !== n)
    this.hilos = this.hilos.filter(h => h.de !== n && h.a !== n)
    for (const o of this.nodos) o.lleva.delete(n)
  }

  // Lo que un paso pone en el dibujo. «usa» son los recursos que se le dan.
  apuntar(p: Paso, a: Alcance, usa: Nodo[], sobre?: Nodo) {
    const dichos = p.dibuja === 'no' ? [] : lista(p.dibuja).filter(d => a.form.cumple(d.cuando)), es = dichos.find(d => d.es)
    const tipo = p.dibuja === 'no' ? '' : buscarRecurso(es?.es ?? p.consola ?? '')?.recurso ?? ''
    let suyo = sobre
    if (tipo) {
      const nombre = dichos.find(d => d.nombre)?.nombre ?? nombreEn(a.form)
      suyo = this.nuevo(tipo, cambiar(nombre ? a.resolver(nombre).texto : '') || p.titulo || p.id, this.paso)
      suyo.madre = this.sitio(tipo, usa)
      for (const n of usa) if (n !== suyo.madre && puesto(n) && !(dibujoDe(tipo).dentro_de ?? []).includes(n.tipo)) suyo.lleva.add(n)
      for (const k of guardados(p)) a.datos.set(k, [suyo])
    }
    const punta = (texto: string | undefined, d: Dibuja) => {
      if (texto === undefined) return suyo ? [suyo] : []
      const { nodos, texto: dicho } = a.resolver(texto, definicion(texto, a.form))
      return nodos.length || !si(d.fuera) || !dicho.trim() ? nodos : [this.fuera(cambiar(dicho))]
    }
    for (const d of dichos) {
      if (d.va_en && suyo) punta(d.va_en, d).forEach(n => n.lleva.add(suyo))
      if (d.quita) punta(d.quita, d).forEach(n => this.quitar(n))
      for (const n of d.nota || d.lleva || d.dentro ? punta(d.en, d) : []) {
        const nota = d.nota && cambiar(a.resolver(d.nota).texto)
        if (nota) n.notas.add(nota)
        if (d.lleva) punta(d.lleva, d).forEach(o => n.lleva.add(o))
        if (d.dentro) n.madre = this.sitio(n.tipo, punta(d.dentro, d)) ?? n.madre
      }
      if (d.de !== undefined || d.a !== undefined) for (const de of punta(d.de, d)) for (const hacia of punta(d.a, d)) {
        this.hilos.push({ de, a: hacia, texto: cambiar(a.resolver(d.texto).texto) })
      }
    }
    return !!tipo || dichos.length > 0 || p.dibuja === 'no'
  }

  // Dónde se ve algo: ello mismo o, si se lleva puesto, quien lo lleva.
  visibles(n: Nodo, antes = new Set<Nodo>()): Nodo[] {
    if (!n.tipo || !puesto(n) || antes.has(n)) return [n]
    antes.add(n)
    const lo = this.nodos.filter(o => o.lleva.has(n))
    return lo.length ? [...new Set(lo.flatMap(o => this.visibles(o, antes)))] : [n]
  }

  acabar(): Esquema {
    const aparte = new Set(this.nodos.filter(n => !n.tipo || this.visibles(n)[0] === n)), dentro = (a: Nodo, b: Nodo) => { for (let m = b.madre; m; m = m.madre) if (m === a) return true; return false }
    const notas = new Map([...aparte].map(n => [n, new Set(n.notas)])), uniones = new Map<string, { de: Nodo; a: Nodo; textos: Set<string> }>()
    for (const n of this.nodos) if (!aparte.has(n)) for (const v of this.visibles(n)) for (const x of n.notas) notas.get(v)?.add(x)
    for (const h of this.hilos) for (const de of this.visibles(h.de)) for (const a of this.visibles(h.a)) {
      // Una caja y lo que lleva dentro no se unen con una línea: se dice dentro.
      if (de === a) { if (h.texto) notas.get(a)!.add(`${h.texto} entre sí`) }
      else if (dentro(de, a)) notas.get(a)!.add(`${h.texto} desde ${de.nombre}`.trim())
      else if (dentro(a, de)) notas.get(de)!.add(`${h.texto} hacia ${a.nombre}`.trim())
      else {
        const u = uniones.get(`${de.id}\n${a.id}`) ?? { de, a, textos: new Set<string>() }
        if (h.texto) u.textos.add(h.texto)
        uniones.set(`${de.id}\n${a.id}`, u)
      }
    }
    const llevado = (n: Nodo, antes = new Set<Nodo>([n])): string[] => [...n.lleva].flatMap(o => antes.has(o) ? [] : (antes.add(o), [`${rotulo(o.tipo)} ${o.nombre}`, ...llevado(o, antes)]))
    const caja = (n: Nodo): Caja => {
      if (!n.tipo) return { id: n.id, titulo: n.nombre, suelto: true }
      const hijas = [...aparte].filter(o => o.madre === n).map(caja), lineas = [...new Set([...notas.get(n)!, ...llevado(n)])]
      return hijas.length ? { id: n.id, titulo: `${rotulo(n.tipo)} · ${n.nombre}`, lineas, dentro: hijas } : { id: n.id, titulo: rotulo(n.tipo), lineas: [n.nombre, ...lineas] }
    }
    // Algo de fuera que ya no une nada no se pinta.
    const unidos = new Set([...uniones.values()].flatMap(u => [u.de, u.a])), raices = [...aparte].filter(n => n.tipo ? !n.madre || !aparte.has(n.madre) : unidos.has(n))
    const regiones = new Set(raices.map(n => n.region).filter(Boolean)), de = (r: string) => raices.filter(n => n.tipo && n.region === r).map(caja)
    const cajas = [
      ...raices.filter(n => !n.tipo).map(caja),
      ...regiones.size > 1 ? [...regiones].map(r => ({ id: `region:${r}`, titulo: `región ${r}`, dentro: de(r) })) : raices.filter(n => n.tipo && n.region).map(caja), ...de(''),
    ]
    const donde = new Map(this.nodos.map(n => [n.paso || n.id, this.visibles(n)[0].id]))
    for (const [paso, n] of this.tocan) if (!donde.has(paso)) donde.set(paso, this.visibles(n)[0].id)
    return { cajas, donde, uniones: [...uniones.values()].map(u => ({ de: u.de.id, a: u.a.id, texto: [...u.textos].join(', ') || undefined })) }
  }
}

// El valor que nombra lo que crea una pieza: el primero que acaba en «_nombre».
function nombreEn(f: Formulario) {
  const v = f.valores.find(v => v.nombre.endsWith('_nombre') && v.def.tipo !== 'recurso' && v.def.tipo !== 'lista')
  return v && `{${v.nombre}}`
}

function definicion(texto: string, f: Formulario) {
  const nombre = /^\s*\{(\w+)\}\s*$/.exec(texto)?.[1]
  return nombre ? f.valor(nombre)?.def : undefined
}

export function esquemaDe(form: Formulario, { cuenta = '', region = '', nombres = new Map<string, string>() } = {}): Esquema {
  const m = Object.assign(new Montaje(), { nombres }), a = new Alcance(form, m)
  for (const p of form.receta.pasos) {
    if (!form.cumple(p.cuando)) continue
    m.region = p.region ? a.resolver(p.region).texto : ''
    const suya = p.repite ? form.valor(p.repite) : undefined
    const vueltas: (Resuelto | undefined)[] = !p.repite ? [undefined] : suya ? lista(suya.dato).map(texto => ({ texto, nodos: [] })) : [{ texto: '…', nodos: a.datos.get(p.repite) ?? [] }]
    for (const elemento of vueltas) {
      a.elemento = elemento
      m.paso = p.id
      if (!p.usa) {
        m.apuntar(p, a, valoresUsados(p, a))
        continue
      }
      const pieza = buscarPieza(p.usa)
      if (!pieza) continue
      const guarda = usar(pieza, p, a, m, { cuenta, region: m.region || region })
      if (!guarda) continue
      if (Object.keys(p.guarda ?? {}).length) for (const [k, de] of Object.entries(p.guarda!)) { const n = guarda.get(de); if (n) a.datos.set(k, n) }
      else for (const [k, n] of guarda) a.datos.set(k, n)
    }
  }
  return m.acabar()
}

// Los pasos que lanzan algo y no dicen qué monta: con uno así, el esquema tiene un hueco.
export function pasosSinDibujo(r: Receta | Pieza) {
  const dice = (p: Paso) => !!p.consola || !!p.dibuja
  return r.pasos.filter(p => {
    const pieza = p.usa ? buscarPieza(p.usa) : undefined
    return p.usa ? !pieza || !pieza.sobre && !pieza.pasos.some(dice) : p.orden && !dice(p)
  }).map(p => p.id)
}

// Los recursos que nombra un paso con su propia orden.
function valoresUsados(p: Paso, a: Alcance) {
  let marcas: Marca[] = []
  try { marcas = leerMarcas([p.orden, ...lista(p.dibuja === 'no' ? [] : p.dibuja).map(d => d.dentro)].join(' ')) } catch { /* lo dice el validador */ }
  return marcas.flatMap(m => m.clase ? [] : a.datos.get(m.nombre) ?? [])
}

// Los pasos de una pieza, con lo que le da el de la receta. Devuelve lo que guarda, o nada
// si no se sabe qué hace en el dibujo.
function usar(pieza: Pieza, p: Paso, fuera: Alcance, m: Montaje, lugar: { cuenta: string; region: string }) {
  let form: Formulario
  try { form = new Formulario(pieza, fuera.form.perfil); form.ponerContexto(lugar.cuenta, lugar.region) } catch { return }
  const a = new Alcance(form, m), dados = new Map<string, Nodo[]>()
  for (const [k, dato] of Object.entries(p.con ?? {})) {
    const def = form.valor(k)?.def
    if (!def) continue
    const partes = def.tipo === 'lista' ? lista(dato).flatMap(t => t.split(',')) : lista(dato), leidas = partes.map(t => fuera.resolver(t.trim(), def))
    try { form.poner(k, leidas.map(l => l.texto).join(','), 'receta') } catch { /* lo dice el validador */ }
    dados.set(k, leidas.flatMap(l => l.nodos))
  }
  // Lo que no se le da sale de su defecto: puede ser el nombre de algo ya creado.
  for (const v of form.valores) {
    const nodos = dados.get(v.nombre) ?? (typeof v.def.de === 'string' ? a.resolver(v.texto, v.def).nodos : [])
    if (nodos.length && form.visible(v.nombre)) a.datos.set(v.nombre, nodos)
  }
  const usa = [...new Set([...a.datos.values()].flat())], pide = form.valores.find(v => v.def.tipo === 'recurso' && (!pieza.sobre || v.def.de === pieza.sobre))
  const sobre = pide && a.datos.get(pide.nombre)?.[0]
  if (sobre) m.tocan.set(p.id, sobre)
  let dicho = false
  for (const sp of form.receta.pasos) if (form.cumple(sp.cuando)) dicho = m.apuntar(sp, a, usa, sobre) || dicho
  // Una pieza tuya que no dice cómo se dibuja: se apunta en lo que toca.
  if (!dicho && sobre) { sobre.notas.add(pieza.titulo || pieza.pieza); dicho = true }
  // Solo lo que guarda: sus valores se llaman como quiera y no son de la receta.
  return dicho ? new Map([...a.datos].filter(([k]) => form.receta.pasos.some(p => guardados(p).includes(k)))) : undefined
}

// El esquema de una receta con estos valores, en líneas de esas columnas como mucho. Lo que
// hace «paso» va señalado.
export function pintarEsquema(form: Formulario, columnas: number, { cuenta = '', region = '', nombres, paso = '', ...como }: { cuenta?: string; region?: string; nombres?: Map<string, string>; color?: boolean; paso?: string; alto?: number } = {}) {
  const e = esquemaDe(form, { cuenta, region, nombres })
  return { ...e, ...dibujar(e.cajas, e.uniones, columnas, { ...como, señalada: e.donde.get(paso) }) }
}
