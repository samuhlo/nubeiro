// =============================================================================
// [UI] EJECUCIÓN EN MODO PLANO
// Lanza la ejecución y pinta lo que va pasando, una línea por tramo:
// «[ok]   vpc   vpc-0a1b2c3d». Las órdenes y el porqué van debajo de su línea;
// con --json, cada evento es una línea JSON y no hay nada más.
// =============================================================================

import { mkdirSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { reconectar } from './conectar'
import { enMarkdown, tabla as tablaDe } from './calculo'
import { esCalculo, type Paso, type Pieza, type Receta } from './catalogo'
import { partir } from './dibujo'
import { calculosDe, carpetaDe, hechos, type Ejecucion } from './ejecucion'
import { conTilde, estado, razonFichero } from './hogar'
import { ejecutar, ErrorPaso, Parada, type Evento } from './motor'
import { tituloDe } from './plan'
import { escribirJSON, fallo } from './plano'
import type { Opciones } from './receta'
import { lineaDe, type Trabajo } from './trabajo'
import type { Formulario } from './valores'
import { esquemaVivo } from './ver-esquema'

const largo = (s: string) => [...s].length
const sangria = ' '.repeat(7)
const json = (dato: unknown) => console.log(escribirJSON(dato))

export class Impresora {
  private pasos: Map<string, { titulo: string; explica: string }>
  private ancho: number
  private ordenes = new Map<string, string[]>()     // las de cada tramo, hasta que acaba
  private dichos = new Set<string>()                // pasos cuyo porqué ya se ha dicho

  constructor(pasos: Paso[], private ver: Pick<Opciones, 'ordenes' | 'explica' | 'json'>, ancho = 0) {
    this.pasos = new Map(pasos.map(p => [p.id, { titulo: tituloDe(p), explica: p.explica ?? '' }]))
    this.ancho = Math.max(ancho, ...[...this.pasos.values()].map(p => largo(p.titulo)))
  }

  tituloDe(paso: string) { return this.pasos.get(paso)?.titulo ?? '' }

  // El del paso y, si el tramo es parte de él, cuál: «reglas · 2», «nat gateway ·
  // ip elástica».
  private titulo({ paso, titulo, tramo = '' }: Evento) {
    const partes = tramo ? tramo.split('/').map(p => /^\d+$/.test(p) ? String(Number(p) + 1) : titulo) : []
    return [this.tituloDe(paso) || titulo, ...partes].join(' · ')
  }

  // De un texto de varias líneas, la primera va en la fila y el resto debajo.
  private linea(marca: string, titulo: string, texto = '') {
    const [primera, ...resto] = texto.replace(/\n+$/, '').split('\n')
    console.log((marca.padEnd(7) + titulo + (primera && ' '.repeat(Math.max(1, this.ancho + 3 - largo(titulo))) + primera)).replace(primera ? /$^/ : / +$/, ''))
    if (resto.join('\n')) for (const l of resto) console.log((sangria + l).replace(/ +$/, ''))
  }

  evento(e: Evento) {
    const titulo = this.titulo(e), { paso, tramo = '', orden = '', texto = '', region = '', sugiere } = e, clave = `${paso}|${tramo}` + (e.tipo.startsWith('borra') ? '|' + e.titulo : '')
    if (this.ver.json) return json({ tipo: e.tipo, paso, titulo, orden, texto, region, ...sugiere && { sugiere } })
    switch (e.tipo) {
      case 'orden': this.ordenes.set(clave, [...this.ordenes.get(clave) ?? [], orden]); return
      case 'esperando': return this.linea('[..]', titulo, texto || 'esperando')
      case 'hecho': this.linea('[ok]', titulo, texto); break
      case 'reutilizado': this.linea('[ok]', titulo, (texto && texto + ' · ') + 'ya existía, se reutiliza'); break
      case 'saltado': this.linea('[--]', titulo, 'no se hace'); break
      // La orden va debajo de la fila: se copia de ahí.
      case 'a mano': this.linea('[--]', titulo, `a mano: ${texto}` + (sugiere ? `\n$ ${sugiere}` : '')); break
      // Lo que se borra con varias órdenes (terminar y esperar) sale una vez.
      case 'borrando': {
        const suyas = this.ordenes.get(clave) ?? []
        if (!suyas.length) this.linea('[..]', titulo, 'borrando')
        this.ordenes.set(clave, [...suyas, orden])
        return
      }
      case 'borrado': this.linea('[ok]', titulo, 'borrado'); break
      default: return
    }
    this.explicar(paso)
    this.vaciar(clave)
  }

  private explicar(paso: string) {
    const explica = this.pasos.get(paso)?.explica
    if (!this.ver.explica || !explica || this.dichos.has(paso)) return
    this.dichos.add(paso)
    for (const l of partir(explica.trim().toLowerCase(), 70)) console.log(sangria + l)
  }

  private vaciar(clave: string) {
    if (this.ver.ordenes) for (const o of this.ordenes.get(clave) ?? []) console.log(`${sangria}$ ${o}`)
    this.ordenes.delete(clave)
  }

  // Las órdenes que quedan de un paso, tras un fallo.
  vaciarPaso(paso: string) {
    for (const clave of [...this.ordenes.keys()]) if (clave.startsWith(paso + '|')) this.vaciar(clave)
  }
}

// Hace los pasos que falten de una ejecución, recién numerada o a medias.
export async function correr(ej: Ejecucion, f: Formulario, t: Trabajo, o: Opciones) {
  const im = new Impresora(f.receta.pasos, o), { c } = t, calcula = esCalculo(f.receta)
  if (o.json) json({ tipo: 'inicio', ejecucion: ej.numero, receta: ej.receta, contexto: c.nombre, region: c.region })
  else if (calcula) console.log(`nubeiro · calculadora · ${ej.titulo}`)
  else console.log(`nubeiro · ${lineaDe(c.nombre, c.region, t.s)} · ejecución ${ej.numero}` + (ej.encargo ? ` · encargo ${ej.encargo}` : ''))
  let error: unknown
  try { await ejecutar(ej, f, t, { avisar: e => im.evento(e), reconectar: claro => reconectar(c.nombre, claro, ej.cuenta), hasta: o.hasta }) }
  catch (e) { error = e }
  if (error && !(error instanceof Parada)) process.exitCode = 1
  if (o.json) return acabarJSON(ej, error)
  if (error || !calcula) acabar(ej, error, im)
  for (const { calculo } of calculosDe(ej)) {
    console.log([`\n${ej.titulo} · al mes · tarifas del ${calculo.Fecha}`, ...tablaDe(calculo, o.ordenes), ...calculo.Notas ?? []].join('\n'))
  }
  // Un cálculo que falla no tiene nada que contar.
  if (!o.informe || calcula && error) return
  try { console.log('informe: ' + conTilde(escribirInforme(ej, f))) }
  catch (e) { fallo('INFORME_FALLA', (e as Error).message, '', 1) }
}

// Escribe el informe y dice dónde. El de un cálculo va con los de la calculadora,
// por su nombre: el siguiente del mismo lo pisa.
export function escribirInforme(ej: Ejecucion, f: Formulario) {
  const calculos = calculosDe(ej), ruta = calculos.length ? join(estado, 'calculos', ej.receta + '.md') : join(carpetaDe(ej), 'informe.md')
  const texto = calculos.map(({ paso, calculo }) => enMarkdown(calculo, `${ej.titulo} · ${paso.titulo}`)).join('') || informe(ej, f)
  try {
    mkdirSync(dirname(ruta), { recursive: true, mode: 0o700 })
    writeFileSync(ruta, texto, { mode: 0o600 })
  } catch (e) { throw new Error(razonFichero(e, ruta)) }
  return ruta
}

function acabarJSON(ej: Ejecucion, error: unknown) {
  const { numero: ejecucion, estado, pasos } = ej, fin: Record<string, unknown> = { tipo: 'fin', ejecucion, estado, hechos: hechos(ej), pasos: pasos.length }
  if (error instanceof Parada) {
    const { paso, manual, sugiere } = error
    fin.parada = { paso, sigue: `nubeiro seguir ${ejecucion}`, ...manual && { manual, ...sugiere && { sugiere } } }
  } else if (error) {
    fin.error = (error as Error).message
    if (error instanceof ErrorPaso) {
      // Lo que un agente necesita para corregir el valor y seguir.
      const { cambia, dice = '' } = error.fallo.arreglo ?? {}
      fin.paso = error.paso
      if (cambia) fin.arreglo = { cambia, dice, sigue: `nubeiro seguir ${ejecucion} --valor ${cambia}=…` }
    }
  }
  json(fin)
}

function acabar(ej: Ejecucion, error: unknown, im: Impresora) {
  const { numero, pasos } = ej, cuantos = `${hechos(ej)} de ${pasos.length}`
  if (!error) return console.log(`hecha · ${cuantos} · ejecución ${numero}`)
  if (error instanceof Parada) {
    return console.log(error.manual ? `parada en «${error.titulo}» · hazlo y sigue con: nubeiro seguir ${numero}`
      : `parada tras «${error.titulo}» · ${cuantos} · sigue con: nubeiro seguir ${numero}`)
  }
  if (!(error instanceof ErrorPaso)) return console.log(`[ERR] :: EJECUCION_FALLA :: ejecución: ${numero} · reason: ${(error as Error).message}`)
  const { codigo, claro, orden = '', caducada, arreglo } = error.fallo
  const detalle = [codigo, orden.trim().split(/\s+/).slice(0, 3).join(' ')].filter(Boolean).join(' · ')
  console.log(`[ERR] :: PASO_FALLO :: paso: ${im.tituloDe(error.paso)} · reason: ${claro}` + (detalle && ` (${detalle})`))
  im.vaciarPaso(error.paso)
  if (arreglo?.cambia) console.log(`arreglo: ${arreglo.dice || 'prueba otro valor'} · cambia «${arreglo.cambia}»: nubeiro seguir ${numero} --valor ${arreglo.cambia}=…`)
  else if (!caducada && ej.receta !== 'orden-libre') console.log(`la receta no trae arreglo para esto · pregunta: nubeiro arreglo ${numero}`)
  console.log(`lo creado se queda como está · sigue con: nubeiro seguir ${numero}`)
}

// Qué monta la receta, su esquema y cómo quedó.
function informe({ numero, titulo, estado }: Ejecucion, f: Formulario) {
  const describe = f.receta.describe?.trim().split(/\s+/).join(' '), esquema = esquemaVivo(f, 100, { color: false })
  return [`# ${titulo}`, ...describe ? [describe] : [], ...esquema.length ? ['```\n' + esquema.join('\n') + '\n```'] : [], `Ejecución ${numero}: ${estado}.`].join('\n\n') + '\n'
}
