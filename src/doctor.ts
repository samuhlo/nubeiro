// =============================================================================
// [FLOW] DOCTOR
// Mira si el equipo está listo: el programa de la nube y su versión, el reloj (las nubes
// rechazan peticiones firmadas con la hora desfasada), las carpetas, el emulador, la ia y
// si hay versión nueva. Solo mira: no crea el hogar ni arregla nada.
// =============================================================================

import { existsSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { errorProveedor, ordenVersion, programa } from './catalogo'
import { leer } from './configuracion'
import { ErrorOpcion } from './error-opcion'
import { conTilde, configuracion, estado, razonFichero } from './hogar'
import { ProgramaAusente } from './lanzar'
import { decirEstado, leerMotores, mirar } from './motores'
import { mirarNovedad } from './novedad'
import type { Preferencias } from './opciones'
import { casar, lanzar, partir } from './orden'
import { escribirFilas } from './plano'
import type { Perfil } from './valores'
import { version } from './version'

// «codigo» y «razon» solo están cuando algo está mal. Sin «sabe», no se ha podido mirar.
export interface Mirada { clave: string; valor: string; origen?: string; sabe: boolean; codigo?: string; razon?: string }

export async function mirarEquipo() {
  if (errorProveedor) throw new ErrorOpcion('CATALOGO_ROTO', errorProveedor, '', 1)
  const hogar = [carpeta('configuración', configuracion), carpeta('estado', estado), perfil(), preferencias()]
  const { doctorEmulador } = await import('./emulador')
  const [nube, reloj, emulador, ia] = await Promise.all([mirarPrograma(), mirarReloj(), doctorEmulador(), mirarIA()])
  return [nube, reloj, ...hogar, ...emulador ? [emulador] : [], ...ia ? [ia] : []]
}

export async function doctor() {
  const filas = [...await mirarEquipo(), ...await versiones()]
  console.log(`nubeiro · doctor · ${version}`)
  escribirFilas(filas.map(enPlano))
  if (filas.some(f => f.codigo)) process.exitCode = 1
}

export function enPlano({ clave, valor, origen, sabe, codigo, razon }: Mirada) {
  if (codigo) return { clave, suelta: `[ERR] :: ${codigo} :: comprobación: ${clave} · reason: ${razon}` }
  return { marca: sabe ? '[ok]' : '[--]', clave, valor, origen }
}

// Si hay una versión más nueva y cómo ponerla; que la haya no es un fallo. Sin
// instalación del instalador no hay nada que decir.
export async function versiones(): Promise<Mirada[]> {
  const { texto, canal, hay, sabe } = await mirarNovedad({ apuntar: false })
  return texto ? [{ clave: 'actualizaciones', valor: texto + (hay ? ' · ponla con: nubeiro actualizar' : ''), origen: `canal ${canal}`, sabe: !!sabe && !hay }] : []
}

// -----------------------------------------------------------------------------
// EL EQUIPO
// -----------------------------------------------------------------------------

// «2.9» < «2.15»; lo que falta cuenta como cero.
function anterior(a: string, b: string) {
  const [x, y] = [a, b].map(v => v.split('.').map(n => /^\d+$/.test(n) ? Number(n) : 0))
  for (let i = 0; i < Math.max(x.length, y.length); i++) if ((x[i] ?? 0) !== (y[i] ?? 0)) return (x[i] ?? 0) < (y[i] ?? 0)
  return false
}

export async function mirarPrograma(): Promise<Mirada> {
  const { orden, patron, minima } = ordenVersion, fila = { clave: programa, origen: orden }, nada = { ...fila, valor: 'versión desconocida', sabe: false }
  let dice = ''
  try {
    const r = await lanzar({ args: partir(orden) })
    dice = r.salida + r.error
  } catch (e) {
    if (!(e instanceof ProgramaAusente)) return nada
    return { ...fila, valor: 'no instalado', sabe: false, codigo: 'PROGRAMA_NO_ENCONTRADO', razon: `${programa} no está instalado o no está en PATH; instálalo con: nubeiro instalar ${programa}` }
  }
  const suya = casar(patron, dice)?.[1]?.replace(/\.$/, '')
  if (!suya) return nada
  if (!minima) return { ...fila, valor: suya, sabe: true }
  return { ...fila, valor: `${suya} · mínima ${minima}`, sabe: true, ...anterior(suya, minima) && { codigo: 'VERSION_ANTIGUA', razon: `${suya} es anterior a ${minima}` } }
}

async function mirarReloj(): Promise<Mirada> {
  const ahora = new Date(), hora = [ahora.getHours(), ahora.getMinutes()].map(n => String(n).padStart(2, '0')).join(':'), fila = { clave: 'reloj', origen: 'timedatectl' }
  const r = await lanzar({ args: ['timedatectl', 'show', '--property=NTPSynchronized', '--value'] }).catch(() => undefined)
  if (!r || r.codigo) return { ...fila, valor: `desconocido · ${hora}`, sabe: false }
  if (r.salida.trim() === 'yes') return { ...fila, valor: `sincronizado · ${hora}`, sabe: true }
  return { ...fila, valor: `sin sincronizar · ${hora}`, sabe: true, codigo: 'RELOJ_SIN_SINCRONIZAR', razon: 'con la hora desfasada la nube rechaza las peticiones; activa ntp con timedatectl set-ntp true' }
}

function carpeta(clave: string, ruta: string): Mirada {
  const valor = conTilde(ruta), fila = { clave, valor, origen: 'hogar', sabe: true }, mal = (razon: string) => ({ ...fila, codigo: 'CARPETA_NO_VALE', razon })
  try { if (!statSync(ruta).isDirectory()) return mal(`${valor} existe y no es una carpeta`) }
  catch (e) { return (e as NodeJS.ErrnoException).code === 'ENOENT' ? { ...fila, valor: `${valor} · se crea al usarla` } : mal(razonFichero(e, ruta)) }
  // La única forma de saber si deja escribir es probar.
  const prueba = join(ruta, `.doctor-${crypto.randomUUID()}`)
  try { writeFileSync(prueba, '', { flag: 'wx' }); rmSync(prueba) } catch { return mal(`${valor} no deja escribir`) }
  return fila
}

const rota = (e: unknown) => (e as Error).message.replaceAll(configuracion, conTilde(configuracion))

function perfil(): Mirada {
  const fila = { clave: 'perfil', origen: 'perfil', sabe: true }, ruta = join(configuracion, 'perfil.yaml')
  if (!existsSync(ruta)) return { ...fila, origen: 'hogar', valor: `${conTilde(ruta)} · se crea al usarlo` }
  try {
    const { alumno, region } = leer<Perfil>('perfil')
    return { ...fila, valor: `alumno ${alumno}${region ? ` · región ${region}` : ''}` }
  } catch (e) { return { ...fila, valor: '', codigo: 'PERFIL_ROTO', razon: rota(e) } }
}

function preferencias(): Mirada {
  const fila = { clave: 'preferencias', origen: 'hogar', sabe: true }
  try { return { ...fila, valor: `ver órdenes ${leer<Preferencias>('preferencias').ver_ordenes}` } }
  catch (e) { return { ...fila, valor: '', codigo: 'PREFERENCIAS_ROTAS', razon: rota(e) } }
}

async function mirarIA(): Promise<Mirada | undefined> {
  let prefs: Preferencias
  try { prefs = leer<Preferencias>('preferencias') } catch { return }          // lo dice ya su fila
  const { ia = {}, agente = '' } = prefs, fila = { clave: 'ia', valor: '', sabe: false }
  try {
    const motores = leerMotores(), m = motores.get(ia.motor ?? '')
    if (agente.trim()) return { ...fila, valor: `agente escrito a mano: ${agente.trim()}`, origen: 'preferencias', sabe: true }
    if (!ia.motor) return { ...fila, valor: 'ningún motor elegido · entra con: nubeiro ia entrar <motor>' }
    if (!m) return { ...fila, valor: `${ia.motor} · no hay ningún motor con ese nombre; están ${[...motores.keys()].join(', ')}` }
    // Solo sale el elegido: no hace falta decir que está en uso.
    const { texto, listo } = decirEstado(m, await mirar(m), ia)
    return { ...fila, valor: `${m.nombre} · ${texto.replace(/^en uso · /, '')}`, sabe: listo }
  } catch (e) { return { ...fila, codigo: e instanceof ErrorOpcion ? e.codigo : 'IA_ROTA', razon: (e as Error).message } }
}
