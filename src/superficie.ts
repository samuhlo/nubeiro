// =============================================================================
// [UI] INSTALAR, PASO A PASO
// El logo, «// 000  INSTALAR» y un paso por línea, con el indicador vivo mientras dura y
// su ✓ al acabar. Solo se escribe hacia delante: el paso en curso vive en su línea y se
// reescribe con \r; el cursor solo sube durante la apertura del logo.
// =============================================================================

import { activarColor, amarillo, claro, gris, hayColor } from './color'
import type { ErrorOpcion } from './error-opcion'
import { altoLogo, indicador, logo, segundos } from './logo'
import { motivoCorto } from './novedad'

export class Superficie {
  readonly gris = gris
  readonly claro = claro
  readonly aviso = amarillo
  total = 0
  hechos = 0

  // Con «plan» nada se hace: cada paso sale con «·» en vez de «✓».
  constructor(private plan: boolean) { activarColor() }

  linea(texto: string) { console.log(('  ' + texto).trimEnd()) }

  titulo(texto: string) { console.log(`\n  ${amarillo('//')} ${gris('000')}  ${claro(texto)}\n`) }

  // El logo. Con color hace su apertura, una vez.
  async abrir() {
    console.log()
    if (!hayColor()) return logo(segundos).forEach(l => this.linea(l))
    const cuadro = (t: number) => process.stdout.write(logo(t).map(l => `\x1b[2K${('  ' + l).trimEnd()}\n`).join('')), empieza = Date.now()
    for (let t = 0; t < segundos; t = (Date.now() - empieza) / 1000) {
      cuadro(t)
      process.stdout.write(`\x1b[${altoLogo}A`)
      await Bun.sleep(40)
    }
    cuadro(segundos)
  }

  // Una línea viva mientras algo dura; al acabar se borra. Sin color solo se espera.
  private async vivo<T>(pinta: (gota: string) => string, trabajo: Promise<T>) {
    if (!hayColor()) return trabajo
    const empieza = Date.now(), cuadro = () => process.stdout.write(`\r\x1b[2K${pinta(indicador((Date.now() - empieza) / 1000))}`)
    cuadro()
    const reloj = setInterval(cuadro, 80)
    try { return await trabajo } finally {
      clearInterval(reloj)
      process.stdout.write('\r\x1b[2K')
    }
  }

  mientras<T>(texto: string, trabajo: Promise<T>) { return this.vivo(gota => `  ${gota} ${claro(texto)}`, trabajo) }

  // Hace un paso y deja su línea: «✓» con su detalle o «✗» con lo que falló, que sigue su
  // camino: quien llama escribe su [ERR].
  async paso(nombre: string, hacer: () => Promise<string>) {
    const cuenta = gris(`${this.hechos + 1}/${this.total}`), fila = (signo: string, suyo: string, detalle = '') => `  ${signo} ${suyo} ${cuenta}  ${detalle}`.trimEnd()
    const vivo = claro(nombre.padEnd(10))
    let detalle: string
    try { detalle = await this.vivo(gota => fila(gota, vivo), hacer()) }
    catch (e) {
      console.log(fila(amarillo('✗'), vivo, amarillo(motivoCorto(e as ErrorOpcion))))
      throw e
    }
    console.log(fila(gris(this.plan ? '·' : '✓'), gris(nombre.padEnd(10)), gris(detalle)))
    this.hechos++
  }
}
