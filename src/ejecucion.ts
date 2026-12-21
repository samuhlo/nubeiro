import { randomUUID } from 'node:crypto'
import { closeSync, openSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { applyEdits, modify, parseTree, type Node, type ParseError } from 'jsonc-parser'

function campo(objeto: Node, clave: string) {
  const campos = objeto.children?.filter(p => p.children?.[0].value === clave) ?? []
  if (objeto.type !== 'object' || campos.length > 1) throw new Error('Estado de ejecución ambiguo')
  return campos[0]?.children?.[1]
}

function pasoManual(datos: string, id: string) {
  const errores: ParseError[] = []
  const ejecucion = parseTree(datos, errores, { disallowComments: true })
  if (!ejecucion || errores.length) throw new Error('Estado de ejecución inválido')
  const pasos = campo(ejecucion, 'pasos')
  if (campo(ejecucion, 'estado')?.value !== 'a medias' || pasos?.type !== 'array') {
    throw new Error('La ejecución no está a medias')
  }
  const lista = pasos.children ?? []
  const candidatos = lista.filter(p => campo(p, 'id')?.value === id)
  const paso = candidatos[0]
  if (candidatos.length !== 1 || campo(paso, 'estado')?.value !== 'a mano' || campo(paso, 'fin')) {
    throw new Error('No hay un único paso a mano pendiente con ese id')
  }
  return lista.indexOf(paso)
}

export function completarPasoManual(directorio: string, id: string, fin: Date) {
  const archivo = join(directorio, 'ejecucion.json')
  const datos = readFileSync(archivo, 'utf8')
  const indice = pasoManual(datos, id)
  const hecho = applyEdits(datos, modify(datos, ['pasos', indice, 'estado'], 'hecho', {}))
  const avance = applyEdits(hecho, modify(hecho, ['pasos', indice, 'fin'], fin.toISOString(), {}))
  const temporal = join(directorio, `.ejecucion-${randomUUID()}`)
  const fd = openSync(temporal, 'wx', 0o600)
  try {
    try {
      writeFileSync(fd, avance)
    } finally {
      closeSync(fd)
    }
    renameSync(temporal, archivo)
  } catch (error) {
    rmSync(temporal, { force: true })
    throw error
  }
}
