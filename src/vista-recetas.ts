// =============================================================================
// [UI] 002, 009 Y 014 · LISTAS DE RECETAS
// Las recetas con la ficha de la señalada. La misma lista vale para elegir qué
// comprobar y para la calculadora, que son las recetas que solo calculan.
// =============================================================================

import { coincide } from './buscar'
import { comparar, esCalculo, grupo, listaDeSerie, resumen, serviciosNube, type Receta } from './catalogo'
import { amarillo, gris } from './color'
import { prepararHogar } from './configuracion'
import { cabecera, conFicha, cortar, encabezar, partir, pie, rellenar } from './dibujo'
import { hogar } from './opciones'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import { fijarReceta, quitarReceta } from './propias'
import { esquemaDeSerie } from './ver-esquema'
import { ofrecer, VistaConstruir } from './vista-construir'
import { VistaNueva } from './vista-nueva'
import { abrirLectura, abrirValores, editar } from './vista-receta'

const agrupaciones = ['tema', 'módulo', 'servicio']
let elegida = ''                // cómo se agrupan, mientras dure la sesión

// Una fila sin receta es la entrada para crear una.
interface Fila { r?: Receta; grupo: string }

export class VistaRecetas implements Vista {
  private por = 'tema'
  private cursor: number
  private filtro = ''
  private buscando = false
  private quitando?: Receta     // se pide confirmar
  private pantalla?: Pantalla

  constructor(readonly nombre: 'recetas' | 'comprobar' | 'calculadora') {
    try {
      prepararHogar()
      this.por = elegida || hogar().prefs.recetas_por
    } catch { /* lo dice la línea de contexto */ }
    this.cursor = this.primera()
  }

  cargar(pantalla?: Pantalla) { this.pantalla = pantalla }
  get escribiendo() { return this.buscando || !!this.quitando }

  private filas(): Fila[] {
    const calculos = this.nombre === 'calculadora', por = calculos ? 'tema' : this.por, todas = listaDeSerie('tema', calculos)
    const borradores = todas.filter(r => r.borrador).map(r => ({ r, grupo: 'borradores' })), resto = todas.filter(r => !r.borrador)
    let filas: Fila[] = resto.map(r => ({ r, grupo: por === 'tema' ? r.grupo ?? '' : grupo(r, por) }))
    if (por === 'módulo') filas.sort((a, b) => Number(!a.r!.origen) - Number(!b.r!.origen) || comparar(a.grupo, b.grupo))
    if (por === 'servicio') filas = [...serviciosNube, { servicio: '', titulo: 'sin servicio' }].flatMap(s => resto
      .filter(r => r.servicios?.length ? r.servicios.includes(s.servicio) : !s.servicio).map(r => ({ r, grupo: s.titulo })))
    filas = [...borradores, ...filas]
    if (!this.filtro) return this.nombre === 'recetas' ? [{ grupo: '' }, ...filas] : filas
    return filas.filter(({ r }) => {
      const { nombre, titulo, origen, servicios } = resumen(r!)
      return coincide([nombre, titulo, resumido(r!), r!.describe, origen, servicios.join(' ')].join(' '), this.filtro)
    })
  }

  // El cursor empieza en la primera receta, no en la entrada para crear una.
  private primera() {
    const filas = this.filas()
    return filas.length > 1 && !filas[0].r ? 1 : 0
  }

  private señalar(nombre: string) {
    const i = this.filas().findIndex(f => f.r?.receta === nombre)
    this.cursor = i >= 0 ? i : Math.min(this.cursor, Math.max(0, this.filas().length - 1))
  }

  // Quita o fija una, y deja el cursor donde estaba.
  private cambiar(hacer: () => string): Respuesta {
    try { return { aviso: hacer() } } catch (e) { return { aviso: (e as Error).message } }
    finally { this.señalar('') }
  }

  private crear(): Respuesta { return { abrir: new VistaNueva(nombre => this.señalar(nombre)) } }

  private construir(r: Receta): Respuesta {
    try { return { abrir: VistaConstruir.abrir(r.receta, nombre => this.señalar(nombre)) } } catch (e) { return { aviso: (e as Error).message } }
  }

  tecla(t: Tecla): ReturnType<Vista['tecla']> {
    if (this.quitando) {
      const { receta } = this.quitando
      this.quitando = undefined
      // GUARD -> Solo enter quita: cualquier otra tecla lo deja.
      if (t.name !== 'return') return
      return this.cambiar(() => [`«${receta}» quitada`, quitarReceta(receta).nota].filter(Boolean).join(' · '))
    }
    if (this.buscando) {
      if (t.name === 'return' || t.name === 'escape') this.buscando = false
      this.filtro = t.name === 'escape' ? '' : escribir(this.filtro, t)
      this.cursor = this.primera()
      return
    }
    const filas = this.filas(), movido = mover(this.cursor, filas.length, t), fila = filas[this.cursor], r = fila?.r
    if (movido !== undefined) { this.cursor = movido; return }
    if (t.sequence === '/' || t.name === 'f' && !t.shift) { this.buscando = true; return }
    switch (t.name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'm':
        if (this.nombre === 'calculadora') return
        elegida = this.por = agrupaciones[(agrupaciones.indexOf(this.por) + 1) % agrupaciones.length]
        this.cursor = Math.max(0, this.filas().findIndex(f => f.r?.receta === r?.receta))
        return
      case 'return': case 'right': return r ? abrirValores(r, this.nombre === 'comprobar') : fila && this.crear()
      case 'l': return r && abrirLectura(r)
      case 'e': return r && this.pantalla && editar(r.receta, this.pantalla).finally(() => this.señalar(''))
      case 'c': return r && this.nombre === 'recetas' ? this.construir(r) : undefined
      case 'n': return this.nombre === 'recetas' ? this.crear() : undefined
      case 'd': case 'f':
        if (!r || this.nombre === 'comprobar') return
        if (r.fuente === 'propia') {
          if (t.name === 'd') { this.quitando = r; return }
          if (!r.borrador) return { aviso: `«${r.titulo}» ya está fijada` }
          return this.cambiar(() => (fijarReceta(r.receta), `«${r.receta}» fijada: ya está con las demás`))
        }
        return { aviso: `«${r.titulo}» es de serie` + (t.name === 'd' ? ' y no se quita' : ': ya está en el catálogo') }
    }
  }

  pintar(columnas: number, alto: number, aviso = '') {
    const filas = this.filas(), calculos = this.nombre === 'calculadora', lineas: string[] = []
    let foco = 0
    filas.forEach(({ r, grupo }, i) => {
      if (r && !calculos && (grupo !== filas[i - 1]?.grupo || !filas[i - 1]?.r)) lineas.push('    ' + gris(grupo))
      if (i === this.cursor) foco = lineas.length
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + (r?.titulo ?? amarillo('+ receta nueva')))
    })
    const actual = filas[this.cursor], r = actual?.r, busca = this.buscando || !!this.filtro
    const cuerpo = conFicha(lineas, foco, columnas, alto ? alto - 8 - (calculos ? 1 : 0) - (busca ? 2 : 0) - (this.quitando ? 2 : 0) : Infinity,
      n => !actual ? [] : r ? ficha(r, n, alto - 8) : fichaNueva(n), aviso ? 2 : 0)
    if (!filas.length) cuerpo.unshift('  ' + gris('ninguna'))
    const propia = r?.fuente !== 'propia' ? '' : r.borrador ? ' · d quitar · F fijar' : ' · d quitar'
    const titulo = { recetas: `002  RECETAS · por ${this.por}`, comprobar: `009  COMPROBAR · elige la receta · por ${this.por}`, calculadora: '014  CALCULADORA · cuánto cuesta, con precios de lista' }
    const teclas = {
      recetas: `enter abrir · l leer · e editar · n nueva${propia && ofrecer.tecla}${propia} · m agrupar`, comprobar: 'enter elegir · l leer · m agrupar', calculadora: `enter calcular · l leer · e editar${propia}`,
    }[this.nombre] + ' · f buscar · esc inicio · q salir'
    return cabecera(this.nombre, titulo[this.nombre], { columnas, alto }) + cuerpo.join('\n')
      + (this.quitando ? `\n\n  ${amarillo(`quitar «${this.quitando.receta}»: se borra de este equipo, y nada de la cuenta`)}${gris(' · enter quitarla · esc dejarla')}` : '') + (busca ? `\n\n  ${amarillo('f')} ${this.filtro}${this.buscando ? '▏' : ''}` : '')
      + (calculos ? `\n\n  ${gris('no crea nada ni llama a la nube: multiplica cantidades por una tarifa')}\n` : '\n\n') + pie(teclas, alto ? columnas : Infinity)
  }
}

// Lo que lleva una receta en pocas palabras: su «resumen» o sus primeros pasos.
function resumido(r: Receta) { return r.resumen || r.pasos.map(p => p.titulo).filter(Boolean).slice(0, 4).join(', ') }

function fichaNueva(n: number) {
  return [
    amarillo('RECETA NUEVA'), `una receta tuya, de ${ofrecer.cuantas} maneras:`, '',
    ...partir('con ia: pegas un enunciado o cuentas con tus palabras qué quieres montar, y la ia la escribe con las piezas del catálogo, su esquema y su explicación.', n), '',
    ...ofrecer.ficha.flatMap(f => [...partir(f, n), '']),
    ...partir('a mano: parte de la plantilla y se abre en nvim.', n), '',
    ...partir('nace borrador: la pruebas y, si te convence, la fijas.', n),
  ]
}

// El esquema va el último, con lo que quede de alto; si no cabe, se lee entero con «l». Uno
// escrito a mano es corto y va delante de la explicación.
function ficha(receta: Receta, n: number, alto: number) {
  const datos = resumen(receta), filas = encabezar(receta.titulo, datos.servicios.join(' · '), n)
  if (receta.borrador) filas.push(amarillo('borrador') + gris(cortar(' · F lo fija con las demás · d lo quita', n - 8)))
  if (datos.origen.trim()) filas.push(...partir(datos.origen, n).map(gris))
  const { lineas: esquema, delante } = esquemaDeSerie(receta, n)
  if (delante && esquema.length) filas.push('', ...esquema.map(l => cortar(l, n)))
  if (receta.describe?.trim()) filas.push('', ...partir(receta.describe.toLowerCase(), n))
  else if (resumido(receta)) filas.push('', cortar(resumido(receta), n))
  filas.push('')
  const datosDesde = filas.length
  if (receta.pasos.length) filas.push(gris('pasos      ') + receta.pasos.length)
  partir(datos.variantes.map(v => v.nombre).join(', ') || 'ninguna', n - 11).forEach((l, i) => filas.push(rellenar(i ? '' : gris('variantes'), 11) + l))
  filas.push('', gris('sin pantalla'), cortar(esCalculo(receta) ? `nubeiro coste ${receta.receta.replace(/^coste-/, '')}` : `nubeiro receta ${receta.receta}`, n))
  if (!delante && esquema.length) {
    if (alto > 0 && filas.length + 1 + esquema.length > alto) filas.splice(datosDesde, 0, gris('esquema    ') + cortar('entero con l', n - 11))
    filas.push('', ...esquema)
  }
  return filas
}
