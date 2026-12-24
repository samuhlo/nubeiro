import ayuda from './ayuda.txt' with { type: 'text' }

import { sacarOpcion } from './argumentos'
import { completarPath } from './hogar'
import { aErrores, fallo } from './plano'
import { version } from './version'

completarPath()

const escritas = Bun.argv.slice(2)
const { args: opciones, dato: temporal } = ['identidad', 'encargo'].includes(escritas[0]) ? { args: escritas, dato: '' } : sacarOpcion(escritas, 'identidad')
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
let [orden, ...args] = opciones
// Las que preguntan a la ia admiten otro modelo u otro esfuerzo solo para esa vez.
// MOTIVO -> Se sacan antes de repartir: «pregunta» toma todos sus argumentos como texto.
const eleccion: Record<'modelo' | 'esfuerzo', string> = { modelo: '', esfuerzo: '' }
if (['pregunta', 'arreglo', 'enunciado'].includes(orden) || orden === 'receta' && args[0] === 'nueva') {
  for (const [nombre, dato] of [['modelo', 'modelo'], ['esfuerzo', 'nivel']] as const) {
    const sacada = sacarOpcion(args, nombre)
    if (sacada.dato === undefined) {
      fallo('OPCION_NO_VALE', `di cuál: --${nombre} <${dato}>`)
      process.exit(2)
    }
    args = sacada.args
    eleccion[nombre] = sacada.dato
  }
}
const cabecera = `nubeiro ${version}`

const unaVez = opciones.some(arg => arg === '-once' || arg === '--once')
const vista = opciones.filter(arg => arg !== '-once' && arg !== '--once')
if (!orden || ['-vista', '--vista', '-once', '--once'].includes(orden)) {
  const { vistas } = await import('./inicio')
  const nombre = vista[1] === 'piezas' ? 'acciones' : vista[1] ?? 'inicio'
  const interactiva = process.stdin.isTTY && process.stdout.isTTY
  if (vista.length === 1) {
    aErrores('[ERR] :: OPCION_NO_VALE :: reason: flag needs an argument: -vista; mira «nubeiro ayuda»')
    process.exitCode = 2
  } else if (!vistas.includes(nombre)) {
    aErrores(`[ERR] :: VISTA_NO_EXISTE :: vista: ${nombre} · reason: no hay ninguna vista «${nombre}»; hay ${vistas.join(', ')}`)
    process.exitCode = 2
  } else if (unaVez || !interactiva) {
    const { abrirVista } = await import('./vistas')
    const { mirarLinea } = await import('./linea')
    const { activarColor, conMarcas } = await import('./color')
    const abierta = abrirVista(nombre)
    if (!['ayuda', 'contexto'].includes(nombre)) await mirarLinea()
    await abierta.cargar?.()
    if (process.stdout.isTTY) activarColor()
    console.log(conMarcas(abierta.pintar(80, 0)) + (interactiva ? '' : '\n\n[terminal] vista única · sin TTY'))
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
    const propia = args[0]
    if (!args.length) fallo('FALTA_RECETA', 'di qué receta: nubeiro receta <nombre>, o nubeiro receta comprobar')
    else if (propia === 'nueva' || propia === 'editar' || propia === 'fijar' || propia === 'quitar') {
      const { conFallos } = await import('./receta')
      const ordenes = await import('./receta-propia')
      await conFallos(async () => ordenes[propia](args.slice(1), temporal, eleccion))
    } else if (args[0] === 'comprobar') {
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
  // De dentro: la pantalla se lanza a sí misma para editar en otra pestaña de herdr y
  // esperar. No sale en la ayuda.
  case '_editar': {
    const { conFallos, falla } = await import('./receta')
    const { abrirEditor } = await import('./editor')
    await conFallos(async () => {
      if (args.length !== 1) falla('OPCION_NO_VALE', 'nubeiro _editar <fichero>', '', 2)
      await abrirEditor(args[0]).catch(e => falla(e.codigo ?? 'ERROR', e.message, e.detalle))
    })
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
  case 'doctor': {
    const { conFallos } = await import('./receta')
    const { doctor } = await import('./doctor')
    await conFallos(doctor)
    break
  }
  case 'skill': {
    const { conFallos } = await import('./receta')
    const { skill } = await import('./skill')
    await conFallos(() => skill(args))
    break
  }
  case 'instalar': case 'actualizar': case 'volver': case 'desinstalar': case 'novedades': {
    const { conFallos } = await import('./receta')
    const entregas = await import('./instalar')
    await conFallos(() => entregas[orden as 'instalar' | 'actualizar' | 'volver' | 'desinstalar' | 'novedades'](args))
    break
  }
  case 'ia': {
    const { conFallos } = await import('./receta')
    const { ia } = await import('./ia')
    await conFallos(() => ia(args, temporal))
    break
  }
  case 'pregunta': case 'arreglo': {
    const { conFallos } = await import('./receta')
    const preguntas = await import('./preguntar')
    await conFallos(() => preguntas[orden as 'pregunta' | 'arreglo'](args, temporal, eleccion))
    break
  }
  case 'enunciado': {
    const { conFallos } = await import('./receta')
    const { enunciado } = await import('./enunciado')
    await conFallos(() => enunciado(args, temporal, eleccion))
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
    aErrores(`[ERR] :: ORDEN_DESCONOCIDA :: orden: ${orden} · reason: mira «nubeiro ayuda»`)
    process.exitCode = 2
}
