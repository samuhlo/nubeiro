import ayuda from './ayuda.txt' with { type: 'text' }
import version from '../VERSION' with { type: 'text' }
import { recetasDeSerie } from './catalogo'

const [orden, ...args] = Bun.argv.slice(2)
const cabecera = `nubeiro ${version.trim()}`

switch (orden) {
  case 'version':
  case '-version':
  case '--version':
    console.log(cabecera)
    break
  case 'ayuda':
  case '-h':
  case '-help':
  case '--help':
    process.stdout.write(`${cabecera} · ${ayuda}`)
    break
  case 'recetas':
    if (args.length === 1 && args[0] === '--json') {
      for (const receta of recetasDeSerie()) console.log(JSON.stringify(receta))
    } else {
      console.error('[ERR] :: OPCION_NO_VALE :: reason: nubeiro recetas [--por tema|modulo|servicio] [--json]')
      process.exitCode = 2
    }
    break
  default:
    console.error(`[ERR] :: ORDEN_DESCONOCIDA :: orden: ${orden} · reason: mira «nubeiro ayuda»`)
    process.exitCode = 2
}
