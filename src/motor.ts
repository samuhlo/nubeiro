// =============================================================================
// [CORE] MOTOR
// Hace los pasos de una receta en orden: mira si ya existe, lanza la orden,
// guarda lo que hace falta, espera y apunta cómo se borra. Un fallo para la
// ejecución y no borra nada: queda «a medias». Volver a ejecutar sirve para
// seguir: lo terminado no se repite.
// =============================================================================

import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { homedir, tmpdir } from 'node:os'
import { basename, dirname, join } from 'node:path'
import { soltar } from './bloqueo'
import { completa, fichero, nombreDe, rutaDe } from './adjuntos'
import { calcular, type Linea } from './calculo'
import { buscarPieza, buscarTarifa, erroresNube, esCalculo, nombreProveedor, nubePropia, nubeSerie, type Paso, type Pieza, type Receta } from './catalogo'
import { clavesDe, leerSiNo } from './decodificar'
import { carpetaDe, guardar, NoSeGuarda, numerar, sinGuardar, terminado, type Deshacer, type DatosFallo, type Ejecucion, type Guardados, type PasoHecho, type Tramo } from './ejecucion'
import { Ejecutor, Fallo, type Orden, type Reconectar } from './ejecutor'
import { encargoAbierto } from './encargo'
import { conTilde, razonFichero } from './hogar'
import { consultar } from './jmespath'
import { hayPrograma } from './lanzar'
import { trocearLaxo } from './marcas'
import { comoTexto, duracion, leerDuracion } from './orden'
import { etiquetasDe, ordenCon, preguntarIP, soloLee, tituloDe } from './plan'
import { Sustitucion, type Entorno } from './sustituir'
import type { Trabajo } from './trabajo'
import { Formulario, gigas } from './valores'

export interface Evento {
  tipo: 'empieza' | 'orden' | 'esperando' | 'hecho' | 'reutilizado' | 'saltado' | 'fallado' | 'a mano' | 'borrando' | 'borrado'
  paso: string
  titulo: string
  tramo?: string
  orden?: string                // la lanzada, tal como se enseña
  texto?: string                // qué se espera, el resumen o el error
  region?: string
  sugiere?: string              // la que un paso a mano enseña para copiarla
}

export interface Mando {
  avisar: (e: Evento) => void
  reconectar?: Reconectar
  // Se mira entre tramos y en las esperas: nunca corta una orden a mitad.
  pausa?: () => boolean
  hasta?: string                // el paso tras el que para aunque queden más
}

export class Pausa extends Error { constructor() { super('pausada') } }

// Paró donde tenía que parar: tras «hasta» o en un paso a mano. No es un fallo.
export class Parada extends Error {
  constructor(readonly paso: string, readonly titulo: string, readonly manual = '', readonly sugiere = '') { super(`parada en «${titulo}»`) }
}

export class ErrorPaso extends Error {
  constructor(readonly paso: string, readonly fallo: DatosFallo) { super(`paso «${paso}»: ${fallo.claro}`) }
}

const ahora = () => new Date().toISOString()
const una = (s = '') => s.trim().split(/\s+/).join(' ')

async function conCodigo<T>(codigo: string, hacer: () => T | Promise<T>, antes = '') {
  try { return await hacer() }
  catch (e) { throw e instanceof Fallo ? e : new Fallo({ codigo, claro: antes + (e as Error).message }) }
}
const sustituido = <T>(hacer: () => T | Promise<T>, antes?: string) => conCodigo('SUSTITUCION', hacer, antes)

export function nuevaEjecucion(f: Formulario, { c, s }: Trabajo, identidad: string): Ejecucion {
  const nueva: Omit<Ejecucion, 'numero'> = {
    receta: nombreDe(f.receta), titulo: f.receta.titulo, proveedor: nombreProveedor, contexto: c.nombre, perfil: c.perfil, region: c.region,
    cuenta: s.cuenta, variante: f.variante, encargo: encargoAbierto(), identidad, valores: f.apuntados(), estado: 'sin empezar', inicio: ahora(),
    pasos: f.receta.pasos.map(p => ({ id: p.id, titulo: tituloDe(p), estado: 'pendiente', tramos: [] })), guardados: {},
  }
  // Un cálculo no crea nada: no se sigue, ni se limpia, ni sale en el historial.
  return esCalculo(f.receta) ? sinGuardar({ ...nueva, numero: '0001' }) : numerar(nueva)
}

// Los que puede lanzar: los que declara o el de la nube.
function programasDe(r: Receta | Pieza, { c }: Trabajo) {
  if (r.programas?.length) return r.programas
  return esCalculo(r) ? [] : [(c.esEmulador ? nubeSerie : nubePropia).programa]
}

// La ejecución llega bloqueada y así sigue si queda a medias: solo este proceso
// tiene en memoria por dónde va.
export async function ejecutar(ej: Ejecucion, f: Formulario, trabajo: Trabajo, mando: Mando) {
  const { pasos } = f.receta, programas = programasDe(f.receta, trabajo)
  for (const p of programas) if (!hayPrograma(p)) throw new Error(`la receta usa «${p}» y no está instalado`)
  const corrida = new Corrida(ej, f, trabajo, mando, programas)
  ej.estado = 'en marcha'
  guardar(ej)
  // MOTIVO -> Una carpeta con «crea» es donde un paso a mano pide copiar
  // ficheros: tiene que estar antes de llegar a él. Limpiar no la toca.
  for (const c of f.carpetasPorCrear()) {
    try { mkdirSync(c, { recursive: true, mode: 0o755 }) }
    catch (e) { throw new Error(`no se puede crear la carpeta «${c}»: ${razonFichero(e, c)}`) }
  }
  for (const [i, p] of pasos.entries()) {
    let hecho = ej.pasos.find(x => x.id === p.id)
    if (!hecho) ej.pasos.push(hecho = { id: p.id, titulo: tituloDe(p), estado: 'pendiente', tramos: [] })
    // MOTIVO -> Al seguir con un sí/no cambiado, lo que se saltó por su «cuando»
    // y ahora toca se hace. Lo que saltó una persona sigue saltado.
    const ahoraToca = hecho.estado === 'saltado' && hecho.por_cuando && f.cumple(p.cuando)
    if (!terminado(hecho.estado) || ahoraToca) {
      try { await corrida.paso(p, hecho) }
      catch (e) {
        ej.estado = 'a medias'
        corrida.intentarGuardar()
        throw e
      }
    }
    if (mando.hasta === p.id && i < pasos.length - 1) {
      ej.estado = 'a medias'
      guardar(ej)
      throw new Parada(p.id, hecho.titulo)
    }
  }
  ej.estado = 'hecha'
  ej.fin = ahora()
  guardar(ej)
  soltar(carpetaDe(ej))
}

// Una pasada del motor sobre una ejecución.
class Corrida {
  private ejecutor: Ejecutor
  private contexto: Trabajo['c']

  constructor(private ej: Ejecucion, private f: Formulario, private t: Trabajo, private mando: Mando, private programas: string[]) {
    this.contexto = t.c
    this.ejecutor = new Ejecutor(t.c, t.guardia, ej, mando.reconectar)
  }

  // Cuando hay algo que contar antes: un fallo, o el id de lo recién creado.
  intentarGuardar() { try { guardar(this.ej) } catch { return } }

  // ---------------------------------------------------------------------------
  // UN PASO
  // ---------------------------------------------------------------------------

  async paso(p: Paso, hecho: PasoHecho) {
    const { id: paso } = p, { titulo } = hecho
    this.mando.avisar({ tipo: 'empieza', paso, titulo })
    delete hecho.error
    hecho.inicio ||= ahora()
    if (!this.f.cumple(p.cuando)) {
      Object.assign(hecho, { estado: 'saltado', fin: ahora(), por_cuando: true })
      this.mando.avisar({ tipo: 'saltado', paso, titulo })
      return guardar(this.ej)
    }
    try {
      if (p.calcula) return await this.calcula(p.calcula, p, hecho)
      if (p.manual) return await this.aMano(p, hecho)
      await this.tramos(p, hecho)
    } catch (e) {
      // Un fallo de un tramo ya está contado; este es de antes de llegar a ellos.
      if (!(e instanceof Fallo)) throw e
      Object.assign(hecho, { estado: 'fallado', error: e.datos })
      this.mando.avisar({ tipo: 'fallado', paso, titulo, texto: e.message })
      this.intentarGuardar()
      throw new ErrorPaso(paso, e.datos)
    }
    hecho.fin = ahora()
    hecho.estado = hecho.tramos.length && hecho.tramos.every(t => t.estado === 'reutilizado') ? 'reutilizado' : 'hecho'
    guardar(this.ej)
  }

  // La tabla de un paso «calcula»: cada línea se resuelve por escenario y se le
  // aplica la tarifa.
  private async calcula(c: NonNullable<Paso['calcula']>, p: Paso, hecho: PasoHecho) {
    let [t] = hecho.tramos
    if (!t) hecho.tramos.push(t = { clave: '', titulo: tituloDe(p), estado: 'pendiente', guardados: {}, ordenes: [], deshacer: [] })
    delete t.error
    try {
      const tarifa = buscarTarifa(c.tarifa)
      if (!tarifa) throw new Error(`no hay ninguna tarifa «${c.tarifa}»`)
      const s = this.deLaReceta(this.contexto.region), escritos = (await s.texto(c.escenarios ?? '')).split(',').map(e => e.trim()).filter(Boolean)
      const escenarios = escritos.length ? escritos : [''], porGrupo = leerSiNo(await s.texto(c.cuenta_por_grupo ?? '')) === true
      const lineas = new Map<string, Linea[]>()
      for (const escenario of escenarios) {
        s.e.escenario = escenario
        for (const l of c.lineas ?? []) {
          if (!this.f.cumple(l.cuando)) continue
          const [grupo, region, concepto, cantidad] = [await s.texto(l.grupo ?? ''), await s.texto(l.region ?? ''), await s.texto(l.concepto), await s.texto(l.cantidad ?? '')]
          let gb: number
          try { gb = gigas(cantidad, tarifa.tb_en_gb || 1024) } catch (e) { throw new Error(`${concepto}: ${(e as Error).message}`) }
          lineas.set(escenario, [...lineas.get(escenario) ?? [], { grupo, region, concepto, gb, cantidad }])
        }
      }
      t.calculo = calcular(tarifa, escenarios, lineas, porGrupo)
      t.resumen = `${t.calculo.Grupos?.length ?? 0} grupos · ${escenarios.length} escenarios`
    } catch (e) {
      const fallo = { codigo: 'CALCULO', claro: (e as Error).message }
      Object.assign(t, { estado: 'fallado', error: fallo })
      this.mando.avisar({ tipo: 'fallado', paso: p.id, titulo: hecho.titulo, texto: fallo.claro })
      this.intentarGuardar()
      throw new ErrorPaso(p.id, fallo)
    }
    t.estado = hecho.estado = 'hecho'
    hecho.fin = ahora()
    this.mando.avisar({ tipo: 'hecho', paso: p.id, titulo: hecho.titulo, texto: t.resumen })
    guardar(this.ej)
  }

  // La primera vez lo dice y para; al seguir, la persona ya lo ha hecho.
  private async aMano(p: Paso, hecho: PasoHecho) {
    const { titulo } = hecho
    if (hecho.estado === 'a mano') {
      Object.assign(hecho, { estado: 'hecho', fin: ahora() })
      this.mando.avisar({ tipo: 'hecho', paso: p.id, titulo, texto: 'hecho a mano' })
      return guardar(this.ej)
    }
    const s = this.deLaReceta(this.contexto.region)
    const texto = await sustituido(() => s.texto(una(p.manual))), sugiere = await sustituido(() => s.texto(una(p.sugiere)))
    hecho.estado = 'a mano'
    this.mando.avisar({ tipo: 'a mano', paso: p.id, titulo, texto, sugiere })
    guardar(this.ej)
    throw new Parada(p.id, titulo, texto, sugiere)
  }

  private async tramos(p: Paso, hecho: PasoHecho) {
    const region = p.region ? await sustituido(() => this.deLaReceta(this.contexto.region).texto(p.region!)) : this.contexto.region
    hecho.region = region
    const elementos = p.repite ? this.elementos(p.repite) : [undefined]
    const pieza = p.usa ? buscarPieza(p.usa) : undefined
    if (p.usa && !pieza) throw new Fallo({ codigo: 'PIEZA', claro: `no hay ninguna pieza «${p.usa}»` })
    hecho.tramos ??= []
    for (const [i, elemento] of elementos.entries()) {
      const local: Guardados = {}
      const form = pieza ? await sustituido(() => formDePieza(pieza, p.con, this.f.perfil, this.t.s.cuenta, this.deLaReceta(region, elemento))) : this.f
      const ruta = rutaDe(pieza ? completa(pieza) : this.f.receta)
      let ultimo: Tramo | undefined
      for (const sp of pieza ? form.receta.pasos : [p]) {
        // GUARD -> El «cuando» de un paso de la pieza se mira con sus valores.
        if (pieza && !form.cumple(sp.cuando)) continue
        const clave = [...p.repite ? [i] : [], ...pieza ? [sp.id] : []].join('/')
        let t = hecho.tramos.find(t => t.clave === clave)
        if (!t) hecho.tramos.push(t = { clave, titulo: tituloDe(sp), estado: 'pendiente', guardados: {}, ordenes: [], deshacer: [] })
        if (!terminado(t.estado)) {
          // GUARD -> Una pieza ve sus valores y lo que guardan sus pasos, no lo
          // de la receta: taparía lo que le da el «con».
          const guardados = pieza ? local : { ...this.ej.guardados, ...local }
          const suya = pieza && sp.region ? await sustituido(() => this.entorno(form, ruta, guardados, region).texto(sp.region!)) : region
          const etiquetasDeFuera = await sustituido(() => etiquetasDe(p, this.f, this.deLaReceta(suya, elemento)))
          try { await this.tramo(p, sp, t, this.entorno(form, ruta, guardados, suya, { elemento, etiquetasDeFuera })) }
          catch (e) {
            this.fundir(p, hecho)
            throw e
          }
        }
        Object.assign(local, t.guardados)
        ultimo = t
      }
      // Con «usa», «guarda» renombra lo que guardó la pieza: va en el último
      // tramo de este elemento, que al seguir puede no ser el último de todos.
      if (pieza && ultimo) ultimo.guardados = { ...ultimo.guardados, ...(await extraerTodo(local, p.guarda)).guardados }
    }
    this.fundir(p, hecho)
  }

  // Pasa lo guardado por los tramos a la ejecución. En un «repite», cada cosa es
  // la lista de lo que guardó cada elemento.
  private fundir(p: Paso, { tramos }: PasoHecho) {
    const renombra = p.usa ? clavesDe(p.guarda) : [], listas: Record<string, unknown[]> = {}
    for (const t of tramos) for (const [k, v] of Object.entries(t.guardados ?? {})) {
      // GUARD -> A la receta solo le llega lo renombrado: la misma pieza usada
      // dos veces no pisa lo que guardó la primera.
      if (renombra.length && !renombra.includes(k)) continue
      if (p.repite) (listas[k] ??= []).push(v)
      else this.ej.guardados[k] = v
    }
    Object.assign(this.ej.guardados, listas)
  }

  // Sobre qué repite un paso: algo guardado antes o un valor de tipo lista.
  private elementos(nombre: string): { dato: unknown }[] {
    const { guardados } = this.ej, valor = this.f.valor(nombre)
    if (!Object.hasOwn(guardados, nombre) && !valor) throw new Fallo({ codigo: 'REPITE', claro: `«repite: ${nombre}» no es una lista ni nada guardado` })
    const lista = Object.hasOwn(guardados, nombre) ? guardados[nombre] : valor!.dato || []
    return (Array.isArray(lista) ? lista : [lista]).map(dato => ({ dato }))
  }

  // Los pasos de una pieza suelta. Da lo que guardan.
  async pieza(pieza: Pieza, con: Paso['con'], region: string) {
    const form = await formDePieza(pieza, con, this.f.perfil, this.t.s.cuenta, this.deLaReceta(region)), local: Guardados = {}
    for (const sp of form.receta.pasos) {
      const t: Tramo = { clave: '', titulo: tituloDe(sp), estado: 'pendiente', guardados: {}, ordenes: [], deshacer: [] }
      await this.tramo({ id: pieza.pieza }, sp, t, this.entorno(form, rutaDe(completa(pieza)), local, region))
      Object.assign(local, t.guardados)
    }
    return local
  }

  private deLaReceta(region: string, elemento?: Entorno['elemento']) { return this.entorno(this.f, rutaDe(this.f.receta), this.ej.guardados, region, { elemento }) }

  // Las sustituciones de un paso, con los ficheros de quien lo escribe.
  private entorno(form: Formulario, ruta: string, guardados: Guardados, region: string, mas: Partial<Entorno> = {}) {
    return new Sustitucion({
      form, guardados, region, cuenta: this.t.s.cuenta, miIP: preguntarIP, leerFichero: nombre => fichero(ruta, nombre),
      escribirFichero: (nombre, datos) => {
        const dir = join(carpetaDe(this.ej), 'ficheros'), destino = join(dir, basename(nombre))
        mkdirSync(dir, { recursive: true, mode: 0o700 })
        writeFileSync(destino, datos, { mode: 0o600 })
        return destino
      },
      ...mas,
    })
  }

  // ---------------------------------------------------------------------------
  // UN TRAMO
  // ---------------------------------------------------------------------------

  private async tramo(p: Pick<Paso, 'id' | 'con'>, sp: Paso, t: Tramo, s: Sustitucion) {
    if (this.mando.pausa?.()) throw new Pausa()
    delete t.error
    t.guardados ??= {}
    t.ordenes ??= []
    t.deshacer ??= []
    const evento = { paso: p.id, titulo: t.titulo, tramo: t.clave, region: s.e.region }
    let reutilizado = false
    try {
      if (!t.esperando) {
        reutilizado = await this.crear(p.id, sp, t, s)
        t.esperando = sp.espera != null
        this.intentarGuardar()
      }
      if (sp.espera != null) {
        s.e.guardados = { ...s.e.guardados, ...t.guardados }
        await this.esperar(p.id, sp.espera, t, s)
        t.esperando = false
      }
    } catch (e) {
      if (e instanceof Pausa || e instanceof NoSeGuarda) throw e
      const datos = e instanceof Fallo ? e.datos : { codigo: 'ORDEN', claro: (e as Error).message }
      const arreglo = sp.si_falla && Object.hasOwn(sp.si_falla, datos.codigo) ? sp.si_falla[datos.codigo] : undefined
      Object.assign(t, { estado: 'fallado', error: { ...datos, ...arreglo && { arreglo: { ...arreglo, cambia: deLaReceta(p, arreglo.cambia) } } } })
      this.mando.avisar({ ...evento, tipo: 'fallado', texto: datos.claro })
      this.intentarGuardar()
      throw new ErrorPaso(p.id, t.error!)
    }
    t.resumen = resumen(sp, t)
    t.estado = reutilizado && !soloLee(sp) ? 'reutilizado' : 'hecho'
    this.mando.avisar({ ...evento, tipo: t.estado, texto: t.resumen })
    guardar(this.ej)
  }

  // Lanza la orden del tramo, salvo que lo que crea ya exista: entonces dice que
  // se reutiliza.
  private async crear(paso: string, sp: Paso, t: Tramo, s: Sustitucion) {
    if (sp.existe && await this.existe(paso, sp, t, s)) return true
    if (!sp.orden) return false
    const secreto = sp.guarda_en_fichero
    let ruta = ''
    if (secreto) {
      // GUARD -> Antes de crear nada: si el fichero ya existe no se pisa (puede
      // ser una clave tuya), y no se lanza la orden.
      ruta = (await sustituido(() => s.texto(secreto.ruta ?? ''))).replace(/^~\//, () => homedir() + '/')
      if (existsSync(ruta)) throw new Fallo({ codigo: 'FICHERO_EXISTE', claro: `ya existe ${conTilde(ruta)}; no se pisa. Cambia el nombre o muévelo` })
    }
    const entrada = sp.entrada ? (await this.lanzar(paso, t, s, sp.entrada)).salida.trim() : undefined
    const { datos } = await this.lanzar(paso, t, s, ordenCon(sp, s.e.form), { entrada })
    if (secreto) {
      const dato = await extraer(datos, secreto.extrae ?? '', s).then(comoTexto).catch(() => '')
      // GUARD -> Vacío no se escribe: bloquearía el reintento.
      if (!dato.trim()) throw new Fallo({ codigo: 'FICHERO_VACIO', claro: `aún no hay nada que guardar en ${conTilde(ruta)}; vuelve a intentarlo en unos minutos` })
      try {
        mkdirSync(dirname(ruta), { recursive: true, mode: 0o700 })
        writeFileSync(ruta, dato.endsWith('\n') ? dato : dato + '\n', { mode: 0o600 })
      } catch (e) { throw new Fallo({ codigo: 'FICHERO', claro: `no se pudo escribir ${ruta}: ${razonFichero(e, ruta)}` }) }
      t.ficheros = [...t.ficheros ?? [], ruta]
    }
    Object.assign(t.guardados, (await extraerTodo(datos, sp.guarda, s)).guardados)
    s.e.guardados = { ...s.e.guardados, ...t.guardados }
    await this.apuntarDeshacer(paso, sp, t, s)
    return false
  }

  // MOTIVO -> Que «existe» falle en la nube quiere decir «no está»; una orden mal
  // sustituida o una sesión caducada es un fallo.
  private async existe(paso: string, sp: Paso, t: Tramo, s: Sustitucion) {
    let datos: unknown
    try { ({ datos } = await this.lanzar(paso, t, s, sp.existe!)) }
    catch (e) {
      if (!(e instanceof Fallo) || ['SUSTITUCION', 'PROGRAMA'].includes(e.datos.codigo) || e.datos.caducada) throw e
      return false
    }
    const { guardados, completo } = await extraerTodo(datos, sp.guarda_si_existe, s)
    if (completo) Object.assign(t.guardados, guardados)
    return completo
  }

  private async apuntarDeshacer(paso: string, sp: Paso, t: Tramo, s: Sustitucion) {
    const lista = sp.deshace == null ? [] : [sp.deshace].flat()
    if (!lista.length || (lista.length === 1 && lista[0] === 'no')) return
    const d: Deshacer = { paso, titulo: t.titulo, ordenes: [], region: s.e.region }
    await sustituido(async () => {
      for (const [i, x] of lista.entries()) {
        const pregunta = typeof x === 'string' ? undefined : x
        d.ordenes.push(await s.orden(pregunta ? pregunta.orden : x as string))
        if (!pregunta) continue
        const { extrae, hasta, falla_si = '', cada, maximo } = pregunta
        d.preguntas = { ...d.preguntas, [i]: {
          extrae: await expresion(extrae, s), hasta: await s.texto(hasta), falla_si: await s.texto(falla_si),
          cada: leerDuracion(cada) * 1e6, maximo: leerDuracion(maximo) * 1e6,
        } }
      }
    }, 'no se puede saber cómo se borra: ')
    t.deshacer.push(d)
  }

  // Sustituye, comprueba el programa, lanza y apunta la orden en el tramo.
  private async lanzar(paso: string, t: Tramo, s: Sustitucion, plantilla: string, mas: Pick<Orden, 'entrada' | 'callada'> = {}) {
    const linea = await sustituido(() => s.orden(plantilla)), campos = linea.trim().split(/\s+/), { region } = s.e
    if (campos[0] && !this.programas.includes(campos[0])) throw new Fallo({ codigo: 'PROGRAMA', claro: `la receta no declara «${campos[0]}» en «programas»` })
    const claro = this.ejecutor.porqueNo(campos)
    if (claro) throw new Fallo({ codigo: 'NO_SE_LANZA', claro, orden: linea })
    const orden = { titulo: t.titulo, linea, region, ...mas }, mostrada = this.ejecutor.mostrada(orden)
    t.ordenes.push(mostrada)
    this.mando.avisar({ tipo: 'orden', paso, titulo: t.titulo, tramo: t.clave, orden: mostrada, region })
    return this.ejecutor.lanzar(orden)
  }

  // Espera con «wait» o preguntando hasta el estado buscado.
  private async esperar(paso: string, e: NonNullable<Paso['espera']>, t: Tramo, s: Sustitucion) {
    const evento: Evento = { tipo: 'esperando', paso, titulo: t.titulo, tramo: t.clave, region: s.e.region }
    if (typeof e === 'string') {
      this.mando.avisar(evento)
      await this.lanzar(paso, t, s, e)
      return
    }
    const cada = leerDuracion(e.cada) || 15_000, maximo = leerDuracion(e.maximo) || 600_000
    // Lo que se busca puede ser un valor («{final}»: SUCCEEDED o FAILED).
    const hasta = await sustituido(() => s.texto(e.hasta)), fallaSi = await sustituido(() => s.texto(e.falla_si ?? ''))
    this.mando.avisar({ ...evento, texto: `esperando «${hasta}»` })
    for (let llevado = 0; ; llevado += cada) {
      let estado = 'todavía no se ve', datos: unknown, visto = false
      try {
        // Se apunta la primera pregunta; las demás son la misma.
        ({ datos } = await this.lanzar(paso, t, s, e.orden, { callada: llevado > 0 }))
        visto = true
      } catch (error) {
        // MOTIVO -> Lo recién creado puede tardar en verse: mientras se espera,
        // «no existe» es «todavía no».
        if (!(error instanceof Fallo) || !noExiste(error.datos.codigo)) throw error
      } finally { if (llevado) t.ordenes.pop() }
      if (visto) {
        const consulta = await sustituido(() => expresion(e.extrae, s))
        try { estado = comoTexto(consultar(datos, consulta)) } catch { estado = '' }
      }
      if (visto && estado === hasta) {
        Object.assign(t.guardados, (await extraerTodo(datos, e.guarda, s)).guardados)
        return
      }
      if (fallaSi && estado === fallaSi) throw this.esperaFallida(estado, e.dice, datos)
      if (llevado + cada > maximo) {
        throw new Fallo({ codigo: 'ESPERA_AGOTADA', claro: `tras ${duracion(maximo)} sigue en «${estado}» y se buscaba «${hasta}»` })
      }
      if (this.mando.pausa?.()) throw new Pausa()
      await Bun.sleep(cada)
    }
  }

  // Lo que dijo: la primera línea en la razón y todo en el mensaje.
  private esperaFallida(estado: string, dice = '', datos: unknown) {
    let mensaje = ''
    try { if (dice) mensaje = comoTexto(consultar(datos, dice)).trim() } catch { /* sin más que decir */ }
    return new Fallo({ codigo: 'ESPERA_FALLA', claro: `la espera terminó en «${estado}»` + (mensaje && ': ' + mensaje.split('\n')[0]), mensaje })
  }
}

// Los valores de una pieza con lo que le da el «con» de quien la usa.
export async function formDePieza(pieza: Pieza, con: Paso['con'], perfil: Formulario['perfil'], cuenta: string, s: Sustitucion) {
  const form = new Formulario(pieza, perfil), pendientes = new Map<string, unknown>()
  // MOTIVO -> Sin esto, un defecto con «{cuenta}» se queda en «<cuenta>».
  form.ponerContexto(cuenta, s.e.region)
  for (const k of clavesDe(con)) {
    let texto: string
    try { texto = await s.texto([con![k]].flat().join(',')) }
    catch (e) { pendientes.set(k, e); continue }
    form.poner(k, texto, 'receta')
  }
  // Lo que no se sabe solo hace falta si la pieza lo pregunta con lo que ya se le
  // ha dado.
  for (const [k, e] of pendientes) if (form.visible(k)) throw e
  return form
}

// Hace una pieza que solo mira, sin dejar ejecución, y da lo que guarda. Sus
// ficheros van a una carpeta temporal.
export async function ejecutarPieza(ref: string, con: Paso['con'], f: Formulario, guardados: Guardados, region: string, t: Trabajo, reconectar?: Reconectar) {
  const pieza = buscarPieza(ref)
  if (!pieza) throw new Error(`no hay ninguna pieza «${ref}»`)
  const dir = mkdtempSync(join(tmpdir(), 'nubeiro-pieza-'))
  try {
    const ej = sinGuardar({
      numero: '', receta: ref, titulo: pieza.titulo, proveedor: nombreProveedor, contexto: t.c.nombre, perfil: t.c.perfil, region, valores: [],
      estado: 'en marcha', inicio: ahora(), pasos: [], guardados: { ...guardados },
    }, dir)
    return await new Corrida(ej, f, t, { avisar: () => {}, reconectar }, programasDe(pieza, t)).pieza(pieza, con, region)
  } finally { rmSync(dir, { recursive: true, force: true }) }
}

export function noExiste(codigo: string) {
  return !!erroresNube.no_existe?.some(c => c.startsWith('*') ? codigo.endsWith(c.slice(1)) : c === codigo)
}

// Cómo llama la receta al valor que una pieza propone cambiar, si el paso se lo
// pasa tal cual: quien sigue la ejecución cambia valores de la receta.
function deLaReceta(p: Pick<Paso, 'con'>, cambia = '') {
  const dato = p.con?.[cambia]
  return typeof dato === 'string' && /^\{([A-Za-z_][A-Za-z0-9_]*)\}$/.exec(dato.trim())?.[1] || cambia
}

// Una expresión de «guarda» con sus valores puestos, cada uno como texto de un
// literal de JMESPath. Las llaves que no son marcas son de la expresión.
export async function expresion(texto: string, s?: Sustitucion) {
  if (!s) return texto
  const trozos = trocearLaxo(texto).map(async m => typeof m === 'string' ? m : (await s.texto(`{${m.texto}}`)).replace(/[\\']/g, '\\$&'))
  return (await Promise.all(trozos)).join('')
}

const extraer = async (datos: unknown, consulta: string, s?: Sustitucion) => consultar(datos, await expresion(consulta, s))

// Saca cada cosa que se guarda. Si alguna no viene, o viene vacía, no está
// completo: así «existe» sabe que no hay nada.
async function extraerTodo(datos: unknown, guarda: Record<string, string> | undefined, s?: Sustitucion) {
  const guardados: Guardados = {}
  let completo = true
  for (const k of clavesDe(guarda)) {
    const v = await extraer(datos, guarda![k], s).catch(() => undefined)
    if (v == null || v === '' || (Array.isArray(v) && !v.length)) completo = false
    else guardados[k] = v
  }
  return { guardados, completo }
}

// Un guardado para leerlo: una lista con sus elementos separados y sin las
// comillas que AWS pone a un ETag.
function leible(v: unknown): string {
  return Array.isArray(v) ? v.map(leible).join(' · ') : comoTexto(v).replace(/^"(.*)"$/s, '$1')
}

// Lo que se enseña de un tramo hecho: lo primero que guardó y sus ficheros.
function resumen(sp: Paso, t: Tramo) {
  const primero = [...clavesDe(sp.guarda), ...clavesDe(sp.guarda_si_existe)].find(k => Object.hasOwn(t.guardados, k))
  const partes = [...primero === undefined ? [] : [leible(t.guardados[primero])], ...(t.ficheros ?? []).map(f => 'en ' + conTilde(f))]
  return partes.length || !clavesDe(sp.guarda).length ? partes.join(' · ') : 'no hay'
}
