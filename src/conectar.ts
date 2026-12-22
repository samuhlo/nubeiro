import proveedor from '../catalogo/aws/proveedor.yaml'
import { argumentos } from './argumentos'
import { archivo, clases, guardar, listar, ordenPerfil, si, type Contexto } from './contextos'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { fallo } from './plano'
import { lanzar } from './lanzar'

const cfg = proveedor.contextos.conectar
const claves: { nombre: string; muestra?: number }[] = cfg.claves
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
          const campo = claves.find(k => k.nombre === linea.split('=', 1)[0].trim())
          const valor = linea.slice(linea.indexOf('=') + 1).trim()
          if (campo) console.log(`│ ${campo.nombre}=${valor.slice(0, campo.muestra ?? 0)}············`)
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
  let texto = error.trim()
  for (const secreto of secretos) texto = texto.replaceAll(secreto, '<oculto>')
  return texto.replace(/[\r\n]+/g, ' ')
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

async function conectarPerfil(c: Contexto, clase: string, a: ReturnType<typeof archivo>, bloque?: string, terminal?: TerminalSesion): Promise<PasoConexion[]> {
  const tipo = clases[clase]
  const pasos: PasoConexion[] = []
  const secretos: string[] = []
  if (tipo.inicia) {
    const args = tipo.inicia.split(/\s+/).map(v => v === '{perfil}' ? c.perfil : v)
    const orden = args.join(' ')
    await terminal?.suspend()
    let codigo: number
    try { codigo = await Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' }).exited }
    finally { await terminal?.resume() }
    if (codigo) return [{ clave: 'sesión', codigo: 'SESION_NO_INICIADA', valor: `«${orden}» terminó con salida ${codigo}`, ordenes: [orden] }]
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
    for (const orden of cfg.escribe as string[]) {
      const plantilla = orden.split(/\s+/)
      const args = plantilla.map(v => {
        if (v === '{perfil}') return c.perfil
        if (v === '{region}') return c.region
        return /^\{[^}]+\}$/.test(v) ? valores.get(v.slice(1, -1)) ?? v : v
      })
      ordenes.push(plantilla.map((v, i) => valores.has(v.slice(1, -1)) ? "'<oculto>'" : args[i]).join(' '))
      const r = await lanzar({ args })
      if (r.codigo) return [{ clave: 'credenciales', codigo: 'CREDENCIALES_NO_GUARDADAS', valor: motivo(r.error, secretos), ordenes }]
    }
    pasos.push({ clave: 'credenciales', valor: `guardadas en el perfil «${c.perfil}»`, origen: cfg.donde, ordenes })
  }
  const quien = proveedor.quien_soy
  const args = ordenPerfil(quien.orden, c)
  const r = await lanzar({ args })
  const ordenes = [args.join(' ')]
  if (r.codigo) return [...pasos, { clave: 'identidad', codigo: 'CREDENCIALES_NO_VALEN', valor: motivo(r.error, secretos), ordenes }]
  const respuesta = JSON.parse(r.salida)
  const id = String(respuesta[quien.identidad] ?? ''), cuenta = String(respuesta[quien.cuenta] ?? '')
  const identidad = id.match(new RegExp(quien.corta))?.[1] ?? id
  pasos.push({ clave: 'identidad', valor: identidad, origen: quien.origen, ordenes },
    { clave: 'cuenta', valor: cuenta.match(/.{1,4}/g)?.join(' ') ?? '', origen: quien.origen },
    { clave: 'región', valor: c.region, origen: c.origenRegion })
  for (const comp of tipo.comprueba ?? []) {
    const orden = ordenPerfil(comp.orden, c)
    const res = await lanzar({ args: orden })
    const codigo = res.codigo ? res.error.match(new RegExp(proveedor.errores.forma))?.[1] ?? 'COMPROBACION_FALLA' : undefined
    pasos.push({ codigo, clave: comp.titulo, origen: comp.origen, valor: codigo ? motivo(res.error, secretos) : 'existe', ordenes: [orden.join(' ')] })
  }
  if (tipo.dura) pasos.push({ clave: 'caduca', valor: `en unas ${tipo.dura.replace('h', ' h')}, contadas desde ahora` })
  a.actual = c.nombre
  a.contextos = { ...a.contextos, [c.nombre]: { ...c, cuenta, clase, conectado: new Date().toISOString() } }
  guardar(a)
  return pasos
}

export async function prepararConexion(pedido?: string, region?: string) {
  prepararHogar()
  const h = hogar(), a = archivo()
  if (!Bun.which(proveedor.programa)) throw new ErrorConexion('CONTEXTOS_ROTOS', `${proveedor.proveedor}: no se pueden listar los perfiles: ${proveedor.programa}: programa no encontrado`)
  const { cs, actual } = await listar(a, h.perfil.region ?? '')
  const nombre = pedido || actual?.nombre
  if (!nombre) throw new ErrorConexion('SIN_CONTEXTO', 'no hay contextos; di uno: nubeiro conectar <nombre>')
  const c: Contexto = cs.find(c => c.nombre === nombre) ?? {
    nombre, proveedor: proveedor.proveedor, perfil: nombre, region: h.perfil.region ?? '', clase: '', origenRegion: 'perfil',
    origen: proveedor.contextos.donde, sinPerfil: false, esTemporal: true,
  }
  if (cs.some(v => v.perfil === c.perfil && si(clases[v.clase]?.emulador))) throw new ErrorConexion('NO_SE_CONECTA', 'un emulador no se conecta: se arranca con «nubeiro emulador arrancar»', `contexto: ${nombre}`)
  const clase = clases[c.clase] ? c.clase : Object.keys(clases).sort().find(k => si(clases[k].pega))
  if (!clase || !(clases[clase].inicia || si(clases[clase].pega))) throw new ErrorConexion('NO_SE_CONECTA', `la clase «${c.clase}» no se conecta pegando ni iniciando sesión`, `contexto: ${nombre}`)
  if (region) { c.region = region; c.origenRegion = 'tú' }
  return { nombre, clase, tipo: clases[clase], siempre: h.prefs.ver_ordenes === 'siempre',
    iniciar: (bloque?: string, terminal?: TerminalSesion) => conectarPerfil(c, clase, a, bloque, terminal) }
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
