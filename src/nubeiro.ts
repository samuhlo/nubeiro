import ayuda from './ayuda.txt' with { type: 'text' }
import version from '../VERSION' with { type: 'text' }

const opciones = Bun.argv.slice(2)
const [orden, ...args] = opciones
const cabecera = `nubeiro ${version.trim()}`

const unaVez = opciones.some(arg => arg === '-once' || arg === '--once')
const vista = opciones.filter(arg => arg !== '-once' && arg !== '--once')
if (!orden || ['-vista', '--vista', '-once', '--once'].includes(orden)) {
  const { vistas } = await import('./inicio')
  const nombre = vista[1] === 'piezas' ? 'acciones' : vista[1] ?? 'inicio'
  const interactiva = process.stdin.isTTY && process.stdout.isTTY
  if (vista.length === 1) {
    console.error('[ERR] :: OPCION_NO_VALE :: reason: flag needs an argument: -vista; mira «nubeiro ayuda»')
    process.exitCode = 2
  } else if (!vistas.includes(nombre)) {
    console.error(`[ERR] :: VISTA_NO_EXISTE :: vista: ${nombre} · reason: no hay ninguna vista «${nombre}»; hay ${vistas.join(', ')}`)
    process.exitCode = 2
  } else if (unaVez || !interactiva) {
    const { pintar, primero } = await import('./vistas')
    console.log(pintar(nombre, primero(nombre), 80, 0) + (interactiva ? '' : '\n\n[terminal] vista única · sin TTY'))
  } else {
    const { navegar } = await import('./terminal')
    await navegar(nombre)
  }
} else switch (orden) {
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
  case 'opciones': case 'identidad': {
    const { identidad, ordenOpciones } = await import('./opciones')
    const { fallo } = await import('./plano')
    const ejecutar = orden === 'identidad' ? identidad : ordenOpciones
    try {
      ejecutar(args.filter(a => a !== '--json'), args.includes('--json'))
    } catch (error) {
      fallo('HOGAR_ROTO', error instanceof Error ? error.message : String(error), '', 1)
    }
    break
  }
  case 'recetas': case 'piezas': case 'buscar': {
    const { listarCatalogo } = await import('./buscar')
    listarCatalogo(orden, args)
    break
  }
  default:
    console.error(`[ERR] :: ORDEN_DESCONOCIDA :: orden: ${orden} · reason: mira «nubeiro ayuda»`)
    process.exitCode = 2
}
