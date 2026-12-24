import { gris } from './color'

// Las vistas de arriba, en el orden en que las recorre tab.
export const nombres = ['recetas', 'acciones', 'calculadora', 'explorar', 'comprobar', 'ejecuciones', 'contexto', 'opciones', 'sistema']

const medir = (textos: string[], separador: string) => Bun.stringWidth(textos.join(separador))

// La línea de vistas bajo la cabecera. Si no cabe con su separador, va más
// junta; si se recorta y tampoco, la actual y las vecinas que quepan.
export function pestanas(actual: string, columnas = 80, recorta = false) {
  const separador = 2 + medir(nombres, ' · ') > columnas ? ' ' : ' · '
  let desde = 0, hasta = nombres.length
  if (recorta && 2 + medir(nombres, separador) > columnas) {
    desde = Math.max(0, nombres.indexOf(actual))
    hasta = desde + 1
    const cabe = (a: number, b: number) => a >= 0 && b <= nombres.length
      && medir(nombres.slice(a, b), ' ') + (a > 0 ? 2 : 0) + (b < nombres.length ? 2 : 0) <= columnas - 2
    for (let crece = true; crece;) {
      crece = false
      if (cabe(desde, hasta + 1)) { hasta++; crece = true }
      if (cabe(desde - 1, hasta)) { desde--; crece = true }
    }
  }
  return '  ' + [...desde ? [gris('…')] : [], ...nombres.slice(desde, hasta).map(n => n === actual ? n : gris(n)), ...hasta < nombres.length ? [gris('…')] : []].join(gris(separador))
}
