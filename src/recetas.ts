import { comparar, grupo, listaDeSerie, nombreProveedor, programa, resumen, serviciosNube, type Receta } from './catalogo'
import { coincide } from './buscar'
import { leer } from './configuracion'
import { pestanas } from './pestanas'

export const contexto = Bun.which(programa)
  ? 'sin conectar'
  : `${nombreProveedor}: no se pueden listar los perfiles: ${programa}: programa no encontrado`

function agrupacionInicial() {
  try {
    const por = leer<{ recetas_por?: string }>('preferencias').recetas_por
    return { por: por || 'tema', aviso: '' }
  } catch (e) { return { por: 'tema', aviso: (e as Error).message } }
}

export class Seleccion {
  private inicial = agrupacionInicial()
  por = this.inicial.por
  aviso = this.inicial.aviso
  filtro = ''
  buscando = false

  filas() {
    const lista = listaDeSerie().filter(r => {
      const f = resumen(r)
      return coincide([r.receta, r.titulo, r.resumen, r.origen, ...f.servicios].join(' '), this.filtro)
    })
    const borradores = lista.filter(r => r.borrador).map(r => ({ r, grupo: 'borradores' }))
    const resto = lista.filter(r => !r.borrador)
    if (this.por === 'módulo') resto.sort((a, b) => Number(!a.origen) - Number(!b.origen) || comparar(grupo(a, this.por), grupo(b, this.por)))
    if (this.por !== 'servicio') return [...borradores, ...resto.map(r => ({ r, grupo: this.por === 'tema' ? r.grupo : grupo(r, this.por) }))]
    return [...borradores, ...[...serviciosNube, { servicio: '', titulo: 'sin servicio' }].flatMap(s => resto
      .filter(r => r.servicios?.length ? r.servicios.includes(s.servicio) : !s.servicio)
      .map(r => ({ r, grupo: s.titulo })))]
  }

  agrupar(cursor: number) {
    const nombre = this.filas()[cursor - 1]?.r.receta
    this.por = this.por === 'tema' ? 'módulo' : this.por === 'módulo' ? 'servicio' : 'tema'
    return this.filas().findIndex(f => f.r.receta === nombre) + 1
  }
}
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

function ficha(receta: Receta | undefined, n: number) {
  if (!receta) return [
    'RECETA NUEVA', 'una receta tuya, de dos maneras:', '',
    ...partir('con ia: pegas un enunciado o cuentas con tus palabras qué quieres montar, y la ia la escribe con las piezas del catálogo, su esquema y su explicación.', n), '',
    ...partir('a mano: parte de la plantilla y se abre en nvim.', n), '',
    ...partir('nace borrador: la pruebas y, si te convence, la fijas.', n),
  ]
  const datos = resumen(receta)
  const titulo = datos.titulo.toUpperCase()
  const servicios = datos.servicios.join(' · ')
  const filas = ancho(titulo) + 3 + ancho(servicios) <= n
    ? [rellenar(titulo, n - ancho(servicios)) + servicios]
    : [...partir(titulo, n), cortar(servicios, n)]
  if (receta.borrador) filas.push(cortar('borrador · F lo fija con las demás · d lo quita', n))
  if (datos.origen) filas.push(...partir(datos.origen, n))
  if (receta.esquema) {
    filas.push('', ...receta.esquema.trimEnd().split('\n').map(l => cortar(l.trimEnd(), n)))
  }
  if (datos.describe) filas.push('', ...partir(datos.describe.toLowerCase(), n))
  else if (receta.resumen) filas.push('', cortar(receta.resumen, n))
  const variantes = datos.variantes.map(v => v.nombre).join(', ') || 'ninguna'
  filas.push('')
  if (receta.pasos.length) filas.push(`pasos      ${receta.pasos.length}`)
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

export function pantallaRecetas(cursor: number, columnas = 80, alto = 0, comprobar = false, seleccion = new Seleccion()) {
  const recetas = seleccion.filas()
  const actual = recetas[cursor - 1]?.r
  const fila = (i: number, titulo: string) => (cursor === i ? '  ▸ ' : '    ') + titulo
  const lista = comprobar || seleccion.filtro || seleccion.buscando ? [] : [fila(0, '+ receta nueva')]
  let foco = 0
  recetas.forEach((r, i) => {
    if (r.grupo !== recetas[i - 1]?.grupo) lista.push('    ' + r.grupo)
    if (cursor === i + 1) foco = lista.length
    lista.push(fila(i + 1, r.r.titulo))
  })
  const cabecera = [
    `  nubeiro   ${comprobar ? 'comprobar       ' : 'recetas         '}${seleccion.aviso || contexto}`,
    pestanas(comprobar ? 'comprobar' : 'recetas', columnas, alto > 0),
    '', (comprobar ? '  // 009  COMPROBAR · elige la receta' : '  // 002  RECETAS') + ' · por ' + seleccion.por,
    seleccion.buscando || seleccion.filtro ? '  buscar: ' + seleccion.filtro : '',
  ]
  if (!lista.length) return [...cabecera, '  ninguna', '', '  esc volver · q salir'].join('\n')
  const propias = actual?.borrador ? ' · d quitar · F fijar' : actual?.fuente === 'propia' ? ' · d quitar' : ''
  const pie = alto ? '  ↑↓ mover · m agrupar · f buscar · esc inicio · q salir' : comprobar ? '  enter elegir · l leer · m agrupar · f buscar · esc inicio · q salir' : `  enter abrir · l leer · e editar · n nueva${propias} · m agrupar · f buscar · esc inicio · q salir`
  const espacio = alto ? Math.max(1, alto - cabecera.length - 2) : Infinity
  const cuerpo = conFicha(lista, foco, columnas, espacio, n => ficha(actual, n))
  const lineas = [...cabecera, ...cuerpo, '', pie]
  return (alto ? lineas.map(l => cortar(l, columnas)) : lineas).join('\n')
}

// La lista con la ficha de lo señalado al lado; debajo y corta si no hay ancho.
// «reserva» son líneas que cede solo la lista (el aviso del final).
export function conFicha(lista: string[], foco: number, columnas: number, espacio: number, contenido: (n: number) => string[], reserva = 0) {
  if (columnas < 70) {
    let detalle = contenido(Math.max(20, columnas - 4))
    if (Number.isFinite(espacio) && detalle.length > 6) detalle = [...detalle.slice(0, 5), '  …']
    const visibles = ventana(lista, foco, Math.max(6, espacio - detalle.length - 1 - reserva))
    return detalle.length ? [...visibles, '', ...detalle.map(l => '  ' + l)] : visibles
  }
  const izquierda = Math.min(columnas - 37, Math.max(...lista.map(ancho)) + 2), alto = Math.max(6, espacio)
  const visibles = ventana(lista, foco, Math.max(6, espacio - reserva))
  let detalle = contenido(columnas - izquierda - 3)
  if (detalle.length > alto) detalle = [...detalle.slice(0, alto - 1), '…']
  return Array.from({ length: Math.max(visibles.length, detalle.length) }, (_, i) =>
    `${rellenar(cortar(visibles[i] ?? '', izquierda - 1), izquierda)}│  ${detalle[i] ?? ''}`.trimEnd())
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
  return lineas.map(l => '  ' + l).join('\n')
}
