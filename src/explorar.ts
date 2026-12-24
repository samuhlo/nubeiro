// =============================================================================
// [CORE] EXPLORAR
// Lo que hay en la cuenta por tipo de recurso: cuántos y cuáles, uno con sus
// campos y lo relacionado, y qué se le puede hacer (etiquetar, borrar). Cómo se
// lista y se ve cada tipo lo dicen los archivos de recursos/.
// =============================================================================

import { buscarRecurso, comparar, grupos, nubePropia, recursos, serviciosNube, type Recurso } from './catalogo'
import { clavesDe } from './decodificar'
import { leerEjecuciones, type Ejecucion } from './ejecucion'
import { Ejecutor, Fallo } from './ejecutor'
import { encargoAbierto } from './encargo'
import { consultar } from './jmespath'
import { completar, extraer, mostrar } from './orden'
import type { Trabajo } from './trabajo'
import type { Formulario } from './valores'

export interface Elemento { id: string; nombre: string; columnas: string[]; mia: string; datos: unknown }
export interface Lista { tipo: string; columnas: string[]; elementos: Elemento[]; orden: string; error?: string }
export interface TipoResumen { nombre: string; titulo: string; plural: string; grupo: string; servicio: string; de: string; queEs: string; cuenta: number; resumen: string; error?: string }
export interface Detalle {
  tipo: string
  id: string
  nombre: string
  mia: string
  campos: { titulo: string; valor: string; recurso?: string }[]        // con recurso, se puede ir a él
  listas: { titulo: string; elementos: string[] }[]
  relacionados: { titulo: string; recurso: string; elementos: Elemento[] }[]
  enlace: string
  ordenes: string[]
}

export const llamarse = ({ nombre, id }: Pick<Elemento, 'nombre' | 'id'>) => nombre || id
const servicioDe = (tipo: string) => serviciosNube.find(s => s.recursos?.includes(tipo))
const lineas = (v?: string | string[]) => v == null ? [] : [v].flat()

function tipoConocido(tipo: string): Recurso {
  const r = buscarRecurso(tipo)
  if (!r) throw new Error(`no hay ningún tipo de recurso «${tipo}»`)
  return r
}

// Los tipos por grupo, en el orden del proveedor, y dentro por el suyo.
function enOrden() {
  const posicion = (g = '') => { const i = grupos.indexOf(g); return i < 0 ? grupos.length : i }
  return [...recursos].sort((a, b) => posicion(a.grupo) - posicion(b.grupo) || (a.orden ?? 0) - (b.orden ?? 0) || comparar(a.recurso, b.recurso))
}

export class Explorador {
  readonly region: string
  private cuenta: string
  private ejecutor: Ejecutor
  private mias = creadas(leerEjecuciones())

  constructor(t: Trabajo) {
    this.region = t.c.region
    this.cuenta = t.s.cuenta
    this.ejecutor = new Ejecutor(t.c, t.guardia)
  }

  // MOTIVO -> Los datos se ponen con la orden ya partida: un id o una etiqueta con
  // espacios es un solo argumento.
  private poner(plantilla: string, datos: Record<string, string>) {
    try { return mostrar(completar(plantilla, { ...datos, region: this.region, cuenta: this.cuenta })) }
    catch { return plantilla }          // mal escrita: lo dice quien la lanza
  }

  private async lanzar(linea: string, region = this.region) {
    const orden = { titulo: 'explorar', linea, region }, mostrada = this.ejecutor.mostrada(orden)
    try { return { mostrada, datos: (await this.ejecutor.lanzar(orden)).datos } }
    catch (e) { return { mostrada, datos: undefined, error: e instanceof Fallo ? e.conCodigo : (e as Error).message } }
  }

  // Cada tipo con cuántos hay, preguntando a la vez.
  async tipos(): Promise<TipoResumen[]> {
    return Promise.all(enOrden().map(async ({ recurso: nombre, titulo, plural, grupo = '', servicio = '', que_es: queEs = '' }) => {
      const s = servicioDe(nombre), { elementos, error } = await this.lista(nombre)
      return { nombre, titulo, plural: plural || titulo, grupo, servicio, queEs, de: s ? s.titulo || s.servicio : '', cuenta: error ? 0 : elementos.length, resumen: error ? '' : resumir(elementos), error }
    }))
  }

  // Los recursos de un tipo. «filtro» se añade a su orden de lista.
  async lista(tipo: string, filtro = '', datos: Record<string, string> = {}): Promise<Lista> {
    let r: Recurso
    try { r = tipoConocido(tipo) } catch (e) { return { tipo, columnas: [], elementos: [], orden: '', error: (e as Error).message } }
    const { desde, orden = '', region, elementos = '', id = '', nombre = '', columnas } = r.lista ?? {}, claves = clavesDe(columnas)
    if (!filtro && desde) return this.listaDesde(r, desde)
    const l: Lista = { tipo: r.recurso, columnas: claves, elementos: [], orden: '' }
    const respuesta = await this.lanzar(this.poner(`${orden} ${filtro}`.trim(), datos), region || undefined)
    l.orden = respuesta.mostrada
    if (respuesta.error !== undefined) return { ...l, error: respuesta.error }
    let encontrados: unknown
    try { encontrados = consultar(respuesta.datos, elementos) }
    catch (e) { return { ...l, error: `la expresión «${elementos}» no vale: ${(e as Error).message}` } }
    if (Array.isArray(encontrados)) l.elementos = encontrados.map(datos => {
      const suId = extraer(datos, id)
      return { id: suId, nombre: extraer(datos, nombre), columnas: claves.map(c => extraer(datos, columnas![c])), mia: this.mias.get(suId) ?? '', datos }
    })
    return l
  }

  // Los que la nube solo lista dentro de otro (tareas por clúster): los de cada
  // padre, con el filtro que el padre pone en su detalle.
  private async listaDesde({ recurso: tipo, lista }: Recurso, desde: string): Promise<Lista> {
    const todo: Lista = { tipo, columnas: clavesDe(lista?.columnas), elementos: [], orden: '' }, padre = buscarRecurso(desde)
    if (!padre) return { ...todo, error: `«${tipo}» se lista desde «${desde}», que no es un tipo de recurso` }
    const detalle = padre.detalle?.findLast(d => d.recurso === tipo)
    if (!detalle) return { ...todo, error: `«${desde}» no tiene en su detalle cómo listar «${tipo}»` }
    const padres = await this.lista(desde)
    todo.orden = padres.orden
    if (padres.error !== undefined) return { ...todo, error: padres.error }
    for (const { id } of padres.elementos) {
      const l = await this.lista(tipo, detalle.filtro, { id })
      todo.orden += '\n' + l.orden
      if (l.error !== undefined) return { ...todo, error: l.error }
      todo.elementos.push(...l.elementos)
    }
    return todo
  }

  // Busca por id o por nombre entre los tipos que valgan, y da los que se llamen así.
  // Sin ninguno, dice el último tipo que ha mirado.
  async hallar(que: string, vale: (r: Recurso) => boolean): Promise<{ r?: Recurso; elementos: Elemento[] }> {
    let ultimo: Recurso | undefined
    for (const r of enOrden().filter(vale)) {
      ultimo = r
      // Uno que no se deja listar no impide encontrarlo en otro.
      const { elementos, error } = await this.lista(r.recurso)
      if (error !== undefined) continue
      const suyo = elementos.find(e => e.id === que), llamados = suyo ? [suyo] : elementos.filter(e => e.nombre === que)
      if (llamados.length) return { r, elementos: llamados }
    }
    return { r: ultimo, elementos: [] }
  }

  // La huella del par de claves de un recurso, o nada si no se puede preguntar.
  async huella({ entrar }: Recurso, clave: string) {
    const { orden, extrae = '' } = entrar?.huella ?? {}
    if (!orden || !clave) return ''
    const { datos, error } = await this.lanzar(this.poner(orden, { clave }))
    return error === undefined ? extraer(datos, extrae) : ''
  }

  async ver(tipo: string, id: string): Promise<Detalle> {
    const r = tipoConocido(tipo), { orden, elemento, campos = [], listas = [] } = r.ver ?? {}
    const d: Detalle = { tipo: r.recurso, id, nombre: '', mia: this.mias.get(id) ?? '', campos: [], listas: [], relacionados: [], enlace: '', ordenes: [] }
    let datos: unknown
    if (orden) {
      const respuesta = await this.lanzar(this.poner(orden, { id }))
      d.ordenes.push(respuesta.mostrada)
      if (respuesta.error !== undefined) throw new Error(respuesta.error)
      ;({ datos } = respuesta)
      if (elemento) try { datos = consultar(datos, elemento) } catch { datos = null }
    } else {
      const l = await this.lista(tipo)
      d.ordenes.push(l.orden)
      if (l.error !== undefined) throw new Error(l.error)
      datos = l.elementos.findLast(e => e.id === id)?.datos
    }
    if (datos == null) throw new Error(`no hay ningún ${r.titulo} «${id}»`)
    d.nombre = extraer(datos, r.lista?.nombre ?? '')
    d.campos = campos.map(c => ({ titulo: c.titulo, valor: extraer(datos, c.valor ?? ''), recurso: c.recurso }))
    d.listas = listas.map(({ titulo = '', elementos = '', texto = '' }) => {
      let v: unknown
      try { v = consultar(datos, elementos) } catch { /* no lo trae */ }
      return { titulo, elementos: Array.isArray(v) ? v.map(x => extraer(x, texto)) : [] }
    })
    for (const { titulo, recurso = '', filtro } of r.detalle ?? []) {
      const l = await this.lista(recurso, filtro, { id })
      d.ordenes.push(l.orden)
      if (l.error === undefined) d.relacionados.push({ titulo, recurso, elementos: l.elementos })
    }
    if (r.consola) {
      const suyos: Record<string, string> = { id, nombre: d.nombre, region: this.region, cuenta: this.cuenta }
      d.enlace = nubePropia.consola.replaceAll('{region}', this.region) + r.consola.replace(/\{([a-z]+)\}/g, (marca, k) => suyos[k] ?? marca)
    }
    return d
  }

  // Lo relacionado con un recurso («subred cloud-publica»), para avisar antes de
  // borrarlo.
  async quienLoUsa(tipo: string, id: string) {
    const d = await this.ver(tipo, id).catch(() => undefined)
    return (d?.relacionados ?? []).flatMap(r => r.elementos.map(e => `${buscarRecurso(r.recurso)?.titulo ?? r.recurso} ${llamarse(e)}`))
  }

  // Sus órdenes de borrado, en orden. «parar» se mira entre una y otra.
  async borrar(tipo: string, id: string, parar = () => false) {
    const ordenes = lineas(tipoConocido(tipo).borrar)
    if (!ordenes.length) throw new Error(`el tipo «${tipo}» no dice cómo se borra`)
    for (const orden of ordenes) {
      if (parar()) throw new Error('parado: queda por hacer ' + this.poner(orden, { id }))
      await this.hacer(orden, { id })
    }
  }

  // Pone «clave=valor» o quita «-clave», y dice cuál.
  async etiquetar(tipo: string, id: string, clave: string, valor?: string) {
    const r = tipoConocido(tipo), orden = valor === undefined ? r.desetiquetar : r.etiquetar
    if (!orden) throw new Error(`el tipo «${tipo}» no dice cómo se etiqueta`)
    await this.hacer(orden, { id, clave, valor: valor ?? '' })
  }

  private async hacer(orden: string, datos: Record<string, string>) {
    const { error } = await this.lanzar(this.poner(orden, datos))
    if (error !== undefined) throw new Error(error)
  }
}

// Una etiqueta escrita: «clave=valor» o «-clave» para quitarla.
export function leerEtiqueta(texto: string): { clave: string; valor?: string } | undefined {
  if (texto.startsWith('-')) return { clave: texto.slice(1) }
  const i = texto.indexOf('=')
  return i > 0 ? { clave: texto.slice(0, i), valor: texto.slice(i + 1) } : undefined
}

function resumir(es: Elemento[]) {
  if (!es.length) return 'ninguno'
  const mias = es.filter(e => e.mia).length, nombres = es.slice(0, 2).map(llamarse).join(' · ') + (es.length > 2 ? ' · …' : '')
  return (mias ? `${mias} ${mias === 1 ? 'mía' : 'mías'} · ` : '') + nombres
}

// Los ids de lo que crearon las ejecuciones sin limpiar, con su número. Mío es lo
// que se borrará al limpiar; lo reutilizado o solo consultado (la vpc por defecto), no.
export function creadas(ejs: Ejecucion[]) {
  const ids = new Map<string, string>()
  function anotar(v: unknown, numero: string) {
    if (Array.isArray(v)) v.forEach(x => anotar(x, numero))
    else if (typeof v === 'string' && v) ids.set(v, numero)
  }
  for (const e of ejs) if (e.estado !== 'limpiada') for (const t of e.pasos.flatMap(p => p.tramos)) {
    if (t.deshacer.length) anotar([t.resumen, ...Object.values(t.guardados)], e.numero)
  }
  return ids
}

// Pone, en cada valor que pide un recurso y está vacío, lo último de ese tipo que creó el
// encargo abierto: la acción siguiente parte de lo recién hecho sin copiar ids.
export async function proponerDelEncargo(f: Formulario, t: Trabajo) {
  const encargo = encargoAbierto(), piden = f.valores.filter(v => v.def.tipo === 'recurso' && typeof v.def.de === 'string' && v.def.de && !v.texto)
  if (!encargo || !piden.length || !t.s.activa) return
  const suyos = creadas(leerEjecuciones().filter(e => e.encargo === encargo).reverse())
  if (!suyos.size) return
  // Hace falta mirar la cuenta para saber de qué tipo es cada id.
  const x = new Explorador(t)
  for (const { nombre, def } of piden) {
    const { elementos } = await x.lista(def.de as string)
    let ultimo = '', numero = ''
    for (const { id } of elementos) {
      const n = suyos.get(id)
      if (n && n >= numero) [ultimo, numero] = [id, n]
    }
    if (ultimo) f.poner(nombre, ultimo, 'encargo')
  }
}
