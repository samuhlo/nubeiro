// =============================================================================
// [CORE] EJECUTOR
// Lanza una orden escrita como en la terminal dentro de una ejecución: le añade
// el perfil y la región, la apunta en ordenes.sh, lee lo que contesta y traduce
// su error. Todo pasa por la guardia del contexto.
// =============================================================================

import type { Contexto, Guardia } from './contextos'
import { ordenPerfil, SinEndpoint } from './contextos'
import { apuntar, type DatosFallo, type Ejecucion } from './ejecucion'
import { ProgramaAusente } from './lanzar'
import { leerFallo, leerJSON, mostrar, ocultar } from './orden'

export class Fallo extends Error {
  // «respuesta»: el programa llegó a correr y contestó con error.
  constructor(readonly datos: DatosFallo, readonly respuesta = false) { super(datos.claro) }
  // El código es de la nube: lo que no llegó a salir no tiene.
  get conCodigo() { return this.message + (this.respuesta && this.datos.codigo ? ` · ${this.datos.codigo}` : '') }
}

export interface Orden {
  titulo: string
  linea: string
  region: string
  entrada?: string              // por la entrada estándar: es secreta, no se enseña
  callada?: boolean             // no se apunta en ordenes.sh: ya lo está
}

// Conecta otra vez tras un «la sesión ha caducado»; dice si lo consiguió.
export type Reconectar = (claro: string) => Promise<boolean>

export class Ejecutor {
  constructor(private c: Contexto, private guardia: Guardia, private ej?: Ejecucion, private reconectar?: Reconectar) {}

  private args({ linea, region }: Orden) { return ordenPerfil(linea, { ...this.c, region }) }

  // La orden como se enseña. Si no se puede partir, tal cual.
  mostrada(orden: Orden) {
    try { return mostrar(this.args(orden)) }
    catch { return orden.linea }
  }

  porqueNo(args: string[]) { return this.guardia.porqueNo(args, this.c.perfil) }

  async lanzar(orden: Orden) {
    while (true) {
      try { return await this.unaVez(orden) }
      catch (e) {
        if (!(e instanceof Fallo) || !e.datos.caducada || !await this.reconectar?.(e.message)) throw e
      }
    }
  }

  private async unaVez(o: Orden) {
    const secretos = o.entrada ? [o.entrada] : [], linea = ocultar(this.mostrada(o), secretos)
    const nota = (texto = '') => { if (this.ej && !o.callada) apuntar(this.ej, o.titulo, linea, texto) }
    let args: string[]
    try { args = this.args(o) }
    catch (e) { throw new Fallo({ codigo: 'ORDEN', claro: (e as Error).message, orden: linea }) }
    let r
    try { r = await this.guardia.lanzar({ args, entrada: o.entrada || undefined }, this.c.perfil) }
    catch (e) {
      const claro = ocultar(e instanceof SinEndpoint ? e.motivo : (e as Error).message, secretos)
      nota('✗ ' + claro)
      throw new Fallo({ codigo: e instanceof ProgramaAusente ? 'PROGRAMA' : 'ORDEN', claro, orden: linea })
    }
    if (r.codigo) {
      const { codigo, claro, mensaje, caducada } = leerFallo(r, secretos)
      nota(`✗ salida ${r.codigo}` + (codigo && ` · ${codigo}`))
      throw new Fallo({ codigo, claro, mensaje, orden: linea, caducada }, true)
    }
    nota()
    return { salida: r.salida, datos: leerJSON(r.salida) }
  }
}
