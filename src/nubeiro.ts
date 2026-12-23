import ayuda from './ayuda.txt' with { type: 'text' }
import version from '../VERSION' with { type: 'text' }

import { separarIdentidad } from './argumentos'
import { fallo } from './plano'

const { args: opciones, identidad: temporal } = separarIdentidad(Bun.argv.slice(2))
if (temporal === undefined) {
  fallo('OPCION_NO_VALE', 'di cuál: --identidad <nombre>')
  process.exit(2)
}
if (temporal) {
  const { hogar } = await import('./opciones')
  const { prepararHogar } = await import('./configuracion')
  try {
    prepararHogar()
    const { nombres } = hogar()
    if (!nombres.includes(temporal)) {
      fallo('IDENTIDAD_DESCONOCIDA', `no hay ninguna identidad «${temporal}»; están ${nombres.join(', ')}`, `identidad: ${temporal}`)
      process.exit(2)
    }
  } catch (error) {
    fallo('HOGAR_ROTO', error instanceof Error ? error.message : String(error), '', 1)
    process.exit(1)
  }
}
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
    const { abrirVista } = await import('./vistas')
    const { mirarLinea } = await import('./linea')
    const abierta = abrirVista(nombre)
    if (!['ayuda', 'contexto'].includes(nombre)) await mirarLinea()
    await abierta.cargar?.()
    console.log(abierta.pintar(80, 0) + (interactiva ? '' : '\n\n[terminal] vista única · sin TTY'))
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
    try {
      if (orden === 'identidad') identidad(args)
      else await ordenOpciones(args, temporal)
    } catch (error) {
      fallo('HOGAR_ROTO', error instanceof Error ? error.message : String(error), '', 1)
    }
    break
  }
  case 'emulador': {
    const { emulador } = await import('./emulador')
    await emulador(args)
    break
  }
  case 'conectar': {
    const { conectar } = await import('./conectar')
    try { await conectar(args) } catch { fallo('CONTEXTOS_ROTOS', 'no se pudo preparar la conexión', '', 1) }
    break
  }
  case 'contexto': {
    const { contexto } = await import('./contextos')
    await contexto(args)
    break
  }
  case 'receta': {
    if (!args.length) fallo('FALTA_RECETA', 'di qué receta: nubeiro receta <nombre>, o nubeiro receta comprobar')
    else if (args[0] === 'comprobar') {
      const { comprobarCatalogo } = await import('./comprobar-catalogo')
      comprobarCatalogo(args[1], temporal)
    } else if (args[0] === 'leer') {
      const { leerReceta } = await import('./documento')
      leerReceta(args[1])
    } else if (args[0].startsWith('-')) fallo('FALTA_RECETA', 'di qué receta: nubeiro receta <nombre> [opciones]')
    else {
      const { avisarDeCoste, conFallos, ordenGuion, ordenHoja, ordenReceta } = await import('./receta')
      await conFallos(() => args[0] === 'hoja' ? ordenHoja(args.slice(1), temporal)
        : args[0] === 'guion' ? ordenGuion(args.slice(1), temporal) : (avisarDeCoste(args[0]), ordenReceta(args, temporal)))
    }
    break
  }
  case 'pieza': {
    const { conFallos, ordenReceta } = await import('./receta')
    if (!args.length) fallo('FALTA_PIEZA', 'di qué pieza: nubeiro pieza <nombre>; mira «nubeiro piezas»')
    else await conFallos(() => ordenReceta(args, temporal))
    break
  }
  case 'orden': {
    const { conFallos } = await import('./receta')
    const { ordenLibre } = await import('./orden-libre')
    await conFallos(() => ordenLibre(args, temporal))
    break
  }
  case 'entrar': case 'copiar': {
    const { conFallos } = await import('./receta')
    const acceso = await import('./entrar')
    await conFallos(() => acceso[orden](args, temporal))
    break
  }
  case 'ver': case 'etiquetar': case 'borrar': {
    const { conFallos } = await import('./receta')
    const explorar = await import('./ver')
    await conFallos(() => explorar[orden](args, temporal))
    break
  }
  case 'encargo': {
    const { conFallos } = await import('./receta')
    const { encargo } = await import('./encargos')
    await conFallos(() => encargo(args))
    break
  }
  case 'simulacros': case 'simulacro': case 'llega': {
    const { conFallos } = await import('./receta')
    const { listarSimulacros, simulacro, llega } = await import('./practicas')
    await conFallos(async () => orden === 'simulacros' ? listarSimulacros(args) : orden === 'llega' ? llega(args, temporal) : simulacro(args, temporal))
    break
  }
  case 'coste': {
    const { conFallos, ordenCoste } = await import('./receta')
    await conFallos(() => ordenCoste(args, temporal))
    break
  }
  case 'tarifa': {
    const { conFallos } = await import('./receta')
    const { tarifa } = await import('./tarifa')
    await conFallos(() => tarifa(args, temporal))
    break
  }
  case 'ejecuciones': case 'comprobar': {
    const { conFallos } = await import('./receta')
    const { ejecuciones, ordenComprobar } = await import('./ejecuciones')
    await conFallos(async () => orden === 'comprobar' ? ordenComprobar(args, temporal) : ejecuciones(args))
    break
  }
  case 'seguir': {
    const { conFallos } = await import('./receta')
    const { seguir } = await import('./seguir')
    await conFallos(() => seguir(args, temporal))
    break
  }
  case 'limpiar': {
    const { conFallos } = await import('./receta')
    const { limpiar } = await import('./limpiar')
    await conFallos(() => limpiar(args, temporal))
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
