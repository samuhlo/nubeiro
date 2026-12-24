// =============================================================================
// [UI] PANTALLA
// La pila de vistas sobre la terminal. Las teclas se atienden de una en una: si
// una espera a la nube, las siguientes van detrás y caen en la vista que toque.
// =============================================================================

import { createCliRenderer, RGBA, StyledText, TextAttributes, TextRenderable, type TextChunk } from '@opentui/core'
import { activarColor, amarillo, claros, conMarcas, fondos, hayColor } from './color'
import { cortar } from './dibujo'
import { vistas } from './inicio'
import { enLaTerminal } from './lanzar'
import { mirarLinea } from './linea'
import { reabrirse } from './novedad'
import type { Pantalla, Respuesta, Tecla, Vista } from './pantalla'
import { abrirVista } from './vistas'

// La vista de arriba que toca con tab; desde la ayuda, el inicio.
function siguiente(nombre: string, atras: boolean) {
  const lista = vistas.slice(0, -1), i = lista.indexOf(nombre)
  return lista[i < 0 ? 0 : (i + (atras ? lista.length - 1 : 1)) % lista.length]
}

// El texto con sus colores, como lo quiere OpenTUI.
function enTrozos(texto: string) {
  const trozos: TextChunk[] = []
  let fg: RGBA | undefined, bg: RGBA | undefined, attributes = 0
  const color = (rgb: string) => { const [r, g, b] = rgb.split(';').map(Number); return RGBA.fromInts(r, g, b) }
  for (const [i, trozo] of texto.split(/\x1b\[([\d;]*)m/).entries()) {
    if (i % 2 === 0) { if (trozo) trozos.push({ __isChunk: true, text: trozo, fg, bg, attributes }) }
    else if (trozo.startsWith('38;2;')) fg = color(trozo.slice(5))
    else if (trozo.startsWith('48;2;')) bg = color(trozo.slice(5))
    else if (trozo === '39') fg = undefined
    else if (trozo === '49') bg = undefined
    else attributes = trozo === '1' ? TextAttributes.BOLD : 0
  }
  return new StyledText(trozos)
}

// Las señales que cierran la pantalla. SIGINT va aparte: ver «interrumpir».
const cierran: NodeJS.Signals[] = ['SIGTERM', 'SIGQUIT', 'SIGABRT', 'SIGHUP', 'SIGPIPE', 'SIGBUS']

export async function navegar(nombre: string) {
  activarColor()
  const conFondo = hayColor(), terminal = await createCliRenderer({ exitOnCtrlC: false, exitSignals: cierran, useMouse: false, consoleMode: 'disabled', openConsoleOnError: false, backgroundColor: conFondo ? fondos : 'transparent' })
  const texto = new TextRenderable(terminal, { wrapMode: 'none', ...conFondo && { fg: claros } })
  let otraVersion = false, cedida = false, pila: Vista[] = [], aviso = '', cola = Promise.resolve()

  const pantalla: Pantalla = {
    repintar,
    avisar(texto) { aviso = texto; repintar() },
    responder(de, r) { if (pila.at(-1) === de) atender({ aviso, ...r }) },
    // MOTIVO -> El copiar de OpenTUI no sirve dentro de tmux: envuelve la petición
    // para la terminal de fuera, y tmux descarta esas envolturas si no se le dice.
    copiar(texto) { process.stdout.write(`\x1b]52;c;${Buffer.from(texto).toString('base64')}\x07`) },
    async soltar(args, entorno) {
      cedida = true
      try {
        await terminal.suspend()
        return await enLaTerminal(args, entorno)
      } finally {
        await terminal.resume()
        cedida = false
      }
    },
  }

  function repintar() {
    if (terminal.isDestroyed) return
    const { width, height } = terminal, pintado = pila.at(-1)!.pintar(width, height, aviso)
    texto.content = enTrozos(conMarcas(aviso ? `${pintado}\n\n  ${amarillo(aviso)}` : pintado).split('\n').map(l => cortar(l, width)).join('\n'))
  }

  // Lo que mira al entrar no bloquea: se pinta ya y otra vez al llegar.
  function cargar(vista: Vista) {
    // MOTIVO -> La vista mira antes que la línea, que crea el hogar si falta: la de sistema
    // dice cómo estaba.
    void Promise.all([vista.cargar?.(pantalla), pila.length === 1 && vista.nombre !== 'contexto' && mirarLinea(vista.nombre === 'inicio')]).then(repintar)
    repintar()
  }

  function ir(nombre: string) {
    pila = [abrirVista(nombre, true)]
    cargar(pila[0])
  }

  function atender({ aviso: nuevo = '', abrir, cambiar, ir: destino, volver, salir, reabrir }: Respuesta) {
    // GUARD -> La respuesta puede llegar con la pantalla ya cerrada: no abre nada.
    if (terminal.isDestroyed) return
    aviso = nuevo
    if (reabrir) otraVersion = true
    if (salir) return terminal.destroy()
    if (destino) return ir(destino)
    if (volver && pila.length === 1) return ir('inicio')
    if (volver) {
      pila.pop()
      void Promise.resolve(pila.at(-1)!.alVolver?.()).then(repintar)
    }
    if (cambiar) pila[pila.length - 1] = cambiar
    if (abrir) pila.push(abrir)
    if (abrir || cambiar) return cargar(pila.at(-1)!)
    repintar()
  }

  async function pulsar(t: Tecla) {
    const vista = pila.at(-1)!
    // Con ctrl, solo la pausa y vaciar lo que se escribe.
    if (terminal.isDestroyed || t.ctrl && !vista.pausable && !(t.name === 'u' && vista.escribiendo)) return
    aviso = ''
    if (pila.length === 1 && !vista.escribiendo) {
      if (t.name === 'tab') return ir(siguiente(vista.nombre, t.shift))
      if (t.sequence === '?' && vista.nombre !== 'ayuda') return atender({ abrir: abrirVista('ayuda') })
    }
    // GUARD -> Un fallo que nadie esperaba se dice y se sigue: sin esto, la pantalla
    // dejaría de atender teclas.
    try {
      const respuesta = vista.tecla(t)
      repintar()
      atender(await respuesta ?? {})
    } catch (e) { atender({ aviso: (e as Error).message }) }
  }

  // GUARD -> Con la terminal cedida, ctrl+c llega también a nubeiro, como señal: es del
  // programa que la tiene y no cierra.
  const interrumpir = () => { if (!cedida) terminal.destroy() }
  process.on('SIGINT', interrumpir)
  terminal.root.add(texto)
  terminal.on('resize', repintar)
  terminal.keyInput.on('paste', evento => {
    pila.at(-1)!.pegar?.(new TextDecoder().decode(evento.bytes))
    repintar()
  })
  terminal.keyInput.on('keypress', t => {
    // GUARD -> No espera su turno: cierra aunque una tecla anterior tarde.
    const pausa = t.ctrl && t.name === 'c'
    if (pausa && !pila.at(-1)!.pausable) return terminal.destroy()
    if (!t.ctrl || pausa || t.name === 'u') cola = cola.then(() => pulsar(t))
  })
  // La apertura del logo y el giro de una ejecución, a 10 pintados por segundo.
  const reloj = setInterval(() => { if (pila.some(v => v.animando)) repintar() }, 100)
  try {
    ir(nombre)
    await terminal.closed
  } finally {
    pila.at(-1)?.cerrar?.()
    clearInterval(reloj)
    process.off('SIGINT', interrumpir)
    terminal.destroy()
  }
  if (otraVersion) reabrirse()
}
