// =============================================================================
// [UI] 016 · RECETA NUEVA
// Con la ia, que la escribe a partir de un enunciado pegado o de lo que se le cuente;
// construyéndola en pantalla (018); o a mano, desde la plantilla y en el editor. Las tres
// piden el nombre y dejan un borrador. La ia propone y no lanza nada (ADR 0007).
// =============================================================================

import { statSync } from 'node:fs'
import { homedir } from 'node:os'
import { ejecutable } from './catalogo'
import { amarillo, gris } from './color'
import { cabecera, pie, rellenar } from './dibujo'
import { ordenDeEditar } from './editor'
import { leerEnunciado } from './enunciado'
import { hogar } from './opciones'
import { escribir, girando, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { contar } from './plano'
import { crearReceta, cuenta, decirComoQueda, quitarReceta, sitioNuevo, valeNombre } from './propias'
import { crearConIA } from './receta-ia'
import { ofrecer, VistaConstruir } from './vista-construir'
import { abrirLectura } from './vista-receta'

const maneras = [
  ['con ia', 'pegas un enunciado o cuentas qué quieres montar, y la ia la escribe'],
  ...ofrecer.maneras,
  ['a mano', 'parte de la plantilla y se abre en nvim'],
]

export class VistaNueva implements Vista {
  readonly nombre = 'recetas'
  private pantalla?: Pantalla
  private paso: 'elegir' | 'nombre' | 'texto' | 'trabajando' | 'rota' = 'elegir'
  private cursor = 0
  private receta = ''
  private texto = ''
  private peticion?: AbortController
  private inicio = 0
  private rota = ''             // qué se dijo de lo que no se lee

  // «alCrear» es de la lista: señala la que se ha creado.
  constructor(private alCrear: (nombre: string) => void) {}

  cargar(pantalla?: Pantalla) { this.pantalla = pantalla }
  cerrar() { this.peticion?.abort() }
  get escribiendo() { return this.paso === 'nombre' || this.paso === 'texto' }
  get animando() { return this.paso === 'trabajando' }
  private get manera() { return maneras[this.cursor][0] }
  private get enunciado() { return this.texto.trim() }

  // Al pegar, las terminales mandan cada salto como un retorno de carro.
  pegar(texto: string) { if (this.paso === 'texto') this.texto += texto.replace(/\r\n?/g, '\n') }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta> {
    switch (this.paso) {
      case 'elegir': {
        const movido = mover(this.cursor, maneras.length, t)
        if (movido !== undefined) this.cursor = movido
        else if (t.name === 'q') return { salir: true }
        else if (t.name === 'escape' || t.name === 'left') return { volver: true }
        else if (t.name === 'return' || t.name === 'right') this.paso = 'nombre'
        return
      }
      case 'nombre':
        if (t.name === 'escape') { this.paso = 'elegir'; return }
        if (t.name !== 'return') { this.receta = escribir(this.receta, t); return }
        this.receta = this.receta.trim()
        if (!valeNombre(this.receta)) return { aviso: 'el nombre va en minúsculas, con cifras y guiones: cola-mensajes' }
        if (this.manera === 'a mano') return this.aMano()
        if (this.manera === 'construir') {
          try { sitioNuevo(this.receta) } catch (e) { return { aviso: (e as Error).message } }
          return { cambiar: VistaConstruir.nueva(this.receta, this.alCrear) }
        }
        this.paso = 'texto'
        return
      case 'texto':
        // El texto se queda: se vuelve solo a cambiar el nombre.
        if (t.name === 'escape') this.paso = 'nombre'
        else if (t.ctrl && t.name === 'u') this.texto = ''
        else if (t.name !== 'return') this.texto = escribir(this.texto, t)
        else if (this.enunciado && this.texto.endsWith('\n')) this.pedir()
        else if (this.enunciado) this.texto += '\n'
        return
      case 'trabajando':
        if (t.name !== 'escape') return
        this.peticion?.abort()
        this.paso = 'texto'
        return { aviso: 'se dejó de esperar a la ia' }
      case 'rota':
        if (t.name === 'escape' || t.name === 'left') return this.terminar(this.rota)
        if (t.name !== 'r' && t.name !== 'd') return
        try { quitarReceta(this.receta) } catch (e) { return { aviso: (e as Error).message } }
        if (t.name === 'r') { this.pedir(); return }
        this.paso = 'texto'
        return { aviso: `«${this.receta}» quitada` }
    }
  }

  private terminar(aviso: string): Respuesta {
    this.alCrear(this.receta)
    return { volver: true, aviso }
  }

  private async aMano(): Promise<Respuesta> {
    try {
      const orden = ordenDeEditar(crearReceta(this.receta))
      await this.pantalla?.soltar(orden)
      return this.terminar(decirComoQueda(this.receta))
    } catch (e) { return { aviso: (e as Error).message } }
  }

  // Pide la receta sin parar la pantalla.
  private pedir() {
    const peticion = this.peticion = new AbortController()
    this.paso = 'trabajando'
    this.inicio = Date.now()
    void this.escribirla(peticion.signal).catch((e): Respuesta => {
      if (!peticion.signal.aborted) this.paso = 'texto'
      return { aviso: (e as Error).message }
    }).then(r => {
      // GUARD -> Lo que llega de una petición que se dejó de esperar no cuenta: ya se
      // está en otra cosa.
      if (!peticion.signal.aborted) this.pantalla?.responder(this, r)
    })
  }

  private async escribirla(señal: AbortSignal): Promise<Respuesta> {
    const { avisos, corregida, faltas } = await crearConIA(this.receta, await this.loPedido(), () => hogar().prefs, {}, señal)
    const errores = avisos.filter(a => !a.leve), [primero] = errores, r = ejecutable(this.receta)
    // Lo que no se lee como receta no sale en la lista: se quita o se pide otra vez
    // desde aquí.
    if (!r) {
      this.paso = 'rota'
      this.rota = `«${this.receta}» ${primero?.razon ?? 'no se lee'}`
      return {}
    }
    const aviso = [
      `«${this.receta}» escrita`, ...corregida ? ['corregida una vez'] : [],
      ...primero ? [contar(errores.length, 'error', 'errores'), `línea ${primero.linea}: ${primero.razon}`] : ['sin errores', cuenta(avisos.length, 'aviso', 'avisos')],
      ...faltas.length ? [`le falta ${faltas.join(', ')}`] : [],
    ].join(' · ')
    this.alCrear(this.receta)
    const { abrir } = await abrirLectura(r)
    return abrir ? { cambiar: abrir, aviso } : { volver: true, aviso }
  }

  // Lo escrito o, si es una sola línea que es un fichero, lo de dentro.
  private async loPedido() {
    const texto = this.enunciado, ruta = texto.replace(/^~(?=\/)/, homedir())
    if (texto.includes('\n')) return texto
    try { if (statSync(ruta).isDirectory()) return texto } catch { return texto }
    return leerEnunciado(ruta)
  }

  // -------------------------------------------------------------------------
  // PINTAR
  // -------------------------------------------------------------------------

  // Las últimas líneas del texto que caben, partidas al ancho.
  private cuadro(columnas: number, alto: number, pinta = (l: string) => l) {
    const n = Math.max(columnas - 6, 20), lineas = this.texto.split('\n').flatMap(l => {
      const letras = [...l], trozos = Array.from({ length: Math.max(1, Math.ceil(letras.length / n)) }, (_, i) => letras.slice(i * n, (i + 1) * n).join(''))
      return trozos
    })
    return lineas.slice(-Math.max(alto - 15, 4)).map(l => `  ${gris('│')} ${pinta(l)}`)
  }

  pintar(columnas: number, alto: number) {
    const { paso, receta, enunciado } = this, detalle = paso === 'elegir' ? [] : [this.manera, ...paso === 'nombre' ? [] : [receta]]
    const [lineas, teclas] = this.cuerpo(columnas, alto, enunciado)
    return cabecera('recetas', ['016  RECETA NUEVA', ...detalle].join(' · '), { columnas, alto, dentro: true }) + lineas.join('\n') + '\n\n' + pie(teclas, alto ? columnas : Infinity)
  }

  private cuerpo(columnas: number, alto: number, enunciado: string): [lineas: string[], teclas: string] {
    switch (this.paso) {
      case 'elegir': return [[
        ...maneras.map(([nombre, que], i) => (i === this.cursor ? '  ▸ ' : '    ') + rellenar(nombre, Math.max(...maneras.map(m => m[0].length)) + 4) + gris(que)),
        '', '  ' + gris('nace borrador: la pruebas y, si te convence, la fijas; si no, la quitas'),
      ], 'j/k mover · enter elegir · esc volver · q salir']
      case 'nombre': return [[`  nombre: ${this.receta}▏`, '  ' + gris('minúsculas, cifras y guiones: cola-mensajes')], 'enter seguir · esc volver']
      case 'texto': return [[
        '  pega el enunciado o cuenta con tus palabras qué quieres montar.', '  ' + gris('también vale la ruta de un fichero con él: .txt, .md o .pdf'), '',
        ...this.cuadro(columnas, alto).map((l, i, todas) => i === todas.length - 1 ? l + '▏' : l),
        ...enunciado ? ['', '  ' + gris(`${contar(enunciado.split('\n').length, 'línea')} · ${contar(enunciado.split(/\s+/).length, 'palabra')}`)] : [],
      ], 'enter línea nueva · enter en una línea vacía: pedirla · ctrl+u vaciar · esc cambiar el nombre']
      case 'trabajando': return [[
        ...this.cuadro(columnas, alto, gris), '', `  ${amarillo(girando())} la ia está escribiendo «${this.receta}»${gris(` · ${Math.floor((Date.now() - this.inicio) / 1000)} s`)}`,
        '  ' + gris('lee el formato, las piezas y lo que pides, y nubeiro revisa lo que devuelve: puede tardar unos minutos'),
      ], 'esc dejar de esperar']
      case 'rota': return [['  ' + amarillo(`✗ ${this.rota}`), '  ' + gris('lo que devolvió la ia no se lee como receta: no sale en la lista')], 'r pedirla otra vez · d quitarla · esc dejarla']
    }
  }
}
