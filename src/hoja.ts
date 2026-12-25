// =============================================================================
// [DATA] HOJA DE VALORES
// Los valores de una receta en un fichero suelto, «valor: dato» por línea, para
// rellenarlos de una vez con lo que pide un enunciado. El comentario de cada
// línea es solo para leer.
// =============================================================================

import { nombreDe, esReceta } from './adjuntos'
import { dato, pares } from './decodificar'
import { comoTexto, type Dato, type Formulario } from './valores'
import { analizar } from './yaml'

export class ErrorHoja extends Error {
  constructor(razon: string, readonly linea = 0) { super(razon) }
}

export function escribirHoja(f: Formulario) {
  const { receta } = f, nombre = nombreDe(receta)
  return [
    `# hoja de valores · ${receta.titulo}` + (f.variante && ` · variante ${f.variante}`),
    `# cambia lo que pida el enunciado y lánzala: nubeiro ${esReceta(receta) ? 'receta' : 'pieza'} ${nombre} --hoja <este fichero>`,
    '# lo que dejes como está se sigue calculando; una línea borrada también',
    ...f.valores.map(v => escribirLinea(v.nombre, v.dato, `${v.titulo} [${v.origen}]`)
      + (v.def.cuando ? ` · solo si ${v.def.cuando}` : '') + (v.avanzado ? ' · avanzado' : '')),
  ].join('\n') + '\n'
}

export const escribirLinea = (clave: string, dato: Dato, comentario: string) => `${clave}: ${escribirDato(dato)} # ${comentario}`

// Pone en el formulario lo que dice una hoja.
export function ponerHoja(f: Formulario, texto: string) {
  const lineas = leerHoja(texto)
  // MOTIVO -> Una hoja sale con todos los valores, también los que se calculan de
  // otros. Solo se fija lo que cambia respecto a lo que había: si no, cambiar el
  // nombre dejaría el grupo con el de antes.
  const antes = new Map(f.valores.map(v => [v.nombre, v.texto]))
  for (const { clave, valor, linea } of lineas) {
    if (!antes.has(clave)) throw new ErrorHoja(`la receta no tiene ningún valor «${clave}»`, linea)
    if (comoTexto(valor) === antes.get(clave)) continue
    try { f.cambiar(clave, comoTexto(valor)) }
    catch (e) { throw new ErrorHoja((e as Error).message, linea) }
  }
}

export function leerHoja(texto: string) {
  const raiz = analizar(texto)
  if (!raiz) return []
  if (raiz.clase !== 'mapa') throw new ErrorHoja(`línea ${raiz.linea}: una hoja son pares «clave: valor»`)
  const vistas = new Set<string>()
  return pares(raiz).map(([k, v]) => {
    if (vistas.has(k.valor)) throw new ErrorHoja(`línea ${k.linea}: «${k.valor}» está dos veces`)
    vistas.add(k.valor)
    return { clave: k.valor, valor: dato.leer!(v) as Dato, linea: k.linea }
  })
}

// Un dato como YAML, con comillas solo cuando las necesita.
export function escribirDato(d: Dato) { return Array.isArray(d) ? `[${d.map(e => escalar(e, true)).join(', ')}]` : escalar(d) }

export function escalar(texto: string, enLista = false) {
  if (/[^\n\x20-\x7e\xa0-\u2027\u202a-\ud7ff\ue000-\ufefe\uff00-\ufffd]|\n/u.test(texto)) {
    return `"${texto.replace(/[\\"]|[^\x20-\x7e\xa1-\u2027\u202a-\ud7ff\ue000-\ufefe\uff00-\ufffd]/gu, escapar)}"`
  }
  const citada = `'${texto.replaceAll("'", "''")}'`
  if (!texto) return enLista ? citada : ''
  if (/^ | $|^(---|\.\.\.)|^[#,[\]{}&*!|>'"%@`]|^[-?:]( |$)|:( |$)| #/.test(texto)) return citada
  return enLista && /^[?:]|[,?[\]{}:]/.test(texto) ? citada : texto
}

const cortos: Record<string, string> = { '\0': '0', '\x07': 'a', '\b': 'b', '\t': 't', '\n': 'n', '\v': 'v', '\f': 'f', '\r': 'r', '\x1b': 'e', '"': '"', '\\': '\\', '\x85': 'N', '\xa0': '_', '\u2028': 'L', '\u2029': 'P' }
function escapar(c: string) {
  if (Object.hasOwn(cortos, c)) return '\\' + cortos[c]
  const n = c.codePointAt(0)!.toString(16).toUpperCase()
  return n.length < 3 ? '\\x' + n.padStart(2, '0') : n.length < 5 ? '\\u' + n.padStart(4, '0') : '\\U' + n.padStart(8, '0')
}
