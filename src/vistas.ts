import { ayuda, inicio, vistas } from './inicio'
import { VistaOpciones } from './vista-opciones'
import { contexto, pantallaRecetas, Seleccion } from './recetas'

export const titulos: Record<string, string> = {
  contexto: '001  CONTEXTO', acciones: '011  ACCIONES · por servicio', calculadora: '014  CALCULADORA · cuánto cuesta, con precios de lista',
  explorar: '007  EXPLORAR', comprobar: '009  COMPROBAR · elige la receta · por tema', ejecuciones: '010  EJECUCIONES',
  opciones: '015  OPCIONES', sistema: '012  SISTEMA',
}

const pies: Record<string, string> = {
  contexto: 'enter usar · p pegar credenciales · s iniciar sso · n nuevo · v ver órdenes',
  explorar: 'mías = creadas en una ejecución de nubeiro\n  enter ver · f buscar · r refrescar · R región · m solo las mías · v ver órdenes',
  ejecuciones: 'enter ver · s seguir · b comprobar · o órdenes · L limpiar',
}

export function cabecera(vista: string, titulo = titulos[vista], linea = contexto) {
  return `  nubeiro   ${vista.padEnd(16)}${linea}\n  ${vistas.slice(1, -1).join(' ')}\n\n  // ${titulo}\n\n`
}

export function pintarLectura(titulo: string, lineas: string[], desde: number, alto: number) {
  const fin = desde + Math.max(5, alto - 8)
  const visibles = lineas.slice(desde, fin).map(l => l ? '  ' + l : '')
  if (fin < lineas.length) visibles.push('  …')
  return cabecera('receta', '008  RECETA · ' + titulo) + visibles.join('\n') + '\n\n  j/k mover · e editar · s exportar guion · x ejecutar · esc volver'
}

export function pintar(vista: string, cursor: number, columnas: number, alto: number, fase = 1, seleccion?: Seleccion, ajustes?: VistaOpciones) {
  if (vista === 'opciones') return cabecera(vista) + (ajustes ?? new VistaOpciones()).pintar(columnas, alto)
  if (vista === 'inicio') return inicio(cursor, columnas, alto, fase)
  if (vista === 'ayuda') return ayuda(cursor, alto)
  if (primero(vista)) return pantallaRecetas(cursor, columnas, alto, vista === 'comprobar', seleccion)
  const cuerpo = vista === 'ejecuciones' ? 'ninguna' : `✗ ${contexto}`
  return cabecera(vista) + `  ${cuerpo}\n\n  ${pies[vista] ? pies[vista] + ' · ' : ''}esc inicio · q salir`
}

export function primero(vista: string) {
  return vista === 'recetas' || vista === 'comprobar' ? 1 : 0
}

export function limite(vista: string) {
  if (vista === 'inicio') return vistas.length - 3
  if (vista === 'ayuda') return 30
  return 0
}
