import { grupo, listaDeSerie, palabras, piezas, recursos, resumen, serviciosNube, soloCalcula, todas, type Pieza } from './catalogo'
import { fallo, json, listar } from './plano'

export function llano(s: string) {
  return s.toLowerCase().replace(/[áéíóúü]/g, c => 'aeiouu'['áéíóúü'.indexOf(c)]).trim().replace(/\s+/g, ' ')
}

export function coincide(texto: string, filtro: string) {
  const t = llano(texto), f = llano(filtro)
  return t.includes(f) || Object.entries(palabras).some(([a, b]) => f.includes(llano(a)) && t.includes(f.replaceAll(llano(a), llano(b))))
}

export function serviciosPieza(p: Pieza) {
  if (p.servicios?.length) return p.servicios.map(id => serviciosNube.find(s => s.servicio === id)?.titulo ?? id)
  const servicio = serviciosNube.find(s => p.sobre && s.recursos?.includes(p.sobre))
  return servicio ? [servicio.titulo] : []
}

export function buscar(args: string[], comoJSON: boolean) {
  const texto = args.join(' ')
  if (!texto) return fallo('FALTA_TEXTO', 'di qué buscas: nubeiro buscar <texto> (vale «target group» y vale «grupo de destino»)')
  const resultados: { lanzar: string; nombre: string; tipo: string; titulo: string }[] = []
  for (const r of todas) {
    const pasos = r.pasos.flatMap(p => [p.titulo, piezas.find(v => v.pieza === p.usa?.split('/').pop())?.titulo])
    if (coincide([r.receta, r.titulo, r.resumen, r.describe, r.origen, resumen(r).servicios.join(' '), ...pasos].join(' · '), texto)) {
      const lanzar = soloCalcula(r) ? `nubeiro coste ${r.receta.replace(/^coste-/, '')}` : `nubeiro receta ${r.receta}`
      resultados.push({ lanzar, nombre: r.receta, tipo: 'receta', titulo: r.titulo })
    }
  }
  for (const p of piezas) {
    if (coincide([p.pieza, p.titulo, p.resumen, p.describe, ...serviciosPieza(p)].join(' '), texto)) {
      resultados.push({ lanzar: `nubeiro pieza ${p.pieza}`, nombre: p.pieza, tipo: 'pieza', titulo: p.titulo })
    }
  }
  for (const r of recursos) {
    if (coincide([r.recurso, r.titulo, r.plural, r.que_es].join(' '), texto)) {
      resultados.push({ lanzar: `nubeiro ver ${r.recurso}`, nombre: r.recurso, tipo: 'tipo_recurso', titulo: r.titulo })
    }
  }
  if (comoJSON) return resultados.forEach(json)
  if (!resultados.length) return console.log(`nubeiro · buscar · ${texto}\n  nada: ni recetas, ni acciones, ni tipos de recurso; para una orden suelta, «nubeiro orden -- aws …»`)
  const seccion: Record<string, string> = { receta: 'recetas', pieza: 'acciones', tipo_recurso: 'tipos de recurso' }
  listar('buscar · ' + texto, resultados.map(r => ({ grupo: seccion[r.tipo], columnas: [r.nombre, r.titulo, r.lanzar] })))
}

export function listarCatalogo(orden: string, args: string[]) {
  const comoJSON = args.includes('--json') || args.includes('-json')
  const resto = args.filter(a => a !== '--json' && a !== '-json')
  if (orden === 'buscar') return buscar(resto, comoJSON)
  if (orden === 'piezas') {
    if (resto.length) return fallo('OPCION_NO_VALE', 'nubeiro piezas [--json]')
    const filas = piezas.map(p => ({
      describe: p.describe?.trim().replace(/\s+/g, ' ') || undefined, fuente: p.fuente ?? 'serie',
      nombre: p.pieza, servicios: serviciosPieza(p), sobre: p.sobre || undefined, tipo: 'pieza', titulo: p.titulo,
    }))
    if (comoJSON) return filas.forEach(json)
    listar('piezas', [...serviciosNube.map(s => s.titulo), 'sin servicio'].flatMap(grupo => filas
      .filter(f => (f.servicios[0] ?? 'sin servicio') === grupo)
      .map(f => ({ grupo, columnas: [f.nombre, f.titulo, f.servicios.join(' · '), f.sobre ? `sobre ${f.sobre}` : '', `[${f.fuente}]`] }))))
    return
  }
  const pedido = resto.length === 0 ? 'tema' : resto.length === 2 && /^--?por$/.test(resto[0]) ? resto[1] : resto.length === 1 ? resto[0].match(/^--?por=(.*)$/)?.[1] : undefined
  const por = pedido === 'modulo' ? 'módulo' : pedido
  if (!por || !['tema', 'módulo', 'servicio'].includes(por)) return fallo('OPCION_NO_VALE', 'nubeiro recetas [--por tema|modulo|servicio] [--json]')
  const recetas = listaDeSerie(por)
  if (comoJSON) return recetas.map(resumen).forEach(json)
  listar('recetas', recetas.map(r => {
    const f = resumen(r), n = f.variantes.length
    return { grupo: grupo(r, por), columnas: [f.nombre, f.titulo, f.servicios.join(' · '), `${n} variante${n === 1 ? '' : 's'}`, f.origen, `[${f.borrador ? 'borrador' : f.fuente}]`] }
  }))
}
