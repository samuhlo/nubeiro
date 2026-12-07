// 03 · PASOS — el nombre se monta como una receta: primero el plan en gris, luego paso a paso.
const V = (() => {
  const L = letras(2), W = L.total + 2 + 5, PH = 8, T = 2.1;
  const hecho = (k) => 0.5 + 0.2 * (k + 1);
  function cursor(g, x, w) {
    for (let i = 0; i < w; i++) pon(g, x + i, 6, C.yellow);
  }
  function grande(t) {
    const g = lienzo(W, PH);
    let hechos = 0;
    while (hechos < WORD.length && t >= hecho(hechos)) hechos++;
    L.sitios.forEach((s, k) => {
      if (t < 0.15 + 0.035 * k) return;
      // El paso en curso lo ocupa el cursor; lo de después sigue siendo plan.
      if (t >= 0.5 && k === hechos) return cursor(g, s.x, s.w);
      cadaPixel(s.ch, s.x, (x, gy) => pon(g, x, gy, k < hechos ? C.concrete : C.structure));
    });
    // Al acabar el cursor queda detrás, y parpadea una vez antes de quedarse.
    if (hechos === WORD.length && !(t >= 1.98 && t < 2.06)) cursor(g, L.total + 2, 5);
    return g;
  }
  return {
    segundos: T, grande,
    indicador: (t) => ({ texto: Math.floor(t * 3) % 2 ? ' ' : '▁', color: C.yellow }),
  };
})();
