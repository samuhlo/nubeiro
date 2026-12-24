// =============================================================================
// [FLOW] PREGUNTAR A LA IA
// Una pregunta es un proceso al que le entra texto y del que sale texto, sin
// herramientas. La ia propone; nubeiro mira que lo propuesto valga y lo lanza quien
// confirma (ADR 0007).
// nubeiro pregunta <texto> · nubeiro arreglo <n>
// =============================================================================

import skill from '../skills/nubeiro/SKILL.md' with { type: 'text' }
import { ejecutable, nombreProveedor, piezas, todas } from './catalogo'
import { clavesDe } from './decodificar'
import type { Ejecucion } from './ejecucion'
import { hayPrograma, lanzar } from './lanzar'
import { llano } from './buscar'
import { comoSeEntra, conQue, exigirEsfuerzo, mirar, motorElegido, ordenDePreguntar, type Eleccion, type Motor } from './motores'
import { copiable, partir } from './orden'
import { escribirFilas } from './plano'
import { abrirHogar, falla } from './receta'
import { buscarEjecucion, perfilDe, restaurar } from './seguir'

export type Prefs = ReturnType<typeof abrirHogar>['prefs']

// GUARD -> Lo que se manda lo arma nubeiro línea a línea con lo que cada orden decide
// enseñar: nunca credenciales ni ficheros de ~/.aws.
export async function preguntar(peticion: string, prefs: Prefs, eleccion: Eleccion, señal?: AbortSignal) {
  const { args, motor } = ordenDe(prefs, eleccion), [programa] = args, detalle = `agente: ${programa}`
  if (!hayPrograma(programa)) falla('SIN_AGENTE', 'no está instalado', detalle)
  let r: Awaited<ReturnType<typeof lanzar>>
  try { r = await lanzar({ args, entrada: peticion }, señal) }
  catch (e) { return falla(señal?.aborted ? 'CANCELADO' : 'AGENTE_FALLA', señal?.aborted ? 'se dejó de esperar a la ia' : (e as Error).message, señal?.aborted ? '' : detalle) }
  if (señal?.aborted) falla('CANCELADO', 'se dejó de esperar a la ia')
  const respuesta = r.salida.trim()
  if (!r.codigo && (respuesta || !motor)) return respuesta
  // MOTIVO -> La sesión se mira solo cuando algo falla: preguntar bien no cuesta un
  // proceso más.
  if (motor && !(await mirar(motor)).sesion) falla('SIN_SESION', `no has entrado o la sesión se acabó; ${comoSeEntra(motor)}`, `motor: ${motor.nombre}`)
  // Hay programas que dicen el fallo por la salida y no por la de errores.
  return falla('AGENTE_FALLA', r.codigo ? `terminó con salida ${r.codigo}: ${enUnaLinea(r.error) || enUnaLinea(respuesta)}` : 'no contestó nada', detalle)
}

// La orden escrita a mano en «agente», si la hay, o la del motor elegido.
function ordenDe({ agente = '', ia = {} }: Prefs, eleccion: Eleccion): { args: string[]; motor?: Motor } {
  const linea = agente.trim()
  if (linea) {
    if (eleccion.modelo || eleccion.esfuerzo) falla('OPCION_NO_VALE', 'con «agente:» escrito a mano, el modelo y el esfuerzo van en esa línea; quítala para usar el motor (nubeiro opciones agente --quitar)', '', 2)
    try { return { args: partir(linea) } } catch { falla('SIN_AGENTE', `«agente: ${linea}» no se entiende como una orden`) }
  }
  // Lo pedido para esta orden gana a lo guardado, y lo guardado a lo de serie.
  const motor = motorElegido(ia), e = conQue(motor, eleccion, ia)
  if (eleccion.esfuerzo) exigirEsfuerzo(motor, eleccion.esfuerzo)
  return { args: ordenDePreguntar(motor, e), motor }
}

// El fallo va en una línea [ERR] y no puede partirla.
const enUnaLinea = (texto: string) => texto.split('\n').map(l => l.trim()).filter(l => l && !l.startsWith('[WARN]')).join(' · ')
export const seguida = (texto = '') => texto.trim().split(/\s+/).filter(Boolean).join(' ')

// Lo que hay: cada receta con sus variantes y qué monta, y cada pieza con sobre qué actúa.
export function catalogoParaAgente() {
  const linea = (partes: (string | false | undefined)[]) => '- ' + partes.filter(Boolean).join(' · ') + '\n'
  const recetas = todas.map(r => { const vs = clavesDe(r.variantes); return linea([r.receta, r.titulo, vs.length > 0 && 'variantes: ' + vs.join(', '), seguida(r.describe)]) })
  return `## Recetas\n${recetas.join('')}\n## Piezas\n${piezas.map(p => linea([p.pieza, p.titulo, p.sobre && 'sobre ' + p.sobre, seguida(p.describe)])).join('')}`
}

// La skill sin su ficha: lo que un agente tiene que saber de nubeiro.
export function comoSeUsa() {
  const texto = String(skill), partes = texto.split('---\n')
  return (partes.length > 2 ? partes.slice(2).join('---\n') : texto).trim()
}

export async function pregunta(args: string[], temporal: string, eleccion: Eleccion) {
  if (!args.length) falla('FALTA_TEXTO', 'di qué: nubeiro pregunta cómo monto un bucket con versiones', '', 2)
  console.log(await preguntar('Eres la ayuda de nubeiro, una herramienta de terminal que monta y revisa infraestructura en la nube lanzando AWS CLI. '
    + 'Contesta en castellano, corto, con las órdenes de nubeiro exactas para copiar. '
    + 'Usa solo recetas, piezas y opciones que salgan abajo; si nubeiro no tiene con qué hacer algo, dilo y da la orden libre (nubeiro orden -- aws …).\n\n'
    + `# Cómo se usa nubeiro\n${comoSeUsa()}\n\n# Lo que hay en su catálogo\n${catalogoParaAgente()}\n# Pregunta\n${args.join(' ')}\n`, abrirHogar(temporal).prefs, eleccion))
}

// Lo que va detrás de «CAUSA:» en su línea; si sale varias veces, lo último.
export const trasEtiqueta = (respuesta: string, etiqueta: string) =>
  respuesta.split('\n').map(l => l.trim()).findLast(l => l.toUpperCase().startsWith(etiqueta))?.slice(etiqueta.length).trim() ?? ''

function pasoFallado(ej: Ejecucion) {
  for (const paso of ej.pasos) {
    const fallo = paso.error ?? paso.tramos.find(t => t.error)?.error
    if (fallo) return { paso, fallo }
  }
}

// Por qué falló una ejecución y cómo seguir. Si propone cambiar un valor, nubeiro mira
// que valga; seguir lo decide quien lee.
export async function arreglo(args: string[], temporal: string, eleccion: Eleccion) {
  if (args.length !== 1) falla('OPCION_NO_VALE', 'di qué ejecución: nubeiro arreglo <n>', '', 2)
  const h = abrirHogar(temporal), ej = buscarEjecucion(args[0]), { numero, titulo } = ej, fallado = pasoFallado(ej)
  if (!fallado) return falla('NADA_QUE_ARREGLAR', `está «${ej.estado}»: no tiene ningún paso que haya fallado`, `ejecución: ${numero}`)
  if (ej.proveedor !== nombreProveedor) falla('SIN_PROVEEDOR', `no hay proveedor «${ej.proveedor}»`)
  let f: ReturnType<typeof restaurar>
  try { f = restaurar(ej, perfilDe(h, ej)) } catch (e) { return falla('RECETA_ROTA', (e as Error).message) }
  const { paso, fallo } = fallado, explica = seguida(ejecutable(ej.receta)?.pasos.find(p => p.id === paso.id)?.explica)
  const respuesta = await preguntar('Una receta de nubeiro (una herramienta que monta infraestructura lanzando AWS CLI) ha fallado en un paso. '
    + 'Di por qué y cómo se arregla. Contesta solo con estas tres líneas, en castellano:\n'
    + 'CAUSA: <una frase>\nARREGLO: <qué hacer, en una o dos frases>\n'
    + 'VALOR: <clave>=<dato>   (solo si cambiando uno de los valores de la receta se arregla; si no, «VALOR: ninguno»)\n\n'
    + `# Receta\n${titulo} · paso «${paso.titulo}»\n${explica && explica + '\n'}`
    + `\n# Orden que falló\n${fallo.orden ?? ''}\n\n# Error\n${fallo.codigo} · ${fallo.claro}\n${fallo.mensaje ?? ''}\n`
    + `\n# Valores de la receta (clave · qué es · dato)\n${f.valores.filter(v => f.visible(v.nombre)).map(v => `${v.nombre} · ${v.titulo} · ${v.texto}\n`).join('')}`, h.prefs, eleccion)
  const causa = trasEtiqueta(respuesta, 'CAUSA:'), propone = trasEtiqueta(respuesta, 'ARREGLO:'), valor = trasEtiqueta(respuesta, 'VALOR:')
  console.log(`nubeiro · arreglo · ejecución ${numero} · paso «${paso.titulo}»`)
  // Si no ha seguido la forma pedida, se enseña lo que dijo.
  if (!causa && !propone) return console.log(respuesta)
  console.log(`causa: ${causa}\narreglo: ${propone}`)
  const corte = valor.indexOf('='), clave = valor.slice(0, corte).trim(), dato = valor.slice(corte + 1)
  if (corte < 0 || !clave || llano(valor) === 'ninguno') return
  try { f.cambiar(clave, dato) }
  catch (e) { return escribirFilas([{ marca: '[--]', clave: 'valor', valor: `${valor} · no vale: ${(e as Error).message}` }]) }
  escribirFilas([{ marca: '[ok]', clave: 'valor', valor: `${valor} · vale para la receta` }])
  console.log(`si te convence: nubeiro seguir ${numero} --valor ${copiable(`${clave}=${dato}`)}`)
}
