// =============================================================================
// [UI] PANTALLA
// La pila de vistas sobre la terminal. Las teclas se atienden de una en una: si
// una espera a la nube, las siguientes van detrás y caen en la vista que toque.
// =============================================================================

import { createCliRenderer, TextRenderable } from '@opentui/core'
import { cortar } from './dibujo'
import { vistas } from './inicio'
import { mirarLinea } from './linea'
import type { Pantalla, Respuesta, Tecla, Vista } from './pantalla'
import { abrirVista } from './vistas'

// La vista de arriba que toca con tab; desde la ayuda, el inicio.
function siguiente(nombre: string, atras: boolean) {
  const lista = vistas.slice(0, -1), i = lista.indexOf(nombre)
  return lista[i < 0 ? 0 : (i + (atras ? lista.length - 1 : 1)) % lista.length]
}

export async function navegar(nombre: string) {
  const terminal = await createCliRenderer({ exitOnCtrlC: false, useMouse: false })
  const texto = new TextRenderable(terminal, { wrapMode: 'none' })
  let pila: Vista[] = [], aviso = '', cola = Promise.resolve()

  const pantalla: Pantalla = {
    repintar,
    avisar(texto) { aviso = texto; repintar() },
    responder(de, r) { if (pila.at(-1) === de) atender({ aviso, ...r }) },
    // MOTIVO -> El copiar de OpenTUI no sirve dentro de tmux: envuelve la petición
    // para la terminal de fuera, y tmux descarta esas envolturas si no se le dice.
    copiar(texto) { process.stdout.write(`\x1b]52;c;${Buffer.from(texto).toString('base64')}\x07`) },
    async soltar(args) {
      await terminal.suspend()
      try { return await Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' }).exited }
      finally { await terminal.resume() }
    },
  }

  function repintar() {
    if (terminal.isDestroyed) return
    const { width, height } = terminal, pintado = pila.at(-1)!.pintar(width, height, aviso)
    texto.content = (aviso ? `${pintado}\n\n  ${aviso}` : pintado).split('\n').map(l => cortar(l, width)).join('\n')
  }

  // Lo que mira al entrar no bloquea: se pinta ya y otra vez al llegar.
  function cargar(vista: Vista) {
    void Promise.all([pila.length === 1 && vista.nombre !== 'contexto' && mirarLinea(vista.nombre === 'inicio'), vista.cargar?.(pantalla)]).then(repintar)
    repintar()
  }

  function ir(nombre: string) {
    pila = [abrirVista(nombre, terminal, repintar)]
    cargar(pila[0])
  }

  function atender({ aviso: nuevo = '', abrir, cambiar, ir: destino, volver, salir }: Respuesta) {
    // GUARD -> La respuesta puede llegar con la pantalla ya cerrada: no abre nada.
    if (terminal.isDestroyed) return
    aviso = nuevo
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
    const respuesta = vista.tecla(t)
    repintar()
    atender(await respuesta ?? {})
  }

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
    terminal.destroy()
  }
}
