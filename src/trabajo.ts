// =============================================================================
// [FLOW] CONTEXTO DE TRABAJO
// Dónde va a caer una receta: el contexto que se pide o el actual, su región y
// su sesión.
// =============================================================================

import { archivo, clases, cuentaCorta, ErrorContextos, Guardia, listar, sesion, si, type Contexto, type Sesion } from './contextos'
import { ErrorOpcion } from './error-opcion'
import type { Ejecucion } from './ejecucion'
import type { Perfil } from './valores'

export type Trabajo = NonNullable<Awaited<ReturnType<typeof buscarTrabajo>>>

export async function buscarTrabajo(perfil: Perfil, { contexto = '', region = '', exigirSesion = false }) {
  let lista
  try { lista = await listar(archivo(), perfil.region ?? '') }
  catch (e) { throw e instanceof ErrorContextos ? new ErrorOpcion(e.codigo, e.message, '', 1) : e }
  const { cs, actual, guardia } = lista
  const elegido = contexto ? cs.find(c => c.nombre === contexto) : actual
  if (!elegido) throw new ErrorOpcion('CONTEXTO_NO_EXISTE', `no hay ningún contexto «${contexto}»; mira «nubeiro contexto»`, `contexto: ${contexto}`, 1)
  const c: Contexto = { ...elegido, region: region || elegido.region }
  const s = await sesion(c, guardia)
  if (!s.activa && exigirSesion) throw sinSesion(c, s)
  return { c, s, guardia }
}

// Donde cae lo que no toca la nube cuando no hay ningún contexto.
export function sinContexto(region = ''): Trabajo {
  const c: Contexto = { nombre: 'sin contexto', proveedor: '', perfil: '', region, clase: '', origenRegion: '', origen: '', sinPerfil: true, esTemporal: false, esEmulador: false }
  return { c, s: { estado: 'desconocido', activa: false, orden: '', cuenta: '', identidad: '', motivo: '' }, guardia: new Guardia([]) }
}

export class OtraCuenta extends Error {}

// GUARD -> El mismo perfil puede entrar hoy en otra cuenta (un Learner Lab nuevo).
// Allí, seguir crearía, y limpiar daría por borrado lo que no encuentra. Go no lo
// mira.
export function mismaCuenta({ cuenta: suya }: Pick<Ejecucion, 'cuenta'>, cuenta: string) {
  if (suya && suya !== cuenta) throw new OtraCuenta(`se lanzó en la cuenta ${suya} y ahora se entra en ${cuenta || 'una que no se sabe cuál es'}; no se toca nada`)
}

// Pregunta la cuenta de ahora. Con la sesión caducada no se sabe, pero tampoco sale
// nada; con cualquier otro fallo, sí podría salir.
export async function comprobarCuenta(ej: Ejecucion, c: Contexto, guardia: Guardia) {
  if (!ej.cuenta) return
  const s = await sesion(c, guardia)
  if (s.activa) return mismaCuenta(ej, s.cuenta)
  if (!['sesión caducada', 'sin conectar'].includes(s.estado)) throw new OtraCuenta(`no se sabe en qué cuenta se entra (${s.estado}); no se toca nada`)
}

// Un emulador no se conecta: se arranca, y eso arregla sus tres casos.
function sinSesion(c: Contexto, s: Sesion) {
  const arrancar = '«nubeiro emulador arrancar»', falla = (codigo: string, razon: string) => new ErrorOpcion(codigo, razon, `contexto: ${c.nombre}`, 1)
  if (si(clases[c.clase]?.emulador)) {
    if (s.estado === 'parado') return falla('EMULADOR_PARADO', `parado · arráncalo con ${arrancar}`)
    if (s.estado === 'perfil de otro arranque') return falla('EMULADOR_SIN_PERFIL', `${s.estado} · ponlo al día con ${arrancar}`)
    if (s.estado === 'sin endpoint') return falla('EMULADOR_SIN_PERFIL', `${s.motivo} · rehazlo con ${arrancar}`)
  }
  return falla('SIN_SESION', `${s.estado} · conéctate con «nubeiro conectar ${c.nombre}»`)
}

// «academy · us-east-1 · 4712…8830 · 3 h 12 min».
export function lineaDe(nombre: string, region: string, { estado, activa, cuenta }: Pick<Sesion, 'estado' | 'activa' | 'cuenta'>) {
  const queda = estado.split(' · ')[1] ?? ''
  return activa ? [nombre, region, ...cuenta ? [cuentaCorta(cuenta)] : [], ...queda ? [queda] : []].join(' · ') : [nombre, region, estado].join(' · ')
}
