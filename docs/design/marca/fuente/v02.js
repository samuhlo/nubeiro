// 02 · PANEL — el tablero de n_ein con otra palabra: siete palas que giran hasta nubeiro.
const V = (() => {
  const PALA = 7, HUECO = 1, W = 7 * PALA + 6 * HUECO, PH = 12, T = 2.2;
  const BOLSA = [...'aostrunebi'];
  function pala(k, t) {
    if (t <= 0.1 + 0.05 * k) return null;
    if (t >= 0.5 + 0.25 * k) return { letra: WORD[k], quieta: true };
    return { letra: BOLSA[Math.floor(hash(k, Math.floor(t * 16), 5) * BOLSA.length)], quieta: false };
  }
  function grande(t) {
    const g = lienzo(W, PH);
    WORD.forEach((_, k) => {
      const p = pala(k, t);
      if (!p) return;
      const izq = k * (PALA + HUECO);
      for (let y = 0; y < PH; y++) for (let x = 0; x < PALA; x++) g.fondo[y][izq + x] = y < PH / 2 ? C.tileHigh : C.tileLow;
      const x0 = izq + Math.floor((PALA - FONT[p.letra][0].length) / 2);
      cadaPixel(p.letra, x0, (x, gy) => {
        const punto = p.quieta && p.letra === 'i' && gy === 0;
        pon(g, x, gy + 2, punto ? C.yellow : p.quieta ? C.concrete : C.structure);
      });
    });
    return g;
  }
  const abc = [...'abcdefghijklmnopqrstuvwxyz'];
  return {
    segundos: T, grande,
    indicador: (t) => ({ texto: abc[Math.floor(t * 12) % abc.length], color: C.yellow, fondo: C.tileCard }),
  };
})();
