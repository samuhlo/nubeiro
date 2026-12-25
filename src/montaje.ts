// =============================================================================
// [CORE] MONTAJE
// Una receta que se construye pieza a pieza: cada cosa es una pieza con lo que se le ha
// cambiado y con qué está conectada. Qué se puede conectar con qué lo dice el catálogo. Se
// escribe como una receta cualquiera, y se vuelve a leer de ella.
// =============================================================================

import { buscarPieza, buscarRecurso, fuentes, nombreProveedor, piezas, programa, recursos, serviciosNube, type Paso, type Pieza, type Receta } from './catalogo'
import { decodificar, leerSiNo } from './decodificar'
import { esquemaDe } from './esquema'
import { formatos } from './formato'
import { escalar } from './hoja'
import { leerMarcas } from './marcas'
import { cabe, comoTexto, Formulario, redLibre, solapa, type Perfil } from './valores'

type Definicion = NonNullable<Receta['valores']>[string]
// «red» son sus direcciones, si las tiene, y «ocupadas» las que ya usa lo que lleva dentro.
export interface DeCuenta { tipo: string; id: string; nombre: string; red?: string; ocupadas?: string[] }
export interface Cosa {
  readonly id: string                     // también su paso, y el principio de sus valores
  readonly pieza?: Pieza
  readonly cuenta?: DeCuenta              // en vez de pieza: ya estaba en la cuenta
  valores: Map<string, string>            // lo que no va de serie, como lo diría la pieza
  autos: Set<string>                      // de esos, los que puso nubeiro y puede recolocar
  usa: Map<string, string[]>              // valor → las cosas con las que está conectado
  defs?: Map<string, Definicion>          // como estaban escritos, al abrir una receta
  titulo?: string
}
export interface Falta { cosa: string; valor?: string; razon: string }
export interface Aviso extends Falta { ofrece?: string[] }                  // las piezas que lo arreglan
export interface Pedido { valor: string; def: Definicion; titulo: string; refs: string[]; obligatorio: boolean; varios: boolean }

const si = (v: unknown) => leerSiNo(String(v ?? '')) === true
const lista = <T>(d?: T | T[] | null): T[] => Array.isArray(d) ? d : d == null ? [] : [d]
const una = (s = '') => s.trim().replace(/\s+/g, ' ')
const dibujos = (p: Paso) => p.dibuja === 'no' ? [] : lista(p.dibuja)
const tipoDe = (def?: Definicion) => typeof def?.de === 'string' ? buscarRecurso(def.de)?.recurso : undefined
const conexion = (def?: Definicion) => !!tipoDe(def) && (def!.tipo === 'recurso' || def!.tipo === 'lista')   // no se escribe: se conecta
const sinDefecto = (def: Definicion) => def.defecto == null && !def.cuando
const guardados = (p: Paso) => ({ ...p.guarda, ...typeof p.espera === 'object' ? p.espera?.guarda : {} })
const slug = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_+|_+$/g, '')
const ultima = (x = '') => x.match(/\w+/g)?.at(-1) ?? ''

// Los recursos que deja una pieza: de qué tipo, en qué dato queda su id y qué valor lo nombra.
export interface Hecho { tipo: string; nuevo: boolean; guarda: Record<string, string>; nombre?: string }
export function hechosDe(pieza?: Pieza): Hecho[] {
  const hechos = new Map<string, Hecho>()
  for (const p of pieza?.pasos ?? []) {
    const dichos = dibujos(p), tipo = buscarRecurso(p.consola ?? dichos.find(d => d.es)?.es ?? '')?.recurso
    if (!tipo || hechos.has(tipo)) continue
    const dicho = /^\{(\w+)\}$/.exec(dichos.find(d => d.nombre)?.nombre ?? '')?.[1]
    hechos.set(tipo, { tipo, nuevo: lista(p.deshace)[0] !== 'no', guarda: guardados(p), nombre: dicho ?? Object.keys(pieza!.valores ?? {}).find(k => k.endsWith('_nombre') && !tipoDe(pieza!.valores![k])) })
  }
  return [...hechos.values()]
}

// La pieza que crea uno de ese tipo pidiendo menos: la que se propone.
function creaDe(tipo: string) {
  const pide = (p: Pieza) => Object.values(p.valores ?? {}).filter(conexion).length
  return piezas.filter(p => Montaje.sirve(p) && hechosDe(p).some(h => h.tipo === tipo && h.nuevo)).sort((a, b) => pide(a) - pide(b))[0]
}

// El valor de una pieza en el que va un recurso de ese tipo: el primero.
const sitioPara = (pieza: Pieza, tipo: string) => Object.entries(pieza.valores ?? {}).find(([, d]) => tipoDe(d) === tipo)?.[0]

// Dónde guarda el id con el que se lista.
export const idDe = (h: Hecho) => Object.keys(h.guarda).find(k => ultima(h.guarda[k]) === ultima(buscarRecurso(h.tipo)?.lista?.id))

// Con qué dato de lo que deja una pieza se rellena el valor que lo pide: el que se llama
// igual, su nombre si es lo que pide, el id con el que se lista o, a falta de otro, su nombre.
function datoPara(h: Hecho, valor: string): { guarda: string } | { valor: string } | undefined {
  const claves = Object.keys(h.guarda)
  if (claves.includes(valor)) return { guarda: valor }
  if (h.nombre === valor) return { valor }
  const suyo = idDe(h) ?? (claves.length === 1 || !h.nombre ? claves[0] : undefined)
  return suyo ? { guarda: suyo } : h.nombre ? { valor: h.nombre } : undefined
}

export class Montaje {
  cosas: Cosa[] = []
  // Lo que sale de las cosas como están ahora; se olvida en cuanto cambia algo.
  private hecha?: { texto: string; form: Formulario }
  private sabido: { faltas?: Falta[]; avisos?: Aviso[] } = {}
  private original = ''                   // el texto del que se abrió

  constructor(readonly receta: string, readonly perfil: Perfil, readonly lugar: { cuenta: string; region: string }, public titulo = receta) {}

  // Una receta no puede usar una pieza que repite un paso.
  static sirve(pieza: Pieza) { return !pieza.pasos.some(p => p.repite) }
  static ofrece(pieza: Pieza) { return hechosDe(pieza).map(h => h.tipo) }

  cosa(id: string) {
    const c = this.cosas.find(c => c.id === id)
    if (!c) throw new Error(`el montaje no tiene «${id}»`)
    return c
  }

  // ---------------------------------------------------------------------------
  // MIRAR
  // ---------------------------------------------------------------------------

  tipos(id: string) { const c = this.cosa(id); return c.cuenta ? [c.cuenta.tipo] : Montaje.ofrece(c.pieza!) }
  refs(id: string, valor: string) { return this.cosa(id).usa.get(valor) ?? [] }

  // Qué es, con su número si hay otra: «máquina 2», «abrir un puerto a mi ip».
  tituloDe(id: string) {
    const c = this.cosa(id), n = /_(\d+)$/.exec(id)?.[1], [tipo] = this.tipos(id), solo = c.cuenta || this.tipos(id).length === 1
    return (c.titulo ?? (solo && buscarRecurso(tipo)?.titulo || c.pieza?.titulo || id)) + (n ? ` ${n}` : '')
  }

  // Cómo se llama lo que crea; vacío si no crea nada con nombre.
  nombre(id: string) {
    const c = this.cosa(id)
    if (c.cuenta) return c.cuenta.nombre || c.cuenta.id
    const clave = hechosDe(c.pieza!).find(h => h.nombre)?.nombre
    return clave ? this.valor(id, clave) : ''
  }

  // Para señalarla en una lista o en un aviso.
  llamar(id: string) { return this.nombre(id) || this.tituloDe(id) }

  // El formulario de su pieza, con lo suyo puesto.
  formDe(id: string) {
    const c = this.cosa(id)
    if (!c.pieza) throw new Error(`«${this.llamar(id)}» ya está en la cuenta: no tiene valores`)
    const f = new Formulario(c.pieza, this.perfil)
    f.ponerContexto(this.lugar.cuenta, this.lugar.region)
    for (const [k, refs] of c.usa) f.poner(k, refs.map(r => this.llamar(r)).join(', '), 'tú')
    for (const [k, t] of c.valores) f.poner(k, f.resolver(t), c.autos.has(k) ? 'receta' : 'tú')
    return f
  }

  valor(id: string, valor: string) { return this.formDe(id).valor(valor)?.texto ?? '' }

  // Lo que se le puede conectar, si se pregunta con lo elegido.
  pide(id: string): Pedido[] {
    const c = this.cosa(id)
    if (!c.pieza) return []
    const f = this.formDe(id)
    return f.valores.filter(v => tipoDe(v.def) && f.visible(v.nombre)).map(v => ({
      valor: v.nombre, def: v.def, titulo: v.titulo, refs: this.refs(id, v.nombre), obligatorio: conexion(v.def) || sinDefecto(v.def), varios: v.def.tipo === 'lista',
    }))
  }

  // Las que valen para ese valor: de su tipo, y que no dependan de ella.
  candidatas(id: string, valor: string) {
    const tipo = tipoDe(this.cosa(id).pieza?.valores?.[valor]), dependen = new Set([id, ...this.dependen(id)])
    return this.cosas.filter(c => !dependen.has(c.id) && tipo && this.tipos(c.id).includes(tipo) && this.dato(c.id, tipo, valor)).map(c => c.id)
  }

  // Las que dejarían de tener algo que necesitan, y las que dependen de esas.
  dependen(id: string) {
    const van = new Set([id])
    for (const v of van) for (const c of this.cosas) if ([...c.usa.values()].flat().includes(v)) van.add(c.id)
    van.delete(id)
    return [...van]
  }

  // Dónde se enseña: lo que crea, dentro de lo que lo contiene; lo demás, en aquello sobre lo
  // que actúa.
  madre(id: string) {
    const c = this.cosa(id), sitios = this.tipos(id).flatMap(t => buscarRecurso(t)?.dibujo?.dentro_de ?? []), suyas = [...this.necesita(id)]
    for (const t of sitios) { const m = suyas.find(x => this.tipos(x).includes(t)); if (m) return m }
    if (this.tipos(id).length || !c.pieza) return
    const sobre = Object.keys(c.pieza.valores ?? {}).find(k => c.usa.has(k) && (!c.pieza!.sobre || tipoDe(c.pieza!.valores![k]) === c.pieza!.sobre)) ?? [...c.usa.keys()][0]
    return c.usa.get(sobre)?.[0]
  }

  // Todo lo que una cosa necesita, directamente o no.
  private necesita(id: string, mas: Map<string, Set<string>> = new Map()) {
    const vistas = new Set<string>()
    const mirar = (x: string) => { for (const r of [...this.cosa(x).usa.values()].flat().concat([...mas.get(x) ?? []])) if (!vistas.has(r)) { vistas.add(r); mirar(r) } }
    mirar(id)
    return vistas
  }

  private dato(id: string, tipo: string, valor: string) {
    const c = this.cosa(id), h = c.pieza && hechosDe(c.pieza).find(h => h.tipo === tipo)
    return c.cuenta ? { valor: id } : h && datoPara(h, valor)
  }

  // ---------------------------------------------------------------------------
  // CAMBIAR
  // ---------------------------------------------------------------------------

  // Añade una pieza y conecta lo que solo puede ser una cosa. «desde» es lo señalado: se
  // prefiere, y también lo que ella usa. «para» es la que la va a usar: no se conecta con ella.
  añadir(nombre: string, desde?: string, para?: string) {
    const pieza = buscarPieza(nombre)
    if (!pieza) throw new Error(`no hay ninguna acción «${nombre}»`)
    if (!Montaje.sirve(pieza)) throw new Error(`«${pieza.titulo}» repite un paso y no se puede usar dentro de una receta`)
    const c: Cosa = { id: this.libre(raiz(pieza)), pieza, valores: new Map(), autos: new Set(), usa: new Map() }
    this.cosas.push(c)
    const cerca = [desde, para].flatMap(x => x ? [x, ...this.necesita(x)] : []), vetadas = para ? [para, ...this.dependen(para)] : []
    for (const { valor, obligatorio, varios } of this.pide(c.id)) {
      if (!obligatorio) continue
      // Los dos extremos de una regla o de una réplica no son el mismo.
      const puestas = [...c.usa].filter(([k]) => tipoDe(pieza.valores![k]) === tipoDe(pieza.valores![valor])).flatMap(([, refs]) => refs)
      const todas = this.candidatas(c.id, valor).filter(x => !puestas.includes(x) && !vetadas.includes(x))
      const cercanas = todas.filter(x => cerca.includes(x)), elegidas = todas.includes(desde ?? '') && !varios ? [desde!] : varios ? todas : cercanas.length ? cercanas : todas
      if (varios ? elegidas.length : elegidas.length === 1) c.usa.set(valor, elegidas)
    }
    this.acomodar()
    return c.id
  }

  // Lo que habría que crear también para que esa pieza, puesta sobre esa cosa, no se quede a
  // medias: de lo que pide, lo que no hay.
  conLoSuyo(nombre: string, desde: string): Pieza[] {
    const m = this.copia(), antes = new Set(m.cosas.map(c => c.id)), id = m.aceptar(nombre, desde)
    return m.cosas.filter(c => !antes.has(c.id) && c.id !== id).flatMap(c => c.pieza ?? [])
  }

  // Añade una pieza con todo lo que necesita y no está. Si hay varias que valen, eso queda
  // por elegir.
  aceptar(nombre: string, desde?: string, para?: string): string {
    const id = this.añadir(nombre, desde, para)
    for (const p of this.pide(id)) {
      if (!conexion(p.def) || p.refs.length || this.candidatas(id, p.valor).length) continue
      const crea = creaDe(tipoDe(p.def)!)
      if (crea) this.conectar(id, p.valor, [this.aceptar(crea.pieza, undefined, id)])
    }
    return id
  }

  private copia() {
    const m = new Montaje(this.receta, this.perfil, this.lugar, this.titulo)
    m.cosas = this.cosas.map(c => ({ ...c, valores: new Map(c.valores), autos: new Set(c.autos), usa: new Map(c.usa) }))
    return m
  }

  // Los nombres de lo que ya estaba en la cuenta, por su id.
  get nombres() { return new Map(this.cosas.flatMap(({ cuenta: c }) => c ? [[c.id, c.nombre || c.id] as const] : [])) }

  // Algo que ya está en la cuenta, para conectar con ello.
  traer(tipo: string, id: string, nombre = '', red?: string, ocupadas?: string[]) {
    const r = buscarRecurso(tipo)
    if (!r) throw new Error(`no hay ningún tipo de recurso «${tipo}»`)
    const ya = this.cosas.find(c => c.cuenta?.tipo === r.recurso && c.cuenta.id === id)
    if (ya) return ya.id
    const c: Cosa = { id: this.libre(slug(r.recurso)), cuenta: { tipo: r.recurso, id, nombre: nombre || id, red, ocupadas }, valores: new Map(), autos: new Set(), usa: new Map() }
    this.cosas.push(c)
    this.olvidar()
    return c.id
  }

  conectar(id: string, valor: string, refs: string[]) {
    const c = this.cosa(id), pide = this.pide(id).find(p => p.valor === valor)
    if (!pide) throw new Error(`«${this.tituloDe(id)}» no pide ningún «${valor}»`)
    const valen = this.candidatas(id, valor)
    for (const r of refs) if (!valen.includes(r)) throw new Error(`${pide.titulo}: no puede ser «${this.llamar(r)}»`)
    if (refs.length > 1 && !pide.varios) throw new Error(`${pide.titulo}: solo puede ser una cosa`)
    c.valores.delete(valor)
    if (refs.length) c.usa.set(valor, [...refs]); else c.usa.delete(valor)
    this.acomodar()
  }

  // Cambia un valor. Si no vale, dice por qué y nada cambia.
  cambiar(id: string, valor: string, texto: string) {
    const c = this.cosa(id), f = this.formDe(id), antes = { valores: new Map(c.valores), autos: new Set(c.autos), usa: new Map(c.usa) }
    if (conexion(f.valor(valor)?.def)) throw new Error(`${f.valor(valor)!.titulo}: se conecta, no se escribe`)
    try { leerMarcas(texto) } catch (e) { throw new Error(`${f.valor(valor)?.titulo ?? valor}: ${(e as Error).message}`) }
    f.cambiar(valor, f.resolver(texto))
    c.usa.delete(valor)
    c.autos.delete(valor)
    c.valores.set(valor, comoTexto(f.valor(valor)!.dato) === f.resolver(texto) ? texto : f.valor(valor)!.texto)
    this.acomodar()
    // Lo de la cuenta no es un valor de la receta: se mira aquí.
    const red = this.red(c, valor), suyo = c.valores.get(valor)!, ocupada = red?.ocupadas.find(o => solapa(o, suyo))
    const fuera = red && !red.madre && (!cabe(suyo, red.padre) ? `${this.tituloValor(c, valor)}: ${suyo} no cabe en ${red.de} (${red.padre})` : ocupada && `${this.tituloValor(c, valor)}: ${suyo} pisa a una que ya hay en ${red.de} (${ocupada})`)
    const mal = fuera || this.form().validar().filter(e => e.startsWith(`${this.tituloValor(c, valor)}: `))[0]
    if (mal) { Object.assign(c, antes); this.acomodar(); throw new Error(mal) }
  }

  // Vuelve a lo de serie.
  soltar(id: string, valor: string) {
    const c = this.cosa(id)
    c.valores.delete(valor); c.autos.delete(valor); c.usa.delete(valor)
    this.acomodar()
  }

  // Lo que dependía de ella se queda sin conectar o, con «conTodo», se va también.
  quitar(id: string, conTodo = false) {
    const van = new Set([id, ...conTodo ? this.dependen(id) : []])
    this.cosas = this.cosas.filter(c => !van.has(c.id))
    for (const c of this.cosas) for (const [k, refs] of c.usa) {
      const quedan = refs.filter(r => !van.has(r))
      if (quedan.length) c.usa.set(k, quedan); else c.usa.delete(k)
    }
    this.acomodar()
  }

  private olvidar() { this.hecha = undefined; this.sabido = {} }

  private libre(raiz: string) {
    let id = raiz
    for (let i = 2; this.cosas.some(c => c.id === id); i++) id = `${raiz}_${i}`
    return id
  }

  // Da nombre a lo que lo lleva y dirección a lo que va dentro de otra red, sin repetir. Lo
  // que has escrito tú no se toca, y lo que ya puso solo cambia si ha dejado de valer.
  private acomodar() {
    this.olvidar()
    const suyos = this.cosas.flatMap(c => c.pieza ? Object.keys(c.pieza.valores ?? {}).map(k => ({ c, k, nombra: seNombra(c.pieza!, k) })) : []).filter(x => x.nombra || rango(x.c) === x.k)
    const vale = ({ c, k, nombra }: typeof suyos[number], texto: string) => {
      if (nombra) return !suyos.some(o => o.c !== c && o.k === k && o.c.valores.has(k) && this.valor(o.c.id, k) === texto)
      const red = this.red(c, k)
      return !red || cabe(texto, red.padre) && ![...red.ocupadas, ...red.hermanas.map(h => h.texto)].some(o => solapa(o, texto))
    }
    // Primero se sueltan los que ya no valen: si no, uno impediría recolocar a otro.
    for (const x of [...suyos].reverse()) if (x.c.autos.has(x.k) && (!this.formDe(x.c.id).visible(x.k) || !vale(x, this.valor(x.c.id, x.k)))) { x.c.valores.delete(x.k); x.c.autos.delete(x.k) }
    for (const x of suyos) {
      const { c, k, nombra } = x, f = this.formDe(c.id), defecto = c.pieza!.valores![k].defecto ?? ''
      if (c.valores.has(k) || c.usa.has(k) || !f.visible(k) || Array.isArray(defecto)) continue
      const llamado = f.valor(k)!.texto, red = this.red(c, k)
      let sufijo = ''
      if (nombra) for (let i = 2; !vale(x, llamado + sufijo); i++) sufijo = `-${i}`
      c.valores.set(k, nombra ? defecto + sufijo : red && redLibre(red.padre, llamado, [...red.ocupadas, ...red.hermanas.map(h => h.texto)]) || defecto)
      c.autos.add(k)
    }
  }

  // Si ese valor es el rango de una red que va dentro de otra: cuál, y las que ya hay ahí.
  private red(c: Cosa, valor: string) {
    if (!valor || rango(c) !== valor) return
    const [tipo] = this.tipos(c.id), sitios = buscarRecurso(tipo ?? '')?.dibujo?.dentro_de ?? []
    const madre = [...c.usa.values()].flat().map(r => this.cosa(r)).find(m => this.tipos(m.id).some(t => sitios.includes(t)) && (m.cuenta?.red || rango(m)))
    if (!madre) return
    const suyo = rango(madre), dentro = this.cosas.filter(o => o !== c && this.tipos(o.id).includes(tipo) && [...o.usa.values()].flat().includes(madre.id) && rango(o))
    return {
      madre: suyo && this.clave(madre, suyo), padre: suyo ? this.valor(madre.id, suyo) : madre.cuenta!.red!, ocupadas: madre.cuenta?.ocupadas ?? [], de: this.llamar(madre.id),
      hermanas: dentro.filter(o => o.valores.has(rango(o)!)).map(o => ({ clave: this.clave(o, rango(o)!), texto: this.valor(o.id, rango(o)!) })),
    }
  }

  // ---------------------------------------------------------------------------
  // LO QUE FALTA
  // ---------------------------------------------------------------------------

  // Con algo de esto no se puede lanzar.
  faltas() { return this.sabido.faltas ??= this.buscarFaltas() }

  private buscarFaltas(): Falta[] {
    const sueltas = this.cosas.flatMap(c => {
      if (!c.pieza) return []
      const f = this.formDe(c.id)
      return f.valores.filter(v => !c.usa.has(v.nombre) && !c.valores.has(v.nombre) && f.visible(v.nombre) && (conexion(v.def) || sinDefecto(v.def)))
        .map(v => ({ cosa: c.id, valor: v.nombre, razon: `${conexion(v.def) ? 'falta elegir' : 'falta escribir'}: ${v.titulo}` }))
    })
    const mal = this.cosas.flatMap(c => c.pieza ? this.formDe(c.id).validar().map(razon => ({ cosa: c.id, razon })) : [])
    return [...sueltas, ...mal]
  }

  // Se puede lanzar, pero no haría lo que parece.
  avisos() { return this.sabido.avisos ??= [...this.repetidas(), ...this.incompletas(), ...this.juntas()] }

  // Lo que el catálogo dice que le conviene a cada cosa que se crea y nadie le ha dado.
  private incompletas(): Aviso[] {
    let abiertas: Set<string> | undefined
    return this.cosas.flatMap(c => hechosDe(c.pieza).filter(h => h.nuevo).flatMap(h => (buscarRecurso(h.tipo)!.conviene ?? []).flatMap(({ pieza = [], dice = '', si_dentro, si_abierto, en_nuevo }): Aviso[] => {
      const dentro = this.cosas.filter(o => this.dentroDe(o.id, c.id))
      // De lo que contiene a este y ya estaba en la cuenta no se sabe qué lleva.
      if (si(en_nuevo) && !this.esNueva(this.madre(c.id))) return []
      if (si_dentro && !dentro.some(o => this.tipos(o.id).some(t => si_dentro.includes(t)))) return []
      if (si(si_abierto) && !dentro.some(o => (abiertas ??= this.abiertas()).has(o.id))) return []
      const dada = this.cosas.some(o => pieza.includes(o.pieza?.pieza ?? '') && o.usa.get(sitioPara(o.pieza!, h.tipo) ?? '')?.includes(c.id))
      return dada ? [] : [{ cosa: c.id, razon: dice, ofrece: pieza.filter(p => buscarPieza(p)) }]
    })))
  }

  private esNueva(id?: string) { return !!id && hechosDe(this.cosa(id).pieza).some(h => h.nuevo) }

  private dentroDe(id: string, madre: string) {
    for (let m = this.tipos(id).length ? this.madre(id) : undefined; m; m = this.madre(m)) if (m === madre) return true
    return false
  }

  // Las cosas a las que se llega desde fuera de la nube, según el esquema.
  private abiertas() {
    const { cajas, uniones, donde } = esquemaDe(this.form(), { ...this.lugar, nombres: this.nombres }), fuera = new Set(cajas.filter(c => c.suelto).map(c => c.id)), llega = new Set(uniones.filter(u => fuera.has(u.de)).map(u => u.a))
    return new Set([...donde].filter(([, caja]) => llega.has(caja)).map(([paso]) => paso))
  }

  // Las que tendrían que ir en sitios distintos y van en el mismo: dos subredes de una zona.
  private juntas(): Aviso[] {
    return this.cosas.flatMap(c => Object.entries(c.pieza?.valores ?? {}).flatMap(([k, def]): Aviso[] => {
      const refs = (c.usa.get(k) ?? []).filter(r => def.distintas && this.cosa(r).pieza?.valores?.[def.distintas]), en = refs.map(r => this.valor(r, def.distintas!))
      if (refs.length < 2 || new Set(en).size > 1) return []
      const nombres = refs.map(r => `«${this.llamar(r)}»`)
      return [{ cosa: c.id, valor: k, razon: `${nombres.slice(0, -1).join(', ')} y ${nombres.at(-1)} están en la misma ${def.distintas} (${en[0]}): cambia una` }]
    }))
  }

  // Antes de crear, cada paso mira si ya existe: dos que buscan lo mismo acaban siendo uno.
  private repetidas(): Aviso[] {
    const vistos = new Map<string, string>(), avisos: Aviso[] = []
    for (const c of this.cosas) if (c.pieza) {
      const f = this.formDe(c.id), poner = (t: string) => t.replace(/\{(\w+)\}/g, (m, k) => c.usa.get(k)?.map(r => '@' + r).join() ?? (f.valor(k) ? f.valor(k)!.texto : m))
      for (const p of c.pieza.pasos) {
        if (!p.existe || una(p.existe) === una(p.orden) || !f.cumple(p.cuando) || lista(p.deshace)[0] === 'no') continue
        const busca = una(poner([p.existe, ...Object.values(p.guarda_si_existe ?? {})].join(' ')))
        // Lo que busca algo que guarda un paso suyo no se puede comparar.
        if (c.pieza.pasos.some(o => Object.keys({ ...guardados(o), ...o.guarda_si_existe }).some(k => busca.includes(`{${k}}`)))) continue
        const otra = vistos.get(busca)
        if (otra) { avisos.push({ cosa: c.id, razon: `es igual que «${this.llamar(otra)}»: al lanzarla se daría por hecha` }); break }
        vistos.set(busca, c.id)
      }
    }
    return avisos
  }

  // ---------------------------------------------------------------------------
  // ESCRIBIR
  // ---------------------------------------------------------------------------

  // El nombre de un valor en la receta: «subred_cidr», «subred_2_cidr».
  private clave(c: Cosa, valor: string) {
    if (c.cuenta) return c.id
    return `${c.id}_${sinRaiz(valor, raiz(c.pieza!))}`
  }

  private tituloValor(c: Cosa, valor: string) {
    const suyo = c.defs?.get(this.clave(c, valor))?.titulo
    if (suyo) return suyo
    // «subred · cidr» de la subred 2 es «subred 2 · cidr»; la «ip elástica · nombre» de un nat
    // se queda entera.
    const titulo = c.pieza!.valores![valor].titulo ?? valor, nombre = hechosDe(c.pieza!).find(h => h.nombre)?.nombre
    const suya = nombre && c.pieza!.valores![nombre].titulo?.split(' · ')[0], repite = suya && titulo.startsWith(suya + ' · ')
    return `${this.tituloDe(c.id)} · ${repite ? titulo.slice(suya.length + 3) : titulo}`
  }

  // El orden en que se lanza: cada cosa detrás de lo que necesita y, si crea algo, detrás
  // también de lo que prepara el sitio donde va.
  // MOTIVO -> Una máquina que arranca antes de que su subred tenga ruta no instala nada: su
  // guion corre una vez, al arrancar.
  orden() {
    const antes = new Map<string, Set<string>>(), sitio = (tipo: string) => { const d = buscarRecurso(tipo)?.dibujo; return si(d?.puesto) || sitios.has(tipo) }
    const sitios = new Set(recursos.flatMap(r => r.dibujo?.dentro_de ?? []))
    const crea = (c: Cosa) => this.tipos(c.id).length > 0
    for (let cambia = true; cambia;) {
      cambia = false
      for (const a of this.cosas) if (!crea(a)) for (const b of this.cosas) {
        if (!crea(b) || antes.get(b.id)?.has(a.id)) continue
        const suyas = this.necesita(b.id, antes)
        if (![...a.usa.values()].flat().some(r => suyas.has(r) && this.tipos(r).some(sitio)) || this.necesita(a.id, antes).has(b.id)) continue
        antes.set(b.id, (antes.get(b.id) ?? new Set()).add(a.id))
        cambia = true
      }
    }
    const hechas: Cosa[] = []
    const poner = (c: Cosa) => { if (hechas.includes(c)) return; for (const o of this.cosas) if (this.necesita(c.id, antes).has(o.id)) poner(o); if (!hechas.includes(c)) hechas.push(c) }
    this.cosas.forEach(poner)
    return hechas
  }

  form() { return this.hacer().form }
  texto() { return this.hacer().texto }

  private hacer() {
    if (this.hecha) return this.hecha
    const texto = this.escribir(), form = new Formulario(this.leer(texto), this.perfil)
    form.ponerContexto(this.lugar.cuenta, this.lugar.region)
    return this.hecha = { texto, form }
  }

  // Un texto de receta, como lo leería el catálogo.
  leer(texto: string): Receta {
    const r = decodificar(texto, formatos.receta) as Receta
    r.receta = this.receta
    fuentes.set(r, { ruta: `/${this.receta}/receta.yaml`, declarado: this.receta })
    return r
  }

  private escribir() {
    const cosas = this.orden(), usados = new Map<string, Set<string>>(), valores: string[] = [], pasos: string[] = []
    const mapa = (pares: [string, string][]) => `{ ${pares.map(([k, v]) => `${k}: ${v}`).join(', ')} }`, texto = (t: string) => escalar(t, true)
    const guardar = (c: Cosa, k: string) => { usados.set(c.id, (usados.get(c.id) ?? new Set()).add(k)); return this.clave(c, k) }
    const con = new Map(cosas.map(c => [c.id, Object.keys(c.pieza?.valores ?? {}).flatMap((k): [string, string][] => {
      const refs = c.usa.get(k), tipo = tipoDe(c.pieza!.valores![k])
      if (refs) return [[k, refs.map(r => { const o = this.cosa(r), d = this.dato(r, tipo!, k)!; return `{${o.cuenta ? o.id : 'guarda' in d ? guardar(o, d.guarda) : this.clave(o, d.valor)}}` }).join(',')]]
      return c.valores.has(k) && this.formDe(c.id).visible(k) ? [[k, `{${this.clave(c, k)}}`]] : []
    })]))
    for (const c of cosas) {
      if (c.cuenta) {
        const { tipo, id, nombre, red } = c.cuenta
        valores.push(`  ${c.id}: ${mapa([['titulo', texto([`${this.tituloDe(c.id)} ya creada`, nombre, ...red ? [red] : []].join(' · '))], ['tipo', 'recurso'], ['de', tipo], ['defecto', texto(id)]])}`)
        continue
      }
      const dados = new Set(con.get(c.id)!.map(([k]) => k)), suyos = [...Object.keys(c.pieza!.valores ?? {})].filter(k => dados.has(k) && !c.usa.has(k))
      for (const k of suyos) valores.push(`  ${this.clave(c, k)}: ${mapa(this.definir(c, k, suyos).map(([a, b]) => [a, Array.isArray(b) ? `[${b.map(texto).join(', ')}]` : texto(b)]))}`)
      // Con «guarda», a la receta solo llega lo que se nombra: dos cosas iguales no se pisan.
      const guarda = usados.get(c.id) ?? new Set(hechosDe(c.pieza!).flatMap(h => { const d = datoPara(h, ''); return d && 'guarda' in d ? [d.guarda] : [] }))
      pasos.push([
        `  - id: ${c.id}`, `    titulo: ${escalar(this.tituloDe(c.id))}`, `    usa: ${c.pieza!.pieza}`,
        ...con.get(c.id)!.length ? [`    con: ${mapa(con.get(c.id)!.map(([k, v]) => [k, texto(v)]))}`] : [],
        ...guarda.size ? [`    guarda: ${mapa([...guarda].sort().map(k => [this.clave(c, k), k]))}`] : [],
      ].join('\n'))
    }
    const bloques: [string, string][] = [['valores', valores.length ? `valores:\n${valores.join('\n')}\n` : ''], ['pasos', pasos.length ? `pasos:\n${pasos.join('\n')}\n` : 'pasos: []\n']]
    const suyas = cosas.flatMap(c => c.pieza ?? []), servicios = [...new Set(suyas.flatMap(p => p.servicios?.length ? p.servicios : serviciosNube.filter(s => p.sobre && s.recursos?.includes(p.sobre)).map(s => s.servicio)))]
    const lineas: [string, string][] = [['servicios', `servicios: [${servicios.join(', ')}]\n`], ['programas', `programas: [${[...new Set([programa, 'curl', ...suyas.flatMap(p => p.programas ?? [])])].join(', ')}]\n`]]
    if (this.original) return [...lineas, ...bloques].reduce((t, [k, nuevo]) => cambiarBloque(t, k, nuevo), this.original)
    return [
      `# Construida en nubeiro: se puede volver a abrir ahí («c», en Recetas) o editar a mano.\nreceta: ${this.receta}\ntitulo: ${escalar(this.titulo)}\ngrupo: varios\nproveedor: ${nombreProveedor}\n`,
      ...lineas.map(([, l]) => l), `describe: ${escalar(this.resumen() || 'Aún sin nada.')}\n`, ...bloques.map(([, b]) => b && '\n' + b),
    ].join('')
  }

  // Lo que lleva, en pocas palabras: «vpc, 2 subredes, 2 máquinas».
  resumen() {
    const cuantas = new Map<string, number>()
    for (const c of this.cosas) if (c.pieza) for (const t of this.tipos(c.id)) cuantas.set(t, (cuantas.get(t) ?? 0) + 1)
    return [...cuantas].map(([t, n]) => { const r = buscarRecurso(t)!; return n > 1 ? `${n} ${r.plural || r.titulo}` : r.titulo }).join(', ')
  }

  // Un valor de la receta: el de la pieza, con lo elegido como defecto.
  private definir(c: Cosa, k: string, suyos: string[]): [string, string | string[]][] {
    const escrito = c.defs?.get(this.clave(c, k)), def = escrito ?? c.pieza!.valores![k], red = this.red(c, k), d: [string, string | string[]][] = [['titulo', this.tituloValor(c, k)]]
    // GUARD -> Lo que en la pieza es «{otro}» puede no ser un valor de la receta: se pone su dato.
    const plantilla = c.valores.get(k)!.replace(/\{(\w+)\}/g, (m, otro) => !Object.hasOwn(c.pieza!.valores ?? {}, otro) ? m : suyos.includes(otro) ? `{${this.clave(c, otro)}}` : this.valor(c.id, otro))
    if (def.tipo) d.push(['tipo', def.tipo])
    if (def.de) d.push(['de', def.de])
    if (red) { if (red.madre) d.push(['dentro_de', red.madre]); if (red.hermanas.length) d.push(['sin_solape', red.hermanas.map(h => h.clave)]) }
    d.push(['defecto', plantilla])
    const depende = c.pieza!.valores![k].cuando, de = depende?.trim().replace(/^no +/, '')
    if (de && suyos.includes(de)) d.push(['cuando', depende!.trim().replace(de, this.clave(c, de))])
    if (def.crea) d.push(['crea', String(def.crea)])
    if (def.explica) d.push(['explica', una(def.explica)])
    return d
  }

  // ---------------------------------------------------------------------------
  // ABRIR
  // ---------------------------------------------------------------------------

  // Una receta hecha solo de piezas. Si al escribirla no saliera lo mismo, no se abre: se
  // perdería lo que tiene de más.
  static leer(r: Receta, texto: string, perfil: Perfil, lugar: { cuenta: string; region: string }) {
    const m = new Montaje(r.receta, perfil, lugar, r.titulo), no = (porque: string): never => { throw new Error(`no se puede abrir para construir: ${porque}`) }
    for (const k of ['valores', 'pasos']) if (/(^|\s)#(\s|$)/m.test((bloque(texto, k) ?? '').replace(/"(\\.|[^"\\])*"|'[^']*'/g, ''))) no(`tiene comentarios en sus ${k}, y se perderían`)
    const valores = r.valores ?? {}, dueña = new Map<string, string>()                   // clave de la receta → cosa
    for (const p of r.pasos) {
      const de = `el paso «${p.id}»`, pieza = p.usa ? buscarPieza(p.usa) : undefined
      if (!p.usa) no(`${de} lanza su propia orden, y aquí solo hay piezas`)
      if (!pieza) no(`${de} usa la pieza «${p.usa}», que no está`)
      for (const [k, v] of Object.entries(p)) if (v != null && !['id', 'titulo', 'usa', 'con', 'guarda'].includes(k)) no(`${de} lleva «${k}»`)
      const c: Cosa = { id: p.id, pieza, valores: new Map(), autos: new Set(), usa: new Map(), defs: new Map() }
      if (m.cosas.some(o => o.id === c.id)) no(`hay dos pasos «${p.id}»`)
      for (const [k, dato] of Object.entries(p.con ?? {})) {
        const t = comoTexto(dato).trim(), clave = m.clave(c, k), marcas = /^\{\w+\}( *, *\{\w+\})*$/.test(t) ? t.match(/\w+/g)! : no(`${de}: «${k}» no es un valor de la receta ni algo creado antes`)
        const tipo = tipoDe(pieza!.valores?.[k]), refs = marcas.map(x => {
          const v = valores[x]
          if (!dueña.has(x) && v?.tipo === 'recurso' && typeof v.de === 'string' && x !== clave) {
            m.cosas.push({ id: x, cuenta: deTitulo(v), valores: new Map(), autos: new Set(), usa: new Map() })
            dueña.set(x, x)
          }
          return dueña.get(x)
        })
        if (tipo && refs.every(x => x !== undefined)) c.usa.set(k, refs as string[])
        else if (marcas.length === 1 && marcas[0] === clave && valores[clave]) {
          // La plantilla vuelve a hablar de los valores de la pieza.
          const suyos = new Map(Object.keys(pieza!.valores ?? {}).map(o => [m.clave(c, o), o]))
          c.valores.set(k, comoTexto(valores[clave].defecto ?? '').replace(/\{(\w+)\}/g, (x, o) => suyos.has(o) ? `{${suyos.get(o)}}` : x))
          c.defs!.set(clave, valores[clave])
        } else no(`${de}: «${k}» no sale de un valor suyo ni de algo creado antes`)
      }
      m.cosas.push(c)
      for (const k of Object.keys(pieza!.valores ?? {})) if (c.valores.has(k)) dueña.set(m.clave(c, k), c.id)
      for (const k of Object.keys(p.guarda ?? {})) dueña.set(k, c.id)
      if (p.titulo && p.titulo !== m.tituloDe(p.id)) c.titulo = p.titulo.replace(new RegExp(` ${/_(\d+)$/.exec(p.id)?.[1] ?? '$^'}$`), '')
    }
    // Las de la cuenta que aún no usa nadie.
    for (const [k, v] of Object.entries(valores)) if (!dueña.has(k)) {
      if (v.tipo !== 'recurso' || !tipoDe(v)) no(`el valor «${k}» no es de ninguna pieza`)
      m.cosas.push({ id: k, cuenta: deTitulo(v), valores: new Map(), autos: new Set(), usa: new Map() })
    }
    m.original = texto
    const queda = m.leer(m.texto()), igual = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)
    if (!igual(queda.pasos, r.pasos)) no('sus pasos no se podrían escribir igual')
    if (!igual(queda.valores ?? {}, valores)) no('sus valores no se podrían escribir igual')
    return m
  }
}

// El valor que dice qué direcciones ocupa lo que crea. El destino de una ruta o el origen de
// una regla no lo son.
function rango({ pieza }: Cosa) {
  return pieza && hechosDe(pieza).length ? Object.entries(pieza.valores ?? {}).find(([, d]) => d.tipo === 'cidr')?.[0] : undefined
}

// Lo de la cuenta, como se escribió: «vpc ya creada · la-mia · 172.31.0.0/16».
function deTitulo(def: Definicion): DeCuenta {
  const id = comoTexto(def.defecto ?? ''), partes = (def.titulo ?? '').split(' · ').slice(1), red = /^[\d.]+\/\d+$/.test(partes.at(-1) ?? '') ? partes.pop() : undefined
  return { tipo: tipoDe(def) ?? '', id, nombre: partes.join(' · ') || id, red }
}

// El principio de los nombres de una cosa: «subred», «sg»… el de su valor de nombre o, si no
// lo tiene, el de su tipo o su acción.
function raiz(pieza: Pieza) {
  const hechos = hechosDe(pieza), nombre = hechos.length === 1 ? /^(\w+)_nombre$/.exec(hechos[0].nombre ?? '')?.[1] : undefined
  return nombre ?? slug(hechos.length === 1 ? hechos[0].tipo : pieza.pieza)
}
const sinRaiz = (valor: string, raiz: string) => valor.startsWith(raiz + '_') ? valor.slice(raiz.length + 1) : valor

// Un valor que da nombre a algo: el de lo que crea, o cualquier otro «_nombre» que no sea el
// de una cosa ya hecha.
function seNombra(pieza: Pieza, valor: string) {
  const def = pieza.valores?.[valor]
  return !!def && !tipoDe(def) && (valor.endsWith('_nombre') || hechosDe(pieza).some(h => h.nombre === valor))
}

// -----------------------------------------------------------------------------
// EL TEXTO
// -----------------------------------------------------------------------------

// Una clave de arriba con todo lo suyo: hasta la siguiente línea sin sangría que no esté
// vacía ni sea un comentario.

function bloque(texto: string, clave: string) { return trozo(texto, clave)?.texto }

function trozo(texto: string, clave: string) {
  const lineas = texto.split(/(?<=\n)/), desde = lineas.findIndex(l => l.startsWith(clave + ':'))
  if (desde < 0) return
  let hasta = desde + 1
  for (let i = desde + 1; i < lineas.length && /^(\s|-|$)/.test(lineas[i]); i++) if (lineas[i].trim()) hasta = i + 1
  return { antes: lineas.slice(0, desde).join(''), texto: lineas.slice(desde, hasta).join(''), detras: lineas.slice(hasta).join('') }
}

// Cambia ese bloque y deja el resto como está escrito.
function cambiarBloque(texto: string, clave: string, nuevo: string) {
  const t = trozo(texto, clave)
  if (t) return t.antes + nuevo + t.detras
  const p = nuevo && trozo(texto, 'pasos')
  return p ? `${p.antes}${nuevo}\n${p.texto}${p.detras}` : nuevo ? `${texto.replace(/\n*$/, '\n')}\n${nuevo}` : texto
}
