// =============================================================================
// [CORE] ANALIZADOR DE YAML
// Convierte un texto en nodos con su línea. Acepta, rechaza y numera igual que
// go.yaml.in/yaml/v3, para que un archivo propio dé el mismo diagnóstico en las
// dos versiones. scannerc.go y parserc.go de esa librería, portados sin los
// comentarios: Copyright (c) 2006-2011 Kirill Simonov, licencia MIT.
// =============================================================================

export interface Nodo {
  clase: 'texto' | 'lista' | 'mapa' | 'alias'
  linea: number
  etiqueta: string
  valor: string
  hijos: Nodo[]
  alias?: Nodo
  // Dónde empieza, y si es un texto entre comillas («|» si va en bloque) o un
  // grupo entre llaves: lo que hace falta para cambiarlo en su sitio.
  inicio: number
  columna: number
  comilla: Comilla
  llaves: boolean
}
type Comilla = '' | '"' | "'" | '|'

interface Marca { indice: number; linea: number; columna: number }
type Tipo = 'inicio' | 'fin' | 'version' | 'directiva' | 'documento' | 'fin documento' | 'mapa' | 'lista' | 'fin bloque'
  | '[' | ']' | '{' | '}' | ',' | '-' | 'clave' | 'valor' | 'alias' | 'ancla' | 'etiqueta' | 'texto'
interface Ficha { tipo: Tipo; desde: Marca; hasta: Marca; valor: string; sufijo: string; comilla: Comilla }
interface ClaveSimple { posible: boolean; obligada: boolean; numero: number; marca: Marca }

const fin = '\0'
const blanco = (c: string) => c === ' ' || c === '\t'
const salto = (c: string) => c === '\n' || c === '\r' || c === '\x85' || c === '\u2028' || c === '\u2029'
const saltoOFin = (c: string) => c === fin || salto(c)
const hueco = (c: string) => blanco(c) || saltoOFin(c)
const alfa = (c: string) => /[\w-]/.test(c)
const hexadecimal = (c: string) => /[\da-fA-F]/.test(c)
const escapes: Record<string, string> = { 0: '\0', a: '\x07', b: '\b', t: '\t', '\t': '\t', n: '\n', v: '\v', f: '\f', r: '\r', e: '\x1b', ' ': ' ', '"': '"', "'": "'", '\\': '\\', N: '\x85', _: '\xa0', L: '\u2028', P: '\u2029' }
const prefijoComun = 'tag:yaml.org,2002:'

export function errorYaml(problema: string, linea = 0) {
  return new Error(linea ? `línea ${linea}: el yaml no se entiende (${problema})` : `yaml: ${problema}`)
}

// -----------------------------------------------------------------------------
// FICHAS
// -----------------------------------------------------------------------------

class Lector {
  private indice = 0
  private linea = 0
  private columna = 0
  private fichas: Ficha[] = []
  private leidas = 0
  private lista = false
  private empezado = false
  private nivel = 0
  private sangria = -1
  private sangrias: number[] = []
  private claves: ClaveSimple[] = []
  // De qué ficha empieza cada clave posible, con sus descuidos: al cerrar unas llaves vacías,
  // Go olvida que podían ser una clave. De ahí sale la razón de algunos errores.
  private claveDe = new Map<number, number>()
  private admiteClave = true

  constructor(private texto: string) {}

  mirar() {
    if (!this.lista) {
      while (true) {
        if (this.fichas.length > 2) {
          const cual = this.claveDe.get(this.leidas)
          if (cual === undefined || !this.vigente(this.claves[cual])) break
        }
        this.siguiente()
      }
      this.lista = true
    }
    return this.fichas[0]
  }

  saltar() {
    this.lista = false
    this.leidas++
    return this.fichas.shift()!
  }

  private c(n = 0) { return this.texto[this.indice + n] ?? fin }
  private marca(): Marca { return { indice: this.indice, linea: this.linea, columna: this.columna } }

  private avanzar(n = 1) {
    const leido = this.texto.slice(this.indice, this.indice + n)
    this.indice += n
    this.columna += n
    return leido
  }

  private avanzarLinea() {
    const c = this.c()
    this.indice += c === '\r' && this.c(1) === '\n' ? 2 : 1
    this.columna = 0
    this.linea++
    return c === '\u2028' || c === '\u2029' ? c : '\n'
  }

  private falla(problema: string, desde?: Marca): never {
    const linea = desde?.linea || this.linea
    throw errorYaml(problema, linea && linea + 1)
  }

  private poner(tipo: Tipo, desde = this.marca(), hasta = desde, extra: Partial<Ficha> = {}, lugar = this.fichas.length) {
    // Lo que ya se leyó no se puede cambiar: va al final.
    this.fichas.splice(lugar < 0 ? this.fichas.length : lugar, 0, { tipo, desde, hasta, valor: '', sufijo: '', comilla: '', ...extra })
  }

  private ponerSigno(tipo: Tipo, largo = 1) {
    const desde = this.marca()
    this.avanzar(largo)
    this.poner(tipo, desde, this.marca())
  }

  private limiteDocumento() {
    const tres = this.texto.slice(this.indice, this.indice + 3)
    return this.columna === 0 && (tres === '---' || tres === '...') && hueco(this.c(3))
  }

  private siguiente() {
    if (!this.empezado) {
      this.empezado = true
      this.claves.push({ posible: false, obligada: false, numero: 0, marca: this.marca() })
      return this.poner('inicio')
    }
    const antes = this.marca()
    this.saltarHuecos()
    this.cerrarSangria(this.columna, antes)
    const c = this.c(), sigue = hueco(this.c(1)), flujo = this.nivel > 0
    if (c === fin) {
      if (this.columna) { this.columna = 0; this.linea++ }
      this.cerrarTodo()
      return this.poner('fin')
    }
    if (this.columna === 0 && c === '%') {
      this.cerrarTodo()
      return this.directiva()
    }
    if (this.limiteDocumento()) {
      this.cerrarTodo()
      return this.ponerSigno(c === '-' ? 'documento' : 'fin documento', 3)
    }
    if (c === '[' || c === '{') {
      this.guardarClave()
      this.claves.push({ posible: false, obligada: false, numero: this.leidas + this.fichas.length, marca: this.marca() })
      if (++this.nivel > 10000) this.falla('exceeded max depth of 10000', this.marca())
      this.admiteClave = true
      return this.ponerSigno(c)
    }
    if (c === ']' || c === '}') {
      this.quitarClave()
      if (flujo) { this.nivel--; this.claveDe.delete(this.claves.pop()!.numero) }
      this.admiteClave = false
      return this.ponerSigno(c)
    }
    if (c === ',') {
      this.quitarClave()
      this.admiteClave = true
      return this.ponerSigno(c)
    }
    if (c === '-' && sigue) {
      if (!flujo) this.abrirBloque('lista', 'block sequence entries are not allowed in this context')
      this.quitarClave()
      this.admiteClave = true
      return this.ponerSigno(c)
    }
    if (c === '?' && (flujo || sigue)) {
      if (!flujo) this.abrirBloque('mapa', 'mapping keys are not allowed in this context')
      this.quitarClave()
      this.admiteClave = !flujo
      return this.ponerSigno('clave')
    }
    if (c === ':' && (flujo || sigue)) return this.valor()
    if ((c === '|' || c === '>') && !flujo) {
      this.quitarClave()
      this.admiteClave = true
      return this.bloque(c === '|')
    }
    if (c === '*' || c === '&' || c === '!' || c === "'" || c === '"') {
      this.guardarClave()
      this.admiteClave = false
      return c === '!' ? this.etiqueta() : c === '*' || c === '&' ? this.ancla(c === '&') : this.entrecomillado(c)
    }
    if (!'\t-?:,[]{}#&*!|>\'"%@`'.includes(c) || (c === '-' && !blanco(this.c(1))) || (!flujo && (c === '?' || c === ':') && !sigue)) {
      this.guardarClave()
      this.admiteClave = false
      return this.plano()
    }
    this.falla('found character that cannot start any token', this.marca())
  }

  private saltarHuecos() {
    while (true) {
      if (this.columna === 0 && this.c() === '\ufeff') this.avanzar()
      while (this.c() === ' ' || ((this.nivel > 0 || !this.admiteClave) && this.c() === '\t')) this.avanzar()
      if (this.c() === '#') this.saltarComentarios()
      if (!salto(this.c())) return
      this.avanzarLinea()
      if (!this.nivel) this.admiteClave = true
    }
  }

  // Las líneas de comentario seguidas se saltan juntas, también si llevan un
  // tabulador delante, que en cualquier otro sitio sería un error.
  private saltarComentarios() {
    this.saltarLinea()
    while (/^[ \t\r\n\x85\u2028\u2029]{0,511}#/.test(this.texto.slice(this.indice, this.indice + 512))) {
      while (this.c() !== '#') if (salto(this.c())) this.avanzarLinea(); else this.avanzar()
      this.saltarLinea()
    }
  }

  private saltarLinea() { while (!saltoOFin(this.c())) this.avanzar() }

  private vigente(k: ClaveSimple) {
    if (!k.posible) return false
    if (k.marca.linea >= this.linea && k.marca.indice + 1024 >= this.indice) return true
    if (k.obligada) this.falla("could not find expected ':'", k.marca)
    return k.posible = false
  }

  private guardarClave() {
    if (!this.admiteClave) return
    this.quitarClave()
    this.claves[this.claves.length - 1] = {
      posible: true, obligada: !this.nivel && this.sangria === this.columna, numero: this.leidas + this.fichas.length, marca: this.marca(),
    }
    this.claveDe.set(this.leidas + this.fichas.length, this.claves.length - 1)
  }

  private quitarClave() {
    const k = this.claves.at(-1)!
    if (!k.posible) return
    if (k.obligada) this.falla("could not find expected ':'", k.marca)
    k.posible = false
    this.claveDe.delete(k.numero)
  }

  private abrirBloque(tipo: 'mapa' | 'lista', problema: string) {
    if (!this.admiteClave) this.falla(problema, this.marca())
    this.sangrar(this.columna, tipo, this.marca())
  }

  private sangrar(columna: number, tipo: Tipo, marca: Marca, lugar?: number) {
    if (this.nivel || this.sangria >= columna) return
    this.sangrias.push(this.sangria)
    this.sangria = columna
    if (this.sangrias.length > 10000) this.falla('exceeded max depth of 10000', this.claves.at(-1)!.marca)
    this.poner(tipo, marca, marca, {}, lugar)
  }

  private cerrarSangria(columna: number, marca: Marca) {
    if (this.nivel) return
    while (this.sangria > columna) {
      this.poner('fin bloque', marca)
      this.sangria = this.sangrias.pop()!
    }
  }

  private cerrarTodo() {
    this.cerrarSangria(-1, this.marca())
    this.quitarClave()
    this.admiteClave = false
  }

  private valor() {
    const k = this.claves.at(-1)!
    if (this.vigente(k)) {
      const lugar = k.numero - this.leidas
      this.poner('clave', k.marca, k.marca, {}, lugar)
      this.sangrar(k.marca.columna, 'mapa', k.marca, lugar)
      k.posible = false
      this.claveDe.delete(k.numero)
      this.admiteClave = false
    } else {
      if (!this.nivel) this.abrirBloque('mapa', 'mapping values are not allowed in this context')
      this.admiteClave = !this.nivel
    }
    this.ponerSigno('valor')
  }

  private leerMientras(vale: (c: string) => boolean) {
    let leido = ''
    while (vale(this.c())) leido += this.avanzar()
    return leido
  }

  private directiva() {
    const desde = this.marca()
    this.avanzar()
    const nombre = this.leerMientras(alfa)
    if (!nombre) this.falla('could not find expected directive name', desde)
    if (!hueco(this.c())) this.falla('found unexpected non-alphabetical character', desde)
    this.leerMientras(blanco)
    if (nombre === 'YAML') {
      const numero = () => {
        const n = this.leerMientras(c => /\d/.test(c))
        if (n.length > 2) this.falla('found extremely long version number', desde)
        if (!n) this.falla('did not find expected version number', desde)
        return Number(n)
      }
      const mayor = numero()
      if (this.c() !== '.') this.falla("did not find expected digit or '.' character", desde)
      this.avanzar()
      this.poner('version', desde, this.marca(), { valor: `${mayor}.${numero()}` })
    } else if (nombre === 'TAG') {
      const valor = this.mango(true, desde)
      if (!blanco(this.c())) this.falla('did not find expected whitespace', desde)
      this.leerMientras(blanco)
      const sufijo = this.uri('', desde)
      if (!hueco(this.c())) this.falla('did not find expected whitespace or line break', desde)
      this.poner('directiva', desde, this.marca(), { valor, sufijo })
    } else this.falla('found unknown directive name', desde)
    this.finDeLinea(desde)
  }

  private finDeLinea(desde: Marca) {
    this.leerMientras(blanco)
    if (this.c() === '#') this.saltarLinea()
    if (!saltoOFin(this.c())) this.falla('did not find expected comment or line break', desde)
    if (salto(this.c())) this.avanzarLinea()
  }

  private ancla(define: boolean) {
    const desde = this.marca()
    this.avanzar()
    const valor = this.leerMientras(alfa)
    if (!valor || !(hueco(this.c()) || '?:,]}%@`'.includes(this.c()))) this.falla('did not find expected alphabetic or numeric character', desde)
    this.poner(define ? 'ancla' : 'alias', desde, this.marca(), { valor })
  }

  private etiqueta() {
    const desde = this.marca()
    let valor = '', sufijo: string
    if (this.c(1) === '<') {
      this.avanzar(2)
      sufijo = this.uri('', desde)
      if (this.c() !== '>') this.falla("did not find the expected '>'", desde)
      this.avanzar()
    } else {
      valor = this.mango(false, desde)
      if (valor.length > 1 && valor.endsWith('!')) sufijo = this.uri('', desde)
      else {
        sufijo = this.uri(valor, desde)
        valor = '!'
        if (!sufijo) [valor, sufijo] = [sufijo, valor]
      }
    }
    if (!hueco(this.c())) this.falla('did not find expected whitespace or line break', desde)
    this.poner('etiqueta', desde, this.marca(), { valor, sufijo })
  }

  private mango(directiva: boolean, desde: Marca) {
    if (this.c() !== '!') this.falla("did not find expected '!'", desde)
    const mango = this.avanzar() + this.leerMientras(alfa)
    if (this.c() === '!') return mango + this.avanzar()
    if (directiva && mango !== '!') this.falla("did not find expected '!'", desde)
    return mango
  }

  private uri(inicio: string, desde: Marca) {
    let leido = ''
    while (alfa(this.c()) || ";/?:@&=+$,.!~*'()[]%".includes(this.c())) {
      if (this.c() !== '%') { leido += this.avanzar(); continue }
      let octetos = ''
      while (this.c() === '%') {
        if (!hexadecimal(this.c(1)) || !hexadecimal(this.c(2))) this.falla('did not find URI escaped octet', desde)
        octetos += this.avanzar(3)
      }
      try { leido += decodeURIComponent(octetos) }
      catch { this.falla('found an incorrect leading UTF-8 octet', desde) }
    }
    if (!leido && !inicio) this.falla('did not find expected tag URI', desde)
    return inicio.slice(1) + leido
  }

  private bloque(literal: boolean) {
    const desde = this.marca()
    this.avanzar()
    let recorte = '', aumento = 0
    const leerRecorte = () => { if (this.c() === '+' || this.c() === '-') recorte = this.avanzar() }
    leerRecorte()
    if (/\d/.test(this.c())) {
      if (this.c() === '0') this.falla('found an indentation indicator equal to 0', desde)
      aumento = Number(this.avanzar())
      if (!recorte) leerRecorte()
    }
    this.finDeLinea(desde)
    let hasta = this.marca(), sangria = aumento && Math.max(this.sangria, 0) + aumento
    const saltos = () => {
      let leidos = '', maxima = 0
      hasta = this.marca()
      while (true) {
        while ((!sangria || this.columna < sangria) && this.c() === ' ') this.avanzar()
        maxima = Math.max(maxima, this.columna)
        if ((!sangria || this.columna < sangria) && this.c() === '\t') this.falla('found a tab character where an indentation space is expected', desde)
        if (!salto(this.c())) break
        leidos += this.avanzarLinea()
        hasta = this.marca()
      }
      sangria ||= Math.max(maxima, this.sangria + 1, 1)
      return leidos
    }
    let valor = '', primero = '', resto = saltos(), blancoAntes = false
    while (this.columna === sangria && this.c() !== fin) {
      const blancoAhora = blanco(this.c())
      if (!literal && !blancoAntes && !blancoAhora && primero === '\n') valor += resto ? '' : ' '
      else valor += primero
      valor += resto
      blancoAntes = blancoAhora
      valor += this.leerMientras(c => !saltoOFin(c))
      primero = saltoOFin(this.c()) && this.c() !== fin ? this.avanzarLinea() : ''
      resto = saltos()
    }
    if (recorte !== '-') valor += primero
    if (recorte === '+') valor += resto
    this.poner('texto', desde, hasta, { valor, comilla: '|' })
  }

  private entrecomillado(comilla: '"' | "'") {
    const desde = this.marca(), simple = comilla === "'"
    this.avanzar()
    let valor = ''
    while (true) {
      if (this.limiteDocumento()) this.falla('found unexpected document indicator', desde)
      if (this.c() === fin) this.falla('found unexpected end of stream', desde)
      let enSalto = false
      while (!hueco(this.c())) {
        if (simple && this.c() === "'" && this.c(1) === "'") { this.avanzar(2); valor += "'" }
        else if (this.c() === comilla) break
        else if (!simple && this.c() === '\\' && salto(this.c(1))) {
          this.avanzar()
          this.avanzarLinea()
          enSalto = true
          break
        } else if (!simple && this.c() === '\\') valor += this.escape(desde)
        else valor += this.avanzar()
      }
      if (this.c() === comilla) break
      const h = this.huecos(enSalto)
      valor += h.saltado ? unir(h.primero, h.resto) : h.blancos
    }
    this.avanzar()
    this.poner('texto', desde, this.marca(), { valor, comilla })
  }

  private escape(desde: Marca) {
    const c = this.c(1), largo = { x: 2, u: 4, U: 8 }[c]
    if (!largo) {
      if (!Object.hasOwn(escapes, c)) this.falla('found unknown escape character', desde)
      this.avanzar(2)
      return escapes[c]
    }
    this.avanzar(2)
    for (let i = 0; i < largo; i++) if (!hexadecimal(this.c(i))) this.falla('did not find expected hexdecimal number', desde)
    const codigo = parseInt(this.texto.slice(this.indice, this.indice + largo), 16)
    if ((codigo >= 0xd800 && codigo <= 0xdfff) || codigo > 0x10ffff) this.falla('found invalid Unicode character escape code', desde)
    this.avanzar(largo)
    return String.fromCodePoint(codigo)
  }

  private huecos(saltado: boolean, tabulador?: () => void) {
    let blancos = '', primero = '', resto = ''
    while (blanco(this.c()) || salto(this.c())) {
      if (blanco(this.c())) {
        if (saltado && this.c() === '\t') tabulador?.()
        const leido = this.avanzar()
        if (!saltado) blancos += leido
      } else if (saltado) resto += this.avanzarLinea()
      else {
        blancos = ''
        primero = this.avanzarLinea()
        saltado = true
      }
    }
    return { blancos, primero, resto, saltado }
  }

  private plano() {
    const desde = this.marca(), sangria = this.sangria + 1
    let hasta = desde, valor = '', pendiente = '', saltado = false
    while (!this.limiteDocumento() && this.c() !== '#') {
      while (!hueco(this.c())) {
        const c = this.c()
        if ((c === ':' && hueco(this.c(1))) || (this.nivel && ',?[]{}'.includes(c))) break
        valor += pendiente + this.avanzar()
        pendiente = ''
        saltado = false
        hasta = this.marca()
      }
      if (!blanco(this.c()) && !salto(this.c())) break
      const h = this.huecos(false, () => {
        if (this.columna < sangria) this.falla('found a tab character that violates indentation', desde)
      })
      saltado = h.saltado
      pendiente = saltado ? unir(h.primero, h.resto) : h.blancos
      if (!this.nivel && this.columna < sangria) break
    }
    if (saltado) this.admiteClave = true
    this.poner('texto', desde, hasta, { valor })
  }
}

function unir(primero: string, resto: string) {
  return primero === '\n' ? resto || ' ' : primero + resto
}

// -----------------------------------------------------------------------------
// NODOS
// -----------------------------------------------------------------------------

class Analizador {
  private fichas: Lector
  private anclas = new Map<string, Nodo>()
  private prefijos = new Map<string, string>()

  constructor(texto: string) { this.fichas = new Lector(texto) }

  documento() {
    const { fichas } = this
    fichas.mirar()
    fichas.saltar()
    let ficha = fichas.mirar()
    if (ficha.tipo === 'fin') return
    const explicito = this.es('version', 'directiva', 'documento')
    this.directivas()
    ficha = fichas.mirar()
    if (explicito) {
      if (ficha.tipo !== 'documento') this.falla('did not find expected <document start>', ficha)
      fichas.saltar()
      ficha = fichas.mirar()
    }
    const raiz = explicito && this.es('version', 'directiva', 'documento', 'fin documento', 'fin') ? vacio(ficha.desde) : this.nodo(true)
    fichas.mirar()
    return raiz
  }

  private es(...tipos: Tipo[]) { return tipos.includes(this.fichas.mirar().tipo) }

  private falla(problema: string, ficha: Ficha, desde?: Marca): never {
    throw errorYaml(problema, desde?.linea || ficha.desde.linea)
  }

  private directivas() {
    let version = false
    while (this.es('version', 'directiva')) {
      const ficha = this.fichas.mirar()
      if (ficha.tipo === 'version') {
        if (version) this.falla('found duplicate %YAML directive', ficha)
        if (ficha.valor !== '1.1') this.falla('found incompatible YAML document', ficha)
        version = true
      } else {
        if (this.prefijos.has(ficha.valor)) this.falla('found duplicate %TAG directive', ficha)
        this.prefijos.set(ficha.valor, ficha.sufijo)
      }
      this.fichas.saltar()
    }
    if (!this.prefijos.has('!')) this.prefijos.set('!', '!')
    if (!this.prefijos.has('!!')) this.prefijos.set('!!', prefijoComun)
  }

  private nodo(bloque: boolean, sinSangria = false): Nodo {
    const { fichas } = this
    const inicio = fichas.mirar()
    if (inicio.tipo === 'alias') {
      const alias = this.anclas.get(inicio.valor)
      fichas.saltar()
      if (!alias) throw errorYaml(`unknown anchor '${inicio.valor}' referenced`)
      return crear('alias', inicio.desde, '', inicio.valor, alias)
    }
    let ancla: string | undefined, marca: Ficha | undefined
    for (let i = 0; i < 2; i++) {
      if (ancla === undefined && this.es('ancla')) ancla = fichas.saltar().valor
      else if (!marca && this.es('etiqueta')) marca = fichas.saltar()
    }
    const ficha = fichas.mirar()
    const etiqueta = marca ? this.etiqueta(marca, inicio.desde) : ''
    const anclar = (n: Nodo) => {
      if (ancla !== undefined) this.anclas.set(ancla, n)
      return n
    }
    const coleccion = (clase: 'lista' | 'mapa') => anclar(crear(clase, inicio.desde, etiqueta && etiqueta !== '!' ? etiqueta : clase === 'lista' ? '!!seq' : '!!map'))
    const texto = (valor: string, comilla: Comilla) => anclar(crear('texto', inicio.desde,
      etiqueta && etiqueta !== '!' ? etiqueta : comilla ? '!!str' : valor === '<<' ? '!!merge' : resolver(valor).etiqueta, valor, undefined, comilla))
    if (sinSangria && ficha.tipo === '-') return this.listaSinSangria(coleccion('lista'))
    if (ficha.tipo === 'texto') {
      fichas.saltar()
      return texto(ficha.valor, ficha.comilla)
    }
    if (ficha.tipo === '[') return this.listaEnLinea(coleccion('lista'))
    if (ficha.tipo === '{') return this.mapaEnLinea(coleccion('mapa'))
    if (bloque && ficha.tipo === 'lista') return this.lista(coleccion('lista'))
    if (bloque && ficha.tipo === 'mapa') return this.mapa(coleccion('mapa'))
    if (ancla !== undefined || etiqueta) return texto('', '')
    this.falla('did not find expected node content', ficha, inicio.desde)
  }

  private etiqueta({ valor, sufijo, desde: sitio }: Ficha, desde: Marca) {
    const larga = valor ? (this.prefijos.get(valor) ?? '') + (this.prefijos.has(valor) ? sufijo : '') : sufijo
    if (!larga) throw errorYaml('found undefined tag handle', desde.linea || sitio.linea)
    return larga.startsWith(prefijoComun) ? '!!' + larga.slice(prefijoComun.length) : larga
  }

  private lista(n: Nodo) {
    const { desde } = this.fichas.saltar()
    while (!this.es('fin bloque')) {
      const ficha = this.fichas.mirar()
      if (ficha.tipo !== '-') this.falla("did not find expected '-' indicator", ficha, desde)
      this.fichas.saltar()
      n.hijos.push(this.es('-', 'fin bloque') ? vacio(ficha.hasta) : this.nodo(true))
    }
    this.fichas.saltar()
    return n
  }

  private listaSinSangria(n: Nodo) {
    while (this.es('-')) {
      const { hasta } = this.fichas.saltar()
      n.hijos.push(this.es('-', 'clave', 'valor', 'fin bloque') ? vacio(hasta) : this.nodo(true))
    }
    return n
  }

  private mapa(n: Nodo) {
    const { desde } = this.fichas.saltar()
    const dato = () => {
      const { hasta } = this.fichas.saltar()
      return this.es('clave', 'valor', 'fin bloque') ? vacio(hasta) : this.nodo(true, true)
    }
    while (!this.es('fin bloque')) {
      const ficha = this.fichas.mirar()
      if (ficha.tipo !== 'clave') this.falla('did not find expected key', ficha, desde)
      n.hijos.push(dato())
      n.hijos.push(this.es('valor') ? dato() : vacio(this.fichas.mirar().desde))
    }
    this.fichas.saltar()
    return n
  }

  private separador(cierre: ']' | '}', desde: Marca) {
    const ficha = this.fichas.mirar()
    if (ficha.tipo !== ',') this.falla(`did not find expected ',' or '${cierre}'`, ficha, desde)
    this.fichas.saltar()
  }

  private valorEnLinea(cierre: ']' | '}') {
    let { desde } = this.fichas.mirar()
    if (this.es('valor')) {
      this.fichas.saltar()
      if (!this.es(',', cierre)) return this.nodo(false)
      if (cierre === '}') desde = this.fichas.mirar().desde
    }
    return vacio(desde)
  }

  private listaEnLinea(n: Nodo) {
    n.llaves = true
    const { desde } = this.fichas.saltar()
    for (let primera = true; !this.es(']'); primera = false) {
      if (!primera) this.separador(']', desde)
      if (this.es('clave')) {
        const par = crear('mapa', this.fichas.saltar().desde, '!!map')
        par.llaves = true
        par.hijos.push(this.es('valor', ',', ']') ? vacio(this.fichas.saltar().hasta) : this.nodo(false))
        par.hijos.push(this.valorEnLinea(']'))
        this.fichas.mirar()
        n.hijos.push(par)
      } else if (!this.es(']')) n.hijos.push(this.nodo(false))
    }
    this.fichas.saltar()
    return n
  }

  private mapaEnLinea(n: Nodo) {
    n.llaves = true
    const { desde } = this.fichas.saltar()
    for (let primera = true; !this.es('}'); primera = false) {
      if (!primera) this.separador('}', desde)
      if (this.es('clave')) {
        this.fichas.saltar()
        n.hijos.push(this.es('valor', ',', '}') ? vacio(this.fichas.mirar().desde) : this.nodo(false))
        n.hijos.push(this.valorEnLinea('}'))
      } else if (!this.es('}')) n.hijos.push(this.nodo(false), vacio(this.fichas.mirar().desde))
    }
    this.fichas.saltar()
    return n
  }
}

function crear(clase: Nodo['clase'], desde: Marca, etiqueta: string, valor = '', alias?: Nodo, comilla: Comilla = ''): Nodo {
  return { clase, linea: desde.linea + 1, etiqueta, valor, hijos: [], alias, inicio: desde.indice, columna: desde.columna, comilla, llaves: false }
}

function vacio(desde: Marca) { return crear('texto', desde, '!!null') }

// Un texto vacío, o solo con comentarios, no tiene nodo.
export function analizar(texto: string): Nodo | undefined {
  if (/[^\t\n\r\x20-\x7e\x85\xa0-\ud7ff\ud800-\udfff\ue000-\ufffd]/.test(texto)) throw errorYaml('control characters are not allowed')
  return new Analizador(texto.replace(/^\ufeff/, '')).documento()
}

// -----------------------------------------------------------------------------
// TEXTOS SIN COMILLAS
// -----------------------------------------------------------------------------

const fijos = new Map<string, { etiqueta: string; dato: unknown }>()
const fijar = (etiqueta: string, dato: unknown, ...textos: string[]) => { for (const t of textos) fijos.set(t, { etiqueta, dato }) }
fijar('!!bool', true, 'true', 'True', 'TRUE')
fijar('!!bool', false, 'false', 'False', 'FALSE')
fijar('!!null', null, '', '~', 'null', 'Null', 'NULL')
fijar('!!float', NaN, '.nan', '.NaN', '.NAN')
fijar('!!float', Infinity, '.inf', '.Inf', '.INF', '+.inf', '+.Inf', '+.INF')
fijar('!!float', -Infinity, '-.inf', '-.Inf', '-.INF')
fijar('!!merge', '<<', '<<')

const decimal = /^[-+]?(\.\d+|\d+(\.\d*)?)([eE][-+]?\d+)?$/
const fecha = /^\d{4}-(\d{1,2})-(\d{1,2})([Tt]\d{1,2}:\d{1,2}:\d{1,2}(\.\d+)?(Z|[-+]\d\d:\d\d)| \d{1,2}:\d{1,2}:\d{1,2}(\.\d+)?)?$/

function entero(texto: string) {
  const [, signo, cifras] = /^([-+]?)(0[xX][\da-fA-F]+|0[bB][01]+|0[oO]?[0-7]+|0|[1-9]\d*)$/.exec(texto) ?? []
  if (!cifras) return
  const n = BigInt(cifras.replace(/^0(?=[0-7])/, '0o'))
  if (signo ? n > (signo === '-' ? 1n << 63n : (1n << 63n) - 1n) : n >= 1n << 64n) return
  return signo === '-' ? -Number(n) : Number(n)
}

export function resolver(texto: string): { etiqueta: string; dato: unknown } {
  const fijo = fijos.get(texto)
  if (fijo) return fijo
  if (/^[-+\d]/.test(texto)) {
    const [, mes, dia] = fecha.exec(texto) ?? []
    if (mes && +mes >= 1 && +mes <= 12 && +dia >= 1 && +dia <= new Date(Date.UTC(+texto.slice(0, 4), +mes, 0)).getUTCDate()) return { etiqueta: '!!timestamp', dato: texto }
    const cifras = texto.replaceAll('_', ''), n = entero(cifras)
    if (n !== undefined) return { etiqueta: '!!int', dato: n }
    if (decimal.test(cifras) && Number.isFinite(Number(cifras))) return { etiqueta: '!!float', dato: Number(cifras) }
  } else if (texto[0] === '.' && decimal.test(texto)) return { etiqueta: '!!float', dato: Number(texto) }
  return { etiqueta: '!!str', dato: texto }
}
