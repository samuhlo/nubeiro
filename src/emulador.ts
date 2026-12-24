import { homedir } from 'node:os'
import { join } from 'node:path'
import serie from '../catalogo/aws/emulador.yaml'
import { isDeepStrictEqual } from 'node:util'
import { consultaIdentidad, emuladorCatalogo, nombreProveedor } from './catalogo'
import { revisarEmulador } from './comprobar-catalogo'
import { hayPrograma } from './lanzar'
import type { Aviso } from './validar'
import type { Mirada } from './doctor'
import proveedor from '../catalogo/aws/proveedor.yaml'
import { argumentos } from './argumentos'
import { archivo, cuentaCorta, existePerfil, guardar, Guardia, ordenIdentidad, ordenPerfil, sesion, valeEnEmulador } from './contextos'
import { mkdirSync, realpathSync, unlinkSync } from 'node:fs'
import { guardarPrivado, prepararHogar } from './configuracion'
import { estado } from './hogar'
import { lanzar, leerDuracion, leerFallo, mostrar, partir } from './orden'
import { fallo } from './plano'
import { motivo } from './conectar'

class FalloEmulador extends Error {
  constructor(readonly codigo: string, readonly detalle: string, razon: string) { super(razon) }
}

function resolver() {
  if (!emuladorCatalogo) return { error: new FalloEmulador('SIN_EMULADOR', '', 'el catálogo no tiene emulador de ninguna nube') }
  const { dato, ruta } = emuladorCatalogo
  const fallo = (razon: string) => ({ error: new FalloEmulador('CATALOGO_ROTO', 'archivo: ' + ruta.replace(homedir() + '/', '~/'), razon) })
  const avisos: Aviso[] = []
  revisarEmulador(avisos)
  if (avisos.length) return fallo(avisos[0].razon)
  if (dato.equipo !== serie.equipo) return fallo(`el emulador solo puede correr en ${serie.equipo}`)
  if (dato === serie) return { dato: serie }
  const { puerto, region, titulo, remoto, contenedor } = dato
  if (typeof region !== 'string' || !proveedor.regiones.includes(region) || typeof titulo !== 'string' || /[\x00-\x1f]/.test(titulo)) return fallo('región o título del emulador no válido')
  for (const memoria of [remoto.memoria, contenedor.memoria]) {
    if (memoria != null && !/^\d+[bkmg]?$/i.test(memoria)) return fallo('memoria del emulador no válida')
  }
  const siembra = (dato.siembra ?? []).map((s: object) => ({ titulo: '', origen: '', orden: '', ...s }))
  const propio = { perfil: serie.contexto, clase: serie.clase, region, esEmulador: true }
  for (const s of siembra) {
    if (/[\x00-\x1f]/.test(s.titulo + s.origen) || !valeEnEmulador(s.orden, propio)) return fallo(`la siembra «${s.titulo}» no puede salir en el emulador`)
  }
  const segura = {
    ...serie, puerto, region, titulo, siembra, salud: { ...serie.salud, espera: dato.salud.espera },
    remoto: { ...serie.remoto, memoria: remoto.memoria },
    contenedor: { ...serie.contenedor, reposo: contenedor.reposo, memoria: contenedor.memoria },
  }
  const escrito = (x: unknown) => JSON.parse(JSON.stringify(x))
  if (!isDeepStrictEqual(escrito({ ...dato, siembra }), escrito(segura))) return fallo('no se puede garantizar el aislamiento del emulador con esta definición propia')
  return { dato: segura }
}

const definicion = resolver()
const d = definicion.dato ?? serie
export const emuladorDisponible = definicion.dato

function equipo(home: string, sistema = '', uid = '', gid = '') {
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
    const usuario = Object.hasOwn(d.contenedor.usuario, sistema) ? d.contenedor.usuario[sistema] : ''
    return partir(plantilla).flatMap(x => x !== '{usuario}' ? [cambiar(x)] : usuario ? partir(usuario.replace('{uid}', uid).replace('{gid}', gid)) : [])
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
  const contexto = { perfil: d.contexto, region: d.region, esEmulador: true }
  for (const args of [...d.siembra.map((s: { orden: string }) => ordenPerfil(s.orden, contexto)), ordenIdentidad(contexto)]) {
    console.log('       $ ' + mostrar(args))
  }
}

interface Paso {
  clave: string
  valor: string
  origen: string
  orden: string
  nota?: boolean
}

function imprimir(pasos: Paso[], ver: boolean, ancho = Math.max(...pasos.map(p => p.clave.length))) {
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

async function guion(linea: string, entrada = '') {
  const camino = `export PATH=${d.remoto.camino}:$PATH`
  const bloque = entrada ? ` <<'NUBEIRO'\n${entrada.trimEnd()}\nNUBEIRO` : ''
  const r = await ejecutar(local(d.remoto.lanza), `${camino}\n${linea}${bloque}\n`)
  return { ...r, orden: `${r.orden} <<<${mostrar([camino + '; ' + linea])}` }
}

function sinEquipo(razon: string): never {
  throw new FalloEmulador('EQUIPO_NO_CONTESTA', `equipo: ${d.equipo}`, razon.split('\n').at(-1)!)
}

async function preparar() {
  const datos = await guion(d.remoto.como_es)
  if (datos.codigo) sinEquipo(datos.razon)
  const lineas = datos.salida.trim().split('\n')
  if (lineas.length < 5) sinEquipo(`no dice cómo es: contestó «${datos.salida.trim()}»`)
  const arquitectura = lineas[2] === 'x86_64' ? 'amd64' : lineas[2] === 'aarch64' ? 'arm64' : lineas[2]
  await comprobarProgramas()
  if (!Object.hasOwn(d.imagen.paquete, arquitectura)) throw new FalloEmulador('EMULADOR_NO_ARRANCA', 'paso: imagen', 'no hay paquete del emulador para un equipo ' + arquitectura)
  const remoto = equipo(lineas[0], lineas[1].toLowerCase(), lineas[3], lineas[4])
  return (plantilla: string, fichero?: string) => {
    const entrada = plantilla === d.imagen.construye ? d.imagen.dockerfile.replaceAll('{paquete}', d.imagen.paquete[arquitectura]) : ''
    return guion(mostrar(remoto(plantilla, fichero)), entrada)
  }
}

async function comprobarProgramas() {
  const c = d.contenedor
  const programas = new Set([d.imagen.hay, d.imagen.construye, c.corre, c.arranca, c.para, ...c.prepara, d.remoto.lee].map(o => partir(o)[0]))
  const r = await guion(`for p in ${[...programas].join(' ')}; do command -v "$p" >/dev/null || echo "$p"; done`)
  if (r.codigo) sinEquipo(r.razon)
  const falta = r.salida.trim().split('\n')[0]
  if (falta) throw new FalloEmulador('FALTA_PROGRAMA', `programa: ${falta}`, `«${falta}» no está instalado en ${d.equipo} y el emulador lo necesita`)
}

type Remoto = Awaited<ReturnType<typeof preparar>>
type Respuesta = Awaited<ReturnType<typeof ejecutar>>

async function consultar(alla: Remoto, corre: Respuesta): Promise<Paso[]> {
  if (!corre.salida.trim()) return [{ clave: 'emulador', origen, orden: corre.orden, valor: `parado en ${d.equipo} · arráncalo con ${comoArrancar}`, nota: true }]
  const nombre = await titulo(alla)
  const tunel = await ejecutar(local(d.remoto.tunel.esta))
  const salud = await comprobarSalud()
  const sano = salud.sano
  const s = hayPrograma(proveedor.programa) ? await sesion(c, new Guardia([c])) : undefined
  const situacion = s?.activa ? cuentaCorta(s.cuenta) : `${s?.estado ?? `desconocido · ${proveedor.programa} no está instalado`} · ponlo al día con ${comoArrancar}`
  return [
    { clave: 'emulador', origen, orden: corre.orden, valor: `en marcha · ${nombre}` },
    { clave: 'túnel', origen: partir(d.remoto.tunel.esta)[0], orden: tunel.orden, nota: !!tunel.codigo,
      valor: tunel.codigo ? `cerrado · se repone con ${comoArrancar}` : `abierto · ${direccion} → ${d.equipo}` },
    { clave: 'salud', origen: partir(d.salud.orden)[0], orden: salud.orden, nota: !sano,
      valor: `${sano ? d.salud.dice + ' ·' : 'no contesta en'} https://${direccion}` },
    { clave: 'contexto', origen: consultaIdentidad.origen, orden: s?.orden || mostrar(ordenIdentidad(c)), nota: !s?.activa,
      valor: [c.nombre, c.region, situacion].filter(Boolean).join(' · ') },
  ]
}

const direccion = `127.0.0.1:${d.puerto}`
const c = { nombre: d.contexto, perfil: d.contexto, proveedor: nombreProveedor, region: d.region, clase: d.clase,
  origenRegion: 'catálogo', origen: 'catálogo', sinPerfil: false, esTemporal: false, esEmulador: true }
const ancho = Math.max(...['emulador', 'contexto', ...d.siembra.map((s: { titulo: string }) => s.titulo)].map(k => k.length))

async function titulo(alla: Remoto) {
  const v = await alla(d.imagen.version.orden)
  const version = !v.codigo && new RegExp(d.imagen.version.patron).exec(v.salida + v.error)?.[1]
  return `${d.titulo}${version ? ' ' + version : ''} · en ${d.equipo}`
}

async function comprobarSalud() {
  const r = await ejecutar(local(d.salud.orden), undefined, { NO_PROXY: '*', no_proxy: '*', CURL_HOME: '/dev/null', XDG_CONFIG_HOME: '/dev/null', HOME: '/dev/null' })
  return { orden: r.orden, sano: !r.codigo && r.salida.trim() === d.salud.dice }
}

function sinPerfil(razon: string): never {
  throw new FalloEmulador('EMULADOR_SIN_PERFIL', 'paso: perfil', razon)
}

function contextosCompatibles() {
  const a = archivo()
  const previo = a.contextos?.[c.nombre]
  if (previo && (previo.perfil !== c.perfil || previo.clase !== c.clase || previo.proveedor !== c.proveedor)) sinPerfil(`ya hay otro contexto «${c.nombre}»`)
  return a
}

async function protegerPerfil() {
  contextosCompatibles()
  let existe: boolean
  try { existe = await existePerfil(c.perfil) }
  catch { sinPerfil('no se pueden listar los perfiles') }
  if (existe && !await new Guardia([c]).permite(c.perfil)) {
    sinPerfil(`ya hay un perfil «${c.perfil}» que no es de un emulador y nubeiro no lo pisa; bórralo o renómbralo en ${d.perfil.donde}`)
  }
}

async function traer(alla: Remoto) {
  const datos = new Map<string, string>()
  for (const nombre of d.remoto.trae) {
    const r = await alla(d.remoto.lee, nombre)
    if (r.codigo || !r.salida) return
    datos.set(join(local.ficheros, nombre), r.salida)
  }
  prepararCarpeta()
  for (const [ruta, contenido] of datos) guardarPrivado(ruta, contenido)
  return datos.get(local(d.perfil.credenciales)[0])
}

function prepararCarpeta() {
  const base = realpathSync(homedir())
  let dir = base
  for (const parte of local.ficheros.slice(homedir().length).split('/').filter(Boolean)) {
    dir = join(dir, parte)
    try { mkdirSync(dir, { mode: 0o700 }) }
    catch (e) { if ((e as NodeJS.ErrnoException).code !== 'EEXIST') throw e }
    if (realpathSync(dir) !== dir) sinPerfil('la carpeta del emulador es un enlace')
  }
}

async function escribirPerfil(texto: string) {
  const valores = new Map<string, string>()
  for (const linea of texto.split('\n')) {
    const pos = linea.indexOf('=')
    if (pos > 0) valores.set(linea.slice(0, pos).trim(), linea.slice(pos + 1).trim())
  }
  const secretos = new Map<string, string>()
  for (const { nombre } of d.perfil.claves) {
    const valor = valores.get(nombre)
    if (!valor) sinPerfil(`falta «${nombre}» en ${local(d.perfil.credenciales)[0]}`)
    secretos.set(`{${nombre}}`, valor)
  }
  const ocultar = (texto: string) => motivo(texto, [...secretos.values()].sort((a, b) => b.length - a.length))
  const ordenes = []
  for (const plantilla of d.perfil.escribe) {
    const partes = partir(plantilla), visibles = local(plantilla)
    const args = visibles.map((v, i) => secretos.get(partes[i]) ?? v)
    ordenes.push(mostrar(visibles.map((v, i) => secretos.has(partes[i]) ? '<oculto>' : v)))
    const r = await ejecutar(args)
    if (r.codigo) sinPerfil(ocultar(r.razon))
  }
  const paso = { clave: 'perfil', origen: d.perfil.donde, valor: `claves y certificado de este arranque en «${c.perfil}»`, orden: ordenes.join('\n') }
  return { paso, ocultar }
}

interface Avisos {
  hecho: (paso: Paso) => void
  progreso: (clave: string, texto: string) => void
}

async function crear(alla: Remoto, reconstruir: boolean, { hecho, progreso }: Avisos) {
  const imagen = d.imagen
  const previa = await alla(imagen.hay)
  const construir = reconstruir || !!previa.codigo
  if (construir) {
    progreso('imagen', `construyendo ${imagen.nombre} en ${d.equipo}: baja el paquete y tarda un minuto`)
    const r = await alla(imagen.construye)
    if (r.codigo) throw new FalloEmulador('EMULADOR_NO_SE_CONSTRUYE', 'paso: imagen', r.razon.split('\n').at(-1)!)
    previa.orden += '\n' + r.orden
  }
  hecho({ clave: 'imagen', origen: partir(imagen.construye)[0], orden: previa.orden, valor: imagen.nombre + (construir ? ' · construida' : ' · ya construida') })
  const ordenes = []
  for (const plantilla of [...d.contenedor.prepara, d.contenedor.arranca]) {
    const r = await alla(plantilla)
    if (r.codigo) throw new FalloEmulador('EMULADOR_NO_ARRANCA', 'paso: emulador', r.razon)
    ordenes.push(r.orden)
  }
  hecho({ clave: 'emulador', valor: `en marcha · ${await titulo(alla)}`, origen, orden: ordenes.join('\n') })
}

async function abrirTunel(alla: Remoto, propio: boolean): Promise<Paso> {
  const tunel = await ejecutar(local(d.remoto.tunel.esta))
  if (tunel.codigo) {
    const r = await ejecutar(local(d.remoto.tunel.abre))
    if (r.codigo) {
      let razon = r.razon.split('\n')[0]
      if (propio) {
        const parada = await alla(d.contenedor.para)
        razon += parada.codigo ? '; no se ha podido parar: ' + parada.razon : '; el emulador se ha parado'
      }
      throw new FalloEmulador('TUNEL_NO_ABRE', 'paso: túnel', razon)
    }
    tunel.orden += '\n' + r.orden
  }
  return { clave: 'túnel', origen: partir(d.remoto.tunel.abre)[0], valor: `${tunel.codigo ? '' : 'ya estaba '}abierto · ${direccion} → ${d.equipo}`, orden: tunel.orden }
}

async function esperar(alla: Remoto, propio: boolean, progreso: Avisos['progreso']) {
  const espera = String(d.salud.espera ?? ''), ms = espera.startsWith('-') ? 0 : leerDuracion(espera)
  const segundos = (ms || 30_000) / 1000
  let claves: string | undefined
  for (let ms = 0; ; ms += 500) {
    if (ms === 500) progreso('salud', 'esperando a que conteste')
    claves ??= await traer(alla)
    if (claves) {
      const salud = await comprobarSalud()
      if (salud.sano) return { claves, salud }
    }
    if (ms >= segundos * 1000) break
    await Bun.sleep(500)
  }
  let razon = `no contestó en ${Math.trunc(segundos)} s`
  if (propio) {
    const registro = await alla(d.contenedor.registro)
    const ultima = (registro.salida + registro.error).trim().split('\n').at(-1)
    if (ultima) razon += ': ' + ultima
    const parada = await alla(d.contenedor.para)
    if (parada.codigo) razon += '; no se ha podido parar: ' + parada.razon
    else {
      await cerrarTunel()
      razon += '; se ha parado'
    }
  }
  throw new FalloEmulador('EMULADOR_NO_CONTESTA', 'paso: salud', razon)
}

async function arrancar(alla: Remoto, corre: Respuesta, avisos: Avisos, reconstruir: boolean) {
  const { hecho, progreso } = avisos
  prepararCarpeta()
  if (!process.env.XDG_RUNTIME_DIR) mkdirSync(estado, { recursive: true, mode: 0o700 })
  const propio = !corre.salida.trim()
  if (propio) await crear(alla, reconstruir, avisos)
  else hecho({ clave: 'emulador', valor: `ya estaba en marcha · ${await titulo(alla)}`, origen, orden: corre.orden })
  hecho(await abrirTunel(alla, propio))
  const { claves, salud } = await esperar(alla, propio, progreso)
  hecho({ clave: 'salud', valor: `${d.salud.dice} · https://${direccion}`, origen: partir(d.salud.orden)[0], orden: salud.orden })
  const { paso, ocultar } = await escribirPerfil(claves)
  hecho(paso)
  const guardia = new Guardia([c])
  if (propio) for (const s of d.siembra) {
    const args = ordenPerfil(partir(s.orden), c)
    try {
      const r = await guardia.lanzar({ args }, c.perfil)
      if (r.codigo) {
        const { claro, codigo } = leerFallo(r)
        throw new Error([claro, codigo].filter(Boolean).join(' · '))
      }
    } catch (e) {
      const razon = (e as Error).message
      if (razon === 'sin endpoint') sinPerfil(razon)
      throw new FalloEmulador('EMULADOR_SIN_SEMBRAR', 'paso: ' + s.titulo, ocultar(razon))
    }
    hecho({ clave: s.titulo, valor: 'creado', origen: s.origen, orden: mostrar(args) })
  }
  const s = await sesion(c, guardia)
  if (!s.activa) throw new FalloEmulador('EMULADOR_SIN_PERFIL', 'paso: contexto', 'arrancado, pero su perfil no vale: ' + ocultar(s.motivo || s.estado))
  hecho({ clave: 'contexto', origen: consultaIdentidad.origen, orden: s.orden, valor: [c.nombre, c.region, cuentaCorta(s.cuenta)].filter(Boolean).join(' · ') })
  prepararHogar()
  const a = contextosCompatibles()
  guardar({ ...a, contextos: { ...a.contextos, [c.nombre]: { ...c, cuenta: s.cuenta } } })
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
  return [
    { clave: 'emulador', origen, orden, nota: !activo, valor: activo ? 'parado · lo que había creado ya no está' : 'ya estaba parado' },
    await cerrarTunel(),
  ]
}

async function cerrarTunel(): Promise<Paso> {
  retirarFicheros()
  const tunel = await ejecutar(local(d.remoto.tunel.esta))
  if (!tunel.codigo) {
    const cierre = await ejecutar(local(d.remoto.tunel.cierra))
    if (cierre.codigo) throw new FalloEmulador('EMULADOR_NO_PARA', 'paso: túnel', cierre.razon)
    tunel.orden += '\n' + cierre.orden
  }
  return { clave: 'túnel', origen: partir(d.remoto.tunel.cierra)[0], orden: tunel.orden, nota: !!tunel.codigo, valor: tunel.codigo ? 'ya estaba cerrado' : 'cerrado' }
}

async function mirar(alla: Remoto) {
  const corre = await alla(d.contenedor.corre)
  if (corre.codigo) throw new FalloEmulador('EMULADOR_NO_SE_MIRA', 'paso: emulador', corre.razon)
  return corre
}

function exigirLocales() {
  for (const orden of [d.remoto.lanza, d.remoto.tunel.abre, d.salud.orden]) {
    const [programa] = partir(orden)
    if (!hayPrograma(programa)) throw new FalloEmulador('FALTA_PROGRAMA', `programa: ${programa}`, `«${programa}» no está instalado y el emulador lo necesita`)
  }
}

export async function manejarEmulador(nombre: string, accion: 'arrancar' | 'vaciar' | 'parar' | 'estado', avisos: Avisos, reconstruir = false) {
  if (definicion.error) throw definicion.error
  if (nombre !== d.contexto) throw new Error(`«${nombre}» no es el emulador`)
  exigirLocales()
  const alla = await preparar()
  if (accion === 'vaciar') {
    for (const paso of await parar(alla, await mirar(alla))) avisos.hecho(paso)
    await comprobarProgramas()
  }
  if (accion === 'arrancar' || accion === 'vaciar') {
    await protegerPerfil()
    return arrancar(alla, await mirar(alla), avisos, reconstruir)
  }
  const corre = await mirar(alla)
  const pasos = accion === 'parar' ? await parar(alla, corre) : await consultar(alla, corre)
  for (const paso of pasos) avisos.hecho(paso)
}

// Si se puede arrancar, sin arrancarlo; nada si nunca se ha usado.
export async function doctorEmulador(): Promise<Mirada | undefined> {
  try {
    if (definicion.error) return
    const g = archivo().contextos?.[c.nombre]
    if (g?.perfil !== c.perfil || g?.clase !== c.clase) return
  } catch { return }
  const fila = { clave: 'emulador', valor: '', origen, sabe: true }
  try {
    exigirLocales()
    const alla = await preparar()
    if ((await alla(d.imagen.hay)).codigo) return { ...fila, valor: `${d.titulo} · imagen sin construir: se hace al arrancar` }
    return { ...fila, valor: `${await titulo(alla)} · imagen ${d.imagen.nombre}` }
  } catch (e) { return { ...fila, codigo: e instanceof FalloEmulador ? e.codigo : 'EMULADOR_NO_SE_MIRA', razon: (e as Error).message } }
}

export async function emulador(args: string[]) {
  let razon = 'opción no válida'
  const op = argumentos(args, ['en-seco', 'ordenes', 'reconstruir'], [], r => { razon = r })
  if (!op) return fallo('OPCION_NO_VALE', razon)
  const accion = op.sueltos[0] ?? 'estado'
  if (op.sueltos.length > 1 || (accion !== 'estado' && accion !== 'arrancar' && accion !== 'parar' && accion !== 'vaciar')) return fallo('ORDEN_NO_VALE', 'nubeiro emulador [estado|arrancar|parar|vaciar]')
  if (definicion.error) {
    const e = definicion.error
    return fallo(e.codigo, e.message, e.detalle, 1)
  }
  console.log(`nubeiro · emulador · ${accion === 'estado' ? '' : accion + ' · '}${d.equipo}`)
  if (op.activas.has('en-seco')) {
    console.log('en seco · no se lanza nada')
    return plan(accion)
  }
  const ver = op.activas.has('ordenes')
  const arranque = accion === 'arrancar' || accion === 'vaciar'
  const pasos: Paso[] = []
  try {
    await manejarEmulador(d.contexto, accion, {
      hecho: p => arranque ? imprimir([p], ver, ancho) : pasos.push(p),
      progreso: (clave, texto) => console.log(`[..]   ${clave.padEnd(ancho)}   ${texto}`),
    }, op.activas.has('reconstruir'))
    if (arranque) console.log(`trabaja ahí con «nubeiro contexto ${c.nombre}», o añade «--contexto ${c.nombre}» a una orden`)
    else imprimir(pasos, ver)
  } catch (e) {
    if (e instanceof FalloEmulador) return fallo(e.codigo, e.message, e.detalle, 1)
    return fallo('EMULADOR_NO_SE_MIRA', (e as Error).message, 'paso: emulador', 1)
  }
}
