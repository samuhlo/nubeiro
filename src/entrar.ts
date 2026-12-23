// =============================================================================
// [FLOW] ENTRAR Y COPIAR
// nubeiro entrar <máquina> arma el ssh con su clave, su usuario y su dirección de
// ahora, y nubeiro copiar <máquina> el scp. No dejan ejecución: lo de dentro de la
// máquina es de quien entra. Cómo se entra en cada tipo lo dice su «entrar».
// =============================================================================

import { chmodSync, existsSync, mkdirSync, readFileSync, statSync } from 'node:fs'
import { homedir } from 'node:os'
import { join, resolve } from 'node:path'
import { completa, fichero, rutaDe } from './adjuntos'
import { argumentos } from './argumentos'
import { ejecutable, type Recurso } from './catalogo'
import { esLaClave } from './clave'
import { Explorador, llamarse, type Elemento } from './explorar'
import { conTilde, estado, razonFichero } from './hogar'
import { abrir, lanzar } from './lanzar'
import { extraer, mostrar } from './orden'
import { escribirFilas, type Fila } from './plano'
import { abrirFormulario, abrirHogar, falla, ponerValores } from './receta'
import { Sustitucion } from './sustituir'
import { buscarTrabajo, lineaDe } from './trabajo'

type Hogar = Pick<ReturnType<typeof abrirHogar>, 'perfil'>
interface Opciones { usuario?: string; clave?: string; por?: string; region?: string; contexto?: string }

// Una máquina a la que se puede entrar.
interface Maquina { r: Recurso; e: Elemento; como: string; publica: string; privada: string; clave: string; ficheros: string[] }

// Lo que hace falta para lanzar ssh o scp.
export interface Acceso { cabecera: string; como: string; opciones: string[]; destino: string; filas: Fila[]; claves: string[]; siNoConecta: string }

// -----------------------------------------------------------------------------
// PREPARAR
// -----------------------------------------------------------------------------

export async function prepararAcceso(h: Hogar, que: string, para: string, o: Opciones): Promise<Acceso> {
  const t = await buscarTrabajo(h.perfil, { contexto: o.contexto, region: o.region, exigirSesion: true }), x = new Explorador(t)
  // GUARD -> En el emulador, la ip de una máquina es de otro en internet.
  const claro = t.guardia.porqueNo(['ssh'], t.c.perfil)
  if (claro) falla('NO_SE_LANZA', claro, `contexto: ${t.c.nombre}`)
  const m = await buscarMaquina(x, que), { titulo, servicio, entrar } = m.r, filas: Fila[] = [], claves: string[] = []
  let direccion = m.publica, salto: string[] = []
  if (o.por) {
    const s = await buscarMaquina(x, o.por)
    if (!s.publica) falla('SIN_IP_PUBLICA', 'no tiene ip pública: no sirve para saltar a otra', `máquina: ${s.como}`)
    const { ruta } = await claveDe(x, s)
    claves.push(ruta)
    // BLINDAJE -> ssh pasa el ProxyCommand a un shell: cada trozo va citado, o una
    // ruta de clave con espacios partiría la orden.
    salto = ['-o', 'ProxyCommand=' + mostrar(['ssh', ...opcionesSSH(ruta, s.e.id), '-W', '%h:%p', `${s.r.entrar?.usuario ?? ''}@${s.publica}`])]
    direccion = m.privada
    filas.push({ marca: '[ok]', clave: 'por', valor: `${s.como} · ${s.e.id} · ${s.publica}`, origen: s.r.servicio })
  }
  if (!direccion) falla('SIN_IP_PUBLICA', `no tiene ip pública; entra a través de otra que sí: nubeiro ${para} ${que} --por <máquina>`, `máquina: ${m.como}`)
  const { ruta, nota } = await claveDe(x, m, o.clave)
  return {
    cabecera: `nubeiro · ${lineaDe(t.c.nombre, t.c.region, t.s)} · ${para} · ${m.como}`, como: m.como, siNoConecta: entrar?.si_no_conecta ?? '',
    opciones: [...opcionesSSH(ruta, m.e.id), ...salto], destino: `${o.usuario || entrar?.usuario || ''}@${direccion}`, claves: [...claves, ruta],
    filas: [
      { marca: '[ok]', clave: titulo, valor: `${m.e.id} · ${direccion}`, origen: servicio }, ...filas,
      { marca: '[ok]', clave: 'clave', valor: conTilde(ruta) + (nota && ` · ${nota}`), origen: m.clave },
    ],
  }
}

// Por id o por nombre, entre los tipos que dicen cómo se entra, y encendida.
async function buscarMaquina(x: Explorador, que: string): Promise<Maquina> {
  const { r, elementos } = await x.hallar(que, r => !!r.entrar), titulo = r?.titulo ?? 'máquina'
  if (!r || !elementos.length) return falla('NO_EXISTE', `no hay ninguna ${titulo} «${que}»; mira «nubeiro ver ${r?.recurso ?? 'maquina'}»`, `${titulo}: ${que}`)
  if (elementos.length > 1) falla('VARIAS', `hay ${elementos.length} que se llaman así: ${elementos.map(e => e.id).join(', ')}; di cuál por su id`, `máquina: ${que}`)
  const [e] = elementos, { direccion = '', privada = '', clave = '', estado = '', encendida, ficheros = [], alias = {}, si_parada = '' } = r.entrar!
  const dato = (consulta: string) => extraer(e.datos, consulta), como = llamarse(e), par = dato(clave), nombre = Object.hasOwn(alias, par) && alias[par] || par
  if (encendida && dato(estado) !== encendida) falla('MAQUINA_PARADA', `está «${dato(estado)}»; ${si_parada.replaceAll('{id}', () => e.id)}`, `${titulo}: ${como}`)
  return { r, e, como, publica: dato(direccion), privada: dato(privada), clave: par, ficheros: ficheros.map(f => f.replaceAll('{clave}', () => nombre)) }
}

// El fichero de la clave privada: el que se diga o, de donde el tipo dice que se
// busque, el que sea de su par.
// MOTIVO -> Un fichero con el nombre esperado puede ser de otro lab, y ssh contesta
// «Permission denied» como si fuera cosa de la red: se compara la huella antes de
// entrar. Lo que no se puede comparar sigue, con el primero que exista.
async function claveDe(x: Explorador, m: Maquina, dicha = '') {
  const quien = `${m.r.titulo}: ${m.como}`, nombrada = `${quien} · clave: ${m.clave}`
  if (dicha && !existsSync(dicha)) falla('SIN_CLAVE', `no encuentro «${dicha}»`, quien)
  const candidatas = dicha ? [dicha] : m.ficheros.map(f => resolve(f.replace(/^~\//, () => homedir() + '/'))).filter(existsSync)
  if (!candidatas.length) falla('SIN_CLAVE', `no encuentro el fichero de la clave «${m.clave}» (${m.ficheros.join(', ')}); dilo con --clave <fichero>`, nombrada)
  const huella = await x.huella(m.r, m.clave)
  if (!huella) return { ruta: candidatas[0], nota: '' }
  let sinComparar = ''
  for (const ruta of candidatas) {
    let suya: boolean | undefined
    try { suya = esLaClave(readFileSync(ruta, 'latin1'), huella) } catch { /* no se lee: no se sabe */ }
    if (suya) return { ruta, nota: `es la de ${m.clave}` }
    if (suya === undefined) sinComparar ||= ruta
  }
  if (sinComparar) return { ruta: sinComparar, nota: '' }
  const pista = m.r.entrar?.si_otra_clave
  return falla('CLAVE_NO_VALE', `${conTilde(candidatas[0])} no es la clave «${m.clave}» de esta cuenta: su huella no coincide` + (pista ? `; ${pista}` : ''), nombrada)
}

// La huella de cada máquina se apunta por su id y en un fichero de nubeiro: en un lab
// las direcciones se reutilizan, y ssh se negaría a entrar en una nueva con la ip de otra.
function opcionesSSH(clave: string, id: string) {
  return ['-i', clave, '-o', 'IdentitiesOnly=yes', '-o', `HostKeyAlias=${id}`, '-o', `UserKnownHostsFile=${join(estado, 'ssh', 'hosts')}`, '-o', 'StrictHostKeyChecking=accept-new']
}

// Deja listo lo que ssh necesita en disco.
export function dejarEntrar({ claves, filas }: Acceso) {
  for (const clave of claves) {
    // BLINDAJE -> ssh no acepta una clave que otros pueden leer, y la del lab se
    // descarga así.
    if (!(statSync(clave).mode & 0o077)) continue
    try { chmodSync(clave, 0o600) }
    catch (e) { falla('CLAVE_ABIERTA', `ssh no la acepta con esos permisos y no se pueden cambiar: ${razonFichero(e, clave)}`, `clave: ${conTilde(clave)}`) }
    for (const f of filas) if (f.clave === 'clave' && f.valor!.startsWith(conTilde(clave))) f.valor += ' · permisos a 600'
  }
  const dir = join(estado, 'ssh')
  try { mkdirSync(dir, { recursive: true, mode: 0o700 }) } catch (e) { falla('ESTADO_ROTO', razonFichero(e, dir)) }
}

// -----------------------------------------------------------------------------
// MODO PLANO
// -----------------------------------------------------------------------------

function leerOpciones(args: string[]) {
  const o = argumentos(args, ['ordenes', 'en-seco'], ['usuario', 'clave', 'por', 'region', 'contexto', 'guion', 'pieza', 'valor']), dato = (k: string) => o?.datos.get(k) || undefined
  return o && {
    sueltos: o.sueltos, usuario: dato('usuario'), clave: dato('clave'), por: dato('por'), region: dato('region'), contexto: dato('contexto'),
    guion: dato('guion'), pieza: dato('pieza'), valores: o.varios.get('valor') ?? [], ordenes: o.activas.has('ordenes'), enSeco: o.activas.has('en-seco'),
  }
}
type Pedido = NonNullable<ReturnType<typeof leerOpciones>>

const enMaquina = (a: Acceso, salida?: number) => `máquina: ${a.como}` + (salida === undefined ? '' : ` · salida: ${salida}`)
function siNoEntra(programa: string, a: Acceso, salida: number) {
  if (salida === 255) falla('NO_SE_ENTRA', `${programa} no ha podido conectar; ${a.siNoConecta}`, enMaquina(a))
}

// Enseña lo que va a usar y, si no es en seco, lanza la orden: conectada a la
// terminal, o con un guion por la entrada. Da su salida.
async function lanzarAcceso(a: Acceso, args: string[], o: Pedido, guion?: string) {
  if (!o.enSeco) dejarEntrar(a)
  if (o.ordenes || o.enSeco) a.filas.at(-1)!.ordenes = [mostrar(args)]
  console.log(a.cabecera)
  escribirFilas(a.filas)
  if (o.enSeco) return void process.stdout.write(guion ?? '')
  if (!Bun.which(args[0])) falla('FALTA_PROGRAMA', 'no está instalado', `programa: ${args[0]}`)
  if (guion === undefined) return abrir(args[0], () => Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' })).exited
  const r = await lanzar({ args, entrada: guion })
  process.stdout.write(r.salida + r.error)
  return r.codigo
}

export async function entrar(args: string[], temporal: string) {
  const corte = args.indexOf('--'), dentro = corte < 0 ? [] : args.slice(corte + 1), o = leerOpciones(corte < 0 ? args : args.slice(0, corte))
  if (o?.sueltos.length !== 1) return falla('FALTA_MAQUINA', 'di en cuál: nubeiro entrar <máquina> [--por <máquina>] [-- orden]', '', 2)
  if ([o.guion, o.pieza, dentro.length].filter(Boolean).length > 1) falla('OPCION_NO_VALE', 'una sola de --guion, --pieza y «-- orden»', '', 2)
  let guion: string | undefined
  if (o.guion) try { guion = readFileSync(o.guion, 'utf8') } catch (e) { falla('GUION_NO_SE_LEE', razonFichero(e, o.guion), `guion: ${o.guion}`, 2) }
  const h = abrirHogar(temporal)
  if (o.pieza) guion = await guionDePieza(o.pieza, o.valores, h)
  o.ordenes ||= h.prefs.ver_ordenes === 'siempre'
  const a = await prepararAcceso(h, o.sueltos[0], 'entrar', o)
  // Un guion corre como root, igual que cuando una pieza lo manda por Systems Manager.
  const salida = await lanzarAcceso(a, ['ssh', ...a.opciones, a.destino, ...guion === undefined ? dentro : ['sudo', 'bash', '-s']], o, guion)
  if (!salida) return
  siNoEntra('ssh', a, salida)
  if (guion !== undefined) falla('ORDEN_FALLA', 'el guion terminó mal dentro de la máquina', enMaquina(a, salida))
  // Sin orden, lo que devuelve ssh es cómo acabó lo último que se tecleó en la sesión.
  if (dentro.length) falla('ORDEN_FALLA', 'la orden terminó mal dentro de la máquina', enMaquina(a, salida))
}

// El guion de una pieza de máquina (su «<pieza>.sh») con los valores puestos.
async function guionDePieza(nombre: string, valores: string[], h: ReturnType<typeof abrirHogar>) {
  const encontrada = ejecutable(nombre), pieza = encontrada ? completa(encontrada) : falla('NO_EXISTE', `no hay ninguna pieza «${nombre}»; mira «nubeiro piezas»`, `pieza: ${nombre}`)
  const ruta = rutaDe(pieza), archivo = nombre + '.sh'
  if (fichero(ruta, archivo) === undefined) falla('SIN_GUION', `esa pieza no lleva un guion para dentro de una máquina (${archivo})`, `pieza: ${nombre}`)
  const form = abrirFormulario(pieza, h, `pieza: ${nombre}`)
  ponerValores(form, { hoja: '', valores })
  try { return await new Sustitucion({ form, guardados: {}, cuenta: '', region: '', leerFichero: f => fichero(ruta, f) }).contenido(archivo) }
  catch (e) { return falla('GUION_NO_SALE', (e as Error).message, `pieza: ${nombre}`) }
}

// Lo que está en la máquina se escribe con «:» delante.
export async function copiar(args: string[], temporal: string) {
  const o = leerOpciones(args)
  if (!o || o.sueltos.length < 3) return falla('FALTA_MAQUINA', 'nubeiro copiar <máquina> <origen>… <destino>; lo que está en la máquina empieza por «:» (nubeiro copiar web index.html :/var/www/html/)', '', 2)
  const [maquina, ...rutas] = o.sueltos
  if (!rutas.some(r => r.startsWith(':'))) falla('FALTA_DESTINO', `lo que está en la máquina empieza por «:»: nubeiro copiar ${maquina} index.html :/var/www/html/`, '', 2)
  const h = abrirHogar(temporal), a = await prepararAcceso(h, maquina, 'copiar', o)
  o.ordenes ||= h.prefs.ver_ordenes === 'siempre'
  // Una carpeta de origen se copia entera.
  const carpeta = rutas.slice(0, -1).some(r => !r.startsWith(':') && statSync(r, { throwIfNoEntry: false })?.isDirectory())
  const salida = await lanzarAcceso(a, ['scp', ...a.opciones, ...carpeta ? ['-r'] : [], ...rutas.map(r => r.startsWith(':') ? a.destino + r : r)], o)
  if (o.enSeco) return
  if (salida) {
    siNoEntra('scp', a, salida)
    falla('COPIA_FALLA', 'scp no ha podido copiar', enMaquina(a, salida))
  }
  console.log('[ok]   copiado')
}
