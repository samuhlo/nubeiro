// 01 · CHUVIA — una nube cruza y llueve el nombre; la última gota es el punto de la i.
const V = (() => {
  const L = letras(2), W = L.total, PH = 12, Y0 = 4, T = 2.4;
  const LARGO = 26, CRUCE = 1.9;
  const centro = (t) => -LARGO / 2 + (W + LARGO) * Math.min(t / CRUCE, 1);
  const pasa = (x) => CRUCE * (x + LARGO / 2) / (W + LARGO);
  function nube(g, t) {
    const izq = Math.round(centro(t) - LARGO / 2);
    for (let u = 0; u < LARGO; u++) {
      const borde = Math.min(u, LARGO - 1 - u);
      let alto = 2 + Math.round(Math.sin(u * 0.55) + 0.7 * Math.sin(u * 0.23 + 1.3));
      alto = Math.max(1, Math.min(4, alto, borde + 1));
      for (let k = 0; k < alto; k++) pon(g, izq + u, 3 - k, C.structure);
    }
  }
  function grande(t) {
    const g = lienzo(W, PH);
    if (t < T) nube(g, t);
    L.sitios.forEach((s) => cadaPixel(s.ch, s.x, (x, gy) => {
      const y = Y0 + gy;
      if (s.ch === 'i' && gy === 0) {
        // La última gota: cae sola cuando la nube ya se fue, y es el amarillo.
        const cae = (t - 1.95) * 16;
        if (t >= T || cae >= y) pon(g, x, y, C.yellow);
        else if (cae >= 0) pon(g, x, Math.floor(cae), C.yellow);
        return;
      }
      const sale = pasa(x) + hash(x, gy, 3) * 0.25;
      const cae = Y0 + (t - sale) * 28;
      if (t >= T || cae >= y) pon(g, x, y, C.concrete);
      else if (t >= sale) pon(g, x, Math.floor(cae), C.structure);
    }));
    return g;
  }
  const gota = ['⠁', '⠂', '⠄', '⡀'];
  return {
    segundos: T, grande,
    indicador: (t) => ({ texto: gota[Math.floor(t * 9) % gota.length], color: C.yellow }),
  };
})();
