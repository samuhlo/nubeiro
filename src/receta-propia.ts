// =============================================================================
// [FLOW] TUS RECETAS EN MODO PLANO
// nubeiro receta nueva <nombre> [--desde <descripción o fichero>] · editar <nombre>
// · fijar <nombre> · quitar <nombre>
// =============================================================================

import { statSync } from 'node:fs'
import { recargar } from './catalogo'
import { comprobarCatalogo } from './comprobar-catalogo'
import { abrirEditor } from './editor'
import { leerEnunciado } from './enunciado'
import { ErrorOpcion } from './error-opcion'
import { conTilde } from './hogar'
import type { Eleccion } from './motores'
import { escribirFilas, type Fila } from './plano'
import { crearReceta, cuenta, esUnBorrador, fijarReceta, prepararEdicion, quitarReceta } from './propias'
import { crearConIA } from './receta-ia'
import { abrirHogar, falla } from './receta'

export async function nueva([nombre, opcion, ...que]: string[], temporal: string, eleccion: Eleccion) {
  const uso = 'nubeiro receta nueva <nombre> [--desde <descripción o fichero>]'
  if (!nombre) falla('FALTA_RECETA', `di cómo se llama: ${uso}`, '', 2)
  if (opcion === undefined) {
    const ruta = crearReceta(nombre)
    // Queda escrita aunque el editor falle.
    try { return await editarYComprobar(nombre, ruta, temporal) } finally { console.log(esUnBorrador(nombre)) }
  }
  if (opcion !== '--desde' || !que.length) falla('OPCION_NO_VALE', uso, '', 2)
  const { ruta, corregida, avisos, faltas } = await crearConIA(nombre, await loQuePide(que), () => abrirHogar(temporal).prefs, eleccion)
  const errores = avisos.filter(a => !a.leve), filas: Fila[] = [{ marca: '[ok]', clave: 'receta', valor: conTilde(ruta) + (corregida ? ' · corregida una vez' : '') }]
  if (!errores.length) filas.push({ marca: '[ok]', clave: 'revisión', valor: `sin errores · ${cuenta(avisos.length, 'aviso', 'avisos')}` })
  if (!errores.length && faltas.length) filas.push({ marca: '[--]', clave: 'le falta', valor: `${faltas.join(', ')} · complétala con «nubeiro receta editar ${nombre}»` })
  console.log(`nubeiro · receta nueva · ${nombre}`)
  escribirFilas([...filas, ...errores.map(a => ({ clave: '', suelta: `[ERR] :: ARCHIVO_MAL :: línea: ${a.linea} · reason: ${a.razon}` }))])
  if (errores.length) {
    console.log(`queda con errores: arréglala con «nubeiro receta editar ${nombre}» o quítala con «nubeiro receta quitar ${nombre}»`)
    process.exitCode = 1
  } else console.log(`mírala y, si te convence, en seco: nubeiro receta ${nombre} --en-seco\n${esUnBorrador(nombre)}`)
}

// Un solo argumento que es un fichero, o «-»: la descripción está dentro.
async function loQuePide(que: string[]) {
  const [uno] = que, esFichero = () => { try { return !statSync(uno).isDirectory() } catch { return false } }
  return que.length === 1 && (uno === '-' || esFichero()) ? leerEnunciado(uno) : que.join(' ')
}

export async function editar([nombre]: string[], temporal: string) {
  if (!nombre) falla('FALTA_RECETA', 'di qué receta: nubeiro receta editar <nombre>', '', 2)
  const { ruta, copia } = prepararEdicion(nombre)
  if (copia) console.log(`copia propia de «${nombre}» en ${copia}; gana a la de serie`)
  await editarYComprobar(nombre, ruta, temporal)
}

async function editarYComprobar(nombre: string, ruta: string, temporal: string) {
  try { await abrirEditor(ruta) }
  catch (e) { throw e instanceof ErrorOpcion ? e : new ErrorOpcion('EDITOR_FALLA', (e as Error).message, '', 1) }
  recargar()
  comprobarCatalogo(nombre, temporal)
}

export function quitar(args: string[]) {
  const { ruta, nota } = quitarReceta(suNombre('quitar', args))
  decir('quitar', args[0], 'quitada', [ruta, nota].filter(Boolean).join(' · '))
}

export function fijar(args: string[]) { decir('fijar', args[0], 'fijada', `${fijarReceta(suNombre('fijar', args))} · ya está con las demás`) }

function suNombre(que: string, args: string[]) {
  return args.length === 1 && !args[0].startsWith('-') ? args[0] : falla('FALTA_RECETA', `di cuál: nubeiro receta ${que} <nombre>`, '', 2)
}

function decir(que: string, nombre: string, clave: string, valor: string) {
  console.log(`nubeiro · receta ${que} · ${nombre}`)
  escribirFilas([{ marca: '[ok]', clave, valor }])
}
