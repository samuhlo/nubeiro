// =============================================================================
// [FLOW] ENUNCIADO
// nubeiro enunciado <fichero> pasa un enunciado a las palabras de nubeiro con ayuda de
// la ia: qué receta lo cubre, qué queda para piezas o a mano, y una hoja de valores. No
// lanza nada: deja la hoja para mirarla y lanzarla como siempre (ADR 0007).
// =============================================================================

import { readFileSync, statSync, writeFileSync } from 'node:fs'
import { basename } from 'node:path'
import { argumentos } from './argumentos'
import { llano } from './buscar'
import { todas, type Receta } from './catalogo'
import { escribirLinea, escribirHoja, leerHoja } from './hoja'
import { conTilde, razonFichero } from './hogar'
import { hayPrograma, lanzar } from './lanzar'
import type { Eleccion } from './motores'
import { contar, escribirFilas } from './plano'
import { catalogoParaAgente, preguntar, trasEtiqueta } from './preguntar'
import { abrirFormulario, abrirHogar, elegirVariante, falla, ponerContexto } from './receta'
import { buscarTrabajo } from './trabajo'
import { comoTexto, type Dato, type Formulario } from './valores'

type Requisitos = [que: string, como: string][]

export async function enunciado(args: string[], temporal: string, eleccion: Eleccion) {
  const o = argumentos(args, [], ['receta', 'variante', 'o'])
  if (o?.sueltos.length !== 1) return falla('FALTA_ENUNCIADO', 'di cuál: nubeiro enunciado <fichero de texto o pdf, o - para la entrada> [--receta r] [-o hoja.yaml]', '', 2)
  const [de] = o.sueltos, texto = await leerEnunciado(de), h = abrirHogar(temporal), nombre = de === '-' ? 'entrada' : basename(de)
  const pedir = (peticion: string) => preguntar(peticion, h.prefs, eleccion)
  let elegida = o.datos.get('receta') ?? '', variante = o.datos.get('variante') ?? '', requisitos: Requisitos = []
  if (!elegida) {
    const respuesta = await pedir(peticionDeReceta(texto))
    elegida = trasEtiqueta(respuesta, 'RECETA:')
    variante = trasEtiqueta(respuesta, 'VARIANTE:') || variante
    ;({ requisitos } = cortarRequisitos(respuesta))
    if (llano(variante) === 'ninguna') variante = ''
  }
  console.log('nubeiro · enunciado · ' + nombre)
  // GUARD -> Una receta que la ia se inventa no se usa.
  const receta = todas.find(r => r.receta === elegida)
  if (!receta) {
    escribirFilas([{ marca: '[--]', clave: 'receta', valor: 'ninguna cubre este enunciado: se hace con piezas y órdenes libres' }])
    pintarRequisitos(requisitos)
    return console.log('busca cada cosa con: nubeiro buscar <texto>')
  }
  if (!Object.hasOwn(receta.variantes ?? {}, variante)) variante = ''
  const t = await buscarTrabajo(h.perfil, {}).catch(() => undefined)
  const limpio = () => {
    const f = abrirFormulario(receta, h, `receta: ${receta.receta}`)
    if (t) ponerContexto(f, t.s.cuenta, t.c.region)
    elegirVariante(f, variante)
    return f
  }

  // La hoja de esa receta, con los datos del enunciado. Si algo no vale, una sola vuelta
  // para corregirlo, otra vez desde la hoja limpia.
  const peticion = peticionDeHoja(receta, escribirHoja(limpio()), texto, requisitos)
  const responder = async (peticion: string) => {
    const { antes, requisitos: corregidos } = cortarRequisitos(await pedir(peticion))
    if (corregidos.length) requisitos = corregidos
    return aplicar(limpio(), antes)
  }
  let propuesta = await responder(peticion)
  if (propuesta.malas.length) {
    const queja = propuesta.malas.map(m => `- ${m.clave}: ${m.dato} → ${m.porque}\n`).join('')
    propuesta = await responder(`${peticion}\n# Tu respuesta anterior tenía líneas que no valen\n${queja}Devuelve otra vez todas las líneas que cambian, ya corregidas.\n`).catch(() => propuesta)
  }
  const { buenas, malas } = propuesta, ruta = o.datos.get('o') || nombre.replace(/\.[^.]*$/, '') + '.hoja.yaml'
  const hoja = [
    `# hoja de valores · ${receta.titulo} · del enunciado ${nombre}`, '# propuesta por el agente: mírala antes de lanzarla', ...buenas,
  ].join('\n') + '\n'
  try { writeFileSync(ruta, hoja, { mode: 0o600 }) } catch (e) { falla('HOJA_NO_SE_ESCRIBE', razonFichero(e, ruta)) }
  escribirFilas([{ marca: '[ok]', clave: 'receta', valor: `${receta.receta} · ${receta.titulo}` + (variante && ` · variante ${variante}`) }])
  pintarRequisitos(requisitos)
  const despues = [
    ...malas.map(m => ({ marca: '[--]', clave: m.clave, valor: `${m.dato} · no vale y se queda fuera: ${m.porque}` })),
    { marca: '[ok]', clave: 'hoja', valor: `${conTilde(ruta)} · ${contar(buenas.length, 'valor', 'valores')} del enunciado` },
  ]
  // Alineadas con la de la receta, que ya ha salido.
  const ancho = Math.max('receta'.length, ...despues.map(d => [...d.clave].length)) + 3
  for (const { marca, clave, valor } of despues) console.log(marca.padEnd(7) + clave + ' '.repeat(ancho - [...clave].length) + valor)
  console.log(`mírala y cámbiala; después, en seco: nubeiro receta ${receta.receta}${variante && ` --variante ${variante}`} --hoja ${conTilde(ruta)} --en-seco`)
}

function pintarRequisitos(requisitos: Requisitos) {
  if (!requisitos.length) return
  const ancho = Math.max(...requisitos.map(([que]) => [...que].length))
  console.log(['requisitos', ...requisitos.map(([que, como]) => `  ${que}${' '.repeat(ancho - [...que].length)}    ${como}`)].join('\n'))
}

// -----------------------------------------------------------------------------
// LO QUE SE PIDE Y LO QUE CONTESTA
// -----------------------------------------------------------------------------

const peticionDeReceta = (texto: string) => 'Vas a ayudar a resolver un enunciado de prácticas de nube con nubeiro, una herramienta que monta infraestructura lanzando AWS CLI. '
  + 'Elige la receta del catálogo que cubre la mayor parte del enunciado y di qué pasa con cada requisito. Contesta solo con esta forma, en castellano:\n'
  + 'RECETA: <nombre de una receta de la lista, o ninguna>\nVARIANTE: <una de sus variantes, solo si el enunciado es esa misma práctica; si no, ninguna>\nREQUISITOS:\n'
  + `- <requisito, en pocas palabras> => <receta | pieza <nombre> | orden libre | dentro de la máquina | a mano>\n\n# Catálogo\n${catalogoParaAgente()}\n# Enunciado\n${texto}\n`

function peticionDeHoja({ receta }: Receta, hoja: string, texto: string, requisitos: Requisitos) {
  const peticion = 'Vas a rellenar la hoja de valores de una receta de nubeiro (una herramienta que monta infraestructura lanzando AWS CLI) con lo que pide un enunciado. '
    + 'La hoja de abajo trae todos los valores de la receta: «clave: dato # qué es [de dónde sale] · solo si <otro valor>». '
    + 'Devuelve solo las líneas que cambian, como «clave: dato», dentro de un bloque ```yaml. '
    + 'Pon a «sí» los sí/no de lo que el enunciado pide y a «no» los de lo que no pide; un valor «solo si X» solo cuenta con X a sí. '
    + 'Usa los nombres y los números exactos del enunciado. No añadas claves que no estén en la hoja ni comentarios.\n\n'
    + `# Hoja de valores de la receta «${receta}»\n${hoja}\n# Enunciado\n${texto}\n`
  // MOTIVO -> El reparto se hizo antes de ver la hoja, sin saber qué monta la receta con
  // sus sí/no. Con ella delante se corrige, en la misma petición.
  if (!requisitos.length) return peticion
  return `${peticion}\n# Reparto de los requisitos, hecho antes de ver la hoja\n${requisitos.map(([que, como]) => `- ${que} => ${como}\n`).join('')}`
    + 'Después del bloque de yaml, escribe «REQUISITOS:» y ese reparto otra vez, con las mismas líneas y la misma forma, corregido: '
    + 'lo que la receta deja hecho con la hoja que devuelves es «receta»; lo demás se queda como estaba.\n'
}

// Separa el reparto, que son las líneas «- requisito => quién lo hace» tras «REQUISITOS:».
function cortarRequisitos(respuesta: string) {
  const lineas = respuesta.split('\n'), i = lineas.findIndex(l => l.trim().toUpperCase().startsWith('REQUISITOS:'))
  if (i < 0) return { antes: respuesta, requisitos: [] as Requisitos }
  const requisitos = lineas.slice(i + 1).map(l => l.trim()).filter(l => l.startsWith('-')).map((l): Requisitos[number] => {
    const corte = l.indexOf('=>')
    return corte < 0 ? [l.slice(1).trim(), ''] : [l.slice(1, corte).trim(), l.slice(corte + 2).trim()]
  })
  return { antes: lineas.slice(0, i).join('\n'), requisitos }
}

// Lo de dentro de su bloque de código o, si contestó sin él, todo.
export function bloqueYAML(respuesta: string) {
  const [, dentro = respuesta] = /```(?:yaml)?([\s\S]*?)(?:```|$)/.exec(respuesta.slice(Math.max(0, respuesta.indexOf('```yaml')))) ?? []
  return dentro
}

// Pone lo que propone la ia como si lo escribiera una persona. Da las líneas de la hoja
// con lo que vale, y lo que no con su porqué.
function aplicar(f: Formulario, respuesta: string) {
  const buenas: string[] = [], malas: { clave: string; dato: string; porque: string }[] = []
  let lineas: { clave: string; valor: Dato }[]
  try { lineas = leerHoja(bloqueYAML(respuesta)) } catch (e) { return { buenas, malas: [{ clave: '(toda la respuesta)', dato: '', porque: 'no es una hoja: ' + (e as Error).message }] } }
  for (const { clave, valor } of lineas) {
    const dato = comoTexto(valor), suyo = f.valor(clave)
    try {
      if (!suyo) throw new Error('la receta no tiene ese valor')
      f.cambiar(clave, dato)
      buenas.push(escribirLinea(clave, valor, suyo.titulo))
    } catch (e) { malas.push({ clave, dato, porque: (e as Error).message }) }
  }
  return { buenas, malas }
}

// Un fichero de texto, un pdf (con pdftotext) o la entrada.
export async function leerEnunciado(ruta: string) {
  const mal = (razon: string) => falla('ENUNCIADO_NO_SE_LEE', razon, ruta === '-' ? '' : `enunciado: ${ruta}`, 2)
  if (ruta === '-') {
    const texto = await Bun.stdin.text()
    return texto.trim() ? texto : mal('no ha llegado nada por la entrada')
  }
  try { statSync(ruta) } catch (e) { mal(razonFichero(e, ruta)) }
  if (/\.pdf$/i.test(ruta)) {
    if (!hayPrograma('pdftotext')) mal('para leer un pdf hace falta pdftotext (poppler); o pásalo a texto y dame el .txt')
    const r = await lanzar({ args: ['pdftotext', '-layout', ruta, '-'] }).catch(() => undefined)
    return !r || r.codigo ? mal('pdftotext no ha podido leerlo') : r.salida
  }
  try { return readFileSync(ruta, 'utf8') } catch (e) { return mal(razonFichero(e, ruta)) }
}
