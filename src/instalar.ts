// =============================================================================
// [FLOW] INSTALAR
// nubeiro instalar|actualizar [--canal preview|estable] [--version v] [--en-seco]
//   [--doctor], instalar [--solo-nubeiro], instalar <programa> [--en-seco], volver,
//   desinstalar [--todo [--confirmar nubeiro]], novedades [--canal c] [--version v]
// «actualizar» exige una instalación y no hace nada si ya está al día; «instalar» deja
// además puesto el programa de la nube si falta. Con terminal se cuenta paso a paso; sin
// ella salen las filas planas, que son contrato.
// =============================================================================

import { existsSync, rmSync } from 'node:fs'
import { dirname } from 'node:path'
import { argumentos } from './argumentos'
import { errorProveedor, programa } from './catalogo'
import { doctor, mirarEquipo, mirarPrograma, versiones, type Mirada } from './doctor'
import { aplicar, desinstalar as quitarPrograma, enlace, leerCanal, leerInstalacion, leerVersion, novedades as leerNovedades, planear, plataforma, repositorio, volver as volverAtras, type Canal, type Plan } from './entrega'
import { ErrorOpcion } from './error-opcion'
import { conTilde, configuracion, enlaces, enlacesEnElPath, estado, raiz, razonFichero } from './hogar'
import { motivoCorto } from './novedad'
import { escribirFilas, fallo, type Fila } from './plano'
import { descargaNube, faltaPrograma, instalarPrograma } from './programa-nube'
import { falla, leerLinea } from './receta'
import { Superficie } from './superficie'
import { version } from './version'

const noVale = (razon: string) => falla('OPCION_NO_VALE', razon, '', 2)
const fila = (marca: string, clave: string, valor: string, origen?: string): Fila => ({ marca, clave, valor, origen })
const sinPath = `${conTilde(enlaces)} no está en tu PATH: añádela para escribir solo «nubeiro»`

// Lo que no es un fallo con código (un disco lleno, un permiso) también lo lleva.
async function conCodigo<T>(hacer: () => T | Promise<T>) {
  try { return await hacer() } catch (e) { throw e instanceof ErrorOpcion ? e : new ErrorOpcion('NO_SE_INSTALA', razonFichero(e, (e as NodeJS.ErrnoException).path ?? ''), '', 1) }
}

function leerPeticion(datos: Map<string, string>): { canal?: Canal; version?: string } {
  const canal = datos.get('canal'), pedida = datos.get('version')
  if (canal && pedida) noVale('--canal y --version no van juntos: una versión concreta no se elige por canal')
  return { canal: canal ? leerCanal(canal) : undefined, version: pedida }
}

export async function instalar(args: string[], orden: 'instalar' | 'actualizar' = 'instalar') {
  const instala = orden === 'instalar', o = argumentos(args, ['en-seco', 'doctor', ...instala ? ['solo-nubeiro'] : []], ['canal', 'version'])
  if (!o || o.sueltos.length > (instala ? 1 : 0)) return noVale(`nubeiro ${orden} [--canal preview|estable] [--version 0.1.0] [--en-seco]${instala ? ' [--solo-nubeiro]  ·  nubeiro instalar <programa> [--en-seco]' : ''}`)
  const enSeco = o.activas.has('en-seco'), conDoctor = o.activas.has('doctor'), solo = o.activas.has('solo-nubeiro'), [suelto] = o.sueltos
  if (suelto !== undefined) {
    if (o.datos.get('canal') || o.datos.get('version') || solo || conDoctor) noVale(`al instalar un programa solo vale --en-seco: nubeiro instalar ${suelto} [--en-seco]`)
    if (suelto === programa) return instalarSuelto(true, enSeco)
    if (errorProveedor) falla('CATALOGO_ROTO', errorProveedor)
    falla('PROGRAMA_DESCONOCIDO', `nubeiro sabe instalar: ${programa}`, `programa: ${suelto}`, 2)
  }
  const peticion = leerPeticion(o.datos)
  if (enSeco && conDoctor) noVale('--en-seco y --doctor no van juntos: en seco no se instala nada que mirar')
  if (!instala && !await conCodigo(leerInstalacion)) falla('SIN_INSTALACION', 'este nubeiro no viene del instalador; instálalo con: curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash')
  const pide = { orden, peticion, enSeco, conDoctor, conPrograma: instala && !solo }
  return process.stdout.isTTY ? porPasos(pide) : enFilas(pide)
}

export const actualizar = (args: string[]) => instalar(args, 'actualizar')

interface Pide { orden: string; peticion: { canal?: Canal; version?: string }; enSeco: boolean; conDoctor: boolean; conPrograma: boolean }

const cambia = ({ instalada, entrega }: Plan) => !!instalada && instalada !== entrega.version.texto
const deCualACual = (plan: Plan) => (cambia(plan) ? `${plan.instalada} → ` : '') + plan.entrega.version.texto
const alAcabar = async () => { console.log(); await sinCodigo(doctor) }

// MOTIVO -> El doctor es lo que install.sh enseña al terminar. Lo que diga no cambia el
// código de la instalación.
async function sinCodigo(hacer: () => Promise<void>) {
  const antes = process.exitCode
  try { await hacer() } catch (e) {
    if (!(e instanceof ErrorOpcion)) throw e
    fallo(e.codigo, e.message, e.detalle)
  }
  process.exitCode = antes ?? 0
}

async function enFilas({ orden, peticion, enSeco, conDoctor, conPrograma }: Pide) {
  const plan = await conCodigo(() => planear(peticion)), nueva = plan.entrega.version.texto, canal = `canal ${plan.canal}`, marca = enSeco ? '[..]' : '[ok]'
  if (orden === 'actualizar' && plan.alDia) {
    escribirFilas([fila('[ok]', 'al día', nueva, canal)])
    return conDoctor ? alAcabar() : undefined
  }
  console.log(`nubeiro · ${orden} · ${deCualACual(plan)}`)
  if (!enSeco) await conCodigo(() => aplicar(plan))
  escribirFilas([
    ...plan.sinEstable ? [fila('[--]', 'canal', 'aún no hay ninguna versión estable: se instala la preview')] : [],
    fila(marca, 'versión', nueva, canal), ...enSeco ? [] : [fila('[ok]', 'suma', 'SHA-256 comprobado', plan.entrega.binario.name)],
    fila(marca, 'en uso', conTilde(enlace), conTilde(dirname(plan.destino))), ...cambia(plan) ? [fila(marca, 'anterior', plan.instalada, 'nubeiro volver')] : [],
    ...enlacesEnElPath ? [] : [fila('[--]', 'PATH', sinPath)],
  ])
  // nubeiro ya está instalado: que falle el programa de la nube lo dice el código de
  // salida, pero no deshace nada.
  if (conPrograma) await instalarSuelto(false, enSeco).catch(e => {
    if (!(e instanceof ErrorOpcion)) throw e
    fallo(e.codigo, e.message, e.detalle, 1)
  })
  if (enSeco) console.log('en seco: no se ha descargado ni escrito nada')
  else if (conDoctor) await alAcabar()
}

// -----------------------------------------------------------------------------
// EL PROGRAMA DE LA NUBE
// -----------------------------------------------------------------------------

const delPrograma = (codigo: string, razon: string) => falla(codigo, razon, `programa: ${programa}`)

async function ponerPrograma() {
  try { return conTilde(await conCodigo(instalarPrograma)) }
  catch (e) { const { codigo, message } = e as ErrorOpcion; return delPrograma(codigo === 'NO_SE_INSTALA' ? 'PROGRAMA_NO_SE_INSTALA' : codigo, message) }
}

async function exigirPrograma() {
  const m = await mirarPrograma()
  if (m.codigo) delPrograma(m.codigo, m.razon!)
  return m
}

// Si ya está, solo se dice cuando se pidió por su nombre.
async function instalarSuelto(pedido: boolean, enSeco: boolean) {
  if (errorProveedor) falla('CATALOGO_ROTO', errorProveedor)
  let origen: string | undefined
  if (faltaPrograma()) {
    if (enSeco) return escribirFilas([fila('[..]', programa, descargaNube ? 'no está instalado: se instalaría' : `no está instalado y nubeiro no sabe instalarlo en ${plataforma}`, descargaNube)])
    if (descargaNube) escribirFilas([fila('[..]', programa, 'no está instalado: se descarga y se instala', descargaNube)])
    origen = await ponerPrograma()
  } else if (!pedido) return
  const m = await exigirPrograma()
  escribirFilas([fila(m.sabe ? '[ok]' : '[--]', m.clave, m.valor, origen ?? m.origen)])
}

// -----------------------------------------------------------------------------
// PASO A PASO
// -----------------------------------------------------------------------------

async function porPasos({ orden, peticion, enSeco, conDoctor, conPrograma }: Pide) {
  const s = new Superficie(enSeco)
  // MOTIVO -> El canal se mira mientras se abre el logo: la apertura no alarga la espera.
  const mirando = conCodigo(() => planear(peticion)).then(plan => ({ plan }), (error: ErrorOpcion) => ({ error }))
  await s.abrir()
  const mirado = await s.mientras('mirando el canal…', mirando)
  console.log()
  if ('error' in mirado) {
    s.linea(`${s.aviso('✗')} ${'canal'.padEnd(10)} ${s.aviso(motivoCorto(mirado.error))}`)
    throw mirado.error
  }
  const { plan } = mirado, nueva = plan.entrega.version.texto, adjunto = plan.entrega.binario.name
  s.linea(s.gris(`instalador · ${plan.canal} · ${deCualACual(plan)} · hogar ${conTilde(raiz)}`))
  if (plan.sinEstable) s.linea(s.gris('aún no hay ninguna versión estable: se instala la preview'))
  if (orden === 'actualizar' && plan.alDia) {
    console.log()
    s.linea(`${s.claro('al día.')} ${s.gris(`${nueva} es la más nueva del canal ${plan.canal}`)}`)
    if (!conDoctor) return
    console.log()
    s.total = 1
    return pasoDoctor(s)
  }
  if (conPrograma && errorProveedor) falla('CATALOGO_ROTO', errorProveedor)
  s.total = 2 + Number(conPrograma) + Number(conDoctor)
  s.titulo(enSeco ? 'PLAN' : orden.toUpperCase())
  await s.paso('descarga', async () => {
    if (enSeco) return `${adjunto} · se bajaría y se comprobaría su SHA-256`
    await conCodigo(() => aplicar(plan))
    return `${adjunto} · SHA-256 comprobado`
  })
  await s.paso('en uso', async () => conTilde(enlace) + (cambia(plan) ? ` · la anterior, ${plan.instalada}, vuelve con nubeiro volver` : ''))
  if (conPrograma) await s.paso(programa, () => pasoPrograma(enSeco)).catch(e => {
    if (!(e instanceof ErrorOpcion)) throw e
    fallo(e.codigo, e.message, e.detalle, 1)
    s.hechos++
  })
  if (conDoctor) await pasoDoctor(s)
  console.log()
  if (enSeco) return s.linea(s.gris('en seco: no se ha descargado ni escrito nada'))
  if (!enlacesEnElPath) s.linea(s.claro(sinPath))
  s.linea(`${s.claro('listo.')} ${s.gris('ábrelo con')} ${s.claro(enlacesEnElPath ? 'nubeiro' : conTilde(enlace))}`)
}

async function pasoPrograma(enSeco: boolean) {
  let como = 'ya está'
  if (faltaPrograma()) {
    if (enSeco) return descargaNube ? 'no está: se instalaría' : `no está, y nubeiro no sabe instalarlo en ${plataforma}`
    como = `instalado en ${await ponerPrograma()}`
  }
  return `${(await exigirPrograma()).valor.split(' · ')[0]} · ${como}`
}

async function pasoDoctor(s: Superficie) {
  let mal: Mirada[] = []
  await s.paso('doctor', async () => {
    try {
      const filas = [...await mirarEquipo(), ...await versiones()]
      mal = filas.filter(f => f.codigo)
      return `${filas.length} comprobaciones · ${mal.length ? `${mal.length} piden arreglo` : 'todo listo'}`
    } catch (e) { return `no se pudo mirar: ${(e as Error).message}` }
  })
  for (const { clave, razon } of mal) s.linea(`    ${s.aviso(`✗ ${clave}`)}  ${s.gris(razon!)}`)
}

// -----------------------------------------------------------------------------
// VOLVER, DESINSTALAR Y NOVEDADES
// -----------------------------------------------------------------------------

export async function volver(args: string[]) {
  if (args.length) noVale('nubeiro volver')
  const { version, anterior } = await conCodigo(volverAtras)
  escribirFilas([fila('[ok]', 'en uso', version, conTilde(enlace)), fila('[--]', 'anterior', anterior, 'nubeiro volver')])
}

// La configuración y las ejecuciones son de quien usa nubeiro y se quedan, salvo con
// --todo.
export async function desinstalar(args: string[]) {
  const o = argumentos(args, ['todo'], ['confirmar'])
  if (!o || o.sueltos.length) return noVale('nubeiro desinstalar [--todo [--confirmar nubeiro]]')
  const todo = o.activas.has('todo')
  // GUARD -> Lo del usuario solo se borra tras escribirlo; sin confirmar no se quita nada,
  // tampoco el programa.
  if (todo) {
    const escrito = o.datos.get('confirmar') || leerLinea('escribe nubeiro para borrar también tu configuración y tus ejecuciones: ') || ''
    if (!o.datos.get('confirmar')) console.log()
    if (escrito.trim() !== 'nubeiro') falla('SIN_CONFIRMAR', 'no se ha escrito nubeiro; no se quita nada')
  }
  const filas: Fila[] = [], quitado = (ruta: string) => { filas.push(fila('[ok]', 'quitado', conTilde(ruta))) }
  try {
    await conCodigo(() => {
      quitarPrograma(quitado)
      for (const ruta of [configuracion, estado].filter(r => existsSync(r))) {
        if (!todo) { filas.push(fila('[--]', 'se queda', conTilde(ruta), '--todo lo quita')); continue }
        rmSync(ruta, { recursive: true })
        quitado(ruta)
      }
    })
  } finally { escribirFilas(filas) }
  if (!filas.length) console.log('no había nada instalado')
}

export async function novedades(args: string[]) {
  const o = argumentos(args, [], ['canal', 'version'])
  if (!o || o.sueltos.length) return noVale('nubeiro novedades [--canal preview|estable] [--version 0.1.0]')
  const peticion = leerPeticion(o.datos)
  let enUso = version
  try { enUso = leerInstalacion()?.version ?? version } catch { /* la de este ejecutable */ }
  if (leerVersion(enUso)?.construida) enUso = ''
  const { notas, posteriores } = await conCodigo(() => leerNovedades(peticion, enUso, AbortSignal.timeout(20_000))), primera = notas[0].version.texto
  console.log(`nubeiro · novedades · ${posteriores ? `${enUso} → ` : ''}${primera}${!posteriores && !peticion.version && primera === enUso ? ' · al día' : ''}`)
  for (const { version: { texto }, notas: cuerpo } of notas) {
    // Sin su línea de título, que ya va en la cabecera.
    const limpio = cuerpo.replaceAll('\r\n', '\n').trim().replace(/^# .*/, '').trim()
    console.log(`\n// ${texto}\n\n${limpio || `notas no disponibles: https://github.com/${repositorio}/releases/tag/v${texto}`}`)
  }
}
