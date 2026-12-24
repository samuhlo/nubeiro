// =============================================================================
// [FLOW] GUION
// Una receta con sus valores como bash que corre solo, con bash y el programa de
// la nube: valores arriba como variables, cada paso mira si ya existe y
// reutiliza, espera, «cuando» es un if y «repite» un for. Cómo sacar un dato de
// una respuesta lo dice proveedor.yaml («guion»).
// =============================================================================

import { completa, fichero, nombreDe, rutaDe } from './adjuntos'
import { buscarPieza, etiquetasNube, guionNube, nubePropia, ordenMiIP, programa, consultaIdentidad, type Paso } from './catalogo'
import { leerDuracion } from './orden'
import { laxa, leerMarca, leerMarcas, trocearLaxo, type Marca } from './marcas'
import { soloLee, tituloDe } from './plan'
import { condicion, datoDePerfil, Formulario, type Valor } from './valores'
import { leerSiNo } from './decodificar'

type Comillas = '' | "'" | '"'
type Consultas = Record<string, string>
type Espera = Extract<NonNullable<Paso['espera']>, object>

const una = (s = '') => s.trim().split(/\s+/).join(' ')
const sq = (s: string) => `'${s.replaceAll("'", "'\\''")}'`
const claves = (o?: object | null) => Object.keys(o ?? {})
const reservadas = ['PERFIL', 'REGION', 'CUENTA', 'CUENTA_FIN', 'MI_IP', 'ELEMENTO', 'ESTADO', 'DIR_FICHEROS']

// El nombre de bash de un valor o de algo guardado: «vpc_id» → VPC_ID. Los que
// chocarían con los del guion llevan V_ delante.
function variable(nombre: string) {
  const v = nombre.replace(/[^A-Za-z0-9]+/g, '_').toUpperCase()
  return reservadas.includes(v) ? 'V_' + v : v
}

// La condición de bash de un «cuando»: [ "$NAT" = 'sí' ], unidas con &&.
function prueba(cuando: string[]) {
  return cuando.map(c => {
    const { valor, negada } = condicion(c)
    return `[ "$${variable(valor)}" ${negada ? '!=' : '='} 'sí' ]`
  }).join(' && ')
}

const lista = (c?: string | string[] | null) => Array.isArray(c) ? c : c ? [c] : []

// La misma regla que el formulario, también si se editan los valores a mano: un
// sí/no que no se pregunta cuenta como no.
function escondidos(valores: Valor[]) {
  return valores.filter(v => v.def.tipo === 'si_no' && v.def.cuando?.trim()).map(v => `${prueba([v.def.cuando!])} || ${variable(v.nombre)}='no'`)
}

// Un valor que sale de la cuenta o de la región se calcula al correr el guion.
function usaContexto(v: Valor) {
  if (v.origen === 'tú' || Array.isArray(v.plantilla)) return false
  try { return leerMarcas(v.plantilla).some(m => !m.clase && ['cuenta', 'region'].includes(m.nombre)) }
  catch { return false }
}

function escapar(s: string) { return s.replace(/[\\"$`]/g, '\\$&') }

// Un texto fijo, según dónde cae.
function literal(s: string, c: Comillas) { return c === "'" ? s.replaceAll("'", "'\\''") : c === '"' ? escapar(s) : sq(s) }

// Una expresión de bash, según dónde cae.
function expandir(x: string, c: Comillas) { return c === "'" ? `'"${x}"'` : c === '"' ? x : `"${x}"` }

function ref(nombre: string, c: Comillas, esLista = false) {
  if (esLista && !c) return `"\${${nombre}[@]}"`
  return expandir(`\${${nombre}${esLista ? '_COMAS' : ''}}`, c)
}

function partirEn(texto: string, n: number) {
  const lineas: string[] = []
  for (const p of una(texto).split(' ').filter(Boolean)) {
    const actual = lineas.at(-1)
    if (actual !== undefined && [...actual].length + 1 + [...p].length <= n) lineas[lineas.length - 1] += ' ' + p
    else lineas.push(p)
  }
  return lineas
}

// Guarda la salida de una orden en variables: lo que va antes y después de ella.
function leerEn(nombres: string[]) {
  return nombres.length === 1 ? [`${variable(nombres[0])}="$(`, ')"'] : [`read -r ${nombres.map(variable).join(' ')} < <(`, ')']
}

class Escritor {
  usaCuenta = false
  usaIP = false
  guardados: string[] = []
  borrar: string[] = []
  private lineas: string[] = []
  private sangria = ''
  private previos: string[] = []             // lo que va antes de la orden actual: sus ficheros
  private opciones: string[] = []            // y las líneas que llenan OPCIONES
  private region = '"${REGION}"'
  private leyendo: string[] = []
  private actual?: Formulario                // el de la pieza mientras se escriben sus pasos
  private ruta: string                       // de quién son los ficheros: la receta o la pieza
  private etiquetasPaso: Consultas = {}
  private campos: Map<string, string[]>

  constructor(private f: Formulario) {
    this.ruta = rutaDe(f.receta)
    this.campos = this.camposRepetidos()
  }

  cuerpo() {
    this.f.receta.pasos.forEach((p, i) => this.paso(i + 1, p))
    return this.lineas.map(l => l + '\n').join('')
  }

  // Lo que va antes del primer paso usa la región del guion.
  arriba() { this.region = '"${REGION}"' }

  private linea(...textos: string[]) { this.lineas.push(...textos.map(t => this.sangria + t)) }

  private dentro(hacer: () => void) {
    const antes = this.sangria
    this.sangria += '  '
    hacer()
    this.sangria = antes
  }

  // Escribe algo dentro de su «cuando», si lo tiene.
  private siCumple(cuando: Paso['cuando'], hacer: () => void) {
    const condiciones = lista(cuando)
    if (!condiciones.length) return hacer()
    this.linea(`if ${prueba(condiciones)}; then`)
    this.dentro(hacer)
    this.linea('fi')
  }

  // ---------------------------------------------------------------------------
  // PASOS
  // ---------------------------------------------------------------------------

  private paso(n: number, p: Paso) {
    const titulo = tituloDe(p)
    this.linea(`# --- ${n} · ${titulo} ---`, ...partirEn((p.explica ?? '').toLowerCase(), 74).map(l => '# ' + l))
    if (p.calcula) {
      this.linea('# este paso calcula con una tarifa; no hay orden que lo haga. Hazlo con:', `#   nubeiro receta ${nombreDe(this.f.receta)}`, '')
      return
    }
    this.siCumple(p.cuando, () => {
      if (p.manual) {
        // El guion lo dice y espera a que la persona lo haga.
        this.linea(`echo ${this.valor('a mano: ' + una(p.manual))}`)
        if (una(p.sugiere)) this.linea(`echo ${this.valor('  ' + una(p.sugiere))}`)
        this.linea("read -r -p 'enter cuando esté hecho: ' _")
        return
      }
      this.etiquetasPaso = p.etiquetas ?? {}
      this.region = p.region ? this.convertir(p.region) : '"${REGION}"'
      this.repetir(p, () => p.usa ? this.usa(titulo, p) : this.tramo(titulo, p))
    })
    this.linea('')
  }

  private esLista(nombre: string) { return Array.isArray(this.f.valor(nombre)?.dato) }

  private repetir(p: Paso, hacer: () => void) {
    if (!p.repite) return hacer()
    const nombre = variable(p.repite), campos = this.campos.get(p.repite) ?? []
    let fin = 'done'
    if (this.esLista(p.repite)) this.linea(`for ELEMENTO in "\${${nombre}[@]}"; do`)
    // Lo guardado llega como texto con los ids separados por tabuladores: se
    // parte por palabras.
    else if (!campos.length) this.linea(`for ELEMENTO in \${${nombre}}; do`, '  nulo "$ELEMENTO" && continue')
    else {
      const variables = campos.map(c => variable('el_' + c))
      this.linea(`while IFS=$'\\t' read -r ${variables.join(' ')}; do`, `  nulo "$${variables[0]}" && continue`)
      fin = `done <<< "\${${nombre}}"`
    }
    this.dentro(hacer)
    this.linea(fin)
  }

  // Los pasos de una pieza con lo que le da el paso.
  private usa(titulo: string, p: Paso) {
    const pieza = buscarPieza(p.usa!)
    if (!pieza) throw new Error(`paso «${p.id ?? ''}»: no hay ninguna pieza «${p.usa}»`)
    const form = new Formulario(completa(pieza), this.f.perfil)
    for (const v of form.valores) {
      const dado = Object.hasOwn(p.con ?? {}, v.nombre) ? p.con![v.nombre] : undefined
      if (dado !== undefined) this.linea(`${variable(v.nombre)}=${this.valor(typeof dado === 'string' ? dado : '')}`)
      else if (usaContexto(v)) this.linea(`${variable(v.nombre)}=${this.valor(v.plantilla as string)}`)
      else if (!Array.isArray(v.dato) && v.dato) this.linea(`${variable(v.nombre)}=${sq(v.texto)}`)
    }
    this.linea(...escondidos(form.valores))
    this.ruta = rutaDe(pieza)
    this.actual = form
    for (const sp of form.receta.pasos) {
      const { region } = this
      if (sp.region) this.region = this.convertir(sp.region)
      // Se decide al correr el guion, con los valores de la pieza recién puestos.
      this.siCumple(sp.cuando, () => this.tramo(sp.titulo || titulo, sp))
      this.region = region
    }
    this.ruta = rutaDe(this.f.receta)
    this.actual = undefined
    // «guarda» en un paso con «usa» renombra lo que guardó la pieza.
    for (const [k, de] of Object.entries(p.guarda ?? {})) {
      this.apuntar([k])
      this.linea(`${variable(k)}="\${${variable(de)}}"`)
    }
  }

  private apuntar(nombres: string[]) { for (const k of nombres) if (!this.guardados.includes(k)) this.guardados.push(k) }

  // Existe, orden, espera y lo que se guarda de un paso.
  private tramo(titulo: string, p: Paso) {
    const siExiste = p.guarda_si_existe ?? {}, espera = typeof p.espera === 'object' && p.espera ? p.espera : undefined
    this.apuntar([...claves(siExiste), ...claves(p.guarda), ...claves(espera?.guarda)])
    if (!p.existe || soloLee(p)) this.crear(titulo, p)
    else if (claves(siExiste).length) {
      const nombres = claves(siExiste), consulta = this.orden(p.existe, siExiste), primera = variable(nombres[0])
      this.ponerFicheros()
      const [antes, despues] = leerEn(nombres)
      this.linea(`${antes}${consulta} 2>/dev/null${despues} || ` + (nombres.length === 1 ? `${primera}=''` : 'true'))
      this.linea(`if ${nombres.map(k => `nulo "$${variable(k)}"`).join(' || ')}; then`)
      this.dentro(() => this.crear(titulo, p))
      this.linea('else', `  ok ${sq(titulo)} "$${primera} · ya existía, se reutiliza"`, 'fi')
    } else {
      this.linea(`if ${this.orden(p.existe)} >/dev/null 2>&1; then`, `  ok ${sq(titulo)} 'ya existía, se reutiliza'`, 'else')
      this.dentro(() => this.crear(titulo, p))
      this.linea('fi')
    }
    if (typeof p.espera === 'string') this.linea(`${this.orden(p.espera)} >/dev/null`)
    else if (espera) this.esperar(titulo, espera)
    const deshace = Array.isArray(p.deshace) ? p.deshace : p.deshace != null ? [p.deshace] : []
    if (deshace.length === 1 && deshace[0] === 'no') return
    for (const d of deshace) {
      this.borrar.push(typeof d === 'string' ? this.orden(d) : `${this.orden(d.orden ?? '')}   # se repite hasta que «${d.extrae ?? ''}» sea «${d.hasta ?? ''}»`)
    }
  }

  private crear(titulo: string, p: Paso) {
    if (!p.orden) return
    const guarda = p.guarda ?? {}, nombres = claves(guarda), g = p.guarda_en_fichero
    if (g) {
      const ruta = this.convertir(g.ruta ?? '', '"').replace('~/', () => '${HOME}/')
      const orden = this.orden(p.orden, { secreto: g.extrae ?? '' }) + this.conOpciones(p)
      this.ponerPrevio()
      this.linea(`RUTA="${ruta}"`, 'if [ -e "$RUTA" ]; then echo "ya existe $RUTA; no se pisa" >&2; exit 1; fi', 'mkdir -p "$(dirname "$RUTA")"',
        `( umask 077; ${orden} > "$RUTA" )`, `ok ${sq(titulo)} "$RUTA"`)
      if (nombres.length) this.linea(`# lo que guarda este paso (${nombres.join(', ')}) no se saca en el guion: la respuesta solo va al fichero`)
      return
    }
    let orden = this.orden(p.orden, this.conCampos(guarda)) + this.conOpciones(p)
    if (p.entrada) orden = `${this.orden(p.entrada)} | ${orden}`
    this.ponerPrevio()
    if (nombres.length) {
      const [antes, despues] = leerEn(nombres)
      this.linea(antes + orden + despues, `ok ${sq(titulo)} "$${variable(nombres[0])}"`)
    } else this.linea(`${orden} >/dev/null`, `ok ${sq(titulo)} 'hecho'`)
  }

  // Un bucle que pregunta hasta que la respuesta es la que se busca.
  private esperar(titulo: string, e: Espera) {
    const segundos = (texto: string | undefined, defecto: number) => Math.trunc(leerDuracion(texto) / 1000) || defecto
    const cada = segundos(e.cada, 15), maximo = segundos(e.maximo, 600)
    const consulta = this.orden(e.orden ?? '', { estado: e.extrae ?? '' }), hasta = `"${this.convertir(enTexto(e.hasta), '"')}"`
    this.linea("ESTADO=''", `for _ in $(seq 1 ${Math.trunc(maximo / cada) + 1}); do`, `  ESTADO="$(${consulta})"`, `  [ "$ESTADO" = ${hasta} ] && break`)
    if (e.falla_si) this.linea(`  if [ "$ESTADO" = "${this.convertir(enTexto(e.falla_si), '"')}" ]; then echo "${titulo}: la espera terminó en «$ESTADO»" >&2; exit 1; fi`)
    this.linea(`  sleep ${cada}`, 'done', `[ "$ESTADO" = ${hasta} ] || { echo "${titulo}: se acabó el tiempo y sigue en «$ESTADO»" >&2; exit 1; }`)
    if (claves(e.guarda).length) {
      const [antes, despues] = leerEn(claves(e.guarda))
      this.linea(antes + this.orden(e.orden ?? '', e.guarda!) + despues)
    }
  }

  private ponerFicheros() { this.lineas.push(...this.previos.splice(0)) }
  private ponerPrevio() { this.ponerFicheros(); this.linea(...this.opciones.splice(0)) }

  // Las opciones de un paso según sus sí/no, en un array que va al final.
  private conOpciones(p: Paso) {
    if (!claves(p.opciones).length) return ''
    this.opciones = ['OPCIONES=()', ...Object.entries(p.opciones!).map(([c, texto]) =>
      `if ${prueba(c.split(',').map(x => x.trim()).filter(Boolean))}; then OPCIONES+=(${this.convertir(una(texto))}); fi`)]
    return ' "${OPCIONES[@]}"'
  }

  // ---------------------------------------------------------------------------
  // ÓRDENES
  // ---------------------------------------------------------------------------

  // Una orden del guion: sustituciones como variables de bash, lo que añade el
  // proveedor y, si se saca algo, la consulta.
  orden(plantilla: string, guarda: Consultas = {}) {
    const linea = this.convertir(una(plantilla)), consultas = Object.values(guarda)
    if (una(plantilla).split(' ')[0] !== programa || !programa) return linea
    const { perfil, region, siempre } = nubePropia.anade, { extrae = [], quita = [] } = guionNube
    const extra = [...perfil.map(x => x.replaceAll('{perfil}', () => '"${PERFIL}"')), ...region.map(x => x.replaceAll('{region}', () => this.region))]
    if (!consultas.length) return [linea, ...extra, ...siempre].join(' ')
    const consulta = this.consulta(consultas.length > 1 ? `[${consultas.join(',')}]` : consultas[0])
    return [linea, ...extra, ...sinSecuencia(siempre, quita), ...extrae.map(x => x.replaceAll('{consulta}', () => consulta))].join(' ')
  }

  // La orden que contesta la cuenta.
  identidad() {
    return this.orden(nubePropia.identidad, { cuenta: consultaIdentidad.cuenta })
  }

  valor(texto: string) { return `"${this.convertir(texto, '"')}"` }

  // Cambia las «{…}» por variables de bash según las comillas en las que caen.
  private convertir(texto: string, comillas: Comillas = '') {
    let salida = ''
    for (let i = 0; i < texto.length; i++) {
      const c = texto[i]
      if (c === '{') {
        const marca = this.leerMarca(texto.slice(i, texto.indexOf('}', i) + 1))
        if (marca) {
          salida += this.marca(marca, comillas)
          i += marca.texto.length + 1
          continue
        }
      }
      if ((c === "'" || c === '"') && (!comillas || comillas === c)) comillas = comillas ? '' : c
      salida += c
    }
    return salida
  }

  private leerMarca(texto: string) {
    try { return leerMarcas(texto)[0] as Marca | undefined }
    catch { return }
  }

  private marca(m: Marca, c: Comillas): string {
    switch (m.clase) {
      case 'patron': return literal(this.f.resolver(`{${m.texto}}`), c)
      case 'etiquetas': return this.etiquetas(m.nombre, m.papel)
      case 'fichero64':
        this.fichero(m.nombre)
        return expandir(`$(base64 -w0 "\${DIR_FICHEROS}/${m.nombre}")`, c)
      case 'fichero':
        this.fichero(m.nombre)
        return c === "'" ? `'"\${DIR_FICHEROS}"/${m.nombre}"'` : c ? `\${DIR_FICHEROS}/${m.nombre}` : `"\${DIR_FICHEROS}/${m.nombre}"`
    }
    switch (m.nombre) {
      case 'perfil': return literal(datoDePerfil(this.f.perfil, m.campo) ?? '', c)
      case 'cuenta': this.usaCuenta = true; return ref(m.campo === 'fin' ? 'CUENTA_FIN' : 'CUENTA', c)
      case 'mi_ip': this.usaIP = true; return ref('MI_IP', c)
      case 'region': return this.region.replace(/^"+|"+$/g, '')
      case 'elemento': return ref(m.campo ? variable('el_' + m.campo) : 'ELEMENTO', c)
    }
    return ref(variable(m.nombre), c, this.esLista(m.nombre))
  }

  // Name desde su variable, y las del perfil, la receta y el paso ya resueltas.
  private etiquetas(tipo: string, valorNombre: string) {
    const { opcion, forma, una: una_ } = etiquetasNube, nombre = valorNombre || tipo + '_nombre', puestas = new Map<string, string>()
    if ((this.actual ?? this.f).valor(nombre) || this.guardados.includes(nombre)) puestas.set('Name', `\${${variable(nombre)}}`)
    for (const [k, v] of Object.entries(this.f.perfil.etiquetas)) puestas.set(k, literal(this.f.resolver(v), '"'))
    for (const [k, v] of Object.entries({ ...this.f.receta.etiquetas })) puestas.set(k, this.convertir(v, '"'))
    for (const [k, v] of Object.entries(this.etiquetasPaso)) puestas.set(k, this.convertir(v, '"'))
    const escribir = (k: string, v: string) => una_.replace(/\{clave\}|\{valor\}/g, x => x === '{clave}' ? k : v)
    // MOTIVO -> Una etiqueta sin valor no se pone: aws no lee «Value=». Las que son
    // un valor del guion solo van si tiene algo («${VAR:+…}»), detrás de las que van
    // siempre para que la coma de delante sea suya.
    const fijas: string[] = [], siHay: string[] = []
    for (const [k, v] of puestas) {
      const sola = k !== 'Name' && /^\$\{([A-Z_][A-Z0-9_]*)\}$/.exec(v)?.[1]
      if (sola) siHay.push(`\${${sola}:+,${escribir(k, '\0').replaceAll('}', '\\}').replace('\0', () => v)}}`)
      else fijas.push(escribir(k, v))
    }
    // Sin ninguna que vaya siempre no hay a quién ponerle la coma: la primera va
    // tal cual.
    if (!fijas.length && siHay.length) {
      fijas.push(escribir(...[...puestas][0]))
      siHay.shift()
    }
    return `${opcion} "${forma.replace(/\{tipo\}|\{lista\}/g, x => x === '{tipo}' ? tipo : fijas.join(',') + siHay.join(''))}"`
  }

  // Un fichero que se escribe antes de la orden: un heredoc en el que solo se
  // expanden las sustituciones de nubeiro.
  private fichero(nombre: string) {
    if (this.leyendo.includes(nombre)) throw new Error(`el fichero «${nombre}» se usa a sí mismo`)
    const datos = fichero(this.ruta, nombre)
    if (datos === undefined) throw new Error(`no hay ningún fichero «${nombre}» junto a la receta`)
    this.leyendo.push(nombre)
    // GUARD -> Lo del fichero que parece bash ($, `, \) se escapa para que llegue
    // igual a la máquina.
    const cuerpo = datos.replace(/[\\$`]/g, '\\$&').replace(/(\\\$)?\{([A-Za-z_][A-Za-z0-9_]*(?:[.:][A-Za-z0-9_.:-]+)?)\}/g,
      (entera, bash, dentro) => bash ? entera : this.marca(leerMarca(dentro), '"'))
    this.leyendo.pop()
    const marca = 'NUBEIRO_' + variable(nombre.replace(/\.sh$/, ''))
    this.previos.push(`${this.sangria}mkdir -p "$DIR_FICHEROS"`, `${this.sangria}cat > "\${DIR_FICHEROS}/${nombre}" <<${marca}`, cuerpo.replace(/\n$/, ''), marca)
  }

  // Una expresión de JMESPath entre comillas simples; sus «{…}» van como
  // variables de bash, fuera de ellas.
  private consulta(x: string) {
    if (!x.match(laxa)) return sq(x)
    return trocearLaxo(x).map(t => {
      if (typeof t !== 'string') return this.marca(t, '')
      // Las comillas de los bordes van sueltas (\') para no dejar '' vacías junto a
      // la variable.
      const [, izquierda, medio, derecha] = /^('*)([\s\S]*?)('*)$/.exec(t)!
      return "\\'".repeat(izquierda.length) + (medio && sq(medio)) + "\\'".repeat(derecha.length)
    }).join('')
  }

  // Por cada cosa guardada sobre la que repite un paso, los campos de sus
  // elementos que se usan ({elemento.Key}), en el orden en que salen.
  private camposRepetidos() {
    const todos = new Map<string, string[]>()
    for (const p of this.f.receta.pasos) {
      if (!p.repite || this.esLista(p.repite)) continue
      const deshace = Array.isArray(p.deshace) ? p.deshace : [p.deshace]
      const textos = [p.orden, p.existe, ...deshace.map(d => typeof d === 'object' ? d?.orden : d), ...Object.values(p.opciones ?? {}),
        ...Object.values(p.con ?? {}).flat(), typeof p.espera === 'object' ? p.espera?.orden : p.espera]
      const campos = todos.get(p.repite) ?? []
      for (const t of textos) {
        let marcas: Marca[] = []
        try { marcas = leerMarcas(t ?? '') } catch { /* se dice al convertirlo */ }
        for (const m of marcas) if (!m.clase && m.nombre === 'elemento' && m.campo && !campos.includes(m.campo)) campos.push(m.campo)
      }
      if (campos.length) todos.set(p.repite, campos)
    }
    return todos
  }

  // Lo guardado sobre lo que luego se repite con campos sale con una fila por
  // elemento, que el bucle lee con read.
  private conCampos(guarda: Consultas) {
    return Object.fromEntries(Object.entries(guarda).map(([k, x]) => [k, this.campos.has(k) ? `${x} | [].[${this.campos.get(k)!.join(', ')}]` : x]))
  }
}

// MOTIVO -> Con su salida de texto, aws escribe los sí/no como «True» y «False»:
// buscando «true», la espera del guion no acababa nunca.
function enTexto(valor = '') { return (valor === 'true' && guionNube.si) || (valor === 'false' && guionNube.no) || valor }

function sinSecuencia(todos: string[], secuencia: string[]) {
  const i = secuencia.length ? todos.findIndex((_, i) => secuencia.every((x, j) => todos[i + j] === x)) : -1
  return i < 0 ? todos : [...todos.slice(0, i), ...todos.slice(i + secuencia.length)]
}

export function escribirGuion(f: Formulario, { perfil, region, version, fecha }: Record<'perfil' | 'region' | 'version' | 'fecha', string>) {
  const { receta } = f, w = new Escritor(f), cuerpo = w.cuerpo(), calculados: string[] = []
  w.arriba()
  const valores = f.valores.flatMap(v => {
    const nombre = variable(v.nombre)
    if (Array.isArray(v.dato)) return [`${nombre}=(${v.dato.map(sq).join(' ')})`, `${nombre}_COMAS=${sq(v.dato.join(','))}`]
    if (!usaContexto(v)) return `${nombre}=${sq(v.dato)}`
    // La cuenta solo se sabe al correr: arriba queda vacío, para poder cambiarlo.
    calculados.push(`[ -n "$${nombre}" ] || ${nombre}=${w.valor(v.plantilla as string)}`)
    return `${nombre}=''  # vacío: ${v.plantilla}`
  })
  const sinPreguntar = escondidos(f.valores), programas = receta.programas?.length ? receta.programas : [programa]
  const carpetas = f.valores.filter(v => v.def.tipo === 'carpeta' && leerSiNo(String(v.def.crea ?? '')) && f.visible(v.nombre))
  return [
    '#!/usr/bin/env bash', `# ${receta.titulo}` + (receta.origen ? ` · ${receta.origen}` : ''),
    `# exportado por nubeiro ${version} el ${fecha}. Corre solo, con bash y ${programa}.`,
    '# Los valores están aquí arriba: cámbialos y vuelve a lanzarlo. Lo que ya', '# existe se reutiliza; nada se borra.', 'set -euo pipefail', '',
    '# --- valores ---', `PERFIL=${sq(perfil)}`, `REGION=${sq(region)}`, ...valores,
    ...sinPreguntar.length ? ['# un sí/no que no se pregunta cuenta como no', ...sinPreguntar] : [],
    '', '# --- preparación ---', ...programas.map(p => `command -v ${p} >/dev/null || { echo 'falta ${p}' >&2; exit 1; }`),
    `DIR_FICHEROS="$(dirname "$0")/${nombreDe(receta)}-ficheros"`, `nulo() { [ -z "$1" ] || [ "$1" = ${sq(guionNube.nulo || 'null')} ]; }`,
    "ok() { printf '[ok]   %s   %s\\n' \"$1\" \"$2\"; }",
    ...w.guardados.length ? [w.guardados.map(g => `${variable(g)}=''`).join(' ')] : [],
    ...w.usaCuenta ? [`CUENTA="$(${w.identidad()})"`, 'CUENTA_FIN="${CUENTA: -4}"'] : [],
    ...w.usaIP ? [`MI_IP="$(${ordenMiIP})/32"`] : [],
    ...calculados, ...carpetas.map(v => `mkdir -p "\${${variable(v.nombre)}}"`), '',
  ].join('\n') + '\n' + cuerpo + (w.borrar.length ? ['# para borrar lo creado, en orden inverso:', ...w.borrar.toReversed().map(b => '# ' + b)].join('\n') + '\n' : '')
}
