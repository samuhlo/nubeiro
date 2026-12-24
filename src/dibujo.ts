// =============================================================================
// [UI] DIBUJO
// Lo común de todas las vistas: medir y partir textos, la cabecera, una lista
// con su ficha al lado, filas alineadas y el pie de teclas.
// =============================================================================

import { amarillo, gris } from './color'
import { encargoAbierto } from './encargo'
import { lineaActual, lineaReal } from './linea'
import { pestanas } from './pestanas'

export const ancho = (texto: string) => Bun.stringWidth(texto)
export const rellenar = (texto: string, n: number) => texto + ' '.repeat(Math.max(0, n - ancho(texto)))

export function cortar(texto: string, n: number) {
  if (ancho(texto) <= n) return texto
  let linea = '', corta = false
  // Lo que da color no ocupa y sigue hasta el final: si no, quedaría abierto.
  for (const [trozo] of texto.matchAll(/\x1b\[[\d;]*m|[^]/gu)) {
    if (trozo.startsWith('\x1b[')) linea += trozo
    else if (!corta) linea += (corta = ancho(linea + trozo) >= n) ? '…' : trozo
  }
  return linea
}

export function partir(texto: string, n: number) {
  const lineas: string[] = []
  let linea = ''
  for (const palabra of texto.trim().split(/\s+/)) {
    if (linea && ancho(linea + ' ' + palabra) > n) {
      lineas.push(linea)
      linea = ''
    }
    linea += (linea ? ' ' : '') + palabra
  }
  return [...lineas, linea]
}

export function ventana(lista: string[], foco: number, alto: number) {
  if (lista.length <= alto) return lista
  const inicio = Math.max(0, Math.min(foco - Math.floor((alto - 2) / 2), lista.length - alto + 2))
  const fin = Math.min(lista.length, inicio + alto - (inicio ? 2 : 1))
  const desde = fin === lista.length ? inicio - 1 : inicio
  return [
    ...(desde ? [`    ${gris(`↑ ${desde} más`)}`] : []),
    ...lista.slice(desde, fin),
    ...(fin < lista.length ? [`    ${gris(`↓ ${lista.length - fin} más`)}`] : []),
  ]
}

// La lista con la ficha de lo señalado al lado; debajo y corta si no hay ancho.
// «reserva» son líneas que cede solo la lista (el aviso del final).
export function conFicha(lista: string[], foco: number, columnas: number, espacio: number, contenido: (n: number) => string[], reserva = 0) {
  if (columnas < 70) {
    let detalle = contenido(Math.max(20, columnas - 4))
    if (Number.isFinite(espacio) && detalle.length > 6) detalle = [...detalle.slice(0, 5), '  ' + gris('…')]
    const visibles = ventana(lista, foco, Math.max(6, espacio - detalle.length - 1 - reserva))
    return detalle.length ? [...visibles, '', ...detalle.map(l => '  ' + l)] : visibles
  }
  const izquierda = Math.min(columnas - 37, Math.max(...lista.map(ancho)) + 2), alto = Math.max(6, espacio)
  const visibles = ventana(lista, foco, Math.max(6, espacio - reserva))
  let detalle = contenido(columnas - izquierda - 3)
  if (detalle.length > alto) detalle = [...detalle.slice(0, alto - 1), gris('…')]
  return Array.from({ length: Math.max(visibles.length, detalle.length) }, (_, i) =>
    `${rellenar(cortar(visibles[i] ?? '', izquierda - 1), izquierda)}${gris('│')}  ${detalle[i] ?? ''}`.trimEnd())
}

// Las teclas del pie, en más de una línea si no caben.
export function pie(teclas: string, columnas = Infinity) {
  const lineas = ['']
  for (const t of teclas.split(' · ')) {
    const actual = lineas.at(-1)!
    if (!actual) lineas[lineas.length - 1] = t
    else if (5 + ancho(actual) + ancho(t) > columnas) lineas.push(t)
    else lineas[lineas.length - 1] = `${actual} · ${t}`
  }
  return lineas.map(l => '  ' + gris(l)).join('\n')
}

// Dentro de otra vista («dentro») no hay pestañas: se vuelve con esc. Si la línea
// de contexto no cabe, se acorta el nombre, que es lo que puede ser largo.
export function cabecera(vista: string, titulo: string, { linea = lineaActual(), real = lineaReal(), columnas = 80, alto = 0, dentro = false } = {}) {
  const encargo = linea && encargoAbierto()
  if (encargo) linea += ` · encargo ${encargo}`
  const izquierda = `  nubeiro   ${vista.padEnd(16)}`, sobra = ancho(izquierda) + ancho(linea) - columnas
  const [, nombre, resto] = /^(.*?)( · .*)$/s.exec(linea) ?? []
  const corta = alto && sobra > 0 && nombre && ancho(nombre) - sobra >= 6 ? cortar(nombre, ancho(nombre) - sobra) + resto : linea
  return `${izquierda}${(real ? amarillo : gris)(corta)}\n${dentro ? '' : pestanas(vista, columnas, alto > 0) + '\n'}\n  ${amarillo('//')} ${titulo}\n\n`
}

// El principio de una ficha: el título en mayúsculas y, a la derecha si cabe, de qué
// servicios es.
export function encabezar(titulo: string, derecha: string, n: number) {
  const t = titulo.toUpperCase()
  if (derecha && ancho(t) + 3 + ancho(derecha) <= n) return [rellenar(amarillo(t), n - ancho(derecha)) + gris(derecha)]
  return [...partir(t, n).map(amarillo), ...derecha ? [gris(cortar(derecha, n))] : []]
}

export type Pares = [clave: string, valor: string][]
// Líneas «clave   valor», con el valor alineado si sigue debajo.
export function enPares(pares: Pares, n: number) {
  const clave = Math.max(...pares.map(([k]) => ancho(k))) + 2
  return pares.flatMap(([k, v]) => v.trim() ? partir(v, Math.max(n - clave, 10)).map((l, i) => rellenar(i ? '' : gris(k), clave) + l) : [])
}

// Con «marca» (✓, ✗, ·), va siempre a la vista y el cursor en el sangrado. «rotulo» abre
// un grupo.
export interface Fila { rotulo?: string; marca?: string; clave: string; valor: string; avisa?: boolean; estado?: string; origen?: string; debajo?: string[] }

// Una marca: lo que falla pide atención y lo que no se ha hecho queda en gris.
export const enSuColor = (marca: string) => marca === '✗' ? amarillo(marca) : marca === '·' ? gris(marca) : marca

export function pintarFilas(filas: Fila[], cursor: number) {
  const mayor = (textos: string[]) => Math.max(0, ...textos.map(ancho)) + 3
  const claves = mayor(filas.map(f => f.clave)), valores = mayor(filas.map(f => f.valor))
  const estados = filas.some(f => f.estado) ? mayor(filas.map(f => f.estado ?? '')) : 0
  return filas.flatMap((f, i) => {
    const linea = (f.marca ? `${i === cursor ? '▸ ' : '  '}${enSuColor(f.marca)} ` : i === cursor ? '  ▸ ' : '    ') + rellenar(f.clave, claves) + rellenar(f.avisa ? amarillo(f.valor) : f.valor, valores) + rellenar(f.estado ?? '', estados) + (f.origen ? gris(`[${f.origen}]`) : '')
    return [...f.rotulo ? ['  ' + gris(f.rotulo)] : [], estados ? linea : linea.trimEnd(), ...(f.debajo ?? []).map(d => '      ' + gris(d))]
  })
}
