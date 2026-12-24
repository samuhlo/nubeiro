// =============================================================================
// [UI] LOGO · CHUVIA
// Una nube cruza la pantalla y llueve el nombre: cada píxel cae a su sitio. La última
// gota, la única amarilla, es el punto de la i. Se dibuja en medios bloques: un píxel es
// una celda de ancho y media de alto. La fuente está en docs/design/marca/.
// =============================================================================

import { amarillo, amarillos, claros, fondo, grises, hayColor, tinta } from './color'

export const segundos = 2.4             // lo que dura la apertura; después queda quieto, sin nube
const alto = 12, filaLetras = 4, hueco = 2, largoNube = 26, cruceNube = 1.9
export const altoLogo = alto / 2

const letras: Record<string, string[]> = {
  n: ['.....', '.....', '####.', '#...#', '#...#', '#...#', '#...#'],
  u: ['.....', '.....', '#...#', '#...#', '#...#', '#...#', '.####'],
  b: ['#....', '#....', '####.', '#...#', '#...#', '#...#', '####.'],
  e: ['.....', '.....', '.###.', '#...#', '#####', '#....', '.###.'],
  i: ['.#.', '...', '##.', '.#.', '.#.', '.#.', '###'],
  r: ['.....', '.....', '#.##.', '##..#', '#....', '#....', '#....'],
  o: ['.....', '.....', '.###.', '#...#', '#...#', '#...#', '.###.'],
}

let ancho = -hueco
const pixeles = [...'nubeiro'].flatMap(letra => {
  const x = ancho + hueco
  ancho = x + letras[letra][0].length
  return letras[letra].flatMap((linea, fila) => [...linea].flatMap((p, col) => p === '#' ? { letra, x: x + col, fila } : []))
})
export const anchoLogo = ancho

// Parece al azar y es siempre el mismo.
function azar(x: number, y: number, semilla: number) {
  let h = Math.imul(x, 374761393) ^ Math.imul(y, 668265263) ^ Math.imul(semilla, 982451653)
  h = Math.imul(h ^ h >>> 13, 1274126177)
  return ((h ^ h >>> 16) >>> 0) / 4294967296
}

// El logo en el instante t, en líneas de medios bloques sin blancos al final.
export function logo(t: number) {
  const lienzo = Array.from({ length: alto }, () => Array<string>(ancho).fill('')), quieto = t >= segundos
  const pon = (x: number, y: number, color: string) => { if (x >= 0 && x < ancho && y >= 0 && y < alto) lienzo[y][x] = color }
  if (!quieto) {
    // La nube entra por la izquierda y sale por la derecha, con el lomo ondulado.
    const centro = -largoNube / 2 + (ancho + largoNube) * Math.min(t / cruceNube, 1), izquierda = Math.floor(centro - largoNube / 2 + 0.5)
    for (let u = 0; u < largoNube; u++) {
      const lomo = 2 + Math.floor(Math.sin(u * 0.55) + 0.7 * Math.sin(u * 0.23 + 1.3) + 0.5)
      for (let k = 0; k < Math.max(1, Math.min(4, lomo, u + 1, largoNube - u)); k++) pon(izquierda + u, 3 - k, grises)
    }
  }
  for (const { letra, x, fila } of pixeles) {
    const y = filaLetras + fila, gota = letra === 'i' && !fila
    const sale = gota ? 1.95 : cruceNube * (x + largoNube / 2) / (ancho + largoNube) + azar(x, fila, 3) * 0.25
    const cae = gota ? (t - sale) * 16 : filaLetras + (t - sale) * 28
    if (quieto || cae >= y) pon(x, y, gota ? amarillos : claros)
    else if (t >= sale) pon(x, Math.trunc(cae), gota ? amarillos : grises)
  }
  return Array.from({ length: altoLogo }, (_, f) => {
    let linea = '', blancos = 0
    for (let x = 0; x < ancho; x++) {
      const arriba = lienzo[2 * f][x], abajo = lienzo[2 * f + 1][x]
      if (!arriba && !abajo) { blancos++; continue }
      // Sin color, una celda de dos colores sale entera.
      const glifo = arriba === abajo || arriba && abajo && !hayColor() ? '█' : arriba ? '▀' : '▄'
      linea += ' '.repeat(blancos) + fondo(arriba && abajo && arriba !== abajo ? abajo : '', tinta(arriba || abajo, glifo))
      blancos = 0
    }
    return linea
  })
}

// La marca de «trabajando»: una gota que cae.
export const indicador = (t: number) => amarillo('⠁⠂⠄⡀'[Math.floor(t * 9) % 4])
