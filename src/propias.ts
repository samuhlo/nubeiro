// =============================================================================
// [CORE] RECETAS PROPIAS
// Crear una receta desde la plantilla, copiar una de serie para editarla, fijar un
// borrador y quitar una. Lo que se crea desde nubeiro nace borrador: está en
// borradores/ y se usa como cualquier receta. Ser borrador es estar en ese sitio, no
// una clave del archivo (ADR 0009).
// =============================================================================

import { existsSync, mkdirSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { basename, dirname, join, relative } from 'node:path'
import plantilla from '../catalogo/aws/plantilla-receta.yaml' with { type: 'text' }
import { esReceta, ficherosDe } from './adjuntos'
import { carpetaPropia, ejecutable, erroresCatalogo, fuentes, recargar, recetaDeSerie, soloCalcula, todas } from './catalogo'
import { prepararHogar } from './configuracion'
import { leerEjecuciones } from './ejecucion'
import { ErrorOpcion } from './error-opcion'
import { conTilde, configuracion, razonFichero } from './hogar'
import { hogar } from './opciones'
import { contar } from './plano'
import { validar, type Aviso } from './validar'

function falla(codigo: string, nombre: string, razon: string, salida = 1): never { throw new ErrorOpcion(codigo, razon, `receta: ${nombre}`, salida) }

export const valeNombre = (nombre: string) => /^[a-z0-9][a-z0-9-]*$/.test(nombre)
export const plantillaDe = (nombre: string) => String(plantilla).replaceAll('__NOMBRE__', nombre)
export const esUnBorrador = (nombre: string) => `es un borrador: si te convence, «nubeiro receta fijar ${nombre}»; si no, «nubeiro receta quitar ${nombre}»`
export const cuenta = (n: number, uno: string, varios: string) => n ? contar(n, uno, varios) : `sin ${varios}`

// -----------------------------------------------------------------------------
// CREAR Y EDITAR
// -----------------------------------------------------------------------------

// La carpeta de una receta que se va a crear, si el nombre vale y está libre.
export function sitioNuevo(nombre: string) {
  if (!valeNombre(nombre)) falla('NOMBRE_NO_VALE', nombre, 'el nombre va en minúsculas, con cifras y guiones: red-publica', 2)
  if (ejecutable(nombre)) falla('YA_EXISTE', nombre, `ya hay una receta «${nombre}»; para cambiarla: nubeiro receta editar ${nombre}`)
  // GUARD -> Una que no se lee no sale en el catálogo, pero es de quien la escribió: no
  // se escribe encima. Go sí lo hace.
  const rota = carpetaSinUso(nombre)
  if (rota) falla('YA_EXISTE', nombre, `ya hay una receta «${nombre}» que no se lee; arréglala en ${conTilde(join(rota, 'receta.yaml'))} o quítala con «nubeiro receta quitar ${nombre}»`)
  return join(carpetaPropia, 'borradores', nombre)
}

export function escribirReceta(ruta: string, texto: string) {
  try {
    mkdirSync(dirname(ruta), { recursive: true, mode: 0o700 })
    writeFileSync(ruta, texto, { mode: 0o600 })
  } catch (e) { throw new ErrorOpcion('RECETA_NO_SE_ESCRIBE', razonFichero(e, ruta), '', 1) }
  recargar()
}

// Guarda lo construido en pantalla: una nueva nace borrador y una ya escrita se queda donde
// estaba. «antes» es como se leyó.
export function guardarMontaje(nombre: string, texto: string, antes?: { ruta: string; texto: string }) {
  const ruta = antes?.ruta ?? join(sitioNuevo(nombre), 'receta.yaml')
  // GUARD -> La ha podido cambiar otro (nvim en otra pestaña): no se pisa.
  if (antes && textoDe(ruta) !== antes.texto) falla('HA_CAMBIADO', nombre, `«${nombre}» ha cambiado fuera desde que se abrió; vuelve a abrirla`)
  escribirReceta(ruta, texto)
  return { ruta, texto }
}

const textoDe = (ruta: string) => { try { return readFileSync(ruta, 'utf8') } catch { return undefined } }

// Una receta tuya, con su archivo tal como está.
export function leerPropia(nombre: string) {
  const { r, dir } = suReceta(nombre, 'haz antes una copia con «e»'), ruta = join(dir, 'receta.yaml'), texto = textoDe(ruta)
  return texto === undefined ? falla('NO_SE_LEE', nombre, `no se puede leer ${conTilde(ruta)}`) : { r, ruta, texto }
}

export function crearReceta(nombre: string) {
  const ruta = join(sitioNuevo(nombre), 'receta.yaml')
  escribirReceta(ruta, plantillaDe(nombre))
  return ruta
}

// El archivo propio que se edita. Si es de serie, hace antes la copia, con sus ficheros,
// y dice dónde: gana a la de serie.
export function prepararEdicion(nombre: string): { ruta: string; copia?: string } {
  const r = ejecutable(nombre) ?? falla('NO_EXISTE', nombre, `no hay ninguna receta «${nombre}»; para una nueva: nubeiro receta nueva ${nombre}`)
  const propia = fuentes.get(r)?.ruta
  if (propia) return { ruta: propia }
  // MOTIVO -> Una pieza va suelta en piezas/, con los ficheros que nombra. Go copia la
  // carpeta de piezas entera como si fuera una receta y edita un archivo que no existe.
  const dir = esReceta(r) ? join(carpetaPropia, 'recetas', r.receta) : join(carpetaPropia, 'piezas'), { archivo, junto } = ficherosDe(r)
  try {
    mkdirSync(dir, { recursive: true, mode: 0o700 })
    for (const [fichero, texto] of [...junto, [basename(archivo), junto.get(basename(archivo))!] as const]) {
      // GUARD -> Un fichero que ya está es de otra pieza propia: se queda como está.
      if (fichero === basename(archivo) || !existsSync(join(dir, fichero))) writeFileSync(join(dir, fichero), texto, { mode: 0o600 })
    }
  } catch (e) { throw new ErrorOpcion('COPIA_FALLA', razonFichero(e, dir), '', 1) }
  recargar()
  const ruta = join(dir, basename(archivo))
  return { ruta, copia: conTilde(esReceta(r) ? dir : ruta) }
}

// Lo que dice el validador de una recién escrita; si ni se lee, eso es su error.
export function avisosDe(nombre: string): Aviso[] {
  prepararHogar()
  const suyos = ['recetas', 'borradores'].map(c => join(carpetaPropia, c, nombre, 'receta.yaml')).concat(join(carpetaPropia, 'piezas', nombre + '.yaml'))
  const roto = erroresCatalogo.find(e => suyos.includes(e.ruta)), r = ejecutable(nombre)
  if (roto) return [{ ruta: roto.ruta, linea: 0, razon: 'no se lee: ' + roto.razon }]
  return r ? validar(r, Object.keys(hogar().perfil.patrones ?? {})) : [{ ruta: '', linea: 0, razon: 'no ha quedado escrita' }]
}

// Cómo ha quedado una receta, en una línea.
export function decirComoQueda(nombre: string) {
  try {
    recargar()
    const avisos = avisosDe(nombre), errores = avisos.filter(a => !a.leve), [primero] = errores
    if (!primero) return `«${nombre}»: sin errores · ${cuenta(avisos.length, 'aviso', 'avisos')}`
    if (!primero.linea) return `«${nombre}» ${primero.ruta ? primero.razon : 'ya no está'}`
    return `«${nombre}»: ${contar(errores.length, 'error', 'errores')} · línea ${primero.linea}: ${primero.razon}`
  } catch (e) { return (e as Error).message }
}

// -----------------------------------------------------------------------------
// QUITAR Y FIJAR
// -----------------------------------------------------------------------------

// Una receta, no una pieza, y que sea tuya: las de serie ni se quitan ni se fijan.
function suReceta(nombre: string, paraQue: string) {
  const r = todas.find(r => r.receta === nombre) ?? falla('NO_EXISTE', nombre, `no hay ninguna receta «${nombre}»; mira «nubeiro recetas»`)
  const ruta = fuentes.get(r)?.ruta ?? falla('DE_SERIE', nombre, `es de serie: ${paraQue}`)
  return { r, dir: dirname(ruta) }
}

// Una carpeta que el catálogo no usa: no se lee o la tapa otra con su nombre.
// BLINDAJE -> Con el nombre se arma una ruta que se borra entera: sin barras ni puntos.
function carpetaSinUso(nombre: string) {
  if (!valeNombre(nombre)) return
  const r = todas.find(r => r.receta === nombre), usada = r && fuentes.get(r)?.ruta
  return ['borradores', 'recetas'].map(c => join(carpetaPropia, c, nombre)).find(dir => existsSync(join(dir, 'receta.yaml')) && join(dir, 'receta.yaml') !== usada)
}

function borrar(dir: string, nombre: string) {
  try { rmSync(dir, { recursive: true }) } catch (e) { falla('NO_SE_QUITA', nombre, razonFichero(e, dir)) }
}

// Borra la carpeta de una receta de este equipo, y nada de la cuenta. Dice qué ha
// quitado y con qué consecuencia.
export function quitarReceta(nombre: string): { ruta: string; nota: string } {
  let suya: ReturnType<typeof suReceta>
  try { suya = suReceta(nombre, 'solo se quitan las tuyas') }
  catch (e) {
    const sinUso = carpetaSinUso(nombre)
    if (!sinUso) throw e
    borrar(sinUso, nombre)
    recargar()
    return { ruta: conTilde(sinUso), nota: 'no se usaba' }
  }
  const { r, dir } = suya, debajo = recetaDeSerie(nombre)
  // GUARD -> Seguir y limpiar una ejecución necesitan su receta. Si debajo queda la de
  // serie, o solo calcula, no hay nada que perder.
  const pendiente = !debajo && !soloCalcula(r) && leerEjecuciones().find(e => e.receta === nombre && e.proveedor === basename(carpetaPropia) && ['en marcha', 'a medias', 'hecha'].includes(e.estado))
  if (pendiente) falla('TIENE_EJECUCIONES', nombre, `la ejecución ${pendiente.numero} está «${pendiente.estado}» y sin su receta no se sigue ni se limpia; antes: nubeiro limpiar ${pendiente.numero}`)
  // BLINDAJE -> Solo la carpeta de esa receta, dentro de la configuración.
  if (basename(dir) !== nombre || !/^[^/.][^/]*\/(recetas|borradores)\/[^/]+$/.test(relative(configuracion, dir))) falla('NO_SE_QUITA', nombre, `su carpeta no es la de una receta propia: ${conTilde(dir)}`)
  borrar(dir, nombre)
  let nota = ''
  // Las variantes guardadas valen también para la de serie: con ella se quedan.
  if (debajo) nota = 'tu copia: vuelve la de serie'
  else try { rmSync(join(carpetaPropia, 'variantes', nombre + '.yaml')); nota = 'con sus variantes guardadas' } catch { /* no tenía */ }
  recargar()
  return { ruta: conTilde(dir), nota }
}

// Pasa un borrador a recetas/, con sus ficheros, y dice dónde queda.
export function fijarReceta(nombre: string) {
  const { r, dir } = suReceta(nombre, 'ya está en el catálogo'), destino = join(carpetaPropia, 'recetas', nombre)
  if (!r.borrador) falla('YA_FIJADA', nombre, 'ya está fijada, con las demás')
  if (existsSync(destino)) falla('NO_SE_FIJA', nombre, `rename ${dir} ${destino}: file exists`)
  try {
    mkdirSync(dirname(destino), { recursive: true, mode: 0o700 })
    renameSync(dir, destino)
  } catch (e) { falla('NO_SE_FIJA', nombre, razonFichero(e, destino)) }
  recargar()
  return conTilde(destino)
}
