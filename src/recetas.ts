import { listaDeSerie, nombreProveedor, programa, resumen } from './catalogo'

export const contexto = Bun.which(programa)
  ? 'sin conectar'
  : `${nombreProveedor}: no se pueden listar los perfiles: ${programa}: programa no encontrado`

const recetas = listaDeSerie()
const ancho = (texto: string) => Bun.stringWidth(texto)
export const rellenar = (texto: string, n: number) => texto + ' '.repeat(Math.max(0, n - ancho(texto)))

export function cortar(texto: string, n: number) {
  if (ancho(texto) <= n) return texto
  let linea = ''
  for (const letra of texto) {
    if (ancho(linea + letra) >= n) break
    linea += letra
  }
  return linea + '…'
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

function ficha(cursor: number, n: number) {
  if (cursor === 0) return [
    'RECETA NUEVA', 'una receta tuya, de dos maneras:', '',
    ...partir('con ia: pegas un enunciado o cuentas con tus palabras qué quieres montar, y la ia la escribe con las piezas del catálogo, su esquema y su explicación.', n), '',
    ...partir('a mano: parte de la plantilla y se abre en nvim.', n), '',
    ...partir('nace borrador: la pruebas y, si te convence, la fijas.', n),
  ]
  const receta = recetas[cursor - 1]
  const datos = resumen(receta)
  const titulo = datos.titulo.toUpperCase()
  const servicios = datos.servicios.join(' · ')
  const filas = ancho(titulo) + 3 + ancho(servicios) <= n
    ? [rellenar(titulo, n - ancho(servicios)) + servicios]
    : [...partir(titulo, n), cortar(servicios, n)]
  filas.push(...partir(datos.origen, n))
  if (receta.esquema) {
    filas.push('', ...receta.esquema.trimEnd().split('\n').map(l => cortar(l.trimEnd(), n)))
  }
  if (datos.describe) filas.push('', ...partir(datos.describe.toLowerCase(), n))
  const variantes = datos.variantes.map(v => v.nombre).join(', ') || 'ninguna'
  filas.push('', `pasos      ${receta.pasos.length}`)
  partir(variantes, n - 11).forEach((linea, i) => filas.push((i ? '           ' : 'variantes  ') + linea))
  return [...filas, '', 'sin pantalla', `nubeiro receta ${datos.nombre}`]
}

export function ventana(lista: string[], foco: number, alto: number) {
  if (lista.length <= alto) return lista
  const inicio = Math.max(0, Math.min(foco - Math.floor((alto - 2) / 2), lista.length - alto + 2))
  const fin = Math.min(lista.length, inicio + alto - (inicio ? 2 : 1))
  const desde = fin === lista.length ? inicio - 1 : inicio
  return [
    ...(desde ? [`    ↑ ${desde} más`] : []),
    ...lista.slice(desde, fin),
    ...(fin < lista.length ? [`    ↓ ${lista.length - fin} más`] : []),
  ]
}

export const ultima = recetas.length

export function pantallaRecetas(cursor: number, columnas = 80, alto = 0, comprobar = false) {
  const fila = (i: number, titulo: string) => (cursor === i ? '  ▸ ' : '    ') + titulo
  const lista = comprobar ? [] : [fila(0, '+ receta nueva')]
  let foco = 0
  recetas.forEach((r, i) => {
    if (r.grupo !== recetas[i - 1]?.grupo) lista.push('    ' + r.grupo)
    if (cursor === i + 1) foco = lista.length
    lista.push(fila(i + 1, r.titulo))
  })
  const cabecera = [
    `  nubeiro   ${comprobar ? 'comprobar       ' : 'recetas         '}${contexto}`,
    '  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema',
    '', comprobar ? '  // 009  COMPROBAR · elige la receta · por tema' : '  // 002  RECETAS · por tema', '',
  ]
  const pie = alto ? '  ↑↓ mover · esc inicio · q salir' : comprobar ? '  enter elegir · l leer · m agrupar · f buscar · esc inicio · q salir' : '  enter abrir · l leer · e editar · n nueva · m agrupar · f buscar · esc inicio · q salir'
  const espacio = alto ? Math.max(1, alto - cabecera.length - 2) : Infinity
  let cuerpo: string[]
  if (columnas < 70) {
    const detalle = ficha(cursor, Math.max(20, columnas - 4))
    const limite = Math.min(6, Math.floor(espacio / 2), detalle.length)
    cuerpo = [...ventana(lista, foco, Math.max(3, espacio - limite - 1)), '',
      ...detalle.slice(0, limite).map(l => '  ' + l)]
  } else {
    const izquierda = Math.min(columnas - 37, Math.max(...lista.map(ancho)) + 2)
    const visibles = ventana(lista, foco, Math.max(3, espacio))
    const detalle = ficha(cursor, columnas - izquierda - 3)
    const filas = Math.min(espacio, Math.max(visibles.length, detalle.length))
    cuerpo = Array.from({ length: filas }, (_, i) => {
      const titulo = cortar(visibles[i] ?? '', izquierda - 1)
      const linea = i === filas - 1 && detalle.length > filas ? '…' : detalle[i] ?? ''
      return `${rellenar(titulo, izquierda)}│  ${linea}`.trimEnd()
    })
  }
  const lineas = [...cabecera, ...cuerpo, '', pie]
  return (alto ? lineas.map(l => cortar(l, columnas)) : lineas).join('\n')
}
