import { homedir } from 'node:os'
import { join } from 'node:path'
import d from '../catalogo/aws/emulador.yaml'
import proveedor from '../catalogo/aws/proveedor.yaml'
import { argumentos } from './argumentos'
import { Guardia, ordenPerfil, sesion } from './contextos'
import { lanzar } from './lanzar'
import { realpathSync, unlinkSync } from 'node:fs'
import { estado } from './hogar'
import { partir } from './motores'
import { fallo } from './plano'

function mostrar(args: string[]) {
  return args.map(a => /^[A-Za-z0-9_@%+=:,./-]+$/.test(a) ? a : "'" + a.replaceAll("'", "'\\''") + "'").join(' ')
}

function equipo(home: string) {
  const valores: Record<string, string> = {
    home, puerto: String(d.puerto), imagen: d.imagen.nombre, contenedor: d.contenedor.nombre,
    memoria: d.remoto.memoria || d.contenedor.memoria, reposo: String(d.contenedor.reposo),
    perfil: d.contexto, region: d.region, equipo: d.equipo,
    zocalo: join(process.env.XDG_RUNTIME_DIR || estado, `nubeiro-emulador-${d.puerto}.sock`),
  }
  const cambiar = (texto: string) => texto.replace(/\{(\w+)\}/g, (original, k) => valores[k] ?? original)
  valores.carpeta = cambiar(d.carpeta)
  valores.ficheros = cambiar(d.ficheros)
  for (const k of d.perfil.claves) valores[k.nombre] = '<la de este arranque>'
  function orden(plantilla: string, fichero?: string) {
    if (fichero) valores.fichero = join(valores.ficheros, fichero)
    return partir(plantilla).filter(x => x !== '{usuario}').map(cambiar)
  }
  return Object.assign(orden, { ficheros: valores.ficheros })
}

function plan(accion: string) {
  const local = equipo(homedir()), remoto = equipo('~')
  const aqui = (orden: string) => console.log('       $ ' + mostrar(local(orden)))
  const alli = (orden: string, fichero?: string) => console.log(`       $ ${mostrar(remoto(orden, fichero))}   # en ${d.equipo}`)
  if (accion === 'parar' || accion === 'vaciar') {
    alli(d.contenedor.para)
    aqui(d.remoto.tunel.cierra)
  }
  if (accion !== 'arrancar' && accion !== 'vaciar') return
  alli(d.imagen.hay)
  alli(d.imagen.construye)
  for (const orden of d.contenedor.prepara) alli(orden)
  alli(d.contenedor.arranca)
  aqui(d.remoto.tunel.abre)
  for (const fichero of d.remoto.trae) alli(d.remoto.lee, fichero)
  aqui(d.salud.orden)
  for (const orden of d.perfil.escribe) aqui(orden)
  for (const { orden } of [...d.siembra, proveedor.quien_soy]) {
    console.log('       $ ' + mostrar(ordenPerfil(partir(orden), { perfil: d.contexto, region: d.region })))
  }
}

interface Paso {
  clave: string
  valor: string
  origen: string
  orden: string
  nota?: boolean
}

class FalloEmulador extends Error {
  constructor(readonly codigo: string, readonly detalle: string, razon: string) { super(razon) }
}

function imprimir(pasos: Paso[], ver: boolean) {
  const ancho = Math.max(...pasos.map(p => p.clave.length))
  const largo = Math.max(...pasos.map(p => p.valor.length))
  for (const p of pasos) {
    console.log(`${p.nota ? '[--]' : '[ok]'}   ${p.clave.padEnd(ancho)}   ${p.valor.padEnd(largo)}   [${p.origen}]`)
    if (ver && p.orden) for (const orden of p.orden.split('\n')) console.log('       $ ' + orden)
  }
}

const local = equipo(homedir())
const origen = partir(d.contenedor.corre)[0]
const comoArrancar = '«nubeiro emulador arrancar»'

async function ejecutar(args: string[], entrada?: string, entorno?: Record<string, string>) {
  const orden = mostrar(args)
  try {
    const r = await lanzar({ args, entrada, entorno })
    return { ...r, orden, razon: r.error.trim() || `salida ${r.codigo} sin mensaje` }
  } catch (e) {
    const razon = (e as Error).message
    return { codigo: -1, orden, razon, error: razon, salida: '' }
  }
}

async function guion(linea: string) {
  const camino = `export PATH=${d.remoto.camino}:$PATH`
  const r = await ejecutar(local(d.remoto.lanza), `${camino}\n${linea}\n`)
  return { ...r, orden: `${r.orden} <<<${mostrar([camino + '; ' + linea])}` }
}

async function preparar() {
  function sinEquipo(razon: string): never {
    throw new FalloEmulador('EQUIPO_NO_CONTESTA', `equipo: ${d.equipo}`, razon.split('\n').at(-1)!)
  }
  const datos = await guion(d.remoto.como_es)
  if (datos.codigo) sinEquipo(datos.razon)
  const lineas = datos.salida.trim().split('\n')
  if (lineas.length < 5) sinEquipo(`no dice cómo es: contestó «${datos.salida.trim()}»`)
  const arquitectura = lineas[2] === 'x86_64' ? 'amd64' : lineas[2] === 'aarch64' ? 'arm64' : lineas[2]
  const c = d.contenedor
  const programas = new Set([d.imagen.hay, d.imagen.construye, c.corre, c.arranca, c.para, ...c.prepara, d.remoto.lee].map(o => partir(o)[0]))
  const r = await guion(`for p in ${[...programas].join(' ')}; do command -v "$p" >/dev/null || echo "$p"; done`)
  if (r.codigo) sinEquipo(r.razon)
  const falta = r.salida.trim().split('\n')[0]
  if (falta) throw new FalloEmulador('FALTA_PROGRAMA', `programa: ${falta}`, `«${falta}» no está instalado en ${d.equipo} y el emulador lo necesita`)
  if (!Object.hasOwn(d.imagen.paquete, arquitectura)) throw new FalloEmulador('EMULADOR_NO_ARRANCA', 'paso: imagen', 'no hay paquete del emulador para un equipo ' + arquitectura)
  const remoto = equipo(lineas[0])
  return (plantilla: string) => guion(mostrar(remoto(plantilla)))
}

type Remoto = Awaited<ReturnType<typeof preparar>>
type Respuesta = Awaited<ReturnType<typeof ejecutar>>

async function consultar(alla: Remoto, corre: Respuesta): Promise<Paso[]> {
  if (!corre.salida.trim()) return [{ clave: 'emulador', origen, orden: corre.orden, valor: `parado en ${d.equipo} · arráncalo con ${comoArrancar}`, nota: true }]
  const v = await alla(d.imagen.version.orden)
  const version = !v.codigo && new RegExp(d.imagen.version.patron).exec(v.salida + v.error)?.[1]
  const tunel = await ejecutar(local(d.remoto.tunel.esta))
  const salud = await ejecutar(local(d.salud.orden), undefined, { NO_PROXY: '*', no_proxy: '*', CURL_HOME: '/dev/null', XDG_CONFIG_HOME: '/dev/null', HOME: '/dev/null' })
  const sano = !salud.codigo && salud.salida.trim() === d.salud.dice
  const direccion = `127.0.0.1:${d.puerto}`
  const c = { nombre: d.contexto, perfil: d.contexto, proveedor: proveedor.proveedor, region: d.region, clase: d.clase,
    origenRegion: 'catálogo', origen: 'catálogo', sinPerfil: false, esTemporal: false }
  const detalle = { cuenta: '', orden: mostrar(ordenPerfil(proveedor.quien_soy.orden, c)), motivo: '' }
  const estado = Bun.which(proveedor.programa) ? await sesion(c, new Guardia([c]), detalle) : 'desconocido'
  const cuenta = detalle.cuenta.length > 8 ? detalle.cuenta.slice(0, 4) + '…' + detalle.cuenta.slice(-4) : detalle.cuenta
  const nota = estado !== 'en marcha'
  const situacion = nota ? [estado, detalle.motivo, 'ponlo al día con ' + comoArrancar].filter(Boolean).join(' · ') : cuenta
  return [
    { clave: 'emulador', origen, orden: corre.orden, valor: `en marcha · ${d.titulo}${version ? ' ' + version : ''} · en ${d.equipo}` },
    { clave: 'túnel', origen: partir(d.remoto.tunel.esta)[0], orden: tunel.orden, nota: !!tunel.codigo,
      valor: tunel.codigo ? `cerrado · se repone con ${comoArrancar}` : `abierto · ${direccion} → ${d.equipo}` },
    { clave: 'salud', origen: partir(d.salud.orden)[0], orden: salud.orden, nota: !sano,
      valor: `${sano ? d.salud.dice + ' ·' : 'no contesta en'} https://${direccion}` },
    { clave: 'contexto', origen: proveedor.quien_soy.origen, orden: detalle.orden, nota,
      valor: [c.nombre, c.region, situacion].filter(Boolean).join(' · ') },
  ]
}

function retirarFicheros() {
  const base = realpathSync(homedir())
  const dir = local.ficheros
  try {
    if (realpathSync(dir) !== join(base, dir.slice(homedir().length))) throw new Error('la carpeta del emulador es un enlace')
    for (const nombre of d.remoto.trae) {
      try { unlinkSync(join(dir, nombre)) }
      catch (e) { if ((e as NodeJS.ErrnoException).code !== 'ENOENT') throw e }
    }
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code !== 'ENOENT') throw new FalloEmulador('EMULADOR_NO_PARA', 'paso: túnel', (e as Error).message)
  }
}

async function parar(alla: Remoto, corre: Respuesta): Promise<Paso[]> {
  const activo = !!corre.salida.trim()
  let orden = corre.orden
  if (activo) {
    const r = await alla(d.contenedor.para)
    if (r.codigo) throw new FalloEmulador('EMULADOR_NO_PARA', 'paso: emulador', r.razon)
    orden = r.orden
    for (let i = 0; i < 20 && d.contenedor.queda; i++) {
      const queda = await alla(d.contenedor.queda)
      if (queda.codigo || !queda.salida.trim()) break
      await Bun.sleep(500)
    }
  }
  retirarFicheros()
  const tunel = await ejecutar(local(d.remoto.tunel.esta))
  if (!tunel.codigo) {
    const cierre = await ejecutar(local(d.remoto.tunel.cierra))
    if (cierre.codigo) throw new FalloEmulador('EMULADOR_NO_PARA', 'paso: túnel', cierre.razon)
    tunel.orden += '\n' + cierre.orden
  }
  return [
    { clave: 'emulador', origen, orden, nota: !activo, valor: activo ? 'parado · lo que había creado ya no está' : 'ya estaba parado' },
    { clave: 'túnel', origen: partir(d.remoto.tunel.cierra)[0], orden: tunel.orden, nota: !!tunel.codigo, valor: tunel.codigo ? 'ya estaba cerrado' : 'cerrado' },
  ]
}

export async function emulador(args: string[]) {
  let razon = 'opción no válida'
  const op = argumentos(args, ['en-seco', 'ordenes', 'reconstruir'], [], r => { razon = r })
  if (!op) return fallo('OPCION_NO_VALE', razon)
  const accion = op.sueltos[0] ?? 'estado'
  if (op.sueltos.length > 1 || !['estado', 'arrancar', 'parar', 'vaciar'].includes(accion)) return fallo('ORDEN_NO_VALE', 'nubeiro emulador [estado|arrancar|parar|vaciar]')
  console.log(`nubeiro · emulador · ${accion === 'estado' ? '' : accion + ' · '}${d.equipo}`)
  if (op.activas.has('en-seco')) {
    console.log('en seco · no se lanza nada')
    return plan(accion)
  }
  for (const orden of [d.remoto.lanza, d.remoto.tunel.abre, d.salud.orden]) {
    const [programa] = partir(orden)
    if (!Bun.which(programa)) return fallo('FALTA_PROGRAMA', `«${programa}» no está instalado y el emulador lo necesita`, `programa: ${programa}`, 1)
  }
  if (accion === 'arrancar' || accion === 'vaciar') return fallo('ORDEN_NO_VALE', 'esta versión de desarrollo solo admite el arranque en seco')
  try {
    const alla = await preparar()
    const corre = await alla(d.contenedor.corre)
    if (corre.codigo) throw new FalloEmulador('EMULADOR_NO_SE_MIRA', 'paso: emulador', corre.razon)
    const pasos = accion === 'parar' ? await parar(alla, corre) : await consultar(alla, corre)
    imprimir(pasos, op.activas.has('ordenes'))
  } catch (e) {
    if (e instanceof FalloEmulador) return fallo(e.codigo, e.message, e.detalle, 1)
    return fallo('EMULADOR_NO_SE_MIRA', (e as Error).message, 'paso: emulador', 1)
  }
}
