// =============================================================================
// [UI] VISTAS
// Lo que es una vista para la pantalla: pinta, recibe teclas y contesta qué
// hacer con la pila. Una vista de arriba se cambia por otra (tab, atajos); las
// de dentro se abren encima y se vuelve de ellas.
// =============================================================================

export interface Tecla { name: string; sequence: string; shift: boolean; ctrl: boolean }

export interface Respuesta {
  aviso?: string                // se enseña bajo el pie hasta la siguiente tecla
  abrir?: Vista                 // encima de la actual
  cambiar?: Vista               // en lugar de la actual
  ir?: string                   // a una vista de arriba, sin nada debajo
  volver?: true
  salir?: true
  reabrir?: true                // al salir, sigue la versión que está ahora en uso
}

// Lo que una vista puede pedir sin que haya una tecla de por medio.
export interface Pantalla {
  repintar(): void
  avisar(texto: string): void                       // cambia el aviso y repinta
  responder(de: Vista, r: Respuesta): void          // como a una tecla, si «de» sigue arriba
  copiar(texto: string): void                       // al portapapeles, por la terminal
  soltar(args: string[], entorno?: Record<string, string>): Promise<number>  // deja la terminal a un programa y vuelve con su salida
}

export interface Vista {
  readonly nombre: string
  // Mientras escribe, tab y «?» son suyas.
  readonly escribiendo?: boolean
  // Se mueve sola: hay que volver a pintarla.
  readonly animando?: boolean
  // Trabaja aparte: ctrl+c es una tecla suya y no cierra.
  readonly pausable?: boolean
  // Lo que hay que mirar al entrar; se pinta antes y después.
  cargar?(pantalla?: Pantalla): Promise<unknown> | void
  // Se vuelve a ella desde una vista que tenía encima.
  alVolver?(): Promise<unknown> | void
  // La terminal se cierra con ella delante.
  cerrar?(): void
  tecla(t: Tecla): Respuesta | void | Promise<Respuesta | void>
  pintar(columnas: number, alto: number, aviso?: string): string
  pegar?(texto: string): void
}

// El giro de lo que está en marcha, según la hora.
const giro = '⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏'
export const girando = (ahora = Date.now()) => giro[Math.floor(ahora / 100) % giro.length]

// Dónde queda el cursor de una lista tras una tecla de mover; nada si no lo es.
export function mover(cursor: number, total: number, { name, shift }: Tecla) {
  switch (name) {
    case 'j': case 'down': return cursor < total - 1 ? cursor + 1 : cursor
    case 'k': case 'up': return Math.max(0, cursor - 1)
    case 'g': return shift ? Math.max(0, total - 1) : 0
    case 'home': return 0
    case 'end': return Math.max(0, total - 1)
  }
}

// Un texto que se escribe, tras una tecla.
export function escribir(texto: string, { name, sequence, ctrl }: Tecla) {
  if (name === 'backspace') return [...texto].slice(0, -1).join('')
  return !ctrl && [...sequence].length === 1 && sequence >= ' ' && sequence !== '\x7f' ? texto + sequence : texto
}
