// =============================================================================
// [UI] COLOR
// Los cuatro colores de la marca; no hay más. Solo se pinta en una terminal que lo
// admita: sin activar, cada función devuelve el texto tal cual.
// =============================================================================

export const fondos = '#0B0B0B', claros = '#FAF3F0', grises = '#737373', amarillos = '#FFCA40'

let activo = false
export function activarColor() { activo = process.env.NO_COLOR === undefined && process.env.TERM !== 'dumb' }
export const hayColor = () => activo

const rgb = (hex: string) => [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16)).join(';')
export const tinta = (hex: string, texto: string) => activo && texto && hex ? `\x1b[38;2;${rgb(hex)}m${texto}\x1b[39m` : texto
export const fondo = (hex: string, texto: string) => activo && texto && hex ? `\x1b[48;2;${rgb(hex)}m${texto}\x1b[49m` : texto

export const claro = (texto: string) => tinta(claros, texto)          // el texto
export const gris = (texto: string) => tinta(grises, texto)           // origen, ayudas, pendiente, órdenes
export const amarillo = (texto: string) => tinta(amarillos, texto)    // cursor, marcas y lo que pide atención
// La que señala la fila y la del sitio donde se escribe van en amarillo si no llevan ya otro.
export const conMarcas = (texto: string) => activo ? texto.replace(/(?<!\x1b\[[\d;]*m)[▸▏]/g, m => amarillo(m)) : texto
export const fuerte = (texto: string) => activo && texto ? `\x1b[1m${texto}\x1b[22m` : texto
