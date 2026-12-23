// =============================================================================
// [FLOW] COMPROBAR
// Qué cumple una infraestructura de lo que dice una receta. Primero se mira cada
// paso con su «existe» y se recogen sus ids; después se pasan las comprobaciones
// con ellos. Solo sale «bien» lo que se ha mirado: lo que depende de algo que no
// se encontró sale «no se puede», y lo que nubeiro no puede mirar, «a mano».
// =============================================================================

import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { completa, fichero, nombreDe, rutaDe } from './adjuntos'
import { dinero, totalDe, type Resultado } from './calculo'
import { buscarPieza, esCalculo, ordenSoloLee, type Paso, type Pieza, type Receta } from './catalogo'
import { clavesDe } from './decodificar'
import { calculosDe, carpetaDe, type Ejecucion, type Guardados } from './ejecucion'
import { Ejecutor, Fallo, type Reconectar } from './ejecutor'
import { estado, razonFichero } from './hogar'
import { consultar } from './jmespath'
import { leerMarcas } from './marcas'
import { ejecutar, ejecutarPieza, expresion, formDePieza, nuevaEjecucion } from './motor'
import { comoTexto, decimal } from './orden'
import { preguntarIP, tituloDe } from './plan'
import { Sustitucion, type Entorno } from './sustituir'
import { lineaDe, type Trabajo } from './trabajo'
import type { Formulario } from './valores'

export interface Linea {
  estado: 'bien' | 'mal' | 'a mano' | 'no se puede'
  titulo: string
  detalle: string
  ordenes?: string[]
  paso?: string                 // el paso de la receta, si es la línea de un paso
  id?: string                   // lo que encontró
}
type Dicho = Pick<Linea, 'estado' | 'detalle' | 'ordenes' | 'id'>
type Comprobacion = NonNullable<(Receta | Pieza)['comprobaciones']>[number]

const una = (s = '') => s.trim().split(/\s+/).join(' ')
const noDeshace = (p: Paso) => [p.deshace].flat().length === 1 && [p.deshace].flat()[0] === 'no'
const noSePuede = (detalle: string): Dicho => ({ estado: 'no se puede', detalle })
const mal = (detalle: string): Dicho => ({ estado: 'mal', detalle })

// Lo que hace falta para comprobar algo: una receta, o lo que hizo una ejecución.
export interface AComprobar {
  f: Formulario
  t: Trabajo
  guardados: Guardados
  calculos: Resultado[]
  titulo: string
  detalle: string               // «ejecución 0007 · red pública y privada»
  ruta: string                  // dónde va el informe
}

export const lineaDeTrabajo = (receta: Receta | Pieza, { c, s }: Trabajo) => esCalculo(receta) ? 'cálculo' : lineaDe(c.nombre, c.region, s)

export async function deReceta(f: Formulario, t: Trabajo): Promise<AComprobar> {
  const { titulo } = f.receta
  let calculos: Resultado[] = []
  if (esCalculo(f.receta)) {
    // No hay nada en la cuenta que mirar: se comprueba el cálculo, hecho en memoria.
    const ej = nuevaEjecucion(f, t, '')
    await ejecutar(ej, f, t, { avisar: () => {} })
    calculos = calculosDe(ej).map(c => c.calculo)
  }
  const ahora = fecha(), archivo = `${ahora.dia}-${ahora.hora}${ahora.segundos}-${nombreDe(f.receta)}.md`
  return { f, t, guardados: {}, calculos, titulo, detalle: titulo + (f.variante && ` · variante ${f.variante}`), ruta: join(estado, 'comprobaciones', archivo) }
}

export function deEjecucion(ej: Ejecucion, f: Formulario, t: Trabajo): AComprobar {
  return {
    f, t, guardados: ej.guardados, calculos: calculosDe(ej).map(c => c.calculo), titulo: ej.titulo,
    detalle: `ejecución ${ej.numero} · ${ej.titulo}`, ruta: join(carpetaDe(ej), 'comprobar.md'),
  }
}

function fecha() {
  const d = new Date(), dos = (n: number) => String(n).padStart(2, '0')
  return { dia: [d.getFullYear(), dos(d.getMonth() + 1), dos(d.getDate())].join('-'), hora: dos(d.getHours()) + dos(d.getMinutes()), segundos: dos(d.getSeconds()) }
}

// -----------------------------------------------------------------------------
// MIRAR
// -----------------------------------------------------------------------------

export async function comprobar(q: AComprobar, reconectar?: Reconectar) {
  const { f } = q, c = new Comprobador(q, reconectar), lineas: Linea[] = []
  for (const p of f.receta.pasos) {
    if (p.repite || p.calcula || !f.cumple(p.cuando)) continue
    const linea = (d: Dicho): Linea => ({ titulo: tituloDe(p), paso: p.id, ...d })
    if (p.manual) lineas.push(linea({ estado: 'a mano', detalle: await c.conDatos(p.manual) }))
    else if (p.usa) lineas.push(...await c.pieza(p, linea))
    else if (p.existe) lineas.push(linea(await c.paso(p, c.deLaReceta)))
    else if (c.busca(p)) {
      // Solo recoge datos, no es algo montado: si va bien no sale como línea.
      const d = await c.paso({ ...p, existe: p.orden, guarda_si_existe: p.guarda }, c.deLaReceta)
      if (d.estado !== 'bien') lineas.push(linea(d))
    }
  }
  for (const cp of f.receta.comprobaciones ?? []) {
    if (cp.variante && cp.variante !== f.variante || !f.cumple(cp.cuando)) continue
    const d = await c.comprobacion(cp)
    if (d.estado === 'mal' && cp.pista) d.detalle += ' · ' + await c.conDatos(cp.pista)
    lineas.push({ titulo: cp.titulo, ...d })
  }
  return lineas
}

// De quién son los valores, los ficheros y lo encontrado: de la receta o de la
// pieza que usa un paso.
interface Ambito { f: Formulario; ruta?: string; g: Guardados; region?: string }

class Comprobador {
  readonly deLaReceta: Ambito
  private region: string

  constructor(private q: AComprobar, private reconectar?: Reconectar) {
    const receta = completa(q.f.receta)
    this.deLaReceta = { f: q.f, ruta: rutaDe(receta), g: { ...q.guardados } }
    this.region = q.t.c.region
  }

  private entorno({ f, ruta, g }: Ambito, mas: Partial<Entorno> = {}) {
    return new Sustitucion({
      form: f, guardados: g, cuenta: this.q.t.s.cuenta, region: '', miIP: preguntarIP,
      leerFichero: ruta === undefined ? undefined : nombre => fichero(ruta, nombre),
      escribirFichero: () => { throw new Error('una comprobación no escribe ficheros') }, ...mas,
    })
  }

  // Un texto para una persona: lo que no se sabe sale como «<nombre>».
  async conDatos(texto: string) {
    const s = this.entorno(this.deLaReceta, { pendiente: true, region: this.region })
    return s.texto(una(texto)).catch(() => una(texto))
  }

  // Un paso sin «existe» que solo pregunta se puede repetir para encontrar lo que
  // guarda, si aún no se sabe.
  // MOTIVO -> Sin esto, contra algo montado a mano no se encuentra ni la vpc por
  // defecto, y lo que cuelga de ella sale «no se puede».
  busca(p: Paso) {
    return !!p.orden && noDeshace(p) && ordenSoloLee(p.orden) && clavesDe(p.guarda).some(k => !Object.hasOwn(this.deLaReceta.g, k))
  }

  private async lanzar(s: Sustitucion, plantilla: string, region: string) {
    let linea: string
    try { linea = await s.orden(plantilla) } catch (e) { return { orden: '', fallo: (e as Error).message } }
    const { c, guardia } = this.q.t, ejecutor = new Ejecutor(c, guardia), o = { titulo: 'comprobar', linea, region }, orden = ejecutor.mostrada(o)
    try { return { orden, ...await ejecutor.lanzar(o) } }
    catch (e) { return { orden, fallo: e instanceof Fallo ? e.conCodigo : (e as Error).message } }
  }

  // Mira si lo que crea un paso está, y recoge sus ids.
  async paso(p: Paso, ambito: Ambito): Promise<Dicho> {
    const { f, g } = ambito, falta = faltan(p.existe!, f, g)
    if (falta.length) return noSePuede(depende(falta))
    const s = this.entorno(ambito)
    let region: string
    try { region = p.region ? await s.texto(p.region) : ambito.region ?? this.region } catch (e) { return noSePuede((e as Error).message) }
    s.e.region = region
    const { datos, orden, fallo } = await this.lanzar(s, p.existe!, region) as { datos?: unknown; orden: string; fallo?: string }
    const ordenes = [orden], claves = clavesDe(p.guarda_si_existe), encontrado: Guardados = {}
    if (fallo) return { ...mal('no está · ' + fallo), ordenes }
    for (const k of claves) {
      let consulta: string
      try { consulta = await expresion(p.guarda_si_existe![k], s) } catch (e) { return { ...noSePuede((e as Error).message), ordenes } }
      let v: unknown
      try { v = consultar(datos, consulta) } catch { /* no lo trae */ }
      if (v == null || v === '') return { ...mal('no está'), ordenes }
      encontrado[k] = v
    }
    if (!claves.length && (datos == null || vacia(datos))) return { ...mal('no está'), ordenes }
    Object.assign(g, encontrado)
    // Se enseña su id si guarda uno; si no, lo primero que guarda.
    const clave = claves.find(k => k.endsWith('_id')) ?? claves[0], id = clave ? comoTexto(encontrado[clave]) : 'está'
    return { estado: 'bien', detalle: id, id, ordenes }
  }

  // Lo que crea un paso con «usa»: los pasos de la pieza con sus valores. Los que
  // no crean nada (deshace: "no") solo recogen datos.
  async pieza(p: Paso, linea: (d: Dicho) => Linea): Promise<Linea[]> {
    const { f, g } = this.deLaReceta, pieza = buscarPieza(p.usa!)
    if (!pieza) return [linea(noSePuede(`no hay ninguna pieza «${p.usa}»`))]
    const falta = [...new Set(clavesDe(p.con).flatMap(k => typeof p.con![k] === 'string' ? faltan(p.con![k] as string, f, g) : []))]
    if (falta.length) return [linea(noSePuede(depende(falta)))]
    let region: string, form: Formulario
    try {
      // La región del paso vale para toda la pieza; un paso de ella con la suya gana.
      region = p.region ? await this.entorno({ f, g }).texto(p.region) : this.region
      form = await formDePieza(pieza, p.con, f.perfil, this.q.t.s.cuenta, this.entorno(this.deLaReceta, { region }))
    } catch (e) { return [linea(noSePuede((e as Error).message))] }
    const pasos = form.receta.pasos, crean = pasos.filter(sp => sp.existe && !noDeshace(sp)).length
    const ambito = { f: form, ruta: rutaDe(completa(pieza)), g: {} as Guardados, region }, lineas: Linea[] = []
    for (const sp of pasos) {
      if (!sp.existe || sp.repite || !form.cumple(sp.cuando)) continue
      const l = linea(await this.paso(sp, ambito))
      if (noDeshace(sp)) continue
      lineas.push(crean > 1 && sp.titulo ? { ...l, titulo: `${l.titulo} · ${sp.titulo}` } : l)
    }
    const renombra = clavesDe(p.guarda)
    if (!renombra.length) Object.assign(g, ambito.g)
    for (const k of renombra) if (Object.hasOwn(ambito.g, p.guarda![k])) g[k] = ambito.g[p.guarda![k]]
    return lineas
  }

  // Una pregunta a la nube con la respuesta que se espera.
  async comprobacion(cp: Comprobacion): Promise<Dicho> {
    if (cp.manual) return { estado: 'a mano', detalle: await this.conDatos(cp.manual) }
    if (cp.total) return this.total(cp)
    const { f, g } = this.deLaReceta, s = this.entorno(this.deLaReceta)
    try { s.e.region = cp.region ? await s.texto(cp.region) : this.region } catch (e) { return noSePuede((e as Error).message) }
    const { region } = s.e
    let valor: unknown, texto = '', ordenes: string[] | undefined
    if (cp.usa) {
      const falta = clavesDe(cp.con).map(k => faltan(String(cp.con![k]), f, g)).find(x => x.length)
      if (falta) return noSePuede(depende(falta))
      try { valor = await ejecutarPieza(cp.usa, cp.con, f, g, region, this.q.t, this.reconectar) }
      catch (e) { return mal((e as Error).message) }
    } else {
      const orden = cp.orden ?? '', falta = faltan(orden, f, g)
      if (falta.length) return noSePuede(depende(falta))
      // GUARD -> Lo que aquí no se lanza no está mal: queda para mirarlo a mano.
      const { c, guardia } = this.q.t, claro = guardia.porqueNo(orden.trim().split(/\s+/), c.perfil)
      if (claro) return { estado: 'a mano', detalle: claro }
      const r = await this.lanzar(s, orden, region) as { datos?: unknown; salida?: string; orden: string; fallo?: string }
      ordenes = [r.orden]
      if (r.fallo) return { ...mal(r.fallo), ordenes }
      valor = r.datos
      texto = r.salida ?? ''
    }
    try {
      if (cp.extrae) {
        const consulta = await expresion(cp.extrae, s)
        try { valor = consultar(valor, consulta) } catch (e) { throw new Error(`la expresión «${consulta}» no vale: ${(e as Error).message}`) }
        texto = comoTexto(valor)
      }
      return { ...await this.comparar(cp, valor, texto, s), ordenes }
    } catch (e) { return { ...noSePuede((e as Error).message), ordenes } }
  }

  private async comparar(cp: Comprobacion, valor: unknown, texto: string, s: Sustitucion): Promise<Dicho> {
    if (cp.contiene) {
      const quiero = await s.texto(cp.contiene), esta = texto.includes(quiero)
      return { estado: esta ? 'bien' : 'mal', detalle: `${esta ? '' : 'no '}contiene «${quiero}»` }
    }
    if (cp.es === null) return valor == null || !texto ? { estado: 'bien', detalle: 'no hay nada' } : mal(`es «${texto}» y se esperaba que no hubiera nada`)
    if (cp.es !== undefined) {
      const quiero = await s.texto(escrito(cp.es))
      return texto === quiero ? { estado: 'bien', detalle: texto } : mal(`es «${texto}» y se esperaba «${quiero}»`)
    }
    return { estado: 'bien', detalle: cp.extrae ? texto : 'responde' }
  }

  // Un total de un cálculo con la cifra esperada.
  private async total({ total, es }: Comprobacion): Promise<Dicho> {
    const { calculos } = this.q, s = this.entorno(this.deLaReceta)
    if (!calculos.length) return noSePuede('no hay ningún cálculo')
    let grupo: string, escenario: string
    try { [grupo, escenario] = [await s.texto(total!.grupo), await s.texto(total!.escenario)] } catch (e) { return noSePuede((e as Error).message) }
    const quiero = es == null || !String(es).trim() ? NaN : Number(es)
    if (Number.isNaN(quiero)) return noSePuede('«es» no es un número')
    for (const r of calculos) {
      const v = totalDe(r, grupo, escenario)
      if (v === undefined) continue
      return Math.abs(v - quiero) < 0.005 ? { estado: 'bien', detalle: dinero(v, r.Moneda) } : mal(`${dinero(v, r.Moneda)} y se esperaba ${dinero(quiero, r.Moneda)}`)
    }
    return noSePuede(`el cálculo no tiene «${grupo}» en «${escenario}»`)
  }
}

const escrito = (v: unknown) => typeof v === 'number' && !Number.isInteger(v) ? decimal(v) : String(v)
const depende = (falta: string[]) => `depende de «${falta.join('», «')}», que no se ha encontrado`

// Los guardados que usa un texto y no se han encontrado.
function faltan(texto: string, f: Formulario, g: Guardados) {
  const siempre = ['perfil', 'cuenta', 'region', 'mi_ip', 'elemento', 'escenario']
  try {
    return [...new Set(leerMarcas(texto).filter(m => !m.clase && !siempre.includes(m.nombre) && !Object.hasOwn(g, m.nombre) && !f.valor(m.nombre)).map(m => m.nombre))]
  } catch { return [] }
}

// Una respuesta con todas sus listas vacías no trae nada.
function vacia(datos: unknown) {
  return !!datos && typeof datos === 'object' && !Array.isArray(datos) && Object.values(datos).every(v => Array.isArray(v) && !v.length)
}

// -----------------------------------------------------------------------------
// CONTAR
// -----------------------------------------------------------------------------

export const marcaDe = ({ estado }: Linea) => ({ bien: '✓', mal: '✗' } as Record<string, string>)[estado] ?? '·'
export const cuantas = (ls: Linea[], estado: Linea['estado']) => ls.filter(l => l.estado === estado).length

// «6 bien · 1 mal · 1 a mano · 1 no se puede», sin los ceros.
export function resumir(ls: Linea[]) {
  return (['bien', 'mal', 'a mano', 'no se puede'] as const).filter(e => cuantas(ls, e)).map(e => `${cuantas(ls, e)} ${e}`).join(' · ') || 'nada que comprobar'
}

export function escribirInforme(q: AComprobar, ls: Linea[]) {
  const { dia, hora } = fecha(), ordenes = ls.flatMap(l => (l.ordenes ?? []).map(o => `# ${l.titulo}\n${o}`))
  const texto = `# Comprobar · ${q.titulo}\n\n${lineaDeTrabajo(q.f.receta, q.t)} · ${dia} ${hora.slice(0, 2)}:${hora.slice(2)} · ${resumir(ls)}\n\n| | comprobación | resultado |\n|---|---|---|\n`
    + ls.map(l => `| ${marcaDe(l)} | ${l.titulo} | ${l.detalle.replaceAll('|', '\\|')} |\n`).join('')
    + (ordenes.length ? '\n## Órdenes\n\n```bash\n' + ordenes.join('\n\n') + '\n```\n' : '')
  try {
    mkdirSync(dirname(q.ruta), { recursive: true, mode: 0o700 })
    writeFileSync(q.ruta, texto, { mode: 0o600 })
  } catch (e) { throw new Error(razonFichero(e, q.ruta)) }
  return q.ruta
}
