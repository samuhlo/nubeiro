// =============================================================================
// [UI] 007 · EXPLORAR
// Lo que hay en la cuenta: los tipos con cuántos hay, la lista de un tipo y un
// recurso con sus campos y lo relacionado. «→» salta al recurso relacionado sin
// copiar ids, y desde uno se actúa: sus acciones, etiquetas, entrar y borrar.
// =============================================================================

import { coincide } from './buscar'
import { buscarRecurso, comparar, piezas, regiones, serviciosNube } from './catalogo'
import { amarillo, gris } from './color'
import { prepararHogar } from './configuracion'
import { si } from './contextos'
import { ancho, cabecera, conFicha, cortar, encabezar, partir, pie, pintarFilas, rellenar, ventana } from './dibujo'
import { dejarEntrar, prepararAcceso } from './entrar'
import { Explorador, leerEtiqueta, llamarse, type Detalle, type Lista, type TipoResumen } from './explorar'
import { hayPrograma } from './lanzar'
import { hogar } from './opciones'
import { mostrar } from './orden'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { buscarTrabajo, lineaDe } from './trabajo'
import { abrirEnlace, verSiempre } from './vista-ejecucion'
import { abrirValores } from './vista-receta'

const accionesDe = (tipo: string) => piezas.filter(p => p.sobre === tipo).sort((a, b) => comparar(a.titulo, b.titulo))

// Lo que comparten las tres vistas: la región que se mira y si solo se ven las mías.
class Exploracion {
  region = ''                   // vacía, la del contexto
  mias = false

  async abrir() {
    prepararHogar()
    const t = await buscarTrabajo(hogar().perfil, { region: this.region, exigirSesion: true })
    return { x: new Explorador(t), linea: lineaDe(t.c.nombre, t.c.region, t.s), real: si(t.c.real) }
  }
}

// Una vista que pregunta a la nube: pinta lo de antes hasta que llega lo nuevo, y lo
// que llega tarde de una pregunta anterior no cuenta.
abstract class Mirada {
  protected pantalla?: Pantalla
  private linea = ''
  private real = false
  protected error = ''
  protected cargado = false
  protected mirando: Promise<void> = Promise.resolve()
  private pregunta = 0

  constructor(protected ex: Exploracion) {}

  protected abstract mirar(x: Explorador): Promise<() => void>

  cargar(pantalla = this.pantalla) {
    this.pantalla = pantalla
    return this.mirando = this.preguntar()
  }

  private async preguntar() {
    const pregunta = ++this.pregunta
    let poner = () => {}, linea = '', real = false, error = ''
    try {
      const abierto = await this.ex.abrir()
      ;({ linea, real } = abierto)
      poner = await this.mirar(abierto.x)
    } catch (e) { error = (e as Error).message }
    if (pregunta !== this.pregunta) return
    this.linea = linea
    this.real = real
    this.error = error
    this.cargado = true
    poner()
  }

  // Para la cabecera: dónde se ha mirado o, si aún no se sabe, el contexto actual.
  protected get donde() { return this.linea ? { linea: this.linea, real: this.real } : {} }

  abstract tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined>

  // La tecla es para algo que aún no ha llegado: lo espera.
  protected alLlegar(t: Tecla) { return this.mirando.then(() => this.cargado ? this.tecla(t) : undefined) }

  protected otraVez(): Promise<undefined> {
    this.cargado = false
    return this.cargar().then(() => undefined)
  }

  // Algo ha podido cambiar en lo que se ha visto encima.
  alVolver() { return this.cargar() }
}

// -----------------------------------------------------------------------------
// TIPOS
// -----------------------------------------------------------------------------

export class VistaExplorar extends Mirada implements Vista {
  readonly nombre = 'explorar'
  private tipos: TipoResumen[] = []
  private region = ''
  private cursor = 0
  private filtro = ''
  private buscando = false
  private eligiendo?: number    // la región señalada, mientras se elige otra

  constructor() { super(new Exploracion()) }

  get escribiendo() { return this.buscando }

  protected async mirar(x: Explorador) {
    // Por servicio, en el orden del proveedor; dentro de cada uno, como venían.
    const orden = new Map(serviciosNube.map((s, i) => [s.titulo, i])), posicion = (t: TipoResumen) => orden.get(t.de) ?? Infinity
    const tipos = (await x.tipos()).sort((a, b) => posicion(a) === posicion(b) ? 0 : posicion(a) - posicion(b))
    return () => { this.tipos = tipos; this.region = x.region }
  }

  private lista() { return this.tipos.filter(t => !this.filtro || coincide([t.nombre, t.plural, t.titulo, t.resumen].join(' '), this.filtro)) }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (this.eligiendo !== undefined) return this.elegirRegion(t, this.eligiendo)
    if (this.buscando) {
      if (t.name === 'return' || t.name === 'escape') this.buscando = false
      this.filtro = t.name === 'escape' ? '' : escribir(this.filtro, t)
      this.cursor = 0
      return
    }
    const lista = this.lista(), movido = mover(this.cursor, lista.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.sequence === '/') { this.buscando = true; return }
    switch (t.shift ? t.name.toUpperCase() : t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'f': this.buscando = true; return
      case 'r': return this.otraVez()
      case 'R': this.eligiendo = Math.max(0, regiones.indexOf(this.region)); return
      case 'm':
        this.ex.mias = !this.ex.mias
        return { aviso: this.ex.mias ? 'solo las mías' : 'todas' }
      case 'return': case 'right': {
        if (!this.cargado) return this.alLlegar(t)
        const tipo = lista[this.cursor]
        return tipo && { abrir: new VistaLista(this.ex, tipo.nombre, tipo.plural) }
      }
    }
  }

  private elegirRegion(t: Tecla, cursor: number): Promise<undefined> | undefined {
    const movido = mover(cursor, regiones.length, t)
    if (movido !== undefined) { this.eligiendo = movido; return }
    if (!['escape', 'return'].includes(t.name)) return
    this.eligiendo = undefined
    if (t.name === 'escape') return
    this.ex.region = regiones[cursor]
    return this.otraVez()
  }

  pintar(columnas: number, alto: number, aviso = '') {
    const lista = this.lista(), titulos = Math.max(0, ...lista.map(t => ancho(t.plural))) + 3, busca = this.buscando || !!this.filtro, lineas: string[] = []
    let foco = 0, grupo: string | undefined
    lista.forEach((t, i) => {
      if ((t.de || t.grupo) !== grupo) lineas.push('    ' + gris(grupo = t.de || t.grupo))
      if (i === this.cursor) foco = lineas.length
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + rellenar(t.plural, titulos) + (t.error !== undefined ? amarillo('·') : t.cuenta || gris('0')))
    })
    const region = this.eligiendo === undefined ? [] : ['', '  región que se mira', ...regiones.map((r, i) => (i === this.eligiendo ? '    ▸ ' : '      ') + r)]
    const fijas = 9 + (busca ? 2 : 0) + region.length, elegido = lista[this.cursor]
    const cuerpo = lineas.length ? conFicha(lineas, foco, columnas, alto ? alto - fijas : Infinity, n => elegido ? fichaTipo(elegido, n) : [], aviso ? 2 : 0) : []
    const donde = [this.region, this.ex.mias && 'solo las mías'].filter(Boolean).join(' · ')
    return cabecera('explorar', '007  EXPLORAR' + (donde && ` · ${donde}`), { ...this.donde, columnas, alto }) + [
      ...!this.cargado ? ['  ' + gris('mirando la cuenta…')] : this.error ? ['  ' + amarillo('✗ ' + this.error)] : [], ...cuerpo, ...region,
      ...busca ? ['', `  ${amarillo('f')} ${this.filtro}`] : [], '', '  ' + gris('mías = creadas en una ejecución de nubeiro'), '',
    ].join('\n').trimEnd() + '\n' + pie('enter ver · f buscar · r refrescar · R región · m solo las mías · v ver órdenes · esc inicio · q salir', alto ? columnas : Infinity)
  }
}

// Qué es, cuántos hay y cuáles, quién lo contesta y qué se puede hacer con uno.
function fichaTipo(t: TipoResumen, n: number) {
  const hay = t.error !== undefined ? [gris('hay        ') + amarillo('no se puede mirar'), ...partir(t.error, n).map(gris)]
    : t.cuenta ? [gris('hay        ') + t.cuenta, ...partir(t.resumen, n).map(l => cortar(l, n))] : [gris('hay        ') + 'ninguno']
  const puede = accionesDe(t.nombre).flatMap(p => partir(p.titulo, n).map((l, i) => cortar(i ? '  ' + l : l, n)))
  return [...encabezar(t.plural, t.de, n), ...partir(t.queEs.toLowerCase(), n), '', ...hay, gris(`origen     [${t.servicio}]`), ...puede.length ? ['', gris('con uno se puede (enter, y luego a)'), ...puede] : []]
}

// -----------------------------------------------------------------------------
// LISTA DE UN TIPO
// -----------------------------------------------------------------------------

class VistaLista extends Mirada implements Vista {
  readonly nombre = 'explorar'
  private lista: Lista = { tipo: '', columnas: [], elementos: [], orden: '' }
  private cursor = 0
  private ver = verSiempre()

  constructor(ex: Exploracion, private tipo: string, private titulo: string) { super(ex) }

  protected async mirar(x: Explorador) {
    const lista = await x.lista(this.tipo)
    return () => {
      this.lista = lista
      this.error = lista.error ?? ''
      this.cursor = Math.min(this.cursor, Math.max(0, this.elementos().length - 1))
    }
  }

  private elementos() { return this.lista.elementos.filter(e => !this.ex.mias || e.mia) }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const elementos = this.elementos(), movido = mover(this.cursor, elementos.length, t), elegido = elementos[this.cursor]
    if (movido !== undefined) { this.cursor = movido; return }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
      case 'v': this.ver = !this.ver; return
      case 'm': this.ex.mias = !this.ex.mias; this.cursor = 0; return
      case 'r': return this.otraVez()
      case 'return': case 'right':
        if (!this.cargado) return this.alLlegar(t)
        return elegido && { abrir: new VistaRecurso(this.ex, this.tipo, elegido.id) }
    }
  }

  pintar(columnas: number, alto: number, aviso = '') {
    const elementos = this.elementos(), { columnas: titulos, orden } = this.lista
    const estado = !this.cargado ? '  ' + gris('mirando…') : this.error ? '  ' + amarillo('✗ ' + this.error) : elementos.length ? '' : '  ' + gris('ninguno')
    const filas = elementos.map(e => [e.id, e.nombre, ...e.columnas]), anchos = ['', '', ...titulos].map((c, i) => Math.max(ancho(c), ...filas.map(f => ancho(f[i]))) + 3)
    const alinear = (f: string[]) => f.map((c, i) => rellenar(c, anchos[i])).join('')
    const lineas = elementos.map((e, i) => ((i === this.cursor ? '  ▸ ' : '    ') + alinear(filas[i]) + (e.mia && gris('mía · ' + e.mia))).trimEnd())
    return cabecera('explorar', '007  EXPLORAR · ' + this.titulo, { ...this.donde, columnas, alto, dentro: true }) + [
      ...estado ? [estado] : [], ...this.ver && orden ? ['      ' + gris('$ ' + orden)] : [], ...elementos.length && titulos.length ? ['    ' + gris(alinear(['', '', ...titulos]))] : [],
      ...alto ? ventana(lineas, this.cursor, Math.max(6, alto - 8 - (aviso ? 2 : 0))) : lineas, '', '',
    ].join('\n') + pie('enter ver · r refrescar · m solo las mías · v ver órdenes · esc volver', alto ? columnas : Infinity)
  }
}

// -----------------------------------------------------------------------------
// UN RECURSO
// -----------------------------------------------------------------------------

class VistaRecurso extends Mirada implements Vista {
  readonly nombre = 'explorar'
  private d?: Detalle
  private cursor = 0                    // entre lo que se puede saltar
  private ver = verSiempre()
  private modo: '' | 'acciones' | 'etiqueta' | 'borrar' = ''
  private opcion = 0
  private entrada = ''
  private usan: string[] = []
  private haciendo = ''
  private cerrada = false

  constructor(ex: Exploracion, private tipo: string, private id: string) { super(ex) }

  get escribiendo() { return this.modo === 'etiqueta' || this.modo === 'borrar' }
  private get como() { return llamarse(this.d ?? { nombre: '', id: this.id }) }
  private get entrar() { return buscarRecurso(this.tipo)?.entrar }

  // La terminal se cierra a mitad de un borrado: acaba la orden en curso y no lanza más.
  cerrar() { this.cerrada = true }

  protected async mirar(x: Explorador) {
    const d = await x.ver(this.tipo, this.id)
    return () => { this.d = d }
  }

  // Las líneas a las que se puede ir, en el orden en que se pintan.
  private saltos() {
    return [
      ...(this.d?.campos ?? []).filter(c => c.recurso && c.valor).map(c => ({ tipo: c.recurso!, id: c.valor })),
      ...(this.d?.relacionados ?? []).flatMap(r => r.elementos.map(e => ({ tipo: r.recurso, id: e.id }))),
    ]
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (this.modo === 'acciones') return this.elegirAccion(t)
    if (this.modo) return this.escribirEn(t, this.modo)
    if (t.name === 'q') return { salir: true }
    if (t.name === 'escape' || t.name === 'left') return { volver: true }
    // GUARD -> Sin haberlo visto no se actúa sobre él: la tecla espera a que llegue.
    if (!this.cargado) return this.alLlegar(t)
    if (this.error || !this.d) return
    const saltos = this.saltos(), movido = mover(this.cursor, saltos.length, t), salto = saltos[this.cursor]
    if (movido !== undefined) { this.cursor = movido; return }
    switch (t.shift ? t.name.toUpperCase() : t.name) {
      case 'v': case 'V': this.ver = !this.ver; return
      case 'o': return abrirEnlace(this.d.enlace)
      case 'return': case 'right': return salto && { abrir: new VistaRecurso(this.ex, salto.tipo, salto.id) }
      case 'a':
        if (!accionesDe(this.tipo).length) return { aviso: `no hay acciones para este tipo; las piezas con «sobre: ${this.tipo}» salen aquí` }
        this.modo = 'acciones'
        this.opcion = 0
        return
      case 'e':
        if (!this.entrar) return { aviso: 'a esto no se entra: solo a lo que su tipo de recurso dice cómo («entrar»)' }
        return this.entrarPorSSH()
      case 't': this.modo = 'etiqueta'; this.entrada = ''; return
      case 'B':
        this.modo = 'borrar'
        this.entrada = ''
        this.usan = []
        void this.ex.abrir().then(({ x }) => x.quienLoUsa(this.tipo, this.id)).then(usan => { this.usan = usan; this.pantalla?.repintar() }).catch(() => {})
    }
  }

  private elegirAccion(t: Tecla): Promise<Respuesta> | undefined {
    const acciones = accionesDe(this.tipo), movido = mover(this.opcion, acciones.length, t)
    if (movido !== undefined) { this.opcion = movido; return }
    if (t.name === 'escape') this.modo = ''
    if (t.name !== 'return') return
    this.modo = ''
    // El recurso va puesto en el valor de la pieza que es de su tipo, y la acción cae
    // en la región que se está mirando.
    return abrirValores(acciones[this.opcion], false, {
      region: this.ex.region,
      preparar: f => {
        for (const v of f.valores) if (v.def.tipo === 'recurso' && typeof v.def.de === 'string' && buscarRecurso(v.def.de)?.recurso === this.tipo) f.cambiar(v.nombre, this.id)
      },
    })
  }

  private async entrarPorSSH(): Promise<Respuesta> {
    try {
      const a = await prepararAcceso(hogar(), this.id, 'entrar', { region: this.ex.region }), args = ['ssh', ...a.opciones, a.destino]
      dejarEntrar(a)
      if (!hayPrograma('ssh')) return { aviso: 'ssh terminó mal: exec: "ssh": executable file not found in $PATH' }
      const salida = await this.pantalla?.soltar(args)
      return { aviso: salida ? `ssh terminó mal: exit status ${salida}` : this.ver ? '$ ' + mostrar(args) : 'de vuelta de ' + this.como }
    } catch (e) { return { aviso: (e as Error).message } }
  }

  private escribirEn(t: Tecla, modo: 'etiqueta' | 'borrar'): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (t.name === 'escape') { this.modo = ''; return }
    if (t.name !== 'return') { this.entrada = escribir(this.entrada, t); return }
    this.modo = ''
    const { como } = this, escrito = this.entrada.trim()
    if (modo === 'borrar' && escrito !== como) return { aviso: `no se ha escrito «${como}»; no se borra nada` }
    this.haciendo = modo === 'borrar' ? `borrando «${como}»…` : 'etiquetando…'
    return (modo === 'borrar' ? this.borrar(como) : this.etiquetar(escrito)).catch((e): Respuesta => ({ aviso: (e as Error).message })).then(async r => {
      this.haciendo = ''
      if (!r.volver) await this.otraVez()
      return r
    })
  }

  private async borrar(como: string): Promise<Respuesta> {
    const { x } = await this.ex.abrir()
    await x.borrar(this.tipo, this.id, () => this.cerrada)
    return { aviso: `borrado «${como}»`, volver: true }
  }

  private async etiquetar(escrito: string): Promise<Respuesta> {
    const e = leerEtiqueta(escrito)
    if (!e) return { aviso: 'la etiqueta se escribe clave=valor (o -clave para quitarla)' }
    const { x } = await this.ex.abrir()
    await x.etiquetar(this.tipo, this.id, e.clave, e.valor)
    return { aviso: e.valor === undefined ? `etiqueta «${e.clave}» quitada` : `etiqueta ${e.clave}=${e.valor} puesta` }
  }

  pintar(columnas: number, alto: number) {
    const { d, modo } = this, titulo = [this.cargado || d ? buscarRecurso(this.tipo)?.titulo ?? this.tipo : '', this.como].filter(Boolean).join(' · ')
    const arriba = cabecera('explorar', '007  EXPLORAR · ' + titulo, { ...this.donde, columnas, alto, dentro: true }), pies = (t: string) => pie(t, alto ? columnas : Infinity)
    if (this.haciendo) return arriba + '  ' + this.haciendo
    if (!this.cargado || !d && !this.error) return arriba + '  ' + gris('mirando…')
    if (this.error || !d) return `${arriba}  ${amarillo(`✗ ${this.error}`)}\n\n` + pies('esc volver')
    let salto = 0, señalada = -1
    const filas = [{ clave: 'id', valor: d.id, debajo: this.ver ? d.ordenes.map(o => '$ ' + o) : [] }, ...d.mia ? [{ clave: 'creado por', valor: 'ejecución ' + d.mia, origen: 'nubeiro' }] : []]
    for (const { titulo, valor, recurso } of d.campos) {
      if (!valor) continue
      if (recurso && salto++ === this.cursor) señalada = filas.length
      filas.push({ clave: titulo, valor: valor + (recurso ? '  →' : ''), debajo: [] })
    }
    const lineas = pintarFilas(filas, señalada)
    for (const l of d.listas) if (l.elementos.length) lineas.push('', '    ' + gris(l.titulo), ...l.elementos.map(e => '    ' + e))
    for (const r of d.relacionados) if (r.elementos.length) {
      lineas.push('', '    ' + gris(r.titulo), ...r.elementos.map(e => `${salto++ === this.cursor ? '  ▸ ' : '    '}${e.nombre ? `${e.nombre}  ${gris(e.id)}` : e.id}  →`))
    }
    if (modo === 'acciones') lineas.push('', '  acciones', ...accionesDe(this.tipo).map((p, i) => (i === this.opcion ? '    ▸ ' : '      ') + p.titulo))
    if (modo === 'etiqueta') lineas.push('', `  etiqueta (clave=valor, o -clave para quitarla): ${this.entrada}▏`)
    if (modo === 'borrar') lineas.push(...this.usan.length ? ['', '  ' + amarillo('lo usan: ' + this.usan.join(' · '))] : [], '', `  ${amarillo(`escribe ${this.como} para borrar:`)} ${this.entrada}▏`)
    return arriba + lineas.join('\n') + '\n\n' + pies('a acciones · t etiquetas · → ir · o ↗ consola · v ver órdenes') + '\n' + pies((this.entrar ? 'e entrar por ssh · ' : '') + 'B borrar · esc volver')
  }
}
