import { homedir } from 'node:os'
import { erroresCatalogo, fuentes, listas, nombreProveedor, piezas, recursos, serviciosNube, simulacros, tarifas, todas } from './catalogo'
import { hogar } from './opciones'
import { prepararHogar } from './configuracion'
import { fallo } from './plano'
import { validar, marcas, expresionValida, type Aviso } from './validar'

function revisarSueltos(avisos: Aviso[]) {
  function archivo(dato: object, clase: string, nombre: string) {
    const fuente = fuentes.get(dato)
    const ruta = fuente?.ruta ?? `catalogo/${nombreProveedor}/${clase.slice(3)}s/${nombre}.yaml`
    const anotar = (razon: string, linea = 0, leve = false) => avisos.push({ ruta, linea, razon, leve })
    if (fuente && fuente.declarado !== nombre) anotar(`${clase} se llama «${fuente.declarado}» y su archivo «${nombre}»`, 1)
    return anotar
  }
  const buscar = (ref: string) => recursos.find(r => r.recurso === ref.replace(/^([^/]+\/)?recursos\//, ''))
  for (const r of recursos) {
    const anotar = archivo(r, 'el recurso', r.recurso)
    if (!r.que_es?.trim()) anotar('no tiene «que_es»: qué es este tipo de recurso, para su ficha', 1, true)
    for (const d of r.detalle ?? []) if (d.recurso && !buscar(d.recurso)) anotar(`detalle «${d.titulo}»: «${d.recurso}» no es un tipo de recurso`)
    const desde = r.lista?.desde
    if (desde) {
      const padre = buscar(desde)
      if (!padre) anotar(`«lista.desde: ${desde}» no es un tipo de recurso`)
      else if (!padre.detalle?.some(d => d.recurso === r.recurso)) anotar(`«lista.desde: ${desde}»: «${desde}» no tiene un detalle con «recurso: ${r.recurso}», que dice cómo listarlos dentro`)
    }
    for (const c of r.ver?.campos ?? []) if (c.recurso && !buscar(c.recurso)) anotar(`campo «${c.titulo}»: «${c.recurso}» no es un tipo de recurso`)
    for (const texto of [r.consola, r.lista?.orden, r.ver?.orden, r.etiquetar, r.desetiquetar, r.borrar, r.detalle?.map(d => d.filtro)].flat()) {
      for (const m of marcas(texto, anotar)) if (m.includes(':') || !['id', 'nombre', 'region', 'cuenta', 'clave', 'valor'].includes(m.split('.')[0])) anotar(`«{${m}}» no vale en un tipo de recurso; valen {id}, {nombre}, {region}, {cuenta}, {clave} y {valor}`)
    }
  }
  for (const l of listas) {
    const anotar = archivo(l, 'la lista', l.lista)
    if (!l.orden) anotar('la lista no dice con qué orden se pide')
  }
  for (const s of simulacros) {
    const anotar = archivo(s, 'el simulacro', s.simulacro)
    if (!s.titulo?.trim()) anotar('el simulacro no tiene título', 1)
    if (!s.enunciado?.trim()) anotar('el simulacro no tiene enunciado', 1)
    const r = todas.find(r => r.receta === s.receta)
    if (!r) { anotar(`no hay ninguna receta «${s.receta ?? ''}» con la que corregirlo`, 1); continue }
    if (s.variante && !Object.hasOwn(r.variantes ?? {}, s.variante)) anotar(`la receta «${s.receta}» no tiene ninguna variante «${s.variante}»`, 1)
    for (const k of Object.keys(s.valores ?? {})) if (!Object.hasOwn(r.valores ?? {}, k)) anotar(`la receta «${s.receta}» no tiene ningún valor «${k}»`, 1)
  }
  for (const t of tarifas) {
    const anotar = archivo(t, 'la tarifa', t.tarifa)
    if (!t.fecha) anotar('la tarifa no dice de qué fecha son los precios', 0, true)
    for (const k of Object.keys(t.conceptos ?? {}).sort()) {
      const c = t.conceptos![k], tramos = c.tramos ?? []
      const mal = (razon: string) => anotar(`concepto «${k}»: ${razon}`)
      if (c.precio == null && !tramos.length) mal('no tiene precio ni tramos')
      if (c.precio != null && tramos.length) mal('tiene precio y tramos; es uno u otro')
      tramos.forEach(({ gb = 0 }, i) => {
        if (gb < 0 || !gb && i < tramos.length - 1) mal(`el tramo ${i + 1} no dice cuántos GB abarca (solo el último puede no tener límite)`)
      })
      if (c.pide && !t.actualiza) mal('dice «pide» y la tarifa no tiene «actualiza»')
      else if (c.pide && !c.pide.servicio && t.actualiza?.orden?.includes('{servicio}')) mal('«pide» no dice el servicio')
    }
    if (t.actualiza) {
      if (!t.actualiza.orden) anotar('«actualiza» no tiene orden')
      for (const k of ['productos', 'tramos', 'desde', 'hasta', 'precio']) {
        const x = t.actualiza[k]
        if (!x) anotar(`«actualiza» no dice «${k}»`)
        else if (!expresionValida(x)) anotar(`«actualiza.${k}»: «${x}» no es una expresión válida`)
      }
    }
  }
}

function contar(n: number, uno: string, varios = uno + 's') {
  return `${n} ${n === 1 ? uno : varios}`
}

export function comprobarCatalogo(nombre: string | undefined, temporal: string) {
  let patrones: string[]
  try {
    prepararHogar()
    patrones = Object.keys(hogar(temporal).perfil.patrones ?? {})
  } catch (e) { return fallo('HOGAR_ROTO', (e as Error).message, '', 1) }
  const avisos: Aviso[] = []
  if (nombre !== undefined) {
    const r = todas.find(r => r.receta === nombre) ?? piezas.find(p => p.pieza === nombre)
    if (!r) return fallo('NO_EXISTE', `no hay ninguna receta ni pieza «${nombre}»`, `receta: ${nombre}`, 1)
    console.log(`nubeiro · receta comprobar · ${nombre}`)
    avisos.push(...validar(r, patrones))
  } else {
    console.log('nubeiro · receta comprobar')
    const cifras = [contar(todas.length, 'receta'), contar(piezas.length, 'pieza'), contar(recursos.length, 'tipo de recurso', 'tipos de recurso'), contar(listas.length, 'lista'), contar(tarifas.length, 'tarifa'), contar(simulacros.length, 'simulacro')]
    console.log(`[ok]   ${nombreProveedor}   ${cifras.join(' · ')}`)
    for (const { ruta, razon } of erroresCatalogo) {
      const inicio = /^línea (\d+): /.exec(razon)
      avisos.push({ ruta, linea: Number(inicio?.[1] ?? 0), razon: razon.slice(inicio?.[0].length ?? 0) })
    }
    const ruta = `${nombreProveedor}/proveedor.yaml`
    for (const s of serviciosNube) for (const tipo of s.recursos ?? []) {
      if (!recursos.some(r => r.recurso === tipo)) avisos.push({ ruta, linea: 0, razon: `el servicio «${s.servicio}» lleva «${tipo}», que no es un tipo de recurso` })
    }
    for (const r of recursos) if (!serviciosNube.some(s => s.recursos?.includes(r.recurso))) avisos.push({ ruta, linea: 0, leve: true, razon: `ningún servicio lleva el tipo de recurso «${r.recurso}» (servicios · recursos)` })
    for (const r of [...todas, ...piezas]) avisos.push(...validar(r, patrones))
    revisarSueltos(avisos)
  }
  const filas = avisos.map(a => ({ ...a, ruta: a.ruta.startsWith(homedir() + '/') ? '~' + a.ruta.slice(homedir().length) : a.ruta }))
  const donde = (a: Aviso) => a.ruta + (a.linea ? `:${a.linea}` : '')
  const leves = filas.filter(a => a.leve)
  const ancho = Math.max(0, ...leves.map(a => Bun.stringWidth(donde(a))))
  for (const a of filas) {
    if (a.leve) console.log(`[--]   ${donde(a)}${' '.repeat(ancho - Bun.stringWidth(donde(a)) + 3)}${a.razon}`)
    else console.log(`[ERR] :: ARCHIVO_MAL :: archivo: ${a.ruta}${a.linea ? ` · línea: ${a.linea}` : ''} · reason: ${a.razon}`)
  }
  const errores = filas.length - leves.length
  console.log(`${errores ? contar(errores, 'error', 'errores') : 'sin errores'} · ${leves.length ? contar(leves.length, 'aviso') : 'sin avisos'}`)
  if (errores) process.exitCode = 1
}
