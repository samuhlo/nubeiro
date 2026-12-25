// =============================================================================
// [UI] 017 · ESQUEMA
// El esquema a pantalla completa, para cuando no cabe al lado de lo que se está haciendo.
// =============================================================================

import { gris } from './color'
import { cabecera, pie } from './dibujo'
import type { Respuesta, Tecla, Vista } from './pantalla'

export class VistaEsquema implements Vista {
  readonly nombre = 'receta'
  private desde = 0
  private total = 0
  private pagina = 5

  constructor(private titulo: string, private donde: { linea?: string; real?: boolean; dentro?: boolean }, private lineas: (columnas: number) => string[]) {}

  tecla(t: Tecla): Respuesta | undefined {
    const ir = (n: number) => { this.desde = Math.max(0, Math.min(n, this.total - this.pagina)) }
    switch (t.name) {
      case 'j': case 'down': ir(this.desde + 1); break
      case 'k': case 'up': ir(this.desde - 1); break
      case 'space': case 'pagedown': ir(this.desde + this.pagina); break
      case 'pageup': ir(this.desde - this.pagina); break
      case 'g': ir(t.shift ? Infinity : 0); break
      case 'q': return { salir: true }
      case 'e': case 'escape': case 'left': return { volver: true }
    }
  }

  pintar(columnas: number, alto: number) {
    const todas = this.lineas(Math.max(columnas - 4, 20))
    this.total = todas.length
    this.pagina = alto ? Math.max(5, alto - 8) : todas.length
    this.desde = Math.max(0, Math.min(this.desde, this.total - this.pagina))
    const hasta = this.desde + this.pagina, visibles = todas.slice(this.desde, hasta).map(l => l ? '  ' + l : '')
    if (hasta < this.total) visibles.push('  ' + gris(`↓ ${this.total - hasta} más`))
    return cabecera('receta', `017  ESQUEMA · ${this.titulo}`, { ...this.donde, columnas, alto }) + visibles.join('\n') + '\n\n' + pie('j/k mover · esc volver', alto ? columnas : Infinity)
  }
}
