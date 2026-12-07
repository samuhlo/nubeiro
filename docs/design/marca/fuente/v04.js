// 04 · TRONANTE — el nubeiro lleva su nube de lado a lado: a su paso queda el nombre, y al parar, un rayo.
const V = (() => {
  const L = letras(2), SITIO = L.total + 3, W = SITIO + 11, PH = 8, T = 2.0;
  const NUBE = ['....###....', '..#######..', '.#########.', '###########', '###########'];
  const RAYO = ['..##.', '.##..', '..#..'];
  const suave = (p) => 1 - Math.pow(1 - Math.min(Math.max(p, 0), 1), 3);
  function grande(t) {
    const g = lienzo(W, PH);
    const c = t >= T ? SITIO : Math.round(-11 + (SITIO + 11) * suave(t / 1.6));
    L.sitios.forEach((s) => cadaPixel(s.ch, s.x, (x, gy) => { if (x < c) pon(g, x, gy, C.concrete); }));
    NUBE.forEach((fila, y) => [...fila].forEach((p, x) => { if (p === '#') pon(g, c + x, y, C.structure); }));
    // El rayo cae al parar la nube: un destello, y se queda.
    if (t >= 1.7 && !(t >= 1.78 && t < 1.86)) {
      RAYO.forEach((fila, y) => [...fila].forEach((p, x) => { if (p === '#') pon(g, c + 3 + x, 5 + y, C.yellow); }));
    }
    return g;
  }
  return {
    segundos: T, grande,
    indicador: (t) => ({ texto: Math.floor(t * 6) % 2 ? '╱' : '╲', color: C.yellow }),
  };
})();
