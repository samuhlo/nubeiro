// =============================================================================
// [FLOW] EDITOR
// nubeiro edita con nvim y con nada más: no mira $VISUAL ni $EDITOR ni tiene opción
// para otro (Samu, 2026-12-07). Dentro de herdr lo abre en otra pestaña, espera a que
// se cierre y vuelve a la suya; si herdr no deja, lo abre aquí mismo.
// =============================================================================

import { basename, dirname } from 'node:path'
import { ErrorOpcion } from './error-opcion'
import { conTilde } from './hogar'
import { lanzar } from './lanzar'
import { copiable } from './orden'

const editor = 'nvim'

function exigirEditor() {
  if (!Bun.which(editor)) throw new ErrorOpcion('SIN_EDITOR', `nubeiro edita con ${editor} y no está instalado`, `editor: ${editor}`, 1)
}

const enHerdr = () => process.env.HERDR_ENV === '1' && !!Bun.which('herdr')

// Lo que lanza la pantalla, soltando la terminal. En herdr, este mismo nubeiro, que
// abre la pestaña y espera.
export function ordenDeEditar(ruta: string) {
  exigirEditor()
  return enHerdr() ? [process.execPath, '_editar', ruta] : [editor, ruta]
}

// Abre un archivo y vuelve cuando se cierra el editor.
export async function abrirEditor(ruta: string) {
  exigirEditor()
  if (enHerdr() && await editarEnPestana(ruta)) return
  const codigo = await Bun.spawn([editor, ruta], { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' }).exited
  if (codigo) throw new Error(`el editor terminó con salida ${codigo}`)
}

// Dice si la pestaña llegó a abrirse: si no, se edita aquí.
// MOTIVO -> herdr no sabe lanzar una orden y avisar cuando acaba: se escribe en la
// pestaña el editor seguido de «exit», que la cierra al salir, y se mira hasta que ya
// no está.
async function editarEnPestana(ruta: string) {
  const herdr = async (...args: string[]) => {
    const r = await lanzar({ args: ['herdr', ...args] }).catch(() => undefined)
    return r && !r.codigo ? r.salida : undefined
  }
  const carpeta = dirname(ruta), creada = await herdr('tab', 'create', '--label', `${editor} · ${basename(carpeta)}`, '--cwd', carpeta, '--focus')
  let tab = '', pane = ''
  try { ({ tab: { tab_id: tab = '' }, root_pane: { pane_id: pane = '' } } = JSON.parse(creada ?? '').result) } catch { /* no hay pestaña */ }
  if (!tab || !pane) return false
  if (await herdr('pane', 'run', pane, `${editor} ${copiable(ruta)}; exit`) === undefined) {
    await herdr('tab', 'close', tab)
    return false
  }
  console.log(`editando en otra pestaña de herdr: ${conTilde(ruta)}\nal cerrar el editor se sigue aquí`)
  while (await herdr('tab', 'get', tab) !== undefined) await Bun.sleep(300)
  if (process.env.HERDR_TAB_ID) await herdr('tab', 'focus', process.env.HERDR_TAB_ID)
  return true
}
