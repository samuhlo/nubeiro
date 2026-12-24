import { existsSync } from 'node:fs'
import { homedir } from 'node:os'
import { dirname, isAbsolute, join, normalize } from 'node:path'

// Una variable XDG que no es una ruta absoluta no cuenta.
const xdg = (valor = '', defecto: string) => join(isAbsolute(valor) ? valor : join(homedir(), defecto), 'nubeiro')

export const configuracion = xdg(process.env.XDG_CONFIG_HOME, '.config')
export const estado = xdg(process.env.XDG_STATE_HOME, '.local/state')
export const raiz = xdg(process.env.XDG_DATA_HOME, '.local/share')       // las versiones instaladas de nubeiro
export const enlaces = join(homedir(), '.local/bin')
export const enlacesEnElPath = (process.env.PATH ?? '').split(':').some(d => d && normalize(d + '/') === enlaces + '/')

// MOTIVO -> El programa de la nube que instala nubeiro queda en «enlaces»: tiene que
// encontrarse aunque esa carpeta no esté en el PATH. Va al final, para no tapar a otro.
export function completarPath() { if (!enlacesEnElPath) process.env.PATH = `${process.env.PATH ?? ''}:${enlaces}` }

export function conTilde(ruta: string) { return ruta.startsWith(homedir() + '/') ? '~' + ruta.slice(homedir().length) : ruta }

// Lo que dice el sistema de un fichero que no se deja leer, escribir, crear o borrar.
export function razonFichero(e: unknown, ruta: string) {
  const { code, syscall = '', message } = e as NodeJS.ErrnoException, hace = { read: 'read', mkdir: 'mkdir', unlink: 'remove', stat: 'stat' }[syscall] ?? 'open'
  // Quien no deja crear una carpeta es el archivo que hay en su camino.
  if (code === 'ENOTDIR' && syscall === 'mkdir') while (!existsSync(ruta)) ruta = dirname(ruta)
  const dice = { ENOENT: 'no such file or directory', EACCES: 'permission denied', EISDIR: 'is a directory', ENOTDIR: 'not a directory' }[code ?? '']
  return dice ? `${hace} ${ruta}: ${dice}` : message
}
