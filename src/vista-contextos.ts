// =============================================================================
// [UI] 001 · CONTEXTO
// Los contextos con su sesión, los fijos y aparte los temporales (los labs); elegir uno,
// pegar credenciales, iniciar sso, crear uno nuevo o quitar uno temporal. «v» enseña la
// orden de quién soy de cada uno. Un emulador no se conecta: se arranca y se para.
// =============================================================================

import { amarillo, gris } from './color'
import { prepararHogar } from './configuracion'
import { enmascarar, prepararConexion, type PasoConexion } from './conectar'
import { archivo, clases, ErrorContextos, esDelEmulador, guardar, listar, retirar, sesion, si, sinPerfil } from './contextos'
import { cabecera, pie, pintarFilas, type Fila } from './dibujo'
import { emuladorDisponible as emulador, manejarEmulador } from './emulador'
import { mirarLinea, ponerLinea, sinContextos } from './linea'
import { hogar } from './opciones'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { lineaDe } from './trabajo'

interface FilaContexto { nombre: string; resumen: string; estado: string; orden: string; origen: string; temporal: boolean; emulador: boolean; real: boolean; actual: boolean }

const verSiempre = () => { try { return hogar().prefs.ver_ordenes === 'siempre' } catch { return false } }

export class VistaContextos implements Vista {
  readonly nombre = 'contexto'
  private pantalla?: Pantalla
  private filas: FilaContexto[] = []
  private cursor = 0
  private cargado = false
  private error = ''
  private ver = new Set<number>()
  private todas = false
  private porQuitar = ''                  // sobre el que se pulsó d una vez: la segunda lo quita
  private pedida = 0

  cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    return this.mirar()
  }

  alVolver() { return this.mirar() }

  private async mirar() {
    const pedida = ++this.pedida
    let filas: FilaContexto[] = [], error = ''
    try { filas = await leerFilas() } catch (e) {
      error = e instanceof ErrorContextos ? e.message : 'no se pudieron leer los contextos'
      ponerLinea(error)
    }
    // Ya se ha vuelto a mirar: lo que llega es de antes.
    if (pedida !== this.pedida) return
    if (!this.cargado) this.todas = verSiempre()
    Object.assign(this, { filas, error, cargado: true })
    this.cursor = Math.max(0, Math.min(this.cursor || filas.findIndex(f => f.actual), filas.length - 1))
    this.pantalla?.repintar()
  }

  async tecla(t: Tecla): Promise<Respuesta | undefined> {
    const { porQuitar } = this, movido = mover(this.cursor, this.filas.length, t)
    this.porQuitar = ''
    if (movido !== undefined) { this.cursor = movido; return }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'n': return { abrir: new VistaNuevo() }
      case 'v':
        if (t.shift) this.todas = !this.todas
        else if (!this.ver.delete(this.cursor)) this.ver.add(this.cursor)
        return
    }
    const f = this.filas[this.cursor]
    if (!f) return
    const { nombre } = f
    switch (t.name) {
      case 'a': case 'x':
        if (!f.emulador) return { aviso: `«${nombre}» es una cuenta, no un emulador` }
        return { abrir: enElEmulador(nombre, t.name === 'a' ? 'arrancar' : 'parar') }
      case 'p': case 's':
        if (f.emulador) return { aviso: `«${nombre}» no se conecta: a lo arranca y x lo para` }
        return t.name === 'p' ? { abrir: new VistaPegar(nombre) } : iniciarSesion(nombre)
      case 'return': return this.cambiar(nombre, false)
      case 'd':
        if (f.emulador) return { aviso: `«${nombre}» es el emulador y no se quita: x lo para` }
        if (!f.temporal) return { aviso: `«${nombre}» es fijo y no se quita · si es de usar y tirar: nubeiro contexto ${nombre} --temporal sí` }
        if (porQuitar === nombre) return this.cambiar(nombre, true)
        this.porQuitar = nombre
        return { aviso: `d otra vez para quitar «${nombre}»: se borra su perfil, con sus credenciales` }
    }
  }

  private async cambiar(nombre: string, quitar: boolean): Promise<Respuesta> {
    let aviso: string
    try {
      const a = archivo(), { cs, actual } = await listar(a, hogar().perfil.region ?? ''), c = cs.find(c => c.nombre === nombre)
      if (!c) return { aviso: `no hay ningún contexto «${nombre}»` }
      if (quitar) {
        if (!c.esTemporal || esDelEmulador(a, c)) return { aviso: `«${nombre}» no se quita` }
        aviso = `«${nombre}» quitado`
        for (const [, clave, valor] of retirar(a, c, cs, actual)) {
          if (clave === 'perfil') aviso += ' · perfil ' + valor.replace(`${nombre} · `, '')
          if (clave === 'sin limpiar') aviso += ' · sin limpiar ' + valor
        }
        this.cursor = 0
      } else {
        a.actual = nombre
        guardar(a)
        aviso = `ahora en «${nombre}»`
      }
    } catch { return { aviso: 'no se pudo cambiar el contexto' } }
    void this.mirar()
    return { aviso }
  }

  pintar(columnas: number, alto: number) {
    const { filas } = this, arriba = cabecera('contexto', '001  CONTEXTO', { columnas, alto }), f = filas[this.cursor], lineas: string[] = []
    if (!this.cargado) lineas.push('  ' + gris('mirando los contextos…'))
    else if (this.error) lineas.push('  ' + amarillo('✗ ' + this.error))
    else if (!filas.length) lineas.push('  ' + gris('ninguno · n para crear uno'))
    if (filas.length) lineas.push(...pintarFilas(filas.map(({ nombre, resumen, estado, origen, orden, real, temporal }, i) => ({
      clave: nombre, valor: resumen, estado, origen, avisa: real, rotulo: filas[i - 1]?.temporal === temporal ? undefined : temporal ? 'temporales' : 'fijos',
      debajo: orden && (this.todas || this.ver.has(i)) ? ['$ ' + orden] : [],
    })), this.cursor))
    const acciones = f?.emulador ? 'a arrancar · x parar' : 'p pegar credenciales · ' + (f?.temporal ? 'd quitar' : 's iniciar sso')
    return arriba + [...lineas, '', pie(`enter usar · ${acciones} · n nuevo · v ver órdenes · esc inicio · q salir`, alto ? columnas : Infinity)].join('\n')
  }
}

async function leerFilas(): Promise<FilaContexto[]> {
  prepararHogar()
  const a = archivo(), region = hogar().perfil.region ?? '', { actual } = await listar(a, region)
  // MOTIVO -> Se listan dos veces, como en Go: cuál es el actual y cuáles hay. Las pruebas
  // de paridad comparan cada orden que se lanza.
  const { cs, guardia } = await listar(a, region)
  if (!actual) ponerLinea(sinContextos)
  const filas = await Promise.all(cs.map(async c => {
    const falta = sinPerfil(c), esActual = c.nombre === actual?.nombre, real = si(c.real), s = falta && !esActual ? undefined : await sesion(c, guardia)
    // MOTIVO -> La sesión del actual ya está mirada: la línea sale de aquí sin volver a
    // preguntar.
    if (s && esActual) ponerLinea(lineaDe(c.nombre, c.region, s), { c, s })
    return {
      nombre: c.nombre, resumen: `${c.clase} · ${c.region}` + (real ? ' · real' : ''), estado: falta ?? s!.estado, orden: falta ? '' : s!.orden, origen: c.origen,
      temporal: c.esTemporal, emulador: si(clases[c.clase]?.emulador), real, actual: esActual,
    }
  }))
  // MOTIVO -> El emulador se ofrece aunque no se haya arrancado nunca: si no, desde la
  // pantalla no habría por dónde empezar.
  if (emulador && !filas.some(f => f.nombre === emulador.contexto)) filas.push({
    nombre: emulador.contexto, resumen: `${emulador.clase} · ${emulador.region}`, estado: `sin arrancar · en ${emulador.equipo}`, orden: '', origen: 'catálogo',
    temporal: false, emulador: true, real: false, actual: false,
  })
  // Los fijos primero y los temporales después, cada grupo en su orden.
  return filas.sort((a, b) => Number(a.temporal) - Number(b.temporal))
}

const filasDePasos = (pasos: PasoConexion[], ver: boolean) => pintarFilas(pasos.map(({ clave, valor, origen, codigo, nota, ordenes }): Fila => ({
  marca: codigo ? '✗' : nota ? '·' : '✓', clave, valor, origen, avisa: !!codigo, debajo: ver ? ordenes?.map(o => '$ ' + o) : [],
})), -1)

// -----------------------------------------------------------------------------
// CÓMO FUE
// -----------------------------------------------------------------------------

type Trabajo = (v: VistaResultado, pantalla: Pantalla) => Promise<PasoConexion[] | void>

// Lo que tarda, paso a paso, y cómo acabó. Volver no lo corta.
class VistaResultado implements Vista {
  readonly nombre = 'contexto'
  pasos: PasoConexion[] = []
  ahora?: PasoConexion                    // lo que está haciendo: va el último, sin marca de hecho
  private error = ''
  private listo = false
  private ver = false

  constructor(private titulo: string, private espera: string, private trabajo: Trabajo) {}

  async cargar(pantalla?: Pantalla) {
    // Si falla a medias, lo ya hecho se queda a la vista.
    try { this.pasos = await this.trabajo(this, pantalla!) ?? this.pasos } catch (e) { this.error = (e as Error).message }
    this.ahora = undefined
    await mirarLinea(true)
    this.listo = true
    this.ver = verSiempre()
  }

  tecla({ name }: Tecla): Respuesta | undefined {
    switch (name) {
      case 'return': case 'escape': case 'left': return { volver: true }
      case 'q': return { salir: true }
      case 'v': this.ver = !this.ver
    }
  }

  pintar(columnas: number, alto: number) {
    const pasos = this.ahora ? [...this.pasos, { ...this.ahora, nota: true }] : this.pasos
    return cabecera('contexto', '001  CONTEXTO · ' + this.titulo, { columnas, alto, dentro: true }) + [
      ...!this.listo && !pasos.length ? ['  ' + gris(this.espera)] : [], ...this.error ? ['  ' + amarillo('✗ ' + this.error)] : [],
      ...pasos.length ? filasDePasos(pasos, this.ver) : [], '', pie('enter seguir · v ver órdenes · q salir', columnas),
    ].join('\n')
  }
}

const termina = 'esperando a que termine…'

function enElEmulador(nombre: string, que: 'arrancar' | 'parar') {
  return new VistaResultado(`${nombre} · ${que}`, que === 'arrancar' ? 'arrancando… la primera vez construye la imagen y tarda un minuto' : termina, (v, pantalla) => manejarEmulador(nombre, que, {
    hecho(p) {
      v.ahora = undefined
      v.pasos.push({ ...p, ordenes: p.orden.split('\n') })
      pantalla.repintar()
    },
    progreso(clave, valor) {
      v.ahora = { clave, valor }
      pantalla.repintar()
    },
  }))
}

// Suelta la terminal para la orden de inicio de sesión (abre el navegador y enseña un
// código) y, al volver, comprueba.
async function iniciarSesion(nombre: string): Promise<Respuesta> {
  try {
    const e = await prepararConexion(nombre)
    if (!e.tipo.inicia) return { aviso: `«${nombre}» no se conecta con sso; pulsa p para pegar credenciales` }
    return { abrir: new VistaResultado(`${nombre} · iniciar sesión`, termina, (_, pantalla) => e.iniciar(undefined, pantalla.soltar)) }
  } catch (e) { return { aviso: (e as Error).message } }
}

// -----------------------------------------------------------------------------
// PEGAR CREDENCIALES
// -----------------------------------------------------------------------------

// Recoge el bloque, lo enseña enmascarado al instante y, con enter en una línea vacía, lo
// escribe y lo comprueba.
class VistaPegar implements Vista {
  readonly nombre = 'contexto'
  private pantalla?: Pantalla
  private como = ''
  private lineas: string[] = []
  private escrita = ''
  private pasos: PasoConexion[] = []
  private error = ''
  private estado: 'escribe' | 'envía' | 'hecho' = 'escribe'
  private ver = false

  constructor(private contexto: string) {}

  get escribiendo() { return this.estado !== 'hecho' }

  async cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    this.ver = verSiempre()
    try { this.como = (await this.preparar()).tipo.como ?? '' } catch (e) { this.error = (e as Error).message }
  }

  private async preparar() {
    const e = await prepararConexion(this.contexto)
    if (e.tipo.inicia) throw new Error(`«${this.contexto}» se conecta con sso; pulsa s`)
    return e
  }

  pegar(texto: string) { if (this.estado === 'escribe') this.anadir(texto) }

  // Mete texto pegado o escrito, partiendo por líneas.
  private anadir(texto: string) {
    const [primera, ...resto] = texto.replace(/\r\n?/g, '\n').split('\n')
    this.escrita += primera
    for (const l of resto) {
      if (this.escrita.trim()) this.lineas.push(this.escrita)
      this.escrita = l
    }
  }

  private async enviar() {
    this.estado = 'envía'
    this.error = ''
    let pasos: PasoConexion[] = [], error = ''
    try { pasos = await (await this.preparar()).iniciar(this.lineas.join('\n')) } catch (e) { error = (e as Error).message }
    await mirarLinea(true)
    // GUARD -> El resultado sale a la vez que sus teclas: a la vista antes, invita a pegar
    // otra vez y lo pegado se pierde.
    Object.assign(this, { pasos, error, estado: 'hecho' })
    this.pantalla?.repintar()
  }

  tecla(t: Tecla): Respuesta | undefined {
    if (this.estado === 'envía') return
    if (this.estado === 'hecho') {
      switch (t.name) {
        case 'return': case 'escape': return { volver: true }
        case 'q': return { salir: true }
        case 'v': this.ver = !this.ver; return
        case 'r': Object.assign(this, { lineas: [], escrita: '', pasos: [], error: '', estado: 'escribe', ver: false })
      }
      return
    }
    if (t.name === 'escape') return { volver: true }
    if (t.name !== 'return') { this.escrita = escribir(this.escrita, t); return }
    if (this.escrita || !this.lineas.length) this.anadir('\n')
    else void this.enviar()
  }

  pintar(columnas: number, alto: number) {
    const visibles = [...this.lineas, ...this.escrita ? [this.escrita] : []]
    return cabecera('contexto', `001  CONTEXTO · ${this.contexto} · pegar credenciales`, { columnas, alto, dentro: true }) + [
      '  ' + (this.como || 'pega el bloque de credenciales y pulsa enter dos veces'), '',
      ...visibles.length ? visibles.map(l => `  ${gris('│')} ${enmascarar(l)}`) : ['  ' + gris('│')], '',
      ...this.estado === 'envía' ? ['  ' + gris('guardando y comprobando…')] : [], ...this.error ? ['  ' + amarillo('✗ ' + this.error)] : [],
      ...this.pasos.length ? filasDePasos(this.pasos, this.ver) : [], '',
      pie(this.estado === 'hecho' ? 'enter seguir · r pegar otra vez · v ver órdenes · q salir' : 'pega y pulsa enter dos veces · esc volver', columnas),
    ].join('\n')
  }
}

// -----------------------------------------------------------------------------
// NUEVO
// -----------------------------------------------------------------------------

// Pide el nombre de un contexto nuevo y pasa a pegar sus credenciales.
class VistaNuevo implements Vista {
  readonly nombre = 'contexto'
  readonly escribiendo = true
  private escrito = ''

  tecla(t: Tecla): Respuesta | undefined {
    if (t.name === 'escape') return { volver: true }
    if (t.name === 'return') return this.escrito ? { cambiar: new VistaPegar(this.escrito) } : undefined
    if (!/[ /]/.test(t.sequence)) this.escrito = escribir(this.escrito, t)
  }

  pintar(columnas: number, alto: number) {
    return cabecera('contexto', '001  CONTEXTO · nuevo', { columnas, alto, dentro: true })
      + `  nombre del contexto (será también el del perfil de aws cli)\n\n  ▸ ${this.escrito}▏\n\n` + pie('enter seguir · esc volver', columnas)
  }
}
