// =============================================================================
// [UI] 018 · CONSTRUIR
// Una receta hecha en pantalla: a la izquierda, lo que lleva, cada cosa dentro de la suya;
// a la derecha, su esquema con lo señalado en amarillo. Se añaden acciones del catálogo y se
// conectan entre sí. A la nube solo se le pregunta qué hay, si se pide; lo que sale es una receta (src/montaje.ts).
// =============================================================================

import { coincide, serviciosPieza } from './buscar'
import { buscarPieza, buscarRecurso, comparar, piezas, serviciosNube, type Pieza } from './catalogo'
import { amarillo, gris } from './color'
import { cabecera, conFicha, cortar, encabezar, partir, pie, pintarFilas, ventana, type Fila } from './dibujo'
import { recursosDe, redesDentro, tipoElegible, type DeLaCuenta } from './de-la-cuenta'
import { pintarEsquema } from './esquema'
import { contextoActual, lineaActual } from './linea'
import { Montaje, type Pedido } from './montaje'
import { hogar } from './opciones'
import { escribir, mover, type Respuesta, type Tecla, type Vista } from './pantalla'
import { contar } from './plano'
import { guardarMontaje, leerPropia } from './propias'
import { buscarTrabajo, type Trabajo } from './trabajo'
import type { Valor } from './valores'
import { VistaEsquema } from './vista-esquema'
import { abrirValores } from './vista-receta'

type Modo = 'lista' | 'añadir' | 'cosa' | 'elegir' | 'opciones' | 'escribir' | 'quitar' | 'salir'
interface Opcion { texto: string; nota?: string; rotulo?: string; cosa?: string; crea?: Pieza; pieza?: Pieza; servicio?: string; conTodo?: true; nada?: true; mira?: string; trae?: DeLaCuenta }

const sinServicio = 'sin servicio'
const lugar = () => { const c = contextoActual(); return { cuenta: c?.s.cuenta ?? '', region: c?.c.region ?? hogar().perfil.region ?? '' } }

// Cómo se ofrece: en «receta nueva», en su ficha y en el pie de la lista de recetas.
const que = 'eliges cosas de la nube y las conectas, viendo crecer el esquema'
export const ofrecer = { maneras: [['construir', que]], ficha: [`construir: ${que}.`], cuantas: 'tres', tecla: ' · c construir' }

export class VistaConstruir implements Vista {
  readonly nombre = 'recetas'
  private modo: Modo = 'lista'
  private cursor = 0                      // en la lista
  private campo = 0                       // en los datos de una cosa
  private opcion = 0                      // en lo que se elige
  private mirando = false
  private filtro = ''
  private soloLoQueFalta = false          // se añade desde un aviso con varias salidas
  private servicio = ''                   // el abierto al añadir
  private buscando = false
  private avanzado = false
  private entrada = ''
  private cuenta?: { t: Trabajo; tipo: string; hay: DeLaCuenta[] }   // lo que se ha mirado al elegir
  private marcadas = new Set<string>()    // al elegir varias
  private pintado?: { clave: string; form: unknown; lineas: string[]; foco: number }
  private guardado: string

  private constructor(private m: Montaje, private alGuardar: (nombre: string) => void, private antes?: { ruta: string; texto: string }) {
    this.guardado = antes?.texto ?? m.texto()
  }

  static nueva(nombre: string, alGuardar: (nombre: string) => void) { return new VistaConstruir(new Montaje(nombre, hogar().perfil, lugar()), alGuardar) }

  // Una tuya hecha solo de piezas. Falla diciendo por qué no se puede.
  static abrir(nombre: string, alGuardar: (nombre: string) => void) {
    const { r, ruta, texto } = leerPropia(nombre)
    return new VistaConstruir(Montaje.leer(r, texto, hogar().perfil, lugar()), alGuardar, { ruta, texto })
  }

  get escribiendo() { return this.buscando || ['escribir', 'quitar', 'salir'].includes(this.modo) }
  private get cambiado() { return this.m.cosas.length > 0 && this.m.texto() !== this.guardado }

  pegar(texto: string) { if (this.modo === 'escribir') this.entrada += texto.replace(/\s*[\r\n]+\s*/g, ' ').trim() }

  // ---------------------------------------------------------------------------
  // LO QUE SE VE
  // ---------------------------------------------------------------------------

  // Las cosas, cada una bajo la que la contiene, con su hondura.
  private arbol() {
    const hijas = new Map<string | undefined, string[]>(), filas: { id: string; hondo: number }[] = []
    for (const { id } of this.m.cosas) { const de = this.m.madre(id); hijas.set(de, [...hijas.get(de) ?? [], id]) }
    const bajar = (de: string | undefined, hondo: number) => { for (const id of hijas.get(de) ?? []) { filas.push({ id, hondo }); bajar(id, hondo + 1) } }
    bajar(undefined, 0)
    return filas
  }

  private get actual() { return this.arbol()[this.cursor]?.id }
  private señalar(id?: string) { this.cursor = Math.max(0, this.arbol().findIndex(f => f.id === id)) }

  // Los datos de la cosa abierta: primero con qué se conecta y luego sus valores.
  private campos(): ({ pide: Pedido } | { valor: Valor })[] {
    const id = this.actual
    if (!id || this.m.cosa(id).cuenta) return []
    const pide = this.m.pide(id), f = this.m.formDe(id), faltan = new Set(this.m.faltas().filter(x => x.cosa === id).map(x => x.valor))
    const conectados = pide.filter(p => p.obligatorio || p.refs.length)
    return [
      ...conectados.map(p => ({ pide: p })),
      ...f.valores.filter(v => f.visible(v.nombre) && !conectados.some(p => p.valor === v.nombre) && (this.avanzado || !v.avanzado || v.origen === 'tú' || faltan.has(v.nombre))).map(valor => ({ valor })),
    ]
  }

  private get pedido() { const c = this.campos()[this.campo]; return c && 'pide' in c ? c.pide : this.m.pide(this.actual!).find(p => p.valor === (c as { valor: Valor } | undefined)?.valor.nombre) }
  private get valor() { const c = this.campos()[this.campo]; return c && 'valor' in c ? c.valor : undefined }

  // Lo que se puede elegir ahora.
  private lista(): Opcion[] {
    if (this.modo === 'añadir') return this.acciones()
    if (this.modo === 'opciones') return (this.valor!.def.de as string[]).map(texto => ({ texto }))
    if (this.modo !== 'elegir') return []
    const { m } = this, id = this.actual!, p = this.pedido!, tipo = buscarRecurso(p.def.de as string)!, crean = piezas.filter(z => Montaje.sirve(z) && Montaje.ofrece(z).includes(tipo.recurso)), elegible = tipoElegible(p.valor, p.def)
    return [
      ...m.candidatas(id, p.valor).map((cosa, i) => ({ cosa, texto: m.llamar(cosa), nota: m.nombre(cosa) ? m.tituloDe(cosa) : '', rotulo: i ? undefined : 'de este montaje' })),
      ...crean.map((crea, i) => ({ crea, texto: `+ ${crea.titulo}`, rotulo: i ? undefined : 'uno nuevo' })),
      ...elegible && !this.cuenta ? [{ mira: elegible, texto: 'buscar en la cuenta…', nota: this.mirando ? 'mirando la cuenta…' : lineaActual(), rotulo: 'ya hecho' }] : [],
      ...(this.cuenta?.hay ?? []).map((trae, i) => ({ trae, texto: trae.texto, rotulo: i ? undefined : `de la cuenta · ${lineaActual()}` })),
      ...!p.obligatorio && p.refs.length ? [{ nada: true as const, texto: 'ninguna', rotulo: 'o' }] : [],
    ]
  }

  // Primero lo que encaja con lo señalado y, debajo, los servicios: cada uno se abre con las
  // suyas. Buscando salen todas.
  private ofrecidas(id: string) { return [...new Set(this.m.avisos().filter(a => a.cosa === id).flatMap(a => a.ofrece ?? []))].flatMap(p => buscarPieza(p) ?? []) }

  private acciones(): Opcion[] {
    const { m, actual } = this, valen = piezas.filter(Montaje.sirve), tipos = actual ? m.tipos(actual) : [], servicios = [...serviciosNube.map(s => s.titulo), sinServicio]
    const pide = (p: Pieza) => Object.values(p.valores ?? {}).filter(v => (v.tipo === 'recurso' || v.tipo === 'lista') && typeof v.de === 'string').map(v => buscarRecurso(v.de as string)?.recurso)
    const suServicio = (p: Pieza) => serviciosPieza(p)[0] ?? sinServicio, peso = (p: Pieza) => (Montaje.ofrece(p).length ? 0 : 1000) + servicios.indexOf(suServicio(p))
    const seguidas = (rotulo: string, suyas: Pieza[]) => suyas.map((pieza, i): Opcion => ({ pieza, texto: pieza.titulo, rotulo: i ? undefined : rotulo }))
    const grupo = (rotulo: string, suyas: Pieza[]) => seguidas(rotulo, [...suyas].sort((a, b) => peso(a) - peso(b) || comparar(a.titulo, b.titulo)))
    if (this.filtro) return grupo('', valen.filter(p => coincide([p.pieza, p.titulo, p.resumen, p.describe, serviciosPieza(p).join(' ')].join(' '), this.filtro)))
    if (this.servicio) return grupo(this.servicio, valen.filter(p => suServicio(p) === this.servicio))
    const cuantas = servicios.map(s => [s, valen.filter(p => suServicio(p) === s).length] as const).filter(([, n]) => n)
    // Lo que le falta a lo señalado se añade con todo lo que necesite. Va como lo dice el
    // catálogo: primero lo más corriente.
    const falta = actual ? this.ofrecidas(actual) : []
    if (this.soloLoQueFalta) return seguidas('para arreglarlo', falta).map(o => ({ ...o, conTodo: true }))
    return [
      ...seguidas('le vendría bien', falta).map(o => ({ ...o, conTodo: true as const })),
      ...m.cosas.length ? grupo(`con «${actual ? m.llamar(actual) : ''}»`, valen.filter(p => pide(p).some(t => t && tipos.includes(t)))) : grupo('para empezar', valen.filter(p => !pide(p).length && Montaje.ofrece(p).length)),
      ...cuantas.map(([servicio, n], i): Opcion => ({ servicio, texto: servicio, nota: String(n), rotulo: i ? undefined : 'por servicio' })),
    ]
  }

  // ---------------------------------------------------------------------------
  // TECLAS
  // ---------------------------------------------------------------------------

  tecla(t: Tecla): ReturnType<Vista['tecla']> {
    try { return this[({ lista: 'enLista', añadir: 'enAñadir', cosa: 'enCosa', elegir: 'enElegir', opciones: 'enOpciones', escribir: 'enEscribir', quitar: 'enQuitar', salir: 'enSalir' } as const)[this.modo]](t) }
    catch (e) { return { aviso: (e as Error).message } }
  }

  private abrirLista(modo: Modo) {
    this.modo = modo
    this.opcion = 0
    this.filtro = this.servicio = ''
    this.soloLoQueFalta = false
    this.buscando = false
  }

  private enLista(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const { m, actual } = this, movido = mover(this.cursor, m.cosas.length, t)
    // «g» guarda; al principio se va con Inicio.
    if (movido !== undefined && !(t.name === 'g' && !t.shift)) { this.cursor = movido; return }
    switch (t.name) {
      case 'a': this.abrirLista('añadir'); return
      case 'return': case 'right':
        if (!actual) this.abrirLista('añadir')
        else if (m.cosa(actual).cuenta) return { aviso: `«${m.llamar(actual)}» ya está en la cuenta: aquí no se cambia` }
        else this.abrirCosa(m.faltas().find(f => f.cosa === actual)?.valor)
        return
      case 'o': return actual ? this.arreglar(actual) : undefined
      case 'e': return m.cosas.length ? { abrir: new VistaEsquema(m.titulo, { dentro: true }, n => this.esquema(n).lineas) } : undefined
      case 'd': if (actual) this.modo = 'quitar'; return
      case 'g': return this.guardar()
      case 'x': return this.lanzar()
      case 'q': case 'escape': case 'left':
        if (this.cambiado) { this.modo = 'salir'; return }
        return t.name === 'q' ? { salir: true } : { volver: true }
    }
  }

  // Pone lo que pide el primer aviso de lo señalado; si se puede arreglar de varias maneras,
  // se elige.
  private arreglar(id: string): Respuesta | undefined {
    const [aviso] = this.m.avisos().filter(a => a.cosa === id && a.ofrece?.length)
    if (!aviso) return
    if (aviso.ofrece!.length > 1) { this.abrirLista('añadir'); this.soloLoQueFalta = true; return }
    const [pieza] = aviso.ofrece!, mas = this.m.conLoSuyo(pieza, id), nueva = this.m.aceptar(pieza, id)
    this.señalar(id)
    return { aviso: `añadido: ${[buscarPieza(pieza)!, ...mas].map(p => p.titulo).join(', ')}${this.m.faltas().some(f => f.cosa === nueva) ? ' · le falta algo por elegir' : ''}` }
  }

  // Con el cursor en ese dato o, sin decirlo, en el primero que se escribe: el nombre.
  private abrirCosa(valor?: string) {
    this.modo = 'cosa'
    this.campo = Math.max(0, this.campos().findIndex(c => 'pide' in c ? c.pide.valor === valor : !valor || c.valor.nombre === valor))
  }

  private enAñadir(t: Tecla): Respuesta | undefined {
    const lista = this.lista()
    if (this.buscando) {
      if (t.name === 'return' || t.name === 'escape') this.buscando = false
      this.filtro = t.name === 'escape' ? '' : escribir(this.filtro, t)
      this.opcion = 0
      return
    }
    const movido = mover(this.opcion, lista.length, t)
    if (movido !== undefined) this.opcion = movido
    else if (t.sequence === '/' || t.name === 'f') this.buscando = true
    else if (t.name === 'escape' || t.name === 'left') { if (this.filtro || this.servicio) this.abrirLista('añadir'); else this.modo = 'lista' }
    else if ((t.name === 'return' || t.name === 'right') && lista[this.opcion]) {
      const { servicio, pieza, conTodo } = lista[this.opcion]
      if (servicio) { this.servicio = servicio; this.opcion = 0; return }
      const id = conTodo ? this.m.aceptar(pieza!.pieza, this.actual) : this.m.añadir(pieza!.pieza, this.actual), falta = this.m.faltas().find(f => f.cosa === id)
      this.señalar(id)
      this.abrirCosa(falta?.valor)
    }
  }

  private enCosa(t: Tecla) {
    const campos = this.campos(), movido = mover(this.campo, campos.length, t), { valor, pedido } = this, id = this.actual!
    if (movido !== undefined) this.campo = movido
    else if (t.name === 'escape' || t.name === 'left') this.modo = 'lista'
    else if (t.name === 'a') { this.avanzado = !this.avanzado; this.campo = Math.min(this.campo, this.campos().length - 1) }
    else if (t.name === 's' && valor) this.m.soltar(id, valor.nombre)
    else if (t.name === 'c' && pedido) this.elegir()
    else if (t.name === 'return' || t.name === 'right') {
      if (!campos.length) return
      if (!valor) this.elegir()
      else if (valor.def.tipo === 'si_no') this.m.cambiar(id, valor.nombre, this.m.formDe(id).si(valor.nombre) ? 'no' : 'sí')
      else if (Array.isArray(valor.def.de) && valor.def.tipo === 'eleccion') { this.abrirLista('opciones'); this.opcion = Math.max(0, valor.def.de.indexOf(valor.texto)) }
      else { this.modo = 'escribir'; this.entrada = valor.texto }
    }
  }

  private elegir() {
    this.abrirLista('elegir')
    this.cuenta = undefined
    const { refs } = this.pedido!
    this.marcadas = new Set(refs)
    this.opcion = Math.max(0, this.lista().findIndex(o => o.cosa && refs.includes(o.cosa)))
  }

  // Pregunta a la cuenta qué hay de ese tipo. Solo lee.
  private async mirar(tipo: string): Promise<Respuesta> {
    this.mirando = true
    try {
      const { cuenta, region } = this.m.lugar, t = await buscarTrabajo(hogar().perfil, { region, exigirSesion: true })
      // GUARD -> Los nombres y las redes del montaje son de la cuenta con la que se abrió.
      if (cuenta && t.s.cuenta !== cuenta) return { aviso: 'el contexto entra ahora en otra cuenta: guarda y vuelve a abrir la receta' }
      this.cuenta = { t, tipo, hay: await recursosDe(t, tipo) }
      this.opcion = Math.max(0, this.lista().findIndex(o => o.trae))
      return {}
    } catch (e) { return { aviso: (e as Error).message } }
    finally { this.mirando = false }
  }

  private async traer({ id, nombre, red }: DeLaCuenta): Promise<Respuesta | undefined> {
    const { t, tipo } = this.cuenta!
    return this.usar({ texto: '', cosa: this.m.traer(tipo, id, nombre, red, red ? await redesDentro(t, tipo, id) : undefined) }, true)
  }

  private enElegir(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const lista = this.lista(), movido = mover(this.opcion, lista.length, t), o = lista[this.opcion], p = this.pedido!
    if (movido !== undefined) this.opcion = movido
    else if (t.name === 'escape' || t.name === 'left') this.modo = 'cosa'
    else if (t.name === 'space' && p.varios && o?.cosa) { if (!this.marcadas.delete(o.cosa)) this.marcadas.add(o.cosa) }
    else if ((t.name === 'return' || t.name === 'right') && o?.mira) return this.mirar(o.mira)
    else if ((t.name === 'return' || t.name === 'right') && o?.trae) return this.traer(o.trae).catch(e => ({ aviso: (e as Error).message }))
    else if ((t.name === 'return' || t.name === 'right') && o) return this.usar(o)
  }

  // Conecta con lo elegido, o con uno nuevo.
  private usar(o: Opcion, traida = false): undefined {
    const p = this.pedido!, id = this.actual!
    let refs = o.nada ? [] : o.cosa ? !p.varios ? [o.cosa] : this.marcadas.size && !traida ? [...this.marcadas] : [...new Set([...this.marcadas, o.cosa])] : undefined
    if (!refs) {
      const nueva = this.m.añadir(o.crea!.pieza, undefined, id)
      refs = p.varios ? [...this.marcadas, nueva] : [nueva]
      try { this.m.conectar(id, p.valor, refs) } catch (e) { this.m.quitar(nueva); throw e }
    } else this.m.conectar(id, p.valor, refs)
    this.señalar(id)
    this.abrirCosa(this.m.faltas().find(f => f.cosa === id)?.valor ?? p.valor)
  }

  private enOpciones(t: Tecla) {
    const lista = this.lista(), movido = mover(this.opcion, lista.length, t)
    if (movido !== undefined) this.opcion = movido
    else if (t.name === 'escape' || t.name === 'left') this.modo = 'cosa'
    else if (t.name === 'return' || t.name === 'right') {
      const { nombre } = this.valor!
      this.modo = 'cosa'
      this.m.cambiar(this.actual!, nombre, lista[this.opcion].texto)
    }
  }

  private enEscribir(t: Tecla) {
    if (t.name === 'escape') this.modo = 'cosa'
    else if (t.ctrl && t.name === 'u') this.entrada = ''
    else if (t.name !== 'return') this.entrada = escribir(this.entrada, t)
    else {
      // Si no vale, lo dice y se sigue escribiendo.
      if (this.entrada !== this.valor!.texto) this.m.cambiar(this.actual!, this.valor!.nombre, this.entrada)
      this.modo = 'cosa'
    }
  }

  private enQuitar(t: Tecla): Respuesta | undefined {
    const id = this.actual!, van = this.m.dependen(id)
    // GUARD -> Solo enter y «t» quitan: cualquier otra tecla lo deja.
    this.modo = 'lista'
    if (t.name !== 'return' && !(t.name === 't' && van.length)) return
    const nombre = this.m.llamar(id)
    this.m.quitar(id, t.name === 't')
    this.cursor = Math.max(0, Math.min(this.cursor, this.m.cosas.length - 1))
    return { aviso: `«${nombre}» ya no está${t.name === 't' ? `, ni ${contar(van.length, 'cosa')} que dependían de ella` : ''}` }
  }

  private enSalir(t: Tecla): Respuesta | undefined {
    this.modo = 'lista'
    if (t.name === 'g') return { ...this.guardar(), volver: true }
    if (t.name === 's') return { volver: true, aviso: 'no se ha guardado' }
  }

  private guardar(): Respuesta {
    if (!this.m.cosas.length) return { aviso: 'aún no hay nada que guardar: «a» añade' }
    this.antes = guardarMontaje(this.m.receta, this.m.texto(), this.antes)
    this.guardado = this.antes.texto
    this.alGuardar(this.m.receta)
    const faltan = this.m.faltas().length
    return { aviso: `«${this.m.receta}» guardada${faltan ? ` · ${faltan === 1 ? 'falta 1 cosa' : `faltan ${faltan} cosas`} para poder lanzarla` : ''}` }
  }

  private async lanzar(): Promise<Respuesta | undefined> {
    const [falta] = this.m.faltas()
    if (!this.m.cosas.length) return { aviso: 'aún no hay nada que lanzar: «a» añade' }
    if (falta) { this.señalar(falta.cosa); return { aviso: `${this.m.llamar(falta.cosa)}: ${falta.razon}` } }
    if (this.cambiado || !this.antes) this.guardar()
    return abrirValores(leerPropia(this.m.receta).r)
  }

  // ---------------------------------------------------------------------------
  // PINTAR
  // ---------------------------------------------------------------------------

  // Se repinta con cada tecla y colocar las cajas cuesta: solo se hace si cambia algo.
  private esquema(columnas: number, alto = Infinity, señalada = '') {
    const clave = `${columnas} ${alto} ${señalada}`, form = this.m.form()
    if (this.pintado?.clave === clave && this.pintado.form === form) return this.pintado
    let lineas: string[] = [], foco = 0
    try {
      const { donde, sitios, lineas: suyas } = pintarEsquema(form, columnas, { ...this.m.lugar, nombres: this.m.nombres, color: true, alto, paso: this.enElEsquema(señalada) }), caja = sitios.get(donde.get(this.enElEsquema(señalada)) ?? '')
      lineas = suyas
      if (caja) foco = caja.y + Math.min(caja.alto, Math.max(alto - 4, 1)) / 2
    } catch (e) { lineas = [gris((e as Error).message)] }
    return this.pintado = { clave, form, lineas, foco }
  }

  // Lo de la cuenta no lo hace ningún paso: en el esquema va por su tipo y su id.
  private enElEsquema(id: string) {
    const c = this.m.cosas.find(c => c.id === id)?.cuenta
    return c ? `${c.tipo}:${c.id}` : id
  }

  // La parte del esquema que cabe, con lo señalado a la vista.
  // «total» es lo que cabría sin nada debajo: si no, un aviso lo recolocaría todo.
  private conLoSeñalado(n: number, alto: number, total: number, id?: string) {
    const { lineas, foco } = this.esquema(n, total, id)
    if (!Number.isFinite(alto)) return lineas
    if (lineas.length <= alto) return lineas
    const desde = Math.max(0, Math.min(Math.round(foco - alto / 2), lineas.length - alto)), visibles = lineas.slice(desde, desde + alto)
    if (desde) visibles[0] = gris('↑ e lo enseña entero')
    if (desde + alto < lineas.length) visibles[alto - 1] = gris('↓ e lo enseña entero')
    return visibles
  }

  private pintarArbol() {
    const faltan = new Set(this.m.faltas().map(f => f.cosa)), avisadas = new Set(this.m.avisos().map(f => f.cosa))
    return this.arbol().map(({ id, hondo }, i) => {
      const nombre = this.m.nombre(id), titulo = this.m.tituloDe(id), marca = faltan.has(id) ? amarillo(' ✗') : avisadas.has(id) ? amarillo(' !') : ''
      return `${i === this.cursor ? '  ▸ ' : '    '}${'  '.repeat(hondo)}${nombre ? `${gris(titulo)} ${nombre}` : titulo}${this.m.cosa(id).cuenta ? gris(' · de la cuenta') : ''}${marca}`
    })
  }

  private pintarCampos() {
    const filas = this.campos().map((c, i): Fila => {
      if ('pide' in c) return { clave: c.pide.titulo, valor: c.pide.refs.map(r => this.m.llamar(r)).join(', ') || amarillo('✗ falta elegir'), origen: '' }
      const { valor: v } = c, escribe = i === this.campo && this.modo === 'escribir', falta = !v.texto && v.def.defecto == null && !v.def.cuando
      return { clave: v.titulo, valor: escribe ? this.entrada + '▏' : falta ? amarillo('✗ falta escribir') : v.texto, origen: '' }
    })
    return filas.length ? pintarFilas(filas, this.campo) : ['    ' + gris('no pide nada')]
  }

  private pintarLista(lista: Opcion[]) {
    const lineas: string[] = []
    let foco = 0
    lista.forEach((o, i) => {
      if (o.rotulo) lineas.push('    ' + gris(o.rotulo))
      if (i === this.opcion) foco = lineas.length
      const marca = this.modo === 'elegir' && this.pedido!.varios && o.cosa ? this.marcadas.has(o.cosa) ? '● ' : '○ ' : ''
      lineas.push((i === this.opcion ? '  ▸ ' : '    ') + marca + o.texto + (o.nota ? gris(`${o.servicio ? '  ' : ' · '}${o.nota}`) : ''))
    })
    if (!lista.length) lineas.push('    ' + gris('ninguna'))
    return { lineas, foco }
  }

  private fichaDe(p: Pieza, n: number) {
    const pide = Object.values(p.valores ?? {}).filter(v => v.tipo === 'recurso' || v.tipo === 'lista' && v.de).map(v => v.titulo)
    return [
      ...encabezar(p.titulo, serviciosPieza(p).join(' · '), n), ...partir((p.describe || p.resumen || '').toLowerCase(), n).filter(Boolean),
      ...pide.length ? ['', ...partir(`se conecta con: ${pide.join(', ')}`, n).map(gris)] : [],
    ]
  }

  pintar(columnas: number, alto: number, aviso = '') {
    const { m, modo, actual } = this, eligiendo = modo === 'añadir' || modo === 'elegir' || modo === 'opciones'
    const opciones = eligiendo ? this.lista() : [], { lineas, foco } = eligiendo ? this.pintarLista(opciones) : modo === 'cosa' || modo === 'escribir' ? { lineas: this.pintarCampos(), foco: this.campo } : { lineas: this.pintarArbol(), foco: this.cursor }
    if (!m.cosas.length && !eligiendo) lineas.push('    ' + gris('nada todavía'), '', ...partir('añade lo primero con «a»: una vpc, un bucket… y ve conectando lo demás. aquí no se crea nada en la nube.', 34).map(l => '    ' + gris(l)))
    const debajo = this.debajo(columnas), espacio = alto ? alto - 8 - debajo.length : Infinity, señalada = modo === 'elegir' ? opciones[this.opcion]?.cosa ?? actual : actual, añade = modo === 'añadir' ? opciones[this.opcion] : undefined
    const cuerpo = conFicha(lineas, foco, columnas, espacio, n => añade?.pieza ? this.fichaDe(añade.pieza, n) : añade?.servicio ? [...encabezar(añade.servicio, '', n), ...partir((serviciosNube.find(s => s.titulo === añade.servicio)?.que_es ?? '').toLowerCase(), n)] : m.cosas.length ? columnas < 70 ? [] : this.conLoSeñalado(n, espacio, alto ? alto - 8 : Infinity, señalada) : [], aviso ? 2 : 0)
    const detalle = modo === 'añadir' ? ' · añadir' : actual && modo !== 'lista' && modo !== 'salir' ? ` · ${m.llamar(actual)}${modo === 'elegir' ? ` · ${this.pedido!.titulo}` : modo === 'opciones' ? ` · ${this.valor!.titulo}` : ''}` : this.cambiado ? ' · sin guardar' : ''
    const titulo = `018  CONSTRUIR · ${m.receta}${detalle}`
    return cabecera('recetas', alto ? cortar(titulo, columnas - 5) : titulo, { columnas, alto, dentro: true }) + (cuerpo.length ? cuerpo : ventana(lineas, foco, espacio)).map(l => alto ? cortar(l, columnas) : l).join('\n')
      + (debajo.length ? '\n' + debajo.join('\n') : '') + '\n\n' + pie(this.teclas(), alto ? columnas : Infinity)
  }

  // Lo que se pregunta, o lo que le falta a lo señalado.
  private debajo(columnas: number) {
    const { m, modo, actual } = this, linea = (t: string) => ['', ...partir(t, Math.max(columnas - 4, 20)).map(l => '  ' + amarillo(l))]
    if (modo === 'añadir') return this.buscando || this.filtro ? ['', `  ${amarillo('f')} ${this.filtro}${this.buscando ? '▏' : ''}`] : []
    if (modo === 'salir') return linea(`«${m.receta}» tiene cambios sin guardar`)
    if (modo === 'quitar') {
      const van = m.dependen(actual!)
      return linea(`quitar «${m.llamar(actual!)}»${van.length ? `: ${van.length === 1 ? 'depende' : 'dependen'} de ella ${cortar(van.map(v => m.llamar(v)).join(', '), 200)}` : ''}`)
    }
    const avisos = m.avisos().filter(a => a.cosa === actual), dicho = [...m.faltas().filter(f => f.cosa === actual), ...avisos].map(f => f.razon)
    if (modo === 'cosa' || modo === 'escribir') {
      const explica = (this.valor?.def ?? this.pedido?.def)?.explica
      return explica ? ['', ...partir(explica.trim().toLowerCase(), Math.max(columnas - 4, 20)).map(l => '  ' + gris(l))] : []
    }
    if (modo !== 'lista' || !dicho.length) return []
    const [ofrece] = avisos.flatMap(a => a.ofrece?.length ? [a.ofrece] : []), mas = ofrece?.length === 1 ? m.conLoSuyo(ofrece[0], actual!) : []
    return [
      ...linea(`${m.llamar(actual!)}: ${[...new Set(dicho)].join(' · ')}`),
      ...ofrece ? partir(`o ${ofrece.map(p => buscarPieza(p)!.titulo).join(', o ')}${mas.length ? `, y antes ${mas.map(p => p.titulo).join(' y ')}` : ''}`, Math.max(columnas - 4, 20)).map(l => '  ' + gris(l)) : [],
    ]
  }

  private teclas() {
    const cosa = this.modo === 'cosa', valor = cosa ? this.valor : undefined, pedido = cosa ? this.pedido : undefined
    switch (this.modo) {
      case 'lista': return this.m.cosas.length ? `a añadir · enter abrir${this.actual && this.ofrecidas(this.actual).length ? ' · o arreglarlo' : ''} · d quitar · e esquema · g guardar · x lanzar · esc salir` : 'a añadir · esc salir'
      case 'añadir': return this.buscando ? 'enter dejar el filtro · esc quitarlo' : `enter ${this.lista()[this.opcion]?.servicio ? 'abrir' : 'añadir'} · f buscar en todas · esc volver`
      case 'cosa': return !valor && !pedido ? 'esc volver' : `enter ${valor ? 'cambiar' : 'conectar'}${valor && pedido ? ' · c conectar' : ''}${valor && this.m.cosa(this.actual!).valores.has(valor.nombre) ? ' · s lo de serie' : ''} · a avanzado · esc volver`
      case 'elegir': return `${this.pedido!.varios ? 'espacio marcar · ' : ''}enter elegir · esc volver`
      case 'opciones': return 'enter elegir · esc volver'
      case 'escribir': return 'enter guardar · ctrl+u vaciar · esc dejarlo'
      case 'quitar': return this.m.dependen(this.actual!).length ? 'enter quitar solo eso · t quitar todo · esc dejarlo' : 'enter quitar · esc dejarlo'
      case 'salir': return 'g guardar y salir · s salir sin guardar · esc seguir'
    }
  }
}
