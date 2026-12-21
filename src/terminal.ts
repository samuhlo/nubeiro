import { createCliRenderer, TextRenderable } from '@opentui/core'
import { entradas } from './inicio'
import { limite, pintar, primero } from './vistas'

export async function navegar(vista: string) {
  const terminal = await createCliRenderer({ exitOnCtrlC: true, useMouse: false })
  const inicio = Date.now()
  let animar = vista === 'inicio' && !process.env.NO_COLOR && process.env.TERM !== 'dumb'
  let reloj: Timer | undefined
  try {
    const cursores = new Map<string, number>()
    let anterior = 'inicio'
    const texto = new TextRenderable(terminal, { wrapMode: 'none' })
    const cursor = () => cursores.get(vista) ?? primero(vista)
    const repintar = () => {
      const fase = animar ? Math.min(1, (Date.now() - inicio) / 2400) : 1
      if (fase === 1) clearInterval(reloj)
      texto.content = pintar(vista, cursor(), terminal.width, terminal.height, fase)
    }
    terminal.root.add(texto)
    terminal.on('resize', repintar)
    terminal.keyInput.on('keypress', tecla => {
      animar = false
      const mover = (n: number) => cursores.set(vista, Math.max(vista === 'comprobar' ? 1 : 0, Math.min(limite(vista), n)))
      const destino = vista === 'inicio' ? entradas.find(e => e.atajo === tecla.name) : undefined
      if (destino) vista = destino.vista
      else if (tecla.sequence === '?' && vista !== 'ayuda') {
        anterior = vista
        vista = 'ayuda'
      } else switch (tecla.name) {
        case 'q': return terminal.destroy()
        case 'escape': case 'left':
          if (vista === 'inicio' && tecla.name === 'escape') return terminal.destroy()
          vista = vista === 'ayuda' ? anterior : 'inicio'
          break
        case 'tab': {
          const i = entradas.findIndex(e => e.vista === vista)
          const siguiente = i < 0 ? (tecla.shift ? entradas.length - 1 : 0) : i + (tecla.shift ? -1 : 1)
          vista = entradas[(siguiente + entradas.length) % entradas.length].vista
          break
        }
        case 'return': case 'right': if (vista === 'inicio') vista = entradas[cursor()].vista; break
        case 'down': case 'j': mover(cursor() + 1); break
        case 'up': case 'k': mover(cursor() - 1); break
        case 'home': mover(0); break
        case 'end': mover(limite(vista)); break
        case 'space': if (vista === 'ayuda') mover(cursor() + terminal.height - 6); break
        case 'g': mover(tecla.shift ? limite(vista) : 0); break
        default: return
      }
      repintar()
    })
    if (animar) reloj = setInterval(repintar, 100)
    repintar()
    await terminal.closed
  } finally {
    clearInterval(reloj)
    terminal.destroy()
  }
}
