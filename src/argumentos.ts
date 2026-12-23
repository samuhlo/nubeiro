// Quita «--nombre dato» de los argumentos de una orden; lo de detrás de «--» no se mira.
// Sin dato detrás, «dato» no está.
export function sacarOpcion(args: string[], nombre: string): { args: string[]; dato?: string } {
  const resto: string[] = []
  let dato: string | undefined = ''
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--') return { args: [...resto, ...args.slice(i)], dato }
    const [, suya, pegado] = /^--?([^=]*)(?:=([\s\S]*))?$/.exec(args[i]) ?? []
    if (suya !== nombre) resto.push(args[i])
    else if ((dato = pegado ?? args[++i]) === undefined) return { args: resto }
  }
  return { args: resto, dato }
}

// «clave=valor», o nada si no se escribe así.
export function partirEtiqueta(texto: string): [clave: string, valor: string] | undefined {
  const pos = texto.indexOf('=')
  return pos < 1 ? undefined : [texto.slice(0, pos), texto.slice(pos + 1)]
}

export function argumentos(args: string[], marcas: string[], valores: string[], rechazar?: (razon: string) => void) {
  const sueltos: string[] = []
  const activas = new Set<string>()
  const datos = new Map<string, string>()
  const varios = new Map<string, string[]>()        // una opción que se puede repetir
  for (let i = 0; i < args.length; i++) {
    const arg = args[i]
    if (arg === '--') {
      if (++i < args.length) sueltos.push(args[i])
      continue
    }
    if (arg === '-' || !arg.startsWith('-')) {
      sueltos.push(arg)
      continue
    }
    const opcion = arg.match(/^--?([^=-][^=]*)(?:=([\s\S]*))?$/)
    if (!opcion) { rechazar?.(`bad flag syntax: ${arg}`); return }
    const [, nombre, pegado] = opcion
    if (marcas.includes(nombre)) {
      if (pegado === undefined || /^(1|t|T|true|True|TRUE)$/.test(pegado)) activas.add(nombre)
      else if (/^(0|f|F|false|False|FALSE)$/.test(pegado)) activas.delete(nombre)
      else { rechazar?.(`invalid boolean value ${JSON.stringify(pegado)} for -${nombre}: parse error`); return }
    } else if (valores.includes(nombre)) {
      const dato = pegado ?? args[++i]
      if (dato === undefined) { rechazar?.(`flag needs an argument: -${nombre}`); return }
      datos.set(nombre, dato)
      varios.set(nombre, [...varios.get(nombre) ?? [], dato])
    } else if (nombre === 'h' || nombre === 'help') { rechazar?.('flag: help requested'); return } else { rechazar?.(`flag provided but not defined: -${nombre}`); return }
  }
  return { sueltos, activas, datos, varios, enJSON: activas.has('json') }
}
