// =============================================================================
// [DATA] LEER YAML
// Lee un archivo contra su formato: una clave que el formato no conoce o un dato
// de otro tipo son un error con su línea. Los textos se guardan como están
// escritos: «010» no se convierte en 8.
// =============================================================================

import { analizar, errorYaml, resolver, type Nodo } from './yaml'

// «go» es el nombre del tipo en los mensajes, el mismo en las dos versiones.
export interface Tipo {
  go: string
  clase: 'texto' | 'entero' | 'decimal' | 'duracion' | 'libre' | 'lista' | 'mapa' | 'forma' | 'propio'
  de?: Tipo
  campos?: Record<string, Tipo>
  leer?: (n: Nodo) => unknown
  siempre?: boolean
}

const lineas = new WeakMap<object, number>()
const lineasDeTextos = new WeakMap<object, Record<string, number>>()

// La línea donde empieza lo que hay en un camino de lo leído, o 0.
export function lineaDe(dato: any, ...camino: (string | number)[]) {
  const ultimo = camino.pop()
  const padre = camino.reduce((d, k) => d?.[k], dato)
  const valor = ultimo === undefined ? padre : padre?.[ultimo]
  return (valor && typeof valor === 'object' ? lineas.get(valor) : lineasDeTextos.get(padre ?? {})?.[ultimo!]) ?? 0
}

// -----------------------------------------------------------------------------
// TIPOS
// -----------------------------------------------------------------------------

export const texto: Tipo = { go: 'string', clase: 'texto' }
export const entero: Tipo = { go: 'int', clase: 'entero' }
export const decimal: Tipo = { go: 'float64', clase: 'decimal' }
export const duracion: Tipo = { go: 'time.Duration', clase: 'duracion' }
const libre: Tipo = { go: 'interface {}', clase: 'libre' }
export const lista = (de: Tipo): Tipo => ({ go: '[]' + de.go, clase: 'lista', de })
export const mapa = (de: Tipo): Tipo => ({ go: 'map[string]' + de.go, clase: 'mapa', de })
export const forma = (nombre: string, campos: Record<string, Tipo>): Tipo => ({ go: 'archivo.' + nombre, clase: 'forma', campos })
const propio = (nombre: string, leer: (n: Nodo) => unknown): Tipo => ({ go: 'archivo.' + nombre, clase: 'propio', leer })

// Los campos de un texto como «titulo orden region».
export const textos = (nombres: string) => Object.fromEntries(nombres.split(' ').map(k => [k, texto]))

// Un campo que está aunque el archivo no lo diga: un texto o una lista sin nada.
export const siempre = (tipo: Tipo): Tipo => ({ ...tipo, siempre: true })
export const textosSiempre = (nombres: string) => Object.fromEntries(nombres.split(' ').map(k => [k, siempre(texto)]))

function malo(n: Nodo, razon: string): never { throw new Error(`línea ${n.linea}: ${razon}`) }

function textosDe(n: Nodo, razon: string) {
  return n.hijos.map(h => h.clase === 'texto' ? h.valor : malo(h, razon))
}

export const siNo = propio('SiNo', n => {
  const valor = n.valor.trim().toLowerCase()
  if (['sí', 'si', 's', 'true', 'yes'].includes(valor)) return true
  if (['no', 'n', 'false'].includes(valor)) return false
  malo(n, `«${n.valor}» no es sí ni no`)
})

// Un texto o una lista de textos.
export const dato = propio('Dato', n => {
  if (n.clase === 'texto') return n.valor
  if (n.clase === 'lista') return textosDe(n, 'en esta lista solo van textos')
  malo(n, 'aquí va un texto o una lista')
})

export const ordenes = propio('Lineas', n => {
  if (n.clase === 'texto') return n.valor
  if (n.clase === 'lista') return n.hijos.map(h => preguntas.get(h) ?? (h.clase === 'texto' ? h.valor : malo(h, 'aquí va una orden por línea')))
  malo(n, 'aquí va una orden o una lista de órdenes')
})

export const cuando = propio('Cuando', n => {
  const razon = '«cuando» es un sí/no o una lista de ellos'
  if (n.clase === 'texto') return n.valor.trim() ? n.valor : null
  if (n.clase !== 'lista') malo(n, razon)
  try { return decodificarNodo(n, lista(texto)) }
  catch { malo(n, razon) }
})

export function ordenado(de: Tipo): Tipo {
  return propio('Ordenado', n => {
    if (n.clase !== 'mapa') malo(n, 'aquí van pares «clave: valor»')
    const leido: Record<string, unknown> = {}
    for (let i = 0; i < n.hijos.length; i += 2) {
      const { valor: clave, linea } = n.hijos[i]
      const valor = decodificarNodo(n.hijos[i + 1], de) ?? vacio(de)
      if (Object.hasOwn(leido, clave)) throw new Error(`línea ${linea}: «${clave}» está dos veces`)
      leido[clave] = valor
    }
    return leido
  })
}

// Una forma que además recuerda la línea en la que empieza.
export function conLinea(nombre: string, campos: Record<string, Tipo>, antes?: (n: Nodo) => { nodo: Nodo; extra?: object }): Tipo {
  const interior = forma('alias', campos)
  return propio(nombre, n => {
    const { nodo, extra } = antes?.(n) ?? { nodo: n }
    const leido = Object.assign(decodificarNodo(nodo, interior) as object ?? vacio(interior), extra)
    lineas.set(leido, n.linea)
    return leido
  })
}

export function pares(n: Nodo) {
  return Array.from({ length: n.hijos.length / 2 }, (_, i) => [n.hijos[2 * i], n.hijos[2 * i + 1]] as const)
}

export const variante = propio('Variante', n => {
  if (n.clase !== 'mapa') malo(n, 'una variante son pares «valor: dato»')
  const resto = pares(n).filter(([k]) => k.valor !== 'describe'), describe = pares(n).findLast(([k]) => k.valor === 'describe')
  const leido = { ...describe && { describe: describe[1].valor }, ...ordenado(dato).leer!({ ...n, hijos: resto.flat() }) as object }
  lineas.set(leido, n.linea)
  return leido
})

const pregunta = forma('esperaPregunta', { ...textosSiempre('orden extrae hasta'), ...textos('falla_si dice'), cada: duracion, maximo: duracion, guarda: ordenado(texto) })
export const espera = propio('Espera', n => {
  if (n.clase === 'texto') return n.valor
  const leido = decodificarNodo(n, pregunta) as object ?? vacio(pregunta)
  lineas.set(leido, n.linea)
  return leido
})

// Las preguntas de «deshace» se leen antes que el resto del paso.
const preguntas = new WeakMap<Nodo, unknown>()
export function leerPreguntas(n: Nodo) {
  if (n.clase === 'mapa') for (const [k, v] of pares(n)) {
    if (k.valor !== 'deshace' || v.clase !== 'lista') continue
    for (const h of v.hijos) {
      if (h.clase !== 'mapa') continue
      const leida = espera.leer!(h) as { hasta?: string }
      if (!leida.hasta) malo(h, 'una pregunta de «deshace» dice «hasta» qué respuesta')
      preguntas.set(h, leida)
    }
  }
  return { nodo: n }
}

// «es» puede ser cualquier cosa, también «null».
export function apartarEs(n: Nodo) {
  const es = pares(n).filter(([k]) => k.valor === 'es')
  if (!es.length) return { nodo: n }
  const [leido] = es.map(([, v]) => decodificarNodo(v, libre) ?? null).slice(-1)
  return { nodo: { ...n, hijos: pares(n).filter(([k]) => k.valor !== 'es').flat() }, extra: { es: leido } }
}

export function recordarLinea(padre: object, clave: string, linea: number) {
  lineasDeTextos.set(padre, { ...lineasDeTextos.get(padre), [clave]: linea })
}

// -----------------------------------------------------------------------------
// LECTURA
// -----------------------------------------------------------------------------

export function decodificar(contenido: string, tipo: Tipo): any {
  const n = analizar(contenido)
  return (n && decodificarNodo(n, tipo)) ?? vacio(tipo)
}

function vacio(tipo: Tipo): unknown {
  if (tipo.clase === 'forma') return completar({}, tipo)
  return tipo.clase === 'texto' ? '' : tipo.clase === 'entero' || tipo.clase === 'decimal' ? 0
    : tipo.clase === 'mapa' || ['Valor', 'Variante', 'Ordenado'].some(k => tipo.go === 'archivo.' + k) ? {} : null
}

function completar(leido: Record<string, unknown>, { campos }: Tipo) {
  for (const [k, de] of Object.entries(campos ?? {})) if (de.siempre) leido[k] ??= de.clase === 'lista' ? [] : ''
  return leido
}

function decodificarNodo(n: Nodo, tipo: Tipo) {
  const desconocidas = revisar(n, tipo)
  if (desconocidas.length) throw new Error(desconocidas.join('; '))
  const errores: string[] = []
  const leido = leer(n, tipo, errores, new Set())
  if (errores.length) throw new Error(errores.map(traducir).join('; '))
  return leido
}

function revisar(n: Nodo, { clase, campos, de }: Tipo): string[] {
  if (n.alias) n = n.alias
  if (clase === 'lista' && n.clase === 'lista') return n.hijos.flatMap(h => revisar(h, de!))
  if (n.clase !== 'mapa') return []
  if (clase === 'mapa') return pares(n).flatMap(([, v]) => revisar(v, de!))
  if (clase !== 'forma') return []
  return pares(n).flatMap(([k, v]) => {
    if (Object.hasOwn(campos!, k.valor)) return revisar(v, campos![k.valor])
    const pista = /[ ()«»]/.test(k.valor) ? ': ¿una coma dentro de un texto sin comillas? ponlo entre comillas' : ''
    return [`línea ${k.linea}: clave desconocida «${k.valor}»${pista}`]
  })
}

function traducir(error: string) {
  const tipo = /^line (\d+): cannot unmarshal !!\w+ `(.*)` into .+$/.exec(error)
  if (tipo) return `línea ${tipo[1]}: «${tipo[2]}» no vale aquí`
  return error.replace(/^line (\d+): (.+)$/, 'línea $1: $2')
}

// undefined: no hay dato que guardar. null: el dato es «nada».
function leer(n: Nodo, tipo: Tipo, errores: string[], alias: Set<Nodo>): unknown {
  if (n.alias) {
    if (alias.has(n)) throw errorYaml(`anchor '${n.valor}' value contains itself`)
    alias.add(n)
    const leido = leer(n.alias, tipo, errores, alias)
    alias.delete(n)
    return leido
  }
  if (n.etiqueta === '!!null') return ['texto', 'entero', 'decimal', 'duracion', 'forma', 'propio'].includes(tipo.clase) ? undefined : null
  if (tipo.leer) return tipo.leer(n)
  const mal = () => {
    const bytes = Buffer.from(n.valor)
    const valor = n.clase === 'texto' ? ' `' + (bytes.length > 10 ? bytes.subarray(0, 7) + '...' : n.valor) + '`' : ''
    errores.push(`line ${n.linea}: cannot unmarshal ${n.etiqueta}${valor} into ${tipo.go}`)
    return undefined
  }
  if (n.clase === 'texto') return leerTexto(n, tipo, mal)
  const libre = tipo.clase === 'libre'
  if (n.clase === 'lista') {
    if (tipo.clase !== 'lista' && !libre) return mal()
    return n.hijos.map(h => leer(h, tipo.de ?? tipo, errores, alias)).filter(v => v !== undefined)
  }
  const hijos = pares(n), repetidas = errores.length
  hijos.forEach(([a], i) => {
    for (const [b] of hijos.slice(i + 1)) if (a.clase === b.clase && a.valor === b.valor) errores.push(`line ${b.linea}: mapping key ${JSON.stringify(b.valor)} already defined at line ${a.linea}`)
  })
  if (errores.length > repetidas) return undefined
  if (tipo.clase !== 'mapa' && tipo.clase !== 'forma' && !libre) return mal()
  const leido: Record<string, unknown> = {}
  let mezcla: Nodo | undefined
  for (const [k, v] of hijos) {
    if (k.etiqueta === '!!merge') { mezcla = v; continue }
    const clave = leer(k, texto, errores, alias) as string | undefined
    if (clave === undefined) continue
    const de = tipo.campos ? tipo.campos[clave] : tipo.de ?? tipo
    const valor = leer(v, de, errores, alias)
    if (!tipo.campos) {
      if (valor !== undefined || v.etiqueta === '!!null') leido[clave] = valor ?? vacio(de)
    } else if (valor != null) {
      leido[clave] = valor
      if (de === espera && typeof valor === 'string') recordarLinea(leido, clave, (v.alias ?? v).linea)
    }
  }
  if (mezcla) for (const m of mezcla.clase === 'lista' ? mezcla.hijos : [mezcla]) {
    if ((m.alias ?? m).clase !== 'mapa') throw errorYaml('map merge requires map or sequence of maps as the value')
    const otro = leer(m, tipo, errores, alias) as object
    for (const [k, v] of Object.entries(otro ?? {})) if (!Object.hasOwn(leido, k)) leido[k] = v
  }
  return completar(leido, tipo)
}

function leerTexto(n: Nodo, { clase }: Tipo, mal: () => undefined) {
  const { etiqueta, dato } = interpretar(n)
  if (dato === null) return undefined
  if (clase === 'libre') return dato
  if (clase === 'texto') return n.etiqueta === '!!binary' ? dato : n.valor
  if (typeof dato === 'number' && etiqueta !== '!!timestamp') {
    if (clase === 'decimal') return dato
    if (clase === 'entero' && dato < 2 ** 63) return Math.trunc(dato)
  }
  if (clase === 'duracion' && typeof dato === 'string' && /^[-+]?((\d+(\.\d*)?|\.\d+)(ns|us|µs|μs|ms|s|m|h))+$/.test(dato)) return dato
  return mal()
}

function interpretar(n: Nodo): { etiqueta: string; dato: unknown } {
  const { etiqueta, valor } = n
  if (etiqueta === '!!str') return { etiqueta, dato: valor }
  if (etiqueta === '!!binary') {
    if (!/^[A-Za-z\d+/\s]*={0,2}\s*$/.test(valor)) throw errorYaml('!!binary value contains invalid base64 data')
    return { etiqueta, dato: Buffer.from(valor, 'base64').toString() }
  }
  if (!['!!bool', '!!int', '!!float', '!!null', '!!timestamp'].includes(etiqueta)) return { etiqueta, dato: valor }
  const leido = resolver(valor)
  if (leido.etiqueta !== etiqueta && !(etiqueta === '!!float' && leido.etiqueta === '!!int')) throw errorYaml(`cannot decode ${leido.etiqueta} \`${valor}\` as a ${etiqueta}`)
  return leido
}
