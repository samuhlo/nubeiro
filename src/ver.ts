// =============================================================================
// [FLOW] VER, ETIQUETAR Y BORRAR EN MODO PLANO
// nubeiro ver [tipo] [id] · etiquetar <tipo> <id> clave=valor · borrar <tipo> <id>
// =============================================================================

import { argumentos } from './argumentos'
import { buscarRecurso, recursos } from './catalogo'
import { Explorador, leerEtiqueta, llamarse, type Detalle } from './explorar'
import { escribirFilas, escribirJSON, lista, type Fila } from './plano'
import { abrirHogar, falla, leerLinea } from './receta'
import { buscarTrabajo, lineaDe } from './trabajo'

const json = (dato: unknown) => console.log(escribirJSON(dato))
type Hogar = ReturnType<typeof abrirHogar>

async function abrirExplorador(h: Hogar, donde: { contexto?: string; region?: string }) {
  const t = await buscarTrabajo(h.perfil, { ...donde, exigirSesion: true })
  return { x: new Explorador(t), linea: `nubeiro · ${lineaDe(t.c.nombre, t.c.region, t.s)} · ver` }
}

// Vale el nombre del archivo, el título o el plural de un tipo.
function tipoDe(que: string) {
  const r = recursos.find(r => r.recurso === que) ?? recursos.find(r => r.titulo === que || r.plural === que)
  return r?.recurso ?? falla('NO_EXISTE', `no hay ningún tipo de recurso «${que}»; mira «nubeiro ver»`, `tipo: ${que}`)
}

export async function ver(args: string[], temporal: string) {
  let razon = ''
  const o = argumentos(args, ['mias', 'ordenes', 'json'], ['region', 'contexto'], r => { razon = r })
  if (!o) return falla('OPCION_NO_VALE', razon, '', 2)
  const h = abrirHogar(temporal), ordenes = o.activas.has('ordenes') || h.prefs.ver_ordenes === 'siempre'
  const { x, linea } = await abrirExplorador(h, { region: o.datos.get('region'), contexto: o.datos.get('contexto') }), [que, id] = o.sueltos
  if (que === undefined) return verTipos(x, linea, o.enJSON)
  const tipo = tipoDe(que)
  if (id === undefined) return verLista(x, linea, tipo, { ...o, ordenes, mias: o.activas.has('mias') })
  exigirId('ver', tipo, id)
  let d: Detalle
  try { d = await x.ver(tipo, id) } catch (e) { return falla('NO_SE_PUEDE_MIRAR', (e as Error).message, `tipo: ${tipo} · id: ${id}`) }
  if (o.enJSON) return json(enJSON(d))
  verUno(d, `${linea} · ${tipo} · ${llamarse(d)}`, ordenes)
}

async function verTipos(x: Explorador, linea: string, enJSON: boolean) {
  const tipos = await x.tipos()
  if (enJSON) {
    return tipos.forEach(({ nombre, titulo, plural, grupo, servicio, cuenta, error }) => json({ tipo: 'tipo_recurso', nombre, titulo, plural, grupo, servicio, cuenta, error }))
  }
  console.log(linea)
  let grupo = ''
  lista(tipos.flatMap(t => {
    const fila = ['  ' + t.plural, ...t.error !== undefined ? ['·', 'no se puede mirar: ' + t.error] : [String(t.cuenta), t.resumen], `[${t.servicio}]`]
    if (t.grupo === grupo) return [fila]
    return [[grupo = t.grupo], fila]
  }))
  console.log('mías = creadas en una ejecución de nubeiro')
}

async function verLista(x: Explorador, linea: string, tipo: string, { enJSON, ordenes, mias }: { enJSON: boolean; ordenes: boolean; mias: boolean }) {
  const l = await x.lista(tipo), elementos = l.elementos.filter(e => !mias || e.mia)
  const noSePuede = () => { if (l.error !== undefined) falla('NO_SE_PUEDE_MIRAR', l.error, `tipo: ${tipo}`) }
  if (enJSON) {
    noSePuede()
    return elementos.forEach(({ id, nombre, columnas, mia }) => json({
      tipo: 'recurso', recurso: tipo, id, nombre, columnas: Object.fromEntries(l.columnas.map((c, i) => [c, columnas[i]])), ...mia && { ejecucion: mia },
    }))
  }
  console.log(`${linea} · ${tipo}`)
  if (ordenes) console.log('       $ ' + l.orden)
  noSePuede()
  if (!elementos.length) return console.log('  ninguno')
  lista(elementos.map(({ id, nombre, columnas, mia }) => [id, nombre, ...columnas, mia && 'mía · ejecución ' + mia]))
}

function verUno(d: Detalle, linea: string, ordenes: boolean) {
  const origen = buscarRecurso(d.tipo)?.servicio, bien = (clave: string, valor: string, de = origen): Fila => ({ marca: '[ok]', clave, valor, origen: de })
  console.log(linea)
  escribirFilas([
    { ...bien('id', d.id), ordenes: ordenes ? d.ordenes : [] }, ...d.mia ? [bien('creado por', 'ejecución ' + d.mia, 'nubeiro')] : [],
    ...d.campos.filter(c => c.valor).map(c => bien(c.titulo, c.valor + (c.recurso ? '  →' : ''))),
  ])
  for (const { titulo, elementos } of d.listas) if (elementos.length) console.log([titulo, ...elementos.map(e => '  ' + e)].join('\n'))
  for (const { titulo, elementos } of d.relacionados) {
    if (!elementos.length) continue
    console.log(titulo)
    lista(elementos.map(e => [e.id, e.nombre]))
  }
  if (d.enlace) console.log('consola: ' + d.enlace)
}

// Un recurso entero: lo que está vacío no sale.
function enJSON({ tipo, id, nombre, mia, enlace, ...d }: Detalle) {
  const listas = d.listas.filter(l => l.elementos.length), relacionados = d.relacionados.filter(r => r.elementos.length)
  return {
    tipo: 'recurso', recurso: tipo, id, nombre, campos: d.campos.filter(c => c.valor).map(({ titulo, valor, recurso }) => ({ titulo, valor, ...recurso && { recurso } })),
    ...mia && { ejecucion: mia }, ...listas.length && { listas },
    ...relacionados.length && { relacionados: relacionados.map(r => ({ ...r, elementos: r.elementos.map(({ id, nombre }) => ({ id, nombre })) })) },
    ...enlace && { consola: enlace },
  }
}

// GUARD -> Sin id, la orden de ver uno los trae todos y se actuaría sobre el primero.
function exigirId(orden: string, tipo: string, id: string, mas = '') {
  if (!id.trim()) falla('FALTA_RECURSO', `falta el id: nubeiro ${orden} ${tipo} <id>${mas} (nubeiro ver ${tipo})`, `tipo: ${tipo}`, 2)
}

export async function etiquetar(args: string[], temporal: string) {
  const o = argumentos(args, [], ['region'])
  // MOTIVO -> «-clave» se lee como una opción que no existe: se mira tal cual.
  const sueltos = o?.sueltos.length === 3 ? o.sueltos : args.length === 3 && args[2].startsWith('-') ? args
    : falla('OPCION_NO_VALE', 'nubeiro etiquetar <tipo> <id> clave=valor  (o -clave para quitarla)', '', 2)
  const { x } = await abrirExplorador(abrirHogar(temporal), { region: o?.datos.get('region') }), tipo = tipoDe(sueltos[0]), [, id, escrita] = sueltos
  exigirId('etiquetar', tipo, id, ' clave=valor')
  const e = leerEtiqueta(escrita) ?? falla('OPCION_NO_VALE', 'la etiqueta se escribe clave=valor', '', 2)
  try { await x.etiquetar(tipo, id, e.clave, e.valor) } catch (error) { falla('ETIQUETA_FALLA', (error as Error).message) }
  console.log(`[ok]   etiqueta   ${e.valor === undefined ? `quitada «${e.clave}»` : `${e.clave}=${e.valor}`} · ${id}`)
}

export async function borrar(args: string[], temporal: string) {
  const o = argumentos(args, [], ['region', 'confirmar'])
  if (o?.sueltos.length !== 2) return falla('OPCION_NO_VALE', 'nubeiro borrar <tipo> <id> [--confirmar <nombre>]', '', 2)
  const { x } = await abrirExplorador(abrirHogar(temporal), { region: o.datos.get('region') }), tipo = tipoDe(o.sueltos[0]), id = o.sueltos[1]
  exigirId('borrar', tipo, id)
  const d = await x.ver(tipo, id).catch(e => falla('NO_SE_PUEDE_MIRAR', (e as Error).message, `tipo: ${tipo} · id: ${id}`)), nombre = llamarse(d)
  const usan = await x.quienLoUsa(tipo, id)
  if (usan.length) console.log('lo usan: ' + usan.join(' · '))
  const escrito = o.datos.get('confirmar') || leerLinea(`escribe ${nombre} para borrar: `) || ''
  if (escrito.trim() !== nombre) falla('SIN_CONFIRMAR', `no se ha escrito «${nombre}»; no se borra nada`, `recurso: ${nombre}`)
  try { await x.borrar(tipo, id) } catch (e) { falla('BORRAR_FALLA', (e as Error).message, `recurso: ${nombre}`) }
  console.log(`[ok]   borrado   ${buscarRecurso(tipo)?.titulo ?? tipo} ${nombre}`)
}
