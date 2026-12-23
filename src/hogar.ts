import { homedir } from 'node:os'
import { join } from 'node:path'

export const configuracion = join(process.env.XDG_CONFIG_HOME || join(homedir(), '.config'), 'nubeiro')
export const estado = join(process.env.XDG_STATE_HOME || join(homedir(), '.local/state'), 'nubeiro')

export function conTilde(ruta: string) { return ruta.startsWith(homedir() + '/') ? '~' + ruta.slice(homedir().length) : ruta }

// Lo que dice el sistema de un fichero que no se deja leer, escribir, crear o borrar.
export function razonFichero(e: unknown, ruta: string) {
  const { code, syscall = '', message } = e as NodeJS.ErrnoException, hace = { read: 'read', mkdir: 'mkdir', unlink: 'remove', stat: 'stat' }[syscall] ?? 'open'
  const dice = { ENOENT: 'no such file or directory', EACCES: 'permission denied', EISDIR: 'is a directory', ENOTDIR: 'not a directory' }[code ?? '']
  return dice ? `${hace} ${ruta}: ${dice}` : message
}
