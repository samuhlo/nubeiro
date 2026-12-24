// =============================================================================
// [UI] 010 · EJECUCIONES Y LIMPIAR
// Las ejecuciones, de la más nueva a la más vieja, con su ficha; ver una, seguirla,
// comprobarla, ver sus órdenes o limpiarla escribiendo su número.
// =============================================================================

import { soltar } from './bloqueo'
import { amarillo, gris } from './color'
import { cuentaCorta } from './contextos'
import { ficherosPorBorrar, porDeshacer } from './deshacer'
import { ancho, cabecera, conFicha, encabezar, enPares, enSuColor, partir, pie, rellenar, type Pares } from './dibujo'
import { carpetaDe, cuando, hechos, leerEjecuciones, resumenDe, terminado, type Deshacer, type Ejecucion } from './ejecucion'
import { encargoAbierto } from './encargo'
import { conTilde } from './hogar'
import { escribir, mover, type Pantalla, type Respuesta, type Tecla, type Vista } from './pantalla'
import type { PasoPlan } from './plan'
import { abrirEjecucion, medioLimpia, seBorro } from './seguir'
import { VistaComprobando } from './vista-comprobar'
import { pintarPasos, verOrdenes, VistaEjecutando, VistaHecho, VistaLimpiando, type PasoPintado } from './vista-ejecucion'
import { Abierta } from './vista-receta'

const estadoDe = (e: Ejecucion) => ['limpiada', 'sin empezar'].includes(e.estado) ? e.estado : `${e.estado} · ${hechos(e)} de ${e.pasos.length}`
const planDe = (r: Abierta) => r.plan().catch(() => [] as PasoPlan[])
const conAviso = (hacer: () => Promise<Respuesta>) => hacer().catch((e): Respuesta => ({ aviso: (e as Error).message }))

// La abre para seguirla: bloqueada, leída otra vez y en su cuenta.
async function retomar({ numero }: Ejecucion): Promise<Vista> {
  const ej = abrirEjecucion(numero)
  try {
    if (medioLimpia(ej)) throw new Error(seBorro)
    const r = await Abierta.deEjecucion(ej)
    await r.comprobarCuenta(ej)
    return new VistaEjecutando(r, ej, await planDe(r))
  } catch (e) {
    soltar(carpetaDe(ej))
    throw e
  }
}

export class VistaEjecuciones implements Vista {
  readonly nombre = 'ejecuciones'
  private pantalla?: Pantalla
  private todas: Ejecucion[] = []
  private cursor = 0
  private solo = false                  // solo las del encargo abierto

  cargar(pantalla?: Pantalla) {
    this.pantalla = pantalla
    this.alVolver()
  }

  alVolver() {
    this.todas = leerEjecuciones()
    this.cursor = Math.min(this.cursor, Math.max(0, this.lista().length - 1))
  }

  private lista() {
    const encargo = encargoAbierto()
    return this.solo && encargo ? this.todas.filter(e => e.encargo === encargo) : this.todas
  }

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const lista = this.lista(), movido = mover(this.cursor, lista.length, t)
    if (movido !== undefined) { this.cursor = movido; return }
    const tecla = t.shift ? t.name.toUpperCase() : t.name
    switch (tecla) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { ir: 'inicio' }
      case 'e':
        if (!encargoAbierto()) return { aviso: 'no hay ningún encargo abierto: nubeiro encargo abrir <nombre>' }
        this.solo = !this.solo
        this.cursor = Math.min(this.cursor, Math.max(0, this.lista().length - 1))
        return
    }
    const ej = lista[this.cursor]
    if (!ej) return
    switch (tecla) {
      case 'return': case 'right': return conAviso(async () => {
        const r = await Abierta.deEjecucion(ej), plan = await planDe(r)
        return { abrir: ej.estado === 'hecha' ? new VistaHecho(r, ej, plan, Date.parse(ej.fin ?? '') - Date.parse(ej.inicio)) : new VistaDetalle(r, ej, plan) }
      })
      case 's':
        if (['hecha', 'limpiada'].includes(ej.estado)) return { aviso: `la ejecución ${ej.numero} está ${ej.estado}; no hay nada que seguir` }
        return conAviso(async () => ({ abrir: await retomar(ej) }))
      case 'o': return verOrdenes(ej, this.pantalla)
      case 'L':
        if (ej.estado === 'limpiada') return { aviso: `la ejecución ${ej.numero} ya está limpiada` }
        return conAviso(async () => ({ abrir: new VistaLimpiar(await Abierta.deEjecucion(ej), ej) }))
      case 'b': return conAviso(async () => ({ abrir: new VistaComprobando(await Abierta.deEjecucion(ej), ej) }))
    }
  }

  pintar(columnas: number, alto: number) {
    const encargo = encargoAbierto(), lista = this.lista(), solo = this.solo && encargo
    const lineas = lista.map((e, i) => `  ${i === this.cursor ? '▸ ' : '  '}${e.numero}  ${e.estado === 'a medias' ? amarillo(e.titulo) : e.titulo}`)
    const cuerpo = lista.length ? conFicha(lineas, this.cursor, columnas, alto ? alto - 8 : Infinity, n => ficha(lista[this.cursor], n)) : ['  ' + gris('ninguna')]
    const teclas = 'enter ver · s seguir · b comprobar · o órdenes · L limpiar' + (encargo ? this.solo ? ' · e todas' : ' · e solo el encargo' : '') + ' · esc inicio · q salir'
    return cabecera('ejecuciones', '010  EJECUCIONES' + (solo ? ` · encargo ${encargo}` : ''), { columnas, alto }) + cuerpo.join('\n') + '\n\n' + pie(teclas, alto ? columnas : Infinity)
  }
}

// Para acordarse de qué se hizo: qué receta, dónde, con qué valores cambiados y qué
// creó cada paso.
function ficha(e: Ejecucion, n: number) {
  const tuyos = e.valores.filter(v => v.origen === 'tú').map(({ nombre, dato }) => `${nombre}=${dato.es_lista ? (dato.lista ?? []).join(', ') : dato.texto ?? ''}`)
  const pares: Pares = [
    ['ejecución', `${e.numero} · ${cuando(e.inicio)}`], ['estado', estadoDe(e)], ['dónde', [e.contexto, e.region, e.cuenta && cuentaCorta(e.cuenta)].filter(Boolean).join(' · ')],
    ...e.variante ? [['variante', e.variante]] as Pares : [], ...e.encargo ? [['encargo', e.encargo]] as Pares : [], ...tuyos.length ? [['cambiaste', tuyos.join(' · ')]] as Pares : [],
  ]
  return [
    ...encabezar(e.titulo, '', n), ...enPares(pares, n), ...e.pasos.length ? ['', gris('lo que hizo')] : [],
    ...e.pasos.flatMap(p => partir([p.titulo, resumenDe(p)].filter(Boolean).join(' · '), n - 2)
      .map((l, i) => `${i ? ' ' : enSuColor(p.estado === 'fallado' ? '✗' : terminado(p.estado) ? '✓' : '·')} ${l}`)),
  ]
}

// -----------------------------------------------------------------------------
// UNA QUE NO ESTÁ HECHA
// -----------------------------------------------------------------------------

class VistaDetalle implements Vista {
  readonly nombre = 'ejecuciones'
  private pantalla?: Pantalla
  private todas = false

  constructor(private r: Abierta, private ej: Ejecucion, private plan: PasoPlan[]) {}

  cargar(pantalla: Pantalla) { this.pantalla = pantalla }

  tecla({ name, shift }: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    switch (shift ? name.toUpperCase() : name) {
      case 'q': return { salir: true }
      case 'escape': case 'left': return { volver: true }
      case 'v': case 'V': this.todas = !this.todas; return
      case 's': return this.ej.estado === 'limpiada' ? undefined : conAviso(async () => ({ cambiar: await retomar(this.ej) }))
      case 'L': return { cambiar: new VistaLimpiar(this.r, this.ej) }
      case 'o': return verOrdenes(this.ej, this.pantalla)
    }
  }

  pintar(columnas: number, alto: number) {
    const { ej, r } = this, pintados = new Map<string, PasoPintado>(ej.pasos.map(p => {
      const error = p.error ?? p.tramos.findLast(t => t.error)?.error
      const texto = error ? error.claro : p.estado === 'saltado' ? 'no se hace' : resumenDe(p)
      return [p.id, { marca: error || p.estado === 'fallado' ? '✗' : ['hecho', 'reutilizado'].includes(p.estado) ? '✓' : '·', texto, ordenes: p.tramos.flatMap(t => t.ordenes) }]
    }))
    return cabecera('ejecuciones', `010  EJECUCIÓN ${ej.numero} · ${r.form.receta.titulo} · ${estadoDe(ej)}`, { ...r.donde, columnas, alto })
      + pintarPasos(this.plan, pintados, this.todas, false).join('\n') + '\n\n' + pie('s seguir · v ver órdenes · o órdenes · L limpiar · esc volver', alto ? columnas : Infinity)
  }
}

// -----------------------------------------------------------------------------
// LIMPIAR
// -----------------------------------------------------------------------------

// Lo que parece un id en las órdenes de borrado: «vpc-0a1b2c3d».
function idsDe({ ordenes }: Deshacer) {
  return [...new Set(ordenes.flatMap(o => o.trim().split(/\s+/)).map(c => c.replace(/^['"]+|['"]+$/g, '')).filter(c => /^[a-z]+-[0-9a-f]{4,}$/.test(c)))].join(' · ')
}

class VistaLimpiar implements Vista {
  readonly nombre = 'ejecuciones'
  readonly escribiendo = true
  private entrada = ''
  private todas = false

  constructor(private r: Abierta, private ej: Ejecucion) {}

  tecla(t: Tecla): Respuesta | undefined | Promise<Respuesta | undefined> {
    const { numero } = this.ej
    if (t.name === 'escape') return { volver: true }
    if (t.sequence === 'V') this.todas = !this.todas
    else if (t.name !== 'return') this.entrada = escribir(this.entrada, t)
    else if (this.entrada.trim() === numero) return conAviso(() => this.limpiar())
    else {
      this.entrada = ''
      return { aviso: `no se ha escrito ${numero}; no se borra nada` }
    }
  }

  // GUARD -> Se borra lo que se ha enseñado: si otro nubeiro la ha cambiado mientras
  // tanto, se vuelve a enseñar.
  private async limpiar(): Promise<Respuesta> {
    const ej = abrirEjecucion(this.ej.numero), igual = JSON.stringify(porDeshacer(ej)) === JSON.stringify(porDeshacer(this.ej))
    this.ej = ej
    try {
      await this.r.comprobarCuenta(ej)
      if (!igual) throw new Error('la ejecución ha cambiado mientras tanto; mira lo que se borra y escribe el número otra vez')
      return { cambiar: new VistaLimpiando(this.r, ej) }
    } catch (e) {
      this.entrada = ''
      soltar(carpetaDe(ej))
      throw e
    }
  }

  pintar(columnas: number, alto: number) {
    const { ej, r } = this, pendientes = porDeshacer(ej), ficheros = ficherosPorBorrar(ej), titulos = Math.max(0, ...pendientes.map(d => ancho(d.titulo))) + 3
    const lineas = !pendientes.length ? ['  nada que borrar: esta ejecución no creó nada', ''] : [
      '  se borra, en este orden',
      ...pendientes.flatMap((d, i) => [`    ${String(i + 1).padStart(2)}  ${rellenar(d.titulo, titulos)}${gris(idsDe(d))}`, ...this.todas ? d.ordenes.map(o => '        ' + gris('$ ' + o)) : []]),
      ...ficheros.length ? ['    y sus ficheros: ' + gris(ficheros.map(conTilde).join(' · '))] : [], '', '  ' + gris('no se toca: nada que esta ejecución no haya creado'), '',
    ]
    return cabecera('ejecuciones', `010  LIMPIAR · ejecución ${ej.numero} · ${r.form.receta.titulo}`, { ...r.donde, columnas, alto })
      + [...lineas, `  ${amarillo(`escribe ${ej.numero} para borrar:`)} ${this.entrada}▏`, ''].join('\n') + '\n' + pie('V ver órdenes · esc volver', alto ? columnas : Infinity)
  }
}
