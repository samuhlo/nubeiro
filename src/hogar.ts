import { homedir } from 'node:os'
import { join } from 'node:path'

export const configuracion = join(process.env.XDG_CONFIG_HOME || join(homedir(), '.config'), 'nubeiro')
export const estado = join(process.env.XDG_STATE_HOME || join(homedir(), '.local/state'), 'nubeiro')
