import { homedir } from 'node:os'
import { join } from 'node:path'
import d from '../catalogo/aws/emulador.yaml'
import proveedor from '../catalogo/aws/proveedor.yaml'
import { argumentos } from './argumentos'
import { ordenPerfil } from './contextos'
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
  return orden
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
  return fallo('ORDEN_NO_VALE', 'esta versión de desarrollo solo admite el emulador en seco')
}
