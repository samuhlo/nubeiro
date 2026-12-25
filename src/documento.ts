import { buscarPieza, ejecutable, type Paso, type Pieza, type Receta } from './catalogo'
import { amarillo, gris } from './color'
import { fallo } from './plano'
import { esquemaParaLeer } from './ver-esquema'

const una = (s: string) => s.trim().replace(/\s+/g, ' ')
const lista = <T>(dato?: T | T[]): T[] => dato === undefined ? [] : Array.isArray(dato) ? dato : [dato]

function condicion(r: Receta | Pieza, c: string, opcion = false) {
  const negada = c.trim().startsWith('no ')
  const clave = c.trim().replace(/^no +/, '')
  const titulo = `«${r.valores?.[clave]?.titulo || clave}»`
  return opcion ? (negada ? 'sin ' : 'con ') + titulo : `${titulo} está a ${negada ? 'no' : 'sí'}`
}

function ordenes(lineas: string[], r: Receta | Pieza, p: Paso) {
  if (p.existe && una(p.existe) !== una(p.orden ?? '')) {
    lineas.push('    $ ' + una(p.existe), '      ' + gris('(mira si ya existe; si existe, se reutiliza)'))
  }
  if (p.orden) {
    if (p.entrada) lineas.push('    $ ' + una(p.entrada) + ' |')
    lineas.push('    $ ' + una(p.orden))
    for (const [c, valor] of Object.entries(p.opciones ?? {})) {
      const partes = c.split(',').filter(s => s.trim()).map(s => condicion(r, s, true))
      lineas.push('      ' + gris(`+ ${una(valor)}   (${partes.join(' y ')})`))
    }
  }
  function orden(como: (o: string) => string, dato: NonNullable<Paso['espera']>) {
    if (typeof dato === 'string') lineas.push('    ' + como(una(dato)))
    else lineas.push('    ' + como(una(dato.orden)), '      ' + gris(`(se repite hasta que «${dato.extrae}» sea «${dato.hasta}»)`))
  }
  if (p.espera) orden(o => '$ ' + o, p.espera)
  for (const d of lista(p.deshace)) if (d !== 'no') orden(o => gris('para borrarlo: ' + o), d)
}

// «esquema» son sus líneas, ya con color.
export function documento(r: Receta | Pieza, esquema: string[] = esquemaParaLeer(r)) {
  const lineas: string[] = []
  function parrafo(texto: string, sangria = '    ') {
    let actual = ''
    for (const palabra of una(texto).toLowerCase().split(' ')) {
      if (actual && [...actual + ' ' + palabra].length > 72 - sangria.length) {
        lineas.push(sangria + actual)
        actual = ''
      }
      actual += (actual ? ' ' : '') + palabra
    }
    if (actual) lineas.push(sangria + actual)
  }
  if (r.describe) { parrafo(r.describe, ''); lineas.push('') }
  if (esquema.length) lineas.push(...esquema, '')
  r.pasos.forEach((p, i) => {
    lineas.push(amarillo(`${i + 1} · ${p.titulo || p.id}`))
    const notas: string[] = []
    const condiciones = lista(p.cuando).map(c => condicion(r, c))
    if (condiciones.length) notas.push('solo si ' + condiciones.join(' y '))
    if (p.repite) notas.push(`una vez por cada uno de «${r.valores?.[p.repite]?.titulo || p.repite}»`)
    if (p.region) notas.push('en ' + p.region)
    const pieza = p.usa ? buscarPieza(p.usa) : undefined
    if (p.usa) {
      const con = Object.entries(p.con ?? {}).map(([k, v]) => `${k} = ${v ?? ''}`)
      notas.push(`usa la pieza «${pieza?.titulo || p.usa}»` + (con.length ? ' con ' + con.join(', ') : ''))
    }
    if (notas.length) lineas.push('    ' + gris(notas.join(' · ')))
    if (p.explica) parrafo(p.explica)
    if (notas.length || p.explica) lineas.push('')
    for (const paso of pieza?.pasos ?? [p]) {
      if (p.usa && paso.explica) parrafo(paso.explica)
      ordenes(lineas, pieza ?? r, paso)
    }
    if (p.manual) {
      parrafo('a mano: ' + p.manual)
      if (p.sugiere?.trim()) lineas.push('      $ ' + una(p.sugiere))
    }
    if (p.calcula) lineas.push('    ' + gris(`calcula con la tarifa «${p.calcula.tarifa}»: una columna por cada uno de ${p.calcula.escenarios}`))
    lineas.push('')
  })
  if (r.comprobaciones?.length) lineas.push(amarillo('comprobaciones'))
  for (const c of r.comprobaciones ?? []) {
    const titulo = '    · ' + c.titulo
    if (c.manual) lineas.push(titulo + ': a mano')
    else if (c.total) lineas.push(`${titulo}: ${`${c.total.grupo} · ${c.total.escenario}`.trim()} = ${c.es}`)
    else {
      lineas.push(titulo)
      if (c.orden) lineas.push('      $ ' + una(c.orden))
    }
  }
  return lineas
}

export function leerReceta(nombre?: string) {
  if (nombre === undefined) return fallo('FALTA_RECETA', 'di qué receta: nubeiro receta leer <nombre>')
  const r = ejecutable(nombre)
  if (!r) return fallo('NO_EXISTE', `no hay ninguna receta «${nombre}»; mira «nubeiro recetas»`, `receta: ${nombre}`, 1)
  console.log([`nubeiro · receta · ${r.titulo}` + (r.origen ? ' · ' + r.origen : ''), '', ...documento(r)].join('\n'))
}
