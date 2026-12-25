// =============================================================================
// [UI] CAJAS Y LÍNEAS
// Dibuja en texto cajas dentro de cajas, unidas por flechas con su rótulo. No sabe
// qué son: lo que recibe ya viene decidido (src/esquema.ts). Prueba varias maneras de
// colocarlas y se queda con la más clara.
// =============================================================================

import { amarillo, gris } from './color'

export interface Caja {
  id: string
  titulo: string                // en el borde
  lineas?: string[]             // dentro, antes que sus cajas
  dentro?: Caja[]
  suelto?: boolean              // sin borde, solo su título: internet, mi ip
}
export interface Union { de: string; a: string; texto?: string }
export interface Sitio { x: number; y: number; ancho: number; alto: number; suelto?: boolean }
export interface Dibujo {
  lineas: string[]
  sitios: Map<string, Sitio>
  palabras: string[]            // las uniones, o rótulos, que no han cabido en el dibujo; ya van en «lineas»
}

const ancho = (s: string) => Bun.stringWidth(s)
type Modo = 'filas' | 'columnas' | 'seguido'
interface Forma { raiz: Modo; resto: Modo; hueco: number; lado: number }   // «lado»: el hueco a lo ancho
interface Puesta extends Sitio { caja: Caja; titulo: string; lineas: string[]; dentro: Puesta[]; rotas: number }   // «rotas»: palabras partidas

// Parte por palabras y, si una sola no cabe, por donde toque.
function partir(texto: string, n: number) {
  const lineas = ['']
  for (let palabra of texto.split(/\s+/).filter(Boolean)) {
    const actual = lineas.at(-1)!
    if (actual && ancho(actual) + 1 + ancho(palabra) <= n) { lineas[lineas.length - 1] += ' ' + palabra; continue }
    if (actual) lineas.push('')
    while (ancho(palabra) > n) {
      let i = 0
      const letras = [...palabra]
      while (ancho(letras.slice(0, i + 1).join('')) <= n) i++
      lineas[lineas.length - 1] = letras.slice(0, Math.max(i, 1)).join('')
      palabra = letras.slice(Math.max(i, 1)).join('')
      lineas.push('')
    }
    lineas[lineas.length - 1] = palabra
  }
  return lineas.filter(Boolean)
}

// -----------------------------------------------------------------------------
// COLOCAR
// -----------------------------------------------------------------------------

// En qué escalón va cada hermana: detrás de las que apuntan a ella o a algo suyo.
function escalones(cajas: Caja[], uniones: Union[]) {
  const de = new Map<string, number>()
  cajas.forEach((c, i) => { const apunta = (x: Caja) => { de.set(x.id, i); x.dentro?.forEach(apunta) }; apunta(c) })
  const salen = cajas.map(() => new Set<number>())
  for (const u of uniones) {
    const a = de.get(u.de), b = de.get(u.a)
    if (a !== undefined && b !== undefined && a !== b) salen[a].add(b)
  }
  // CORTE -> Lo que cierra una vuelta (a → b → a) no cuenta: manda el orden dado.
  const nivel = cajas.map(() => 0), visto = cajas.map(() => 0), orden: number[] = []
  const visitar = (i: number) => {
    visto[i] = 1
    for (const j of [...salen[i]].sort((a, b) => a - b)) if (visto[j] === 1) salen[i].delete(j); else if (!visto[j]) visitar(j)
    visto[i] = 2
    orden.unshift(i)
  }
  cajas.forEach((_, i) => { if (!visto[i]) visitar(i) })
  for (const i of orden) for (const j of salen[i]) nivel[j] = Math.max(nivel[j], nivel[i] + 1)
  const filas: Caja[][] = []
  cajas.forEach((c, i) => (filas[nivel[i]] ??= []).push(c))
  return filas.filter(Boolean)
}

function poner(c: Caja, max: number, forma: Forma, uniones: Union[]): Puesta {
  if (c.suelto) {
    const lineas = partir(c.titulo, Math.max(max - 2, 6))
    return { caja: c, titulo: '', lineas, dentro: [], rotas: 0, x: 0, y: 0, ancho: Math.max(...lineas.map(ancho)) + 2, alto: lineas.length, suelto: true }
  }
  const util = Math.max(max - 4, 6), cabe = ancho(c.titulo) <= util
  const lineas = [...cabe ? [] : partir(c.titulo, util), ...(c.lineas ?? []).flatMap(l => partir(l, util))]
  const p: Puesta = { caja: c, titulo: cabe ? c.titulo : '', lineas, dentro: [], rotas: [c.titulo, ...c.lineas ?? []].join(' ').split(/\s+/).filter(l => ancho(l) > util).length, x: 0, y: 0, ancho: Math.max(cabe ? ancho(c.titulo) + 4 : 0, ...lineas.map(l => ancho(l) + 4), 8), alto: 2 + lineas.length }
  if (!c.dentro?.length) { if (!lineas.length) p.alto++; return p }
  const lado = 1 + forma.hueco, { cajas, ancho: w, alto: h } = colocar(c.dentro, max - 2 * lado, forma.resto, forma, uniones)
  p.ancho = Math.max(p.ancho, w + 2 * lado)
  const holgura = (p.ancho - 2 * lado - w) >> 1, arriba = 1 + lineas.length + (forma.hueco > 1 ? 1 : 0)
  p.alto = arriba + h + 1 + (forma.hueco > 1 ? 1 : 0)
  for (const d of cajas) { d.x += lado + holgura; d.y += arriba }
  p.dentro = cajas
  p.rotas += cajas.reduce((s, d) => s + d.rotas, 0)
  return p
}

function colocar(cajas: Caja[], max: number, modo: Modo, forma: Forma, uniones: Union[]) {
  const huecoX = forma.lado, huecoY = forma.hueco, niveles = escalones(cajas, uniones), puestas: Puesta[] = []
  // Cada tanda es una fila; en columnas, un escalón es una pila y todas van en una fila.
  let y = 0, w = 0
  const filas: { x: number; alto: number; suyas: Puesta[] }[] = []
  const fila = (grupos: Caja[][]) => {
    let x = 0, alto = 0, suyas: Puesta[] = []
    const cerrar = () => {
      if (!suyas.length) return
      filas.push({ x: x - huecoX, alto, suyas })
      w = Math.max(w, x - huecoX)
      y += alto + huecoY
      x = alto = 0
      suyas = []
    }
    for (const g of grupos) {
      const pila = g.map(c => poner(c, max, forma, uniones)), an = Math.max(...pila.map(p => p.ancho)), al = pila.reduce((s, p) => s + p.alto + huecoY, -huecoY)
      if (x && x + an > max) cerrar()
      let dy = 0
      for (const p of pila) { p.x = x + ((an - p.ancho) >> 1); p.y = y + dy; dy += p.alto + huecoY; suyas.push(p); puestas.push(p) }
      x += an + huecoX
      alto = Math.max(alto, al)
    }
    cerrar()
  }
  if (modo === 'columnas') fila(niveles)
  else if (modo === 'seguido') fila(niveles.flat().map(c => [c]))
  else for (const n of niveles) fila(n.map(c => [c]))
  for (const f of filas) for (const p of f.suyas) p.x += (w - f.x) >> 1
  return { cajas: puestas, ancho: w, alto: Math.max(y - huecoY, 0) }
}

// -----------------------------------------------------------------------------
// UNIR
// -----------------------------------------------------------------------------

const pasos = [[0, -1], [1, 0], [0, 1], [-1, 0]] as const              // arriba, derecha, abajo, izquierda
const trazos: Record<number, string> = { 5: '│', 10: '─', 3: '└', 6: '┌', 12: '┐', 9: '┘', 15: '┼' }
const LIBRE = 0, TAPADO = 1, BORDE = 2                                  // un borde se cruza de frente
interface Punto { x: number; y: number; d: number; coste: number; antes?: Punto }

class Lienzo {
  readonly letras: string[][]
  readonly clase: Uint8Array
  readonly trazo: Uint8Array
  readonly dueña: string[]                                              // la caja de cada letra, para señalarla
  readonly sitios = new Map<string, Sitio>()
  coste = 0
  private corrido = [0, 0]                                              // lo que quitó «recortar»

  constructor(readonly an: number, readonly al: number) {
    this.letras = Array.from({ length: al }, () => Array<string>(an).fill(' '))
    this.clase = new Uint8Array(an * al)
    this.trazo = new Uint8Array(an * al)
    this.dueña = Array<string>(an * al).fill('')
  }

  private escribir(x: number, y: number, texto: string, clase: number, id: string) {
    for (const letra of texto) {
      this.letras[y][x] = letra
      this.clase[y * this.an + x] = clase
      this.dueña[y * this.an + x] = id
      // Una letra doble ocupa también la celda de al lado.
      for (let i = 1; i < ancho(letra); i++) { this.letras[y][x + i] = ''; this.clase[y * this.an + x + i] = clase }
      x += Math.max(ancho(letra), 1)
    }
  }

  caja(p: Puesta, dx: number, dy: number) {
    const x = p.x + dx, y = p.y + dy, { ancho: w, alto: h } = p, { id } = p.caja, borde = p.dentro.length ? BORDE : TAPADO
    this.sitios.set(id, { x, y, ancho: w, alto: h, ...p.suelto && { suelto: true } })
    if (p.suelto) { p.lineas.forEach((l, i) => this.escribir(x, y + i, ` ${l}${' '.repeat(w - 1 - ancho(l))}`, TAPADO, id)); return }
    this.escribir(x, y, '┌' + '─'.repeat(w - 2) + '┐', borde, id)
    this.escribir(x, y + h - 1, '└' + '─'.repeat(w - 2) + '┘', borde, id)
    for (let i = 1; i < h - 1; i++) {
      if (!p.dentro.length) this.escribir(x, y + i, ' '.repeat(w), TAPADO, id)
      this.escribir(x, y + i, '│', borde, id)
      this.escribir(x + w - 1, y + i, '│', borde, id)
    }
    for (const [ex, ey] of [[x, y], [x + w - 1, y], [x, y + h - 1], [x + w - 1, y + h - 1]]) this.clase[ey * this.an + ex] = TAPADO
    if (p.titulo) this.escribir(x + 1, y, ` ${p.titulo} `, TAPADO, id)
    p.lineas.forEach((l, i) => this.escribir(x + 2, y + 1 + i, l, TAPADO, id))
    for (const d of p.dentro) this.caja(d, x, y)
  }

  // Los puntos de fuera, pegados a una caja, por los que una línea sale o entra.
  private puertas({ x, y, ancho: w, alto: h, suelto }: Sitio) {
    const puntos: { x: number; y: number; d: number; lejos: number }[] = [], mx = x + (w >> 1), my = y + (h >> 1), m = suelto ? 1 : 2
    for (let i = m; i < w - m; i++) puntos.push({ x: x + i, y: y - 1, d: 0, lejos: Math.abs(x + i - mx) }, { x: x + i, y: y + h, d: 2, lejos: Math.abs(x + i - mx) })
    for (let i = suelto ? 0 : 1; i < (suelto ? h : h - 1); i++) puntos.push({ x: x + w, y: y + i, d: 1, lejos: Math.abs(y + i - my) }, { x: x - 1, y: y + i, d: 3, lejos: Math.abs(y + i - my) })
    return puntos
  }

  private pisable(x: number, y: number, d: number) {
    if (x < 0 || y < 0 || x >= this.an || y >= this.al) return false
    const i = y * this.an + x
    if (this.clase[i] === TAPADO) return false
    if (this.clase[i] === BORDE && (this.letras[y][x] === '─') !== (d % 2 === 0)) return false
    // Sobre otra línea, solo cruzándola de frente.
    return !this.trazo[i] || this.clase[i] !== BORDE && this.trazo[i] === (d % 2 ? 5 : 10)
  }

  // El camino más corto y con menos quiebros de una caja a otra, o nada. Se avanza primero
  // por donde menos falta para llegar.
  camino(de: Sitio, a: Sitio) {
    const { an, al } = this, mejor = new Int32Array(an * al * 4).fill(-1), fin = new Set<number>(), cola: Punto[][] = []
    const clave = (x: number, y: number, d: number) => (y * an + x) * 4 + d
    const falta = (x: number, y: number) => Math.max(0, a.x - 1 - x, x - a.x - a.ancho) + Math.max(0, a.y - 1 - y, y - a.y - a.alto)
    const meter = (x: number, y: number, d: number, coste: number, antes?: Punto) => { (cola[coste + falta(x, y)] ??= []).push({ x, y, d, coste, antes }) }
    const ocupada = (x: number, y: number) => x >= 0 && y >= 0 && x < an && y < al && (this.trazo[y * an + x] > 0 || this.clase[y * an + x] > 0)
    for (const p of this.puertas(a)) fin.add(clave(p.x, p.y, (p.d + 2) % 4))
    for (const { x, y, d, lejos } of this.puertas(de)) if (this.pisable(x, y, d)) meter(x, y, d, lejos >> 1)
    for (let lugar = 0; lugar < cola.length; lugar++) for (const p of cola[lugar] ?? []) {
      const { coste } = p, k = clave(p.x, p.y, p.d), i = p.y * an + p.x
      if (mejor[k] >= 0) continue
      mejor[k] = coste
      if (fin.has(k) && !this.trazo[i] && this.clase[i] === LIBRE) {
        this.coste += coste
        const puntos: Punto[] = []
        for (let q: Punto | undefined = p; q; q = q.antes) puntos.unshift(q)
        return puntos
      }
      for (let d = 0; d < 4; d++) {
        const gira = d !== p.d
        if ((d + 2) % 4 === p.d || gira && (this.trazo[i] || this.clase[i] === BORDE)) continue
        const x = p.x + pasos[d][0], y = p.y + pasos[d][1]
        if (!this.pisable(x, y, d)) continue
        const j = y * an + x
        // Pegada a otra línea o a una caja se lee peor.
        const [jx, jy] = pasos[(d + 1) % 4], pegada = ocupada(x + jx, y + jy) || ocupada(x - jx, y - jy)
        if (mejor[clave(x, y, d)] < 0) meter(x, y, d, coste + 1 + (gira ? 5 : 0) + (this.trazo[j] ? 8 : 0) + (pegada ? 3 : 0), p)
      }
    }
  }

  trazar(puntos: Punto[]) {
    puntos.forEach((p, i) => { this.trazo[p.y * this.an + p.x] |= 1 << ((p.d + 2) % 4) | 1 << (puntos[i + 1]?.d ?? p.d) })
  }

  // Las líneas, ya con todas en su sitio, y la punta de cada una.
  rayar(caminos: Punto[][]) {
    for (let i = 0; i < this.trazo.length; i++) if (this.trazo[i]) {
      this.letras[Math.floor(i / this.an)][i % this.an] = this.clase[i] === BORDE ? '┼' : trazos[this.trazo[i]]
      this.dueña[i] = ''
    }
    for (const c of caminos) { const { x, y, d } = c.at(-1)!; this.letras[y][x] = '▲►▼◄'[d] }
  }

  private vacio(x: number, y: number) {
    const i = y * this.an + x
    return x >= 0 && y >= 0 && x < this.an && y < this.al && !this.trazo[i] && this.clase[i] === LIBRE && this.letras[y][x] === ' '
  }

  // Pone el rótulo sobre un tramo llano o al lado de uno de pie. Dice si ha cabido.
  rotular(puntos: Punto[], texto: string) {
    const n = ancho(texto), libre = (p: Punto, i: number) => i < puntos.length - 1 && this.clase[p.y * this.an + p.x] === LIBRE && (p.d % 2 ? this.letras[p.y][p.x] === '─' : this.letras[p.y][p.x] === '│')
    const tramos: Punto[][] = []
    puntos.forEach((p, i) => {
      if (!libre(p, i)) return
      const t = tramos.at(-1), u = t?.at(-1)
      if (u && u === puntos[i - 1] && u.d === p.d) t!.push(p); else tramos.push([p])
    })
    for (const aire of [' ', '']) for (const t of tramos.filter(t => t[0].d % 2).sort((a, b) => b.length - a.length)) {
      const puesto = aire + texto + aire, x = Math.min(...t.map(p => p.x)), sobra = t.length - n - 2 * aire.length
      if (sobra < 2) continue
      this.escribir(x + (sobra >> 1), t[0].y, puesto, LIBRE, '')
      return true
    }
    for (const t of tramos.filter(t => t[0].d % 2 === 0).sort((a, b) => b.length - a.length)) {
      const orden = t.map((p, i) => ({ p, lejos: Math.abs(i - (t.length >> 1)) })).sort((a, b) => a.lejos - b.lejos)
      // Con una celda de aire por el otro lado: si no, parecería de la línea vecina.
      for (const { p } of orden) for (const x of [p.x + 1, p.x - n]) {
        const desde = x > p.x ? x : x - 1
        if (!Array.from({ length: n + 1 }, (_, i) => this.vacio(desde + i, p.y)).every(Boolean)) continue
        this.escribir(x, p.y, texto, LIBRE, '')
        return true
      }
    }
    return false
  }

  // Quita los márgenes que ninguna línea ha usado.
  recortar() {
    const llena = (f: string[]) => f.some(l => l.trim()), { letras } = this
    const arriba = letras.findIndex(llena), izquierda = Math.min(...letras.filter(llena).map(f => f.findIndex(l => l.trim())))
    letras.splice(letras.findLastIndex(llena) + 1)
    letras.splice(0, arriba)
    letras.forEach(f => f.splice(0, izquierda))
    for (const s of this.sitios.values()) { s.x -= izquierda; s.y -= arriba }
    this.corrido = [izquierda, arriba]
  }

  texto({ color = false, señalada = '' }) {
    return this.letras.map((fila, y) => {
      if (!color) return fila.join('').trimEnd()
      let linea = '', trozo = '', tono = 'claro'
      const pintores: Record<string, (s: string) => string> = { claro: s => s, gris, amarillo }, soltar = () => { linea += trozo && pintores[tono](trozo); trozo = '' }
      fila.slice(0, fila.findLastIndex(l => l.trim()) + 1).forEach((letra, x) => {
        const suya = !!señalada && this.dueña[(y + this.corrido[1]) * this.an + x + this.corrido[0]] === señalada, t = suya ? 'amarillo' : /[─│┌┐└┘┼▲►▼◄]/.test(letra) ? 'gris' : 'claro'
        if (t !== tono && letra !== ' ') { soltar(); tono = t }
        trozo += letra
      })
      soltar()
      return linea
    })
  }
}

// -----------------------------------------------------------------------------
// DIBUJAR
// -----------------------------------------------------------------------------

// Las cajas en su sitio, aún sin líneas, y lo menos que puede costar leerlo.
function preparar(cajas: Caja[], uniones: Union[], n: number, forma: Forma, alto: number) {
  // Un pasillo alrededor, para las líneas que rodean.
  const orilla = uniones.length ? forma.hueco : 0, { cajas: puestas, ancho, alto: h } = colocar(cajas, n - 2 * orilla, forma.raiz, forma, uniones), w = ancho + 2 * orilla, al = h + 2 * orilla
  const base = puestas.reduce((s, p) => s + p.rotas, 0) * 150 + al * 4 + Math.max(0, al - alto) * 40 + Math.max(0, w - n) * 500, { sitios } = vacio(puestas, w, al, orilla)
  return { puestas, orilla, w, al, base, minimo: base + uniones.reduce((s, u) => s + lejos(sitios.get(u.de)!, sitios.get(u.a)!), 0) }
}

function vacio(puestas: Puesta[], w: number, al: number, orilla: number) {
  const lienzo = new Lienzo(w, al)
  for (const p of puestas) lienzo.caja(p, orilla, orilla)
  return lienzo
}

// Las celdas que hay entre dos sitios: ninguna línea que los una es más corta.
function lejos(a: Sitio, b: Sitio) {
  const hueco = (x: number, m: number, y: number, n: number) => Math.max(0, y - x - m, x - y - n)
  return Math.max(0, hueco(a.x, a.ancho, b.x, b.ancho) + hueco(a.y, a.alto, b.y, b.alto) - 1)
}

// Traza las líneas. Nada, si ya se ve que cuesta más que «tope».
function intentar({ puestas, orilla, w, al, base }: ReturnType<typeof preparar>, uniones: Union[], tope: number, nombre: (id: string) => string) {
  let orden = [...uniones], mejor: { lienzo: Lienzo; caminos: Map<Union, Punto[]>; faltan: Union[] } | undefined
  // La que no encuentra paso prueba a ir la primera.
  for (let vuelta = 0; vuelta < 4; vuelta++) {
    const lienzo = vacio(puestas, w, al, orilla), caminos = new Map<Union, Punto[]>(), faltan: Union[] = []
    for (const u of orden) {
      if (!vuelta && base + lienzo.coste >= tope) return
      const c = lienzo.camino(lienzo.sitios.get(u.de)!, lienzo.sitios.get(u.a)!)
      if (c) { lienzo.trazar(c); caminos.set(u, c) } else faltan.push(u)
    }
    if (!mejor || faltan.length < mejor.faltan.length) mejor = { lienzo, caminos, faltan }
    if (!faltan.length) break
    orden = [...faltan, ...orden.filter(u => !faltan.includes(u))]
  }
  const { lienzo, caminos, faltan } = mejor!
  lienzo.rayar([...caminos.values()])
  const mudas = uniones.filter(u => u.texto && caminos.has(u) && !lienzo.rotular(caminos.get(u)!, u.texto))
  const palabras = uniones.filter(u => faltan.includes(u) || mudas.includes(u)).map(u => `${nombre(u.de)} ──► ${nombre(u.a)}${u.texto ? ` · ${u.texto}` : ''}`)
  // Lo que cuesta leerlo: primero, que no falte nada; luego, corto y sin rodeos.
  const cruces = lienzo.trazo.reduce((s, t) => s + (t === 15 ? 1 : 0), 0)
  return { lienzo, palabras, coste: base + faltan.length * 1000 + mudas.length * 400 + lienzo.coste + cruces * 15 }
}

// Con «alto», aprieta las cajas si así se acerca a esas filas; nunca quita nada. Colocar
// cuesta y pintar no: los últimos se guardan, y señalar otra caja no recoloca nada.
const hechos = new Map<string, ReturnType<typeof componer>>()
export function dibujar(cajas: Caja[], uniones: Union[], columnas: number, { color = false, señalada = '', alto = Infinity } = {}): Dibujo {
  if (!cajas.length) return { lineas: [], sitios: new Map(), palabras: [] }
  const clave = JSON.stringify([cajas, uniones, columnas, alto]), hecho = hechos.get(clave) ?? componer(cajas, uniones, columnas, alto), { lienzo, palabras, debajo } = hecho
  hechos.delete(clave)
  hechos.set(clave, hecho)
  if (hechos.size > 12) hechos.delete(hechos.keys().next().value!)
  return { lineas: [...lienzo.texto({ color, señalada }), ...debajo], sitios: lienzo.sitios, palabras }
}

function componer(cajas: Caja[], uniones: Union[], columnas: number, alto: number) {
  const todas = new Map<string, Caja>(), madre = new Map<string, string>()
  const apuntar = (c: Caja, de?: string) => { todas.set(c.id, c); if (de) madre.set(c.id, de); c.dentro?.forEach(d => apuntar(d, c.id)) }
  cajas.forEach(c => apuntar(c))
  for (const { de, a } of uniones) for (const id of [de, a]) if (!todas.has(id)) throw new Error(`el esquema une «${id}», que no está`)
  const nombre = (id: string) => { const c = todas.get(id)!; return c.lineas?.[0] && !c.dentro?.length ? c.lineas[0] : c.titulo }
  const envuelve = (a: string, b: string) => { for (let x = madre.get(b); x; x = madre.get(x)) if (x === a) return true; return false }
  // Una caja no se une por fuera con lo que lleva dentro, ni consigo misma.
  const dibujables = uniones.filter(u => u.de !== u.a && !envuelve(u.de, u.a) && !envuelve(u.a, u.de)), aparte = uniones.filter(u => !dibujables.includes(u))
  const modos: Modo[] = ['filas', 'columnas', 'seguido'], hondo = cajas.some(c => c.dentro?.length)
  let mejor: ReturnType<typeof intentar>
  // Con aire, entre dos cajas cabe el rótulo más largo.
  const rotulo = Math.min(Math.max(0, ...dibujables.map(u => ancho(u.texto ?? ''))), columnas >> 2)
  const formas: ReturnType<typeof preparar>[] = []
  for (const [hueco, lado] of dibujables.length ? [[1, 4], [1, Math.max(6, rotulo + 5)], [2, 6], [2, Math.max(6, rotulo + 5)], [3, Math.max(8, rotulo + 6)]] : [[1, 4]]) {
    for (const raiz of modos) for (const resto of hondo ? modos : modos.slice(0, 1)) {
      formas.push(preparar(cajas, dibujables, columnas, { raiz, resto, hueco, lado }, alto))
    }
  }
  // Trazar es lo que cuesta: primero las que prometen, y las que ya no pueden ganar, ni se
  // trazan.
  for (const f of formas.sort((a, b) => a.minimo - b.minimo)) {
    if (mejor && f.minimo >= mejor.coste) break
    const este = intentar(f, dibujables, mejor?.coste ?? Infinity, nombre)
    if (este && (!mejor || este.coste < mejor.coste)) mejor = este
  }
  const { lienzo } = mejor!, palabras = [...mejor!.palabras, ...aparte.map(u => `${nombre(u.de)} ──► ${nombre(u.a)}${u.texto ? ` · ${u.texto}` : ''}`)]
  lienzo.recortar()
  const debajo = palabras.flatMap(p => partir(p, columnas - 1).map((l, i) => ' ' + (i ? '  ' + l : l)))
  return { lienzo, palabras, debajo: palabras.length ? ['', ...debajo] : [] }
}
