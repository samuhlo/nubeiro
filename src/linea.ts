// =============================================================================
// [UI] LÍNEA DE CONTEXTO
// «academy · us-east-1 · 4712…8830 · 3 h 12 min»: dónde cae lo que se haga. La
// comparten todas las vistas; se pregunta una vez y al volver al inicio.
// =============================================================================

import { prepararHogar } from './configuracion'
import { si, type Contexto, type Sesion } from './contextos'
import { ErrorOpcion } from './error-opcion'
import { hogar } from './opciones'
import { buscarTrabajo, lineaDe } from './trabajo'

export const sinContextos = 'no hay contextos; di uno: nubeiro conectar <nombre>'
let linea = ''
let actual: { c: Contexto; s: Sesion } | undefined
let pedida: Promise<void> | undefined

export const lineaActual = () => linea
// Si cae en una cuenta real, va en amarillo.
export const lineaReal = () => si(actual?.c.real)
// El contexto actual con su sesión, si se han podido mirar.
export const contextoActual = () => actual

export function ponerLinea(texto: string, de?: { c: Contexto; s: Sesion }) {
  linea = texto
  actual = de
  pedida ??= Promise.resolve()
}

// La vista de contexto no la pide: la pone ella al mirar los suyos.
export function mirarLinea(otraVez = false) {
  if (otraVez) pedida = undefined
  return pedida ??= mirar()
}

async function mirar() {
  try {
    prepararHogar()
    const { c, s } = await buscarTrabajo(hogar().perfil, {})
    actual = { c, s }
    linea = lineaDe(c.nombre, c.region, s)
  } catch (e) {
    actual = undefined
    linea = e instanceof ErrorOpcion && e.codigo === 'CONTEXTO_NO_EXISTE' ? sinContextos : (e as Error).message
  }
}
