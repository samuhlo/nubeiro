// =============================================================================
// [FLOW] ACTUALIZAR UNA TARIFA
// nubeiro tarifa actualizar <nombre>: pide a la nube los precios de cada concepto
// que dice «pide», enseña qué cambia y, si se confirma, escribe una copia propia.
// La orden y las expresiones salen de la tarifa: aquí no hay nada de ninguna nube.
// =============================================================================

import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { isMap, parseDocument, Scalar, YAMLMap, YAMLSeq, type Pair } from 'yaml'
import { textoDeTarifa } from './adjuntos'
import { argumentos } from './argumentos'
import { numero, seguido, unitario } from './calculo'
import { buscarTarifa, comparar, nombreProveedor, type Tarifa } from './catalogo'
import { reconectar } from './conectar'
import { Ejecutor, Fallo } from './ejecutor'
import { conTilde, configuracion, razonFichero } from './hogar'
import { consultar } from './jmespath'
import { comoTexto, mostrar, partir } from './orden'
import { abrirHogar, falla, hoy, leerLinea } from './receta'
import { buscarTrabajo } from './trabajo'

type Concepto = NonNullable<Tarifa['conceptos']>[string]
type Tramo = NonNullable<Concepto['tramos']>[number]
type Precios = Pick<Concepto, 'precio' | 'tramos'>

// «0,0125» o «100 GB a 0 · 10.240 GB a 0,09 · el resto a 0,085».
function describir({ precio, tramos = [] }: Precios) {
  return precio != null ? unitario(precio) : tramos.map(t => (t.gb ? `${numero(t.gb)} GB a ` : 'el resto a ') + unitario(t.precio ?? 0)).join(' · ')
}

function leerNumero(texto: string) {
  if (texto === 'Inf') return Infinity
  if (!/^[-+]?(\d+\.?\d*|\.\d+)(e[-+]?\d+)?$/i.test(texto)) throw new Error(`«${texto}» no es un número`)
  return Number(texto)
}

// -----------------------------------------------------------------------------
// PEDIR
// -----------------------------------------------------------------------------

class Consulta {
  readonly ordenes: string[] = []       // las lanzadas, como se escribirían en la terminal
  private de: NonNullable<Tarifa['actualiza']>

  constructor(private t: Tarifa, private ejecutor: Ejecutor) { this.de = t.actualiza! }

  // La tarifa tiene un precio para todas sus regiones: tienen que dar lo mismo.
  async concepto({ servicio = '', filtros = [], antes = [] }: NonNullable<Concepto['pide']>): Promise<Precios> {
    const [primera, ...otras] = this.t.regiones!
    const pedir = (region: string) => this.enRegion(region, servicio, filtros).catch(e => { throw new Error(`${region}: ${e instanceof Fallo ? e.conCodigo : (e as Error).message}`) })
    const tramos = await pedir(primera)
    for (const region of otras) {
      const suyos = await pedir(region), [a, b] = [describir({ tramos }), describir({ tramos: suyos })]
      if (a !== b) throw new Error(`${primera} y ${region} no cuestan igual (${a} · ${b}); la tarifa tiene un precio para todas sus regiones`)
    }
    const todos = [...antes, ...tramos]
    return todos.length === 1 && !todos[0].gb ? { precio: todos[0].precio ?? 0 } : { tramos: todos }
  }

  private async enRegion(region: string, servicio: string, filtros: string[]) {
    const poner = (texto: string) => texto.replaceAll(/\{(servicio|region)\}/g, (_, k) => k === 'region' ? region : servicio), base = poner(this.de.orden ?? '')
    let args: string[]
    try { args = partir(base) } catch (e) { throw new Error(`la orden «${base}» está mal escrita: ${(e as Error).message}`) }
    const orden = { titulo: 'actualizar tarifa', linea: mostrar([...args, ...filtros.map(poner)]), region: this.de.region ?? '' }
    this.ordenes.push(this.ejecutor.mostrada(orden))
    const { datos } = await this.ejecutor.lanzar(orden), lista = consultar(datos, this.de.productos ?? '')
    // Un producto puede venir como un texto con JSON dentro: se abre.
    const productos = (Array.isArray(lista) ? lista : []).map(p => {
      try { return typeof p === 'string' ? JSON.parse(p) : p } catch (e) { throw new Error(`un producto no es JSON: ${(e as Error).message}`) }
    })
    if (!productos.length) throw new Error('los filtros no dan ningún producto')
    if (productos.length > 1) throw new Error(`los filtros dan ${productos.length} productos y tienen que dar uno: falta un filtro`)
    return this.tramos(productos[0])
  }

  // En orden, seguidos, y el último sin límite si acaba en «Inf».
  private tramos(producto: unknown): Tramo[] {
    const { tramos: donde = '', desde = '', hasta = '', precio = '' } = this.de, lista = consultar(producto, donde)
    if (!Array.isArray(lista) || !lista.length) throw new Error(`el producto no tiene tramos en «${donde}»`)
    const leidos = lista.map(d => {
      const [a, b, p] = [desde, hasta, precio].map(expresion => {
        const texto = comoTexto(consultar(d, expresion))
        try { return leerNumero(texto) } catch (e) { throw new Error(`«${expresion}»: ${(e as Error).message}`) }
      })
      return { desde: a, hasta: b, precio: p }
    }).sort((a, b) => a.desde - b.desde)
    return leidos.map((t, i) => {
      const anterior = leidos[i - 1]
      if (anterior && t.desde !== anterior.hasta) throw new Error(`los tramos no van seguidos: uno acaba en ${numero(anterior.hasta)} GB y el siguiente empieza en ${numero(t.desde)}`)
      if (t.hasta === Infinity && i < leidos.length - 1) throw new Error('un tramo sin límite no es el último')
      return { gb: t.hasta === Infinity ? 0 : t.hasta - t.desde, precio: t.precio }
    })
  }
}

// -----------------------------------------------------------------------------
// ESCRIBIR
// -----------------------------------------------------------------------------

// Cambia solo la fecha, la fuente y los precios pedidos: los comentarios, el orden
// y lo demás quedan como estaban.
function escribirTarifa(texto: string, fuente: string, nuevos: Map<string, Precios>) {
  const doc = parseDocument(texto)
  if (doc.errors.length || !isMap(doc.contents)) throw new Error(doc.errors[0]?.message ?? 'la tarifa no es un mapa de YAML')
  const plano = (valor: unknown) => Object.assign(new Scalar(valor), { type: 'PLAIN' as const })
  const cambiar = (clave: string, valor: string) => {
    const antes = doc.get(clave, true) as Scalar | undefined
    doc.set(clave, Object.assign(plano(valor), { comment: antes?.comment, commentBefore: antes?.commentBefore }))
  }
  cambiar('fecha', hoy())
  if (fuente) cambiar('fuente', fuente)
  const conceptos = doc.get('conceptos')
  if (!isMap(conceptos)) throw new Error('la tarifa no tiene «conceptos»')
  const cifra = (n: number) => Object.assign(plano(n), { source: seguido(n), minFractionDigits: seguido(n).split('.')[1]?.length })
  for (const [nombre, { precio, tramos = [] }] of nuevos) {
    const concepto = conceptos.get(nombre)
    if (!isMap(concepto)) throw new Error(`la tarifa no tiene el concepto «${nombre}»`)
    const es = (p: Pair<unknown, unknown>, ...claves: string[]) => claves.includes(String((p.key as Scalar).value))
    const sitio = concepto.items.findIndex(p => es(p, 'precio', 'tramos')), donde = sitio < 0 ? concepto.items.length : sitio
    concepto.items = concepto.items.filter(p => !es(p, 'precio', 'tramos'))
    if (precio != null) { concepto.items.splice(donde, 0, doc.createPair('precio', cifra(precio))); continue }
    // Escrito en una línea pasa a varias, para que se lea un tramo en cada una.
    concepto.flow = false
    const lista = new YAMLSeq(doc.schema)
    for (const t of tramos) {
      const m = new YAMLMap(doc.schema)
      m.flow = true
      if (t.gb) m.set(doc.createNode('gb'), cifra(t.gb))
      m.set(doc.createNode('precio'), cifra(t.precio ?? 0))
      lista.items.push(m)
    }
    concepto.items.splice(donde, 0, doc.createPair('tramos', lista))
  }
  return doc.toString({ lineWidth: 0, flowCollectionPadding: false })
}

export async function tarifa(args: string[], temporal: string) {
  if (args[0] !== 'actualizar') falla('OPCION_NO_VALE', 'nubeiro tarifa actualizar <nombre>', '', 2)
  const o = argumentos(args.slice(1), ['si', 'ordenes'], ['contexto'])
  if (o?.sueltos.length !== 1) return falla('OPCION_NO_VALE', 'nubeiro tarifa actualizar <nombre> [--contexto c] [--si] [--ordenes]', '', 2)
  const h = abrirHogar(temporal), [pedida] = o.sueltos, t = buscarTarifa(pedida)
  if (!t) return falla('NO_EXISTE', `no hay ninguna tarifa «${pedida}»`, `tarifa: ${pedida}`)
  const { c, guardia } = await buscarTrabajo(h.perfil, { contexto: o.datos.get('contexto'), exigirSesion: true })
  console.log(`nubeiro · tarifa ${t.tarifa} · ${t.titulo ?? ''} · precios del ${t.fecha ?? ''}\n`)
  const noSale = (razon: string) => falla('TARIFA_NO_SE_ACTUALIZA', razon, `tarifa: ${t.tarifa}`)
  if (!t.actualiza) return noSale(`la tarifa «${t.tarifa}» no dice cómo se actualiza («actualiza»)`)
  if (!t.regiones?.length) return noSale(`la tarifa «${t.tarifa}» no dice de qué regiones es`)

  const consulta = new Consulta(t, new Ejecutor(c, guardia, undefined, claro => reconectar(c.nombre, claro)))
  const nuevos = new Map<string, Precios>(), filas: [marca: string, clave: string, valor: string][] = []
  let cambia = false
  for (const [nombre, concepto] of Object.entries(t.conceptos ?? {}).sort(([a], [b]) => comparar(a, b))) {
    const antes = describir(concepto)
    if (!concepto.pide) { filas.push(['[--]', nombre, `no se pide a la nube · ${antes}`]); continue }
    try {
      const precios = await consulta.concepto(concepto.pide), ahora = describir(precios)
      nuevos.set(nombre, precios)
      if (ahora === antes) filas.push(['[ok]', nombre, `igual · ${ahora}`])
      else filas.push(['[!!]', nombre, `antes · ${antes}`], ['', '', `ahora · ${ahora}`])
      cambia ||= ahora !== antes
    } catch (e) { filas.push(['[ERR]', nombre, (e as Error).message]) }
  }
  const ancho = Math.max(0, ...filas.map(([, clave]) => [...clave].length))
  for (const [marca, clave, valor] of filas) console.log(`${marca.padEnd(6)} ${clave}${' '.repeat(ancho + 3 - [...clave].length)}${valor}`.trimEnd())
  if (o.activas.has('ordenes')) console.log(['', ...consulta.ordenes.map(l => '  $ ' + l)].join('\n'))
  if (!nuevos.size) {
    console.log('\nno se pudo preguntar ningún precio; la tarifa se queda como está')
    process.exitCode = 1
    return
  }
  const ruta = join(configuracion, nombreProveedor, 'tarifas', t.tarifa + '.yaml')
  if (!o.activas.has('si')) {
    const r = leerLinea(`\n${cambia ? 'escribo los precios nuevos' : 'apunto la fecha de hoy'} en ${conTilde(ruta)} · escribe sí para guardarlo: `)
    if (!['sí', 'si', 's'].includes(r?.trim().toLowerCase() ?? '')) return console.log('no se guarda nada')
  }
  let texto: string
  try { texto = escribirTarifa(textoDeTarifa(t).texto, t.actualiza.fuente ?? '', nuevos) }
  catch (e) { return falla('TARIFA_ROTA', (e as Error).message, `tarifa: ${textoDeTarifa(t).ruta}`) }
  try {
    mkdirSync(dirname(ruta), { recursive: true, mode: 0o755 })
    writeFileSync(ruta, texto, { mode: 0o644 })
  } catch (e) { return falla('NO_SE_ESCRIBE', razonFichero(e, ruta), `ruta: ${ruta}`) }
  console.log('[ok]   guardada   ' + conTilde(ruta))
}
