// =============================================================================
// [UI] 005 Y 006 · EJECUCIÓN
// La ejecución corre aparte y la vista pinta por dónde va. Un fallo, una pausa o
// un paso a mano la paran y ofrecen cómo seguir; al terminar, lo creado.
// =============================================================================

import { join } from 'node:path'
import { buscarRecurso, nubePropia, type Paso } from './catalogo'
import { amarillo, gris } from './color'
import { ancho, cabecera, enSuColor, partir, pie, pintarFilas, rellenar } from './dibujo'
import { carpetaDe, hechos, resumenDe, saltarPaso, terminado, type Ejecucion } from './ejecucion'
import { hayPrograma } from './lanzar'
import { ErrorPaso, Parada, Pausa, type Evento } from './motor'
import { hogar } from './opciones'
import { duracion } from './orden'
import { escribir, girando, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import type { PasoPlan } from './plan'
import type { Abierta } from './vista-receta'

export const verSiempre = () => hogar().prefs.ver_ordenes === 'siempre'
const tiempo = (ms: number) => ms < 60_000 ? `${Math.floor(ms / 1000)} s` : ms < 3_600_000 ? `${Math.floor(ms / 60_000)} min` : duracion(ms)

// -----------------------------------------------------------------------------
// 005 · EJECUTANDO
// -----------------------------------------------------------------------------

// Lo que la vista apunta de un paso. Cómo ha quedado lo dice la ejecución.
interface Marcha { texto: string; dicho: string[]; ordenes: string[]; inicio?: number; fin?: number }

export class VistaEjecutando implements Vista {
  readonly nombre = 'receta'
  private pantalla?: Pantalla
  private marchas: Map<string, Marcha>
  private corre = ''                    // el paso que se está haciendo
  private termino = false
  private parar = false
  private error?: Error
  private todas = verSiempre()
  private explica = false
  private entero = false                // la orden y el error enteros del fallo
  private cursor = 0
  private borrar = false                // se está escribiendo el número para deshacer
  private entrada = ''
  private cerrada = false
  private inicio = Date.now()

  constructor(private r: Abierta, private ej: Ejecucion, private plan: PasoPlan[]) {
    this.marchas = new Map(ej.pasos.map(p => [p.id, { texto: p.estado === 'saltado' ? 'no se hace' : '', dicho: [], ordenes: p.tramos.flatMap(t => t.ordenes) }]))
  }

  get animando() { return !this.termino }
  get pausable() { return !this.termino }
  get escribiendo() { return this.borrar }

  cargar(pantalla: Pantalla) {
    this.pantalla = pantalla
    this.arrancar()
  }

  // Si la terminal se cierra, la ejecución se para como con una pausa.
  cerrar() { this.parar = this.cerrada = true }

  // Vuelve a arrancar si la cuenta sigue siendo la suya; si no, dice por qué no.
  async seguir(antes = () => {}): Promise<Respuesta | undefined> {
    try {
      await this.r.comprobarCuenta(this.ej)
      if (this.cerrada) return
      antes()
    } catch (e) { return { aviso: (e as Error).message } }
    this.arrancar()
  }

  private arrancar() {
    this.error = undefined
    this.termino = this.parar = false
    void this.r.ejecutar(this.ej, { avisar: e => this.evento(e), pausa: () => this.parar }).then(
      () => this.pantalla?.responder(this, { cambiar: new VistaHecho(this.r, this.ej, this.plan, Date.now() - this.inicio) }),
      e => { this.error = e },
    ).finally(() => {
      this.termino = true
      this.pantalla?.repintar()
    })
  }

  private marcha(paso: string) {
    if (!this.marchas.has(paso)) this.marchas.set(paso, { texto: '', dicho: [], ordenes: [] })
    return this.marchas.get(paso)!
  }

  private evento({ tipo, paso, texto = '', orden = '' }: Evento) {
    const m = this.marcha(paso)
    switch (tipo) {
      case 'empieza':
        this.corre = paso
        m.inicio = Date.now()
        m.fin = undefined
        return
      case 'orden': m.ordenes.push(orden); return
      case 'esperando': m.texto = texto || 'esperando'; return
      // Lo que dice una orden lanzada dentro de una máquina trae varias líneas.
      case 'hecho': [m.texto, ...m.dicho] = texto.replace(/\n+$/, '').split('\n'); break
      case 'reutilizado':
        m.texto = (texto && texto + ' · ') + 'ya existe · se reutiliza'
        m.dicho = []
        break
      case 'saltado': m.texto = 'no se hace'; break
      case 'a mano': m.texto = 'a mano'; break
      case 'fallado': m.texto = texto
    }
    m.fin = Date.now()
  }

  private get fallo() { return this.error instanceof ErrorPaso ? this.error : undefined }

  private opciones() {
    const cambia = this.fallo?.fallo.arreglo?.cambia
    return [
      ...cambia ? [{ texto: `cambiar ${this.r.form.valor(cambia)?.titulo ?? cambia} y reintentar`, tecla: 't' }] : [],
      { texto: 'reintentar igual', tecla: 'r' }, { texto: 'saltar este paso', tecla: 's' }, { texto: 'ver la orden y el error entero', tecla: 'v' },
      { texto: 'guardar y salir', tecla: 'q' }, { texto: 'deshacer lo creado', tecla: 'd' },
    ]
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (!this.termino) return this.enMarcha(t)
    if (this.borrar) return this.confirmar(t)
    const { fallo } = this
    if (fallo) {
      const movido = mover(this.cursor, this.opciones().length, t)
      if (movido !== undefined) { this.cursor = movido; return }
    }
    const tecla = t.name === 'return' && fallo ? this.opciones()[this.cursor].tecla : t.shift ? '' : t.name
    if (['q', 'escape'].includes(tecla)) return { salir: true }
    // Un fallo que no es de ningún paso no se arregla desde aquí.
    if (!fallo && !(this.error instanceof Pausa || this.error instanceof Parada)) return
    const cambia = fallo?.fallo.arreglo?.cambia
    switch (tecla) {
      case 't': return cambia ? { abrir: new VistaCorregir(this.r, cambia, this) } : undefined
      case 'r': case 'x': return this.seguir()
      case 's':
        return fallo && this.seguir(() => {
          saltarPaso(this.ej, fallo.paso)
          this.marcha(fallo.paso).texto = 'saltado'
        })
      case 'v': this.entero = !this.entero; return
      case 'd':
        this.borrar = true
        this.entrada = ''
    }
  }

  private async confirmar(t: Tecla): Promise<Respuesta | undefined> {
    if (t.name === 'escape') this.borrar = false
    if (!['escape', 'return'].includes(t.name)) this.entrada = escribir(this.entrada, t)
    if (t.name !== 'return') return
    this.borrar = false
    const { numero } = this.ej
    if (this.entrada.trim() !== numero) return { aviso: `no se ha escrito ${numero}; no se borra nada` }
    try { await this.r.comprobarCuenta(this.ej) } catch (e) { return { aviso: (e as Error).message } }
    if (!this.cerrada) return { cambiar: new VistaLimpiando(this.r, this.ej) }
  }

  private enMarcha(t: Tecla): Respuesta | undefined {
    if (t.ctrl) {
      this.parar = true
      return { aviso: 'se para al acabar lo que está haciendo; no se corta ninguna orden' }
    }
    if (t.name === 'v') this.todas = !this.todas
    if (t.sequence === '?') this.explica = !this.explica
  }

  pintar(columnas: number, alto: number) {
    const { ej, plan, error } = this, { numero } = ej, titulo = `005  EJECUTANDO · ${this.r.form.receta.titulo} · ejecución ${numero}`
    return cabecera('receta', titulo, { ...this.r.donde, columnas, alto }) + this.pasos().join('\n') + '\n\n' + (
      error instanceof ErrorPaso ? this.pintarFallo(error)
        : error instanceof Parada && error.manual ? this.pintarParada(error)
          : error instanceof Pausa || error instanceof Parada ? `  pausada · ejecución ${numero} guardada · x sigue · d deshacer · q salir`
            : error ? '  ' + amarillo('✗ ' + error.message)
              : pie(`${this.hechos()} de ${plan.length} · si algo falla no se borra nada · v ver órdenes · ? explica · ctrl+c pausa`, alto ? columnas : Infinity)
    ) + (this.borrar ? `\n\n  ${amarillo(`escribe ${numero} para borrar:`)} ${this.entrada}▏` : '')
  }

  private hechos() { return this.plan.filter(p => p.id !== this.corre && terminado(this.estado(p.id))).length }
  // Si falla un tramo, en la ejecución su paso sigue pendiente.
  private estado(id: string) { return this.fallo?.paso === id ? 'fallado' : this.ej.pasos.find(p => p.id === id)?.estado ?? 'pendiente' }

  private pasos() {
    const ahora = Date.now()
    return pintarPasos(this.plan, new Map(this.plan.map(({ id }) => {
      const { inicio, fin, ...m } = this.marcha(id), estado = this.estado(id)
      const marca = this.corre === id && !fin ? girando(ahora) : { hecho: '✓', reutilizado: '✓', fallado: '✗' }[estado as string] ?? '·'
      return [id, { ...m, marca, tiempo: inicio ? tiempo((fin ?? ahora) - inicio) : '' }]
    })), this.todas, this.explica)
  }

  private pintarFallo({ paso, fallo: { codigo, claro, orden = '', mensaje } }: ErrorPaso) {
    const opciones = this.opciones(), titulo = this.plan.find(p => p.id === paso)?.titulo ?? paso
    return [
      `  ${amarillo(`✗ ${titulo}`)}   ${claro}`, '    ' + gris([codigo, orden.trim().split(/\s+/).slice(0, 3).join(' ')].filter(Boolean).join(' · ')),
      ...this.entero ? [...orden ? ['    ' + gris('$ ' + orden)] : [], ...mensaje ? ['    ' + gris(mensaje)] : []] : [],
      '', `  lo creado se queda como está · ejecución ${this.ej.numero} guardada`, '',
      ...opciones.map((o, i) => `  ${i === this.cursor ? '▸ ' : '  '}${rellenar(o.texto, 34)}${gris(o.tecla)}`),
    ].join('\n')
  }

  private pintarParada({ titulo, manual, sugiere }: Parada) {
    return [
      '  ' + amarillo('a mano · ' + titulo), ...partir(manual, 70).map(l => '    ' + l),
      // Entera en su línea, sin partir: es para copiarla.
      ...sugiere ? ['', '    ' + amarillo('$ ' + sugiere)] : [],
      '', `  ejecución ${this.ej.numero} guardada · x hecho, sigue · d deshacer · q salir`,
    ].join('\n')
  }
}

export interface PasoPintado { marca: string; texto: string; dicho?: string[]; ordenes: string[]; tiempo?: string }

export function pintarPasos(plan: PasoPlan[], pasos: Map<string, PasoPintado>, conOrdenes: boolean, conExplica: boolean) {
  const suyos = plan.map((p): PasoPintado => pasos.get(p.id) ?? { marca: '·', texto: '', ordenes: [] })
  const titulos = Math.max(0, ...plan.map(p => ancho(p.titulo))) + 3, textos = Math.max(0, ...suyos.map(p => ancho(p.texto))) + 3
  return plan.flatMap((p, i) => {
    const { marca, texto, dicho = [], ordenes, tiempo = '' } = suyos[i]
    return [
      `  ${['✓', '·', '✗'].includes(marca) ? enSuColor(marca) : amarillo(marca)} ${rellenar(marca === '·' && texto !== 'a mano' ? gris(p.titulo) : p.titulo, titulos)}${rellenar(texto, textos)}${gris(tiempo)}`,
      ...conExplica && p.explica ? partir(p.explica.trim().toLowerCase(), 70).map(l => '      ' + l) : [],
      ...dicho.map(l => ('      ' + l).trimEnd()), ...conOrdenes ? ordenes.map(o => '      ' + gris('$ ' + o)) : [],
    ]
  })
}

// Abre una página de la consola de la nube en el navegador.
export function abrirEnlace(enlace: string): Respuesta | undefined {
  if (!enlace) return { aviso: 'no hay página de la consola para esto' }
  const programa = process.platform === 'darwin' ? 'open' : 'xdg-open'
  if (!hayPrograma(programa)) return { aviso: `exec: "${programa}": executable file not found in $PATH` }
  Bun.spawn([programa, enlace], { stdin: 'ignore', stdout: 'ignore', stderr: 'ignore', env: process.env }).unref()
}

// Abre en el visor las órdenes lanzadas por una ejecución.
export async function verOrdenes(ej: Ejecucion, pantalla?: Pantalla): Promise<Respuesta | undefined> {
  const visor = process.env.PAGER || 'less', ruta = join(carpetaDe(ej), 'ordenes.sh')
  if (!hayPrograma(visor)) return { aviso: `no se puede abrir «${visor}»; las órdenes están en ${ruta}` }
  await pantalla?.soltar([visor, ruta])
}

// Cambia el valor que propone el arreglo y sigue la ejecución.
class VistaCorregir implements Vista {
  readonly nombre = 'receta'
  readonly escribiendo = true
  private titulo: string
  private entrada: string

  constructor(private r: Abierta, private valor: string, private sigue: VistaEjecutando) {
    const v = r.form.valor(valor)
    this.titulo = v?.titulo ?? valor
    this.entrada = v?.texto ?? ''
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (t.name === 'escape') return { volver: true }
    if (t.name !== 'return') { this.entrada = escribir(this.entrada, t); return }
    try { this.r.form.cambiar(this.valor, this.entrada) }
    catch (e) { return { aviso: (e as Error).message } }
    return this.sigue.seguir().then(r => ({ ...r, volver: true }))
  }

  pintar(columnas: number, alto: number) {
    return cabecera('receta', '005  EJECUTANDO · cambiar ' + this.titulo, { ...this.r.donde, columnas, alto })
      + `  ▸ ${rellenar(this.titulo, 18)}${this.entrada}▏\n\n` + pie('enter cambiar y seguir · esc volver', alto ? columnas : Infinity)
  }
}

// -----------------------------------------------------------------------------
// 010 · LIMPIAR
// -----------------------------------------------------------------------------

export class VistaLimpiando implements Vista {
  readonly nombre = 'receta'
  private lineas: string[] = []
  private listo = false
  private parar = false
  private error = ''

  constructor(private r: Abierta, private ej: Ejecucion) {}

  cargar({ repintar }: Pantalla) {
    const avisar = ({ tipo, titulo, orden }: Evento) => {
      this.lineas.push(tipo === 'borrado' ? `✓ ${titulo} borrado` : gris(`· ${titulo} · ${orden}`))
      repintar()
    }
    void this.r.deshacer(this.ej, { avisar, pausa: () => this.parar }).catch(e => { this.error = (e as Error).message }).finally(() => {
      this.listo = true
      repintar()
    })
  }

  // Si la terminal se cierra, acaba la orden en curso, la apunta y no borra más.
  cerrar() { this.parar = true }

  tecla({ name }: Tecla): Respuesta | undefined {
    if (!this.listo) return
    if (name === 'q') return { salir: true }
    if (['escape', 'left', 'return'].includes(name)) return { ir: 'inicio' }
  }

  pintar(columnas: number, alto: number) {
    const { numero } = this.ej
    const fin = this.error ? ['  ' + amarillo(`✗ ${this.error}`), `  lo borrado queda apuntado · sigue con: nubeiro limpiar ${numero}`] : [this.listo ? `  ✓ limpiada · ejecución ${numero}` : '  ' + gris('borrando…')]
    return cabecera('receta', `010  LIMPIAR · ejecución ${numero} · ${this.r.form.receta.titulo}`, { ...this.r.donde, columnas, alto })
      + [...this.lineas.map(l => '  ' + l), '', ...fin, ''].join('\n') + '\n' + pie('esc inicio · q salir', alto ? columnas : Infinity)
  }
}

// -----------------------------------------------------------------------------
// 006 · HECHO
// -----------------------------------------------------------------------------

export class VistaHecho implements Vista {
  readonly nombre = 'receta'
  private pantalla?: Pantalla
  private creados: { id: string; titulo: string; ids: string; enlace: string; ordenes: string[] }[]
  private cursor = 0
  private todas = verSiempre()
  private vistas = new Set<number>()

  constructor(private r: Abierta, private ej: Ejecucion, plan: PasoPlan[], private dura: number) {
    this.creados = plan.flatMap(({ id, titulo }) => {
      const paso = ej.pasos.find(p => p.id === id)
      const ids = paso && ['hecho', 'reutilizado'].includes(paso.estado) ? resumenDe(paso) : ''
      return ids ? [{ id, titulo, ids, enlace: enlaceConsola(r.form.receta.pasos, ej, id), ordenes: paso!.tramos.flatMap(t => t.ordenes) }] : []
    })
  }

  cargar(pantalla: Pantalla) { this.pantalla = pantalla }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const movido = mover(this.cursor, this.creados.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'v':
        if (t.shift) this.todas = !this.todas
        else if (!this.vistas.delete(this.cursor)) this.vistas.add(this.cursor)
        return
      case 'return': return this.creados.length ? abrirEnlace(this.creados[this.cursor].enlace) : undefined
      case 'c':
        this.pantalla?.copiar(this.creados.map(c => `${c.titulo}: ${c.ids}`).join('\n'))
        return { aviso: 'ids copiados' }
      case 'o': return verOrdenes(this.ej, this.pantalla)
      case 'x': case 'm': return { aviso: 'todavía no está' }
    }
  }

  pintar(columnas: number, alto: number) {
    const { ej, creados } = this
    const filas = creados.map((c, i) => ({
      clave: c.titulo, valor: c.ids, estado: c.enlace && '↗', debajo: this.todas || this.vistas.has(i) ? c.ordenes.map(o => '$ ' + o) : [],
    }))
    return cabecera('receta', `006  HECHO · ${hechos(ej)} de ${ej.pasos.length} · ${tiempo(this.dura)}`, { ...this.r.donde, columnas, alto })
      + ['  ' + gris('para las capturas'), ...pintarFilas(filas, this.cursor), ''].join('\n') + '\n'
      + pie('enter abrir en la consola · v ver órdenes · x explorar · c copiar ids · m informe · o órdenes · esc inicio', alto ? columnas : Infinity)
  }
}

// La página de la consola de lo que creó un paso: la base del proveedor y la del
// tipo de recurso que dice «consola», con su id.
function enlaceConsola(pasos: Paso[], ej: Ejecucion, id: string) {
  const { consola: tipo } = pasos.find(p => p.id === id) ?? {}, paso = ej.pasos.find(p => p.id === id), creado = paso?.tramos[0]?.resumen
  const pagina = tipo && buscarRecurso(tipo)?.consola
  if (!pagina || !creado) return ''
  const datos: Record<string, string> = { region: paso.region || ej.region, id: creado, cuenta: ej.cuenta ?? '' }
  return (nubePropia.consola + pagina).replace(/\{(region|id|cuenta)\}/g, (_, k) => datos[k])
}
