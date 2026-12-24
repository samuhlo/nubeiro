// =============================================================================
// [CORE] MOTORES DE IA
// Un motor de ia es un programa que ya sabe entrar con una suscripción. Qué orden
// entra, cuál mira la sesión, cuál lista los modelos y cuál pregunta lo dice
// ia.yaml: nubeiro solo las lanza y lee lo que contestan (ADR 0007).
// =============================================================================

import { existsSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import serie from '../catalogo/ia.yaml' with { type: 'text' }
import type { Cambio } from './configuracion'
import { clavesDe, decodificar, leerTexto } from './decodificar'
import { ErrorOpcion } from './error-opcion'
import { formatos } from './formato'
import { conTilde, configuracion } from './hogar'
import { consultar } from './jmespath'
import { hayPrograma, lanzar } from './lanzar'
import { comoTexto, expresion, partir } from './orden'

export interface Eleccion { modelo?: string; esfuerzo?: string }
export interface Elegido extends Eleccion { motor?: string }
export interface Motor {
  nombre: string
  propio: boolean
  titulo?: string
  programa: string
  por?: string                  // el programa cuya sesión usa; sin él, es uno suelto
  pregunta: string
  modelos?: { lista?: string[]; orden?: string; solo?: string; columna?: number }
  esfuerzos?: string[]
  con_modelo?: string
  con_esfuerzo?: string
  de_serie?: Eleccion
  como_entrar?: string
  entrar?: string
  salir?: string
  sesion?: { orden?: string; contiene?: string; vale?: string; dice?: string }
}

function falla(codigo: string, razon: string, detalle = '', salida = 1): never { throw new ErrorOpcion(codigo, razon, detalle, salida) }

// Los de serie y, encima, los propios: uno con el mismo nombre gana entero.
export function leerMotores() {
  const ruta = join(configuracion, 'ia.yaml'), motores = new Map<string, Motor>()
  try {
    for (const [i, texto] of [String(serie), ...existsSync(ruta) ? [leerTexto(ruta)] : []].entries()) {
      const datos: Record<string, Motor> = decodificar(texto, formatos.ia).motores ?? {}
      for (const nombre of clavesDe(datos)) {
        const m = { ...datos[nombre], nombre, propio: i > 0 }
        try { revisar(m) } catch (e) { throw new Error(`motor «${nombre}»: ${(e as Error).message}`) }
        motores.set(nombre, m)
      }
    }
    return motores
  } catch (e) { return falla('IA_ROTA', (e as Error).message, `archivo: ${conTilde(ruta)}`) }
}

function revisar(m: Motor) {
  if (!m.programa || !m.pregunta) throw new Error('faltan «programa» y «pregunta», que es lo mínimo')
  const esfuerzo = m.de_serie?.esfuerzo
  if (esfuerzo && m.esfuerzos?.length && !m.esfuerzos.includes(esfuerzo)) throw new Error(`de_serie.esfuerzo «${esfuerzo}» no está entre sus esfuerzos (${m.esfuerzos.join(', ')})`)
  const ordenes = [m.entrar, m.salir, m.sesion?.orden, m.modelos?.orden, m.pregunta, m.con_modelo, m.con_esfuerzo].filter(o => !!o) as string[]
  for (const linea of ordenes) {
    try { partir(linea) } catch (e) { throw new Error(`«${linea}» no se entiende como una orden: ${(e as Error).message}`) }
  }
  for (const [clave, patron] of Object.entries({ 'modelos.solo': m.modelos?.solo, 'sesion.contiene': m.sesion?.contiene })) {
    if (patron) try { expresion(patron) } catch { throw new Error(`${clave} «${patron}» no es una expresión regular`) }
  }
  // GUARD -> El nombre es una carpeta de la configuración: no puede salir de ella.
  if (/\/|^\.\.?$/.test(m.nombre) && ordenes.some(o => o.includes('{carpeta}'))) throw new Error('ese nombre no vale para su carpeta')
}

// Los que van por el mismo programa, juntos; al final, los sueltos.
export function gruposDe(motores: Iterable<Motor>) {
  const todos = [...motores], por = [...new Set(todos.map(m => m.por || ''))].filter(Boolean)
  return [...por, ''].map(por => ({ por, motores: todos.filter(m => (m.por || '') === por) })).filter(g => g.motores.length)
}
export const rotulo = (por: string) => por ? `por ${por} · con su sesión, sin entrar en ningún sitio más` : 'sueltos · cada programa con su propia sesión'

export const motorDesconocido = (motores: Map<string, Motor>, nombre: string) =>
  falla('MOTOR_DESCONOCIDO', `no hay ningún motor con ese nombre; están ${[...motores.keys()].join(', ')}`, `motor: ${nombre}`, 2)

export function motorElegido({ motor = '' }: Elegido = {}) {
  const motores = leerMotores()
  if (!motor) return falla('SIN_AGENTE', 'no hay ninguna ia elegida' + comoEmpezar(motores))
  return motores.get(motor) ?? motorDesconocido(motores, motor)
}

// Por dónde empezar sin ia elegida: el primero que tiene su programa instalado.
function comoEmpezar(motores: Map<string, Motor>) {
  const primero = [...motores.values()].find(m => hayPrograma(m.programa))
  if (primero) return `; elige una con «nubeiro ia entrar ${primero.nombre}», o mira las que hay con «nubeiro ia»`
  return ` ni programa con el que entrar (${[...new Set([...motores.values()].map(m => m.programa))].join(', ')}); mira «nubeiro ia»`
}

export function comoSeEntra(m: Motor) {
  return m.entrar ? `entra con: nubeiro ia entrar ${m.nombre}` : m.como_entrar || 'su programa no dice cómo se entra'
}

// -----------------------------------------------------------------------------
// LANZAR SUS ÓRDENES
// -----------------------------------------------------------------------------

// De cada cosa, lo primero que esté dicho; si nadie lo dice, lo de serie del motor.
export function conQue(m: Motor, ...elegidas: Eleccion[]): Eleccion {
  const todas = [...elegidas, m.de_serie ?? {}]
  return { modelo: todas.find(e => e.modelo)?.modelo, esfuerzo: todas.find(e => e.esfuerzo)?.esfuerzo }
}

// MOTIVO -> Se sustituye después de partir: una carpeta con espacios es un argumento.
function argsDe(m: Motor, plantilla = '', { modelo = '', esfuerzo = '' }: Eleccion = {}) {
  if (!plantilla) return []
  const datos: Record<string, string> = { carpeta: join(configuracion, 'ia', m.nombre), modelo, esfuerzo }
  if (plantilla.includes('{carpeta}')) try { mkdirSync(datos.carpeta, { recursive: true, mode: 0o700 }) } catch { /* lo dirá el programa */ }
  return partir(plantilla).map(a => a.replace(/\{(carpeta|modelo|esfuerzo)\}/g, (_, k) => datos[k]))
}

export function ordenDePreguntar(m: Motor, e: Eleccion) {
  return [...argsDe(m, m.pregunta, e), ...e.modelo ? argsDe(m, m.con_modelo, e) : [], ...e.esfuerzo ? argsDe(m, m.con_esfuerzo, e) : []]
}

export interface Mirado { instalado: boolean; sesion: boolean; dice?: string }

export async function mirar(m: Motor): Promise<Mirado> {
  const { orden, vale, contiene, dice } = m.sesion ?? {}, instalado = hayPrograma(m.programa)
  // Si no dice cómo mirarla, se da por buena: si no lo es, lo dirá al preguntar.
  if (!instalado || !orden) return { instalado, sesion: instalado }
  try {
    const r = await lanzar({ args: argsDe(m, orden) })
    if (!vale) return { instalado, sesion: !r.codigo && (!contiene || expresion(contiene).test(r.salida)) }
    const datos = JSON.parse(r.salida), sesion = consultar(datos, vale) === true
    return { instalado, sesion, dice: sesion && dice ? comoTexto(consultar(datos, dice)) || undefined : undefined }
  } catch { return { instalado, sesion: false } }
}

// Sus modelos. «fija» es la lista escrita en ia.yaml, que admite además un nombre
// entero; sin «modelos», el motor no dice cuáles son.
export async function modelosDe(m: Motor): Promise<{ modelos?: string[]; fija: boolean }> {
  const { lista, orden, solo = '', columna = 1 } = m.modelos ?? {}, detalle = `motor: ${m.nombre}`
  if (lista?.length) return { modelos: lista, fija: true }
  if (!hayPrograma(m.programa)) falla('FALTA_PROGRAMA', 'no está instalado', `${detalle} · programa: ${m.programa}`)
  if (!orden) return { fija: false }
  let razon: string
  try {
    const r = await lanzar({ args: argsDe(m, orden) }), casa = expresion(solo)
    if (!r.codigo) return { fija: false, modelos: [...new Set(r.salida.split('\n').filter(l => casa.test(l)).flatMap(l => l.trim().split(/\s+/)[Math.max(1, columna) - 1] || []))] }
    razon = `${m.programa} terminó con salida ${r.codigo}: ${r.error.trim()}`
  } catch (e) { razon = (e as Error).message }
  if (!(await mirar(m)).sesion) falla('SIN_SESION', `sin sesión no se pueden ver sus modelos; ${comoSeEntra(m)}`, detalle)
  return falla('AGENTE_FALLA', razon, detalle)
}

// El nombre entero de un modelo: el escrito, o el único que lleva ese trozo.
export async function resolverModelo(m: Motor, escrito: string): Promise<{ modelo: string; aviso?: string }> {
  const { modelos, fija } = await modelosDe(m), detalle = `motor: ${m.nombre} · modelo: ${escrito}`
  if (!modelos || modelos.includes(escrito)) return { modelo: escrito }
  if (fija) return { modelo: escrito, aviso: `no está entre los de ${m.nombre} (${modelos.join(', ')}): se usará tal cual` }
  const asi = modelos.filter(v => v.toLowerCase().includes(escrito.toLowerCase()))
  if (!asi.length) falla('MODELO_DESCONOCIDO', `${m.nombre} no tiene ninguno así; mira «nubeiro ia modelo»`, detalle, 2)
  if (asi.length > 1) falla('MODELO_AMBIGUO', `hay varios así: ${asi.join(', ')}`, detalle, 2)
  return { modelo: asi[0] }
}

export function exigirEsfuerzo(m: Motor, esfuerzo: string) {
  const mal = (razon: string) => falla('ESFUERZO_NO_VALE', `${m.nombre} ${razon}`, `motor: ${m.nombre} · esfuerzo: ${esfuerzo}`, 2)
  if (!m.con_esfuerzo) mal('no tiene esfuerzo que elegir')
  if (m.esfuerzos?.length && !m.esfuerzos.includes(esfuerzo)) mal(`admite ${m.esfuerzos.join(', ')}`)
}

// -----------------------------------------------------------------------------
// ELEGIR, ENTRAR Y SALIR
// -----------------------------------------------------------------------------

// Lo que cambia en las preferencias al elegir un motor, un modelo o un esfuerzo.
export async function elegir(clave: string, dato: string, antes: Elegido = {}) {
  let valor = dato
  if (dato && clave === 'motor') { const ms = leerMotores(); if (!ms.has(dato)) motorDesconocido(ms, dato) }
  if (dato && clave === 'modelo') valor = (await resolverModelo(motorElegido(antes), dato)).modelo
  if (dato && clave === 'esfuerzo') exigirEsfuerzo(motorElegido(antes), dato)
  const cambios: Cambio[] = [{ ruta: ['ia', clave], dato: valor }]
  // MOTIVO -> El modelo es de su motor: al cambiar de motor se quita, y el esfuerzo se
  // queda solo si el nuevo lo admite.
  if (clave !== 'motor' || dato === (antes.motor ?? '')) return cambios
  cambios.push({ ruta: ['ia', 'modelo'] })
  if (antes.esfuerzo) try { exigirEsfuerzo(motorElegido({ motor: dato }), antes.esfuerzo) } catch { cambios.push({ ruta: ['ia', 'esfuerzo'] }) }
  return cambios
}

// Su inicio de sesión, con la carpeta donde la guarda ya creada.
export function ordenDeEntrar(m: Motor) {
  const args = argsDe(m, m.entrar), carpeta = join(configuracion, 'ia', m.nombre)
  // GUARD -> Sin esa carpeta, entrar acabaría bien y no dejaría nada.
  if (m.entrar?.includes('{carpeta}') && !existsSync(carpeta)) falla('HOGAR_ROTO', `no se puede crear ${conTilde(carpeta)}`)
  return args
}

export async function salir(m: Motor) {
  const detalle = `motor: ${m.nombre}`
  if (!m.salir) falla('AGENTE_FALLA', `su sesión no se cierra desde nubeiro: es la de ${m.programa}`, detalle)
  if (!hayPrograma(m.programa)) falla('FALTA_PROGRAMA', 'no está instalado', `${detalle} · programa: ${m.programa}`)
  let r: Awaited<ReturnType<typeof lanzar>>
  try { r = await lanzar({ args: argsDe(m, m.salir) }) } catch (e) { return falla('AGENTE_FALLA', (e as Error).message, detalle) }
  if (r.codigo) falla('AGENTE_FALLA', `${m.programa} terminó con salida ${r.codigo}: ${r.error.trim()}`, detalle)
}

// Cómo está un motor en una frase, y si se le puede preguntar. En la pantalla se entra
// con una tecla y se dice aparte cuál está en uso.
export function decirEstado(m: Motor, e: Mirado, elegido: Elegido = {}, agente = '', enPantalla = false) {
  const enUso = elegido.motor === m.nombre && !enPantalla, partes = enUso ? [agente.trim() ? 'elegido' : 'en uso'] : []
  if (!e.instalado) return { listo: false, texto: [...partes, `falta el programa ${m.programa}`].join(' · ') }
  if (!e.sesion) return { listo: false, texto: [...partes, 'sin sesión', ...enPantalla && m.entrar ? [] : [comoSeEntra(m)]].join(' · ') }
  partes.push(m.sesion?.orden ? 'sesión abierta' : 'lista para preguntar', ...e.dice ? [e.dice] : [])
  if (!enUso) return { listo: true, texto: partes.join(' · ') }
  const { modelo, esfuerzo } = conQue(m, elegido), nota = (suyo?: string) => suyo ? '' : ' (de serie)'
  if (!elegido.modelo && !elegido.esfuerzo) partes.push(...modelo || esfuerzo ? ['de serie: ' + [modelo, esfuerzo].filter(Boolean).join(' · ')] : [])
  else partes.push(...modelo ? [`modelo ${modelo}${nota(elegido.modelo)}`] : [], ...esfuerzo ? [`esfuerzo ${esfuerzo}${nota(elegido.esfuerzo)}`] : [])
  return { listo: true, texto: partes.join(' · ') }
}
