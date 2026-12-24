// =============================================================================
// [CORE] PLAN
// Qué haría una receta con estos valores y qué órdenes lanzaría, sin lanzarlas.
// Lo que todavía no se sabe sale como «<nombre>».
// =============================================================================

import { fichero, completa, rutaDe } from './adjuntos'
import { buscarPieza, ordenMiIP, type Paso, type Pieza } from './catalogo'
import { ordenPerfil, type Contexto } from './contextos'
import { lanzar, mostrar, partir } from './orden'
import { Sustitucion, type Entorno } from './sustituir'
import { Formulario } from './valores'

export interface Lugar extends Pick<Contexto, 'perfil' | 'region' | 'esEmulador'> { cuenta: string }
export interface PasoPlan {
  numero: number
  id: string
  titulo: string
  explica: string
  region: string
  hace: boolean                 // no, si su «cuando» lo deja fuera
  ordenes: string[]
  manual: string
  sugiere: string               // la orden que un paso a mano enseña para copiarla
}

const una = (s = '') => s.trim().split(/\s+/).join(' ')
export const tituloDe = (p: Paso) => p.titulo || p.id || ''

// Un paso que no crea nada: mira si existe con su misma orden.
export const soloLee = (p: Paso) => !!p.existe && una(p.existe) === una(p.orden)

export function ordenCon(p: Paso, f: Formulario) {
  return Object.entries(p.opciones ?? {}).reduce((orden, [cuando, opcion]) =>
    f.cumple(cuando.split(',')) ? orden.replace(/[ \n]+$/, '') + ' ' + opcion : orden, p.orden ?? '')
}

// La ip pública desde la que se trabaja. No pasa por la guardia del emulador: no
// es una dirección que haya dado él, y la orden no lleva ningún perfil.
export async function preguntarIP() {
  const r = await lanzar({ args: partir(ordenMiIP) })
  if (r.codigo) throw new Error(`«${ordenMiIP}» terminó con salida ${r.codigo}`)
  return r.salida.trim()
}

export async function planear(f: Formulario, lugar: Lugar) {
  const { receta } = f, plan: PasoPlan[] = []
  const entorno = (form: Formulario, region: string, ruta: string, mas: Partial<Entorno> = {}) => new Sustitucion({
    form, region, guardados: {}, cuenta: lugar.cuenta, miIP: preguntarIP, leerFichero: nombre => fichero(ruta, nombre), ...mas,
  })
  for (const [i, p] of receta.pasos.entries()) {
    const paso: PasoPlan = {
      numero: i + 1, id: p.id ?? '', titulo: tituloDe(p), explica: p.explica ?? '', region: lugar.region,
      hace: f.cumple(p.cuando), ordenes: [], manual: '', sugiere: '',
    }
    plan.push(paso)
    const elemento = p.repite ? { dato: `<${p.repite}>` } : undefined
    // Lo de la receta en este paso, con la región que lleve.
    const enPaso = (region: string) => entorno(f, region, rutaDe(receta), { elemento, pendiente: true })
    if (p.region) paso.region = await enPaso(lugar.region).texto(p.region).catch(() => lugar.region)
    try {
      if (p.manual) {
        const s = enPaso(paso.region)
        paso.manual = await s.texto(una(p.manual))
        paso.sugiere = await s.texto(una(p.sugiere))
        continue
      }
      const pieza = p.usa ? buscarPieza(p.usa) : undefined, suyo = pieza && await formPieza(pieza, p, f, lugar.cuenta, enPaso(paso.region))
      const form = suyo ?? f, ruta = rutaDe(suyo ? pieza! : receta)
      for (const sp of suyo ? suyo.receta.pasos : [p]) {
        if (p.usa && !form.cumple(sp.cuando)) continue
        const region = p.usa && sp.region ? await entorno(form, paso.region, ruta).texto(sp.region).catch(() => paso.region) : paso.region
        const s = entorno(form, region, ruta, {
          elemento, pendiente: true, etiquetasDeFuera: await etiquetasDe(p, f, enPaso(region)).catch(() => ({})),
          // GUARD -> El plan no escribe nada: el fichero se prepara, para que
          // salgan sus errores, y se enseña dónde iría.
          escribirFichero: nombre => 'ficheros/' + nombre,
        })
        const espera = typeof sp.espera === 'object' ? sp.espera?.orden : sp.espera
        for (const plantilla of [soloLee(sp) ? '' : sp.existe, ordenCon(sp, form), espera]) {
          if (plantilla) paso.ordenes.push(preparar(await s.orden(plantilla), { ...lugar, region }))
        }
      }
    } catch (e) { throw new Error(`paso ${p.id ?? ''}: ${(e as Error).message}`) }
  }
  return plan
}

function preparar(linea: string, lugar: Lugar) {
  try { return mostrar(ordenPerfil(linea, lugar)) }
  catch { return linea }
}

// Los valores de una pieza con lo que le da el paso. Lo que no vale o aún no se
// sabe se queda en su defecto.
async function formPieza(pieza: Pieza, p: Paso, f: Formulario, cuenta: string, s: Sustitucion) {
  try {
    const form = new Formulario(completa(pieza), f.perfil)
    form.ponerContexto(cuenta, s.e.region)
    for (const [k, dato] of Object.entries(p.con ?? {})) {
      try { form.poner(k, await s.texto(typeof dato === 'string' ? dato : ''), 'receta') }
      catch { continue }
    }
    return form
  } catch { return }
}

// Las etiquetas que un paso añade a lo que crea: las de la receta si va por
// «usa» (dentro de la pieza manda su formulario) y las del propio paso.
export async function etiquetasDe(p: Paso, f: Formulario, s: Sustitucion) {
  const puestas: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...p.usa ? f.receta.etiquetas : {}, ...p.etiquetas })) puestas[k] = await s.texto(v)
  return puestas
}
