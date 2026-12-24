// =============================================================================
// [CORE] ENTREGAS
// Qué versiones hay publicadas, cuál toca y cómo se cambia la que está en uso. Planear
// solo mira; aplicar baja la versión, comprueba su SHA-256 y que arranca, y solo entonces
// cambia el enlace.
//
//   <raíz>/versiones/<versión>/nubeiro   una carpeta por versión guardada
//   <raíz>/instalacion.json              versión en uso, canal y la anterior
//   <enlaces>/nubeiro                    enlace a la versión en uso
//
// Se guardan la versión en uso y la anterior, para poder volver. Los dos primeros los lee
// también la versión en Go: su forma no cambia.
// =============================================================================

import { createHash } from 'node:crypto'
import { chmodSync, closeSync, existsSync, lstatSync, mkdirSync, mkdtempSync, openSync, readdirSync, readFileSync, readlinkSync, renameSync, rmSync, symlinkSync, unlinkSync, writeFileSync, writeSync } from 'node:fs'
import { basename, dirname, isAbsolute, join, relative } from 'node:path'
import { ErrorOpcion } from './error-opcion'
import { enlaces, raiz } from './hogar'
import { lanzar } from './lanzar'
import { version as esta } from './version'
import { dentro } from './zip'

export const repositorio = 'samuhlo/nubeiro'
export const plataforma = `${process.platform}-${process.arch === 'x64' ? 'amd64' : process.arch}`
export const enlace = join(enlaces, 'nubeiro')
const versiones = join(raiz, 'versiones'), archivoEstado = join(raiz, 'instalacion.json')
const binario = (version: string) => join(versiones, version, 'nubeiro')

export function falla(codigo: string, razon: string): never { throw new ErrorOpcion(codigo, razon, '', 1) }

// -----------------------------------------------------------------------------
// VERSIONES Y CANALES
// SemVer de tres números. Las que llevan sufijo (alpha, rc) son de preview.
// -----------------------------------------------------------------------------

export type Canal = 'preview' | 'estable'
export interface Version { texto: string; numeros: number[]; previa: string[]; construida: boolean }

export function leerCanal(texto: string): Canal {
  if (texto === 'preview' || texto === 'estable') return texto
  throw new ErrorOpcion('OPCION_NO_VALE', `el canal es «preview» o «estable», no «${texto}»`, '', 2)
}

export function leerVersion(texto: string): Version | undefined {
  const m = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-([\dA-Za-z-]+(?:\.[\dA-Za-z-]+)*))?(\+[\dA-Za-z.-]+)?$/.exec(texto)
  return m ? { texto, numeros: m.slice(1, 4).map(Number), previa: m[4]?.split('.') ?? [], construida: !!m[5] } : undefined
}

export function comparar(a: Version, b: Version) {
  for (const i of [0, 1, 2]) if (a.numeros[i] !== b.numeros[i]) return a.numeros[i] - b.numeros[i]
  // Sin sufijo va después: 0.1.0 es posterior a 0.1.0-rc.1.
  if (!a.previa.length || !b.previa.length) return b.previa.length - a.previa.length
  for (const [i, x] of a.previa.entries()) {
    const y = b.previa[i]
    if (y === undefined) return 1
    if (x === y) continue
    // Los números, entre sí como números y siempre antes que los textos.
    const [nx, ny] = [x, y].map(t => /^\d+$/.test(t))
    return nx && ny ? Number(x) - Number(y) : nx ? -1 : ny ? 1 : x < y ? -1 : 1
  }
  return a.previa.length - b.previa.length
}

// -----------------------------------------------------------------------------
// LO PUBLICADO
// -----------------------------------------------------------------------------

interface Adjunto { name: string; browser_download_url: string }
interface Release { tag_name: string; draft?: boolean; body?: string; assets?: Adjunto[] }
export interface Entrega { version: Version; notas: string; binario: Adjunto; suma: Adjunto }

// Una release completa para esta plataforma. Los borradores, los tags que no son una
// versión y las que les falta un adjunto no cuentan.
function entregaDe({ tag_name: tag, draft, body, assets }: Release): Entrega | undefined {
  const version = tag?.startsWith('v') ? leerVersion(tag.slice(1)) : undefined
  if (draft || !version || version.construida) return
  const nombre = `nubeiro-${version.texto}-${plataforma}`, adjunto = (n: string) => assets?.findLast(a => a.name === n && a.browser_download_url)
  const binario = adjunto(nombre), suma = adjunto(nombre + '.sha256')
  return binario && suma && { version, notas: body ?? '', binario, suma }
}

// Las de un canal, de la más nueva a la más vieja. Preview incluye las estables.
const delCanal = (rs: Entrega[], canal: Canal) => rs.filter(e => canal === 'preview' || !e.version.previa.length).sort((a, b) => comparar(b.version, a.version))

// MOTIVO -> NUBEIRO_RELEASES_API existe para probar contra un servidor de este equipo;
// fuera de HTTPS solo se acepta 127.0.0.1.
const api = () => `${(process.env.NUBEIRO_RELEASES_API || 'https://api.github.com').replace(/\/+$/, '')}/repos/${repositorio}/releases`

const seguir = async (señal?: AbortSignal) => (await pedirJSON<Release[]>(api() + '?per_page=100', señal) ?? []).flatMap(r => entregaDe(r) ?? [])

async function laPedida(pedida: string, señal?: AbortSignal) {
  const v = leerVersion(pedida)
  if (!v || v.construida) return falla('VERSION_INVALIDA', `«${pedida}» no es una versión publicada como 0.1.0 o 0.1.0-alpha.1`)
  const r = await pedirJSON<Release>(`${api()}/tags/v${v.texto}`, señal)
  return r && entregaDe(r) || falla('SIN_VERSION', `no hay una versión ${v.texto} publicada para ${plataforma}`)
}

const sinNinguna = (canal: Canal) => falla('SIN_VERSION', `no hay ninguna versión del canal ${canal} publicada para ${plataforma}`)

// -----------------------------------------------------------------------------
// LO INSTALADO
// -----------------------------------------------------------------------------

export interface Instalacion { version: string; canal: Canal; anterior?: string }

// La instalación, si este nubeiro se puso con el instalador.
export function leerInstalacion(): Instalacion | undefined {
  let texto: string
  try { texto = readFileSync(archivoEstado, 'utf8') } catch (e) {
    if ((e as NodeJS.ErrnoException).code === 'ENOENT') return
    throw e
  }
  try { return { ...JSON.parse(texto) } } catch (e) { throw new Error(`${archivoEstado}: ${(e as Error).message}`) }
}

function escribirInstalacion({ version, canal, anterior }: Instalacion) {
  const provisional = archivoEstado + '.nuevo'
  writeFileSync(provisional, JSON.stringify({ version, canal, ...anterior && { anterior } }, null, 2) + '\n')
  renameSync(provisional, archivoEstado)
}

// Si en esa ruta hay algo, y si es un enlace a algo de esa carpeta.
export function enlaceDentro(ruta: string, carpeta: string) {
  const info = lstatSync(ruta, { throwIfNoEntry: false }), destino = info?.isSymbolicLink() ? readlinkSync(ruta) : ''
  return { existe: !!info, propio: isAbsolute(destino) && dentro(relative(carpeta, destino) || '.') }
}

// GUARD -> Un nubeiro puesto por otro camino no se pisa.
function enlaceLibre() {
  const { existe, propio } = enlaceDentro(enlace, versiones)
  if (existe && !propio) falla('ENLACE_AJENO', `${enlace} no lo puso el instalador; quítalo o muévelo y repite`)
}

export interface Plan {
  entrega: Entrega
  canal: Canal
  sinEstable: boolean           // se pidió sin canal y aún no hay ninguna estable: va preview
  instalada: string             // la versión en uso
  alDia: boolean
  destino: string
}

// Decide qué versión toca, sin escribir nada.
export async function planear({ canal: pedido, version: pedida = '' }: { canal?: Canal; version?: string } = {}, señal?: AbortSignal): Promise<Plan> {
  enlaceLibre()
  const hay = leerInstalacion(), instalada = hay?.version ?? '', listo = (entrega: Entrega) => ({ entrega, instalada, destino: binario(entrega.version.texto) })
  if (pedida) {
    const e = await laPedida(pedida, señal)
    // MOTIVO -> Bajar a una versión concreta no saca del canal preview: el siguiente
    // «actualizar» vuelve a la más nueva.
    return { ...listo(e), canal: e.version.previa.length || hay?.canal === 'preview' ? 'preview' : 'estable', sinEstable: false, alDia: false }
  }
  const todas = await seguir(señal), suyo = pedido || hay?.canal
  // Antes de la primera estable, la orden corta instala la preview y lo dice. Solo cuando
  // la consulta contestó bien.
  const sinEstable = !suyo && !delCanal(todas, 'estable').length, canal: Canal = suyo || (sinEstable ? 'preview' : 'estable')
  const entrega = delCanal(todas, canal)[0] ?? sinNinguna(canal), actual = leerVersion(instalada), va = actual ? comparar(entrega.version, actual) : 1
  if (va < 0) falla('NO_BAJA', `la ${entrega.version.texto} del canal ${canal} es anterior a la instalada, ${instalada}; para bajar a ella, --version ${entrega.version.texto}`)
  return { ...listo(entrega), canal, sinEstable, alDia: !va }
}

// Baja la versión del plan, la comprueba y la pone en uso. Si algo falla, la instalación
// de antes queda como estaba.
export async function aplicar({ entrega, canal, destino }: Plan) {
  enlaceLibre()
  const version = entrega.version.texto, adjunto = entrega.binario.name
  mkdirSync(raiz, { recursive: true })
  // Lo que dejó a medias una instalación que se cortó.
  for (const resto of readdirSync(raiz)) if (resto.startsWith('descarga-')) rmSync(join(raiz, resto), { recursive: true, force: true })
  await enArea(async area => {
    const nuevo = join(area, 'nubeiro'), suma = await bajar(entrega.binario.browser_download_url, nuevo)
    if (suma !== await sumaPublicada(entrega)) falla('SUMA_INCORRECTA', `el SHA-256 de ${adjunto} no es el publicado; no se instala`)
    chmodSync(nuevo, 0o755)
    const r = await lanzar({ args: [nuevo, 'version'] }, AbortSignal.timeout(15_000)).catch((e): { codigo: number; salida: string; error: string } => ({ codigo: -1, salida: '', error: (e as Error).message }))
    if (r.codigo) falla('NO_ARRANCA', `la versión ${version} no arranca en este equipo: ${r.codigo < 0 ? r.error || 'signal: killed' : `exit status ${r.codigo}`}`)
    if (r.salida.trim() !== `nubeiro ${version}`) falla('NO_ARRANCA', `lo descargado dice «${r.salida.trim()}» y se esperaba «nubeiro ${version}»`)
    mkdirSync(dirname(destino), { recursive: true })
    renameSync(nuevo, destino)
  })
  enlazar(destino)
  const antes = leerEstadoComoSea(), anterior = antes?.version && antes.version !== version ? antes.version : antes?.anterior
  const ahora = { version, canal, anterior: anterior === version ? undefined : anterior }
  escribirInstalacion(ahora)
  // Las guardadas que no son la que está en uso ni la anterior.
  for (const v of readdirSync(versiones)) if (v !== version && v !== ahora.anterior) rmSync(join(versiones, v), { recursive: true, force: true })
}

function leerEstadoComoSea() { try { return leerInstalacion() } catch { /* se escribe de nuevo */ } }

// MOTIVO -> Se trabaja dentro de la raíz para que poner algo en su sitio sea un cambio de
// nombre en el mismo disco.
export async function enArea<T>(hacer: (area: string) => Promise<T>) {
  const area = mkdtempSync(join(raiz, 'descarga-'))
  try { return await hacer(area) } finally { rmSync(area, { recursive: true, force: true }) }
}

// Apunta el enlace cambiándolo de una vez.
function enlazar(destino: string) {
  mkdirSync(enlaces, { recursive: true })
  const provisional = enlace + '.nuevo'
  rmSync(provisional, { force: true })
  symlinkSync(destino, provisional)
  try { renameSync(provisional, enlace) } catch (e) { rmSync(provisional, { force: true }); throw e }
}

// Pone en uso la versión anterior, que pasa a ser la actual.
export function volver(): Instalacion & { anterior: string } {
  const hay = leerInstalacion() ?? falla('SIN_INSTALACION', `este nubeiro no viene del instalador: no hay ${archivoEstado}`), { anterior } = hay
  if (!anterior) return falla('SIN_ANTERIOR', 'no hay una versión anterior guardada')
  if (!existsSync(binario(anterior))) falla('SIN_ANTERIOR', `la versión anterior, ${anterior}, ya no está en ${raiz}`)
  enlaceLibre()
  enlazar(binario(anterior))
  const ahora = { version: anterior, canal: hay.canal, anterior: hay.version }
  escribirInstalacion(ahora)
  return ahora
}

// Los enlaces que apuntan a algo de esa carpeta.
export function enlacesHacia(carpeta: string) {
  try { return readdirSync(enlaces).sort().map(n => join(enlaces, n)).filter(ruta => enlaceDentro(ruta, carpeta).propio) } catch { return [] }
}

// Quita el enlace, las versiones guardadas y los programas que instaló nubeiro. Avisa de
// cada cosa según la quita: si algo falla, se sabe hasta dónde llegó. No toca la
// configuración ni las ejecuciones.
export function desinstalar(quitado: (ruta: string) => void) {
  for (const ruta of [...enlaceDentro(enlace, versiones).propio ? [enlace] : [], ...enlacesHacia(join(raiz, 'programas'))]) {
    unlinkSync(ruta)
    quitado(ruta)
  }
  if (!existsSync(raiz)) return
  rmSync(raiz, { recursive: true })
  quitado(raiz)
}

// -----------------------------------------------------------------------------
// NOVEDADES
// Las notas de las versiones publicadas: el cuerpo de cada release.
// -----------------------------------------------------------------------------

// Las posteriores a la que está en uso, de la más nueva a la más vieja. Si no hay
// ninguna, las de la más nueva; con una versión pedida, solo las de esa.
export async function novedades({ canal, version: pedida = '' }: { canal?: Canal; version?: string }, enUso: string, señal: AbortSignal) {
  if (pedida) return { notas: [await laPedida(pedida, señal)], posteriores: false }
  // MOTIVO -> Sin instalación no hay canal que seguir: se enseña todo lo publicado.
  const suyo = canal || leerEstadoComoSea()?.canal || 'preview', todas = delCanal(await seguir(señal), suyo), actual = leerVersion(enUso)
  if (!todas.length) sinNinguna(suyo)
  const nuevas = actual && !actual.construida ? todas.filter(e => comparar(e.version, actual) > 0) : []
  return { notas: nuevas.length ? nuevas.slice(0, 10) : todas.slice(0, 1), posteriores: nuevas.length > 0 }
}

// -----------------------------------------------------------------------------
// RED
// -----------------------------------------------------------------------------

const maximo = 200 * 2 ** 20            // corta una descarga que no puede ser nubeiro

function exigirSegura(direccion: string) {
  const u = URL.parse(direccion)
  if (u?.protocol === 'https:' || u?.protocol === 'http:' && ['127.0.0.1', 'localhost'].includes(u.hostname)) return
  falla('URL_INSEGURA', `solo se descarga por HTTPS: ${direccion}`)
}

async function pedir(direccion: string, señal: AbortSignal) {
  exigirSegura(direccion)
  const headers = { 'User-Agent': `nubeiro/${esta}`, Accept: 'application/vnd.github+json, application/octet-stream' }
  let sitio = direccion
  try {
    // GUARD -> GitHub redirige las descargas a otro servidor: tampoco ahí se sale de HTTPS.
    for (let saltos = 0; saltos < 10; saltos++) {
      const r = await fetch(sitio, { headers, redirect: 'manual', signal: señal }), va = r.headers.get('location')
      if (![301, 302, 303, 307, 308].includes(r.status) || !va) return r
      await r.body?.cancel()
      sitio = new URL(va, sitio).href
      exigirSegura(sitio)
    }
    throw new Error('demasiadas redirecciones')
  } catch (e) {
    const { message, codigo } = e as ErrorOpcion
    return falla('SIN_RED', `no se pudo pedir ${direccion}: ${codigo ? codigo + ': ' : ''}${message}`)
  }
}

const contesto = (direccion: string, r: Response) => falla('SIN_RED', `${direccion} contestó ${`${r.status} ${r.statusText}`.trim()}`)

// Con un 404 no hay nada.
async function pedirJSON<T>(direccion: string, señal = AbortSignal.timeout(300_000)): Promise<T | undefined> {
  const r = await pedir(direccion, señal)
  if (r.status === 404) return
  if (r.status !== 200) contesto(direccion, r)
  try { return await r.json() as T } catch (e) { return falla('SIN_RED', `${direccion} no contestó lo esperado: ${(e as Error).message}`) }
}

const enVeinteMinutos = () => AbortSignal.timeout(1_200_000)

// Guarda una descarga y devuelve su SHA-256.
export async function bajar(direccion: string, ruta: string) {
  const r = await pedir(direccion, enVeinteMinutos())
  if (r.status !== 200) contesto(direccion, r)
  const suma = createHash('sha256'), f = openSync(ruta, 'w', 0o600)
  let total = 0
  try {
    for await (const trozo of r.body!) {
      if ((total += trozo.length) > maximo) break
      suma.update(trozo)
      for (let escrito = 0; escrito < trozo.length;) escrito += writeSync(f, trozo, escrito)
    }
  } catch (e) { falla('SIN_RED', `la descarga de ${direccion} se cortó: ${(e as Error).message}`) } finally { closeSync(f) }
  if (total > maximo) falla('SIN_RED', `${direccion} pesa más de lo que puede pesar nubeiro`)
  return suma.digest('hex')
}

// El .sha256: «<64 hex>  <nombre del binario>».
async function sumaPublicada({ suma, binario }: Entrega) {
  const direccion = suma.browser_download_url, r = await pedir(direccion, enVeinteMinutos())
  if (r.status !== 200) contesto(direccion, r)
  const campos = (await r.text()).trim().split(/\s+/)
  if (campos.length !== 2 || !/^[\da-f]{64}$/i.test(campos[0]) || campos[1].replace(/^\*/, '') !== binario.name) falla('SUMA_INCORRECTA', `${basename(suma.name)} no es la suma de ${binario.name}; no se instala`)
  return campos[0].toLowerCase()
}
