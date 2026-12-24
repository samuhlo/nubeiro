// =============================================================================
// [DATA] MARCAS
// Las sustituciones «{…}» de una orden o de un fichero:
//   {vpc_cidr}               nombre
//   {perfil.alumno}          nombre «perfil», campo «alumno»
//   {etiquetas:vpc}          clase «etiquetas», nombre «vpc»
//   {patron:subred:Publica}  clase «patron», nombre «subred», papel «Publica»
// =============================================================================

export interface Marca { texto: string; clase: string; nombre: string; campo: string; papel: string }

export function leerMarca(texto: string): Marca {
  const [, clase, conClase, papel] = /^([^:]*):([^:]*):?(.*)$/s.exec(texto) ?? []
  if (clase !== undefined) return { texto, clase, nombre: conClase, campo: '', papel }
  const [, nombre, campo] = /^([^.]*)\.?(.*)$/s.exec(texto)!
  return { texto, clase: '', nombre, campo, papel: '' }
}

// Las marcas de un texto, en orden. Las llaves son de nubeiro: una sin pareja,
// dentro de otra o vacía es un error.
export function leerMarcas(texto: string) {
  const leidas: Marca[] = []
  let abierta = -1
  function falla(razon: string, inicio: number): never {
    const resto = [...texto.slice(inicio)]
    throw new Error(`${razon} en «${resto.slice(0, 40).join('')}${resto.length > 40 ? '…' : ''}»`)
  }
  for (let i = 0; i < texto.length; i++) {
    if (texto[i] === '{') {
      if (abierta >= 0) falla('llave dentro de llave', abierta)
      abierta = i
    } else if (texto[i] === '}') {
      // Los 20 de antes son bytes, como en Go.
      if (abierta < 0) {
        const antes = Buffer.from(texto.slice(0, i))
        falla('llave «}» suelta', i - antes.subarray(Math.max(0, antes.length - 20)).toString().length)
      }
      const dentro = texto.slice(abierta + 1, i)
      if (!dentro.trim()) falla('llaves vacías', abierta)
      leidas.push(leerMarca(dentro))
      abierta = -1
    }
  }
  if (abierta >= 0) falla('llave «{» sin cerrar', abierta)
  return leidas
}

// El texto partido en trozos y marcas, para cambiar las marcas una a una.
export function trocear(texto: string) {
  const trozos: (string | Marca)[] = []
  for (let resto = texto; resto;) {
    const inicio = resto.indexOf('{')
    if (inicio < 0) return [...trozos, resto]
    const fin = resto.indexOf('}', inicio)
    if (fin < 0) throw new Error(`llave «{» sin cerrar en «${resto}»`)
    trozos.push(resto.slice(0, inicio), ...leerMarcas(resto.slice(inicio, fin + 1)))
    resto = resto.slice(fin + 1)
  }
  return trozos
}

// En un fichero (user-data, JSON) solo es marca «{nombre}» con un nombre
// limpio: las demás llaves son del fichero, y «${…}» es de bash.
export const laxa = /(?<!\$)\{([A-Za-z_][A-Za-z0-9_]*(?:[.:][A-Za-z0-9_.:-]+)?)\}/g

export function trocearLaxo(texto: string) {
  const trozos: (string | Marca)[] = []
  let desde = 0
  for (const m of texto.matchAll(laxa)) {
    trozos.push(texto.slice(desde, m.index), leerMarca(m[1]))
    desde = m.index + m[0].length
  }
  return [...trozos, texto.slice(desde)]
}
