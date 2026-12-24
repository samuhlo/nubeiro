// =============================================================================
// [UI] VISTAS DE ARRIBA
// Las que se abren por su nombre, con tab o con su atajo desde el inicio.
// =============================================================================

import { VistaAyuda, VistaInicio } from './inicio'
import type { Vista } from './pantalla'
import { VistaAcciones } from './vista-acciones'
import { VistaContextos } from './vista-contextos'
import { VistaEjecuciones } from './vista-ejecuciones'
import { VistaExplorar } from './vista-explorar'
import { VistaOpciones } from './vista-opciones'
import { VistaRecetas } from './vista-recetas'
import { VistaSistema } from './vista-sistema'

// Con «animar», el logo del inicio hace su apertura.
export function abrirVista(nombre: string, animar = false): Vista {
  switch (nombre) {
    case 'inicio': return new VistaInicio(animar)
    case 'ayuda': return new VistaAyuda()
    case 'recetas': case 'comprobar': case 'calculadora': return new VistaRecetas(nombre)
    case 'acciones': return new VistaAcciones()
    case 'ejecuciones': return new VistaEjecuciones()
    case 'explorar': return new VistaExplorar()
    case 'opciones': return new VistaOpciones()
    case 'contexto': return new VistaContextos()
  }
  return new VistaSistema()
}
