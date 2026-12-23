// =============================================================================
// [FLOW] RECETAS EN MODO PLANO
// nubeiro receta <nombre> · receta hoja <nombre>: los valores que se piden, los
// de una hoja, lo que va a pasar y lo que haría en seco.
// =============================================================================

import { readFileSync, readSync, writeFileSync, writeSync } from 'node:fs'
import { argumentos } from './argumentos'
import { calculos, ejecutable, esCalculo, resumen, type Pieza, type Receta } from './catalogo'
import { prepararHogar } from './configuracion'
import { correr } from './correr'
import { cuentaCorta, si } from './contextos'
import { encargoAbierto } from './encargo'
import { leerSiNo } from './decodificar'
import type { Ejecucion } from './ejecucion'
import { ErrorOpcion } from './error-opcion'
import version from '../VERSION' with { type: 'text' }
import { escribirGuion } from './guion'
import { ErrorHoja, escribirHoja, ponerHoja } from './hoja'
import { conTilde, razonFichero } from './hogar'
import { nuevaEjecucion } from './motor'
import { hogar } from './opciones'
import { planear, type PasoPlan } from './plan'
import { contar, escribirJSON, fallo, lista } from './plano'
import { partir } from './dibujo'
import { buscarTrabajo, lineaDe, sinContexto, type Trabajo } from './trabajo'
import { Formulario } from './valores'

const marcas = ['si', 'ordenes', 'explica', 'en-seco', 'json', 'informe']
const conDato = ['variante', 'contexto', 'region', 'confirmar', 'hoja', 'hasta', 'valor']

export type Opciones = NonNullable<ReturnType<typeof leerOpciones>>
export function leerOpciones(args: string[], uso: string, mas: string[] = []) {
  let razon = ''
  const leidas = argumentos(args, marcas, [...conDato, ...mas], r => { razon = r })
  if (!leidas) throw new ErrorOpcion('OPCION_NO_VALE', uso || razon, '')
  const { sueltos, activas, datos, varios } = leidas, dato = (k: string) => datos.get(k) ?? ''
  return {
    sueltos, variante: dato('variante'), contexto: dato('contexto'), region: dato('region'), confirmar: dato('confirmar'), hoja: dato('hoja'),
    hasta: dato('hasta'), salida: dato('o'), valores: varios.get('valor') ?? [], deshace: varios.get('deshace') ?? [], si: activas.has('si'), ordenes: activas.has('ordenes'),
    explica: activas.has('explica'), enSeco: activas.has('en-seco'), json: activas.has('json'), informe: activas.has('informe'),
  }
}

export function buscarReceta(nombre: string) {
  return ejecutable(nombre) ?? falla('NO_EXISTE', `no hay ninguna receta «${nombre}»; mira «nubeiro recetas»`, `receta: ${nombre}`)
}

export function falla(codigo: string, razon: string, detalle = '', salida = 1): never { throw new ErrorOpcion(codigo, razon, detalle, salida) }

export function abrirHogar(temporal: string) {
  try { prepararHogar(); return hogar(temporal) }
  catch (e) { return falla('HOGAR_ROTO', (e as Error).message) }
}

// Lanza una orden de receta y pinta su fallo, si lo hay.
export async function conFallos(hacer: () => Promise<void>) {
  try { await hacer() }
  catch (e) {
    if (!(e instanceof ErrorOpcion)) throw e
    fallo(e.codigo, e.message, e.detalle, e.salida)
  }
}

// -----------------------------------------------------------------------------
// VALORES
// -----------------------------------------------------------------------------

export function abrirFormulario(receta: Receta | Pieza, h: ReturnType<typeof hogar>, detalle = '') {
  try { return new Formulario(receta, h.perfil) }
  catch (e) { return falla('RECETA_ROTA', (e as Error).message, detalle) }
}

export function ponerContexto(f: Formulario, cuenta: string, region: string) {
  try { f.ponerContexto(cuenta, region) } catch { /* lo que no se puede calcular se ve al validar */ }
}

export function elegirVariante(f: Formulario, variante: string) {
  if (!variante) return
  try { f.elegirVariante(variante) }
  catch (e) { falla('VARIANTE_NO_EXISTE', (e as Error).message, `variante: ${variante}`, 2) }
}

// La hoja y, después, los --valor clave=dato, que ganan.
export function ponerValores(f: Formulario, { hoja, valores }: Pick<Opciones, 'hoja' | 'valores'>) {
  if (hoja) {
    let texto = ''
    try { texto = readFileSync(hoja, 'utf8') }
    catch (e) { falla('HOJA_NO_SE_LEE', razonFichero(e, hoja), `hoja: ${hoja}`, 2) }
    try { ponerHoja(f, texto) }
    catch (e) { falla('HOJA_NO_VALE', (e as Error).message, `hoja: ${hoja}` + (e instanceof ErrorHoja && e.linea ? ` · línea: ${e.linea}` : ''), 2) }
  }
  for (const par of valores) {
    const i = par.indexOf('=')
    if (i < 0) falla('OPCION_NO_VALE', 'se escribe clave=dato', `opción: --valor ${par}`, 2)
    try { f.cambiar(par.slice(0, i).trim(), par.slice(i + 1)) }
    catch (e) { falla('VALOR_NO_VALE', (e as Error).message, `valor: ${par.slice(0, i)}`, 2) }
  }
}

// Pide uno a uno los valores que se ven y no son avanzados; enter lo deja.
function preguntar(f: Formulario) {
  for (const v of f.valores) {
    if (!f.visible(v.nombre) || v.avanzado) continue
    for (let intento = 0; intento < 5; intento++) {
      const r = leerLinea(`${v.titulo} [${v.texto}]: `)
      if (r === undefined) return console.log()
      if (!r.trim()) break
      try { f.cambiar(v.nombre, r); break }
      catch (e) { console.log(`[ERR] :: VALOR_NO_VALE :: valor: ${v.nombre} · reason: ${(e as Error).message}`) }
    }
  }
}

// Una línea de la entrada, o nada si se acabó. Byte a byte: lo que venga detrás
// es para la pregunta siguiente.
export function leerLinea(pregunta: string) {
  writeSync(1, pregunta)
  const bytes: number[] = [], uno = Buffer.alloc(1)
  while (true) {
    try { if (!readSync(0, uno)) { if (!bytes.length) return; break } }
    catch (e) {
      if ((e as NodeJS.ErrnoException).code !== 'EAGAIN') return
      Bun.sleepSync(20)
      continue
    }
    if (uno[0] === 10) break
    bytes.push(uno[0])
  }
  return Buffer.from(bytes).toString().replace(/\r+$/, '')
}

// -----------------------------------------------------------------------------
// ÓRDENES
// -----------------------------------------------------------------------------

export async function ordenHoja(args: string[], temporal: string) {
  const uso = 'di qué receta: nubeiro receta hoja <nombre> [--variante v] [-o fichero]'
  const o = leerOpciones(args, uso, ['o'])
  if (o.sueltos.length !== 1) falla('OPCION_NO_VALE', uso, '', 2)
  const h = abrirHogar(temporal), receta = buscarReceta(o.sueltos[0]), f = abrirFormulario(receta, h, `receta: ${o.sueltos[0]}`)
  // La cuenta y la región entran en algunos nombres; sin contexto, salen como
  // estén en la receta.
  const t = await buscarTrabajo(h.perfil, o).catch(() => undefined)
  ponerContexto(f, t?.s.cuenta ?? '', t ? t.c.region : h.perfil.region ?? '')
  elegirVariante(f, o.variante)
  ponerValores(f, o)
  const texto = escribirHoja(f)
  if (!o.salida) return void process.stdout.write(texto)
  try { writeFileSync(o.salida, texto, { mode: 0o600 }) }
  catch (e) { falla('HOJA_NO_SE_ESCRIBE', razonFichero(e, o.salida)) }
  console.log('hoja: ' + conTilde(o.salida))
}

export async function ordenGuion(args: string[], temporal: string) {
  const uso = 'di qué receta: nubeiro receta guion <nombre> [-o fichero]'
  const o = leerOpciones(args, uso, ['o'])
  if (!o.sueltos.length) falla('OPCION_NO_VALE', uso, '', 2)
  const h = abrirHogar(temporal), nombre = o.sueltos[0], receta = buscarReceta(nombre)
  const t = await buscarTrabajo(h.perfil, o).catch(() => undefined), f = abrirFormulario(receta, h)
  elegirVariante(f, o.variante)
  ponerValores(f, o)
  let guion = ''
  try {
    guion = escribirGuion(f, {
      perfil: t?.c.perfil ?? 'default', region: t ? t.c.region : h.perfil.region ?? '', version: version.trim(), fecha: hoy(),
    })
  } catch (e) { falla('GUION_NO_SALE', (e as Error).message, `receta: ${nombre}`) }
  if (!o.salida) return void process.stdout.write(guion)
  try { writeFileSync(o.salida, guion, { mode: 0o755 }) }
  catch (e) { falla('GUION_NO_SE_ESCRIBE', razonFichero(e, o.salida)) }
  console.log('guion: ' + conTilde(o.salida))
}

// La fecha de aquí, no la de Greenwich.
export function hoy() {
  const d = new Date()
  return [d.getFullYear(), d.getMonth() + 1, d.getDate()].map(n => String(n).padStart(2, '0')).join('-')
}

// La calculadora: sin nombre lista los cálculos; con nombre pide las cantidades y
// calcula, con las opciones de una receta. El nombre se escribe sin su «coste-».
export async function ordenCoste(args: string[], temporal: string) {
  const [nombre] = args
  if (!nombre) {
    console.log('nubeiro · calculadora')
    if (!calculos.length) return console.log('  ninguno')
    return lista(calculos.map(r => {
      const { servicios, variantes, fuente } = resumen(r)
      return [nombreCorto(r.receta), r.titulo, servicios.join(' · '), contar(variantes.length, 'variante'), `[${fuente}]`]
    }))
  }
  if (nombre.startsWith('-')) falla('FALTA_CALCULO', 'di qué cálculo: nubeiro coste <nombre> [opciones]; mira «nubeiro coste»', '', 2)
  const r = calculos.find(r => r.receta === nombre) ?? calculos.find(r => r.receta === `coste-${nombre}`)
  if (!r) return falla('NO_EXISTE', `no hay ningún cálculo «${nombre}»; mira «nubeiro coste»`, `cálculo: ${nombre}`)
  await ordenReceta([r.receta, ...args.slice(1)], temporal)
}

// «nubeiro receta coste-s3», la forma de antes, sigue valiendo y dice la nueva.
export function avisarDeCoste(nombre: string) {
  if (calculos.some(r => r.receta === nombre)) console.error(`aviso: «nubeiro receta ${nombre}» ahora es «nubeiro coste ${nombreCorto(nombre)}»; esta forma se quitará`)
}
const nombreCorto = (nombre: string) => nombre.replace(/^coste-/, '')

export async function ordenReceta(args: string[], temporal: string) {
  const o = leerOpciones(args, '')
  await lanzarReceta(o.sueltos[0], o, temporal)
}

// Pregunta, enseña lo que va a pasar, confirma y ejecuta. «suelta» es una que no
// está en el catálogo.
export async function lanzarReceta(nombre: string, o: Opciones, temporal: string, suelta?: Pieza) {
  const h = abrirHogar(temporal), receta = suelta ?? buscarReceta(nombre), solo = esCalculo(receta)
  o.ordenes ||= h.prefs.ver_ordenes === 'siempre'
  // Un cálculo no toca la nube: vale sin conectar y hasta sin ningún perfil.
  const t = await buscarTrabajo(h.perfil, { ...o, exigirSesion: !o.enSeco && !solo }).catch(e => {
    if (solo) return sinContexto(h.perfil.region)
    throw e
  })
  const { nombre: contexto, region, perfil, esEmulador } = t.c
  const f = abrirFormulario(receta, h, `receta: ${nombre}`)
  ponerContexto(f, t.s.cuenta, region)
  elegirVariante(f, o.variante)
  ponerValores(f, o)
  if (!o.si && !o.enSeco && !o.json) preguntar(f)
  if (!revisar(f, o)) return
  let plan: PasoPlan[]
  try { plan = await planear(f, { perfil, region, esEmulador, cuenta: t.s.cuenta }) }
  catch (e) { return falla('RECETA_ROTA', (e as Error).message) }
  if (o.enSeco && o.json) {
    for (const p of plan) console.log(escribirJSON(lineaPlan(p)))
    return console.log(escribirJSON({ tipo: 'fin', estado: 'en seco', receta: nombre, contexto, region, pasos: plan.length }))
  }
  if (o.enSeco) {
    console.log(`nubeiro · ${lineaDe(contexto, region, t.s)} · ${nombre}\nen seco · no se lanza nada`)
    return pintarPlan(plan, true, o.explica)
  }
  const falta = todaviaNo(f)
  if (falta) falla('TODAVIA_NO', falta, `receta: ${nombre}`)
  if (!solo && !confirmar(t, plan, o)) {
    console.log('no se crea nada')
    process.exitCode = 1
    return
  }
  let ej: Ejecucion
  try { ej = nuevaEjecucion(f, t, h.nombre) }
  catch (e) { return falla('EJECUCION_ROTA', (e as Error).message) }
  await correr(ej, f, t, o)
}

// Por qué esta versión no puede ejecutar todavía una receta, si no puede.
export function todaviaNo({ receta }: Formulario) {
  if (esCalculo(receta)) return ''
  const encargo = encargoAbierto()
  // GUARD -> Lo creado iría sin las etiquetas ni la identidad del encargo.
  return encargo ? `el encargo «${encargo}» está abierto y esta versión en TypeScript aún no trabaja con encargos; ciérralo o usa la versión en Go` : ''
}

// Revisa los valores y dice todos los que faltan o no valen.
function revisar(f: Formulario, { enSeco, hasta }: Opciones) {
  const errores = f.validar()
  if (errores.length) {
    for (const razon of errores) fallo('VALOR_NO_VALE', razon)
    return false
  }
  // GUARD -> Un recurso que no se ha dicho no se lanza con el hueco: sería la
  // nube quien contestara «Invalid id: ""». En seco sí se enseña.
  const faltan = enSeco ? [] : f.valores.filter(v => v.def.tipo === 'recurso' && f.visible(v.nombre) && !v.texto)
  for (const { nombre, def: { titulo = '', de } } of faltan) {
    fallo('FALTA_VALOR', `falta «${titulo}»: no se ha dicho y el encargo abierto no lo trae; dilo con --valor ${nombre}=<id>`
      + (typeof de === 'string' && de ? ` (nubeiro ver ${de})` : ''), `valor: ${nombre}`)
  }
  if (faltan.length) return false
  mirarHasta(f, hasta)
  return true
}

// El paso de --hasta tiene que ser de la receta.
export function mirarHasta(f: Formulario, hasta: string) {
  const ids = f.receta.pasos.map(p => p.id ?? '')
  if (hasta && !ids.includes(hasta)) falla('PASO_NO_EXISTE', `la receta no tiene ningún paso «${hasta}»; tiene: ${ids.join(', ')}`, `paso: ${hasta}`, 2)
}

function confirmar({ c, s }: Trabajo, plan: PasoPlan[], o: Opciones) {
  if (!o.si) {
    console.log(`va a crear en ${c.nombre} · cuenta ${cuentaCorta(s.cuenta)} · ${contar(plan.length, 'paso', 'pasos')}`)
    pintarPlan(plan, o.ordenes, o.explica)
    if (!leerSiNo(leerLinea('¿crear? [s/N]: ') ?? '')) return false
  }
  // --si no se salta el nombre de una cuenta real; --confirmar <contexto> sí.
  return !si(c.real) || o.confirmar === c.nombre
    || leerLinea(`${c.nombre} es una cuenta real · escribe ${c.nombre} para crear: `)?.trim() === c.nombre
}

function lineaPlan(p: PasoPlan) {
  const explica = p.explica.trim().split(/\s+/).join(' ')
  return {
    tipo: 'plan', numero: p.numero, paso: p.id, titulo: p.titulo, hace: p.hace, ...explica && { explica },
    ...p.manual ? { manual: p.manual, ...p.sugiere && { sugiere: p.sugiere } } : p.hace ? { ordenes: p.ordenes.length ? p.ordenes : null } : {},
  }
}

function pintarPlan(plan: PasoPlan[], conOrdenes: boolean, conExplica: boolean) {
  const sangria = ' '.repeat(7)
  for (const p of plan) {
    const lineas = [`${String(p.numero).padStart(5)}  ${p.titulo}${p.hace ? '' : ' · no se hace'}`]
    if (conExplica && p.explica) lineas.push(...partir(p.explica.trim().toLowerCase(), 70).map(l => sangria + l))
    if (p.manual && p.hace) lineas.push(`${sangria}a mano: ${p.manual}`, ...p.sugiere ? [`${sangria}$ ${p.sugiere}`] : [])
    if (conOrdenes && p.hace) lineas.push(...p.ordenes.map(o => `${sangria}$ ${o}`))
    console.log(lineas.join('\n'))
  }
}
