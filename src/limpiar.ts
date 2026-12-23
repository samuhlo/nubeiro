// =============================================================================
// [FLOW] LIMPIAR
// nubeiro limpiar <n>: enseña lo que se borra y lo borra tras escribir el número
// de la ejecución. No necesita la receta: cada orden de borrado quedó apuntada al
// crear.
// =============================================================================

import { argumentos } from './argumentos'
import { nombreProveedor } from './catalogo'
import { Impresora } from './correr'
import { reconectar } from './conectar'
import { deshacer, ficherosPorBorrar, porDeshacer } from './deshacer'
import { conTilde } from './hogar'
import { abrirHogar, falla, leerLinea } from './receta'
import { abrirEjecucion } from './seguir'
import { buscarTrabajo, lineaDe, mismaCuenta, OtraCuenta } from './trabajo'

export async function limpiar(args: string[], temporal: string) {
  const uso = 'di qué ejecución: nubeiro limpiar <n>', o = argumentos(args, ['ordenes'], ['confirmar'])
  if (!o?.sueltos.length) return falla('OPCION_NO_VALE', uso, '', 2)
  const h = abrirHogar(temporal), ej = abrirEjecucion(o.sueltos[0]), { numero, titulo } = ej, detalle = `ejecución: ${numero}`
  if (ej.estado === 'limpiada') return console.log(`[ok]   la ejecución ${numero} ya está limpiada`)
  if (ej.proveedor !== nombreProveedor) falla('SIN_PROVEEDOR', `no hay proveedor «${ej.proveedor}»`)
  const t = await buscarTrabajo(h.perfil, { contexto: ej.contexto, region: ej.region, exigirSesion: true }), { c, s } = t
  // Se borra con el perfil de entonces: si el contexto usa otro, lo mira deshacer.
  try { if (!ej.perfil || ej.perfil === c.perfil) mismaCuenta(ej, s.cuenta) } catch (e) { falla('OTRA_CUENTA', (e as Error).message, detalle) }
  console.log(`nubeiro · ${lineaDe(c.nombre, c.region, s)} · limpiar ejecución ${numero} · ${titulo}`)
  const pendientes = porDeshacer(ej), ficheros = ficherosPorBorrar(ej), ancho = Math.max(0, ...pendientes.map(d => [...d.titulo].length))
  if (!pendientes.length) console.log('nada que borrar: esta ejecución no creó nada')
  else {
    console.log('se borra, en este orden')
    pendientes.forEach((d, i) => console.log(`${String(i + 1).padStart(5)}  ${d.titulo}${' '.repeat(ancho - [...d.titulo].length + 3)}${d.ordenes.join(' · ')}`))
    if (ficheros.length) console.log('y sus ficheros: ' + ficheros.map(conTilde).join(' · '))
    console.log('no se toca: nada que esta ejecución no haya creado')
  }
  const escrito = o.datos.get('confirmar') || leerLinea(`escribe ${numero} para borrar: `) || ''
  if (escrito.trim() !== numero) falla('SIN_CONFIRMAR', `no se ha escrito ${numero}; no se borra nada`, detalle)
  const im = new Impresora([], { ordenes: o.activas.has('ordenes'), explica: false, json: false }, ancho)
  try { await deshacer(ej, t, { avisar: e => im.evento(e), reconectar: claro => reconectar(c.nombre, claro, ej.cuenta) }) }
  catch (e) {
    if (e instanceof OtraCuenta) falla('OTRA_CUENTA', e.message, detalle)
    console.log(`[ERR] :: LIMPIAR_FALLA :: ${detalle} · reason: ${(e as Error).message}`)
    console.log(`lo borrado queda apuntado · sigue con: nubeiro limpiar ${numero}`)
    process.exitCode = 1
    return
  }
  console.log(`[ok]   limpiada · ejecución ${numero}`)
}
