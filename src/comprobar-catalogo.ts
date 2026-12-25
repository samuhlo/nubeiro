import { homedir } from 'node:os'
import { buscarPieza, buscarRecurso, cambiosRotos, clasesCatalogo, emuladorCatalogo, erroresCatalogo, fuentes, listas, nombreProveedor, piezas, programa, recursos, serviciosNube, simulacros, tarifas, todas } from './catalogo'
import { hogar } from './opciones'
import { prepararHogar } from './configuracion'
import { fallo, contar } from './plano'
import { validar, marcas, expresionValida, type Aviso } from './validar'
import { leerMarca } from './marcas'

function revisarServicios(avisos: Aviso[]) {
  if (!serviciosNube.length) return
  const ruta = `${nombreProveedor}/proveedor.yaml`
  const anotar = (razon: string, leve = false) => avisos.push({ ruta, linea: 0, razon, leve })
  const vistos = new Set<string>(), dueños = new Map<string, string>()
  for (const s of serviciosNube) {
    const id = s.servicio
    if (!id) { anotar('un servicio no tiene nombre (servicio: …)'); continue }
    if (vistos.has(id)) anotar(`el servicio «${id}» está dos veces`)
    vistos.add(id)
    for (const k of ['titulo', 'grupo', 'que_es'] as const) if (!s[k]) anotar(`el servicio «${id}» no tiene «${k}»`)
    for (const tipo of s.recursos ?? []) {
      if (!recursos.some(r => r.recurso === tipo)) anotar(`el servicio «${id}» lleva «${tipo}», que no es un tipo de recurso`)
      if (dueños.has(tipo)) anotar(`el tipo de recurso «${tipo}» está en dos servicios: «${dueños.get(tipo)}» y «${id}»`)
      dueños.set(tipo, id)
    }
  }
  for (const { recurso } of recursos) if (!dueños.has(recurso)) anotar(`ningún servicio lleva el tipo de recurso «${recurso}» (servicios · recursos)`, true)
}

function revisarDibujo(avisos: Aviso[]) {
  for (const si of cambiosRotos) avisos.push({ ruta: `${nombreProveedor}/proveedor.yaml`, linea: 0, razon: `«dibujo.cambia»: «${si}» no es una expresión regular` })
  for (const r of recursos) for (const p of r.conviene?.flatMap(c => c.pieza ?? []) ?? []) {
    if (!buscarPieza(p)) avisos.push({ ruta: fuentes.get(r)?.ruta ?? `${nombreProveedor}/recursos/${r.recurso}.yaml`, linea: 0, razon: `al tipo de recurso «${r.recurso}» le conviene «${p}», que no es una pieza` })
  }
  for (const r of recursos) for (const t of r.dibujo?.dentro_de ?? []) {
    if (!buscarRecurso(t)) avisos.push({ ruta: fuentes.get(r)?.ruta ?? `${nombreProveedor}/recursos/${r.recurso}.yaml`, linea: 0, razon: `el tipo de recurso «${r.recurso}» va dentro de «${t}», que no es un tipo de recurso` })
  }
}

export function revisarEmulador(avisos: Aviso[]) {
  if (!emuladorCatalogo) return
  const { dato: e, ruta } = emuladorCatalogo
  const mal = (razon: string) => avisos.push({ ruta, linea: 1, razon })
  function exigir(campos: string) {
    for (const clave of campos.split(' ')) {
      const valor = clave.split('.').reduce((obj, k) => obj?.[k], e)
      if (!String(valor ?? '').trim()) mal(`falta «${clave}»`)
    }
  }
  exigir('emulador titulo contexto clase region carpeta ficheros imagen.nombre imagen.dockerfile imagen.hay imagen.construye contenedor.nombre contenedor.corre contenedor.arranca contenedor.para salud.orden salud.dice perfil.credenciales')
  const imagen = e.imagen ?? {}, contenedor = e.contenedor ?? {}, perfil = e.perfil ?? {}, remoto = e.remoto ?? {}
  const clase = e.clase ?? '', equipo = e.equipo ?? '', puerto = e.puerto ?? 0
  if (puerto <= 0 || puerto > 65535) mal(`«puerto: ${puerto}» no es un puerto`)
  if (!Object.keys(imagen.paquete ?? {}).length) mal('«imagen.paquete» no dice de dónde se baja para ninguna arquitectura')
  if (!perfil.escribe?.length || !perfil.claves?.length) mal('«perfil» necesita «claves» y «escribe»')
  const patron = imagen.version?.patron
  if (patron) {
    try { new RegExp(patron) } catch (error) {
      const razon = (error as Error).message
      const detalle = patron.lastIndexOf('[') > patron.lastIndexOf(']') ? 'missing closing ]' : razon
      mal('«imagen.version.patron» no es una expresión regular: error parsing regexp: ' + detalle + ': `' + patron + '`')
    }
  }
  if (!['sí', 'si', 'true', 'yes'].includes(String(clasesCatalogo[clase]?.emulador).toLowerCase())) mal(`«clase: ${clase}» no es una clase de emulador de ${nombreProveedor} (contextos.clases, con «emulador: sí»)`)
  if (!/^[A-Za-z0-9_][A-Za-z0-9_.@-]*$/.test(equipo)) mal(`«equipo: ${equipo}» no es un nombre de equipo: el de ~/.ssh/config, o usuario@equipo`)
  exigir('remoto.lanza remoto.como_es remoto.lee remoto.tunel.abre remoto.tunel.esta remoto.tunel.cierra')
  if (!remoto.trae?.length) mal('«remoto.trae» no dice qué ficheros se traen')
  const tunel = remoto.tunel ?? {}
  const ordenes = [imagen.hay, imagen.construye, imagen.version?.orden, contenedor.corre, contenedor.arranca,
    contenedor.para, contenedor.queda, contenedor.registro, e.salud?.orden, ...perfil.escribe ?? [], ...contenedor.prepara ?? [],
    ...(e.siembra ?? []).map((s: { orden: string }) => s.orden), remoto.lanza, remoto.lee, tunel.abre, tunel.esta, tunel.cierra]
  const permitidos = new Set([programa, ...e.programas ?? []])
  for (const orden of ordenes) {
    const primero = String(orden ?? '').trim().split(/\s+/)[0]
    if (primero && !permitidos.has(primero)) mal(`la orden «${primero} …» usa un programa que no está en «programas»`)
  }
}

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
    if (serviciosNube.length && !r.que_es?.trim()) anotar('no tiene «que_es»: qué es este tipo de recurso, para su ficha', 1, true)
    for (const d of r.detalle ?? []) if (d.recurso && !buscar(d.recurso)) anotar(`detalle «${d.titulo}»: «${d.recurso}» no es un tipo de recurso`)
    const desde = r.lista?.desde
    if (desde) {
      const padre = buscar(desde)
      if (!padre) anotar(`«lista.desde: ${desde}» no es un tipo de recurso`)
      else if (!padre.detalle?.some(d => d.recurso === r.recurso)) anotar(`«lista.desde: ${desde}»: «${desde}» no tiene un detalle con «recurso: ${r.recurso}», que dice cómo listarlos dentro`)
    }
    for (const c of r.ver?.campos ?? []) if (c.recurso && !buscar(c.recurso)) anotar(`campo «${c.titulo}»: «${c.recurso}» no es un tipo de recurso`)
    for (const texto of [r.consola, r.lista?.orden, r.ver?.orden, r.etiquetar, r.desetiquetar, r.borrar, r.detalle?.map(d => d.filtro)].flat()) {
      for (const m of marcas(texto, anotar)) if (leerMarca(m).clase || !['id', 'nombre', 'region', 'cuenta', 'clave', 'valor'].includes(leerMarca(m).nombre)) anotar(`«{${m}}» no vale en un tipo de recurso; valen {id}, {nombre}, {region}, {cuenta}, {clave} y {valor}`)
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
    revisarServicios(avisos)
    revisarDibujo(avisos)
    revisarEmulador(avisos)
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
