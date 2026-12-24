// =============================================================================
// [FLOW] ENCARGO
// nubeiro encargo [abrir <nombre>|cerrar|ver|comprobar|limpiar|guion]
// Una sola orden comprueba, exporta o limpia entero un ejercicio que se resuelve con
// varias recetas y piezas.
// =============================================================================

import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { argumentos, partirEtiqueta } from './argumentos'
import { carpetaDe, leerEjecuciones } from './ejecucion'
import { filaDe, ordenComprobar } from './ejecuciones'
import { abrirEncargo, cerrarEncargo, encargoAbierto, leerEncargo, leerEncargos, nombreVale } from './encargo'
import { conTilde, razonFichero } from './hogar'
import { limpiar } from './limpiar'
import { hogarSinEncargo } from './opciones'
import { contar, escribirFilas, escribirJSON, lista } from './plano'
import { conFallos, falla, leerLinea } from './receta'

const cuantasEjecuciones = (n: number) => contar(n, 'ejecución', 'ejecuciones')
const decir = (marca: string, clave: string, valor: string) => escribirFilas([{ marca, clave, valor }])
// De la primera a la última.
const suyasDe = (nombre: string) => leerEjecuciones().filter(e => e.encargo === nombre).reverse()

export async function encargo([orden, ...args]: string[]) {
  switch (orden) {
    case undefined: return listar()
    case 'abrir': return abrir(args)
    case 'cerrar': return cerrar()
    case 'ver': return ver(args)
    case 'comprobar': return comprobarlo(args)
    case 'limpiar': return limpiarlo(args)
    case 'guion': return guion(args)
  }
  falla('ORDEN_DESCONOCIDA', 'nubeiro encargo [abrir <nombre>|cerrar|ver|comprobar|limpiar|guion]', `orden: encargo ${orden}`, 2)
}

function listar() {
  const todos = leerEncargos(), abierto = encargoAbierto()
  console.log('nubeiro · encargos')
  if (!todos.length) return console.log('  ninguno · abre uno con: nubeiro encargo abrir <nombre>')
  lista(todos.map(({ nombre, identidad }) => {
    const suyas = suyasDe(nombre), estado = [
      nombre === abierto && 'abierto', suyas.length && suyas.every(e => e.estado === 'limpiada') && 'limpiado', identidad && `identidad ${identidad}`,
    ]
    return [nombre, cuantasEjecuciones(suyas.length), estado.filter(Boolean).join(' · ')]
  }), todos.findIndex(e => e.nombre === abierto))
}

function abrir(args: string[]) {
  const o = argumentos(args, [], ['etiqueta', 'identidad']), nombre = o?.sueltos[0] ?? ''
  if (o?.sueltos.length !== 1) return falla('FALTA_ENCARGO', 'di cómo se llama: nubeiro encargo abrir <nombre> [--etiqueta clave=valor]', '', 2)
  if (!nombreVale(nombre)) falla('NOMBRE_NO_VALE', 'el nombre va en minúsculas, con cifras y guiones: a1, examen-redes', `encargo: ${nombre}`, 2)
  const escritas = o.varios.get('etiqueta') ?? [], mala = escritas.findLast(e => !partirEtiqueta(e)?.[0].trim())
  if (mala !== undefined) falla('OPCION_NO_VALE', 'se escribe clave=valor', `opción: --etiqueta ${mala}`, 2)
  const identidad = o.datos.get('identidad')
  // GUARD -> Con una identidad que no existe, dentro no se podría lanzar nada.
  if (identidad) {
    let nombres: string[] = []
    try { ({ nombres } = hogarSinEncargo()) } catch (e) { falla('HOGAR_ROTO', (e as Error).message) }
    if (!nombres.includes(identidad)) falla('IDENTIDAD_DESCONOCIDA', `no hay ninguna identidad «${identidad}»; están ${nombres.join(', ')}`, `identidad: ${identidad}`, 2)
  }
  try {
    const e = leerEncargo(nombre) ?? { nombre, creado: new Date().toISOString() }
    // Una etiqueta que ya tenía cambia de valor; las demás se quedan.
    const etiquetas = new Map([...(e.etiquetas ?? []).map(({ clave, valor }) => [clave, valor] as const), ...escritas.map(partirEtiqueta).map(p => [p![0].trim(), p![1]] as const)])
    e.etiquetas = [...etiquetas].map(([clave, valor]) => ({ clave, valor }))
    if (identidad) e.identidad = identidad
    abrirEncargo(e)
    const mas = [e.identidad && `identidad ${e.identidad}`, etiquetas.size && `etiquetas ${[...etiquetas].map(p => p.join('=')).join(', ')}`].filter(Boolean)
    decir('[ok]', 'encargo', [`${nombre} · abierto: lo que lances ahora queda dentro`, ...mas].join(' · '))
  } catch (e) { falla('ENCARGOS_ROTOS', (e as Error).message) }
}

function cerrar() {
  const nombre = encargoAbierto()
  if (!nombre) return decir('[--]', 'encargo', 'no hay ninguno abierto')
  try { cerrarEncargo() } catch (e) { falla('ENCARGOS_ROTOS', (e as Error).message) }
  decir('[ok]', 'encargo', `${nombre} · cerrado: sus ejecuciones siguen juntas`)
}

// El que se diga o, si no se dice, el abierto, con sus ejecuciones.
function elegir([dicho]: string[]) {
  const nombre = dicho ?? encargoAbierto()
  if (!nombre && dicho === undefined) falla('FALTA_ENCARGO', 'no hay ningún encargo abierto; di cuál o abre uno: nubeiro encargo abrir <nombre>')
  let hay = false
  try { hay = !!leerEncargo(nombre) } catch { /* roto: como si no estuviera */ }
  if (!hay) falla('NO_EXISTE', `no hay ningún encargo «${nombre}»; mira «nubeiro encargo»`, `encargo: ${nombre}`)
  return { nombre, suyas: suyasDe(nombre) }
}

function ver(args: string[]) {
  const { nombre, suyas } = elegir(args)
  console.log(`nubeiro · encargo ${nombre}` + (nombre === encargoAbierto() ? ' · abierto' : ''))
  if (!suyas.length) return console.log('  sin ejecuciones todavía')
  lista(suyas.map(filaDe))
}

// Hace una orden y da su código, para seguir con la siguiente.
async function codigoDe(hacer: () => Promise<void>) {
  process.exitCode = 0
  await conFallos(hacer)
  return Number(process.exitCode)
}

async function comprobarlo(args: string[]) {
  const opciones = args.filter(a => a.startsWith('-')), { suyas } = elegir(args.filter(a => !a.startsWith('-')))
  const comoJSON = opciones.some(o => /^--?json$/.test(o))
  let peor = 0
  for (const { numero, receta, titulo, estado } of suyas) {
    if (estado === 'limpiada') continue
    // Una orden libre no sale de ninguna receta: no hay qué comprobar.
    const libre = receta === 'orden-libre'
    if (comoJSON) console.log(escribirJSON({ tipo: 'ejecucion', numero, receta, titulo, comprobaciones: !libre }))
    else if (libre) decir('[--]', `ejecución ${numero}`, `${titulo} · no trae comprobaciones`)
    if (!libre) peor = Math.max(peor, await codigoDe(() => ordenComprobar([numero, ...opciones], '')))
  }
  process.exitCode = peor
}

// De la última a la primera: lo de después puede colgar de lo de antes.
async function limpiarlo(args: string[]) {
  const o = argumentos(args, ['ordenes'], ['confirmar'])
  if (!o) return falla('OPCION_NO_VALE', 'nubeiro encargo limpiar [nombre] [--confirmar <nombre>]', '', 2)
  const { nombre, suyas } = elegir(o.sueltos), pendientes = suyas.filter(e => e.estado !== 'limpiada').reverse()
  console.log(`nubeiro · limpiar encargo ${nombre} · ${cuantasEjecuciones(pendientes.length)}`)
  if (!pendientes.length) return console.log('nada que borrar: todo lo suyo está limpiado')
  for (const e of pendientes) console.log(`    ${e.numero}  ${e.titulo}`)
  const escrito = o.datos.get('confirmar') || leerLinea(`escribe ${nombre} para borrar todo lo que crearon: `) || ''
  if (escrito.trim() !== nombre) falla('SIN_CONFIRMAR', `no se ha escrito ${nombre}; no se borra nada`, `encargo: ${nombre}`)
  for (const { numero } of pendientes) {
    if (!await codigoDe(() => limpiar([numero, '--confirmar', numero, ...o.activas.has('ordenes') ? ['--ordenes'] : []], ''))) continue
    return console.log(`el encargo queda a medio limpiar · sigue con: nubeiro encargo limpiar ${nombre}`)
  }
  console.log(`[ok]   limpiado · encargo ${nombre}`)
}

// Las órdenes lanzadas por todas sus ejecuciones, en orden: lo que se hizo, repetible.
function guion(args: string[]) {
  const o = argumentos(args, [], ['o'])
  if (!o) return falla('OPCION_NO_VALE', 'nubeiro encargo guion [nombre] [-o fichero]', '', 2)
  const { nombre, suyas } = elegir(o.sueltos), salida = o.datos.get('o')
  const texto = `#!/usr/bin/env bash\n# nubeiro · encargo ${nombre} · ${cuantasEjecuciones(suyas.length)}\n# las órdenes lanzadas, en orden; se pueden copiar a la terminal.\n`
    + suyas.map(e => {
      const ruta = join(carpetaDe(e), 'ordenes.sh'), suyo = existsSync(ruta) ? readFileSync(ruta, 'utf8') : undefined, corte = suyo?.indexOf('\n\n') ?? -1
      // La cabecera de cada ordenes.sh, hasta su primera línea en blanco, ya va arriba.
      return `\n# --- ejecución ${e.numero} · ${e.titulo} · ${e.estado} ---\n` + (suyo === undefined ? '# sin órdenes apuntadas\n' : corte < 0 ? '' : suyo.slice(corte).replace(/^\n+/, ''))
    }).join('')
  if (!salida) return void process.stdout.write(texto)
  try { writeFileSync(salida, texto, { mode: 0o755 }) } catch (e) { falla('GUION_NO_SE_ESCRIBE', razonFichero(e, salida)) }
  console.log('guion: ' + conTilde(salida))
}
