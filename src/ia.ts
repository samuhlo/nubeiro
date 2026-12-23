// =============================================================================
// [FLOW] IA EN MODO PLANO
// nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [m]|esfuerzo [nivel]]
// Elige con qué programa se pregunta. Entrar suelta la terminal al inicio de sesión de
// ese programa: nubeiro no entra en ninguna ia ni guarda claves.
// =============================================================================

import { cambiar } from './configuracion'
import { abrir } from './lanzar'
import { comoSeEntra, conQue, decirEstado, gruposDe, leerMotores, mirar, modelosDe, motorDesconocido, motorElegido, ordenDeEntrar, resolverModelo, rotulo, salir, type Mirado, type Motor } from './motores'
import { aplicarOpcion, hogarSinEncargo, mostrarOpcion, opciones } from './opciones'
import { mostrar } from './orden'
import { escribirFilas, escribirJSON, json, lista, type Fila } from './plano'
import { abrirHogar, falla } from './receta'

const uso = 'nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [<modelo>]|esfuerzo [<nivel>]] [--json]'
type Prefs = ReturnType<typeof abrirHogar>['prefs']

export async function ia(args: string[], temporal: string) {
  const enJSON = args.some(a => /^--?json$/.test(a)), [orden, ...resto] = args.filter(a => !/^--?json$/.test(a))
  if (orden !== undefined && !['motor', 'modelo', 'esfuerzo', 'entrar', 'salir'].includes(orden)) falla('ORDEN_DESCONOCIDA', uso, `orden: ia ${orden}`, 2)
  if (orden === 'motor' ? resto.length !== 1 : ['modelo', 'esfuerzo'].includes(orden) && resto.length > 1) falla('OPCION_NO_VALE', uso, '', 2)
  const { prefs } = abrirHogar(temporal), [dato] = resto
  switch (orden) {
    case undefined: return estado(prefs, enJSON)
    case 'motor': return cambiarla('ia.motor', dato, enJSON)
    case 'modelo': return dato === undefined ? listarModelos(prefs, enJSON) : elegirModelo(dato, prefs, enJSON)
    case 'esfuerzo': {
      const m = motorElegido(prefs.ia)
      if (dato !== undefined) return cambiarla('ia.esfuerzo', dato, enJSON)
      return listarDe(m, 'esfuerzo', 'nivel', m.esfuerzos ?? [], prefs.ia?.esfuerzo, m.de_serie?.esfuerzo, enJSON)
    }
    case 'entrar': return entrar(resto, prefs)
    case 'salir': {
      const m = pedido(resto, 'salir', 'de', prefs.ia?.motor)
      await salir(m)
      escribirFilas([{ marca: '[ok]', clave: m.nombre, valor: 'sesión cerrada' }])
    }
  }
}

async function cambiarla(clave: string, dato: string, enJSON: boolean) {
  const o = await aplicarOpcion(clave, dato)
  if (o) mostrarOpcion(o, enJSON)
}

async function listarModelos({ ia = {} }: Prefs, enJSON: boolean) {
  const m = motorElegido(ia), { modelos } = await modelosDe(m)
  if (!modelos) return escribirFilas([{ marca: '[--]', clave: m.nombre, valor: 'no dice cuáles son sus modelos · pon uno con: nubeiro ia modelo <modelo>' }])
  listarDe(m, 'modelo', 'modelo', modelos, ia.modelo, m.de_serie?.modelo, enJSON)
}

async function elegirModelo(escrito: string, { ia }: Prefs, enJSON: boolean) {
  const { modelo, aviso } = await resolverModelo(motorElegido(ia), escrito)
  cambiar('preferencias', [{ ruta: ['ia', 'modelo'], dato: modelo }])
  mostrarOpcion(opciones(hogarSinEncargo()).find(o => o.clave === 'ia.modelo')!, enJSON)
  if (aviso && !enJSON) console.log(`[--]   aviso       ${aviso}`)
}

function listarDe(m: Motor, que: string, dato: string, todos: string[], elegido = '', deSerie = '', enJSON: boolean) {
  if (enJSON) return todos.forEach(x => console.log(escribirJSON({ [que]: x, ...x === elegido && { en_uso: true } })))
  console.log(`nubeiro · ia · ${que}s de ${m.nombre}`)
  lista(todos.map(x => [x]), todos.indexOf(elegido))
  if (!elegido) console.log(`elige uno: nubeiro ia ${que} <${dato}> · sin elegir, ${deSerie || `el que ${m.nombre} use de serie`}`)
}

// El que se nombra o, si vale, el elegido.
function pedido(args: string[], verbo: string, con: string, elegido = '') {
  const motores = leerMotores(), nombre = args.length === 1 ? args[0] : args.length ? '' : elegido
  if (args.length !== 1 && !nombre) falla('OPCION_NO_VALE', `di ${con} cuál: nubeiro ia ${verbo} <motor>; están ${[...motores.keys()].join(', ')}`, '', 2)
  return motores.get(nombre) ?? motorDesconocido(motores, nombre)
}

async function entrar(args: string[], prefs: Prefs) {
  const m = pedido(args, 'entrar', 'con'), mirado = await conSesion(m), antes = prefs.ia?.motor ?? ''
  // El primero con el que se entra queda elegido.
  if (!antes) await aplicarOpcion('ia.motor', m.nombre)
  escribirFilas([{ marca: '[ok]', clave: m.nombre, valor: decirEstado(m, mirado, { ...prefs.ia, motor: antes || m.nombre }, prefs.agente).texto }])
  if (antes && antes !== m.nombre) console.log(`se sigue usando ${antes} · para cambiar: nubeiro ia motor ${m.nombre}`)
}

// Deja el motor con la sesión abierta. El resultado lo dice la sesión, no la salida del
// programa: hay inicios de sesión que terminan bien sin haber entrado.
async function conSesion(m: Motor): Promise<Mirado> {
  const detalle = `motor: ${m.nombre}`
  if (!Bun.which(m.programa)) falla('FALTA_PROGRAMA', 'no está instalado; instálalo y vuelve a entrar', `${detalle} · programa: ${m.programa}`)
  if (m.sesion?.orden) {
    const ya = await mirar(m)
    if (ya.sesion) return ya
    if (!m.entrar) falla('SIN_SESION', `no tiene sesión y no se abre desde nubeiro: ${comoSeEntra(m)}`, detalle)
  }
  if (m.entrar) {
    const orden = ordenDeEntrar(m)
    console.log(`nubeiro · ia · entrar · ${m.nombre}\n       $ ${mostrar(orden)}`)
    try { await abrir(orden[0], () => Bun.spawn(orden, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' })).exited }
    catch (e) { falla('AGENTE_FALLA', (e as Error).message, detalle) }
  }
  const mirado = await mirar(m)
  if (!mirado.sesion) falla('SIN_SESION', `el inicio de sesión no terminó; repite: nubeiro ia entrar ${m.nombre}`, detalle)
  return mirado
}

async function estado(prefs: Prefs, enJSON: boolean) {
  const { ia = {}, agente = '' } = prefs, grupos = gruposDe(leerMotores().values()), filas: Fila[] = []
  if (agente.trim()) filas.push({ marca: '[ok]', clave: 'agente', valor: `${agente.trim()} · escrito a mano: gana al motor`, origen: 'preferencias' })
  for (const { por, motores } of grupos) {
    if (grupos.some(g => g.por)) filas.push({ clave: '', suelta: '// ' + rotulo(por) })
    for (const m of motores) {
      const e = await mirar(m), { texto, listo } = decirEstado(m, e, ia, agente), enUso = ia.motor === m.nombre
      if (enJSON) {
        json({
          motor: m.nombre, titulo: m.titulo || undefined, programa: m.programa, por: m.por || undefined, instalado: e.instalado, sesion: e.sesion, dice: e.dice,
          ...enUso && { en_uso: true, ...conQue(m, ia) },
        })
      }
      filas.push({ marca: listo ? '[ok]' : '[--]', clave: m.nombre, valor: texto, origen: m.propio ? 'propia' : 'serie' })
    }
  }
  if (enJSON) return
  console.log('nubeiro · ia')
  escribirFilas(filas)
  if (!ia.motor && !agente.trim()) console.log('ningún motor elegido: nubeiro ia motor <nombre>')
}
