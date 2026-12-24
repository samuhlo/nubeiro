// La versión de este nubeiro: la que pone la construcción de una release o, sin ella, la
// de VERSION.
import archivo from '../VERSION' with { type: 'text' }

declare const VERSION_CONSTRUIDA: string | undefined
export const version = typeof VERSION_CONSTRUIDA === 'string' ? VERSION_CONSTRUIDA : String(archivo).trim()
