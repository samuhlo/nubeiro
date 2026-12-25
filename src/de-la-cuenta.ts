// =============================================================================
// [API] LO QUE YA ESTÁ EN LA CUENTA
// Los recursos de un tipo, para elegir uno como valor sin copiar su id. Solo lee.
// =============================================================================

import { buscarRecurso, piezas, type Receta } from './catalogo'
import { Explorador, llamarse, type Elemento } from './explorar'
import { hechosDe, idDe } from './montaje'
import type { Trabajo } from './trabajo'

type Definicion = NonNullable<Receta['valores']>[string]
export interface DeLaCuenta { id: string; nombre: string; texto: string; red?: string }

export const teclaCuenta = ' · c elegir de la cuenta'

// De qué tipo es lo que se puede elegir para ese valor, si se puede.
// GUARD -> En la cuenta se conoce un recurso por el id con el que se lista. A un texto que
// pide otra cosa (el arn de un rol, que se lista por su nombre) no le vale.
export function tipoElegible(valor: string, def: Definicion) {
  const r = typeof def.de === 'string' ? buscarRecurso(def.de) : undefined
  if (!r) return
  if (def.tipo === 'recurso' || def.tipo === 'lista') return r.recurso
  return piezas.some(p => hechosDe(p).some(h => h.tipo === r.recurso && idDe(h) && (idDe(h) === valor || !h.guarda[valor]))) ? r.recurso : undefined
}

// Las direcciones que ocupa, si una de sus columnas lo dice.
const redDe = (e: Elemento) => e.columnas.find(c => /^\d+(\.\d+){3}\/\d+$/.test(c))

// Las redes que ya hay dentro de uno. Si no se dejan mirar, ninguna: AWS lo dirá al crear.
export async function redesDentro(t: Trabajo, tipo: string, id: string) {
  const x = new Explorador(t), van = (buscarRecurso(tipo)?.detalle ?? []).filter(d => d.recurso && buscarRecurso(d.recurso)?.dibujo?.dentro_de?.includes(tipo) && d.filtro)
  return (await Promise.all(van.map(d => x.lista(d.recurso!, d.filtro, { id })))).flatMap(l => l.elementos.flatMap(e => redDe(e) ?? []))
}

export async function recursosDe(t: Trabajo, tipo: string): Promise<DeLaCuenta[]> {
  const { elementos, error } = await new Explorador(t).lista(tipo), r = buscarRecurso(tipo)!
  if (error !== undefined) throw new Error(`no se han podido mirar: ${error}`)
  if (!elementos.length) throw new Error(`no hay ${r.plural || r.titulo} en ${t.c.nombre} · ${t.c.region}`)
  return elementos.map(e => ({ id: e.id, nombre: e.nombre, red: redDe(e), texto: [llamarse(e), ...e.nombre && e.nombre !== e.id ? [e.id] : []].join(' · ') }))
}
