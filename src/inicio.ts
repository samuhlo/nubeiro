// =============================================================================
// [UI] 000 Y 013 · INICIO Y AYUDA
// Logo, lema, línea de contexto y el menú, en el orden en que se trabaja. Cada
// entrada dice qué es, cómo está ahora y su atajo.
// =============================================================================

import marca from '../internal/marca/testdata/chuvia.txt' with { type: 'text' }
import teclas from './teclas.txt' with { type: 'text' }
import version from '../VERSION' with { type: 'text' }
import menu from './menu.json'
import { serviciosPieza } from './buscar'
import { buscarPieza, calculos, piezas, programa, recetasDeSerie, serviciosNube, tarifas, todas, esCalculo } from './catalogo'
import { cuentaCorta, si } from './contextos'
import { ancho, cabecera, conFicha, cortar, partir, pie, rellenar } from './dibujo'
import { cuando, hechos, leerEjecuciones, type Ejecucion } from './ejecucion'
import { contextoActual, lineaActual } from './linea'
import { hogar } from './opciones'
import { mover, type Tecla, type Vista } from './pantalla'
import { nombres } from './pestanas'
import { contar } from './plano'

export const vistas = ['inicio', ...nombres, 'ayuda']
const fotogramas = marca.trimEnd().split(/^t=[\d.]+\n/m).slice(1).map(s => s.split('\n').slice(0, 6))
const lema = 'el que lleva las nubes', numero = `nubeiro ${version.trim()}`
const segundosDelLogo = 2.4
const centrar = (s: string, n: number) => ' '.repeat(Math.max(0, Math.floor((n - ancho(s)) / 2))) + s
type Pares = [clave: string, valor: string][]

// «VPC 4 · EC2 6»: cuántos hay de cada cosa, en el orden dado.
function cuentas(orden: string[], cosas: string[]) {
  return orden.map(k => [k, cosas.filter(c => c === k).length] as const).filter(([, n]) => n).map(([k, n]) => `${k} ${n}`).join(' · ')
}

const titulos = serviciosNube.map(s => s.titulo)

const sigue = (e: Ejecucion) => ['a medias', 'en marcha'].includes(e.estado)

// Lo último que se hizo, para acordarse: cada receta y cada acción una vez.
function loHecho(ejs: Ejecucion[]) {
  const pares = (clave: string, valores: string[]): Pares => valores.slice(0, 3).map((v, i) => [i ? '' : clave, v])
  const distintas = ejs.filter((e, i) => ejs.findIndex(x => x.receta === e.receta) === i), medias = ejs.filter(sigue)
  const ultimas = (accion: boolean) => pares('lo último', distintas.filter(e => !!buscarPieza(e.receta) === accion).map(e => `${e.titulo} · ${cuando(e.inicio)}`))
  return {
    estado: medias.length ? `${medias.length} a medias` : ejs.length ? contar(ejs.length, 'hecha', 'hechas') : 'ninguna',
    recetas: ultimas(false), acciones: ultimas(true),
    ejecuciones: [
      ...pares('a medias', medias.map(e => `${e.numero} ${e.titulo} · ${hechos(e)} de ${e.pasos.length}`)),
      ...pares('últimas', ejs.length ? ejs.map(e => `${e.numero} ${e.titulo} · ${cuando(e.inicio)} · ${e.estado}`) : ['todavía ninguna']),
    ],
  }
}

// Cómo está ahora cada entrada, y su ficha. La versión nueva aún no sale: va con
// la actualización.
function estados(hecho: ReturnType<typeof loHecho>) {
  const recetas = recetasDeSerie(), modulos = recetas.map(r => r.modulo || 'sin módulo'), deLasPiezas = piezas.flatMap(serviciosPieza)
  const comprobables = todas.filter(r => !esCalculo(r) && r.comprobaciones?.length).length
  const actual = contextoActual(), falta = !Bun.which(programa)
  let opciones = 'no se leen', deOpciones: Pares = []
  try { [opciones, deOpciones] = resumirOpciones() } catch { /* lo dice la línea de contexto */ }
  const estado: Record<string, string> = {
    recetas: `${recetas.length} · ${contar(recetas.reduce((n, r) => n + r.variantes.length, 0), 'variante')}`,
    acciones: `${piezas.length} · ${contar(new Set(deLasPiezas).size, 'servicio')}`,
    calculadora: calculos.map(r => r.receta.replace(/^coste-/, '')).sort().join(' · '),
    explorar: actual?.c.region || 'sin conectar', comprobar: contar(comprobables, 'receta'), ejecuciones: hecho.estado,
    contexto: actual ? `${actual.c.nombre} · ${actual.s.estado.split(' · ')[0]}` : 'sin contextos', opciones, sistema: falta ? `falta ${programa} cli` : 'listo',
  }
  const fichas: Record<string, Pares> = {
    recetas: [...hecho.recetas, ['módulos', cuentas([...new Set(modulos)].sort(), modulos)], ['servicios', cuentas(titulos, recetas.flatMap(r => r.servicios))]],
    acciones: [...hecho.acciones, ['servicios', cuentas(titulos, deLasPiezas)]],
    calculadora: [['cálculos', calculos.map(r => r.titulo).join(' · ')], ['tarifas', tarifas.map(t => `${t.tarifa} · del ${t.fecha ?? ''}`).join(' · ')]],
    comprobar: [['se pueden', `${contar(comprobables, 'receta')}, y cualquier ejecución`]],
    ejecuciones: hecho.ejecuciones, opciones: deOpciones,
    sistema: [['aws cli', falta ? 'falta: entra y pulsa i para instalarlo' : 'instalado'], ['nubeiro', version.trim()]],
  }
  if (actual) {
    const { c, s } = actual
    fichas.contexto = [['actual', c.nombre], ['es', `${c.clase} · ${c.region}` + (si(c.real) ? ' · real' : '')], ['sesión', s.estado], ...s.cuenta ? [['cuenta', cuentaCorta(s.cuenta)]] as Pares : []]
    fichas.explorar = [['mira en', `${c.nombre} · ${c.region}`], ['cuándo', 'al entrar: el inicio no llama a la nube']]
  }
  return { estado, fichas, falta }
}

// Quién eres, cómo se llaman las cosas y con qué ia: las opciones de un vistazo.
function resumirOpciones(): [string, Pares] {
  const { nombre, perfil: p, prefs } = hogar(), { motor = '', modelo, esfuerzo } = prefs.ia ?? {}
  const con = prefs.agente?.trim() ? 'agente a mano' : motor || 'sin ia'
  const identidad = [nombre, `alumno ${p.alumno}`, p.nombre_completo, ...Object.entries(p.etiquetas).map(([k, v]) => `${k}=${v}`)].filter(Boolean).join(' · ')
  return [`${nombre} · ${con}`, [
    ['identidad', identidad], ...p.patrones?.vpc === undefined ? [] : [['nombres', `una vpc se llama ${p.patrones.vpc.replaceAll('{alumno}', p.alumno)}`]] as Pares,
    ['ia', con === motor ? [motor, modelo, esfuerzo].filter(Boolean).join(' · ') : con],
  ]]
}

export class VistaInicio implements Vista {
  readonly nombre = 'inicio'
  private static abierto = false          // la apertura del logo es una vez por sesión
  private cursor = 0
  private desde = Date.now()
  private abre: boolean
  private hecho = loHecho(leerEjecuciones())

  constructor(animar = false) {
    this.abre = animar && !VistaInicio.abierto && !process.env.NO_COLOR && process.env.TERM !== 'dumb'
    if (animar) VistaInicio.abierto = true
  }

  get animando() { return this.abre }

  tecla(t: Tecla) {
    const movido = mover(this.cursor, menu.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.name === 'q' || t.name === 'escape') return { salir: true as const }
    if (t.name === 'return' || t.name === 'right') return { ir: menu[this.cursor].vista }
    const entrada = t.shift ? undefined : menu.find(e => e.atajo === t.name)
    return entrada && { ir: entrada.vista }
  }

  pintar(columnas: number, alto: number) {
    const grande = !alto || alto >= 30, { estado, fichas, falta } = estados(this.hecho), linea = lineaActual() || 'mirando el contexto…'
    const aviso = falta ? `falta ${programa} cli · s para instalarlo` : ''
    const fase = this.abre ? Math.min(1, (Date.now() - this.desde) / 1000 / segundosDelLogo) : 1
    this.abre &&= fase < 1
    const arriba: string[] = []
    if (grande) {
      const margen = ' '.repeat(Math.max(0, Math.floor((columnas - 45) / 2)))
      // El logo se asienta antes de que salgan el lema y el contexto: dejan su
      // hueco y el menú no se mueve.
      arriba.push(...fotogramas[Math.floor(fase * (fotogramas.length - 1))].map(l => l && margen + l), '',
        ...[lema, linea, ...aviso ? [aviso] : []].map(l => this.abre ? '' : centrar(l, columnas)))
    } else arriba.push(cabecera('inicio', '', { linea, columnas, alto, dentro: true }).split('\n')[0], ...aviso ? ['  ' + aviso] : [])
    const lineas: string[] = [], anchoEstado = Math.max(...Object.values(estado).map(e => Math.min(20, ancho(e))))
    let foco = 0
    menu.forEach((e, i) => {
      if (e.seccion !== menu[i - 1]?.seccion) lineas.push('  ' + e.seccion)
      if (i === this.cursor) foco = lineas.length
      lineas.push(`  ${this.cursor === i ? '▸ ' : '  '}${e.atajo}  ${rellenar(e.titulo, 14)}${rellenar(cortar(estado[e.vista], 20), anchoEstado)}`)
    })
    const entrada = menu[this.cursor], pares = fichas[entrada.vista] ?? []
    const cuerpo = conFicha(lineas, foco, columnas, alto ? alto - (grande ? 13 : 5) - (aviso ? 1 : 0) : Infinity,
      n => [...partir(entrada.titulo.toUpperCase(), n), ...partir(entrada.que.toLowerCase(), n), ...pares.length ? ['', ...enPares(pares, n)] : []])
    const guia = 'j/k mover · enter abrir · tab vistas · ? ayuda · q salir'
    return [...arriba, '', ...cuerpo, '', ...grande ? [centrar(guia, columnas), centrar(numero, columnas)] : ['  ' + guia, `  ${numero} · ${lema}`]].join('\n')
  }
}

// Líneas «clave   valor», con el valor alineado si sigue debajo.
function enPares(pares: Pares, n: number) {
  const clave = Math.max(...pares.map(([k]) => ancho(k))) + 2
  return pares.flatMap(([k, v]) => v.trim() ? partir(v, Math.max(n - clave, 10)).map((l, i) => rellenar(i ? '' : k, clave) + l) : [])
}

export class VistaAyuda implements Vista {
  readonly nombre = 'ayuda'
  private desde = 0
  private caben = Infinity
  private lineas = teclas.trimEnd().split('\n')

  tecla({ name, sequence, shift }: Tecla) {
    const ir = (n: number) => { this.desde = Math.max(0, Math.min(n, this.lineas.length - this.caben)) }
    if (sequence === '?') return { volver: true as const }
    switch (name) {
      case 'j': case 'down': return ir(this.desde + 1)
      case 'k': case 'up': return ir(this.desde - 1)
      case 'space': case 'pagedown': return ir(this.desde + this.caben)
      case 'pageup': return ir(this.desde - this.caben)
      case 'g': return ir(shift ? Infinity : 0)
      case 'q': return { salir: true as const }
      case 'escape': case 'left': return { volver: true as const }
    }
  }

  pintar(columnas: number, alto: number) {
    this.caben = alto ? Math.max(5, alto - 7) : this.lineas.length
    const hasta = this.desde + this.caben, corta = hasta < this.lineas.length || this.desde > 0
    return ['', '  // 013  AYUDA', '', ...this.lineas.slice(this.desde, hasta), ...corta ? ['  …'] : [], '',
      pie((corta ? 'j/k mover · espacio página · ' : '') + 'esc volver · q salir', alto ? columnas : Infinity)].join('\n')
  }
}
