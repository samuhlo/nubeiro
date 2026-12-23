import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { estado } from './hogar'

const carpeta = join(estado, 'encargos')

// El nombre del encargo abierto, o vacío. Uno borrado a mano no se queda abierto.
export function encargoAbierto() {
  const ruta = join(carpeta, '.abierto')
  const nombre = existsSync(ruta) ? readFileSync(ruta, 'utf8').trim() : ''
  return existsSync(join(carpeta, nombre + '.json')) ? nombre : ''
}
