import { existsSync, lstatSync, readdirSync, readFileSync } from 'node:fs'
import { basename, join } from 'node:path'
import { isIP } from 'node:net'
import { stringify } from 'yaml'
import { decodificar, leerTexto } from './decodificar'
import { formatos } from './formato'
import proveedor from '../catalogo/aws/proveedor.yaml'
import { configuracion, estado } from './hogar'
import { clasesCatalogo, consultaIdentidad, errorProveedor, nombreProveedor, nubePropia, nubeSerie, origenPerfiles } from './catalogo'
import { lanzar as lanzarPrograma, ProgramaAusente } from './lanzar'
import { quitarPerfil } from './quitar-perfil'
import { guardarPrivado, prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { completar, duracion, entornoDe, extraer, lanzar, leerDuracion, leerFallo, leerJSON, mostrar, partir } from './orden'
import { escribir, fallo, tabla } from './plano'

interface Guardado {
  perfil: string
  proveedor: string
  region?: string
  clase?: string
  temporal?: string | boolean
  real?: string | boolean
  endpoint?: string
  conectado?: string
  cuenta?: string
}
interface Archivo { actual?: string; contextos?: Record<string, Guardado> }
interface Clase {
  pega?: string
  inicia?: string
  como?: string
  comprueba?: { titulo: string; orden: string; origen: string }[]
  emulador?: string
  temporal?: string
  endpoint?: string
  parado?: string[]
  no_lanza?: Record<string, string>
  de_otro?: string[]
  dura?: string
}
export interface Contexto extends Guardado {
  origenRegion: string
  nombre: string
  region: string
  clase: string
  origen: string
  sinPerfil: boolean
  esTemporal: boolean
  esEmulador: boolean
}

export class ErrorContextos extends Error {
  constructor(mensaje: string, readonly codigo = 'CONTEXTOS_ROTOS') { super(mensaje) }
}

const ruta = join(configuracion, 'contextos.yaml')
export const si = (valor: unknown) => ['sí', 'si', 's', 'true', 'yes'].includes(String(valor).trim().toLowerCase())

export const clases: Record<string, Clase> = clasesDeContexto()

function clasesDeContexto(): Record<string, Clase> {
  const serie = Object.entries(proveedor.contextos.clases as Record<string, Clase>).filter(([, c]) => si(c.emulador))
  const [, protegida] = serie[0]
  const propias = Object.entries(clasesCatalogo as Record<string, Clase | null>)
    .map(([nombre, c]): [string, Clase] => [nombre, si(c?.emulador) ? protegida : c ?? {}])
  return Object.fromEntries([...propias, ...serie])
}

export function archivo(): Archivo {
  if (!existsSync(ruta)) return {}
  if (!lstatSync(ruta).isFile()) throw new Error('archivo de contextos no válido')
  let a: Archivo
  try { a = decodificar(leerTexto(ruta), formatos.contextos) }
  catch (e) { throw new ErrorContextos(`${ruta}: ${(e as Error).message}`) }
  // GUARD -> Un perfil vacío usaría las credenciales por defecto del programa, y
  // uno que empieza por guion pasaría por una opción suya.
  for (const [nombre, c] of Object.entries(a.contextos ?? {})) {
    if (c.perfil.startsWith('-') || (c.proveedor && !c.perfil)) throw new ErrorContextos(`${ruta}: el contexto «${nombre}» no tiene un perfil válido`)
  }
  return a
}

export function guardar(a: Archivo) {
  const cabecera = '# contextos de nubeiro: lo que nubeiro sabe de cada perfil además de lo que\n# guarda el programa de la nube. Aquí no hay credenciales.\n'
  const entradas = Object.entries(a.contextos ?? {}).sort(([x], [y]) => Buffer.compare(Buffer.from(x), Buffer.from(y)))
  const contextos = Object.fromEntries(entradas.map(([nombre, g]) => [nombre, {
    proveedor: g.proveedor, perfil: g.perfil, region: g.region || undefined, clase: g.clase || undefined,
    real: si(g.real) ? 'sí' : 'no', endpoint: g.endpoint || undefined, conectado: g.conectado || undefined,
    cuenta: g.cuenta ? String(g.cuenta) : undefined, temporal: g.temporal == null ? undefined : si(g.temporal) ? 'sí' : 'no',
  }]))
  const texto = stringify({ actual: a.actual || undefined, contextos: entradas.length ? contextos : undefined }, { lineWidth: 0 })
  guardarPrivado(ruta, cabecera + texto)
}

function local(direccion: string) {
  const host = /^https?:\/\/(localhost|127(?:\.\d{1,3}){3}|\[::1\])(?::\d+)?(?:\/|$)/.exec(direccion)?.[1]
  if (!host || (host.startsWith('127.') && isIP(host) !== 4)) return false
  try {
    return new URL(direccion).hostname === host
  } catch { return false }
}

async function lineas(orden: string, perfil = '') {
  const r = await lanzar({ args: completar(orden, { perfil }) })
  if (r.codigo) return
  return r.salida.split('\n').map(l => l.trim()).filter(Boolean)
}

async function listarPerfiles(orden: string) {
  let perfiles: string[] | undefined
  try { perfiles = await lineas(orden) }
  catch (e) { throw new ErrorContextos(`${nombreProveedor}: no se pueden listar los perfiles: ${(e as Error).message}`) }
  if (!perfiles) throw new ErrorContextos('no se pueden listar los perfiles')
  return perfiles
}

export async function existePerfil(perfil: string) {
  return (await listarPerfiles(nubeSerie.perfiles)).includes(perfil)
}

function perfilesCon(args: string[], [opcion, valor]: string[]) {
  const [antes, despues] = opcion?.split('{perfil}') ?? []
  if (despues !== undefined) return args.filter(a => a.startsWith(antes) && a.endsWith(despues)).map(a => a.slice(antes.length, a.length - despues.length))
  if (valor !== '{perfil}') return []
  return args.flatMap((a, i) => a === opcion ? [args[i + 1] ?? ''] : a.startsWith(opcion + '=') ? [a.slice(opcion.length + 1)] : [])
}

function perfilOrden(args: string[]) {
  const programa = basename(args[0] ?? '')
  const serie = programa === nubeSerie.programa ? perfilesCon(args, nubeSerie.anade.perfil) : []
  const propios = args[0] === nubePropia.programa ? perfilesCon(args, nubePropia.anade.perfil) : []
  const perfiles = new Set([...serie, ...propios])
  if (serie.length > 1 || perfiles.size > 1 || [...perfiles].some(p => !p || p.startsWith('-'))) throw new Error('perfil ambiguo; no se lanza nada')
  return { serie: serie[0], indicado: [...perfiles][0] }
}

// Lo que un contexto de emulador no lanza nunca, apunte donde apunte su perfil.
function vetar({ no_lanza = {} }: Clase, args: string[]) {
  const programa = basename(args[0] ?? ''), orden = `${programa} ${args[1] ?? ''}`
  for (const k of [programa, orden]) if (Object.hasOwn(no_lanza, k)) throw new Error(`aquí no se lanza «${k}»: ${no_lanza[k]}`)
  // FAIL CLOSED -> Con una opción delante no se sabe cuál es la orden vetada.
  if (args[1]?.startsWith('-') && Object.keys(no_lanza).some(k => k.startsWith(programa + ' '))) {
    throw new Error(`aquí no se lanza «${orden}»: las opciones van detrás de la orden`)
  }
  const sustituye = args.some(a => {
    const opcion = a.split('=')[0]
    return opcion.startsWith('--e') && '--endpoint-url'.startsWith(opcion)
  })
  if (sustituye) throw new Error('aquí no se lanza una orden con otro destino: solo vale el del perfil')
}

// Dice si una orden escrita en el catálogo podría salir en el emulador, sin
// lanzarla: solo su programa, con su perfil y sin otro destino.
export function valeEnEmulador(orden: string, c: Pick<Contexto, 'perfil' | 'region' | 'esEmulador' | 'clase'>) {
  try {
    const args = ordenPerfil(orden, c)
    vetar(clases[c.clase], args)
    return args[0] === nubeSerie.programa && perfilOrden(args).serie === c.perfil
  } catch { return false }
}

export class SinEndpoint extends Error {
  readonly motivo: string
  constructor(perfil: string, endpoint = '') {
    super('sin endpoint')
    this.motivo = `el perfil «${perfil}» ${endpoint ? `apunta a ${endpoint}, que no es este equipo` : 'no apunta a ningún emulador'}; no se lanza nada`
  }
}

export class Guardia {
  private vistos = new Map<string, string>()          // a dónde apuntaba un perfil que no vale
  private comprobados = new Map<string, number>()
  constructor(private guardados: Guardado[]) {}

  private clase(perfil: string) {
    let actuales: Guardado[]
    try { actuales = Object.values(archivo().contextos ?? {}) }
    catch { throw new Error('no se pueden leer los contextos; no se lanza nada') }
    const c = [...this.guardados, ...actuales].find(c => c.perfil === perfil && si(clases[c.clase ?? '']?.emulador))
    return c ? clases[c.clase!] : undefined
  }

  esEmulador(perfil: string) {
    return !!this.clase(perfil)
  }

  async lanzar(peticion: Parameters<typeof lanzar>[0], perfil: string, señal?: AbortSignal) {
    señal?.throwIfAborted()
    return lanzarPrograma({ ...peticion, entorno: await this.comprobar(peticion, perfil) }, señal)
  }

  // Devuelve el entorno con el que puede salir la orden, o falla si no puede.
  async comprobar(peticion: Parameters<typeof lanzar>[0], perfil: string) {
    const { args } = peticion
    const entorno = entornoDe(args, peticion.entorno)
    const { serie, indicado } = perfilOrden(args)
    if (indicado && perfil && indicado !== perfil) throw new Error('el perfil no coincide con el contexto; no se lanza nada')
    const destino = indicado || perfil
    const clase = destino && this.clase(destino)
    if (!clase) return entorno
    vetar(clase, args)
    // Los demás programas (cat, sleep) no llevan perfil: los que saldrían de este
    // equipo están en «no_lanza».
    if (![nubeSerie.programa, nubePropia.programa].includes(basename(args[0]))) return entorno
    if (!serie || !await this.local(clase, destino, entorno)) throw new SinEndpoint(destino, this.vistos.get(destino))
    // BLINDAJE -> Con un proxy en el entorno, la petición saldría de este equipo.
    return { ...entorno, NO_PROXY: '*', no_proxy: '*' }
  }

  // Por qué ese perfil no puede lanzar esa orden, si no puede.
  porqueNo(args: string[], perfil: string) {
    const clase = this.clase(perfil)
    try { if (clase) vetar(clase, args) }
    catch (e) { return (e as Error).message }
  }

  async permite(perfil: string) {
    const clase = this.clase(perfil)
    return !clase || this.local(clase, perfil)
  }

  private async local(clase: Clase, perfil: string, entorno?: Record<string, string>) {
    const orden = clase.endpoint
    const env = { ...process.env, ...entorno }
    const ignorar = env.AWS_IGNORE_CONFIGURED_ENDPOINT_URLS?.trim().toLowerCase()
    if (!orden || (ignorar && ignorar !== 'false') || env.AWS_ENDPOINT_URL || Object.keys(env).some(k => k.startsWith('AWS_ENDPOINT_URL_'))) return false
    if (entorno && ['AWS_CONFIG_FILE', 'AWS_SHARED_CREDENTIALS_FILE', 'PATH', 'HOME'].some(k => k in entorno && entorno[k] !== process.env[k])) return false
    const edad = Date.now() - (this.comprobados.get(perfil) ?? 0)
    if (edad >= 0 && edad < 10_000 && this.comprobados.has(perfil)) return true
    const destinos = await lineas(orden, perfil).catch(() => undefined)
    if (destinos?.length !== 1 || !local(destinos[0])) {
      this.vistos.set(perfil, destinos?.[0] ?? '')
      return false
    }
    this.comprobados.set(perfil, Date.now())
    return true
  }
}

export async function listar(a: Archivo, region: string) {
  if (errorProveedor) throw new ErrorContextos(errorProveedor, 'CATALOGO_ROTO')
  const guardados = Object.entries(a.contextos ?? {}).filter(([, g]) => g.proveedor === nombreProveedor)
  const guardia = new Guardia(Object.values(a.contextos ?? {}))
  if (!nubePropia.perfiles) return { cs: [], actual: undefined, guardia }
  const perfiles = await listarPerfiles(nubePropia.perfiles)
  const info = new Map<string, { region?: string; sso: boolean }>()
  await Promise.all(perfiles.map(async perfil => {
    if (perfil.startsWith('-')) throw new Error('perfil no válido')
    const nube = guardia.esEmulador(perfil) ? nubeSerie : nubePropia
    async function consultar(orden: string) {
      if (!orden || !await guardia.permite(perfil)) return
      try { return (await lineas(orden, perfil))?.[0] }
      catch { return }
    }
    const r = await consultar(nube.region)
    let sso = false
    for (const orden of nube.sso) if (await consultar(orden)) { sso = true; break }
    info.set(perfil, { region: r, sso })
  }))
  function resolver(nombre: string, g: Guardado): Contexto {
    const d = info.get(g.perfil)
    const clase = g.clase || (d?.sso ? 'sso' : 'perfil')
    return { ...g, nombre, clase, region: g.region || d?.region || region, origenRegion: g.region ? 'contextos' : d?.region ? origenPerfiles : 'perfil', origen: d ? origenPerfiles : 'contextos', sinPerfil: !d, esTemporal: si(g.temporal ?? clases[clase]?.temporal), esEmulador: guardia.esEmulador(g.perfil) }
  }
  const cs = guardados.map(([nombre, g]) => resolver(nombre, g))
  for (const perfil of perfiles) if (!guardados.some(([, g]) => g.perfil === perfil)) cs.push(resolver(perfil, { perfil, proveedor: nombreProveedor }))
  cs.sort((a, b) => Buffer.compare(Buffer.from(a.nombre), Buffer.from(b.nombre)))
  const actual = cs.find(c => c.nombre === a.actual) ?? cs[0]
  return { cs, actual, guardia }
}

export function ordenPerfil(orden: string | string[], c: Pick<Contexto, 'perfil' | 'region' | 'esEmulador'>) {
  const { anade, programa } = c.esEmulador ? nubeSerie : nubePropia
  const args = typeof orden === 'string' ? partir(orden) : orden
  if (args[0] !== programa) return args
  return [...args,
    ...c.perfil ? anade.perfil.map(v => v.replaceAll('{perfil}', () => c.perfil)) : [],
    ...c.region ? anade.region.map(v => v.replaceAll('{region}', () => c.region)) : [],
    ...anade.siempre]
}

export function ordenIdentidad(c: Pick<Contexto, 'perfil' | 'region' | 'esEmulador'>) {
  return ordenPerfil((c.esEmulador ? nubeSerie : nubePropia).identidad, c)
}

// Las cuatro primeras cifras y las cuatro últimas.
export const cuentaCorta = (cuenta: string) => cuenta.length > 8 ? cuenta.slice(0, 4) + '…' + cuenta.slice(-4) : cuenta

export function sinPerfil(c: Contexto) {
  return c.sinPerfil ? `el perfil «${c.perfil}» ya no existe` : undefined
}

export interface Sesion {
  estado: string
  activa: boolean
  orden: string
  cuenta: string
  identidad: string
  motivo: string
}

export async function sesion(c: Contexto, guardia: Guardia): Promise<Sesion> {
  const clase = clases[c.clase], emulador = si(clase?.emulador)
  const s: Sesion = { estado: '', activa: false, orden: '', cuenta: '', identidad: '', motivo: '' }
  let r
  try {
    const args = ordenIdentidad(c)
    s.orden = mostrar(args)
    r = await guardia.lanzar({ args }, c.perfil)
  } catch (e) {
    const { message } = e as Error
    if (message === 'sin endpoint') return { ...s, estado: message, orden: '', motivo: e instanceof SinEndpoint ? e.motivo : '' }
    const { programa } = c.esEmulador ? nubeSerie : nubePropia
    s.motivo = e instanceof ProgramaAusente ? `${programa} no está instalado` : message
    return { ...s, estado: 'desconocido · ' + s.motivo }
  }
  if (r.codigo) {
    const { claro, mensaje, caducada, sinConectar } = leerFallo(r)
    const contiene = (trozos?: string[]) => emulador && trozos?.some(t => t && mensaje.includes(t))
    s.motivo = claro
    if (contiene(clase?.parado)) s.estado = 'parado'
    else if (contiene(clase?.de_otro)) s.estado = 'perfil de otro arranque'
    else if (caducada) s.estado = 'sesión caducada'
    else if (sinConectar) s.estado = emulador ? 'perfil de otro arranque' : 'sin conectar'
    else s.estado = 'desconocido · ' + claro
    return s
  }
  const datos = leerJSON(r.salida)
  s.activa = true
  s.cuenta = extraer(datos, consultaIdentidad.cuenta)
  s.identidad = extraer(datos, consultaIdentidad.identidad)
  s.estado = emulador ? 'en marcha' : 'conectado'
  const queda = c.conectado ? Date.parse(c.conectado) + leerDuracion(clase?.dura) - Date.now() : 0
  if (!emulador && queda >= 60_000) s.estado += ' · ' + duracion(queda)
  return s
}

function sinLimpiar(nombre: string) {
  const dir = join(estado, 'ejecuciones')
  const numeros: string[] = []
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    if (!e.isDirectory() || !/^\d+$/.test(e.name)) continue
    try {
      const ej = JSON.parse(readFileSync(join(dir, e.name, 'ejecucion.json'), 'utf8'))
      if (ej.contexto === nombre && !['limpiada', 'sin empezar'].includes(ej.estado)) numeros.push(ej.numero)
    } catch { continue }
  }
  return numeros.sort()
}

function resumen(c: Contexto) {
  return `${c.nombre} · ${c.region}` + (si(c.real) ? ' · real' : '') + (c.esTemporal ? ' · temporal' : '')
}

function otroUso(a: Archivo, c: Contexto) {
  return Object.entries(a.contextos ?? {}).find(([nombre, g]) => nombre !== c.nombre && g.perfil === c.perfil)?.[0]
}

export function esDelEmulador(a: Archivo, c: Contexto) {
  return si(clases[c.clase]?.emulador) || (c.esEmulador && !otroUso(a, c))
}

export function retirar(a: Archivo, c: Contexto, cs: Contexto[], actual?: Contexto) {
  const otro = otroUso(a, c)
  const pendientes = sinLimpiar(c.nombre)
  const filas: [string, string, string, string?][] = []
  if (otro) filas.push(['[--]', 'perfil', `${c.perfil} · se queda: lo usa «${otro}»`])
  else {
    const tocados = quitarPerfil(nubePropia.quitar, c.perfil, c.esTemporal)
    if (tocados.length) filas.push(['[ok]', 'perfil', `${c.perfil} · borrado`, tocados.join(', ')])
    else filas.push(['[--]', 'perfil', `${c.perfil} · no estaba en ${origenPerfiles}`])
  }
  if (a.actual === c.nombre) delete a.actual
  delete a.contextos?.[c.nombre]
  guardar(a)
  filas.push(['[ok]', 'contexto', `${c.nombre} · quitado`, 'contextos'])
  if (pendientes.length) filas.push(['[--]', 'sin limpiar', `${pendientes.join(', ')}: lo que crearon sigue en la cuenta`])
  if (actual === c) {
    const siguiente = cs.find(v => v.nombre !== c.nombre)
    filas.push(['[--]', 'ahora', siguiente ? `${resumen(siguiente)}: elige otro con nubeiro contexto <nombre>` : 'ninguno: conecta uno con nubeiro conectar <nombre>'])
  }
  return filas
}

export async function contexto(args: string[]) {
  const nombres: string[] = []
  const cambios = new Map<string, string>()
  for (let i = 0; i < args.length; i++) {
    const opcion = args[i].match(/^--?([^=]+)(?:=(.*))?$/)
    if (!opcion) { nombres.push(args[i]); continue }
    const [, clave, valor] = opcion
    if (!['real', 'region', 'temporal'].includes(clave)) return fallo('OPCION_NO_VALE', `flag provided but not defined: -${clave}`)
    const dato = valor ?? args[++i]
    if (dato === undefined) return fallo('OPCION_NO_VALE', `flag needs an argument: -${clave}`)
    if (dato) cambios.set(clave, dato)
  }
  for (const clave of ['real', 'temporal']) {
    const valor = cambios.get(clave)
    if (valor && !si(valor) && !['no', 'n', 'false'].includes(valor.trim().toLowerCase())) return fallo('OPCION_NO_VALE', `«${valor}» no es sí ni no`, `opción: --${clave}`)
  }
  if (!nombres.length && cambios.size) return fallo('OPCION_NO_VALE', 'di qué contexto: nubeiro contexto <nombre> …', 'opción: --real/--temporal/--region')
  let region: string
  try {
    prepararHogar()
    region = hogar().perfil.region ?? ''
  } catch (e) { return fallo('HOGAR_ROTO', (e as Error).message, '', 1) }
  try {
    const a = archivo()
    const { cs, actual, guardia } = await listar(a, region)
    if (nombres.length) {
      const quitar = nombres[0] === 'quitar' && !cambios.size && nombres.length === 2
      const nombre = nombres[quitar ? 1 : 0]
      const c = cs.find(c => c.nombre === nombre)
      if (!c && !quitar && nombre === 'quitar' && !cambios.size) return fallo('FALTA_CONTEXTO', 'di cuál: nubeiro contexto quitar <nombre>')
      if (!c) return fallo('CONTEXTO_NO_EXISTE', `no hay ningún contexto «${nombre}»; mira «nubeiro contexto»`, `contexto: ${nombre}`, 1)
      if (quitar) {
        if (esDelEmulador(a, c)) return fallo('CONTEXTO_FIJO', 'es el emulador y no se quita: se para con nubeiro emulador parar', `contexto: ${nombre}`, 1)
        if (!c.esTemporal && !c.sinPerfil) return fallo('CONTEXTO_FIJO', `es fijo (${c.clase}) y no se quita; si es de usar y tirar, dilo antes: nubeiro contexto ${nombre} --temporal sí`, `contexto: ${nombre}`, 1)
        try {
          const filas = retirar(a, c, cs, actual)
          console.log('nubeiro · contexto · quitar')
          return escribir(filas)
        } catch { return fallo('PERFIL_NO_SE_BORRA', 'no se pudo retirar el perfil', `perfil: ${c.perfil}`, 1) }
      }
      a.actual = nombre
      if (cambios.size) {
        c.real = cambios.get('real') ?? c.real
        c.temporal = cambios.get('temporal') ?? c.temporal
        c.region = cambios.get('region') ?? c.region
        if (c.temporal != null) c.esTemporal = si(c.temporal)
        a.contextos = { ...a.contextos, [nombre]: c }
      }
      guardar(a)
      console.log('nubeiro · contexto · ' + resumen(c))
      return
    }
    const estados = await Promise.all(cs.map(async c => {
      const { estado } = await sesion(c, guardia)
      return sinPerfil(c) ?? estado
    }))
    const filas: string[][] = []
    for (const temporal of [false, true]) {
      if (!cs.some(c => c.esTemporal === temporal)) continue
      filas.push([temporal ? 'temporales' : 'fijos'])
      cs.forEach((c, i) => {
        if (c.esTemporal !== temporal) return
        const resumen = `${c.clase} · ${c.region}` + (si(c.real) ? ' · real' : '')
        filas.push([(c === actual ? '▸ ' : '  ') + c.nombre, resumen, estados[i], `[${c.origen}]`])
      })
    }
    console.log('nubeiro · contexto')
    tabla(filas, true)
  } catch (e) {
    const { codigo, message } = e instanceof ErrorContextos ? e : new ErrorContextos('no se pudieron leer los contextos')
    fallo(codigo, message, '', 1)
  }
}
