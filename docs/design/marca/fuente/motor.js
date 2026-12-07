// Lo que comparten las propuestas: colores, letras y el lienzo de medios bloques.
// Un píxel es una celda de ancho y media de alto, como en la terminal.
const C = {
  carbon: '#0B0B0B', concrete: '#FAF3F0', structure: '#737373', yellow: '#FFCA40',
  tileHigh: '#1A1A1A', tileLow: '#141414', tileCard: '#161616',
};
// Letras de 5 × 7 píxeles (la i mide 3): las de n_ein, más la b.
const FONT = {
  n: ['.....', '.....', '####.', '#...#', '#...#', '#...#', '#...#'],
  u: ['.....', '.....', '#...#', '#...#', '#...#', '#...#', '.####'],
  b: ['#....', '#....', '####.', '#...#', '#...#', '#...#', '####.'],
  e: ['.....', '.....', '.###.', '#...#', '#####', '#....', '.###.'],
  i: ['.#.', '...', '##.', '.#.', '.#.', '.#.', '###'],
  r: ['.....', '.....', '#.##.', '##..#', '#....', '#....', '#....'],
  o: ['.....', '.....', '.###.', '#...#', '#...#', '#...#', '.###.'],
  a: ['.....', '.....', '.###.', '....#', '.####', '#...#', '.####'],
  s: ['.....', '.....', '.####', '#....', '.###.', '....#', '####.'],
  t: ['.#...', '.#...', '####.', '.#...', '.#...', '.#...', '..##.'],
};
const WORD = [...'nubeiro'];

// El mismo hash que n_ein: el azar es siempre el mismo.
function hash(x, y, seed) {
  let h = Math.imul(x | 0, 374761393) ^ Math.imul(y | 0, 668265263) ^ Math.imul(seed | 0, 982451653);
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  h ^= h >>> 16;
  return (h >>> 0) / 4294967296;
}

function lienzo(w, ph) {
  const fila = () => new Array(w).fill(null);
  return { w, ph, px: Array.from({ length: ph }, fila), fondo: Array.from({ length: ph }, fila) };
}
function pon(g, x, y, color) {
  if (x >= 0 && x < g.w && y >= 0 && y < g.ph) g.px[y][x] = color;
}
// Dónde cae cada letra de la palabra, con ese hueco entre letras.
function letras(hueco) {
  let x = 0;
  const sitios = WORD.map((ch) => {
    const s = { ch, x, w: FONT[ch][0].length };
    x += s.w + hueco;
    return s;
  });
  return { sitios, total: x - hueco };
}
// Cada píxel encendido de una letra: fn(x, fila de la letra).
function cadaPixel(ch, x0, fn) {
  FONT[ch].forEach((fila, gy) => [...fila].forEach((p, gx) => { if (p === '#') fn(x0 + gx, gy); }));
}
// El lienzo como lo escribe la terminal, sin color: para comprobar la forma.
function enTexto(g) {
  const filas = [];
  for (let r = 0; r < g.ph / 2; r++) {
    let s = '';
    for (let x = 0; x < g.w; x++) {
      const a = g.px[2 * r][x], b = g.px[2 * r + 1][x];
      s += a && b ? '█' : a ? '▀' : b ? '▄' : ' ';
    }
    filas.push(s.replace(/ +$/, ''));
  }
  return filas;
}
