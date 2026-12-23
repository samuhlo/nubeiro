// =============================================================================
// [CORE] ÓRDENES DE LA NUBE
// Parte y enseña órdenes, les pone el entorno del proveedor y lee lo que
// contestan: datos con JMESPath y errores en castellano. Lo propio de cada
// nube sale de su proveedor.yaml.
// =============================================================================

import { consultar } from './jmespath'
import { entornoNube, erroresNube, programa } from './catalogo'
import { lanzar as lanzarPrograma } from './lanzar'
import { escribirJSON } from './plano'

type Peticion = Parameters<typeof lanzarPrograma>[0]
type Respuesta = Awaited<ReturnType<typeof lanzarPrograma>>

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
  if (comilla) throw new Error('comilla sin cerrar')
  if (abierto) args.push(texto)
  if (!args.length) throw new Error('orden vacía')
  return args
}

// Cambia las marcas después de partir: un valor con espacios es un argumento.
export function completar(linea: string, valores: Record<string, string>) {
  return partir(linea).map(arg => arg.replace(/\{([^{}]+)\}/g, (marca, clave) => Object.hasOwn(valores, clave) ? valores[clave] : marca))
}

export function mostrar(args: string[]) {
  return args.map(a => /^[A-Za-z0-9_@%+=:,./-]+$/.test(a) ? a : "'" + a.replaceAll("'", "'\\''") + "'").join(' ')
}

// Un argumento para pegarlo en la terminal.
export const copiable = (arg: string) => /[ \t'"$`\\*?[\]{}()<>|&;]/.test(arg) ? mostrar([arg]) : arg

export function entornoDe(args: string[], entorno?: Record<string, string>) {
  return args[0] === programa ? { ...entorno, ...entornoNube } : entorno
}

export function lanzar(peticion: Peticion, señal?: AbortSignal) {
  return lanzarPrograma({ ...peticion, entorno: entornoDe(peticion.args, peticion.entorno) }, señal)
}

// Los patrones del catálogo están escritos como los lee Go.
export function expresion(patron: string) {
  const marcas = patron.match(/^\(\?([ims]+)\)/)
  return new RegExp(patron.slice(marcas?.[0].length ?? 0).replaceAll('(?P<', '(?<'), marcas?.[1])
}

export function casar(patron: string, texto: string) {
  if (!patron) return
  try { return expresion(patron).exec(texto)?.map(grupo => grupo ?? '') }
  catch { return }
}

export function leerJSON(salida: string): unknown {
  const texto = salida.trim()
  if (!/^[{[]/.test(texto)) return null
  try { return JSON.parse(texto) }
  catch { return null }
}

export function extraer(datos: unknown, consulta: string) {
  try { return comoTexto(consultar(datos, consulta)) }
  catch { return '' }
}

// Un valor extraído, como se pondría en una orden.
export function comoTexto(valor: unknown) {
  if (valor == null) return ''
  if (typeof valor === 'object') return escribirJSON(valor)
  return Number.isInteger(valor) ? BigInt(valor as number).toString() : String(valor)
}

export function leerFallo({ codigo: salida, error }: Pick<Respuesta, 'codigo' | 'error'>, secretos: string[] = []) {
  const { forma = '', textos, claros, caducada, sin_conectar } = erroresNube
  const texto = ocultar(error, secretos)
  const partes = casar(forma, texto)
  let codigo = partes?.[1] ?? '', mensaje = partes?.[3]?.trim() ?? ''
  // BLINDAJE -> Un mensaje que acaba en dos puntos sigue en las líneas de abajo.
  if (partes && mensaje.endsWith(':')) mensaje = (mensaje + texto.slice(texto.indexOf(partes[0]) + partes[0].length)).trim().split(/\s+/).join(' ')
  codigo ||= textos?.find(t => t.contiene && texto.includes(t.contiene))?.codigo ?? ''
  mensaje ||= texto.split('\n').map(l => l.trim()).find(Boolean) ?? `salida ${salida} sin mensaje`
  return {
    codigo, mensaje, claro: codigo && Object.hasOwn(claros ?? {}, codigo) ? claros![codigo] : mensaje,
    caducada: !!caducada?.includes(codigo), sinConectar: !!sin_conectar?.includes(codigo),
  }
}

export function ocultar(texto: string, secretos: string[]) {
  return secretos.filter(Boolean).reduce((t, secreto) => t.replaceAll(secreto, '<oculto>'), texto)
}

const unidades: Record<string, number> = { ns: 1e-6, us: 1e-3, 'µs': 1e-3, 'μs': 1e-3, ms: 1, s: 1000, m: 60_000, h: 3_600_000 }

export function leerDuracion(texto = '') {
  let ms = 0
  for (const [, n, unidad] of texto.matchAll(/([\d.]+)(ns|us|µs|μs|ms|s|m|h)/g)) ms += Number(n) * unidades[unidad]
  return ms
}

export function duracion(ms: number) {
  const minutos = Math.floor(ms / 60_000), h = Math.floor(minutos / 60), m = minutos % 60
  return [h ? `${h} h` : '', m || !h ? `${m} min` : ''].filter(Boolean).join(' ')
}

// Como escribe Go un decimal: con exponente desde el millón.
export function decimal(n: number) {
  const tamaño = Math.abs(n)
  if (!tamaño || (tamaño >= 1e-4 && tamaño < 1e6)) return String(n)
  return n.toExponential().replace(/e([-+])(\d)$/, 'e$10$2')
}
