// =============================================================================
// [CORE] JMESPATH
// Saca datos de una respuesta JSON con las mismas reglas que
// github.com/jmespath/go-jmespath v0.4.0, del que es un port: Copyright 2015
// James Saryerwinnie, licencia Apache 2.0. Sin las extensiones que traen otras
// librerías: «a.mi-clave» es un error aquí y no una resta.
// =============================================================================

import { escribirJSON } from './plano'

type Evaluar = (v: any) => any
interface Expresion { evaluar: Evaluar; nombre?: unknown; corte?: boolean }
interface Ficha { tipo: string; valor: string }

// Una expresión sin evaluar («&campo»), que se pasa a sort_by y compañía.
class Referencia { constructor(readonly evaluar: Evaluar) {} toJSON() { return {} } }

const fuerzas: Record<string, number> = {
  '|': 1, '||': 2, '&&': 3, '==': 5, '<': 5, '<=': 5, '>': 5, '>=': 5, '!=': 5, '[]': 9, '*': 20, '[?': 21, '.': 40, '!': 45, '{': 50, '[': 55, '(': 60,
}
const identidad: Expresion = { evaluar: v => v }

// -----------------------------------------------------------------------------
// FICHAS
// -----------------------------------------------------------------------------

function cerrarEn(texto: string, desde: number, cierre: string) {
  for (let i = desde; i < texto.length; i++) {
    if (texto[i] === cierre) return i
    if (texto[i] === '\\') i++
  }
  throw new Error('falta ' + cierre)
}

function partir(texto: string) {
  const fichas: Ficha[] = []
  let i = 0
  while (i < texto.length) {
    const resto = texto.slice(i), c = texto[i]
    const simple = /^(\|\||<=|>=|!=|==|&&|\[\?|\[\]|[|<>!=&[.*,:{}\]()@])/.exec(resto)?.[0]
    const palabra = /^[A-Za-z_]\w*/.exec(resto)?.[0], numero = /^(-\d*|\d+)/.exec(resto)?.[0]
    if (palabra) { fichas.push({ tipo: 'palabra', valor: palabra }); i += palabra.length }
    else if (numero) { fichas.push({ tipo: 'numero', valor: numero }); i += numero.length }
    else if (simple) { fichas.push({ tipo: simple, valor: simple }); i += simple.length }
    else if (c === '"' || c === '`') {
      const fin = cerrarEn(texto, i + 1, c), dentro = texto.slice(i + 1, fin)
      if (c === '"') fichas.push({ tipo: 'entre comillas', valor: JSON.parse(`"${dentro}"`) })
      else fichas.push({ tipo: 'json', valor: dentro.replaceAll('\\`', '`') })
      i = fin + 1
    } else if (c === "'") {
      let valor = ''
      for (i++; texto[i] !== "'"; i++) {
        if (i >= texto.length) throw new Error("falta '")
        if (texto[i] === '\\' && texto[i + 1] === "'") i++
        valor += texto[i]
      }
      fichas.push({ tipo: 'texto', valor })
      i++
    } else if (/[ \t\n\r]/.test(c)) i++
    else throw new Error('carácter desconocido')
  }
  return [...fichas, { tipo: 'fin', valor: '' }]
}

// -----------------------------------------------------------------------------
// EXPRESIONES
// -----------------------------------------------------------------------------

class Compilador {
  private i = 0
  private fichas: Ficha[]

  constructor(texto: string) { this.fichas = partir(texto) }

  todo() {
    const e = this.expresion(0)
    if (!this.es('fin')) throw new Error('sobra algo al final')
    return e.evaluar
  }

  private es(...tipos: string[]) { return tipos.includes(this.fichas[this.i].tipo) }

  private exigir(tipo: string) {
    if (!this.es(tipo)) throw new Error(`se esperaba ${tipo}`)
    this.i++
  }

  private expresion(fuerza: number): Expresion {
    let izquierda = this.principio(this.fichas[this.i++])
    while (fuerza < (fuerzas[this.fichas[this.i].tipo] ?? 0)) izquierda = this.seguir(this.fichas[this.i++].tipo, izquierda)
    return izquierda
  }

  private principio({ tipo, valor }: Ficha): Expresion {
    switch (tipo) {
      case 'json': { const dato = JSON.parse(valor); return { evaluar: () => dato } }
      case 'texto': return { evaluar: () => valor, nombre: valor }
      case 'palabra': return campo(valor)
      case 'entre comillas':
        if (this.es('(')) throw new Error('una función no va entre comillas')
        return campo(valor)
      case '*': return valores(identidad, this.es(']') ? identidad : this.derecha('*'))
      case '[?': return this.filtro(identidad)
      case '{': return this.objeto()
      case '[]': return proyectar(aplanar(identidad), this.derecha('[]'))
      case '[':
        if (this.es('numero', ':')) {
          // BUNKER -> La referencia da por buena una lista mal cerrada aquí, y
          // falla al evaluarla.
          let indice: Expresion
          try { indice = this.indice() }
          catch { return { evaluar: () => { throw new Error('expresión vacía') } } }
          return this.conIndice(identidad, indice)
        }
        if (this.es('*') && this.fichas[this.i + 1].tipo === ']') {
          this.i += 2
          return proyectar(identidad, this.derecha('*'))
        }
        return this.lista()
      case '@': return identidad
      case '&': { const { evaluar } = this.expresion(0); return { evaluar: () => new Referencia(evaluar) } }
      case '!': { const { evaluar } = this.expresion(fuerzas['!']); return { evaluar: v => falso(evaluar(v)) } }
      case '(': {
        const e = this.expresion(0)
        this.exigir(')')
        return e
      }
    }
    throw new Error(`no vale ${tipo}`)
  }

  private seguir(tipo: string, izquierda: Expresion): Expresion {
    const a = izquierda.evaluar
    switch (tipo) {
      case '.': {
        if (this.es('*')) { this.i++; return valores(izquierda, this.derecha('.')) }
        return encadenar(izquierda, this.trasPunto(fuerzas['.']))
      }
      case '|': return encadenar(izquierda, this.expresion(fuerzas['|']))
      case '||': { const b = this.expresion(fuerzas['||']).evaluar; return { evaluar: v => { const x = a(v); return falso(x) ? b(v) : x } } }
      case '&&': { const b = this.expresion(fuerzas['&&']).evaluar; return { evaluar: v => { const x = a(v); return falso(x) ? x : b(v) } } }
      case '(': {
        const { nombre } = izquierda, args: Evaluar[] = []
        while (!this.es(')')) {
          args.push(this.expresion(0).evaluar)
          if (this.es(',')) this.i++
        }
        this.i++
        return { evaluar: v => llamar(nombre, args.map(f => f(v))), nombre }
      }
      case '[?': return this.filtro(izquierda)
      case '[]': return proyectar(aplanar(izquierda), this.derecha('[]'))
      case '[':
        if (this.es('numero', ':')) return this.conIndice(izquierda, this.indice())
        this.exigir('*')
        this.exigir(']')
        return proyectar(izquierda, this.derecha('*'))
    }
    if (!Object.hasOwn(comparadores, tipo)) throw new Error(`no vale ${tipo}`)
    const b = this.expresion(fuerzas[tipo]).evaluar, comparar = comparadores[tipo]
    return { evaluar: v => comparar(a(v), b(v)) }
  }

  private entero() {
    const { valor } = this.fichas[this.i], n = Number(valor)
    if (valor === '-' || !Number.isSafeInteger(n)) throw new Error('no es un número')
    this.i++
    return n
  }

  private indice(): Expresion {
    if (!this.es(':') && this.fichas[this.i + 1].tipo !== ':') {
      const n = this.entero()
      this.exigir(']')
      return { evaluar: v => Array.isArray(v) ? v.at(n) ?? null : null }
    }
    const partes: (number | undefined)[] = [undefined, undefined, undefined]
    let parte = 0
    while (!this.es(']') && parte < 3) {
      if (this.es(':')) { parte++; this.i++ }
      else if (this.es('numero')) partes[parte] = this.entero()
      else throw new Error('se esperaba un número')
    }
    this.exigir(']')
    return { evaluar: v => Array.isArray(v) ? cortar(v, partes) : null, corte: true }
  }

  private conIndice(izquierda: Expresion, indice: Expresion) {
    const e = encadenar(izquierda, indice)
    return indice.corte ? proyectar(e, this.derecha('*')) : e
  }

  private filtro(izquierda: Expresion): Expresion {
    const condicion = this.expresion(0).evaluar
    this.exigir(']')
    const derecha = this.es('[]') ? identidad : this.derecha('[?')
    return { evaluar: v => {
      const lista = intentar(izquierda, v)
      return Array.isArray(lista) ? recoger(lista.filter(x => !falso(condicion(x))), derecha) : null
    } }
  }

  private derecha(tipo: string): Expresion {
    if ((fuerzas[this.fichas[this.i].tipo] ?? 0) < 10) return identidad
    if (this.es('[', '[?')) return this.expresion(fuerzas[tipo])
    this.exigir('.')
    return this.trasPunto(fuerzas[tipo])
  }

  private trasPunto(fuerza: number): Expresion {
    if (this.es('palabra', 'entre comillas', '*')) return this.expresion(fuerza)
    if (this.es('[')) { this.i++; return this.lista() }
    this.exigir('{')
    return this.objeto()
  }

  private lista(): Expresion {
    const partes: Evaluar[] = []
    while (true) {
      partes.push(this.expresion(0).evaluar)
      if (this.es(']')) break
      this.exigir(',')
    }
    this.i++
    return { evaluar: v => v == null ? null : partes.map(f => f(v)) }
  }

  private objeto(): Expresion {
    const partes: [string, Evaluar][] = []
    while (true) {
      if (!this.es('palabra', 'entre comillas')) throw new Error('se esperaba una clave')
      const clave = this.fichas[this.i++].valor
      this.exigir(':')
      partes.push([clave, this.expresion(0).evaluar])
      if (this.es(',')) this.i++
      else if (this.es('}')) { this.i++; break }
    }
    return { evaluar: v => v == null ? null : Object.fromEntries(partes.map(([k, f]) => [k, f(v)])) }
  }
}

// -----------------------------------------------------------------------------
// EVALUACIÓN
// -----------------------------------------------------------------------------

const esObjeto = (v: unknown): v is Record<string, any> => !!v && typeof v === 'object' && !Array.isArray(v) && !(v instanceof Referencia)

function campo(nombre: string): Expresion {
  return { evaluar: v => esObjeto(v) && Object.hasOwn(v, nombre) ? v[nombre] : null, nombre }
}

function encadenar(a: Expresion, b: Expresion): Expresion { return { evaluar: v => b.evaluar(a.evaluar(v)) } }

function recoger(lista: any[], { evaluar }: Expresion) { return lista.map(evaluar).filter(v => v != null) }

function proyectar(izquierda: Expresion, derecha: Expresion): Expresion {
  return { evaluar: v => { const lista = izquierda.evaluar(v); return Array.isArray(lista) ? recoger(lista, derecha) : null } }
}

// Un fallo a la izquierda de estas proyecciones es «nada», no un error.
function intentar({ evaluar }: Expresion, v: unknown) { try { return evaluar(v) } catch { return null } }

function aplanar(izquierda: Expresion): Expresion {
  return { evaluar: v => { const lista = intentar(izquierda, v); return Array.isArray(lista) ? lista.flat() : null } }
}

function valores(izquierda: Expresion, derecha: Expresion): Expresion {
  return { evaluar: v => {
    const mapa = intentar(izquierda, v)
    if (!esObjeto(mapa)) return null
    const lista = Object.values(mapa)
    // BUNKER -> La referencia evalúa antes un «nada» por cada clave.
    return recoger([...lista.map(() => null), ...lista], derecha)
  } }
}

function falso(v: unknown) {
  return v == null || v === false || v === '' || (Array.isArray(v) ? !v.length : esObjeto(v) && !Object.keys(v).length)
}

function iguales(a: any, b: any): boolean {
  if (Array.isArray(a) && Array.isArray(b)) return a.length === b.length && a.every((x, i) => iguales(x, b[i]))
  if (!esObjeto(a) || !esObjeto(b)) return a === b
  const claves = Object.keys(a)
  return claves.length === Object.keys(b).length && claves.every(k => Object.hasOwn(b, k) && iguales(a[k], b[k]))
}

const numeros = (f: (a: number, b: number) => boolean) => (a: unknown, b: unknown) => typeof a === 'number' && typeof b === 'number' ? f(a, b) : null
const comparadores: Record<string, (a: unknown, b: unknown) => boolean | null> = {
  '==': iguales, '!=': (a, b) => !iguales(a, b),
  '<': numeros((a, b) => a < b), '<=': numeros((a, b) => a <= b), '>': numeros((a, b) => a > b), '>=': numeros((a, b) => a >= b),
}

function cortar(lista: unknown[], [desde, hasta, paso = 1]: (number | undefined)[]) {
  if (!paso) throw new Error('el paso no puede ser 0')
  const n = lista.length, atras = paso < 0
  const limitar = (i: number) => i < 0 ? Math.max(i + n, atras ? -1 : 0) : i >= n ? (atras ? n - 1 : n) : i
  const inicio = desde === undefined ? (atras ? n - 1 : 0) : limitar(desde), fin = hasta === undefined ? (atras ? -1 : n) : limitar(hasta)
  const cortada: unknown[] = []
  for (let i = inicio; atras ? i > fin : i < fin; i += paso) cortada.push(lista[i])
  return cortada
}

// -----------------------------------------------------------------------------
// FUNCIONES
// -----------------------------------------------------------------------------

type Clase = 'numero' | 'texto' | 'lista' | 'objeto' | 'numeros' | 'textos' | 'referencia' | 'todo'
const clases: Record<Clase, (v: any) => boolean> = {
  numero: v => typeof v === 'number', texto: v => typeof v === 'string', lista: Array.isArray, objeto: esObjeto,
  numeros: v => Array.isArray(v) && v.every(clases.numero), textos: v => Array.isArray(v) && v.every(clases.texto),
  referencia: v => v instanceof Referencia, todo: () => true,
}

function elegir(lista: any[], mejor: (a: any, b: any) => boolean, clave: Evaluar = v => v) {
  if (lista.length < 2) return lista[0] ?? null
  const claves = lista.map(clave)
  if (!clases.numeros(claves) && !clases.textos(claves)) throw new Error('se comparan números o textos')
  return lista[claves.reduce((elegida, k, i) => mejor(k, claves[elegida]) ? i : elegida, 0)]
}

const mayor = (a: any, b: any) => a > b, menor = (a: any, b: any) => a < b
const orden = (a: any, b: any) => a < b ? -1 : a > b ? 1 : 0

const funciones: Record<string, [string, (...args: any[]) => unknown]> = {
  length: ['texto|lista|objeto', v => typeof v === 'string' ? [...v].length : Object.keys(v).length],
  starts_with: ['texto texto', (v, x) => v.startsWith(x)],
  ends_with: ['texto texto', (v, x) => v.endsWith(x)],
  abs: ['numero', Math.abs],
  ceil: ['numero', Math.ceil],
  floor: ['numero', Math.floor],
  avg: ['numeros', v => v.reduce((a: number, b: number) => a + b, 0) / v.length],
  sum: ['numeros', v => v.reduce((a: number, b: number) => a + b, 0)],
  contains: ['lista|texto todo', (v, x) => {
    if (typeof v === 'string') return typeof x === 'string' && v.includes(x)
    if (v.some((y: unknown) => (Array.isArray(x) && Array.isArray(y)) || (esObjeto(x) && esObjeto(y)))) throw new Error('no se comparan')
    return v.includes(x)
  }],
  map: ['referencia lista', (f, v) => v.map(f.evaluar)],
  max: ['numeros|textos', v => elegir(v, mayor)],
  min: ['numeros|textos', v => elegir(v, menor)],
  max_by: ['lista referencia', (v, f) => elegir(v, mayor, f.evaluar)],
  min_by: ['lista referencia', (v, f) => elegir(v, menor, f.evaluar)],
  type: ['todo', v => v == null ? 'null' : Array.isArray(v) ? 'array' : v instanceof Referencia ? fallar() : typeof v],
  keys: ['objeto', Object.keys],
  values: ['objeto', Object.values],
  sort: ['textos|numeros', v => [...v].sort(orden)],
  // BUNKER -> Ordena la lista de la respuesta, no una copia: lo que se saque
  // después de ella sale ya ordenado, como en la referencia.
  sort_by: ['lista referencia', (v, f) => {
    if (v.length < 2) return v
    const claves = new Map<unknown, any>(v.map((x: unknown, i: number) => [i, f.evaluar(x)]))
    if (!clases.numeros([...claves.values()]) && !clases.textos([...claves.values()])) throw new Error('se ordenan números o textos')
    const ordenada = v.map((x: unknown, i: number) => [claves.get(i), x]).sort(([a]: any[], [b]: any[]) => orden(a, b))
    ordenada.forEach(([, x]: unknown[], i: number) => { v[i] = x })
    return v
  }],
  join: ['texto textos', (s, v) => v.join(s)],
  reverse: ['lista|texto', v => typeof v === 'string' ? [...v].reverse().join('') : [...v].reverse()],
  to_array: ['todo', v => Array.isArray(v) ? v : [v]],
  to_string: ['todo', v => typeof v === 'string' ? v : escribirJSON(v)],
  to_number: ['todo', v => {
    if (typeof v !== 'string') return typeof v === 'number' ? v : v instanceof Referencia ? fallar() : null
    return /^[-+]?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?$/.test(v) && Number.isFinite(Number(v)) ? Number(v) : null
  }],
}

function fallar(): never { throw new Error('tipo desconocido') }

function llamar(nombre: unknown, args: any[]) {
  if (nombre === 'not_null' || nombre === 'merge') {
    if (!args.length) throw new Error('faltan argumentos')
    if (nombre === 'not_null') return args.find(v => v != null) ?? null
    if (!args.every(esObjeto)) throw new Error('se unen objetos')
    return Object.assign({}, ...args)
  }
  if (typeof nombre !== 'string' || !Object.hasOwn(funciones, nombre)) throw new Error('función desconocida')
  const [firma, funcion] = funciones[nombre], tipos = firma.split(' ')
  if (tipos.length !== args.length || !tipos.every((t, i) => t.split('|').some(c => clases[c as Clase](args[i])))) throw new Error('argumentos no válidos')
  return funcion(...args) ?? null
}

export function compilar(expresion: string) { return new Compilador(expresion).todo() }

export function consultar(datos: unknown, expresion: string): unknown { return compilar(expresion)(datos) }
