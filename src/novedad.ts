// =============================================================================
// [FLOW] VERSIÓN NUEVA
// Si hay una versión más nueva publicada en el canal. Preguntar es lo mismo que hace
// «nubeiro actualizar --en-seco», con poco tiempo de espera; lo que contesta queda
// apuntado unas horas para no salir a la red cada vez que se abre.
// =============================================================================

import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { leer } from './configuracion'
import { cuando } from './ejecucion'
import { enlace, leerInstalacion, planear, type Instalacion } from './entrega'
import { ErrorOpcion } from './error-opcion'
import { estado, raiz } from './hogar'
import type { Preferencias } from './opciones'
import { dentro } from './zip'

// Lo último que se supo del canal, tal como se apunta.
interface Apuntada { mirado: string; instalada: string; canal: string; ultima?: string; al_dia: boolean; fallo?: string }
export interface Novedad { canal?: string; version?: string; texto: string; sabe?: boolean; hay?: boolean }

const ruta = join(estado, 'novedad.json'), hora = 3_600_000
export const motivoCorto = (e: unknown) => e instanceof ErrorOpcion ? e.codigo.toLowerCase().replaceAll('_', ' ') : 'sin red'

function enUso(): Instalacion | undefined { try { return leerInstalacion() } catch { /* como si no la hubiera */ } }

// GUARD -> Lo apuntado con otra versión en uso (antes de actualizar o de volver) ya no
// dice nada: se trata como si no se hubiera mirado.
function apuntada({ version, canal }: Instalacion): Apuntada | undefined {
  try {
    const n: Apuntada = JSON.parse(readFileSync(ruta, 'utf8'))
    return n.instalada === version && n.canal === canal ? n : undefined
  } catch { /* aún nada */ }
}

// Lo que se sabe sin salir a la red.
export function loSabido(): Novedad {
  const e = enUso(), n = e && apuntada(e)
  return n ? comoSeVe(n) : { canal: e?.canal, texto: '' }
}

// Pregunta si lo apuntado ya no vale; con «ahora», siempre. Sin apuntar, lo que se
// pregunta no se guarda: es como mira el doctor, que no escribe nada.
export async function mirarNovedad({ ahora = false, apuntar = true } = {}): Promise<Novedad> {
  const e = enUso()
  if (!e) return { texto: '' }
  const n = apuntada(e)
  if (!ahora && n && Date.now() - Date.parse(n.mirado) < (n.fallo ? hora / 2 : 6 * hora)) return comoSeVe(n)
  if (!ahora && !miraVersiones()) return { canal: e.canal, texto: 'no se mira: mirar_versiones está en «no»' }
  const nueva: Apuntada = { mirado: new Date().toISOString(), instalada: e.version, canal: e.canal, al_dia: false }
  try {
    const { entrega, alDia } = await planear({}, AbortSignal.timeout(4000))
    Object.assign(nueva, { ultima: entrega.version.texto, al_dia: alDia })
  } catch (e) { nueva.fallo = motivoCorto(e) }
  // GUARD -> Si no se puede apuntar se pregunta otra vez la próxima; no es motivo para
  // dejar de decir lo que se acaba de saber.
  if (apuntar) try {
    mkdirSync(estado, { recursive: true, mode: 0o700 })
    writeFileSync(ruta, JSON.stringify(nueva) + '\n', { mode: 0o600 })
  } catch { /* la próxima */ }
  return comoSeVe(nueva)
}

function miraVersiones() {
  try { return leer<Preferencias>('preferencias').mirar_versiones !== false } catch { return true }
}

function comoSeVe({ canal, ultima: version, fallo, al_dia, mirado }: Apuntada): Novedad {
  if (fallo) return { canal, version, texto: `no se pudo mirar · ${fallo}` }
  if (al_dia) return { canal, version, sabe: true, texto: `al día · mirado ${cuando(mirado)}` }
  return { canal, version, sabe: true, hay: true, texto: `${version} disponible` }
}

// -----------------------------------------------------------------------------
// SEGUIR EN LA VERSIÓN NUEVA
// -----------------------------------------------------------------------------

// Si la versión en uso ya no es la que había al lanzar la orden.
// GUARD -> Solo si este proceso es el nubeiro instalado: uno lanzado desde otro sitio (el
// de desarrollo) no se cambia por el instalado a media sesión.
export function tocaReabrir(alLanzar = '') {
  const e = enUso()
  return !!alLanzar && !!e && e.version !== alLanzar && dentro(relative(raiz, process.execPath))
}

// Cambia este proceso por el nubeiro que está ahora en uso, en la vista de sistema.
export function reabrirse(): never { return process.execve!(enlace, [enlace, '-vista', 'sistema'], process.env) }
