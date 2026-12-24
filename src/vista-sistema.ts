// =============================================================================
// [UI] 012 · SISTEMA
// El equipo, como lo ve «nubeiro doctor», con la instalación de nubeiro delante. Lo que
// falta se arregla desde aquí soltando la terminal: instalar el programa de la nube,
// actualizar nubeiro o volver a la versión anterior.
// =============================================================================

import { programa } from './catalogo'
import { amarillo, gris } from './color'
import { cabecera, pie, pintarFilas, type Fila } from './dibujo'
import { mirarEquipo, type Mirada } from './doctor'
import { leerInstalacion, type Instalacion } from './entrega'
import { conTilde, raiz } from './hogar'
import { loSabido, mirarNovedad, tocaReabrir, type Novedad } from './novedad'
import type { Pantalla, Respuesta, Tecla, Vista } from './pantalla'
import { faltaPrograma } from './programa-nube'
import { version } from './version'

// Lanza una orden de este mismo nubeiro en la terminal y espera a un enter. Si con ella
// cambia la versión en uso, se sale para abrirla: este proceso es ya la de antes.
export async function ordenDelSistema(pantalla: Pantalla, ...args: string[]): Promise<Respuesta | undefined> {
  const antes = instalacion()?.version, guion = `"$0" "$@"; printf '\\n  enter para volver '; read -r _`
  await pantalla.soltar(['bash', '-c', guion, process.execPath, ...args])
  if (tocaReabrir(antes)) return { salir: true, reabrir: true }
}

function instalacion(): Instalacion | undefined { try { return leerInstalacion() } catch { /* como si no la hubiera */ } }

export class VistaSistema implements Vista {
  readonly nombre = 'sistema'
  private pantalla?: Pantalla
  private miradas?: Mirada[]
  private error = ''
  private puesta?: Instalacion
  private falta = false
  private novedad: Novedad = { texto: '' }
  private mirando = false

  cargar(pantalla?: Pantalla, ahora = false) {
    this.pantalla = pantalla
    return this.mirar(ahora)
  }

  private async mirar(ahora: boolean) {
    this.miradas = undefined
    this.pantalla?.repintar()
    this.puesta = instalacion()
    this.falta = faltaPrograma()
    this.novedad = loSabido()
    let miradas: Mirada[] = []
    this.error = ''
    try { miradas = await mirarEquipo() } catch (e) { this.error = (e as Error).message }
    this.miradas = miradas
    this.pantalla?.repintar()
    // MOTIVO -> Preguntar por la versión nueva sale a la red: va aparte, para que la vista
    // se vea ya con lo que se sabía. Pintando una vez no se pregunta.
    if (!this.puesta || !this.pantalla) return
    this.mirando = true
    void mirarNovedad({ ahora }).then(n => {
      this.novedad = n
      this.mirando = false
      this.pantalla?.repintar()
    })
  }

  private async lanzar(...args: string[]): Promise<Respuesta | undefined> {
    const r = await ordenDelSistema(this.pantalla!, ...args)
    if (r) return r
    await this.mirar(true)
  }

  tecla({ name, shift }: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const { puesta } = this, ajeno = 'este nubeiro no viene del instalador: no '
    if (shift) return
    switch (name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'r': return this.mirar(true).then(() => undefined)
      case 'i': return this.falta ? this.lanzar('instalar', programa) : { aviso: 'no falta nada por instalar' }
      case 'u': return puesta ? this.lanzar('actualizar') : { aviso: ajeno + 'se actualiza solo' }
      case 'n': return this.novedad.hay ? this.lanzar('novedades') : { aviso: 'no hay ninguna versión nueva' }
      case 'a':
        if (!puesta) return { aviso: ajeno + 'guarda versión anterior' }
        return puesta.anterior ? this.lanzar('volver') : { aviso: 'no hay ninguna versión anterior guardada' }
    }
  }

  private filas(): Fila[] {
    const { puesta, novedad: { texto, canal, hay, sabe, version: nueva }, mirando } = this
    const nubeiro: Fila[] = !puesta ? [{ marca: '·', clave: 'nubeiro', valor: version, origen: 'sin instalador' }] : [
      { marca: '✓', clave: 'nubeiro', valor: `${version} · canal ${puesta.canal}${puesta.anterior ? ` · anterior ${puesta.anterior}` : ''}`, origen: conTilde(raiz) },
      {
        marca: sabe && !hay && nueva ? '✓' : '·', clave: 'actualizaciones', avisa: hay, origen: canal && `canal ${canal}`,
        valor: hay ? `${texto} · u para actualizar` : texto || (mirando ? 'mirando si hay versión nueva…' : 'sin mirar todavía'),
      },
    ]
    if (this.error) return [...nubeiro, { marca: '✗', clave: 'catálogo', valor: 'roto', avisa: true, debajo: [this.error] }]
    return [...nubeiro, ...this.miradas!.map(({ clave, valor, origen, sabe, codigo, razon }) => ({
      marca: codigo ? '✗' : sabe ? '✓' : '·', clave, valor: valor || (codigo ?? '').toLowerCase().replaceAll('_', ' '), avisa: !!codigo, origen, debajo: razon ? [razon] : [],
    }))]
  }

  pintar(columnas: number, alto: number) {
    const { miradas, puesta, novedad, falta } = this, arriba = cabecera('sistema', '012  SISTEMA', { columnas, alto }), abajo = (t: string) => pie(t, alto ? columnas : Infinity)
    if (!miradas) return arriba + `  ${gris('mirando el equipo…')}\n\n` + abajo('r repetir · esc inicio · q salir')
    const mal = this.filas().filter(f => f.marca === '✗').length
    const teclas = [
      ...falta ? [`i instalar ${programa}`] : [], 'r repetir', ...!puesta ? [] : novedad.hay ? [`u actualizar a ${novedad.version}`, 'n novedades'] : ['u actualizar nubeiro'],
      ...puesta?.anterior ? [`a volver a ${puesta.anterior}`] : [], 'esc inicio', 'q salir',
    ]
    return arriba + [...pintarFilas(this.filas(), -1), '', '  ' + (mal ? amarillo(mal === 1 ? '1 cosa pide arreglo' : `${mal} cosas piden arreglo`) : gris('todo listo')), ''].join('\n') + '\n' + abajo(teclas.join(' · '))
  }
}
