import { aplicarOpcion, opciones, type Opcion } from './opciones'
import { prepararHogar } from './configuracion'
import { cabecera, conFicha, cortar, partir, rellenar } from './dibujo'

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
const grupos: Record<string, string[]> = {
  etiquetas: ['etiquetas', 'etiqueta nueva', 'clave=valor'], nombres: ['patrones', 'patrón nuevo', 'tipo=patrón'],
  'por defecto': ['defecto', 'valor por defecto nuevo', 'clave=dato'],
}
const etiqueta = (o: Opcion) => o.clave.replace(/^[^.]+\./, '')

function ficha(o: Opcion, n: number) {
  const que = explicacion[o.clave] ?? explicacion[o.clave.split('.')[0]] ?? `un valor que usan las recetas cuando no dicen otro ({perfil.${o.clave}}).`
  const archivo = ['comportamiento', 'ia'].includes(o.apartado) ? 'preferencias.yaml' : 'perfil.yaml'
  const origen = o.origen === 'serie' ? `de serie: no está escrito en ${archivo}` : `${o.origen} · ${archivo}`
  const filas = [o.clave.toUpperCase(), ...partir(que, n), '']
  function par(titulo: string, dato: string) {
    partir(dato, n - 8).forEach((l, i) => filas.push((i ? '' : titulo).padEnd(8) + l))
  }
  par('ahora', o.dato || 'sin poner')
  if (o.vale) par('vale', o.vale.join(' · '))
  par('origen', origen)
  return filas
}

export class VistaOpciones {
  lista: Opcion[] = []
  cursor = 0
  modo: 'editar' | 'nueva' | 'renombrar' | 'elegir' | '' = ''
  entrada = ''
  eleccion = 0
  aviso = ''
  confirmar = false
  guardando = false

  constructor() {
    try {
      prepararHogar()
      this.lista = opciones()
    } catch (e) { this.aviso = (e as Error).message }
  }

  get escribiendo() { return !!this.modo }

  private async guardar(quitar = false) {
    const o = this.lista[this.cursor]
    let clave = o.clave, valor = this.entrada, nuevo = ''
    if (this.modo === 'nueva') {
      const [grupo, , forma] = grupos[o.apartado]
      const pos = valor.indexOf('=')
      const nombre = valor.slice(0, pos).trim()
      if (pos < 1 || !nombre) { this.aviso = 'se escribe ' + forma; return }
      clave = grupo + '.' + nombre
      valor = valor.slice(pos + 1)
    } else if (this.modo === 'renombrar') {
      nuevo = valor.trim()
      if (!nuevo) { this.aviso = 'di el nombre nuevo'; return }
    } else if (this.modo === 'elegir') valor = o.vale![this.eleccion]
    this.guardando = true
    try {
      const resultado = await aplicarOpcion(clave, valor, quitar, nuevo)
      this.lista = opciones()
      this.cursor = quitar ? Math.min(this.cursor, this.lista.length - 1) : Math.max(0, this.lista.findIndex(o => o.clave === resultado?.clave))
      this.modo = ''
      if (quitar) this.aviso = `quitada: ${clave} (era «${o.dato}»)`
    } catch (e) { this.aviso = (e as Error).message }
    finally { this.guardando = false }
  }

  tecla(t: { name: string; sequence: string; ctrl: boolean; shift: boolean }) {
    if (this.guardando) return true
    const o = this.lista[this.cursor]
    if (!o) return false
    const segunda = this.confirmar
    this.confirmar = false
    this.aviso = ''
    if (this.modo && t.name === 'escape') { this.modo = ''; return true }
    if (this.modo && t.name === 'return') return this.guardar()
    if (this.modo && this.modo !== 'elegir') {
      if (t.name === 'backspace') this.entrada = [...this.entrada].slice(0, -1).join('')
      else if (!t.ctrl && [...t.sequence].length === 1 && t.sequence >= ' ') this.entrada += t.sequence
      return true
    }
    const elegir = this.modo === 'elegir'
    const max = (elegir ? o.vale!.length : this.lista.length) - 1
    let i = elegir ? this.eleccion : this.cursor
    switch (t.name) {
      case 'up': case 'k': i--; break
      case 'down': case 'j': i++; break
      case 'g': i = t.shift ? max : 0; break
      case 'home': i = 0; break
      case 'end': i = max; break
      default:
        if (elegir) return true
        this.entrada = ''
        if (t.name === 'return' || t.name === 'right') {
          if (o.vale) { this.modo = 'elegir'; this.eleccion = Math.max(0, o.vale.indexOf(o.dato)) }
          else { this.modo = 'editar'; this.entrada = o.dato }
        } else if (t.name === 'n' && grupos[o.apartado]) this.modo = 'nueva'
        else if (t.name === 'r' && /^(etiquetas|patrones)\./.test(o.clave)) this.modo = 'renombrar'
        else if (t.name === 'd' && /^(etiquetas|patrones|defecto)\./.test(o.clave)) {
          if (segunda) return this.guardar(true)
          this.confirmar = true
          this.aviso = 'd otra vez para quitar ' + o.clave
        } else return false
        return true
    }
    i = Math.max(0, Math.min(i, max))
    if (elegir) this.eleccion = i
    else this.cursor = i
    return true
  }

  pintar(columnas: number, alto: number) {
    const actual = this.lista[this.cursor]
    const arriba = cabecera('opciones', '015  OPCIONES', { columnas, alto })
    if (!actual) return arriba + `  ${this.aviso}\n\n  esc inicio · q salir`
    const ancho = Math.max(...this.lista.map(o => Bun.stringWidth(etiqueta(o)))) + 3
    const anchoDato = Math.min(20, Math.max(...this.lista.map(o => Bun.stringWidth(o.dato))))
    const lineas: string[] = []
    let foco = 0
    this.lista.forEach((o, i) => {
      if (o.apartado !== this.lista[i - 1]?.apartado) lineas.push('  ' + o.apartado)
      if (i === this.cursor) foco = lineas.length
      const dato = i === this.cursor && this.modo === 'editar' ? this.entrada + '▏' : cortar(o.dato, 20) || '—'
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + rellenar(etiqueta(o), ancho) + rellenar(dato, anchoDato))
    })
    const extra: string[] = []
    let pie = 'enter guardar · esc dejarlo'
    const grupo = grupos[actual.apartado]
    if (this.modo === 'nueva') extra.push('', `  ${grupo[1]} (${grupo[2]}): ${this.entrada}▏`)
    else if (this.modo === 'renombrar') extra.push('', `  nombre nuevo de ${actual.clave}: ${this.entrada}▏`)
    else if (this.modo === 'elegir') {
      extra.push('', ...actual.vale!.map((v, i) => (i === this.eleccion ? '    ▸ ' : '      ') + v))
      pie = 'j/k mover · enter elegir · esc dejarlo'
    } else if (!this.modo) {
      const teclas = ['j/k mover', 'enter cambiar']
      if (grupo) teclas.push('n nueva')
      if (/^(etiquetas|patrones)\./.test(actual.clave)) teclas.push('r renombrar')
      if (grupo && actual.clave.includes('.')) teclas.push('d quitar')
      pie = [...teclas, 'esc inicio', 'q salir'].join(' · ')
    }
    if (this.aviso) extra.push('  ' + this.aviso)
    const espacio = alto ? Math.max(1, alto - 7 - extra.length) : Infinity
    const cuerpo = conFicha(lineas, foco, columnas, espacio, n => ficha(actual, n))
    return arriba + [...cuerpo, ...extra, '', '  ' + pie].join('\n')
  }
}
