import { chmodSync, existsSync, lstatSync, mkdirSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { userInfo } from 'node:os'
import { join } from 'node:path'
import { isMap, isScalar, parseDocument, type ParsedNode } from 'yaml'
import perfil from '../catalogo/perfil.yaml' with { type: 'text' }
import preferencias from '../catalogo/preferencias.yaml' with { type: 'text' }
import { configuracion, estado } from './hogar'

const plantillas = { perfil: String(perfil).replace('{usuario}', userInfo().username), preferencias: String(preferencias) }
export class TextoMultilinea extends Error {
  constructor() {
    super('es un texto de varias líneas; cámbialo a mano')
  }
}

export type Archivo = keyof typeof plantillas
export type Cambio = { ruta: string[]; dato?: string | number; nuevo?: string }

function claveYaml(clave: string) {
  return /^[\p{L}_][\p{L}\p{N}_.-]*$/u.test(clave) && !/^(true|false|null|yes|no|on|off)$/i.test(clave) ? clave : JSON.stringify(clave)
}

function documento(datos: string) {
  const doc = parseDocument(datos)
  const error = doc.errors[0]
  if (error?.code === 'BAD_INDENT' && /[[{]$/.test(datos.trimEnd())) {
    const linea = datos.trimEnd().split('\n').length
    throw new Error(`línea ${linea}: el yaml no se entiende (did not find expected node content)`)
  }
  if (error || !isMap(doc.contents)) throw new Error('El archivo de configuración no es un mapa YAML válido')
  return doc
}

function poner(datos: string, { ruta, dato, nuevo }: Cambio): string {
  const doc = documento(datos)
  const valor = doc.getIn(ruta, true) as ParsedNode | undefined
  const escalar = typeof dato === 'number' ? String(dato) : JSON.stringify(dato)
  if (valor && dato !== undefined) {
    if (!isScalar(valor)) throw new Error('La clave no es un valor simple')
    const [inicio, fin] = valor.range
    if (datos.slice(inicio, fin).includes('\n')) throw new TextoMultilinea()
    const texto = typeof dato === 'string' && /^[a-z][a-z0-9-]*$/.test(dato) && !['null','true','false'].includes(dato) ? dato : escalar
    return datos.slice(0, inicio) + texto + datos.slice(fin)
  }
  if (dato === undefined) {
    if (!valor) return datos
    const padre = doc.getIn(ruta.slice(0, -1), true)
    if (!isMap(padre)) throw new Error('No se encuentra el grupo de la clave')
    const clave = padre.items.find(p => isScalar(p.key) && p.key.value === ruta.at(-1))?.key
    if (!isScalar(clave) || !clave.range) throw new Error('No se encuentra la línea de la clave')
    if (nuevo !== undefined) return datos.slice(0, clave.range[0]) + claveYaml(nuevo) + datos.slice(clave.range[1])
    if (padre.items.length === 1 && ruta.length > 1) return poner(datos, { ruta: ruta.slice(0, -1) })
    if (padre.flow) {
      const inicio = clave.range[0], fin = valor.range[1]
      const despues = datos.slice(fin).match(/^[ \t]*,[ \t]*/)
      if (despues) return datos.slice(0, inicio) + datos.slice(fin + despues[0].length)
      const antes = datos.slice(0, inicio).match(/,[ \t]*$/)
      if (antes) return datos.slice(0, inicio - antes[0].length) + datos.slice(fin)
      throw new Error('No se puede quitar la clave sin tocar otras líneas')
    }
    const desde = datos.lastIndexOf('\n', clave.range[0]) + 1
    const hasta = datos.indexOf('\n', valor.range[1] - 1)
    return datos.slice(0, desde) + (hasta < 0 ? '' : datos.slice(hasta + 1))
  }
  let nivel = ruta.length - 1
  while (nivel && !doc.hasIn(ruta.slice(0, nivel))) nivel--
  const padre = doc.getIn(ruta.slice(0, nivel), true)
  if (!isMap(padre) || !padre.range) throw new Error('No se puede insertar la clave sin tocar otras líneas')
  if (padre.flow) {
    const fin = padre.range[1] - 1
    const pos = datos.slice(0, fin).trimEnd().length
    const separador = padre.items.length && datos[pos - 1] !== ',' ? ', ' : ' '
    let valor = escalar
    for (let i = ruta.length - 1; i > nivel; i--) valor = `{ ${claveYaml(ruta[i])}: ${valor} }`
    return datos.slice(0, pos) + separador + claveYaml(ruta[nivel]) + ': ' + valor + datos.slice(pos)
  }
  const inicio = padre.range[0]
  const sangria = datos.slice(datos.lastIndexOf('\n', inicio) + 1, inicio)
  const insertar = nivel ? padre.range[1] : datos.length
  const salto = datos.includes('\r\n') ? '\r\n' : '\n'
  const bloque = ruta.slice(nivel).map((clave, i) => {
    return sangria + '  '.repeat(i) + claveYaml(clave) + ':'
  }).join(salto) + ' ' + escalar + salto
  return datos.slice(0, insertar) + (datos[insertar - 1] === '\n' ? '' : salto) + bloque + datos.slice(insertar)
}

export function prepararHogar() {
  for (const dir of [configuracion, join(estado, 'ejecuciones')]) mkdirSync(dir, { recursive: true, mode: 0o700 })
  for (const [nombre, datos] of Object.entries(plantillas)) {
    try {
      writeFileSync(join(configuracion, nombre + '.yaml'), datos, { flag: 'wx', mode: 0o600 })
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code !== 'EEXIST') throw e
    }
  }
}

export function leer<T>(archivo: Archivo): T {
  const ruta = join(configuracion, archivo + '.yaml')
  const texto = existsSync(ruta) ? readFileSync(ruta, 'utf8') : plantillas[archivo]
  let doc
  try { doc = documento(texto) } catch (e) { throw new Error(`${ruta}: ${(e as Error).message}`) }
  if (archivo === 'preferencias') {
    const ver = doc.get('ver_ordenes'), por = doc.get('recetas_por')
    if (ver && ver !== 'a petición' && ver !== 'siempre') throw new Error(`${ruta}: ver_ordenes «${ver}» no vale; es «a petición» o «siempre»`)
    if (por && !['tema', 'módulo', 'modulo', 'servicio'].includes(String(por))) throw new Error(`${ruta}: recetas_por «${por}» no vale; es «tema», «módulo» o «servicio»`)
    if (por === 'modulo') doc.set('recetas_por', 'módulo')
  }
  if (archivo === 'perfil' && !String(doc.get('alumno') ?? '').trim()) {
    throw new Error(`${ruta}: falta «alumno», que es la base de los nombres`)
  }
  return doc.toJS({ maxAliasCount: 50 }) as T
}

export function cambiar(archivo: Archivo, cambios: Cambio[]) {
  const ruta = join(configuracion, archivo + '.yaml')
  if (existsSync(ruta) && !lstatSync(ruta).isFile()) throw new Error('La configuración no es un archivo normal')
  const anterior = existsSync(ruta) ? readFileSync(ruta, 'utf8') : plantillas[archivo]
  const datos = cambios.reduce(poner, anterior)
  documento(datos)
  if (datos === anterior) return
  mkdirSync(configuracion, { recursive: true, mode: 0o700 })
  guardarPrivado(ruta, datos)
}

export function guardarPrivado(ruta: string, datos: string | Uint8Array, permisos = 0o600) {
  const temporal = ruta + '.' + crypto.randomUUID()
  try {
    writeFileSync(temporal, datos, { flag: 'wx', mode: 0o600 })
    if (permisos !== 0o600) chmodSync(temporal, permisos)
    renameSync(temporal, ruta)
  } finally { rmSync(temporal, { force: true }) }
}
