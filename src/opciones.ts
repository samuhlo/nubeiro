import { join } from 'node:path'
import { llano } from './buscar'
import { cambiar, leer, NoSeCambia, prepararHogar, type Cambio } from './configuracion'
import { leerSiNo } from './decodificar'
import { encargoAbierto, leerEncargo } from './encargo'
import { configuracion } from './hogar'
import { argumentos, partirEtiqueta } from './argumentos'
import { ErrorOpcion } from './error-opcion'
import { fallo, json } from './plano'
import { esNumero } from './valores'

interface Identidad {
  alumno: string
  nombre_completo?: string
  etiquetas?: Record<string, string>
}
interface Perfil extends Identidad {
  identidad?: string
  identidades?: Record<string, Partial<Identidad>>
  region: string
  patrones?: Record<string, string>
  defecto?: Record<string, unknown>
}
export interface Preferencias {
  recetas_por: string
  ver_ordenes: string
  mirar_versiones?: boolean
  agente?: string
  ia?: Record<string, string>
}

// El perfil y las preferencias con lo que manda ahora: la identidad pedida para esta
// orden, la del encargo abierto o la que está en uso, y las etiquetas del encargo.
export function hogar(temporal = '') {
  const h = hogarSinEncargo(temporal), nombre = encargoAbierto(), encargo = nombre ? leerEncargo(nombre) : undefined
  const suyas = Object.fromEntries((encargo?.etiquetas ?? []).map(e => [e.clave, e.valor]))
  const con = (id: string) => { const p = h.perfilDe(id); return { ...p, etiquetas: { ...p.etiquetas, ...suyas } } }
  const suya = !temporal && encargo?.identidad || ''
  if (!suya) return { ...h, perfilDe: con, perfil: con(h.nombre) }
  try { return { ...h, nombre: suya, origen: 'encargo', perfilDe: con, perfil: con(suya) } }
  catch (e) { throw new Error(`el encargo abierto «${nombre}» usa una identidad que ya no está: ${(e as Error).message}; guárdala o cierra el encargo (nubeiro encargo cerrar)`) }
}

// Lo escrito en los archivos, sin nada del encargo: es lo que se enseña y se cambia al
// editar opciones e identidades.
export function hogarSinEncargo(temporal = '') {
  const base = leer<Perfil>('perfil')
  const prefs = leer<Preferencias>('preferencias')
  const nombres = [base.alumno, ...Object.keys(base.identidades ?? {}).filter(n => n !== base.alumno).sort()]
  const nombre = temporal || base.identidad || base.alumno
  function perfilDe(id: string) {
    if (!nombres.includes(id)) throw new Error(`no hay ninguna identidad «${id}»; están ${nombres.join(', ')}`)
    const cambios = base.identidades?.[id]
    return {
      ...base, alumno: cambios?.alumno || base.alumno, nombre_completo: cambios?.nombre_completo || base.nombre_completo,
      etiquetas: { ...base.etiquetas, ...cambios?.etiquetas },
    }
  }
  let perfil
  try { perfil = perfilDe(nombre) }
  catch (e) { throw new Error(`${join(configuracion, 'perfil.yaml')}: ${(e as Error).message}`) }
  return { base, prefs, nombres, nombre, temporal, origen: temporal ? 'orden' : 'perfil', perfilDe, perfil }
}

const valores: Record<string, string[]> = {
  ver_ordenes: ['a petición', 'siempre'], recetas_por: ['tema', 'módulo', 'servicio'], mirar_versiones: ['sí', 'no'],
}

export interface Opcion { clave: string; dato: string; origen: string; apartado: string; vale?: string[] }
export function opciones(h = hogar()) {
  const { base, perfil, nombre, nombres, prefs } = h
  const activa = base.identidades?.[nombre]
  const lista: Opcion[] = []
  function agregar(clave: string, dato: unknown, apartado: string, origen = 'perfil', vale?: string[]) {
    lista.push({ clave, dato: String(dato ?? ''), origen, apartado, vale })
  }
  agregar('identidad', nombre, 'identidad', h.origen, nombres)
  for (const k of ['alumno', 'nombre_completo'] as const) agregar(k, perfil[k], 'identidad', activa?.[k] ? `identidad ${nombre}` : 'perfil')
  for (const k of Object.keys(perfil.etiquetas)) agregar('etiquetas.' + k, perfil.etiquetas[k], 'etiquetas', Object.hasOwn(activa?.etiquetas ?? {}, k) ? `identidad ${nombre}` : 'perfil')
  for (const k of Object.keys(perfil.patrones ?? {}).sort()) agregar('patrones.' + k, perfil.patrones![k], 'nombres')
  agregar('region', perfil.region, 'por defecto', Object.hasOwn(base.datos, 'region') ? 'perfil' : 'serie')
  function hojas(grupo: Record<string, unknown>, prefijo: string) {
    for (const k of Object.keys(grupo).sort()) {
      const valor = grupo[k]
      if (Array.isArray(valor)) continue
      if (valor && typeof valor === 'object') hojas(valor as Record<string, unknown>, prefijo + k + '.')
      else agregar(prefijo + k, valor, 'por defecto')
    }
  }
  hojas(perfil.defecto ?? {}, 'defecto.')
  const origen = (datos: unknown, k: string) => datos && typeof datos === 'object' && Object.hasOwn(datos, k) ? 'preferencias' : 'serie'
  for (const k of ['ver_ordenes', 'recetas_por', 'mirar_versiones'] as const) {
    agregar(k, k === 'mirar_versiones' ? prefs[k] === false ? 'no' : 'sí' : prefs[k], 'comportamiento', origen(prefs.datos, k), valores[k])
  }
  for (const k of ['motor', 'modelo', 'esfuerzo']) agregar('ia.' + k, prefs.ia?.[k], 'ia', origen(prefs.datos.ia, k))
  agregar('agente', prefs.agente, 'ia', origen(prefs.datos, 'agente'))
  return lista
}

const apartados = ['identidad', 'etiquetas', 'nombres', 'por defecto', 'comportamiento', 'ia']
const rellenar = (texto: string, ancho: number) => texto + ' '.repeat(Math.max(0, ancho - Bun.stringWidth(texto)))

export const mostrarOpcion = (o: Opcion, enJSON: boolean) => mostrar([o], enJSON, false)

function mostrar(lista: Opcion[], enJSON: boolean, todas: boolean) {
  if (enJSON) return lista.forEach(json)
  const dato = (o: Opcion) => o.dato || '""'
  const ancho = (textos: string[]) => Math.max(...textos.map(t => Bun.stringWidth(t)))
  const claves = ancho(lista.map(o => o.clave)), datos = ancho(lista.map(dato))
  if (todas) console.log('nubeiro · opciones')
  for (const apartado of todas ? apartados : [lista[0].apartado]) {
    if (todas) console.log('// ' + apartado)
    for (const o of lista) if (o.apartado === apartado) console.log(`[ok]   ${rellenar(o.clave, claves)}   ${rellenar(dato(o), datos)}   [${o.origen}]`)
  }
  if (todas) console.log('cambia una: nubeiro opciones <clave> <dato>')
}

function errorAlumno(dato: string, h: ReturnType<typeof hogar>) {
  if (!dato.trim()) return 'no puede quedar vacío: es la base de los nombres'
  if (!/^[\p{L}\p{N}_.-]+$/u.test(dato)) return 'va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»'
  if (!h.base.identidades?.[h.nombre]?.alumno && Object.hasOwn(h.base.identidades ?? {}, dato)) {
    return `ya hay una identidad guardada que se llama «${dato}», y la de base se llama como su alumno`
  }
}

export async function ordenOpciones(args: string[], temporal = '') {
  const uso = () => fallo('OPCION_NO_VALE', 'nubeiro opciones [<clave> [<dato>|--quitar|--renombrar <nombre>]] [--json]')
  const entrada = argumentos(args, ['json', 'quitar'], ['renombrar'])
  if (!entrada || entrada.sueltos.length > 2) return uso()
  const { sueltos, activas, datos, enJSON } = entrada
  const [clave, pedido] = sueltos
  const quitar = activas.has('quitar'), nuevo = datos.get('renombrar') ?? ''
  const renombrar = nuevo !== ''
  if ((quitar || renombrar) && (sueltos.length !== 1 || (quitar && renombrar))) return uso()
  prepararHogar()
  const consulta = !quitar && !renombrar && sueltos.length < 2
  // Lo que se pregunta es lo que manda; lo que se cambia, lo escrito.
  const h = consulta ? hogar(temporal) : hogarSinEncargo(), lista = opciones(h)
  if (!sueltos.length) return mostrar(lista, enJSON, true)
  try {
    const resultado = await aplicarOpcion(clave, pedido, quitar, nuevo, h)
    if (!resultado) return
    if (quitar) return console.log(`[ok]   ${clave}   quitada`)
    mostrar([resultado], enJSON, false)
  } catch (e) {
    if (e instanceof ErrorOpcion) return fallo(e.codigo, e.message, e.detalle, e.salida)
    throw e
  }
}

function noSeCambia(e: unknown, clave: string, dato = '') {
  return e instanceof NoSeCambia ? new ErrorOpcion('OPCION_NO_VALE', e.message, `opción: ${clave} · dato: ${dato}`) : e
}

export async function aplicarOpcion(clave: string, pedido?: string, quitar = false, nuevo = '', h = hogarSinEncargo()) {
  const lista = opciones(h)
  const renombrar = !!nuevo, consulta = !quitar && !renombrar && pedido === undefined
  const actual = lista.find(o => o.clave === clave)
  function error(razon: string): never {
    throw new ErrorOpcion('OPCION_NO_VALE', razon, `opción: ${clave} · dato: ${quitar ? '' : renombrar ? nuevo : pedido ?? ''}`)
  }
  function desconocida(): never {
    throw new ErrorOpcion('OPCION_DESCONOCIDA', 'no hay ninguna opción con ese nombre; mira «nubeiro opciones»', `opción: ${clave}`)
  }
  if (renombrar && !/^(etiquetas|patrones)\./.test(clave)) return error('solo cambian de nombre las etiquetas y los patrones')
  if (!actual && (clave.startsWith('defecto.') || ['defecto', 'etiquetas', 'patrones'].includes(clave))) {
    const hijas = lista.filter(o => o.clave.startsWith(clave + '.')).map(o => o.clave)
    if (hijas.length) return error(`es un grupo: di cuál de sus claves (${hijas.join(', ')})`)
    if (!clave.includes('.')) return error(`es un grupo: di qué clave, como ${clave}.<nombre>`)
  }
  if (!actual && (consulta || !/^(etiquetas|defecto|patrones)\..+/.test(clave))) return desconocida()
  if (consulta) return actual
  const [grupo, ...partes] = clave.split('.')
  const dinamica = ['etiquetas', 'patrones'].includes(grupo)
  const ruta = dinamica ? [grupo, partes.join('.')] : clave.split('.')
  if (actual?.origen.startsWith('identidad ')) ruta.unshift('identidades', h.nombre)
  const archivo = actual?.apartado === 'comportamiento' || actual?.apartado === 'ia' ? 'preferencias' : 'perfil'
  if (quitar) {
    if (clave === 'alumno' || clave === 'identidad') return error('no se puede quitar')
    try { cambiar(archivo, [{ ruta }]) }
    catch (e) { throw noSeCambia(e, clave) }
    return actual ?? { clave, dato: '', origen: '', apartado: '' }
  }
  if (renombrar) {
    if (!actual) return desconocida()
    if (!nuevo.trim() || /[\n\r]/.test(nuevo)) return error('di el nombre nuevo')
    if (lista.some(o => o.clave === `${grupo}.${nuevo}`)) return error(`ya hay «${grupo}.${nuevo}»`)
    try { cambiar(archivo, [{ ruta, nuevo }]) }
    catch (e) { throw noSeCambia(e, clave, nuevo) }
    return { ...actual, clave: `${grupo}.${nuevo}` }
  }
  let dato = pedido ?? ''
  if (clave === 'recetas_por' && pedido === 'modulo') dato = 'módulo'
  if (clave === 'ver_ordenes') dato = { 'a peticion': 'a petición', siempre: 'siempre' }[llano(dato)] ?? dato
  if (clave === 'mirar_versiones') dato = { true: 'sí', false: 'no' }[String(leerSiNo(dato))] ?? dato
  if (clave === 'identidad') dato ||= h.base.alumno
  if (clave === 'identidad' && !h.nombres.includes(dato)) return error(`no hay ninguna identidad «${dato}»; están ${h.nombres.join(', ')}`)
  if (actual?.vale && !actual.vale.includes(dato)) return error('vale «' + actual.vale.slice(0, -1).join('», «') + '» o «' + actual.vale.at(-1) + '»')
  if (clave === 'alumno') {
    const razon = errorAlumno(dato, h)
    if (razon) return error(razon)
  }
  if (clave === 'region' && !/^[a-z0-9-]+$/.test(dato)) return error('una región se escribe como us-east-1')
  if (grupo === 'patrones' && !dato.trim()) return error('un patrón no puede quedar vacío')
  if (grupo === 'patrones' && dato.split('{').length !== dato.split('}').length) return error('hay una llave sin cerrar')
  const antes = grupo === 'defecto' && partes.reduce<any>((d, k) => d?.[k], h.base.defecto)
  if (typeof antes === 'number' && !esNumero(dato)) return error('aquí va un número')
  try {
    if (grupo === 'ia') {
      const { elegir } = await import('./motores')
      cambiar(archivo, await elegir(partes[0], dato, h.prefs.ia))
    } else cambiar(archivo, [{ ruta, dato: clave === 'identidad' && dato === h.base.alumno ? undefined : dato }])
  } catch (e) { throw noSeCambia(e, clave, dato) }
  const resultado = opciones(hogarSinEncargo()).find(o => o.clave === clave)
  if (!resultado) return error('no se pudo leer el cambio')
  return resultado
}

export function identidad(entrada: string[]) {
  const uso = () => fallo('OPCION_NO_VALE', 'nubeiro identidad [<nombre>|guardar <nombre> --alumno a --nombre-completo n --etiqueta k=v|quitar <nombre>] [--json]')
  const lectura = argumentos(entrada, ['json'], ['alumno', 'nombre-completo', 'etiqueta'])
  if (!lectura || lectura.sueltos.length > 2) return uso()
  const { sueltos: args, datos, varios, enJSON } = lectura, etiquetas = (varios.get('etiqueta') ?? []).flatMap(e => { const p = partirEtiqueta(e); return p ? [p] : [] })
  if (etiquetas.length !== (varios.get('etiqueta') ?? []).length) return uso()
  const alumno = datos.get('alumno'), completo = datos.get('nombre-completo')
  prepararHogar()
  if ((alumno || completo || etiquetas.length) && !(args.length === 2 && args[0] === 'guardar')) return uso()
  const h = hogarSinEncargo(), abierto = encargoAbierto(), delEncargo = abierto ? leerEncargo(abierto)?.identidad : undefined, enUso = delEncargo || h.nombre
  function detalle(nombre: string) {
    const p = hogarSinEncargo().perfilDe(nombre)
    return [`alumno ${p.alumno}`, p.nombre_completo, ...Object.entries(p.etiquetas).map(([k, v]) => `${k}=${v}`)].filter(Boolean).join(' · ')
  }
  if (!args.length) {
    if (!enJSON) console.log('nubeiro · identidades')
    const ancho = Math.max(...h.nombres.map(n => Bun.stringWidth(n)))
    for (const nombre of h.nombres) {
      const p = h.perfilDe(nombre)
      if (enJSON) {
        const etiquetas = Object.entries(p.etiquetas).sort()
        json({ nombre, en_uso: nombre === enUso || undefined, alumno: p.alumno, nombre_completo: p.nombre_completo || undefined, etiquetas: etiquetas.length ? Object.fromEntries(etiquetas) : undefined })
      }
      else console.log(`${nombre === enUso ? '▸' : ' '} ${rellenar(nombre, ancho)}   ${detalle(nombre)}`)
    }
    if (!enJSON && h.nombres.length === 1) console.log('guarda otra: nubeiro identidad guardar <nombre> --alumno <sufijo>')
    return
  }
  const nombre = args.length === 1 ? args[0] : args[1]
  const dato = `identidad: ${nombre}`
  const invalida = (razon: string) => fallo('OPCION_NO_VALE', razon, dato)
  const desconocida = () => fallo('IDENTIDAD_DESCONOCIDA', `no hay ninguna identidad «${nombre}»; están ${h.nombres.join(', ')}`, dato)
  if (args[0] === 'guardar' && args.length >= 2) {
    if (!/^[\p{L}\p{N}_-]+$/u.test(nombre) || ['guardar','quitar'].includes(nombre)) return invalida('ese nombre no vale: letras, números, «-» y «_», y ni «guardar» ni «quitar»')
    if (nombre === h.base.alumno) return invalida('es la de base: se cambia con «nubeiro opciones alumno <sufijo>», o guarda otra con otro nombre')
    const cambios: Cambio[] = []
    const ruta = ['identidades', nombre]
    if (alumno) {
      const razon = errorAlumno(alumno, h)
      if (razon) return fallo('OPCION_NO_VALE', razon, `opción: alumno · dato: ${alumno}`)
      cambios.push({ ruta: [...ruta, 'alumno'], dato: alumno })
    }
    if (completo) cambios.push({ ruta: [...ruta, 'nombre_completo'], dato: completo })
    for (const [clave, valor] of etiquetas) cambios.push({ ruta: [...ruta, 'etiquetas', clave], dato: valor })
    if (!cambios.length) return invalida('di qué cambia en ella: --alumno, --nombre-completo o --etiqueta clave=valor')
    try { cambiar('perfil', cambios) }
    catch (e) {
      if (e instanceof NoSeCambia) return invalida(e.message)
      throw e
    }
  } else if (args[0] === 'quitar' && args.length === 2) {
    if (nombre === h.base.alumno) return invalida('es la de base, la escrita arriba en perfil.yaml: no se quita')
    if (!h.nombres.includes(nombre)) return desconocida()
    if (delEncargo === nombre) return fallo('IDENTIDAD_EN_USO', `la usa el encargo abierto «${abierto}»; ciérralo antes: nubeiro encargo cerrar`, dato, 1)
    if (h.nombre === nombre) return fallo('IDENTIDAD_EN_USO', `está en uso; cambia antes a otra: nubeiro identidad ${h.base.alumno}`, dato, 1)
    try { cambiar('perfil', [{ ruta: Object.keys(h.base.identidades ?? {}).length === 1 ? ['identidades'] : ['identidades', nombre] }]) }
    catch (e) {
      if (e instanceof NoSeCambia) return invalida(e.message)
      throw e
    }
    return console.log(`[ok]   identidad   ${nombre} · quitada`)
  } else if (args.length === 1) {
    if (!h.nombres.includes(nombre)) return desconocida()
    cambiar('perfil', [{ ruta: ['identidad'], dato: nombre === h.base.alumno ? undefined : nombre }])
  } else return uso()
  console.log(`[ok]   identidad   ${nombre} · ${detalle(nombre)}`)
  if (args[0] === 'guardar' && enUso !== nombre) console.log(`ponla en uso: nubeiro identidad ${nombre}`)
}
