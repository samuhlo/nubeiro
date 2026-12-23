import marca from '../internal/marca/testdata/chuvia.txt' with { type: 'text' }
import teclas from './teclas.txt' with { type: 'text' }
import version from '../VERSION' with { type: 'text' }
import menu from './menu.json'
import { userInfo } from 'node:os'
import { calculos, piezas, programa, recetasDeSerie, serviciosNube } from './catalogo'
import { nombres } from './pestanas'
import { contexto, cortar, partir, rellenar, ventana } from './recetas'

export const entradas = menu
export const vistas = ['inicio', ...nombres, 'ayuda']
const fotogramas = marca.trimEnd().split(/^t=[\d.]+\n/m).slice(1).map(s => s.split('\n').slice(0, 6))
const recetas = recetasDeSerie()
const modulos = [...new Set(recetas.map(r => r.modulo))].sort()
const ancho = (s: string) => Bun.stringWidth(s)
const centrar = (s: string, n: number) => ' '.repeat(Math.max(0, Math.floor((n - ancho(s)) / 2))) + s
const sinPrograma = !Bun.which(programa)
const estados: Record<string, string> = {
  recetas: `${recetas.length} · ${recetas.reduce((n, r) => n + r.variantes.length, 0)} variantes`,
  acciones: `${piezas.length} · ${serviciosNube.length} servicios`,
  calculadora: calculos.map(r => r.receta.replace(/^coste-/, '')).join(', '),
  explorar: 'sin conectar', comprobar: `${recetas.length} recetas`, ejecuciones: 'ninguna',
  contexto: 'sin contextos', opciones: `${userInfo().username} · sin ia`,
  sistema: sinPrograma ? `falta ${programa} cli` : `${programa} cli`,
}

function ficha(indice: number, n: number) {
  const entrada = menu[indice]
  const lineas = [entrada.titulo.toUpperCase(), ...partir(entrada.que.toLowerCase(), n)]
  if (entrada.vista === 'recetas') {
    const totales = (clave: string, valores: string[]) => {
      partir(valores.join(' · '), n - 11).forEach((l, i) => lineas.push(rellenar(i ? '' : clave, 11) + l))
    }
    lineas.push('')
    totales('módulos', modulos.map(m => `${m} ${recetas.filter(r => r.modulo === m).length}`))
    totales('servicios', serviciosNube.flatMap(s => {
      const cuantos = recetas.filter(r => r.servicios.includes(s.titulo)).length
      return cuantos ? [`${s.titulo} ${cuantos}`] : []
    }))
  }
  return lineas
}

export function inicio(cursor: number, columnas: number, alto: number, fase = 1) {
  const grande = !alto || alto >= 30
  const lema = 'el que lleva las nubes'
  const cabecera: string[] = []
  if (grande) {
    const margen = ' '.repeat(Math.max(0, Math.floor((columnas - 45) / 2)))
    const logo = fotogramas[Math.floor(fase * (fotogramas.length - 1))]
    cabecera.push(...logo.map(l => l && margen + l), '', centrar(lema, columnas), centrar(contexto, columnas))
  } else cabecera.push(`  nubeiro   inicio          ${contexto}`)
  if (sinPrograma) {
    const aviso = `falta ${programa} cli · s para instalarlo`
    cabecera.push(grande ? centrar(aviso, columnas) : '  ' + aviso)
  }
  cabecera.push('')
  const lista: string[] = []
  let foco = 0
  const anchoEstado = Math.min(20, Math.max(...Object.values(estados).map(ancho)))
  menu.forEach((e, i) => {
    if (e.seccion !== menu[i - 1]?.seccion) lista.push('  ' + e.seccion)
    if (i === cursor) foco = lista.length
    lista.push(`  ${cursor === i ? '▸ ' : '  '}${e.atajo}  ${rellenar(e.titulo, 14)}${rellenar(cortar(estados[e.vista], 20), anchoEstado)}`)
  })
  const guia = 'j/k mover · enter abrir · tab vistas · ? ayuda · q salir'
  const numero = `nubeiro ${version.trim()}`
  const pie = grande ? [centrar(guia, columnas), centrar(numero, columnas)] : ['  ' + guia, `  ${numero} · ${lema}`]
  const filas = alto ? Math.max(3, alto - cabecera.length - 3) : Infinity
  const anchoLista = Math.min(columnas - 37, Math.max(...lista.map(ancho)) + 2)
  const detalle = ficha(cursor, columnas < 70 ? Math.max(15, columnas - 4) : columnas - anchoLista - 3)
  const visibles = ventana(lista, foco, columnas < 70 ? Math.max(3, filas - 4) : filas)
  const cuerpo = columnas < 70 ? [...visibles, '', ...detalle.slice(0, 3).map(l => '  ' + l)]
    : Array.from({ length: Math.min(filas, Math.max(visibles.length, detalle.length)) }, (_, i) =>
      `${rellenar(cortar(visibles[i] ?? '', anchoLista - 1), anchoLista)}│  ${detalle[i] ?? ''}`.trimEnd())
  return [...cabecera, ...cuerpo, '', ...pie].map(l => cortar(l, columnas)).join('\n')
}

export function ayuda(desde: number, alto: number) {
  const lineas = teclas.trimEnd().split('\n')
  const n = alto ? Math.max(1, alto - 6) : lineas.length
  const offset = Math.min(desde, Math.max(0, lineas.length - n))
  return ['', '  // 013  AYUDA', '', ...lineas.slice(offset, offset + n),
    ...(n < lineas.length ? ['  …', '', '  j/k mover · espacio página · esc volver · q salir'] : ['', '  esc volver · q salir'])].join('\n')
}
