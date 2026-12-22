import { existsSync, mkdirSync, readFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { parse } from 'yaml'
import { search } from '@jmespath-community/jmespath'
import serie from '../catalogo/ia.yaml' with { type: 'text' }
import { configuracion } from './hogar'
import { lanzar } from './lanzar'
import { ErrorOpcion } from './error-opcion'
import type { Cambio } from './configuracion'

interface Motor {
  programa: string
  pregunta: string
  modelos?: { lista?: string[]; orden?: string; solo?: string; columna?: number }
  esfuerzos?: string[]
  con_esfuerzo?: string
  de_serie?: { esfuerzo?: string }
  como_entrar?: string
  entrar?: string
  sesion?: { orden?: string; contiene?: string; vale?: string }
}

function fallo(codigo: string, razon: string, detalle: string, salida = 2): never {
  throw new ErrorOpcion(codigo, razon, detalle, salida)
}

export function partir(linea: string) {
  const args: string[] = []
  let texto = '', comilla = '', abierto = false
  for (let i = 0; i < linea.length; i++) {
    const c = linea[i]
    if (!comilla && /\s/.test(c)) {
      if (abierto) args.push(texto)
      abierto = false
      texto = ''
      continue
    }
    if (comilla === c) comilla = ''
    else if (!comilla && (c === '"' || c === "'")) comilla = c
    else if (c === '\\' && i + 1 < linea.length && (!comilla || (comilla === '"' && /["\\]/.test(linea[i + 1])))) {
      if (linea[++i] === '\n') continue
      texto += linea[i]
    } else texto += c
    abierto = true
  }
  if (comilla) throw new Error(`«${linea}» no se entiende como una orden: comilla sin cerrar`)
  if (abierto) args.push(texto)
  if (!args.length) throw new Error(`«${linea}» no se entiende como una orden: orden vacía`)
  return args
}

function expresion(patron: string) {
  const marcas = patron.match(/^\(\?([ims]+)\)/)
  return new RegExp(patron.slice(marcas?.[0].length ?? 0), marcas?.[1])
}

function cargar() {
  const ruta = join(configuracion, 'ia.yaml')
  const motores = new Map<string, Motor>()
  try {
    const fuentes = [String(serie)]
    if (existsSync(ruta)) fuentes.push(readFileSync(ruta, 'utf8'))
    for (const texto of fuentes) {
      const datos: Record<string, Motor> = parse(texto, { maxAliasCount: 50 })?.motores ?? {}
      for (const [nombre, m] of Object.entries(datos)) {
        if (!m?.programa || !m.pregunta) throw new Error(`motor «${nombre}»: faltan «programa» y «pregunta», que es lo mínimo`)
        const esfuerzo = m.de_serie?.esfuerzo
        if (esfuerzo && m.esfuerzos?.length && !m.esfuerzos.includes(esfuerzo)) throw new Error(`motor «${nombre}»: de_serie.esfuerzo «${esfuerzo}» no está entre sus esfuerzos (${m.esfuerzos.join(', ')})`)
        for (const linea of [m.pregunta, m.modelos?.orden, m.sesion?.orden, m.entrar]) {
          if (!linea) continue
          try { partir(linea) } catch (e) { throw new Error(`motor «${nombre}»: ${(e as Error).message}`) }
        }
        for (const [clave, patron] of Object.entries({ 'modelos.solo': m.modelos?.solo, 'sesion.contiene': m.sesion?.contiene })) {
          if (!patron) continue
          try { expresion(patron) } catch { throw new Error(`motor «${nombre}»: ${clave} «${patron}» no es una expresión regular`) }
        }
        motores.set(nombre, m)
      }
    }
    return motores
  } catch (e) {
    fallo('IA_ROTA', (e as Error).message, `archivo: ${ruta.replace(homedir() + '/', '~/')}`, 1)
  }
}

function admite(m: Motor, esfuerzo: string) {
  return m.con_esfuerzo && (!m.esfuerzos?.length || m.esfuerzos.includes(esfuerzo))
}

function consultar(nombre: string, orden: string) {
  const carpeta = join(configuracion, 'ia', nombre)
  if (orden.includes('{carpeta}')) {
    if (nombre.includes('/') || nombre === '..' || nombre === '.') throw new Error('nombre de motor no válido')
    mkdirSync(carpeta, { recursive: true, mode: 0o700 })
  }
  return lanzar({ args: partir(orden).map(a => a.replaceAll('{carpeta}', () => carpeta)) })
}

async function haySesion(nombre: string, sesion: Motor['sesion']) {
  if (!sesion?.orden) return true
  try {
    const r = await consultar(nombre, sesion.orden)
    if (sesion.vale) return search(JSON.parse(r.salida), sesion.vale) === true
    return !r.codigo && (!sesion.contiene || expresion(sesion.contiene).test(r.salida))
  } catch { return false }
}

async function resolver(nombre: string, m: Motor, dato: string) {
  if (m.modelos?.lista?.length) return dato
  if (!Bun.which(m.programa)) return fallo('FALTA_PROGRAMA', 'no está instalado', `motor: ${nombre} · programa: ${m.programa}`, 1)
  if (!m.modelos?.orden) return dato
  const r = await consultar(nombre, m.modelos.orden)
  if (r.codigo) {
    if (!await haySesion(nombre, m.sesion)) {
      const entrada = m.entrar ? `entra con: nubeiro ia entrar ${nombre}` : m.como_entrar || 'su programa no dice cómo se entra'
      return fallo('SIN_SESION', `sin sesión no se pueden ver sus modelos; ${entrada}`, `motor: ${nombre}`, 1)
    }
    return fallo('AGENTE_FALLA', `${m.programa} terminó con salida ${r.codigo}: ${r.error.trim()}`, `motor: ${nombre}`, 1)
  }
  const solo = expresion(m.modelos.solo ?? '')
  const indice = Math.max(1, m.modelos.columna ?? 1) - 1
  const modelos = new Set<string>()
  for (const linea of r.salida.split('\n')) {
    const modelo = linea.trim().split(/\s+/)[indice]
    if (modelo && solo.test(linea)) modelos.add(modelo)
  }
  if (modelos.has(dato)) return dato
  const afines = [...modelos].filter(v => v.toLowerCase().includes(dato.toLowerCase()))
  const detalle = `motor: ${nombre} · modelo: ${dato}`
  if (!afines.length) return fallo('MODELO_DESCONOCIDO', `${nombre} no tiene ninguno así; mira «nubeiro ia modelo»`, detalle)
  if (afines.length > 1) return fallo('MODELO_AMBIGUO', `hay varios así: ${afines.join(', ')}`, detalle)
  return afines[0]
}

export async function elegir(clave: string, dato: string, antes: Record<string, string> = {}) {
  const motores = cargar()
  if (!motores) return
  const nombre = clave === 'motor' ? dato : antes.motor
  const motor = motores.get(nombre)
  if (dato && !nombre) {
    const primero = [...motores].find(([, m]) => Bun.which(m.programa))
    const programas = new Set([...motores.values()].map(m => m.programa))
    const ayuda = primero ? `; elige una con «nubeiro ia entrar ${primero[0]}», o mira las que hay con «nubeiro ia»` : ` ni programa con el que entrar (${[...programas].join(', ')}); mira «nubeiro ia»`
    return fallo('SIN_AGENTE', 'no hay ninguna ia elegida' + ayuda, '', 1)
  }
  if (dato && !motor) return fallo('MOTOR_DESCONOCIDO', `no hay ningún motor con ese nombre; están ${[...motores.keys()].join(', ')}`, `motor: ${nombre}`)
  if (dato && motor && clave === 'esfuerzo' && !admite(motor, dato)) {
    const razon = motor.con_esfuerzo ? `admite ${motor.esfuerzos?.join(', ')}` : 'no tiene esfuerzo que elegir'
    return fallo('ESFUERZO_NO_VALE', `${nombre} ${razon}`, `motor: ${nombre} · esfuerzo: ${dato}`)
  }
  const valor = dato && motor && clave === 'modelo' ? await resolver(nombre, motor, dato) : dato
  if (typeof valor !== 'string') return
  const cambios: Cambio[] = [{ ruta: ['ia', clave], dato: valor }]
  if (clave === 'motor' && nombre !== (antes.motor ?? '')) {
    cambios.push({ ruta: ['ia', 'modelo'] })
    if (antes.esfuerzo && (!motor || !admite(motor, antes.esfuerzo))) cambios.push({ ruta: ['ia', 'esfuerzo'] })
  }
  return cambios
}
