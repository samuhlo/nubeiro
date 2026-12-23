// =============================================================================
// [UI] VISTAS DE ARRIBA
// Las que se abren por su nombre, con tab o con su atajo desde el inicio.
// =============================================================================

import { cabecera, pie } from './dibujo'
import { VistaAyuda, VistaInicio } from './inicio'
import { lineaActual } from './linea'
import type { Tecla, Vista } from './pantalla'
import type { TerminalSesion } from './conectar'
import { VistaAcciones } from './vista-acciones'
import { VistaContextos } from './vista-contextos'
import { VistaEjecuciones } from './vista-ejecuciones'
import { VistaExplorar } from './vista-explorar'
import { VistaOpciones } from './vista-opciones'
import { VistaRecetas } from './vista-recetas'

export function abrirVista(nombre: string, terminal?: TerminalSesion, repintar?: () => void): Vista {
  // Con terminal, el logo del inicio hace su apertura.
  switch (nombre) {
    case 'inicio': return new VistaInicio(!!terminal)
    case 'ayuda': return new VistaAyuda()
    case 'recetas': case 'comprobar': case 'calculadora': return new VistaRecetas(nombre)
    case 'acciones': return new VistaAcciones()
    case 'ejecuciones': return new VistaEjecuciones()
    case 'explorar': return new VistaExplorar()
    case 'opciones': return conSalida('opciones', new VistaOpciones(), repintar)
    case 'contexto': {
      const contextos = new VistaContextos(terminal, repintar)
      const vista = conSalida('contexto', contextos, repintar)
      vista.cargar = () => contextos.cargar()
      vista.pegar = texto => contextos.pegar(texto)
      return vista
    }
  }
  return new VistaPendiente(nombre)
}

// Un panel que contesta si la tecla era suya: con las que no, se sale o se vuelve
// al inicio.
interface Panel { escribiendo: boolean; tecla(t: Tecla): boolean | Promise<unknown>; pintar(columnas: number, alto: number): string }

function conSalida(nombre: string, panel: Panel, repintar = () => {}): Vista {
  return {
    nombre,
    get escribiendo() { return panel.escribiendo },
    pintar: (columnas, alto) => panel.pintar(columnas, alto),
    tecla(t) {
      const suya = panel.tecla(t)
      // Lo que tarda no para las teclas: el panel sabe cuáles valen mientras.
      if (suya instanceof Promise) void suya.then(repintar)
      else if (!suya) return alSalir(t)
    },
  }
}

function alSalir({ name }: Tecla) {
  if (name === 'q') return { salir: true as const }
  if (name === 'escape' || name === 'left') return { ir: 'inicio' }
}

// Lo que todavía no se ha trasladado: su sitio y sus teclas.
class VistaPendiente implements Vista {
  constructor(readonly nombre: string) {}
  tecla = alSalir

  pintar(columnas: number, alto: number) {
    return cabecera(this.nombre, '012  SISTEMA', { columnas, alto }) + `  ✗ ${lineaActual()}\n\n` + pie('esc inicio · q salir', alto ? columnas : Infinity)
  }
}
