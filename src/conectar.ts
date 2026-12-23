import { argumentos } from './argumentos'
import { archivo, clases, ErrorContextos, guardar, listar, ordenPerfil, sesion, si, type Guardia, type Contexto } from './contextos'
import { consultaIdentidad, nombreProveedor, nubePropia, origenPerfiles } from './catalogo'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { fallo } from './plano'
import { abrir } from './lanzar'
import { mismaCuenta, OtraCuenta } from './trabajo'
import { casar, completar, duracion, leerDuracion, leerFallo, mostrar as mostrarOrden, ocultar } from './orden'

const cfg = nubePropia.conectar
const { claves } = cfg
export interface PasoConexion {
  clave: string
  valor: string
  origen?: string
  ordenes?: string[]
  codigo?: string
}

async function leerBloque() {
  if (!process.stdin.isTTY) return Bun.stdin.text()
  const entrada = process.stdin
  const lineas: string[] = []
  let linea = ''
  const anterior = entrada.isRaw
  entrada.setRawMode(true)
  try {
    for await (const trozo of entrada.iterator({ destroyOnReturn: false })) {
      for (const c of trozo.toString().replaceAll('\r\n', '\n')) {
        if (c === '\x03' || c === '\x04') return ''
        if (c === '\x7f' || c === '\b') { linea = linea.slice(0, -1); continue }
        if (c !== '\n' && c !== '\r') { linea += c; continue }
        if (!linea.trim() && lineas.length) return lineas.join('\n')
        if (linea.trim()) {
          lineas.push(linea)
          console.log('│ ' + enmascarar(linea))
        }
        linea = ''
      }
    }
  } finally {
    entrada.setRawMode(anterior)
    entrada.pause()
    entrada.unref()
  }
  return lineas.join('\n')
}

function mostrar(pasos: PasoConexion[], ver: boolean) {
  const buenas = pasos.filter(p => !p.codigo)
  const ancho = Math.max(0, ...buenas.map(p => Bun.stringWidth(p.clave)))
  const largo = Math.max(0, ...buenas.filter(p => p.origen).map(p => Bun.stringWidth(p.valor)))
  for (const p of pasos) {
    if (p.codigo) {
      console.log(`[ERR] :: ${p.codigo} :: comprobación: ${p.clave} · reason: ${p.valor}`)
      process.exitCode = 1
    } else {
      const origen = p.origen ? ' '.repeat(largo + 3 - Bun.stringWidth(p.valor)) + `[${p.origen}]` : ''
      console.log(`[ok]   ${p.clave.padEnd(ancho + 3)}${p.valor}${origen}`)
    }
    if (ver) for (const orden of p.ordenes ?? []) console.log('       $ ' + orden)
  }
}

export function motivo(error: string, secretos: string[]) {
  return ocultar(error.trim(), secretos).replace(/[\r\n]+/g, ' ')
}

export function enmascarar(linea: string) {
  const pos = linea.indexOf('=')
  const campo = claves.find(k => k.nombre === linea.slice(0, pos).trim())
  if (pos < 0 || !campo) return linea === '[default]' ? linea : '············'
  return `${campo.nombre}=${linea.slice(pos + 1).trim().slice(0, campo.muestra ?? 0)}············`
}

class ErrorConexion extends Error {
  constructor(readonly codigo: string, mensaje: string, readonly detalle = '') { super(mensaje) }
}

export type TerminalSesion = { suspend(): Promise<void>; resume(): Promise<void> }

function completarOrden(linea: string, valores: Record<string, string>, mostrada = linea) {
  try { return completar(linea, valores) }
  catch (e) { throw new Error(`la orden «${mostrada}» está mal escrita: ${(e as Error).message}`) }
}

async function iniciarSesion(args: string[], entorno?: Record<string, string>, terminal?: TerminalSesion) {
  await terminal?.suspend()
  try {
    return await abrir(args[0], () => Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit', env: { ...process.env, ...entorno } })).exited
  } finally { await terminal?.resume() }
}

async function conectarPerfil(c: Contexto, clase: string, a: ReturnType<typeof archivo>, guardia: Guardia, bloque?: string, terminal?: TerminalSesion): Promise<PasoConexion[]> {
  const tipo = clases[clase]
  const pasos: PasoConexion[] = []
  const secretos: string[] = []
  if (tipo.inicia) {
    const orden = tipo.inicia.replaceAll('{perfil}', () => c.perfil)
    let razon = ''
    try {
      const args = completarOrden(tipo.inicia, { perfil: c.perfil }, orden)
      const codigo = await iniciarSesion(args, await guardia.comprobar({ args }, c.perfil), terminal)
      if (codigo) razon = `«${orden}» terminó con salida ${codigo}`
    } catch (e) { razon = (e as Error).message }
    if (razon) return [{ clave: 'sesión', codigo: 'SESION_NO_INICIADA', valor: razon, ordenes: [orden] }]
    pasos.push({ clave: 'sesión', valor: `iniciada con «${orden}»`, ordenes: [orden] })
  } else {
    const valores = new Map<string, string>()
    const texto = bloque ?? await leerBloque()
    for (const linea of texto.split('\n')) {
      const pos = linea.indexOf('=')
      const k = linea.slice(0, pos).trim(), valor = linea.slice(pos + 1).trim()
      if (pos > 0 && valor && claves.some(c => c.nombre === k)) valores.set(k, valor)
    }
    for (const { nombre } of claves) if (!valores.has(nombre)) throw new ErrorConexion('PEGADO_INCOMPLETO', `falta «${nombre}» en lo pegado`)
    secretos.push(...[...valores.values()].sort((a, b) => b.length - a.length))
    const ordenes: string[] = []
    for (const orden of cfg.escribe) {
      let error = ''
      try {
        const args = completarOrden(orden, { ...Object.fromEntries(valores), perfil: c.perfil, region: c.region })
        ordenes.push(mostrarOrden(args.map(a => ocultar(a, secretos))))
        const r = await guardia.lanzar({ args }, c.perfil)
        if (!r.codigo) continue
        error = r.error
      } catch (e) { error = (e as Error).message }
      return [{ clave: 'credenciales', codigo: 'CREDENCIALES_NO_GUARDADAS', valor: motivo(error, secretos), ordenes }]
    }
    pasos.push({ clave: 'credenciales', valor: `guardadas en el perfil «${c.perfil}»`, origen: cfg.donde, ordenes })
  }
  const quien = consultaIdentidad
  const s = await sesion(c, guardia)
  const ordenes = s.orden ? [s.orden] : []
  if (!s.activa) return [...pasos, { clave: 'identidad', codigo: 'CREDENCIALES_NO_VALEN', valor: motivo(s.motivo || s.estado, secretos), ordenes }]
  const { cuenta } = s
  pasos.push({ clave: 'identidad', valor: casar(quien.corta, s.identidad)?.[1] ?? s.identidad, origen: quien.origen, ordenes },
    { clave: 'cuenta', valor: cuenta.match(/.{1,4}/g)?.join(' ') ?? '', origen: quien.origen },
    { clave: 'región', valor: c.region, origen: c.origenRegion })
  for (const comp of tipo.comprueba ?? []) {
    const paso: PasoConexion = { clave: comp.titulo, origen: comp.origen, valor: 'existe' }
    try {
      const args = ordenPerfil(comp.orden, c)
      paso.ordenes = [mostrarOrden(args)]
      const r = await guardia.lanzar({ args }, c.perfil)
      const f = r.codigo ? leerFallo(r, secretos) : undefined
      if (f) Object.assign(paso, { codigo: f.codigo || 'COMPROBACION_FALLA', valor: f.mensaje })
    } catch (e) { Object.assign(paso, { codigo: 'COMPROBACION_FALLA', valor: motivo((e as Error).message, secretos) }) }
    pasos.push(paso)
  }
  const dura = leerDuracion(tipo.dura)
  if (dura) pasos.push({ clave: 'caduca', valor: `en unas ${duracion(dura)}, contadas desde ahora` })
  a.actual = c.nombre
  a.contextos = { ...a.contextos, [c.nombre]: { ...c, cuenta, clase, conectado: new Date().toISOString() } }
  guardar(a)
  return pasos
}

async function leerContextos(region: string) {
  try {
    const a = archivo()
    return { a, ...await listar(a, region) }
  } catch (e) { throw e instanceof ErrorContextos ? new ErrorConexion(e.codigo, e.message) : e }
}

export async function prepararConexion(pedido?: string, region?: string) {
  prepararHogar()
  let h: ReturnType<typeof hogar>
  try { h = hogar() } catch (e) { throw new ErrorConexion('HOGAR_ROTO', (e as Error).message) }
  const { a, cs, actual, guardia } = await leerContextos(h.perfil.region ?? '')
  const nombre = pedido || actual?.nombre
  if (!nombre) throw new ErrorConexion('SIN_CONTEXTO', 'no hay contextos; di uno: nubeiro conectar <nombre>')
  const conocido = cs.find(c => c.nombre === nombre)
  if (!conocido && !Object.values(clases).some(c => si(c.pega))) throw new ErrorConexion('SIN_PROVEEDOR', 'ningún proveedor sabe conectar pegando credenciales')
  const c: Contexto = conocido ?? {
    nombre, proveedor: nombreProveedor, perfil: nombre, region: h.perfil.region ?? '', clase: '', origenRegion: 'perfil',
    origen: origenPerfiles, sinPerfil: false, esTemporal: true, esEmulador: guardia.esEmulador(nombre),
  }
  if (c.esEmulador || si(clases[c.clase]?.emulador)) throw new ErrorConexion('NO_SE_CONECTA', 'un emulador no se conecta: se arranca con «nubeiro emulador arrancar»', `contexto: ${nombre}`)
  const clase = clases[c.clase] || c.clase === 'sso' ? c.clase : Object.keys(clases).sort().find(k => si(clases[k].pega))
  if (!clase || !(clases[clase]?.inicia || si(clases[clase]?.pega))) throw new ErrorConexion('NO_SE_CONECTA', `la clase «${c.clase}» no se conecta pegando ni iniciando sesión`, `contexto: ${nombre}`)
  if (region) { c.region = region; c.origenRegion = 'tú' }
  return { nombre, clase, tipo: clases[clase], siempre: h.prefs.ver_ordenes === 'siempre',
    iniciar: (bloque?: string, terminal?: TerminalSesion) => conectarPerfil(c, clase, a, guardia, bloque, terminal) }
}

// Conecta otra vez un contexto cuya sesión caducó a mitad de una ejecución. Sin
// terminal no se puede pegar nada: se dice cómo seguir.
export async function reconectar(nombre: string, claro: string, cuenta = '') {
  const decir = (como: string) => console.log(`[..]   sesión   ${claro} en «${nombre}» · ${como}`)
  let e: Awaited<ReturnType<typeof prepararConexion>> | undefined
  try { e = await prepararConexion(nombre) }
  catch (error) { if (!(error instanceof ErrorConexion) || error.codigo !== 'NO_SE_CONECTA') return false }
  if (!e || (!e.tipo.inicia && !process.stdin.isTTY)) {
    decir(`conéctate con «nubeiro conectar ${nombre}» y sigue`)
    return false
  }
  decir(e.tipo.inicia ? 'inicia la sesión otra vez' : 'pega las credenciales otra vez')
  console.log(`nubeiro · conectar · ${e.nombre} · ${e.clase}`)
  if (!e.tipo.inicia && e.tipo.como) console.log(e.tipo.como)
  try {
    const pasos = await e.iniciar()
    mostrar(pasos, false)
    if (!pasos.some(p => p.clave === 'identidad' && !p.codigo)) return false
    mismaCuenta({ cuenta }, pasos.find(p => p.clave === 'cuenta')?.valor.replaceAll(' ', '') ?? '')
    return true
  } catch (error) {
    if (error instanceof OtraCuenta) { fallo('OTRA_CUENTA', error.message, `contexto: ${nombre}`, 1); return false }
    if (!(error instanceof ErrorConexion)) throw error
    fallo(error.codigo, error.message, error.detalle, 1)
    return false
  }
}

export async function conectar(args: string[]) {
  let razon = 'nubeiro conectar [nombre] [--region región] [--ordenes]'
  const opcion = argumentos(args, ['ordenes'], ['region'], texto => { razon = texto })
  if (!opcion) return fallo('OPCION_NO_VALE', razon)
  try {
    const e = await prepararConexion(opcion.sueltos[0], opcion.datos.get('region'))
    console.log(`nubeiro · conectar · ${e.nombre} · ${e.clase}`)
    if (!e.tipo.inicia && e.tipo.como) console.log(e.tipo.como)
    mostrar(await e.iniciar(), opcion.activas.has('ordenes') || e.siempre)
  } catch (e) {
    if (e instanceof ErrorConexion) return fallo(e.codigo, e.message, e.detalle, 1)
    throw e
  }
}
