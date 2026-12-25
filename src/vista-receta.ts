// =============================================================================
// [UI] 003, 004 Y 008 · RECETA
// Una receta abierta en el contexto actual: sus valores, lo que va a pasar y su
// documento para leer.
// =============================================================================

import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { amarillo, claro, gris } from './color'
import { version } from './version'
import { nombreDe } from './adjuntos'
import { esCalculo, nombreProveedor, type Pieza, type Receta } from './catalogo'
import { prepararHogar } from './configuracion'
import { cuentaCorta, si } from './contextos'
import { recursosDe, teclaCuenta, tipoElegible } from './de-la-cuenta'
import { clavesDe } from './decodificar'
import { deshacer } from './deshacer'
import { cabecera, partir, pie, pintarFilas, rellenar, ancho } from './dibujo'
import { documento } from './documento'
import { ordenDeEditar } from './editor'
import type { Ejecucion } from './ejecucion'
import { escribirGuion } from './guion'
import { conTilde, estado, razonFichero } from './hogar'
import { ejecutar, nuevaEjecucion, type Mando } from './motor'
import { hogar } from './opciones'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { planear, type PasoPlan } from './plan'
import { contar } from './plano'
import { decirComoQueda, prepararEdicion } from './propias'
import { hoy, ponerContexto } from './receta'
import { perfilDe, restaurar } from './seguir'
import { buscarTrabajo, comprobarCuenta, lineaDe, sinContexto, type Trabajo } from './trabajo'
import { Formulario, type Valor } from './valores'
import { guardarVariante } from './variantes'
import { esquemaVivo, hayEsquema } from './ver-esquema'
import { VistaCalculado } from './vista-calculado'
import { VistaComprobando } from './vista-comprobar'
import { VistaEsquema } from './vista-esquema'
import { VistaEjecutando } from './vista-ejecucion'

// La receta con su formulario y el contexto en el que caería. Un cálculo no toca
// la nube: vale sin contexto.
export class Abierta {
  private constructor(readonly receta: Receta | Pieza, readonly form: Formulario, readonly trabajo: Trabajo, private identidad: string) {}

  static async abrir(receta: Receta | Pieza, region = '') {
    prepararHogar()
    const { perfil, nombre } = hogar()
    const t = await buscarTrabajo(perfil, { region }).catch(e => { if (esCalculo(receta)) return sinContexto(perfil.region); throw e })
    const form = new Formulario(receta, perfil)
    ponerContexto(form, t.s.cuenta, t.c.region)
    return new Abierta(receta, form, t, nombre)
  }

  // Una ejecución ya hecha, con los valores, la identidad y el contexto que tenía.
  static async deEjecucion(ej: Ejecucion) {
    prepararHogar()
    const h = hogar()
    if (ej.proveedor !== nombreProveedor) throw new Error(`no hay proveedor «${ej.proveedor}»`)
    const form = restaurar(ej, perfilDe(h, ej)), t = await buscarTrabajo(h.perfil, { contexto: ej.contexto, region: ej.region })
    ponerContexto(form, t.s.cuenta, t.c.region)
    return new Abierta(form.receta, form, t, ej.identidad ?? '')
  }

  get nombre() { return nombreDe(this.receta) }
  get contexto() { return this.trabajo.c.nombre }
  get cuenta() { return this.trabajo.s.cuenta }
  get region() { return this.trabajo.c.region }
  // Para la cabecera de lo que se abre dentro de la receta.
  get donde() { return { linea: this.linea, real: !esCalculo(this.receta) && si(this.trabajo.c.real), dentro: true } }
  get linea() { return esCalculo(this.receta) ? 'cálculo' : lineaDe(this.contexto, this.region, this.trabajo.s) }

  plan() {
    const { perfil, region, esEmulador } = this.trabajo.c
    return planear(this.form, { perfil, region, esEmulador, cuenta: this.cuenta })
  }

  // Numera una ejecución, o dice por qué no se puede crear nada.
  nueva() {
    const { trabajo, contexto } = this
    if (!trabajo.s.activa) throw new Error(`${contexto}: ${trabajo.s.estado}; conéctate en la vista de contexto`)
    return nuevaEjecucion(this.form, trabajo, this.identidad)
  }

  // Un cálculo no se numera ni necesita sesión.
  calculo() { return nuevaEjecucion(this.form, this.trabajo, this.identidad) }

  // Los valores van como están ahora: al seguir puede haberse corregido uno.
  async ejecutar(ej: Ejecucion, mando: Mando) {
    ej.valores = this.form.apuntados()
    await ejecutar(ej, this.form, this.trabajo, mando)
  }

  async deshacer(ej: Ejecucion, mando: Mando) { await deshacer(ej, this.trabajo, mando) }

  // Falla si el perfil entra ahora en otra cuenta: con la pantalla abierta ha podido
  // conectarse otra.
  async comprobarCuenta(ej: Ejecucion) { await comprobarCuenta(ej, this.trabajo.c, this.trabajo.guardia) }

  // Escribe el guion y dice dónde, o por qué no.
  guion() {
    let ruta = ''
    try {
      const texto = escribirGuion(this.form, { perfil: this.trabajo.c.perfil, region: this.region, version: version, fecha: hoy() })
      const carpeta = join(estado, 'guiones')
      mkdirSync(carpeta, { recursive: true, mode: 0o700 })
      ruta = join(carpeta, this.nombre + '.sh')
      writeFileSync(ruta, texto, { mode: 0o755 })
    } catch (e) { return ruta ? razonFichero(e, ruta) : (e as Error).message }
    return `guion en ${conTilde(ruta)} · corre con bash y aws cli, sin nubeiro`
  }
}

// «preparar» deja puestos los valores que ya se saben; lo que no valga se queda como
// estaba, y se ve en el formulario.
interface Desde { region?: string; preparar?: (f: Formulario) => void }
async function abrir(receta: Receta | Pieza, vista: (r: Abierta) => Vista, { region, preparar }: Desde = {}): Promise<Respuesta> {
  try {
    const r = await Abierta.abrir(receta, region)
    try { preparar?.(r.form) } catch { /* se ve en el formulario */ }
    return { abrir: vista(r) }
  }
  catch (e) { return { aviso: (e as Error).message } }
}
export const abrirValores = (receta: Receta | Pieza, comprobar = false, desde?: Desde) => abrir(receta, r => new VistaValores(r, comprobar), desde)
export const abrirLectura = (receta: Receta | Pieza) => abrir(receta, r => new VistaLectura(r))

// Abre una receta o pieza en el editor, con la terminal suelta, y al volver dice cómo
// ha quedado.
export async function editar(nombre: string, pantalla: Pantalla): Promise<Respuesta> {
  try {
    const { ruta, copia } = prepararEdicion(nombre)
    await pantalla.soltar(ordenDeEditar(ruta))
    return { aviso: (copia ? `copia propia en ${copia}; gana a la de serie · ` : '') + decirComoQueda(nombre) }
  } catch (e) { return { aviso: (e as Error).message } }
}

// -----------------------------------------------------------------------------
// 003 · VALORES
// -----------------------------------------------------------------------------

class VistaValores implements Vista {
  readonly nombre = 'receta'
  private cursor = 0
  private avanzado = false
  private modo: 'editar' | 'guardar' | '' = ''
  private entrada = ''
  private opciones?: string[]           // si se está eligiendo de una lista
  private ids?: string[]                // lo que vale cada una, si no es su texto: recursos de la cuenta
  private opcion = 0
  private explicadas = new Set<number>()

  constructor(private r: Abierta, private comprobar: boolean) {}

  get escribiendo() { return !!this.modo }

  // La primera fila es la variante; las demás, los valores que se preguntan.
  private filas(): (Valor | undefined)[] {
    const { form } = this.r
    return [undefined, ...form.valores.filter(v => form.visible(v.nombre) && (this.avanzado || !v.avanzado))]
  }

  private elegible(v?: Valor) { return v && !esCalculo(this.r.receta) ? tipoElegible(v.nombre, v.def) : undefined }
  private get hayEsquema() { return !this.comprobar && hayEsquema(this.r.form) }

  // Cambia algo del formulario; si no vale, dice por qué y nada cambia.
  private intentar(cambio: () => void): Respuesta | undefined {
    try { cambio() } catch (e) { return { aviso: (e as Error).message } }
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const { form } = this.r, filas = this.filas(), actual = filas[Math.min(this.cursor, filas.length - 1)]
    if (this.opciones) return this.elegir(t, actual)
    if (this.modo) return this.escribir(t, actual)
    // MOTIVO -> En el formulario «g» guarda la variante; no lleva al principio
    // como en las listas.
    const movido = t.name === 'g' && !t.shift ? undefined : mover(this.cursor, filas.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.sequence === '?') {
      if (!this.explicadas.delete(this.cursor)) this.explicadas.add(this.cursor)
      return
    }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
      case 'a':
        this.avanzado = !this.avanzado
        this.cursor = Math.min(this.cursor, this.filas().length - 1)
        return
      case 'c': { const tipo = this.elegible(actual); return tipo ? this.deLaCuenta(actual!, tipo) : undefined }
      case 'e': return this.hayEsquema ? { abrir: new VistaEsquema(form.receta.titulo, this.r.donde, n => esquemaVivo(form, n)) } : undefined
      case 'g':
        this.modo = 'guardar'
        this.entrada = ''
        return
      case 'x': case 'right': {
        const [aviso] = form.validar()
        if (aviso) return { aviso }
        if (this.comprobar) return { abrir: new VistaComprobando(this.r) }
        return { abrir: esCalculo(this.r.receta) ? new VistaCalculado(this.r) : new VistaPlan(this.r) }
      }
      case 'return': return this.cambiar(actual)
    }
  }

  // En una lista se suma a los que ya hay.
  private conId(v: Valor, id: string) { return v.def.tipo === 'lista' && v.texto ? [...new Set([...v.texto.split(', '), id])].join(', ') : id }

  // Lo que hay en la cuenta para ese valor. Solo lee.
  private async deLaCuenta(v: Valor, tipo: string): Promise<Respuesta | undefined> {
    const { trabajo, contexto } = this.r
    if (!trabajo.s.activa) return { aviso: `${contexto}: ${trabajo.s.estado}; conéctate en la vista de contexto, o escribe el id con enter` }
    try {
      const hay = await recursosDe(trabajo, tipo)
      this.opciones = hay.map(x => x.texto)
      this.ids = hay.map(x => x.id)
      this.opcion = Math.max(0, this.ids.indexOf(v.texto))
    } catch (e) { return { aviso: (e as Error).message } }
  }

  private cambiar(actual?: Valor): Respuesta | undefined {
    const { form } = this.r, { tipo, de } = actual?.def ?? {}
    this.opcion = 0
    this.ids = undefined
    if (!actual) {
      const nombres = clavesDe(form.receta.variantes)
      if (!nombres.length) return { aviso: 'esta receta no tiene variantes' }
      this.opciones = nombres
    } else if (tipo === 'si_no') return this.intentar(() => form.cambiar(actual.nombre, form.si(actual.nombre) ? 'no' : 'sí'))
    else if (tipo === 'eleccion' && Array.isArray(de)) this.opciones = de
    else {
      this.modo = 'editar'
      this.entrada = actual.texto
    }
  }

  private elegir(t: Tecla, actual?: Valor) {
    const opciones = this.opciones!, movido = mover(this.opcion, opciones.length, t), { form } = this.r
    if (movido !== undefined) this.opcion = movido
    else if (t.name === 'escape') this.opciones = undefined
    else if (t.name === 'return') {
      const elegida = this.ids && actual ? this.conId(actual, this.ids[this.opcion]) : opciones[this.opcion]
      this.opciones = undefined
      return this.intentar(() => actual ? form.cambiar(actual.nombre, elegida) : form.elegirVariante(elegida))
    }
  }

  private escribir(t: Tecla, actual?: Valor): Respuesta | undefined {
    if (t.name === 'escape') this.modo = ''
    else if (t.name !== 'return') this.entrada = escribir(this.entrada, t)
    else if (this.modo === 'guardar') {
      const nombre = this.entrada.trim()
      this.modo = ''
      return this.intentar(() => guardarVariante(this.r.receta, nombre, this.r.form.paraVariante())) ?? { aviso: `variante «${nombre}» guardada` }
    } else {
      const fallo = this.intentar(() => this.r.form.cambiar(actual!.nombre, this.entrada))
      if (!fallo) this.modo = ''
      return fallo
    }
  }

  pintar(columnas: number, alto: number) {
    const { form, donde } = this.r, describe = form.receta.variantes?.[form.variante]?.describe
    const filas = this.filas().map((v, i) => v ? {
      clave: v.titulo, origen: v.origen, valor: i === this.cursor && this.modo === 'editar' ? this.entrada + claro('▏') : v.texto,
      debajo: this.explicadas.has(i) ? partir((v.def.explica?.trim() || 'sin explicación').toLowerCase(), 70).map(l => ' ' + l) : [],
    } : { clave: 'variante', origen: 'receta', valor: (form.variante || 'ninguna') + (describe ? ` · ${describe}` : '') })
    const lineas = pintarFilas(filas, this.cursor)
    if (this.opciones) lineas.push('', ...this.opciones.map((o, i) => (i === this.opcion ? '    ▸ ' : '      ') + o))
    if (this.modo === 'guardar') lineas.push('', `  nombre de la variante: ${this.entrada}▏`)
    const cambiados = form.valores.filter(v => v.origen === 'tú').length
    lineas.push('', '  ' + gris(`${contar(form.valores.length, 'valor', 'valores')} · ${cambiados} cambiados`))
    return cabecera('receta', '003  RECETA · ' + form.receta.titulo, { ...donde, columnas, alto }) + this.conEsquema(lineas, columnas, alto).join('\n') + '\n'
      + pie(`enter cambiar${this.elegible(this.filas()[this.cursor]) ? teclaCuenta : ''} · a avanzado · g guardar variante${this.hayEsquema ? ' · e esquema' : ''} · ? explica · x seguir · esc volver`, alto ? columnas : Infinity)
  }

  // Al lado de los valores si hay sitio: cambia con ellos.
  private conEsquema(lineas: string[], columnas: number, alto: number) {
    const izquierda = Math.max(...lineas.map(ancho)) + 3, sitio = columnas - izquierda - 3
    if (!alto || sitio < 44 || !this.hayEsquema) return lineas
    const filas = Math.max(alto - 8, 6), esquema = esquemaVivo(this.r.form, Math.min(sitio, 100), { alto: filas })
    const visible = esquema.length > filas ? [...esquema.slice(0, filas - 1), gris('… e lo enseña entero')] : esquema
    return Array.from({ length: Math.max(lineas.length, visible.length) }, (_, i) => `${rellenar(lineas[i] ?? '', izquierda)}${gris('│')}  ${visible[i] ?? ''}`.trimEnd())
  }
}

// -----------------------------------------------------------------------------
// 004 · LO QUE VA A PASAR
// -----------------------------------------------------------------------------

class VistaPlan implements Vista {
  readonly nombre = 'receta'
  private pasos: PasoPlan[] = []
  private error = ''
  private cursor = 0
  private todas = false
  private vistas = new Set<number>()
  private explicadas = new Set<number>()
  private confirmando = false           // cuenta real: escribiendo su nombre
  private entrada = ''
  private mirado?: Promise<void>
  private cerrada = false

  constructor(private r: Abierta) {}

  get escribiendo() { return this.confirmando }

  cargar() { return this.mirado = this.mirar() }

  cerrar() { this.cerrada = true }

  private async mirar() {
    try {
      this.todas ||= hogar().prefs.ver_ordenes === 'siempre'
      this.pasos = await this.r.plan()
    } catch (e) { this.error = (e as Error).message }
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (this.confirmando) {
      if (t.name === 'escape') this.confirmando = false
      else if (t.name !== 'return') this.entrada = escribir(this.entrada, t)
      else {
        this.confirmando = false
        const { contexto } = this.r
        return this.entrada.trim() === contexto ? this.crear() : { aviso: `no se ha escrito «${contexto}»; no se crea nada` }
      }
      return
    }
    const movido = mover(this.cursor, this.pasos.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    const alternar = (filas: Set<number>) => { if (!filas.delete(this.cursor)) filas.add(this.cursor) }
    if (t.sequence === '?') return alternar(this.explicadas) as undefined
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
      case 'v':
        if (t.shift) this.todas = !this.todas
        else alternar(this.vistas)
        return
      case 's': return { aviso: this.r.guion() }
      case 'x':
        if (this.error) return
        if (!si(this.r.trabajo.c.real)) return this.crear()
        this.confirmando = true
        this.entrada = ''
    }
  }

  private async crear(): Promise<Respuesta | undefined> {
    await this.mirado
    if (this.error || this.cerrada) return
    try { return { abrir: new VistaEjecutando(this.r, this.r.nueva(), this.pasos) } }
    catch (e) { return { aviso: (e as Error).message } }
  }

  pintar(columnas: number, alto: number) {
    const { contexto, cuenta, donde: arriba } = this.r, regiones = [...new Set(this.pasos.filter(p => p.hace).map(p => p.region))], varias = regiones.length > 1
    const donde = varias ? ` · ${regiones.slice(0, -1).join(', ')} y ${regiones.at(-1)}` : cuenta && ` · cuenta ${cuentaCorta(cuenta)}`
    const titulos = Math.max(0, ...this.pasos.map(p => ancho(p.titulo))), sangria = ' '.repeat(7), lineas = this.error ? ['  ' + amarillo('✗ ' + this.error)] : []
    this.pasos.forEach((p, i) => {
      const fila = `  ${i === this.cursor ? '▸ ' : '  '}${String(p.numero).padStart(2)}  ${rellenar(p.titulo, titulos + 3)}${p.hace ? '' : gris('no se hace')}`
      lineas.push((varias ? rellenar(fila, titulos + 25) + gris(p.region) : fila).trimEnd())
      if (this.explicadas.has(i) && p.explica) lineas.push('', ...partir(p.explica.trim().toLowerCase(), 70).map(l => sangria + l), '')
      if (!p.hace) return
      // Un paso a mano se ve siempre: conviene saberlo antes de crear.
      if (p.manual) lineas.push(...partir('a mano: ' + p.manual, 70).map(l => sangria + gris(l)), ...p.sugiere ? [sangria + gris(`$ ${p.sugiere}`)] : [])
      if (this.todas || this.vistas.has(i)) lineas.push(...p.ordenes.map(o => sangria + gris(`$ ${o}`)))
    })
    lineas.push('', '  ' + gris(contar(this.pasos.filter(p => p.hace).length, 'paso', 'pasos')))
    if (this.confirmando) lineas.push('', `  ${amarillo(`${contexto} es una cuenta real · escribe ${contexto} para crear:`)} ${this.entrada}▏`)
    return cabecera('receta', `004  VA A CREAR · en ${contexto}${donde}`, { ...arriba, columnas, alto }) + lineas.join('\n') + '\n'
      + pie('x crear · v ver órdenes · ? explica · s exportar guion · esc cambiar valores', alto ? columnas : Infinity)
  }
}

// -----------------------------------------------------------------------------
// 008 · LEER
// -----------------------------------------------------------------------------

class VistaLectura implements Vista {
  readonly nombre = 'receta'
  private desde = 0
  private lineas: string[]

  constructor(private r: Abierta) { this.lineas = documento(r.receta, esquemaVivo(r.form, 72)) }

  private pagina = 5
  private pantalla?: Pantalla

  cargar(pantalla?: Pantalla) { this.pantalla = pantalla }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta> {
    const ir = (n: number) => { this.desde = Math.max(0, Math.min(n, this.lineas.length - this.pagina)) }
    switch (t.name) {
      case 'j': case 'down': ir(this.desde + 1); break
      case 'k': case 'up': ir(this.desde - 1); break
      case 'space': case 'pagedown': ir(this.desde + this.pagina); break
      case 'pageup': ir(this.desde - this.pagina); break
      case 'g': ir(t.shift ? Infinity : 0); break
      case 'x': return { cambiar: new VistaValores(this.r, false) }
      case 's': return { aviso: this.r.guion() }
      case 'e': return this.pantalla && editar(this.r.nombre, this.pantalla)
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
    }
  }

  pintar(columnas: number, alto: number) {
    this.pagina = Math.max(5, alto - 8)
    const { receta, donde } = this.r, hasta = this.desde + this.pagina
    const visibles = this.lineas.slice(this.desde, hasta).map(l => l ? '  ' + l : '')
    if (hasta < this.lineas.length) visibles.push('  ' + gris('…'))
    return cabecera('receta', `008  RECETA · ${receta.titulo}` + (receta.origen ? ` · ${receta.origen}` : ''), { ...donde, columnas, alto })
      + visibles.join('\n') + '\n\n' + pie('j/k mover · e editar · s exportar guion · x ejecutar · esc volver', alto ? columnas : Infinity)
  }
}
