// =============================================================================
// [UI] 011 · ACCIONES
// Las piezas, vistas como lo que hacen. Van por servicio de la nube, en dos
// niveles: el servicio y, dentro, sus acciones. A la derecha, la ficha de lo
// señalado. Buscar en el primer nivel mira en todas.
// =============================================================================

import { coincide, serviciosPieza } from './buscar'
import { comparar, piezas, recursos, serviciosNube, type Pieza } from './catalogo'
import { conFicha, contexto, cortar, partir, pie, rellenar } from './recetas'
import { leerSiNo } from './decodificar'
import { cabecera } from './vistas'

const sinServicio = {
  servicio: '', titulo: 'sin servicio', grupo: 'otros',
  que_es: 'Acciones que no dicen qué servicio usan. Se arregla con «servicios: […]» en su pieza.',
}
type Servicio = Pick<typeof serviciosNube[number], 'titulo' | 'grupo' | 'que_es'>
interface Accion { pieza: Pieza; servicios: string[]; grupo: string }

const acciones: Accion[] = piezas.map(pieza => ({
  pieza, servicios: serviciosPieza(pieza), grupo: pieza.sobre ? recursos.find(r => r.recurso === pieza.sobre)?.plural || pieza.sobre : '',
})).sort((a, b) => Number(!!a.pieza.sobre) - Number(!!b.pieza.sobre) || comparar(a.grupo, b.grupo) || comparar(a.pieza.titulo, b.pieza.titulo))

const si = (v: unknown) => leerSiNo(String(v ?? '')) === true
const de = (servicio: string) => acciones.filter(a => a.servicios.length ? a.servicios.includes(servicio) : servicio === sinServicio.titulo)
const servicios: Servicio[] = [...serviciosNube, sinServicio].filter(s => de(s.titulo).length)

function encabezar(titulo: string, derecha: string, n: number) {
  const t = titulo.toUpperCase(), ancho = Bun.stringWidth(derecha)
  if (derecha && Bun.stringWidth(t) + 3 + ancho <= n) return [rellenar(t, n - ancho) + derecha]
  return [...partir(t, n), ...derecha ? [cortar(derecha, n)] : []]
}

function fichaServicio(s: Servicio, n: number) {
  const filas = [...encabezar(s.titulo, '', n), ...partir(s.que_es.toLowerCase(), n)]
  for (const [titulo, sobre] of [['de cero', false], ['sobre lo que ya hay', true]] as const) {
    const suyas = de(s.titulo).filter(a => !!a.pieza.sobre === sobre)
    if (suyas.length) filas.push('', titulo, ...suyas.flatMap(a => partir(a.pieza.titulo, n).map((l, i) => cortar(i ? '  ' + l : l, n))))
  }
  return filas
}

function fichaAccion({ pieza: p, servicios, grupo }: Accion, n: number) {
  const pide = Object.values(p.valores ?? {}).filter(v => !si(v.avanzado) && !v.cuando && v.titulo).map(v => v.titulo)
  const filas = [
    ...encabezar(p.titulo, servicios.join(' · '), n), ...partir((p.describe || p.resumen || '').toLowerCase(), n).filter(Boolean), '',
    'parte de   ' + (p.sobre ? cortar(`${grupo}, ya creado`, n - 11) : 'nada: lo crea o lo consulta'),
  ]
  if (pide.length) partir(pide.join(', '), n - 11).forEach((l, i) => filas.push((i ? '' : 'pregunta').padEnd(11) + l))
  if (p.pasos.length) filas.push(`pasos      ${p.pasos.length}`)
  filas.push('', 'sin pantalla', cortar('nubeiro pieza ' + p.pieza, n))
  if (p.sobre) filas.push(cortar('en explorar: a, sobre el recurso', n))
  return filas
}

export class VistaAcciones {
  private servicio = ''
  private cursor = 0
  private anterior = 0
  private filtro = ''
  private buscando = false

  private enServicios() { return !this.servicio && !this.filtro }

  private lista() {
    return (this.servicio ? de(this.servicio) : acciones).filter(({ pieza: p, servicios }) =>
      !this.filtro || coincide([p.pieza, p.titulo, p.resumen, p.describe, servicios.join(' ')].join(' '), this.filtro))
  }

  // La acción señalada, si se están viendo acciones.
  elegida() { return this.enServicios() ? undefined : this.lista()[this.cursor]?.pieza }

  // Devuelve si la tecla era para esta vista.
  tecla({ name, sequence, shift, ctrl }: { name: string; sequence: string; shift?: boolean; ctrl?: boolean }) {
    if (this.buscando) {
      if (name === 'return' || name === 'escape') this.buscando = false
      if (name === 'escape') this.filtro = ''
      else if (name === 'backspace') this.filtro = [...this.filtro].slice(0, -1).join('')
      else if (!ctrl && [...sequence].length === 1 && sequence >= ' ' && sequence !== '\x7f') this.filtro += sequence
      this.cursor = 0
      return true
    }
    const total = this.enServicios() ? servicios.length : this.lista().length
    const mover = (n: number) => { this.cursor = Math.max(0, Math.min(total - 1, n)); return true }
    switch (name) {
      case 'j': case 'down': return mover(this.cursor + 1)
      case 'k': case 'up': return mover(this.cursor - 1)
      case 'g': return mover(shift ? total : 0)
      case 'home': return mover(0)
      case 'end': return mover(total)
      case 'f': return this.buscando = true
      case 'escape': case 'left':
        if (this.filtro) { this.filtro = ''; return mover(0) }
        if (!this.servicio) return false
        this.servicio = ''
        this.cursor = this.anterior
        return true
      case 'return': case 'right':
        if (!this.enServicios() || !servicios[this.cursor]) return !this.elegida()
        this.servicio = servicios[this.cursor].titulo
        this.anterior = this.cursor
        this.cursor = 0
        return true
    }
    return sequence === '/' ? this.buscando = true : false
  }

  pintar(columnas: number, alto: number, aviso = '') {
    const lineas: string[] = [], enServicios = this.enServicios(), lista = this.lista()
    let foco = 0, grupo: string | undefined
    const fila = (i: number, suGrupo: string | undefined, texto: string) => {
      if (suGrupo !== undefined && suGrupo !== grupo) lineas.push('    ' + suGrupo)
      grupo = suGrupo
      if (i === this.cursor) foco = lineas.length
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + texto)
    }
    if (enServicios) {
      const ancho = Math.max(0, ...servicios.map(s => Bun.stringWidth(s.titulo))) + 3
      servicios.forEach((s, i) => fila(i, s.grupo, rellenar(s.titulo, ancho) + String(de(s.titulo).length).padStart(2)))
    } else {
      lista.forEach((a, i) => fila(i, !this.servicio ? undefined : a.pieza.sobre ? 'sobre ' + a.grupo : 'de cero', a.pieza.titulo))
      if (!lista.length) lineas.push('  ninguna')
    }
    const s = servicios[this.cursor], a = lista[this.cursor], busca = this.buscando || !!this.filtro
    const ficha = (n: number) => enServicios ? s ? fichaServicio(s, n) : [] : a ? fichaAccion(a, n) : []
    const cuerpo = conFicha(lineas, foco, columnas, alto ? alto - (busca ? 10 : 8) : Infinity, ficha, aviso ? 2 : 0)
    const teclas = enServicios ? 'enter abrir · f buscar en todas · esc inicio · q salir'
      : `enter abrir · l leer · e editar · ${this.servicio ? 'f buscar · esc volver' : 'esc quitar el filtro · q salir'}`
    const texto = cabecera('acciones', '011  ACCIONES · ' + (this.servicio || 'por servicio'), contexto, { columnas, alto, dentro: !!this.servicio }) + cuerpo.join('\n')
      + (busca ? `\n\n  f ${this.filtro}${this.buscando ? '▏' : ''}` : '') + '\n\n' + pie(teclas, alto ? columnas : Infinity) + (aviso && `\n\n  ${aviso}`)
    return alto ? texto.split('\n').map(l => cortar(l, columnas)).join('\n') : texto
  }
}
