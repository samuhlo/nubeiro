// =============================================================================
// [UI] 015 · OPCIONES
// El perfil y las preferencias por apartados, con una ficha que dice qué es cada cosa.
// Cada línea se cambia en su sitio. En el apartado de ia se elige el motor viendo su
// sesión, se entra y se sale: los motores se miran aparte, que lanza sus programas.
// =============================================================================

import { coincide } from './buscar'
import { amarillo, gris } from './color'
import { prepararHogar } from './configuracion'
import { cabecera, conFicha, cortar, encabezar, enPares, partir, pie, rellenar, ancho } from './dibujo'
import { hayPrograma } from './lanzar'
import { lineaActual } from './linea'
import { comoSeEntra, decirEstado, gruposDe, leerMotores, mirar, modelosDe, motorElegido, ordenDeEntrar, rotulo, salir, type Motor } from './motores'
import { aplicarOpcion, hogar, opciones, type Opcion } from './opciones'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'

const explicacion: Record<string, string> = {
  identidad: 'la identidad en uso: un juego con nombre de sufijo, nombre completo y etiquetas. guarda varias (nubeiro identidad guardar) y cambia de una a otra; lo demás del perfil es común a todas.',
  alumno: 'el sufijo de tus nombres: es el {alumno} de los patrones y de las etiquetas. cambiarlo cambia cómo se llama todo lo que se cree después.',
  nombre_completo: 'tu nombre entero, para las recetas que lo piden en un nombre o en una página ({perfil.nombre_completo}).',
  etiquetas: 'una etiqueta que lleva todo lo que crea nubeiro, además de name. las de un encargo abierto se suman a estas.',
  patrones: 'cómo se llama un recurso de este tipo si la receta o la variante no dicen otra cosa. {alumno} es tu sufijo y {papel} lo pone cada receta (publica, privada, web…).',
  region: 'la región de un contexto que no dice la suya.',
  ver_ordenes: '«a petición»: las órdenes de aws salen al pulsar v o con --ordenes. «siempre»: salen sin pedirlas.',
  recetas_por: 'cómo se agrupan las recetas al abrir su lista. en la pantalla, m cambia de una a otra.',
  mirar_versiones: 'si al abrir la pantalla nubeiro mira si hay una versión más nueva en tu canal y lo dice. es una petición a github, como mucho cada seis horas.',
  'ia.motor': 'con qué motor de ia pregunta nubeiro (nubeiro ia): claude y openai usan la sesión de n_ein. vacío: no llama a ninguno.',
  'ia.modelo': 'el modelo del motor elegido (nubeiro ia modelo). sin elegir, el de serie del motor: opus con claude, gpt-6.2-sol con openai.',
  'ia.esfuerzo': 'cuánto piensa el modelo antes de contestar (nubeiro ia esfuerzo). sin elegir, el de serie del motor: medium.',
  agente: 'una orden escrita a mano que recibe la petición por la entrada y contesta por la salida. si está puesta, gana al motor.',
}
// Lo que se añade en un apartado: su grupo, cómo se llama y cómo se escribe.
const nuevas: Record<string, [grupo: string, pide: string, forma: string]> = {
  etiquetas: ['etiquetas', 'etiqueta nueva', 'clave=valor'], nombres: ['patrones', 'patrón nuevo', 'tipo=patrón'],
  'por defecto': ['defecto', 'valor por defecto nuevo', 'clave=dato'],
}
const largoDato = 20            // lo que se ve de un dato en la lista; entero, en la ficha
const grupoDe = (clave: string) => /^(etiquetas|patrones|defecto)\./.exec(clave)?.[1] ?? ''
const etiqueta = (o: Opcion) => o.clave.replace(/^(etiquetas|patrones|defecto|ia)\./, '')
const sinMotor = 'elige antes un motor: enter en «motor»'

// Una línea de la lista para elegir. Con «escribir» no es un dato: abre la línea para
// escribir uno.
interface Eleccion { dato: string; texto?: string; nota?: string; grupo?: string; escribir?: boolean }
const leida = (e: Eleccion) => e.texto || e.dato
interface MotorVisto { motor: Motor; estado: string; listo: boolean }

export class VistaOpciones implements Vista {
  readonly nombre = 'opciones'
  private pantalla?: Pantalla
  private lista: Opcion[] = []
  private error = ''
  private cursor = 0
  private modo: '' | 'editar' | 'nueva' | 'renombrar' | 'elegir' = ''
  private entrada = ''
  private elecciones: Eleccion[] = []
  private elegida = 0
  private filtro = ''
  private buscando = false
  private porQuitar = ''
  private motores: MotorVisto[] = []
  private miradas = false
  private errorIA = ''

  constructor() {
    try { prepararHogar() } catch { /* lo dice al leer */ }
    this.leer()
  }

  get escribiendo() { return !!this.modo }

  cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    if (pantalla) void this.mirarMotores()
  }

  // Vuelve a leer, y deja el cursor en esa clave.
  private leer(en = '') {
    try { this.lista = opciones(); this.error = '' } catch (e) { this.lista = []; this.error = (e as Error).message }
    const i = this.lista.findIndex(o => o.clave === en)
    this.cursor = i >= 0 ? i : Math.max(0, Math.min(this.cursor, this.lista.length - 1))
    if (en.startsWith('ia.')) void this.mirarMotores()
  }

  private async mirarMotores() {
    try {
      const vistos = await Promise.all(gruposDe(leerMotores().values()).flatMap(g => g.motores).map(async (motor): Promise<MotorVisto> => {
        const { texto, listo } = decirEstado(motor, await mirar(motor), {}, '', true)
        return { motor, estado: texto, listo }
      }))
      this.motores = vistos
      this.errorIA = ''
    } catch (e) { this.errorIA = (e as Error).message }
    this.miradas = true
    this.pantalla?.repintar()
  }

  private get actual(): Opcion | undefined { return this.lista[this.cursor] }
  private get motor() { return this.lista.find(o => o.clave === 'ia.motor')?.dato ?? '' }

  // Con qué pregunta el motor elegido si no se ha elegido otra cosa.
  private deSerie(clave: string) {
    const { modelo = '', esfuerzo = '' } = this.motores.find(m => m.motor.nombre === this.motor)?.motor.de_serie ?? {}
    return clave === 'ia.modelo' ? modelo : clave === 'ia.esfuerzo' ? esfuerzo : ''
  }

  // -------------------------------------------------------------------------
  // TECLAS
  // -------------------------------------------------------------------------

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const hecho = this.modo === 'elegir' ? this.eligiendo(t) : this.modo ? this.escribiendoDato(t) : this.enLaLista(t)
    return hecho instanceof Promise ? hecho.catch((e): Respuesta => ({ aviso: (e as Error).message })) : hecho
  }

  private enLaLista(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const { porQuitar, actual: o } = this, movido = mover(this.cursor, this.lista.length, t)
    this.porQuitar = ''
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.name === 'q') return { salir: true }
    if (t.name === 'escape' || t.name === 'left') return { ir: 'inicio' }
    if (!o || t.shift) return
    const grupo = grupoDe(o.clave)
    switch (t.name) {
      case 'return': return this.cambiar(o)
      case 'e': case 's':
        if (o.apartado !== 'ia') return
        if (!this.motor) return { aviso: sinMotor }
        return t.name === 'e' ? this.entrar(this.motor) : this.salir(this.motor)
      case 'n':
        if (!nuevas[o.apartado]) return { aviso: 'aquí no se añade nada: n vale en etiquetas, nombres y por defecto' }
        this.escribir('nueva', '')
        return
      case 'r':
        if (!['etiquetas', 'patrones'].includes(grupo)) return { aviso: 'solo cambian de nombre las etiquetas y los patrones' }
        this.escribir('renombrar', '')
        return
      case 'd':
        if (!grupo) return { aviso: 'esta no se quita: cámbiala con enter' }
        // GUARD -> Es una sola tecla sobre el archivo de quien usa nubeiro: se pide dos
        // veces, y cualquier otra tecla lo deja.
        if (porQuitar !== o.clave) { this.porQuitar = o.clave; return { aviso: 'd otra vez para quitar ' + o.clave } }
        return aplicarOpcion(o.clave, '', true).then(() => { this.leer(); return { aviso: `quitada: ${o.clave} (era «${o.dato}»)` } })
    }
  }

  private escribir(modo: 'editar' | 'nueva' | 'renombrar', entrada: string) { this.modo = modo; this.entrada = entrada }

  // Si el dato no vale se dice y se sigue escribiendo: lo tecleado no se pierde.
  private escribiendoDato(t: Tecla): Promise<undefined> | undefined {
    if (t.name === 'escape') { this.modo = ''; return }
    if (t.name !== 'return') { this.entrada = escribir(this.entrada, t); return }
    return this.guardar(this.actual!)
  }

  private async guardar(o: Opcion): Promise<undefined> {
    let en = o.clave
    if (this.modo === 'nueva') {
      const [grupo, , forma] = nuevas[o.apartado], corte = this.entrada.indexOf('='), nombre = this.entrada.slice(0, Math.max(0, corte)).trim()
      if (!nombre) throw new Error('se escribe ' + forma)
      en = `${grupo}.${nombre}`
      await aplicarOpcion(en, this.entrada.slice(corte + 1))
    } else if (this.modo === 'renombrar') {
      const nuevo = this.entrada.trim()
      if (!nuevo) throw new Error('di el nombre nuevo')
      en = `${grupoDe(o.clave)}.${nuevo}`
      await aplicarOpcion(o.clave, undefined, false, nuevo)
    } else await aplicarOpcion(o.clave, this.entrada)
    this.modo = ''
    this.leer(en)
  }

  // Abre lo que toca para cambiar una opción: su lista, si la tiene, o la línea.
  private cambiar(o: Opcion): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (o.clave === 'ia.motor') {
      if (this.errorIA) return { aviso: this.errorIA }
      if (!this.miradas) return { aviso: 'todavía se están mirando los motores' }
      const conGrupos = this.motores.some(m => m.motor.por)
      this.elegir([
        ...this.motores.map(({ motor, estado }) => ({ dato: motor.nombre, nota: estado, grupo: conGrupos ? rotulo(motor.por ?? '') : '' })),
        { dato: '', texto: 'ninguno', nota: 'nubeiro no llama a ninguna ia', grupo: conGrupos ? 'sin ia' : '' },
      ], o.dato)
    } else if (o.clave === 'ia.modelo' || o.clave === 'ia.esfuerzo') {
      if (!this.motor) return { aviso: sinMotor }
      const serie = { dato: '', texto: 'el de serie', nota: this.deSerie(o.clave) || `el que ${this.motor} use si no se dice otro` }
      if (o.clave === 'ia.modelo') return this.elegirModelo(o, serie)
      const m = motorElegido({ motor: this.motor })
      if (!m.con_esfuerzo) return { aviso: `${m.nombre} no tiene esfuerzo que elegir` }
      if (m.esfuerzos?.length) this.elegir([serie, ...m.esfuerzos.map(dato => ({ dato }))], o.dato)
      else this.escribir('editar', o.dato)
    } else if (o.vale) this.elegir(o.vale.map(dato => ({ dato })), o.dato)
    else this.escribir('editar', o.dato)
  }

  // La lista de modelos puede ser una orden del motor.
  private async elegirModelo(o: Opcion, serie: Eleccion): Promise<undefined> {
    this.pantalla?.avisar('pidiendo los modelos…')
    const { modelos = [], fija } = await modelosDe(motorElegido({ motor: this.motor }))
    if (!modelos.length) return void this.escribir('editar', o.dato) as undefined
    this.elegir([serie, ...modelos.map(dato => ({ dato })), ...fija ? [{ dato: '', texto: 'otro…', nota: 'escribe su nombre entero', escribir: true }] : []], o.dato)
  }

  private elegir(elecciones: Eleccion[], ahora: string) {
    this.modo = 'elegir'
    this.elecciones = elecciones
    this.elegida = Math.max(0, elecciones.findLastIndex(e => e.dato === ahora && !e.escribir))
    this.buscando = false
    this.filtro = ''
  }

  private visibles() { return this.filtro ? this.elecciones.filter(e => !e.escribir && coincide(`${e.dato} ${e.texto ?? ''}`, this.filtro)) : this.elecciones }

  private eligiendo(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    if (this.buscando) {
      if (['escape', 'return'].includes(t.name)) this.buscando = false
      if (t.name === 'return') return
      this.filtro = t.name === 'escape' ? '' : escribir(this.filtro, t)
      this.elegida = 0
      return
    }
    const o = this.actual!, visibles = this.visibles(), e = visibles[this.elegida], movido = mover(this.elegida, visibles.length, t)
    if (movido !== undefined) { this.elegida = movido; return }
    if (t.name === 'escape') { this.modo = ''; return }
    if (t.name === 'f') { this.buscando = true; return }
    if (t.name === 'e' && o.clave === 'ia.motor' && e) return e.dato ? this.entrar(e.dato) : { aviso: sinMotor }
    if (t.name !== 'return' || !e) return
    if (e.escribir) { this.escribir('editar', ''); return }
    return aplicarOpcion(o.clave, e.dato).then(() => {
      this.modo = ''
      this.leer(o.clave)
      const sinSesion = o.clave === 'ia.motor' && this.motores.some(m => m.motor.nombre === e.dato && !m.listo)
      return sinSesion ? { aviso: `${e.dato} no tiene sesión: pulsa e para entrar` } : undefined
    })
  }

  // Suelta la terminal al inicio de sesión del motor y, al volver, mira si vale.
  private async entrar(nombre: string): Promise<Respuesta> {
    const m = motorElegido({ motor: nombre })
    if (!hayPrograma(m.programa)) throw new Error(`falta el programa ${m.programa}: instálalo y vuelve a entrar`)
    if (m.sesion?.orden && (await mirar(m)).sesion) throw new Error(`${nombre} ya tiene la sesión abierta`)
    if (!m.entrar) throw new Error(`${nombre} no se abre desde aquí: ${comoSeEntra(m)}`)
    this.modo = ''
    await this.pantalla?.soltar(ordenDeEntrar(m))
    const mirado = await mirar(m)
    let aviso = `${nombre} · el inicio de sesión no terminó; repite con e`
    if (mirado.sesion) {
      const { ia = {}, agente } = hogar().prefs
      if (!ia.motor) await aplicarOpcion('ia.motor', nombre)
      // Sin decir modelo ni esfuerzo: están en la lista.
      const enUso = !ia.motor || ia.motor === nombre
      aviso = `${nombre} · ${enUso ? agente?.trim() ? 'elegido · ' : 'en uso · ' : ''}${decirEstado(m, mirado).texto}`
    }
    this.leer('ia.motor')
    return { aviso }
  }

  private async salir(nombre: string): Promise<Respuesta> {
    await salir(motorElegido({ motor: nombre }))
    void this.mirarMotores()
    return { aviso: `${nombre} · sesión cerrada` }
  }

  // -------------------------------------------------------------------------
  // PINTAR
  // -------------------------------------------------------------------------

  pintar(columnas: number, alto: number, aviso = '') {
    const { actual, lista } = this, arriba = cabecera('opciones', '015  OPCIONES', { linea: lineaActual(), columnas, alto }), pies = (t: string) => pie(t, alto ? columnas : Infinity)
    if (!actual) return `${arriba}  ${amarillo(this.error)}\n\n` + pies('esc inicio · q salir')
    const claves = Math.max(...lista.map(o => ancho(etiqueta(o)))) + 3, datos = Math.min(largoDato, Math.max(...lista.map(o => ancho(o.dato)))), lineas: string[] = []
    let foco = 0
    lista.forEach((o, i) => {
      if (o.apartado !== lista[i - 1]?.apartado) lineas.push('  ' + gris(o.apartado))
      if (i === this.cursor) foco = lineas.length
      const dato = i === this.cursor && this.modo === 'editar' ? this.entrada + '▏' : cortar(o.dato, largoDato) || gris(cortar(this.deSerie(o.clave), largoDato) || '—')
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + rellenar(etiqueta(o), claves) + rellenar(dato, datos))
    })
    const debajo = this.debajo(actual), cuerpo = conFicha(lineas, foco, columnas, alto ? alto - 7 - debajo.length : Infinity, n => this.ficha(actual, n), aviso ? 2 : 0)
    return arriba + [...cuerpo, ...debajo, ''].join('\n') + '\n' + pies(this.teclas(actual))
  }

  private ficha(o: Opcion, n: number) {
    const que = explicacion[o.clave] ?? explicacion[o.clave.split('.')[0]] ?? `un valor que usan las recetas cuando no dicen otro ({perfil.${o.clave}}).`
    const archivo = ['comportamiento', 'ia'].includes(o.apartado) ? 'preferencias.yaml' : 'perfil.yaml', serie = this.deSerie(o.clave)
    const filas = [...encabezar(o.clave, '', n), ...partir(que, n), '', ...enPares([
      ['ahora', o.dato || (serie ? `sin elegir · de serie, ${serie}` : 'sin poner')], ['vale', o.vale?.join(' · ') ?? ''],
      ['origen', o.origen === 'serie' ? `de serie: no está escrito en ${archivo}` : `${o.origen} · ${archivo}`],
    ], n)]
    if (o.apartado !== 'ia') return filas
    // Cómo está cada motor: dice si se puede preguntar ya o hay que entrar antes.
    if (!this.miradas) return [...filas, '', gris('mirando la sesión de los motores…')]
    if (this.errorIA) return [...filas, '', ...partir(this.errorIA, n)]
    const nombres = Math.max(0, ...this.motores.map(m => ancho(m.motor.nombre))), conGrupos = this.motores.some(m => m.motor.por)
    return [...filas, '', ...this.motores.flatMap(({ motor: { nombre, por }, estado }, i) => [
      ...conGrupos && (!i || (this.motores[i - 1].motor.por ?? '') !== (por ?? '')) ? [gris(por ? `por ${por}` : 'sueltos')] : [],
      ...enPares([[rellenar(nombre, nombres), (nombre === this.motor ? 'en uso · ' : '') + estado]], n),
    ])]
  }

  // Lo que sale bajo la lista mientras se elige o se escribe algo nuevo.
  private debajo(o: Opcion) {
    if (this.modo === 'nueva') return ['', `  ${nuevas[o.apartado][1]} (${nuevas[o.apartado][2]}): ${this.entrada}▏`]
    if (this.modo === 'renombrar') return ['', `  nombre nuevo de ${o.clave}: ${this.entrada}▏`]
    if (this.modo !== 'elegir') return []
    const visibles = this.visibles(), textos = Math.max(0, ...visibles.map(e => ancho(leida(e)))) + 3
    return [
      '', ...this.buscando || this.filtro ? [`    ${gris('buscar:')} ${this.filtro}${this.buscando ? '▏' : ''}`] : [],
      ...visibles.flatMap((e, i) => [
        ...e.grupo && e.grupo !== visibles[i - 1]?.grupo ? ['    ' + gris(e.grupo)] : [], (i === this.elegida ? '    ▸ ' : '      ') + (e.nota ? rellenar(leida(e), textos) + gris(e.nota) : leida(e)),
      ]),
      ...visibles.length ? [] : ['      ' + gris('ninguno casa con eso')],
    ]
  }

  private teclas({ clave, apartado }: Opcion) {
    if (this.modo === 'elegir') {
      if (this.buscando) return 'enter dejar el filtro · esc quitarlo'
      return ['j/k mover', clave === 'ia.modelo' && 'f buscar', 'enter elegir', clave === 'ia.motor' && 'e entrar', 'esc dejarlo'].filter(Boolean).join(' · ')
    }
    if (this.modo) return 'enter guardar · esc dejarlo'
    const grupo = grupoDe(clave)
    return [
      'j/k mover', 'enter cambiar', apartado === 'ia' && 'e entrar · s salir', nuevas[apartado] && 'n nueva', ['etiquetas', 'patrones'].includes(grupo) && 'r renombrar', grupo && 'd quitar', 'esc inicio', 'q salir',
    ].filter(Boolean).join(' · ')
  }
}
