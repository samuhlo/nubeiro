// =============================================================================
// [DATA] VARIANTES GUARDADAS
// Las variantes que guardas desde el formulario van aparte de la receta, en
// <config>/<proveedor>/variantes/<receta>.yaml, para no tocar el archivo de la
// receta, que puede ser de serie.
// =============================================================================

import { existsSync, mkdirSync, realpathSync, statSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { completa, nombreDe } from './adjuntos'
import { nombreProveedor, origenVariante, type Pieza, type Receta } from './catalogo'
import { guardarPrivado } from './configuracion'
import { clavesDe, decodificar, leerTexto, unir } from './decodificar'
import { formatos } from './formato'
import { escribirDato } from './hoja'
import { configuracion } from './hogar'
import type { Dato } from './valores'

// Escribe una variante; si ya hay una con ese nombre, la sustituye.
export function guardarVariante(receta: Receta | Pieza, nombre: string, valores: Record<string, Dato>) {
  if (!nombre) throw new Error('la variante necesita un nombre')
  const ruta = join(configuracion, nombreProveedor, 'variantes', nombreDe(receta) + '.yaml'), hay = existsSync(ruta)
  let guardadas: Record<string, Record<string, Dato>> = {}
  if (hay) {
    try { guardadas = decodificar(leerTexto(ruta), formatos.variantes) }
    catch (e) { throw new Error(`${ruta}: ${(e as Error).message}`) }
  }
  guardadas = unir(guardadas, { [nombre]: valores })
  const pares = (v: Record<string, Dato>) => clavesDe(v).map(k => `  ${escribirClave(k)}: ${escribirDato(v[k])}`.trimEnd())
  const texto = [`# variantes de la receta «${nombreDe(receta)}» guardadas desde nubeiro`,
    ...clavesDe(guardadas).flatMap(k => Object.keys(guardadas[k]).length ? [`${escribirClave(k)}:`, ...pares(guardadas[k])] : [`${escribirClave(k)}: {}`])]
  mkdirSync(dirname(ruta), { recursive: true, mode: 0o700 })
  const real = hay ? realpathSync(ruta) : ruta
  guardarPrivado(real, texto.join('\n') + '\n', hay ? statSync(real).mode & 0o777 : 0o600)
  // La receta ya abierta la tiene también, sin volver a leer el catálogo.
  const variante = { ...valores }
  origenVariante.set(variante, ruta)
  for (const r of new Set([receta, completa(receta)])) r.variantes = unir(r.variantes, { [nombre]: variante })
}

const escribirClave = (k: string) => escribirDato(k) || "''"
