// MOTIVO -> console.error pinta de rojo en una terminal, y estas líneas son contrato.
export const aErrores = (linea: string) => { process.stderr.write(linea + '\n') }

export function fallo(codigo: string, razon: string, detalle = '', salida = 2) {
  aErrores(`[ERR] :: ${codigo} :: ${detalle ? detalle + ' · ' : ''}reason: ${razon}`)
  process.exitCode = salida
}

export function contar(n: number, uno: string, varios = uno + 's') {
  return `${n} ${n === 1 ? uno : varios}`
}

export function escaparJSON(texto: string) {
  return texto.replace(/[<>&\u2028\u2029]/g, c => '\\u' + c.charCodeAt(0).toString(16).padStart(4, '0'))
}

export function escribirJSON(dato: unknown) {
  return escaparJSON(JSON.stringify(dato, (_, v) => v && typeof v === 'object' && !Array.isArray(v)
    ? Object.fromEntries(Object.entries(v).sort(([a], [b]) => a < b ? -1 : 1)) : v))
}

export function json(dato: unknown) {
  console.log(escaparJSON(JSON.stringify(dato)))
}

export function escribir(filas: [string, string, string, string?][]) {
  const ancho = Math.max(0, ...filas.map(([, , valor, origen]) => origen ? Bun.stringWidth(valor) : 0))
  tabla(filas.map(([marca, clave, valor, origen]) => [marca, clave, origen ? valor + ' '.repeat(ancho + 3 - Bun.stringWidth(valor)) + `[${origen}]` : valor]))
}

// Filas con lo que llevan debajo. Una «suelta» sale tal cual y no cuenta para
// alinear las demás.
export interface Fila { marca?: string; clave: string; valor?: string; origen?: string; suelta?: string; ordenes?: string[] }
export function escribirFilas(filas: Fila[]) {
  const largo = (s: string) => [...s].length, hueco = (s: string, n: number) => s + ' '.repeat(Math.max(0, n - largo(s)))
  const ancho = Math.max(0, ...filas.filter(f => !f.suelta).map(f => largo(f.clave))) + 3, valores = Math.max(0, ...filas.filter(f => f.origen).map(f => largo(f.valor ?? ''))) + 3
  for (const { marca = '', clave, valor = '', origen, suelta, ordenes = [] } of filas) {
    console.log(suelta ?? `${marca.padEnd(7)}${hueco(clave, ancho)}${origen ? `${hueco(valor, valores)}[${origen}]` : valor}`.trimEnd())
    for (const o of ordenes) console.log(`       $ ${o}`)
  }
}

export function tabla(filas: string[][], ignorarTitulos = false) {
  const anchos: number[] = []
  for (const fila of filas) if (!ignorarTitulos || fila.length > 1) fila.forEach((s, i) => { anchos[i] = Math.max(anchos[i] ?? 0, Bun.stringWidth(s)) })
  for (const fila of filas) console.log(fila.map((s, i) => s + ' '.repeat(Math.max(0, (anchos[i] ?? 0) - Bun.stringWidth(s)))).join('   ').trimEnd())
}

// Una lista con la marca de la elegida («▸») pegada a la primera columna.
export function lista(filas: string[][], elegida = -1) {
  const anchos: number[] = []
  for (const f of filas) f.forEach((c, i) => { anchos[i] = Math.max(anchos[i] ?? 0, [...c].length) })
  filas.forEach((f, i) => console.log(((i === elegida ? '▸ ' : '  ') + f.map((c, j) => c + ' '.repeat(anchos[j] - [...c].length)).join('   ')).trimEnd()))
}

export function listar(titulo: string, filas: { grupo: string; columnas: string[] }[]) {
  console.log('nubeiro · ' + titulo)
  if (!filas.length) return console.log('  ninguna')
  const lineas: string[][] = []
  let grupo = ''
  for (const fila of filas) {
    if (fila.grupo !== grupo) {
      grupo = fila.grupo
      lineas.push(['  ' + grupo])
    }
    lineas.push(['  ' + fila.columnas[0], ...fila.columnas.slice(1)])
  }
  tabla(lineas, titulo === 'recetas')
}
