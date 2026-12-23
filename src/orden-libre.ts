// =============================================================================
// [FLOW] ORDEN LIBRE
// nubeiro orden [--deshace "aws …"]… -- aws <servicio> <operación> … lanza una
// orden de la nube tal cual, para lo que el catálogo no tiene. Queda como una
// ejecución más: apuntada y, si se dice cómo, deshecha al limpiar.
// =============================================================================

import { fuentes, programa, type Pieza } from './catalogo'
import { partir } from './orden'
import { falla, lanzarReceta, leerOpciones } from './receta'

export async function ordenLibre(args: string[], temporal: string) {
  const corte = args.indexOf('--'), antes = corte < 0 ? args : args.slice(0, corte), linea = corte < 0 ? [] : args.slice(corte + 1)
  const o = leerOpciones(antes, '', ['deshace'])
  if (!linea.length) falla('FALTA_ORDEN', 'di qué orden, tras «--»: nubeiro orden [--deshace "aws …"] -- aws <servicio> <operación> …', '', 2)
  const valores: Pieza['valores'] = {}, dados: string[] = []
  // MOTIVO -> Cada argumento viaja como un valor y no como texto de la orden: así
  // llega tal cual, con sus llaves y sus espacios (un JSON en --tags).
  function plantilla(prefijo: string, [primera, ...resto]: string[]) {
    if (primera !== programa) falla('ORDEN_NO_VALE', `aquí solo se lanzan órdenes de ${programa}`, `programa: ${primera}`, 2)
    return [programa, ...resto.map((x, i) => {
      const nombre = `${prefijo}${i + 1}`
      valores![nombre] = { titulo: nombre, avanzado: 'sí' }
      dados.push(`${nombre}=${x}`)
      return `{${nombre}}`
    })].join(' ')
  }
  const orden = plantilla('a', linea), deshace = o.deshace.map((d, i) => {
    let palabras: string[] = []
    try { palabras = partir(d) } catch { falla('OPCION_NO_VALE', 'no se entiende como una orden', `opción: --deshace ${d}`, 2) }
    return plantilla(`d${i + 1}_`, palabras)
  })
  const pieza: Pieza = {
    pieza: 'orden-libre', titulo: 'orden libre', valores,
    pasos: [{
      id: 'orden', titulo: linea.slice(0, 3).join(' '), explica: 'Una orden lanzada tal cual, fuera de cualquier receta.',
      orden, guarda: { respuesta: '@' }, deshace: deshace.length ? deshace : 'no',
    }],
  }
  fuentes.set(pieza, { ruta: '', declarado: pieza.pieza })
  await lanzarReceta(pieza.pieza, { ...o, valores: [...dados, ...o.valores] }, temporal, pieza)
}
