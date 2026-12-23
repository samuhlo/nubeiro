// =============================================================================
// [FLOW] CONTEXTO DE TRABAJO
// Dónde va a caer una receta: el contexto que se pide o el actual, su región y
// su sesión.
// =============================================================================

import { archivo, clases, cuentaCorta, ErrorContextos, listar, sesion, si, type Contexto, type Sesion } from './contextos'
import { ErrorOpcion } from './error-opcion'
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
