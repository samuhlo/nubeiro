// =============================================================================
// [CORE] CÁLCULO
// Cantidad × precio por tramos, sobre una tarifa en archivo. No hay fórmulas:
// cada línea es un concepto con su cantidad en GB. Los tramos «de la cuenta» se
// comparten entre todas las líneas, o entre las de cada grupo si cada grupo es
// como una cuenta. Los escenarios son alternativas: nunca se suman entre sí.
// =============================================================================

import type { Tarifa } from './catalogo'
import { leerSiNo } from './decodificar'

type Concepto = NonNullable<Tarifa['conceptos']>[string]
export interface Linea { grupo: string; region: string; concepto: string; gb: number; cantidad: string }

// Con mayúscula porque así lo guarda Go en ejecucion.json.
interface Celda { Coste: number; Cuentas: string[] }
interface Fila { Concepto: string; GB: number; Cantidad: string; Celdas: Record<string, Celda> }
interface Grupo { Nombre: string; Region: string; Filas: Fila[]; Totales: Record<string, number> }
export interface Resultado { Tarifa: string; Moneda: string; Fecha: string; Escenarios: string[]; Grupos: Grupo[] | null; Notas: string[] | null }

// Lo gastado de los tramos de un concepto de la cuenta.
interface Gasto { gb: number; primero: string }

const corto = (concepto: string) => concepto.split('.')[0]       // «almacenamiento.standard» sin el escenario
const redondear = (n: number) => Math.round(n * 100) / 100

export function calcular(t: Tarifa, escenarios: string[], lineas: Map<string, Linea[]>, porGrupo: boolean): Resultado {
  const grupos: Grupo[] = [], notas = new Set<string>()
  for (const escenario of escenarios) {
    const gastos = new Map<string, Gasto>()
    for (const l of lineas.get(escenario) ?? []) {
      if (t.regiones?.length && !t.regiones.includes(l.region)) throw new Error(`la tarifa «${t.tarifa}» no tiene precios de ${l.region} (tiene ${t.regiones.join(', ')})`)
      const concepto = Object.hasOwn(t.conceptos ?? {}, l.concepto) ? t.conceptos![l.concepto] : undefined
      if (!concepto) throw new Error(`la tarifa «${t.tarifa}» no tiene el concepto «${l.concepto}»`)
      let grupo = grupos.find(g => g.Nombre === l.grupo)
      if (!grupo) grupos.push(grupo = { Nombre: l.grupo, Region: l.region, Filas: [], Totales: {} })
      let gasto: Gasto | undefined
      if (leerSiNo(String(concepto.de_la_cuenta ?? '')) === true) {
        const clave = l.concepto + (porGrupo ? '|' + l.grupo : '')
        gastos.set(clave, gasto = gastos.get(clave) ?? { gb: 0, primero: '' })
      }
      const celda = costar(l, concepto, gasto), gratis = concepto.tramos?.[0]
      if (gasto && gratis && !gratis.precio) {
        gasto.primero ||= l.grupo
        if (!porGrupo) notas.add(`los ${numero(gratis.gb ?? 0)} gb gratis de ${corto(l.concepto)} son de la cuenta: se gastaron en ${gasto.primero}`)
      }
      let fila = grupo.Filas.find(f => f.Concepto === corto(l.concepto))
      if (!fila) grupo.Filas.push(fila = { Concepto: corto(l.concepto), GB: l.gb, Cantidad: l.cantidad || numero(l.gb) + ' GB', Celdas: {} })
      fila.Celdas[escenario] = celda
      grupo.Totales[escenario] = redondear((grupo.Totales[escenario] ?? 0) + celda.Coste)
    }
  }
  return { Tarifa: t.tarifa, Moneda: t.moneda ?? '', Fecha: String(t.fecha ?? ''), Escenarios: escenarios, Grupos: grupos.length ? grupos : null, Notas: notas.size ? [...notas] : null }
}

// Con precio fijo, o gastando los tramos en orden desde lo que ya se haya gastado.
function costar({ concepto, gb, cantidad }: Linea, { precio, tramos = [] }: Concepto, gasto?: Gasto): Celda {
  const Cuentas = cantidad && !cantidad.toUpperCase().endsWith(' GB') ? [`${cantidad} = ${numero(gb)} GB`] : []
  if (precio != null) {
    const Coste = redondear(gb * precio)
    return { Coste, Cuentas: [...Cuentas, `${numero(gb)} × ${unitario(precio)} = ${numero(Coste, 2)}`] }
  }
  let Coste = 0, gastado = gasto?.gb ?? 0, falta = gb, inicio = 0
  for (const { gb: tamaño = 0, precio = 0 } of tramos) {
    const fin = tamaño ? inicio + tamaño : Infinity, desde = Math.max(gastado, inicio)
    if (desde < fin && falta > 0) {
      const cabe = Math.min(fin - desde, falta), coste = redondear(cabe * precio)
      Coste = redondear(Coste + coste)
      Cuentas.push(`${numero(cabe)} × ${unitario(precio)} = ${numero(coste, 2)}` + (gasto && !precio ? ' (franquicia de la cuenta)' : ''))
      falta -= cabe
      gastado += cabe
    }
    inicio = fin
  }
  if (falta > 1e-7) throw new Error(`${concepto}: ${numero(gb)} GB se salen de los tramos de la tarifa (llegan a ${numero(inicio)} GB); nubeiro no inventa el precio`)
  if (gasto) gasto.gb = gastado
  return { Coste, Cuentas }
}

export function totalDe(r: Resultado, grupo: string, escenario: string) {
  return r.Grupos?.find(g => g.Nombre === grupo)?.Totales[escenario]
}

// -----------------------------------------------------------------------------
// ESCRIBIR
// -----------------------------------------------------------------------------

// A la española: «5.120», «117,76». Una mitad exacta va al par, como en Go.
export function numero(n: number, decimales = 0) {
  const mitad = !decimales && Math.abs(n % 1) === 0.5
  const [entero, resto] = (mitad ? String(2 * Math.round(n / 2)) : Math.abs(n) < 1e21 ? n.toFixed(decimales) : BigInt(n).toString()).split('.')
  return entero.replace(/\B(?=(\d{3})+$)/g, '.') + (resto ? ',' + resto : '')
}

// Un número sin ceros de más ni exponente: 0.00099.
export function seguido(n: number) {
  const [, signo, entero, resto = '', exponente] = /^(-?)(\d)(?:\.(\d+))?e([-+]\d+)$/.exec(n.toExponential())!
  const cifras = entero + resto, punto = 1 + Number(exponente)
  if (punto <= 0) return `${signo}0.${'0'.repeat(-punto)}${cifras}`.replace(/\.0*$/, '')
  return signo + cifras.slice(0, punto).padEnd(punto, '0') + (cifras.length > punto ? '.' + cifras.slice(punto) : '')
}
export const unitario = (n: number) => seguido(n).replace('.', ',')
export const dinero = (n: number, moneda: string) => `${numero(n, 2)} ${{ USD: '$', EUR: '€' }[moneda] ?? moneda}`

const anchos = { concepto: 16, cantidad: 9, columna: 16 }
const relleno = (s: string, n: number) => ' '.repeat(Math.max(0, n - [...s].length))
const izquierda = (s: string, n: number) => s + relleno(s, n), derecha = (s: string, n: number) => relleno(s, n) + s

// Una columna por escenario, una fila por concepto y el total de cada grupo. Con
// las cuentas, debajo de cada fila va cómo sale cada celda.
export function tabla(r: Resultado, conCuentas: boolean) {
  const columnas = (dato: (escenario: string) => string) => r.Escenarios.map(e => derecha(dato(e), anchos.columna)).join('')
  const lineas = [' '.repeat(4 + anchos.concepto + anchos.cantidad) + columnas(e => e)]
  for (const g of r.Grupos ?? []) {
    lineas.push(`${g.Nombre} · ${g.Region}`)
    for (const { Concepto, Cantidad, Celdas } of g.Filas) {
      lineas.push(`  ${izquierda(Concepto, anchos.concepto)}${derecha(Cantidad, anchos.cantidad)}  ${columnas(e => Celdas[e] ? dinero(Celdas[e].Coste, r.Moneda) : '')}`)
      if (conCuentas) for (const e of r.Escenarios) if (Celdas[e]) lineas.push(`      ${e}: ${Celdas[e].Cuentas.join(' · ')}`)
    }
    lineas.push(`  ${izquierda('total', anchos.concepto)}${relleno('', anchos.cantidad)}  ${columnas(e => dinero(g.Totales[e] ?? 0, r.Moneda))}`)
  }
  return lineas.map((l, i) => l.startsWith('      ') && i ? l : l.replace(/ +$/, ''))
}

export function enMarkdown(r: Resultado, titulo: string) {
  const fila = (celdas: string[]) => `|${celdas.map(c => c === '' ? '  |' : ` ${c} |`).join('')}`
  const grupos = (r.Grupos ?? []).map(g => `## ${g.Nombre} · ${g.Region}\n\n` + [
    fila(['concepto', 'cantidad', ...r.Escenarios]), `|---|---:|${'---:|'.repeat(r.Escenarios.length)}`,
    ...g.Filas.map(f => fila([f.Concepto, f.Cantidad, ...r.Escenarios.map(e => f.Celdas[e] ? dinero(f.Celdas[e].Coste, r.Moneda) : '')])),
    `| **total** | |${r.Escenarios.map(e => ` **${dinero(g.Totales[e] ?? 0, r.Moneda)}** |`).join('')}`,
  ].join('\n') + '\n\nCuentas:\n\n'
    + g.Filas.flatMap(f => r.Escenarios.filter(e => f.Celdas[e]).map(e => `- ${f.Concepto}, ${e}: ${f.Celdas[e].Cuentas.join(' · ')}\n`)).join('') + '\n')
  return `# ${titulo}\n\nTarifa «${r.Tarifa}» del ${r.Fecha}, en ${r.Moneda}. Las columnas son alternativas: no se suman.\n\n${grupos.join('')}`
    + (r.Notas ? '## Notas\n\n' + r.Notas.map(n => `- ${n}\n`).join('') : '')
}
