// =============================================================================
// [CORE] BLOQUEO DE UNA EJECUCIÓN
// Dos nubeiro sobre la misma ejecución harían dos veces lo que falta. Cada uno
// deja en su carpeta un archivo con su número de proceso y su hora de arranque, y
// después mira si hay otro vivo: así, si llegan a la vez, no pasan los dos (puede
// que ninguno). El de un proceso muerto se retira. Go no conoce este bloqueo.
// =============================================================================

import { existsSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const prefijo = '.en-marcha-'
const tomados = new Set<string>()

export class Ocupada extends Error { constructor() { super('la está usando otro nubeiro; espera a que acabe o ciérralo') } }

// Cuándo arrancó un proceso, o nada si no está. El sistema reutiliza los números:
// sin esto, un bloqueo viejo parecería vivo.
function arranque(pid: string) {
  if (existsSync('/proc/self/stat')) {
    try {
      // El nombre del programa va entre paréntesis y puede llevar espacios.
      const campos = readFileSync(`/proc/${pid}/stat`, 'utf8').replace(/^.*\)\s*/s, '').split(' ')
      return campos[0] === 'Z' ? '' : campos[19]
    } catch { return '' }
  }
  const ps = Bun.spawnSync(['/bin/ps', '-o', 'lstart=', '-p', pid], { env: { LC_ALL: 'C', TZ: 'UTC' } })
  return ps.stdout.toString().replace(/\W+/g, '')
}

function vive(archivo: string) {
  const [pid, desde] = archivo.slice(prefijo.length).split('-')
  // FAIL CLOSED -> Si no se puede saber, se da por vivo.
  try { return arranque(pid) === desde } catch { return true }
}

let mio = ''
export function bloquear(carpeta: string) {
  mio ||= `${prefijo}${process.pid}-${arranque(String(process.pid))}`
  const ruta = join(carpeta, mio)
  if (tomados.has(ruta)) return
  writeFileSync(ruta, '', { mode: 0o600 })
  tomados.add(ruta)
  for (const otro of readdirSync(carpeta).filter(n => n.startsWith(prefijo) && n !== mio)) {
    if (!vive(otro)) { rmSync(join(carpeta, otro), { force: true }); continue }
    soltar(carpeta)
    throw new Ocupada()
  }
}

export function soltar(carpeta: string) { retirar(join(carpeta, mio)) }

function retirar(ruta: string) {
  if (!tomados.delete(ruta)) return
  try { rmSync(ruta, { force: true }) } catch { /* el siguiente verá que este proceso ya no está */ }
}

process.on('exit', () => { for (const ruta of tomados) retirar(ruta) })
