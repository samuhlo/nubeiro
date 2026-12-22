export function separarIdentidad(args: string[]) {
  if (args[0] === 'identidad' || args[0] === 'encargo') return { args, identidad: '' }
  const resto: string[] = []
  let identidad = ''
  for (let i = 0; i < args.length; i++) {
    if (args[i] === '--') {
      resto.push(...args.slice(i))
      break
    }
    const opcion = args[i].match(/^--?identidad(?:=([\s\S]*))?$/)
    if (!opcion) resto.push(args[i])
    else identidad = opcion[1] ?? args[++i]
  }
  return { args: resto, identidad }
}

export function argumentos(args: string[], marcas: string[], valores: string[], rechazar?: (razon: string) => void) {
  const sueltos: string[] = []
  const activas = new Set<string>()
  const datos = new Map<string, string>()
  const etiquetas: [string, string][] = []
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
    if (!opcion) return
    const [, nombre, pegado] = opcion
    if (marcas.includes(nombre)) {
      if (pegado === undefined || /^(1|t|T|true|True|TRUE)$/.test(pegado)) activas.add(nombre)
      else if (/^(0|f|F|false|False|FALSE)$/.test(pegado)) activas.delete(nombre)
      else { rechazar?.(`invalid boolean value ${JSON.stringify(pegado)} for -${nombre}: parse error`); return }
    } else if (valores.includes(nombre)) {
      const dato = pegado ?? args[++i]
      if (dato === undefined) { rechazar?.(`flag needs an argument: -${nombre}`); return }
      if (nombre === 'etiqueta') {
        const pos = dato.indexOf('=')
        if (pos < 1) return
        etiquetas.push([dato.slice(0, pos), dato.slice(pos + 1)])
      } else datos.set(nombre, dato)
    } else { rechazar?.(`flag provided but not defined: -${nombre}`); return }
  }
  return { sueltos, activas, datos, etiquetas, enJSON: activas.has('json') }
}
