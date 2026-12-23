// =============================================================================
// [FLOW] SEGUIR
// nubeiro seguir <n>: vuelve a ejecutar con los valores, la identidad, el
// contexto y la región que tenía. Lo terminado no se repite y una espera a medias
// se retoma sin lanzar otra vez su orden.
// =============================================================================

import { bloquear, Ocupada } from './bloqueo'
import { ejecutable, nombreProveedor } from './catalogo'
import { correr } from './correr'
import { carpetaDe, leerEjecucion, type Ejecucion } from './ejecucion'
import { razonFichero } from './hogar'
import { abrirHogar, falla, leerOpciones, mirarHasta, ponerContexto, ponerValores, todaviaNo } from './receta'
import { buscarTrabajo, mismaCuenta } from './trabajo'
import { Formulario, type Origen, type Perfil } from './valores'

// Una ejecución por su número: «7» o «0007».
export function buscarEjecucion(numero: string) {
  if (!/^[+-]?\d+$/.test(numero)) falla('OPCION_NO_VALE', 'una ejecución es un número', `ejecución: ${numero}`, 2)
  const entero = String(Number(numero)).padStart(4, '0')
  try { return leerEjecucion(entero) }
  catch { return falla('NO_EXISTE', `no hay ninguna ejecución ${entero}; mira «nubeiro ejecuciones»`, `ejecución: ${numero}`) }
}

// Bloqueada para este proceso: es para cambiarla.
export function abrirEjecucion(numero: string) {
  const dir = carpetaDe(buscarEjecucion(numero))
  try { bloquear(dir) }
  catch (e) {
    if (e instanceof Ocupada) falla('EN_MARCHA', e.message, `ejecución: ${numero}`)
    falla('EJECUCION_ROTA', razonFichero(e, dir), `ejecución: ${numero}`)
  }
  // Quien la tenía ha podido avanzar mientras tanto.
  return buscarEjecucion(numero)
}

// La identidad con la que se lanzó: cambiar de identidad no le cambia las
// etiquetas a medias. Vale la de ahora si se pide otra o si aquella ya no existe.
export function perfilDe(h: Pick<ReturnType<typeof abrirHogar>, 'temporal' | 'perfil' | 'perfilDe'>, { identidad }: Ejecucion): Perfil {
  if (h.temporal || !identidad) return h.perfil
  try { return h.perfilDe(identidad) } catch { return h.perfil }
}

// El formulario de la receta con los valores que tenía la ejecución, cada uno con
// su origen. Los que la receta ya no pide se dejan.
export function restaurar(ej: Ejecucion, perfil: Perfil) {
  const receta = ejecutable(ej.receta)
  if (!receta) throw new Error(`la receta «${ej.receta}» de la ejecución ${ej.numero} ya no existe`)
  const f = new Formulario(receta, perfil)
  f.variante = ej.variante ?? ''
  for (const { nombre, dato: { es_lista, lista = [], texto = '' }, origen } of ej.valores) {
    if (!f.valor(nombre)) continue
    try { f.poner(nombre, es_lista ? lista.join(',') : texto, origen as Origen) }
    catch (e) { throw new Error(`valor «${nombre}» de la ejecución ${ej.numero}: ${(e as Error).message}`) }
  }
  return f
}

// GUARD -> Limpiar no llegó al final. Lo terminado no se repite, así que seguir daría
// por hecho lo que ya se borró. Go sigue.
export const medioLimpia = (ej: Ejecucion) => ej.estado !== 'limpiada' && ej.pasos.some(p => p.tramos.some(t => t.deshacer.some(d => d.hechas)))
export const seBorro = 'ya se ha borrado parte de lo que creó, y al seguir se daría por hecho; termina de limpiarla'

export async function seguir(args: string[], temporal: string) {
  const uso = 'di qué ejecución: nubeiro seguir <n>', o = leerOpciones(args, uso)
  if (!o.sueltos.length) falla('OPCION_NO_VALE', uso, '', 2)
  // GUARD -> Ignorarla crearía de verdad a quien ha pedido lo contrario.
  if (o.enSeco) falla('OPCION_NO_VALE', 'seguir crea lo que falta y no tiene --en-seco; para ver las órdenes: nubeiro receta <nombre> --en-seco', 'opción: --en-seco', 2)
  const h = abrirHogar(temporal), ej = abrirEjecucion(o.sueltos[0]), { numero } = ej
  o.ordenes ||= h.prefs.ver_ordenes === 'siempre'
  if (ej.estado === 'hecha') return console.log(`[ok]   la ejecución ${numero} ya está hecha`)
  if (ej.estado === 'limpiada') falla('LIMPIADA', 'está limpiada; para volver a montarla, lanza la receta otra vez', `ejecución: ${numero}`)
  if (medioLimpia(ej)) falla('A_MEDIO_LIMPIAR', `${seBorro}: nubeiro limpiar ${numero}`, `ejecución: ${numero}`)
  if (ej.receta === 'orden-libre') falla('NO_SE_SIGUE', 'es una orden libre que falló: no creó nada; corrígela y vuelve a lanzarla', `ejecución: ${numero}`)
  if (ej.proveedor !== nombreProveedor) falla('SIN_PROVEEDOR', `no hay proveedor «${ej.proveedor}»`)
  const t = await buscarTrabajo(h.perfil, { contexto: ej.contexto, region: ej.region, exigirSesion: true })
  try { mismaCuenta(ej, t.s.cuenta) } catch (e) { falla('OTRA_CUENTA', (e as Error).message, `ejecución: ${numero}`) }
  let f: Formulario
  try { f = restaurar(ej, perfilDe(h, ej)) }
  catch (e) { return falla('RECETA_ROTA', (e as Error).message) }
  ponerContexto(f, t.s.cuenta, t.c.region)
  ponerValores(f, o)
  mirarHasta(f, o.hasta)
  const falta = todaviaNo(f)
  if (falta) falla('TODAVIA_NO', falta, `ejecución: ${numero}`)
  ej.valores = f.apuntados()
  await correr(ej, f, t, o)
}
