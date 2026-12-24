// =============================================================================
// [UI] 006 · CALCULADO
// El resultado de un cálculo: de los valores se pasa aquí, sin «va a crear» ni
// nada que limpiar. «v» enseña las cuentas de cada celda.
// =============================================================================

import { basename, join } from 'node:path'
import { mkdirSync, writeFileSync } from 'node:fs'
import { textoDeTarifa } from './adjuntos'
import { tabla, type Resultado } from './calculo'
import { buscarTarifa, recargar } from './catalogo'
import { amarillo, gris } from './color'
import { escribirInforme } from './correr'
import { cabecera, partir, pie } from './dibujo'
import { calculosDe, type Ejecucion } from './ejecucion'
import { conTilde, estado } from './hogar'
import { hayPrograma } from './lanzar'
import type { Pantalla, Respuesta, Tecla, Vista } from './pantalla'
import type { Abierta } from './vista-receta'

export class VistaCalculado implements Vista {
  readonly nombre = 'receta'
  private pantalla?: Pantalla
  private ej?: Ejecucion
  private error = ''
  private cuentas = false
  private explica = false

  constructor(private r: Abierta) {}

  cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    return this.calcular()
  }

  private async calcular() {
    this.error = ''
    const ej = this.r.calculo()
    try { await this.r.ejecutar(ej, { avisar: () => {} }) } catch (e) { this.error = (e as Error).message }
    this.ej = ej
  }

  private get tarifa() {
    const { calcula } = this.r.form.receta.pasos.find(p => p.calcula)!, t = buscarTarifa(calcula!.tarifa)
    if (!t) throw new Error(`no hay ninguna tarifa «${calcula!.tarifa}»`)
    return t
  }

  async tecla(t: Tecla): Promise<Respuesta | undefined> {
    if (t.sequence === '?') { this.explica = !this.explica; return }
    if (t.shift) return
    try {
      switch (t.name) {
        case 'q': return { salir: true }
        case 'escape': case 'left': return { ir: 'inicio' }
        case 'v': this.cuentas = !this.cuentas; return
        case 'r': return await this.alternarRecuperacion()
        case 't': return await this.verTarifa()
        case 'a': return await this.actualizar()
        case 'm': return this.ej && { aviso: 'informe en ' + conTilde(escribirInforme(this.ej, this.r.receta)) }
      }
    } catch (e) { return { aviso: (e as Error).message } }
  }

  private async alternarRecuperacion(): Promise<Respuesta | undefined> {
    const { form } = this.r
    if (!form.valor('recuperacion')) return { aviso: 'esta receta no tiene «recuperacion»' }
    form.cambiar('recuperacion', form.si('recuperacion') ? 'no' : 'sí')
    await this.calcular()
  }

  private async verTarifa(): Promise<Respuesta | undefined> {
    const { ruta, texto } = textoDeTarifa(this.tarifa), carpeta = join(estado, 'vistos'), copia = join(carpeta, basename(ruta))
    const visor = process.env.PAGER || 'less'
    if (!hayPrograma(visor)) return { aviso: `no se puede abrir «${visor}»` }
    mkdirSync(carpeta, { recursive: true, mode: 0o700 })
    writeFileSync(copia, texto, { mode: 0o600 })
    await this.pantalla?.soltar([visor, copia])
  }

  // En la terminal, porque pregunta antes de guardar. Lo guardado es una copia
  // propia: hay que volver a leer el catálogo para calcular con ella.
  private async actualizar(): Promise<undefined> {
    const guion = `"$0" "$@"; printf '\\n  enter para volver '; read -r _`
    await this.pantalla?.soltar(['bash', '-c', guion, process.execPath, 'tarifa', 'actualizar', this.tarifa.tarifa, '--contexto', this.r.contexto])
    recargar()
    await this.calcular()
  }

  pintar(columnas: number, alto: number) {
    const { ej, error } = this, { receta } = this.r.form, hechos = ej ? calculosDe(ej) : [], fecha = hechos[0]?.calculo.Fecha
    const lineas = error ? ['  ' + amarillo('✗ ' + error)] : ej ? [] : ['  ' + gris('calculando…')]
    for (const { paso, calculo } of hechos) {
      const explica = receta.pasos.find(p => p.id === paso.id)?.explica?.trim()
      if (this.explica && explica) lineas.push(...partir(explica.toLowerCase(), 70).map(l => '  ' + l), '')
      lineas.push(...sangrada(calculo, this.cuentas), '', ...(calculo.Notas ?? []).map(n => '  ' + gris(n)))
    }
    const sinRecuperacion = this.r.form.valor('recuperacion') && !this.r.form.si('recuperacion')
    lineas.push('  ' + gris(`sin contar: ${sinRecuperacion ? 'la recuperación · ' : ''}peticiones · impuestos`), '')
    return cabecera('calculadora', `006  CALCULADO · ${receta.titulo} · al mes` + (fecha ? (vieja(fecha) ? amarillo : (t: string) => t)(` · tarifas del ${fecha}`) : ''), { ...this.r.donde, columnas, alto })
      + lineas.join('\n') + '\n' + pie('r con recuperación · v ver cuentas · ? explica · t tarifas · a actualizar tarifas · m informe · esc inicio', alto ? columnas : Infinity)
  }
}

// Con más de cuatro meses, los precios han podido cambiar.
const vieja = (fecha: string) => Date.now() - Date.parse(fecha) > 120 * 86_400_000

// La cabecera, las cuentas y los totales van dos espacios más a la izquierda.
function sangrada(r: Resultado, cuentas: boolean) {
  return tabla(r, cuentas).map((l, i) => l.startsWith('  total') ? '  ' + amarillo(l) : !i || l.startsWith('      ') ? '  ' + gris(l) : '    ' + l)
}
