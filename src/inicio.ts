// =============================================================================
// [UI] 000 Y 013 · INICIO Y AYUDA
// Logo, lema, línea de contexto y el menú, en el orden en que se trabaja. Cada
// entrada dice qué es, cómo está ahora y su atajo.
// =============================================================================

import { amarillo, fuerte, gris } from './color'
import teclas from './teclas.txt' with { type: 'text' }
import menu from './menu.json'
import { serviciosPieza } from './buscar'
import { buscarPieza, calculos, piezas, programa, recetasDeSerie, serviciosNube, tarifas, todas, esCalculo } from './catalogo'
import { cuentaCorta, si } from './contextos'
import { ancho, cabecera, conFicha, cortar, encabezar, enPares, partir, pie, rellenar, type Pares } from './dibujo'
import { cuando, hechos, leerEjecuciones, type Ejecucion } from './ejecucion'
import { contextoActual, lineaActual, lineaReal } from './linea'
import { anchoLogo, logo, segundos } from './logo'
import { loSabido, mirarNovedad, type Novedad } from './novedad'
import { hogar } from './opciones'
import { mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { nombres } from './pestanas'
import { contar } from './plano'
import { faltaPrograma } from './programa-nube'
import { version } from './version'
import { ordenDelSistema } from './vista-sistema'

export const vistas = ['inicio', ...nombres, 'ayuda']
const lema = 'el que lleva las nubes', numero = `nubeiro ${version}`
const parpadeo = 1200                     // milisegundos
const centrar = (s: string, n: number) => ' '.repeat(Math.max(0, Math.floor((n - ancho(s)) / 2))) + s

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

// Cómo está ahora cada entrada, y su ficha.
function estados(hecho: ReturnType<typeof loHecho>) {
  const recetas = recetasDeSerie(), modulos = recetas.map(r => r.modulo || 'sin módulo'), deLasPiezas = piezas.flatMap(serviciosPieza)
  const comprobables = todas.filter(r => !esCalculo(r) && r.comprobaciones?.length).length
  const actual = contextoActual(), falta = faltaPrograma()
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
    sistema: [['aws cli', falta ? 'falta: entra y pulsa i para instalarlo' : 'instalado'], ['nubeiro', version]],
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
  // La apertura del logo y el parpadeo del aviso son una vez por sesión.
  private static abierto = false
  private static avisado = false
  private pantalla?: Pantalla
  private novedad: Novedad = loSabido()
  private avisa = Infinity                // desde cuándo parpadea el aviso de versión nueva
  private cursor = 0
  private desde = Date.now()
  private abre: boolean
  private hecho = loHecho(leerEjecuciones())

  constructor(animar = false) {
    this.abre = animar && !VistaInicio.abierto && !process.env.NO_COLOR && process.env.TERM !== 'dumb'
    if (animar) VistaInicio.abierto = true
  }

  get animando() { return this.abre || Date.now() - this.avisa < parpadeo }

  // La versión nueva se pregunta aparte, y solo si lo sabido es viejo: el inicio no espera
  // a la red. Pintando una vez no se pregunta.
  cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    if (pantalla) void mirarNovedad().then(n => { this.novedad = n; pantalla.repintar() })
  }

  // El aviso aparece, se apaga y vuelve dos veces, y se queda. Apagado deja su hueco.
  private aviso() {
    const { hay, version } = this.novedad
    if (!hay) return
    if (!VistaInicio.avisado && !this.abre && this.pantalla) {
      VistaInicio.avisado = true
      this.avisa = Date.now()
    }
    const pasa = Date.now() - this.avisa
    return pasa >= 0 && pasa < parpadeo && Math.floor(pasa / 300) % 2 ? '' : fuerte(amarillo(`▲ nueva versión ${version}`)) + gris(' · u actualizar · n novedades')
  }

  private async lanzar(que: string) {
    const r = await ordenDelSistema(this.pantalla!, que)
    if (r) return r
    this.novedad = loSabido()
    this.cargar(this.pantalla)
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const movido = mover(this.cursor, menu.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.name === 'q' || t.name === 'escape') return { salir: true as const }
    if (t.name === 'return' || t.name === 'right') return { ir: menu[this.cursor].vista }
    if (['u', 'n'].includes(t.name) && !t.shift) return this.novedad.hay && this.pantalla ? this.lanzar(t.name === 'u' ? 'actualizar' : 'novedades') : undefined
    const entrada = t.shift ? undefined : menu.find(e => e.atajo === t.name)
    return entrada && { ir: entrada.vista }
  }

  pintar(columnas: number, alto: number) {
    const grande = !alto || alto >= 30, { estado, fichas, falta } = estados(this.hecho), linea = (lineaReal() ? amarillo : gris)(lineaActual() || 'mirando el contexto…')
    const avisos = falta ? [amarillo(`falta ${programa} cli · s para instalarlo`)] : []
    const fase = this.abre ? Math.min(1, (Date.now() - this.desde) / 1000 / segundos) : 1
    this.abre &&= fase < 1
    const nueva = this.aviso()
    if (nueva !== undefined) avisos.push(nueva)
    if (nueva !== undefined && !falta) estado.sistema = `hay ${this.novedad.version}`
    const arriba: string[] = []
    if (grande) {
      const margen = ' '.repeat(Math.max(0, Math.floor((columnas - anchoLogo) / 2)))
      // El logo se asienta antes de que salgan el lema y el contexto: dejan su
      // hueco y el menú no se mueve.
      arriba.push(...logo(fase * segundos).map(l => l && margen + l), '',
        ...[lema, linea, ...avisos].map(l => this.abre ? '' : centrar(l, columnas)))
    } else arriba.push(cabecera('inicio', '', { linea: lineaActual() || 'mirando el contexto…', columnas, alto, dentro: true }).split('\n')[0], ...avisos.map(a => ('  ' + a).trimEnd()))
    const lineas: string[] = [], anchoEstado = Math.max(...Object.values(estado).map(e => Math.min(20, ancho(e))))
    let foco = 0
    menu.forEach((e, i) => {
      if (e.seccion !== menu[i - 1]?.seccion) lineas.push('  ' + gris(e.seccion))
      if (i === this.cursor) foco = lineas.length
      lineas.push(`  ${this.cursor === i ? '▸ ' : '  '}${gris(e.atajo)}  ${rellenar(e.titulo, 14)}${rellenar((e.vista === 'sistema' && avisos.length ? amarillo : (s: string) => s)(cortar(estado[e.vista], 20)), anchoEstado)}`)
    })
    const entrada = menu[this.cursor], pares = fichas[entrada.vista] ?? []
    const cuerpo = conFicha(lineas, foco, columnas, alto ? alto - (grande ? 13 : 5) - avisos.length : Infinity,
      n => [...encabezar(entrada.titulo, '', n), ...partir(entrada.que.toLowerCase(), n), ...pares.length ? ['', ...enPares(pares, n)] : []])
    const guia = 'j/k mover · enter abrir · tab vistas · ? ayuda · q salir'
    return [...arriba, '', ...cuerpo, '', ...grande ? [centrar(gris(guia), columnas), centrar(gris(numero), columnas)] : ['  ' + gris(guia), '  ' + gris(`${numero} · ${lema}`)]].join('\n')
  }
}

export class VistaAyuda implements Vista {
  readonly nombre = 'ayuda'
  private desde = 0
  private caben = Infinity
  // Cada tecla en claro, y lo que hace en gris.
  private lineas = teclas.trimEnd().split('\n').map(l => l.startsWith('    ') ? l.slice(0, 29) + gris(l.slice(29)) : gris(l))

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
    return ['', `  ${amarillo('//')} 013  AYUDA`, '', ...this.lineas.slice(this.desde, hasta), ...corta ? ['  ' + gris('…')] : [], '',
      pie((corta ? 'j/k mover · espacio página · ' : '') + 'esc volver · q salir', alto ? columnas : Infinity)].join('\n')
  }
}
