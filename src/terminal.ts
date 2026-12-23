import { createCliRenderer, TextRenderable } from '@opentui/core'
import { contexto, Seleccion } from './recetas'
import { documento } from './documento'
import { programa } from './catalogo'
import { VistaOpciones } from './vista-opciones'
import { VistaAcciones } from './vista-acciones'
import { VistaContextos } from './vista-contextos'
import { entradas } from './inicio'
import { limite, pintar, pintarLectura, primero } from './vistas'

export async function navegar(vista: string) {
  const terminal = await createCliRenderer({ exitOnCtrlC: true, useMouse: false })
  const inicio = Date.now()
  let animar = vista === 'inicio' && !process.env.NO_COLOR && process.env.TERM !== 'dumb'
  let reloj: Timer | undefined
  try {
    const listas = new Map([['recetas', new Seleccion()], ['comprobar', new Seleccion()]])
    const cursores = new Map<string, number>()
    let anterior = 'inicio'
    let ajustes: VistaOpciones | undefined
    let contextos: VistaContextos | undefined
    let acciones: VistaAcciones | undefined
    let lectura: { titulo: string; lineas: string[]; volver: string } | undefined
    let aviso = ''
    const texto = new TextRenderable(terminal, { wrapMode: 'none' })
    const cursor = () => cursores.get(vista) ?? primero(vista)
    const repintar = () => {
      const fase = animar ? Math.min(1, (Date.now() - inicio) / 2400) : 1
      if (fase === 1) clearInterval(reloj)
      if (terminal.isDestroyed) return
      if (vista === 'contexto') {
        if (!contextos) {
          contextos = new VistaContextos(terminal, repintar)
          void contextos.cargar().then(repintar)
        }
        texto.content = contextos.pintar(terminal.width, terminal.height)
        return
      }
      if (vista === 'opciones') ajustes ??= new VistaOpciones()
      if (vista === 'acciones') acciones ??= new VistaAcciones()
      else if (vista !== 'receta' && vista !== 'ayuda') acciones = undefined
      if (vista === 'receta' && lectura) {
        texto.content = pintarLectura(lectura.titulo, lectura.lineas, cursor(), terminal.height)
        return
      }
      if (vista === 'acciones' && acciones) {
        texto.content = acciones.pintar(terminal.width, terminal.height, aviso)
        return
      }
      const contenido = pintar(vista, cursor(), terminal.width, terminal.height, fase, listas.get(vista), ajustes)
      texto.content = aviso ? contenido.replace(/\n\n([^\n]+)$/, `\n  ${aviso}\n$1`) : contenido
    }
    terminal.root.add(texto)
    terminal.on('resize', repintar)
    terminal.keyInput.on('paste', evento => {
      if (vista !== 'contexto' || !contextos) return
      contextos.pegar(new TextDecoder().decode(evento.bytes))
      repintar()
    })
    terminal.keyInput.on('keypress', tecla => {
      animar = false
      aviso = ''
      const panel = vista === 'opciones' ? ajustes : vista === 'contexto' ? contextos : vista === 'acciones' ? acciones : undefined
      if (panel) {
        const accion = panel.tecla(tecla)
        if (accion instanceof Promise) return void accion.then(repintar)
        if (accion) return repintar()
      }
      const lista = listas.get(vista)
      const pagina = Math.max(terminal.height - 8, 5)
      const maximo = vista === 'receta' && lectura ? Math.max(0, lectura.lineas.length - pagina) : lista?.filas().length ?? limite(vista)
      const mover = (n: number) => cursores.set(vista, Math.max(vista === 'comprobar' || lista?.filtro ? 1 : 0, Math.min(maximo, n)))
      if (lista?.buscando) {
        if (tecla.name === 'return') lista.buscando = false
        else if (tecla.name === 'escape') { lista.buscando = false; lista.filtro = '' }
        else if (tecla.name === 'backspace') lista.filtro = lista.filtro.slice(0, -1)
        else if (tecla.sequence.length === 1 && !tecla.ctrl) lista.filtro += tecla.sequence
        cursores.set(vista, 1)
        return repintar()
      }
      // Abrir los valores de una acción aún solo dice si falta el programa.
      if (vista === 'acciones' && ['return', 'right'].includes(tecla.name)) {
        if (!Bun.which(programa)) aviso = contexto
        return repintar()
      }
      if ((lista || vista === 'acciones') && tecla.name === 'l') {
        const r = lista ? lista.filas()[cursor() - 1]?.r : acciones?.elegida()
        if (!r) return
        if (!Bun.which(programa)) aviso = contexto
        else {
          lectura = { titulo: r.titulo + (r.origen ? ' · ' + r.origen : ''), lineas: documento(r), volver: vista }
          vista = 'receta'
          mover(0)
        }
        return repintar()
      }
      if (lista && tecla.name === 'f') { lista.buscando = true; return repintar() }
      if (lista && tecla.name === 'm') { mover(lista.agrupar(cursor())); return repintar() }
      if (lista?.filtro && tecla.name === 'escape') { lista.filtro = ''; return repintar() }
      const destino = vista === 'inicio' ? entradas.find(e => e.atajo === tecla.name) : undefined
      if (destino) vista = destino.vista
      else if (tecla.sequence === '?' && vista !== 'ayuda') {
        anterior = vista
        vista = 'ayuda'
      } else switch (tecla.name) {
        case 'q': return terminal.destroy()
        case 'escape': case 'left':
          if (vista === 'inicio' && tecla.name === 'escape') return terminal.destroy()
          vista = vista === 'ayuda' ? anterior : vista === 'receta' && lectura ? lectura.volver : 'inicio'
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
        case 'end': mover(maximo); break
        case 'space': case 'pagedown':
          if (vista === 'ayuda') mover(cursor() + terminal.height - 6)
          else if (vista === 'receta') mover(cursor() + pagina)
          break
        case 'pageup': if (vista === 'receta') mover(cursor() - pagina); break
        case 'g': mover(tecla.shift ? maximo : 0); break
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
