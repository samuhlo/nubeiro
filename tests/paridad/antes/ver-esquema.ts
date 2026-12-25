// Los esquemas como en Go, escritos a mano en cada receta: ocupa el sitio de
// src/ver-esquema.ts en el ejecutable que se compara con la referencia. Así una diferencia en
// una vista que enseña un esquema es de la vista. El de los pasos se prueba en
// tests/esquema.test.ts.

import type { Pieza, Receta } from '../../../src/catalogo'
import { soloCalcula } from '../../../src/catalogo'
import { gris } from '../../../src/color'
import type { Formulario } from '../../../src/valores'

const lineas = (r: Receta | Pieza, como = gris) => r.esquema?.trim() ? r.esquema.replace(/^\n+|\n+$/g, '').split('\n').map(l => como(l.trimEnd())) : []

export const esquemaVivo = (form: Formulario, _columnas: number, { color = true }: { alto?: number; color?: boolean } = {}) => lineas(form.receta, color ? gris : l => l)
export const hayEsquema = (_form: Formulario) => false
export const esquemaParaLeer = (r: Receta | Pieza) => lineas(r)
export const esquemaDeSerie = (r: Receta | Pieza, _columnas: number) => ({ lineas: lineas(r, l => l), delante: true })

export function avisosEsquema(r: Receta): { razon: string; leve: boolean }[] {
  const razon = 'no tiene «esquema»: el dibujo de lo que monta, para su ficha'
  const suyos = !r.esquema?.trim() && r.pasos.some(p => !p.calcula) ? [{ razon, leve: true }] : []
  const ancho = Math.max(...(r.esquema ?? '').split('\n').map(l => [...l.replace(/ +$/, '')].length))
  if (ancho > 72) suyos.push({ razon: `el esquema tiene ${ancho} columnas y caben 72`, leve: false })
  else if (ancho > 44) suyos.push({ razon: `el esquema tiene ${ancho} columnas: en la ficha de una terminal de 80 caben 44`, leve: true })
  return suyos
}

export const pedirEsquema = 'lleva «describe» (qué monta y cuándo se usa, en dos o tres frases), «resumen», «servicios» y «esquema», '
  + 'el dibujo en texto de lo que monta, con sus cajas y quién habla con quién, de 44 columnas como mucho y escrito con «esquema: |2». '
export function faltaEsquema(r: Receta | Pieza) {
  if (r.esquema?.trim() || soloCalcula(r as Receta)) return
  return { falta: 'su esquema', paraLaIA: ['no tiene «esquema»: el dibujo en texto de lo que monta, de 44 columnas como mucho, con «esquema: |2»'] }
}
