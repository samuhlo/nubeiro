// =============================================================================
// [CORE] DESHACER
// Borra lo que creó una ejecución y nada más, en orden inverso: lo último que se
// hizo es lo primero que se borra. Cada borrado se apunta; si algo falla, para, y
// volver a limpiar sigue por ahí.
// =============================================================================

import { unlinkSync } from 'node:fs'
import { bloquear, soltar } from './bloqueo'
import { carpetaDe, guardar, type Deshacer, type Ejecucion, type Pregunta } from './ejecucion'
import { Ejecutor, Fallo, type Orden } from './ejecutor'
import { conTilde, razonFichero } from './hogar'
import { consultar } from './jmespath'
import { noExiste, Pausa, type Mando } from './motor'
import { comoTexto, duracion } from './orden'
import { comprobarCuenta, type Trabajo } from './trabajo'

export function porDeshacer(e: Ejecucion) {
  return e.pasos.flatMap(p => p.tramos.flatMap(t => t.deshacer)).reverse().filter(d => (d.hechas ?? 0) < d.ordenes.length)
}

// Los ficheros secretos que escribió: claves privadas, una contraseña de windows.
export function ficherosPorBorrar(e: Ejecucion) {
  return e.pasos.flatMap(p => p.tramos.filter(t => t.estado !== 'reutilizado').flatMap(t => t.ficheros ?? []))
}

export async function deshacer(ej: Ejecucion, { c, guardia }: Trabajo, mando: Mando) {
  bloquear(carpetaDe(ej))
  try {
    // MOTIVO -> Lo creado está donde apuntaba el perfil de entonces, aunque el
    // contexto use ahora otro.
    const perfil = ej.perfil || c.perfil, suyo = { ...c, perfil, esEmulador: guardia.esEmulador(perfil) }
    await comprobarCuenta(ej, suyo, guardia)
    // Volver a conectar conecta el perfil del contexto: si es otro, no arregla nada.
    const ejecutor = new Ejecutor(suyo, guardia, ej, perfil === c.perfil ? mando.reconectar : undefined)
    for (const d of porDeshacer(ej)) await borrar(ej, d, ejecutor, mando)
    // MOTIVO -> Al final: si limpiar se corta, la clave sigue ahí para entrar en lo
    // que aún no se ha borrado.
    for (const f of ficherosPorBorrar(ej)) {
      try { unlinkSync(f) }
      catch (e) { if ((e as NodeJS.ErrnoException).code !== 'ENOENT') throw new Error(`borrar ${conTilde(f)}: ${razonFichero(e, f)}`) }
      mando.avisar({ tipo: 'borrado', paso: '', titulo: conTilde(f) })
    }
    ej.estado = 'limpiada'
    ej.fin = new Date().toISOString()
    guardar(ej)
  } finally { soltar(carpetaDe(ej)) }
}

async function borrar(ej: Ejecucion, d: Deshacer, ejecutor: Ejecutor, { avisar, pausa }: Mando) {
  const { paso, titulo, region, ordenes, preguntas } = d
  for (let i = d.hechas ?? 0; i < ordenes.length; i++) {
    if (pausa?.()) throw new Pausa()
    const orden = { titulo: 'borrar ' + titulo, linea: ordenes[i], region }
    avisar({ tipo: 'borrando', paso, titulo, orden: ejecutor.mostrada(orden), region })
    try {
      const pregunta = preguntas?.[i]
      if (pregunta) await preguntar(ejecutor, orden, pregunta, pausa)
      else await ejecutor.lanzar(orden)
    } catch (e) {
      if (e instanceof Pausa) throw e
      const fallo = e instanceof Fallo && e.respuesta ? e.datos : undefined
      // Lo que ya no existe cuenta como borrado.
      if (!fallo || !noExiste(fallo.codigo)) throw new Error(`borrar ${titulo}: ` + (fallo ? `${fallo.claro} · ${fallo.codigo}` : (e as Error).message))
    }
    d.hechas = i + 1
    guardar(ej)
  }
  avisar({ tipo: 'borrado', paso, titulo, region })
}

// Repite una orden hasta la respuesta que se busca. Las duraciones de la pregunta
// van en nanosegundos.
async function preguntar(ejecutor: Ejecutor, orden: Orden, { extrae, hasta, falla_si, cada, maximo }: Pregunta, pausa?: () => boolean) {
  const espera = (cada ?? 0) / 1e6 || 15_000, tope = (maximo ?? 0) / 1e6 || 600_000
  for (let llevado = 0; ; llevado += espera) {
    const { datos } = await ejecutor.lanzar(orden)
    let estado = ''
    try { estado = comoTexto(consultar(datos, extrae)) } catch { /* no lo trae: no es lo que se busca */ }
    if (estado === hasta) return
    if (falla_si && estado === falla_si) throw new Error(`la espera terminó en «${estado}»`)
    if (llevado >= tope) throw new Error(`tras ${duracion(tope)} sigue en «${estado}» y se buscaba «${hasta}»`)
    if (pausa?.()) throw new Pausa()
    await Bun.sleep(espera)
  }
}
