// =============================================================================
// [UI] 009 · COMPROBAR
// Qué cumple lo que hay en la cuenta de lo que dice una receta, o de lo que hizo
// una ejecución. Solo sale ✓ en lo que se ha mirado.
// =============================================================================

import { comprobar, deEjecucion, deReceta, escribirInforme, marcaDe, resumir, type AComprobar, type Linea } from './comprobar'
import { cabecera, pie, pintarFilas } from './dibujo'
import type { Ejecucion } from './ejecucion'
import { conTilde } from './hogar'
import { mover, type Respuesta, type Tecla, type Vista } from './pantalla'
import { verSiempre } from './vista-ejecucion'
import type { Abierta } from './vista-receta'

export class VistaComprobando implements Vista {
  readonly nombre = 'comprobar'
  private q?: AComprobar
  private lineas: Linea[] = []
  private error = ''
  private listo = false
  private cursor = 0
  private todas = verSiempre()
  private vistas = new Set<number>()

  constructor(private r: Abierta, private ej?: Ejecucion) {}

  async cargar() {
    const { form, trabajo } = this.r
    this.listo = false
    this.lineas = []
    try {
      this.q = this.ej ? deEjecucion(this.ej, form, trabajo) : await deReceta(form, trabajo)
      this.lineas = await comprobar(this.q)
    } catch (e) { this.error = (e as Error).message }
    this.listo = true
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const movido = mover(this.cursor, this.lineas.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
      case 'v':
        if (t.shift) this.todas = !this.todas
        else if (!this.vistas.delete(this.cursor)) this.vistas.add(this.cursor)
        return
      case 'r': return this.cargar().then(() => undefined)
      case 'm':
        if (!this.q) return { aviso: 'todavía no se ha comprobado nada' }
        try { return { aviso: 'informe en ' + conTilde(escribirInforme(this.q, this.lineas)) } }
        catch (e) { return { aviso: (e as Error).message } }
      case 'return': return { aviso: 'todavía no está' }
    }
  }

  pintar(columnas: number, alto: number) {
    const { linea, form } = this.r, donde = this.ej ? `ejecución ${this.ej.numero}` : 'contra lo que hay en la cuenta'
    const filas = this.lineas.map((l, i) => ({
      clave: l.titulo, valor: l.estado === 'a mano' ? 'a mano · ' + l.detalle : l.detalle, marca: marcaDe(l),
      debajo: this.todas || this.vistas.has(i) ? (l.ordenes ?? []).map(o => '$ ' + o) : [],
    }))
    const cuerpo = [...!this.listo ? ['  mirando…'] : this.error ? ['  ✗ ' + this.error] : [], ...pintarFilas(filas, this.cursor)]
    if (this.listo && !this.error) cuerpo.push('', '  ' + resumir(this.lineas))
    return cabecera('comprobar', `009  COMPROBAR · ${form.receta.titulo} · ${donde}`, { linea, columnas, alto, dentro: true }) + cuerpo.join('\n') + '\n\n'
      + pie('enter ver el recurso · v ver órdenes · r repetir · m informe · esc volver', alto ? columnas : Infinity)
  }
}
