// =============================================================================
// [UI] EL ESQUEMA EN SU SITIO
// Qué esquema enseña cada receta: el que sale de sus pasos o, si alguno no dice qué monta,
// el escrito a mano. Lo usan la ficha, la lectura, el informe, los valores, el validador y
// lo que se le pide a la ia.
// =============================================================================

import { esReceta } from './adjuntos'
import { soloCalcula, type Pieza, type Receta } from './catalogo'
import { gris } from './color'
import { esquemaDe, pasosSinDibujo, pintarEsquema } from './esquema'
import { hogar } from './opciones'
import { Formulario } from './valores'

const limpio = (texto = '') => texto.replace(/^\n+|\n+$/g, '').split('\n').map(l => l.trimEnd())
const aMano = (r: Receta | Pieza) => !!r.esquema?.trim() && pasosSinDibujo(r).length > 0

// Con los valores de ahora. Nada si no monta nada o si algo del perfil no deja saberlo: el
// esquema acompaña, no puede impedir ver lo demás.
const vivos = new WeakMap<Formulario, { con: string; pintados: Map<string, string[]> }>()
export function esquemaVivo(form: Formulario, columnas: number, { alto, color = true }: { alto?: number; color?: boolean } = {}): string[] {
  if (!esReceta(form.receta)) return []
  if (aMano(form.receta)) return limpio(form.receta.esquema).map(l => color ? gris(l) : l)
  // Se repinta con cada tecla y colocar las cajas cuesta: solo se hace si cambia un valor.
  const con = JSON.stringify([form.resolver('{cuenta} {region}'), ...form.valores.map(v => v.dato)])
  let suyos = vivos.get(form)
  if (suyos?.con !== con) vivos.set(form, suyos = { con, pintados: new Map() })
  const clave = `${columnas} ${alto} ${color}`, hecho = suyos.pintados.get(clave)
  if (hecho) return hecho
  let lineas: string[] = []
  try { lineas = pintarEsquema(form, columnas, { alto, color }).lineas } catch { /* sin esquema */ }
  suyos.pintados.set(clave, lineas)
  return lineas
}

export function hayEsquema(form: Formulario) {
  if (!esReceta(form.receta)) return false
  try { return aMano(form.receta) || esquemaDe(form).cajas.length > 0 } catch { return false }
}

// Con los valores de serie. «delante» es si va antes que la explicación: uno a mano es corto;
// el que sale de los pasos puede ser largo, y va el último.
const deSerie = new WeakMap<object, { con: string; form: Formulario }>()
export function esquemaDeSerie(r: Receta | Pieza, columnas: number) {
  let lineas: string[] = []
  if (esReceta(r)) try {
    const { perfil } = hogar(), con = JSON.stringify(perfil)
    let suyo = deSerie.get(r)
    if (suyo?.con !== con) deSerie.set(r, suyo = { con, form: new Formulario(r, perfil) })
    lineas = esquemaVivo(suyo.form, columnas)
  } catch { /* lo del perfil ya se dice en otro sitio */ }
  return { lineas, delante: aMano(r) }
}

// Al leer la receta, tan ancho como su texto.
export const esquemaParaLeer = (r: Receta | Pieza) => esquemaDeSerie(r, 72).lineas

// Lo que dice «receta comprobar».
export function avisosEsquema(r: Receta): { razon: string; leve: boolean }[] {
  const sin = pasosSinDibujo(r)
  if (!sin.length) return []
  if (!r.esquema?.trim()) return [{ razon: `el esquema sale incompleto: ${sin.map(id => `«${id}»`).join(', ')} no dice${sin.length > 1 ? 'n' : ''} qué monta (dibuja: …)`, leve: true }]
  const ancho = Math.max(...limpio(r.esquema).map(l => [...l].length))
  if (ancho > 72) return [{ razon: `el esquema tiene ${ancho} columnas y caben 72`, leve: false }]
  return ancho > 44 ? [{ razon: `el esquema tiene ${ancho} columnas: en la ficha de una terminal de 80 caben 44`, leve: true }] : []
}

// Lo que se le pide a la ia y, si no lo hizo, cómo se le dice.
export const pedirEsquema = 'lleva «describe» (qué monta y cuándo se usa, en dos o tres frases), «resumen» y «servicios». '
  + 'No escribas «esquema»: nubeiro lo dibuja a partir de los pasos. Para eso, cada paso con su propia «orden» lleva «dibuja», que dice qué pone en el dibujo. '
export function faltaEsquema(r: Receta | Pieza) {
  const sin = soloCalcula(r as Receta) ? [] : pasosSinDibujo(r)
  if (!sin.length || r.esquema?.trim()) return
  return { falta: 'su esquema entero', paraLaIA: sin.map(id => `el paso «${id}» lanza una orden y no lleva «dibuja»: qué pone en el esquema, o «dibuja: "no"» si nada`) }
}
