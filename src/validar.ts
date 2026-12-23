import { compilar } from './jmespath'
import { readFileSync, realpathSync, statSync } from 'node:fs'
import { dirname, isAbsolute, join, normalize, relative } from 'node:path'
import { buscarPieza, fuentes, listas, nombreProveedor, origenVariante, programa, recursos, regiones, serviciosNube, tarifas, type Paso, type Pieza, type Receta } from './catalogo'

import { decodificar, lineaDe } from './decodificar'
import { formatos } from './formato'

export interface Aviso { ruta: string; linea: number; razon: string; leve?: boolean }
const tipos = ['texto', 'cidr', 'numero', 'si_no', 'eleccion', 'recurso', 'lista', 'region', 'tamaño', 'carpeta']
const laxa = /(?<!\$)\{([A-Za-z_][A-Za-z0-9_]*(?:[.:][A-Za-z0-9_.:-]+)?)\}/g
const lista = <T>(dato: T | T[] | undefined): T[] => Array.isArray(dato) ? dato : dato == null || dato === '' ? [] : [dato]
const claves = (mapa?: object) => Object.keys(mapa ?? {})
const local = (ref: string, carpeta: string) => String(ref).replace(new RegExp(`^${nombreProveedor}/`), '').replace(new RegExp(`^${carpeta}/`), '')
const adjuntos = import.meta.glob<string>(['../catalogo/aws/recetas/*/*', '../catalogo/aws/piezas/*'], { eager: true, import: 'default', query: '?raw' })
const fuera = (ruta: string) => isAbsolute(ruta) || ruta === '..' || ruta.startsWith('../')

function fichero(ruta: string, nombre: string) {
  const limpio = normalize(nombre)
  if (fuera(limpio)) return
  const dir = dirname(ruta)
  if (!isAbsolute(dir)) return adjuntos['../' + join(dir, limpio)]
  try {
    const base = realpathSync(dir), destino = realpathSync(join(base, limpio))
    if (!fuera(relative(base, destino)) && statSync(destino).isFile()) return readFileSync(destino, 'utf8')
  } catch { return }
}
const recurso = (ref: string) => recursos.some(r => r.recurso === local(ref, 'recursos'))

export function expresionValida(x: string) {
  try { compilar(x); return true } catch { return false }
}

export function marcas(valor: unknown, mal: (razon: string) => void): string[] {
  const texto = String(valor ?? ''), resultado: string[] = []
  function error(razon: string, inicio: number) {
    const resto = [...texto.slice(inicio)]
    mal(`${razon} en «${resto.slice(0, 40).join('')}${resto.length > 40 ? '…' : ''}»`)
    return []
  }
  let abierta = -1
  for (let i = 0; i < texto.length; i++) {
    if (texto[i] === '{') {
      if (abierta >= 0) return error('llave dentro de llave', abierta)
      abierta = i
    } else if (texto[i] === '}') {
      if (abierta < 0) return error('llave «}» suelta', Math.max(0, i - 20))
      if (abierta + 1 === i) return error('llaves vacías', abierta)
      resultado.push(texto.slice(abierta + 1, i))
      abierta = -1
    }
  }
  return abierta < 0 ? resultado : error('llave «{» sin cerrar', abierta)
}

function guardados(p: Paso) {
  return [...claves(p.guarda_si_existe), ...claves(p.guarda), ...claves(typeof p.espera === 'object' ? p.espera?.guarda : undefined)]
}

export function validar(r: Receta | Pieza, patrones: string[]) {
  const avisos: Aviso[] = [], fuente = fuentes.get(r)
  const receta = 'receta' in r, nombre = receta ? r.receta : r.pieza
  const ruta = fuente?.ruta ?? `catalogo/${nombreProveedor}/` + (receta ? `recetas/${nombre}/receta.yaml` : `piezas/${nombre}.yaml`)
  const leido = fuente ? r : decodificar(adjuntos['../' + ruta], formatos[receta ? 'receta' : 'pieza'])
  const vistos = new Set<string>()
  const anotar = (razon: string, leve = false) => avisos.push({ ruta, linea: 1, razon, leve })
  if (fuente && fuente.declarado !== nombre) anotar(`${receta ? 'la receta' : 'la pieza'} se llama «${fuente.declarado}» y su ${receta ? 'carpeta' : 'archivo'} «${nombre}»`)
  const sobre = !receta && r.sobre
  if (sobre && !recurso(sobre)) anotar(`«sobre: ${sobre}» no es un tipo de recurso`)
  const servicios = serviciosNube.map(s => s.servicio)
  for (const id of r.servicios ?? []) if (servicios.length && !servicios.includes(id)) anotar(`el servicio «${id}» no existe; los servicios son ${servicios.join(', ')}`)
  if (servicios.length && !r.servicios?.length && !(sobre && serviciosNube.some(s => s.recursos?.includes(sobre)))) anotar(`no dice qué servicios usa (servicios: [${servicios[0]}, …]): no saldrá en ninguno`, true)
  if (servicios.length && !receta && !r.describe?.trim()) anotar('no tiene «describe»: qué hace y cuándo se usa, para su ficha', true)
  if (receta) {
    if (!r.esquema?.trim() && r.pasos.some(p => !p.calcula)) anotar('no tiene «esquema»: el dibujo de lo que monta, para su ficha', true)
    const ancho = Math.max(...(r.esquema ?? '').split('\n').map(l => [...l.replace(/ +$/, '')].length))
    if (ancho > 72) anotar(`el esquema tiene ${ancho} columnas y caben 72`)
    else if (ancho > 44) anotar(`el esquema tiene ${ancho} columnas: en la ficha de una terminal de 80 caben 44`, true)
  }
  const valores = r.valores ?? {}, disponibles = new Set(claves(valores)), ids = new Set<string>()
  const programas = r.programas?.length ? r.programas : [programa]
  const variantes = r.variantes ?? {}
  const tipo = (clave: string) => valores[clave]?.tipo
  const condicion = (x: string) => tipo(String(x).trim().replace(/^no +/, '')) === 'si_no'
  function sitio(donde: string, linea: number, repite = false) {
    const mal = (razon: string, leve = false) => avisos.push({ ruta, linea, razon: `${donde}: ${razon}`, leve })
    function comprobar(m: string, escenario = false) {
      const [, clase, clave, papel] = /^([^:]*):([^:]*):?(.*)$/s.exec(m) ?? [], [k, campo] = m.split('.')
      if (clave !== undefined) {
        if (clase === 'patron') {
          if (!patrones.includes(clave) && !Object.hasOwn(r.patrones ?? {}, clave)) mal(`no hay ningún patrón «${clave}» en el perfil ni en la receta`)
        } else if (clase === 'etiquetas') {
          if (papel && !disponibles.has(papel)) mal(`«{${m}}» toma el nombre de «${papel}», que no es un valor ni algo guardado antes`)
        } else if (clase === 'fichero' || clase === 'fichero64') {
          const limpio = normalize(clave)
          if (vistos.has(limpio)) return
          const datos = fichero(ruta, limpio)
          if (datos === undefined) { mal(`no hay ningún fichero «${clave}» junto a la receta`); return }
          vistos.add(limpio)
          const dentro = sitio(`${donde}, fichero «${clave}»`, linea, repite)
          const pendientes: string[] = []
          for (const [, marca] of datos.matchAll(laxa)) {
            if (/^(fichero|etiquetas):/.test(marca)) dentro.mal(`dentro de un fichero solo vale «{fichero64:…}», no «{${marca}}»`)
            else pendientes.push(marca)
          }
          for (const marca of pendientes) dentro.comprobar(marca, escenario)
        } else mal(`«{${m}}» no es una sustitución que nubeiro conozca`)
      } else if (k === 'elemento') {
        if (!repite) mal(`«{${m}}» solo vale en un paso con «repite»`)
      } else if (k === 'escenario') {
        if (!escenario) mal('«{escenario}» solo vale en las líneas de un cálculo')
      } else if (!(k === 'perfil' && campo) && !['cuenta', 'mi_ip', 'region'].includes(k) && !disponibles.has(k)) mal(`«{${m}}» no es un valor ni algo guardado antes`)
    }
    function texto(dato: unknown, escenario = false) {
      for (const m of marcas(dato, mal)) comprobar(m, escenario)
    }
    function expresion(x: string) {
      const limpia = String(x).replace(laxa, (_, m) => { comprobar(m); return '0' })
      if (!expresionValida(limpia)) mal(`«${x}» no es una expresión válida`)
    }
    function orden(o?: string) {
      if (!o) return
      texto(o)
      const primero = String(o).trim().split(/\s+/)[0]
      if (primero && !primero.includes('{') && !programas.includes(primero)) mal(`usa «${primero}» y la receta no lo declara en «programas»`)
    }
    function cuando(c?: string | string[]) {
      for (const x of lista(c)) if (!condicion(x)) mal(`«cuando: ${x}» tiene que ser un valor de tipo si_no`)
    }
    function region(z?: string) {
      if (!z) return
      if (String(z).includes('{')) {
        for (const m of marcas(z, mal)) if (m.includes(':') || tipo(m.split('.')[0]) !== 'region') mal(`«${m}» no es un valor de tipo region`)
      } else if (regiones.length && !regiones.includes(z)) mal(`«${z}» no es una región de ${nombreProveedor}`)
    }
    function usa(ref: string, con: Paso['con'] = {}) {
      const p = buscarPieza(ref)
      if (!p) { mal(`no hay ninguna pieza «${ref}»`); return [] }
      if (p.pasos.some(p => p.repite)) mal(`la pieza «${p.pieza}» repite un paso; desde una receta, pon el «repite» en el paso que la usa`)
      for (const [k, dato] of Object.entries(con)) {
        if (!Object.hasOwn(p.valores ?? {}, k)) mal(`la pieza «${p.pieza}» no tiene ningún valor «${k}»`)
        for (const t of lista(dato)) texto(t)
      }
      for (const [k, v] of Object.entries(p.valores ?? {})) if (!Object.hasOwn(con, k) && !Object.hasOwn(v, 'defecto') && !v.cuando) mal(`la pieza «${p.pieza}» necesita «${k}» y el paso no se lo da`)
      return p.pasos.flatMap(guardados)
    }
    return { mal, texto, expresion, orden, cuando, region, usa, comprobar }
  }
  for (const [k, v] of Object.entries(valores)) {
    const s = sitio(`valor «${k}»`, lineaDe(leido, 'valores', k))
    if (v.tipo && !tipos.includes(v.tipo)) s.mal(`el tipo «${v.tipo}» no existe; los tipos son ${tipos.join(', ')}`)
    if (['sí', 'si', 'true'].includes(String(v.crea)) && v.tipo !== 'carpeta') s.mal('«crea» solo vale en un valor de tipo carpeta')
    if (v.dentro_de && tipo(v.dentro_de) !== 'cidr') s.mal(`«dentro_de: ${v.dentro_de}» tiene que ser un valor de tipo cidr`)
    for (const x of lista(v.sin_solape)) if (tipo(x) !== 'cidr') s.mal(`«sin_solape: ${x}» tiene que ser un valor de tipo cidr`)
    s.cuando(v.cuando)
    if (typeof v.de === 'string' && !recurso(v.de) && !listas.some(l => l.lista === local(String(v.de), 'listas'))) s.mal(`«de: ${v.de}» no es una lista ni un tipo de recurso`)
    for (const t of lista(v.defecto)) {
      s.texto(t)
      if (String(t).includes('{mi_ip}')) s.mal('«{mi_ip}» no vale en un valor por defecto; ponlo en la orden')
    }
  }
  for (const [k, v] of Object.entries(variantes)) {
    const externo = origenVariante.get(v), linea = externo ? lineaDe(v) : lineaDe(leido, 'variantes', k)
    const s = sitio(`variante «${k}»`, linea)
    for (const [clave, dato] of Object.entries(v)) {
      if (clave === 'describe') continue
      if (!Object.hasOwn(valores, clave)) {
        const razon = `«${clave}» no es un valor de la receta`
        if (externo) avisos.push({ ruta: externo, linea, razon: `variante «${k}»: ${razon}` })
        else s.mal(razon)
      }
      for (const t of lista(dato)) s.texto(t)
    }
  }
  for (const [k, v] of Object.entries(r.etiquetas ?? {})) sitio(`etiqueta «${k}»`, 0).texto(v)
  const guardadosAntes = new Set<string>()
  for (const [i, p] of r.pasos.entries()) {
    const linea = lineaDe(leido, 'pasos', i), donde = `paso «${p.id ?? ''}»`
    const s = sitio(donde, linea, !!p.repite)
    if (!p.id) avisos.push({ ruta, linea, razon: 'hay un paso sin id' })
    else if (ids.has(p.id)) s.mal('hay otro paso con ese id')
    ids.add(p.id)
    const titulo = marcas(p.titulo, () => {})[0]
    if (titulo) s.mal(`el título no se sustituye: «{${titulo}}» saldría tal cual`, true)
    const n = [p.orden, p.usa, p.calcula, p.manual].filter(Boolean).length
    if (!n && !p.espera) s.mal('no tiene orden, ni usa, ni calcula, ni manual, ni espera')
    else if (n > 1) s.mal('tiene más de una de orden, usa, calcula y manual; es una sola')
    else if (p.manual && (p.repite || p.espera || p.existe)) s.mal('un paso a mano solo lleva su texto, su «sugiere», su «cuando» y su «explica»')
    if (p.sugiere && !p.manual) s.mal('«sugiere» solo va en un paso a mano: es la orden que se enseña para copiarla')
    s.cuando(p.cuando)
    s.region(p.region)
    if (p.repite && tipo(p.repite) !== 'lista' && !guardadosAntes.has(p.repite)) s.mal(`«repite: ${p.repite}» tiene que ser un valor de tipo lista o algo guardado antes`)
    s.orden(p.existe)
    Object.values(p.guarda_si_existe ?? {}).forEach(s.expresion)
    if (!p.usa) Object.values(p.guarda ?? {}).forEach(s.expresion)
    s.orden(p.orden)
    if (p.manual) { s.texto(p.manual); s.texto(p.sugiere) }
    for (const [k, valor] of Object.entries(p.opciones ?? {})) {
      for (const x of k.split(',').map(x => x.trim()).filter(Boolean)) if (!condicion(x)) s.mal(`«opciones» de «${x}»: tiene que ser un valor de tipo si_no`)
      s.texto(valor)
    }
    for (const t of Object.values(p.etiquetas ?? {})) s.texto(t)
    s.orden(p.entrada)
    if (p.entrada && !p.orden) s.mal('«entrada» va a una «orden» y este paso no tiene')
    if (claves(p.opciones).length && !p.orden) s.mal('«opciones» se añaden a una «orden» y este paso no tiene')
    const antes = new Set(disponibles)
    for (const k of [...claves(p.guarda_si_existe), ...claves(p.guarda)]) disponibles.add(k)
    if (p.espera) {
      const e = sitio(donde, lineaDe(leido, 'pasos', i, 'espera'), !!p.repite)
      if (typeof p.espera === 'string') e.orden(p.espera)
      else {
        e.orden(p.espera.orden)
        if (!p.espera.hasta) e.mal('la espera pregunta pero no dice «hasta» qué respuesta')
        Object.values(p.espera.guarda ?? {}).forEach(e.expresion)
        e.texto(p.espera.hasta); e.texto(p.espera.falla_si)
        if (p.espera.extrae) e.expresion(p.espera.extrae)
        if (p.espera.dice) e.expresion(p.espera.dice)
        for (const k of claves(p.espera.guarda)) disponibles.add(k)
      }
    }
    if ((p.deshace == null || Array.isArray(p.deshace) && !p.deshace.length) && p.orden) s.mal('no dice cómo se deshace; si no hay nada que deshacer, pon «deshace: "no"»', true)
    for (const d of lista(p.deshace)) {
      if (typeof d === 'string') { if (d !== 'no') s.orden(d) }
      else {
        s.orden(d.orden)
        const pregunta = sitio(donde, lineaDe(d) || linea, !!p.repite)
        if (d.extrae) pregunta.expresion(d.extrae)
        pregunta.texto(d.hasta)
      }
    }
    const propios = guardados(p)
    for (const k of propios) if (!antes.has(k)) disponibles.delete(k)
    const g = p.guarda_en_fichero
    if (g) {
      s.texto(g.ruta)
      if (!g.ruta || !g.extrae) s.mal('«guarda_en_fichero» necesita «ruta» y «extrae»')
      else s.expresion(g.extrae)
      if (!p.orden) s.mal('«guarda_en_fichero» solo vale con «orden»')
    }
    if (p.consola && !recurso(p.consola)) s.mal(`«consola: ${p.consola}» no es un tipo de recurso`)
    for (const codigo of claves(p.si_falla).sort()) {
      const cambia = p.si_falla![codigo].cambia
      if (cambia && !Object.hasOwn(valores, cambia)) s.mal(`«si_falla» cambia «${cambia}», que no es un valor`)
    }
    if (p.usa) {
      const guarda = s.usa(p.usa, p.con)
      if (!claves(p.guarda).length) propios.push(...guarda)
      for (const x of Object.values(p.guarda ?? {})) if (guarda.length && !guarda.includes(x)) s.mal(`la pieza «${p.usa}» no guarda «${x}»`)
    }
    if (p.calcula) {
      const c = p.calcula, t = tarifas.find(t => t.tarifa === local(c.tarifa, 'tarifas'))
      if (!t) s.mal(`no hay ninguna tarifa «${c.tarifa ?? ''}»`)
      s.texto(c.escenarios); s.texto(c.cuenta_por_grupo)
      for (const l of c.lineas ?? []) {
        s.cuando(l.cuando)
        for (const x of [l.grupo, l.region, l.concepto, l.cantidad]) s.texto(x, true)
        if (t && !String(l.concepto).includes('{') && !Object.hasOwn(t.conceptos ?? {}, l.concepto)) s.mal(`la tarifa «${t.tarifa}» no tiene el concepto «${l.concepto ?? ''}»`)
      }
    }
    for (const k of propios) { disponibles.add(k); guardadosAntes.add(k) }
  }
  for (const [i, c] of (r.comprobaciones ?? []).entries()) {
    const s = sitio(`comprobación «${c.titulo ?? ''}»`, lineaDe(leido, 'comprobaciones', i))
    const n = [c.orden, c.manual, c.usa, c.total].filter(Boolean).length
    if (!n) s.mal('no tiene orden, ni manual, ni usa, ni total')
    if (n > 1) s.mal('tiene más de una de orden, manual, usa y total; es una sola')
    s.cuando(c.cuando)
    s.texto(c.pista)
    if (c.variante && !Object.hasOwn(variantes, c.variante)) s.mal(`la receta no tiene ninguna variante «${c.variante}»`)
    if (c.total) {
      s.texto(c.total.grupo); s.texto(c.total.escenario)
      if (typeof c.es !== 'number') s.mal('un «total» se compara con un número en «es»')
    }
    s.region(c.region); s.orden(c.orden); s.texto(c.contiene)
    if (c.extrae) s.expresion(c.extrae)
    if (c.usa) s.usa(c.usa, c.con)
  }
  return avisos.sort((a, b) => a.linea - b.linea)
}
