import { createCliRenderer, TextRenderable } from '@opentui/core'
import { pantallaRecetas, ultima } from './recetas'

export async function navegarRecetas() {
  const terminal = await createCliRenderer({ exitOnCtrlC: true, useMouse: false })
  try {
    let cursor = 1
    const texto = new TextRenderable(terminal, { wrapMode: 'none' })
    const pintar = () => {
      texto.content = pantallaRecetas(cursor, terminal.width, terminal.height)
    }
    terminal.root.add(texto)
    terminal.on('resize', pintar)
    terminal.keyInput.on('keypress', tecla => {
      switch (tecla.name) {
        case 'q': return terminal.destroy()
        case 'down': case 'j': cursor = Math.min(ultima, cursor + 1); break
        case 'up': case 'k': cursor = Math.max(0, cursor - 1); break
        case 'home': cursor = 0; break
        case 'end': cursor = ultima; break
        case 'g': cursor = tecla.shift ? ultima : 0; break
        default: return
      }
      pintar()
    })
    pintar()
    await terminal.closed
  } finally {
    terminal.destroy()
  }
}
