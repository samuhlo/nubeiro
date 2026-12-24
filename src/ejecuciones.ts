// =============================================================================
// [FLOW] HISTORIAL Y COMPROBAR EN MODO PLANO
// nubeiro ejecuciones · nubeiro comprobar <receta|n>
// =============================================================================

import { argumentos } from './argumentos'
import { ejecutable, esCalculo, nombreProveedor, type Pieza, type Receta } from './catalogo'
import { clavesDe } from './decodificar'
import { comprobar, cuantas, deEjecucion, deReceta, escribirInforme, lineaDeTrabajo, resumir, type AComprobar } from './comprobar'
import { reconectar } from './conectar'
import { cuando, hechos, leerEjecuciones, type Ejecucion } from './ejecucion'
import { conTilde, razonFichero } from './hogar'
import { ErrorOpcion } from './error-opcion'
import { escribirFilas, escribirJSON, fallo, lista, type Fila } from './plano'
import { abrirFormulario, abrirHogar, elegirVariante, falla, leerOpciones, ponerContexto, ponerValores, type Opciones } from './receta'
import { buscarEjecucion, perfilDe, restaurar } from './seguir'
import { buscarTrabajo, sinContexto } from './trabajo'

const json = (dato: unknown) => console.log(escribirJSON(dato))

export function ejecuciones(args: string[]) {
  const o = argumentos(args, ['json'], [])
  if (!o || o.sueltos.length) return falla('OPCION_NO_VALE', 'nubeiro ejecuciones [--json]', '', 2)
  let ejs: Ejecucion[]
  try { ejs = leerEjecuciones() } catch (e) { return falla('EJECUCIONES_ROTAS', razonFichero(e, '')) }
  if (o.enJSON) {
    return ejs.forEach(e => json({
      tipo: 'ejecucion', numero: e.numero, receta: e.receta, titulo: e.titulo, estado: e.estado, hechos: hechos(e), pasos: e.pasos.length,
      contexto: e.contexto, region: e.region, inicio: new Date(e.inicio).toISOString().replace(/\.\d+/, ''), ...e.encargo && { encargo: e.encargo },
    }))
  }
  console.log('nubeiro · ejecuciones')
  if (!ejs.length) return console.log('  ninguna')
  lista(ejs.map(e => filaDe(e).map((c, i, f) => i === f.length - 1 && e.encargo ? `${c} · encargo ${e.encargo}` : c)))
}

// Una ejecución en una lista: número, qué, cuándo, cómo quedó y dónde.
export function filaDe(e: Ejecucion) {
  return [e.numero, e.titulo, cuando(e.inicio), e.estado === 'limpiada' ? e.estado : `${e.estado} · ${hechos(e)} de ${e.pasos.length}`, e.contexto]
}

export async function ordenComprobar(args: string[], temporal: string) {
  const uso = 'di qué comprobar: nubeiro comprobar <receta|ejecución>', o = leerOpciones(args, uso), [que] = o.sueltos
  if (!que) falla('OPCION_NO_VALE', uso, '', 2)
  const h = abrirHogar(temporal), deUna = /^[+-]?\d+$/.test(que)
  o.ordenes ||= h.prefs.ver_ordenes === 'siempre'
  const q = deUna ? await prepararEjecucion(que, h) : await prepararReceta(que, h, o)
  const lineas = await comprobar(q, claro => reconectar(q.t.c.nombre, claro)), malas = cuantas(lineas, 'mal')
  if (malas) process.exitCode = 1
  if (o.json) {
    for (const { estado, titulo, detalle, paso, id, ordenes } of lineas) json({ tipo: 'comprobacion', estado, titulo, detalle, ...paso && { paso }, ...id && { id }, ...o.ordenes && ordenes && { ordenes } })
    return json({ tipo: 'fin', bien: cuantas(lineas, 'bien'), mal: malas, a_mano: cuantas(lineas, 'a mano'), no_se_puede: cuantas(lineas, 'no se puede') })
  }
  console.log(`nubeiro · ${lineaDeTrabajo(q.f.receta, q.t)} · comprobar · ${q.detalle}`)
  const variantes = clavesDe(q.f.receta.variantes)
  if (!deUna && !q.f.variante && variantes.length) console.log(`sin variante: con los valores por defecto · hay ${variantes.join(', ')}: --variante <nombre>`)
  escribirFilas(lineas.map(({ estado, titulo, detalle, ordenes }): Fila => ({
    clave: titulo, ordenes: o.ordenes ? ordenes : [],
    ...estado === 'mal' ? { suelta: `[ERR] :: NO_CUMPLE :: comprobación: ${titulo} · reason: ${detalle}` }
      : estado === 'bien' ? { marca: '[ok]', valor: detalle } : { marca: '[--]', valor: `${estado}: ${detalle}` },
  })))
  console.log(resumir(lineas))
  if (!o.informe) return
  try { console.log('informe: ' + conTilde(escribirInforme(q, lineas))) }
  catch (e) { fallo('INFORME_FALLA', (e as Error).message, '', 1) }
}

// Dice un fallo y, detrás, lo que añade quien lo ha pedido.
function conDetalle<T>(hacer: () => T, codigo: string, razon: string, detalle = ''): T {
  try { return hacer() }
  catch (e) {
    if (!(e instanceof ErrorOpcion)) throw e
    fallo(e.codigo, e.message, e.detalle, e.salida)
    return falla(codigo, razon, detalle, e.salida)
  }
}

const trabajoDe = (receta: Receta | Pieza, h: ReturnType<typeof abrirHogar>, donde: { contexto?: string; region?: string }) =>
  buscarTrabajo(h.perfil, { ...donde, exigirSesion: !esCalculo(receta) }).catch(e => {
    if (esCalculo(receta)) return sinContexto(h.perfil.region)
    throw e
  })

async function prepararEjecucion(que: string, h: ReturnType<typeof abrirHogar>): Promise<AComprobar> {
  const ej = conDetalle(() => buscarEjecucion(que), 'NO_EXISTE', 'mira «nubeiro ejecuciones»', `ejecución: ${que}`)
  if (ej.proveedor !== nombreProveedor) falla('SIN_PROVEEDOR', `no hay proveedor «${ej.proveedor}»`)
  const receta = ejecutable(ej.receta) ?? falla('NO_EXISTE', 'la receta de la ejecución ya no existe', `receta: ${ej.receta}`)
  const t = await trabajoDe(receta, h, ej)
  try {
    const f = restaurar(ej, perfilDe(h, ej))
    ponerContexto(f, t.s.cuenta, t.c.region)
    return deEjecucion(ej, f, t)
  } catch (e) { return falla('RECETA_ROTA', (e as Error).message) }
}

async function prepararReceta(que: string, h: ReturnType<typeof abrirHogar>, o: Opciones) {
  const receta = ejecutable(que) ?? falla('NO_EXISTE', `no hay ninguna receta ni ejecución «${que}»`, `receta: ${que}`)
  const t = await trabajoDe(receta, h, o), f = abrirFormulario(receta, h)
  ponerContexto(f, t.s.cuenta, t.c.region)
  elegirVariante(f, o.variante)
  conDetalle(() => ponerValores(f, o), 'VALOR_NO_VALE', 'mira el [ERR] de arriba')
  try { return await deReceta(f, t) }
  catch (e) { return falla('CALCULO_FALLA', (e as Error).message) }
}
