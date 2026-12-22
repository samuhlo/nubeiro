import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { cambiar, leer, prepararHogar, TextoMultilinea, type Cambio } from './configuracion'
import { estado } from './hogar'
import { argumentos } from './argumentos'
import { ErrorOpcion } from './error-opcion'
import { fallo, json } from './plano'

interface Identidad {
  alumno: string
  nombre_completo?: string
  etiquetas: Record<string, string>
}
interface Perfil extends Identidad {
  identidad?: string
  identidades?: Record<string, Partial<Identidad>>
  region: string
  patrones: Record<string, string>
  defecto: Record<string, unknown>
}
interface Preferencias {
  recetas_por?: string
  ver_ordenes?: string
  mirar_versiones?: string
  agente?: string
  ia?: Record<string, string>
}
export function hogar(temporal = '') {
  const base = leer<Perfil>('perfil')
  const prefs = leer<Preferencias>('preferencias')
  const nombres = [base.alumno, ...Object.keys(base.identidades ?? {}).sort()]
  const nombre = temporal || base.identidad || base.alumno
  function perfilDe(id: string) {
    if (!nombres.includes(id)) throw new Error(`no hay ninguna identidad «${id}»; están ${nombres.join(', ')}`)
    const cambios = base.identidades?.[id]
    return { ...base, ...cambios, etiquetas: { ...base.etiquetas, ...cambios?.etiquetas } }
  }
  return { base, prefs, nombres, nombre, temporal, perfilDe, perfil: perfilDe(nombre) }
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
  agregar('identidad', nombre, 'identidad', h.temporal ? 'orden' : 'perfil', nombres)
  for (const k of ['alumno', 'nombre_completo'] as const) agregar(k, perfil[k], 'identidad', activa?.[k] ? `identidad ${nombre}` : 'perfil')
  for (const k of Object.keys(perfil.etiquetas)) agregar('etiquetas.' + k, perfil.etiquetas[k], 'etiquetas', Object.hasOwn(activa?.etiquetas ?? {}, k) ? `identidad ${nombre}` : 'perfil')
  for (const k of Object.keys(perfil.patrones ?? {}).sort()) agregar('patrones.' + k, perfil.patrones[k], 'nombres')
  agregar('region', perfil.region, 'por defecto', base.region == null ? 'serie' : 'perfil')
  function hojas(grupo: Record<string, unknown>, prefijo: string) {
    for (const k of Object.keys(grupo).sort()) {
      const valor = grupo[k]
      if (valor && typeof valor === 'object' && !Array.isArray(valor)) hojas(valor as Record<string, unknown>, prefijo + k + '.')
      else agregar(prefijo + k, valor, 'por defecto')
    }
  }
  hojas(perfil.defecto ?? {}, 'defecto.')
  for (const k of ['ver_ordenes', 'recetas_por', 'mirar_versiones'] as const) agregar(k, prefs[k] ?? valores[k][0], 'comportamiento', prefs[k] == null ? 'serie' : 'preferencias', valores[k])
  for (const k of ['motor', 'modelo', 'esfuerzo']) agregar('ia.' + k, prefs.ia?.[k], 'ia', prefs.ia?.[k] == null ? 'serie' : 'preferencias')
  agregar('agente', prefs.agente, 'ia', prefs.agente == null ? 'serie' : 'preferencias')
  return lista
}

function mostrar(lista: Opcion[], enJSON: boolean, todas: boolean) {
  if (enJSON) return lista.forEach(json)
  const ancho = Math.max(...lista.map(o => o.clave.length))
  const largo = Math.max(...lista.map(o => (o.dato || '""').length))
  if (todas) console.log('nubeiro · opciones')
  let grupo = ''
  for (const o of lista) {
    if (todas && grupo !== o.apartado) console.log('// ' + o.apartado)
    grupo = o.apartado
    console.log(`[ok]   ${o.clave.padEnd(ancho)}   ${(o.dato || '""').padEnd(largo)}   [${o.origen}]`)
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
  const h = hogar(consulta ? temporal : ''), lista = opciones(h)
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

export async function aplicarOpcion(clave: string, pedido?: string, quitar = false, nuevo = '', h = hogar()) {
  const lista = opciones(h)
  const renombrar = !!nuevo, consulta = !quitar && !renombrar && pedido === undefined
  const actual = lista.find(o => o.clave === clave)
  function error(razon: string): never {
    throw new ErrorOpcion('OPCION_NO_VALE', razon, `opción: ${clave} · dato: ${quitar ? '' : renombrar ? nuevo : pedido ?? ''}`)
  }
  function desconocida(): never {
    throw new ErrorOpcion('OPCION_DESCONOCIDA', 'no hay ninguna opción con ese nombre; mira «nubeiro opciones»', `opción: ${clave}`)
  }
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
    cambiar(archivo, [{ ruta }])
    return actual ?? { clave, dato: '', origen: '', apartado: '' }
  }
  if (renombrar) {
    if (!dinamica) return error('solo cambian de nombre las etiquetas y los patrones')
    if (!actual) return desconocida()
    if (!nuevo.trim() || /[\n\r]/.test(nuevo)) return error('di el nombre nuevo')
    if (lista.some(o => o.clave === `${grupo}.${nuevo}`)) return error(`ya hay «${grupo}.${nuevo}»`)
    cambiar(archivo, [{ ruta, nuevo }])
    return { ...actual, clave: `${grupo}.${nuevo}` }
  }
  let dato = pedido ?? ''
  if (clave === 'recetas_por' && pedido === 'modulo') dato = 'módulo'
  if (clave === 'ver_ordenes' && pedido === 'a peticion') dato = 'a petición'
  if (clave === 'mirar_versiones' && pedido === 'si') dato = 'sí'
  if (clave === 'identidad' && !h.nombres.includes(dato)) return error(`no hay ninguna identidad «${dato}»; están ${h.nombres.join(', ')}`)
  if (actual?.vale && !actual.vale.includes(dato)) return error('vale «' + actual.vale.slice(0, -1).join('», «') + '» o «' + actual.vale.at(-1) + '»')
  if (clave === 'alumno') {
    const razon = errorAlumno(dato, h)
    if (razon) return error(razon)
  }
  if (clave === 'region' && !/^[a-z0-9-]+$/.test(dato)) return error('una región se escribe como us-east-1')
  if (grupo === 'patrones' && !dato.trim()) return error('un patrón no puede quedar vacío')
  if (grupo === 'patrones' && dato.split('{').length !== dato.split('}').length) return error('hay una llave sin cerrar')
  const numero = grupo === 'defecto' && actual && /^\d+$/.test(actual.dato)
  if (numero && !Number.isFinite(Number(dato))) return error('aquí va un número')
  try {
    if (grupo === 'ia') {
      const { elegir } = await import('./motores')
      const cambios = await elegir(partes[0], dato, h.prefs.ia)
      if (!cambios) return
      cambiar(archivo, cambios)
    } else cambiar(archivo, [{ ruta, dato: clave === 'identidad' && dato === h.base.alumno ? undefined : numero ? Number(dato) : dato }])
  } catch (e) {
    if (e instanceof TextoMultilinea) return error(e.message)
    throw e
  }
  const resultado = opciones().find(o => o.clave === clave)
  if (!resultado) return error('no se pudo leer el cambio')
  return resultado
}

export function identidad(entrada: string[]) {
  const uso = () => fallo('OPCION_NO_VALE', 'nubeiro identidad [<nombre>|guardar <nombre> --alumno a --nombre-completo n --etiqueta k=v|quitar <nombre>] [--json]')
  const lectura = argumentos(entrada, ['json'], ['alumno', 'nombre-completo', 'etiqueta'])
  if (!lectura || lectura.sueltos.length > 2) return uso()
  const { sueltos: args, datos, etiquetas, enJSON } = lectura
  const alumno = datos.get('alumno'), completo = datos.get('nombre-completo')
  prepararHogar()
  if ((alumno || completo || etiquetas.length) && !(args.length === 2 && args[0] === 'guardar')) return uso()
  const h = hogar()
  function detalle(nombre: string) {
    const p = hogar().perfilDe(nombre)
    return [`alumno ${p.alumno}`, p.nombre_completo, ...Object.entries(p.etiquetas).map(([k, v]) => `${k}=${v}`)].filter(Boolean).join(' · ')
  }
  if (!args.length) {
    if (!enJSON) console.log('nubeiro · identidades')
    const ancho = Math.max(...h.nombres.map(n => n.length))
    for (const nombre of h.nombres) {
      const p = h.perfilDe(nombre)
      if (enJSON) {
        const etiquetas = Object.entries(p.etiquetas).sort()
        json({ nombre, en_uso: nombre === h.nombre || undefined, alumno: p.alumno, nombre_completo: p.nombre_completo || undefined, etiquetas: etiquetas.length ? Object.fromEntries(etiquetas) : undefined })
      }
      else console.log(`${nombre === h.nombre ? '▸' : ' '} ${nombre.padEnd(ancho)}   ${detalle(nombre)}`)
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
    cambiar('perfil', cambios)
  } else if (args[0] === 'quitar' && args.length === 2) {
    if (nombre === h.base.alumno) return invalida('es la de base, la escrita arriba en perfil.yaml: no se quita')
    if (!h.nombres.includes(nombre)) return desconocida()
    const abierto = join(estado, 'encargos', '.abierto')
    if (existsSync(abierto)) {
      const id = readFileSync(abierto, 'utf8').trim()
      if (!/^[\p{L}\p{N}_.-]+$/u.test(id)) throw new Error('Encargo abierto inválido')
      const encargo = JSON.parse(readFileSync(join(estado, 'encargos', id + '.json'), 'utf8'))
      if (encargo.identidad === nombre) return fallo('IDENTIDAD_EN_USO', `la usa el encargo abierto «${id}»; ciérralo antes: nubeiro encargo cerrar`, dato, 1)
    }
    if (h.nombre === nombre) return fallo('IDENTIDAD_EN_USO', `está en uso; cambia antes a otra: nubeiro identidad ${h.base.alumno}`, dato, 1)
    cambiar('perfil', [{ ruta: ['identidades', nombre] }])
    return console.log(`[ok]   identidad   ${nombre} · quitada`)
  } else if (args.length === 1) {
    if (!h.nombres.includes(nombre)) return desconocida()
    cambiar('perfil', [{ ruta: ['identidad'], dato: nombre === h.base.alumno ? undefined : nombre }])
  } else return uso()
  console.log(`[ok]   identidad   ${nombre} · ${detalle(nombre)}`)
  if (args[0] === 'guardar' && h.nombre !== nombre) console.log(`ponla en uso: nubeiro identidad ${nombre}`)
}
