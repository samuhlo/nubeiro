// =============================================================================
// [DATA] CAMBIAR UN DATO DE UN YAML
// Las opciones se guardan en archivos que también se editan a mano, con sus
// comentarios. Aquí se cambia, se quita o se renombra una clave tocando solo
// sus líneas: el resto del archivo sale como entró.
// =============================================================================

import { isDeepStrictEqual } from 'node:util'
import { decodificar, interpretar, libre, mapa, pares } from './decodificar'
import { analizar, type Nodo } from './yaml'

type Arbol = Record<string, unknown>
interface Hallazgo {
  clave?: Nodo
  valor?: Nodo
  grupo?: Nodo          // donde se dejó de encontrar: ahí se añade lo que falta
  faltan: string[]
  enLlaves: boolean
  noGrupo: boolean      // se llegó a un dato y la ruta seguía
}

const aMano = (que: string, genero = 'o', accion = 'cambiar') => new Error(`${que} está escrit${genero} de una forma que no sé ${accion}; ${accion === 'quitar' ? 'quíta' : 'cámbia'}l${genero} a mano`)
const tocaOtras = 'el archivo está escrito de una forma que no sé cambiar sin tocar otras cosas; cámbialo a mano'
const vacio = (n: Nodo) => n.clase === 'texto' && n.etiqueta === '!!null' && !n.valor

export function poner(datos: string, ruta: string[], dato: string) {
  if (/[\n\r]/.test(dato)) throw new Error('el dato tiene que caber en una sola línea')
  const t = new Texto(datos, ruta), h = t.buscar(ruta)
  const [salida, valor] = h.faltan.length ? [t.añadir(h, escribir(dato)[0]), escribir(dato)[1]] : t.cambiar(h, dato)
  exigirTextos(h.faltan.slice(h.faltan.length === ruta.length ? 1 : 0))
  return t.comprobar(salida, arbol => {
    for (const r of ruta.slice(0, -1)) {
      if (!esGrupo(arbol[r])) arbol[r] = {}
      arbol = arbol[r] as Arbol
    }
    arbol[ruta.at(-1)!] = valor
  })
}

export function quitar(datos: string, ruta: string[]) {
  const t = new Texto(datos, ruta), h = t.buscar(ruta)
  if (h.faltan.length) return datos
  const salida = h.enLlaves ? t.quitarEntreLlaves(h) : t.sinLineas(...t.lineasDe(h.clave!))
  return t.comprobar(salida, arbol => { delete grupoDe(arbol, ruta)?.[ruta.at(-1)!] })
}

export function renombrar(datos: string, ruta: string[], nueva: string) {
  const t = new Texto(datos, ruta), h = t.buscar(ruta), hermana = [...ruta.slice(0, -1), nueva]
  if (h.faltan.length) throw new Error(`no hay «${ruta.join('.')}»`)
  if (!t.buscar(hermana).faltan.length) throw new Error(`ya hay «${hermana.join('.')}»`)
  const { inicio } = h.clave!
  exigirTextos([nueva])
  return t.comprobar(t.reemplazar(inicio, t.fin(h.clave!, true), escribir(nueva)[0]), arbol => {
    const grupo = grupoDe(arbol, ruta), antes = ruta.at(-1)!
    if (!grupo) return
    grupo[nueva] = grupo[antes]
    delete grupo[antes]
  })
}

// -----------------------------------------------------------------------------
// EL TEXTO Y SUS NODOS
// -----------------------------------------------------------------------------

class Texto {
  private lineas = [0]
  private raiz?: Nodo
  private antes: Arbol

  constructor(private datos: string, ruta: string[]) {
    if (ruta.some(r => !r)) throw new Error('una clave no puede estar vacía')
    for (let i = datos.indexOf('\n'); i >= 0 && i + 1 < datos.length; i = datos.indexOf('\n', i + 1)) this.lineas.push(i + 1)
    this.raiz = analizar(datos)
    this.antes = decodificar(datos, mapa(libre))
    if (this.raiz && this.raiz.clase !== 'mapa') throw new Error('el archivo no es un grupo de claves')
  }

  buscar(ruta: string[]): Hallazgo {
    const h: Hallazgo = { grupo: this.raiz, faltan: ruta, enLlaves: false, noGrupo: false }
    while (h.faltan.length && h.grupo) {
      const g = h.grupo
      if (g.clase !== 'mapa') return { ...h, noGrupo: !vacio(g) }
      const par = pares(g).findLast(([k]) => k.valor === h.faltan[0])
      if (!par) break
      Object.assign(h, { clave: par[0], valor: par[1], grupo: par[1], enLlaves: g.llaves, faltan: h.faltan.slice(1) })
    }
    return h
  }

  private finLinea(p: number) {
    const fin = this.datos.indexOf('\n', p)
    return fin < 0 ? this.datos.length : fin
  }

  reemplazar(desde: number, hasta: number, nuevo: string) { return this.datos.slice(0, desde) + nuevo + this.datos.slice(hasta) }

  // Dónde acaba un texto suelto.
  fin(n: Nodo, esClave = false) {
    if (n.clase !== 'texto') throw new Error('es un grupo, no un dato')
    if (n.comilla === '|' || n.valor.includes('\n')) throw new Error('es un texto de varias líneas; cámbialo a mano')
    const { datos } = this, desde = n.inicio, linea = datos.slice(desde, this.finLinea(desde))
    const escrito = (linea[0] === '"' ? /^"(\\.|[^"\\])*"/ : /^'(''|[^'])*'/).exec(linea)?.[0]
    if (escrito) return desde + escrito.length
    if (!/^["']/.test(linea) && linea.startsWith(n.valor)) return desde + n.valor.length
    throw esClave ? aMano('la clave', 'a') : aMano('el dato')
  }

  // Si el dato estaba entre comillas, sigue entre comillas.
  cambiar({ clave, valor }: Hallazgo, dato: string): [string, unknown] {
    if (valor!.clase !== 'texto') throw new Error('es un grupo, no un dato: di cuál de sus claves')
    if (vacio(valor!)) {
      const fin = this.fin(clave!, true), [escrito, leido] = escribir(dato)
      if (this.datos[fin] !== ':') throw aMano('la clave', 'a')
      return [this.reemplazar(fin + 1, fin + 1, ' ' + escrito), leido]
    }
    const fin = this.fin(valor!), [escrito, leido] = escribir(dato, /["']/.test(valor!.comilla))
    return [this.reemplazar(valor!.inicio, fin, escrito), leido]
  }

  añadir({ grupo, clave, faltan, noGrupo }: Hallazgo, escrito: string) {
    if (noGrupo) throw new Error(`«${clave!.valor}» no es un grupo: no puede tener claves dentro`)
    const bloque = (sangria: number) => faltan.map((c, i) => ' '.repeat(sangria + 2 * i) + escribir(c)[0] + ':').join('\n') + ` ${escrito}\n`
    if (!grupo) return this.alFinal(this.datos.length, bloque(0), !!this.datos.trim())
    const debajo = (k: Nodo) => this.finDeLineas(this.lineasDe(k)[1])
    if (vacio(grupo)) return this.alFinal(debajo(clave!), bloque(clave!.columna + 2), false)
    if (grupo.llaves) return this.añadirEntreLlaves(grupo, faltan, escrito)
    if (!grupo.hijos.length) throw aMano('el grupo')
    const ultima = grupo.hijos.at(-2)!
    return this.alFinal(debajo(ultima), bloque(ultima.columna), grupo === this.raiz)
  }

  private alFinal(p: number, lineas: string, separado: boolean) {
    const salto = p > 0 && this.datos[p - 1] !== '\n' ? '\n' : ''
    return this.reemplazar(p, p, salto + (separado ? '\n' : '') + lineas)
  }

  // La línea de una clave y las de debajo con más sangría. Los comentarios y
  // las líneas en blanco del final no son suyos.
  lineasDe(clave: Nodo): [number, number] {
    const desde = clave.linea - 1
    let hasta = desde
    for (let i = desde + 1; i < this.lineas.length; i++) {
      const linea = this.linea(i), limpia = linea.replace(/^ +/, '')
      if (!limpia || limpia.startsWith('#')) continue
      if (linea.length - limpia.length <= clave.columna) break
      hasta = i
    }
    return [desde, hasta]
  }

  private linea(i: number) { return this.datos.slice(this.lineas[i], this.finLinea(this.lineas[i])).replace(/\r+$/, '') }
  private finDeLineas(i: number) { return this.lineas[i + 1] ?? this.datos.length }

  // Si iban entre dos líneas en blanco, se va también una de las dos.
  sinLineas(desde: number, hasta: number) {
    const enBlanco = (i: number) => i >= this.lineas.length || !this.linea(i).trim()
    if (desde > 0 && enBlanco(desde - 1) && enBlanco(hasta + 1)) desde--
    return this.reemplazar(this.lineas[desde], this.finDeLineas(hasta), '')
  }

  private cierre({ inicio }: Nodo) {
    const trozos = /"(\\[\s\S]|[^"\\])*"|'[^']*'|[{}[\]"']/g
    trozos.lastIndex = inicio
    let hondo = 0
    for (let m = trozos.exec(this.datos); m; m = trozos.exec(this.datos)) {
      if (/^["']$/.test(m[0])) break
      if (/^[{[]/.test(m[0])) hondo++
      else if (/^[}\]]/.test(m[0]) && --hondo === 0) return m.index
    }
    throw aMano('el grupo entre llaves')
  }

  private añadirEntreLlaves(grupo: Nodo, faltan: string[], escrito: string) {
    const cierre = this.cierre(grupo), p = this.datos.slice(0, cierre).replace(/ +$/, '').length
    const nuevo = faltan.map(c => escribir(c)[0] + ': ').join('{ ') + escrito + ' }'.repeat(faltan.length - 1)
    return this.reemplazar(p, cierre, grupo.hijos.length ? ', ' + nuevo + this.datos.slice(p, cierre) : ` ${nuevo} `)
  }

  quitarEntreLlaves({ clave, valor }: Hallazgo) {
    if (vacio(valor!)) throw aMano('la clave', 'a', 'quitar')
    const { inicio } = clave!, fin = valor!.clase === 'texto' ? this.fin(valor!) : this.cierre(valor!) + 1
    // Se va con su coma: la de detrás o, si es la última, la de delante.
    const detras = /^ *, */.exec(this.datos.slice(fin))?.[0]
    if (detras) return this.reemplazar(inicio, fin + detras.length, '')
    const delante = /, *$/.exec(this.datos.slice(0, inicio))?.[0] ?? ''
    return this.reemplazar(inicio - delante.length, fin, '')
  }

  // BLINDAJE -> Estos archivos son de quien los escribe: si el cambio toca
  // cualquier otra cosa, o deja algo que no se lee, no se guarda.
  comprobar(salida: string, esperado: (arbol: Arbol) => void) {
    let ahora: Arbol
    try { ahora = decodificar(salida, mapa(libre)) }
    catch { throw new Error('el cambio dejaría el archivo sin poder leerse; cámbialo a mano') }
    esperado(this.antes)
    if (!isDeepStrictEqual(sinGruposVacios(ahora), sinGruposVacios(this.antes))) {
      throw new Error(tocaOtras)
    }
    return salida
  }
}

// GUARD -> «true» o «12» como clave de dentro de un grupo se leería como un sí
// o un número, no como un nombre.
function exigirTextos(claves: string[]) {
  if (claves.some(c => typeof escribir(c)[1] !== 'string')) throw new Error(tocaOtras)
}

const esGrupo = (v: unknown): v is Arbol => !!v && typeof v === 'object' && !Array.isArray(v)

function grupoDe(arbol: Arbol, ruta: string[]) {
  let grupo: unknown = arbol
  for (const r of ruta.slice(0, -1)) grupo = esGrupo(grupo) ? grupo[r] : undefined
  return esGrupo(grupo) ? grupo : undefined
}

function sinGruposVacios(v: unknown): unknown {
  if (!esGrupo(v)) return v
  const claves = Object.entries(v)
  return claves.length ? Object.fromEntries(claves.map(([k, d]) => [k, sinGruposVacios(d)])) : null
}

// Va sin comillas solo si así se lee igual que se escribió. Devuelve también lo
// que se leerá de él.
function escribir(dato: string, comillas = false): [string, unknown] {
  if (!comillas && /^[\p{L}\p{N}_@%+=./]([\p{L}\p{N} _@%+=./-]*[\p{L}\p{N}_@%+=./-])?$/u.test(dato)) {
    try {
      const { etiqueta, dato: leido } = interpretar(analizar(dato)!)
      if (leido !== null && etiqueta !== '!!timestamp' && (etiqueta === '!!float' ? decimal(leido as number) : String(leido)) === dato) return [dato, leido]
    } catch { /* así no se lee: va entre comillas */ }
  }
  return [`"${dato.replaceAll('\\', '\\\\').replaceAll('"', '\\"')}"`, dato]
}

// Como escribe Go un decimal: con exponente desde el millón.
function decimal(n: number) {
  const tamaño = Math.abs(n)
  if (!tamaño || (tamaño >= 1e-4 && tamaño < 1e6)) return String(n)
  return n.toExponential().replace(/e([-+])(\d)$/, 'e$10$2')
}
