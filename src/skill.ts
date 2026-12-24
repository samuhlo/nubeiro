// nubeiro skill [--en <carpeta>]: la skill que enseña a un agente a manejar nubeiro. Va
// dentro del ejecutable, así que siempre es la de esta versión.

import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import texto from '../skills/nubeiro/SKILL.md' with { type: 'text' }
import { argumentos } from './argumentos'
import { conTilde, razonFichero } from './hogar'
import { falla } from './receta'

export async function skill(args: string[]) {
  const o = argumentos(args, [], ['en'])
  if (!o || o.sueltos.length) return falla('OPCION_NO_VALE', 'nubeiro skill [--en <carpeta de skills>]', '', 2)
  const en = o.datos.get('en')
  if (!en) { process.stdout.write(String(texto)); return }
  const dir = join(en, 'nubeiro'), ruta = join(dir, 'SKILL.md')
  try {
    mkdirSync(dir, { recursive: true })
    writeFileSync(ruta, String(texto))
  } catch (e) { falla('SKILL_NO_SE_ESCRIBE', razonFichero(e, (e as NodeJS.ErrnoException).path ?? ruta)) }
  console.log(`skill: ${conTilde(ruta)}`)
}
