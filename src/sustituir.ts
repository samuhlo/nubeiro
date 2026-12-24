// =============================================================================
// [CORE] SUSTITUIR
// Pone en una orden lo que dicen sus «{…}», justo antes de lanzarla o de
// enseñarla. Lo que se pone se cita como en bash según dónde caiga, para que la
// línea se lea igual que se lanza.
// =============================================================================

import { etiquetasNube, nombreProveedor } from './catalogo'
import { decimal, mostrar } from './orden'
import { leerMarcas, trocear, trocearLaxo, leerMarca, type Marca } from './marcas'
import { escribirJSON } from './plano'
import { datoDePerfil, sinDato, type Formulario } from './valores'

type Comillas = '' | "'" | '"'
interface Resuelto { datos: string[]; pendiente?: boolean }

export interface Entorno {
  form: Formulario
  guardados: Record<string, unknown>      // lo que han guardado los pasos anteriores
  cuenta: string
  region: string                          // la del paso
  elemento?: { dato: unknown }            // el de «repite»
  escenario?: string                      // el de una línea de «calcula»
  miIP?: () => Promise<string>
  leerFichero?: (nombre: string) => string | undefined
  escribirFichero?: (nombre: string, datos: string) => string
  // Enseña lo que todavía no se sabe como «<nombre>» en vez de fallar.
  pendiente?: boolean
  // Las de la receta que llama a una pieza y las del paso, ya sustituidas.
  etiquetasDeFuera?: Record<string, string>
}

export class Sustitucion {
  private ip = ''

  constructor(readonly e: Entorno) {}

  // Pone los valores en una orden.
  async orden(texto: string) {
    leerMarcas(texto)
    let salida = '', comillas: Comillas = ''
    for (let i = 0; i < texto.length; i++) {
      const c = texto[i]
      if (c === '{') {
        const fin = texto.indexOf('}', i)
        salida += await this.marca(leerMarca(texto.slice(i + 1, fin)), comillas)
        i = fin
        continue
      }
      if (c === '\\' && comillas !== "'" && i + 1 < texto.length) {
        salida += c + texto[++i]
        continue
      }
      if ((c === "'" || c === '"') && (!comillas || comillas === c)) comillas = comillas ? '' : c
      salida += c
    }
    return salida
  }

  // Sin citar nada: para lo que no va a una línea de bash (la región de un paso,
  // lo que se le da a una pieza).
  async texto(texto: string) {
    leerMarcas(texto)
    return this.cambiar(trocear(texto), async m => ['etiquetas', 'fichero'].includes(m.clase) ? this.marca(m, '') : (await this.resolver(m)).datos.join(','))
  }

  // Un fichero de junto a la receta con sus sustituciones hechas. Puede llevar
  // otro en base64; «abiertos» son los que ya se están leyendo.
  async contenido(nombre: string, abiertos: string[] = []): Promise<string> {
    if (abiertos.includes(nombre)) throw new Error(`el fichero «${nombre}» se usa a sí mismo`)
    if (!this.e.leerFichero) throw new Error(`no se puede usar el fichero «${nombre}» aquí`)
    const datos = this.e.leerFichero(nombre)
    if (datos === undefined) throw new Error(`no hay ningún fichero «${nombre}» junto a la receta`)
    try {
      return await this.cambiar(trocearLaxo(datos), async m => m.clase === 'fichero64'
        ? this.base64(m.nombre, [...abiertos, nombre]) : (await this.resolver(m)).datos.join(','))
    } catch (e) { throw new Error(`fichero «${nombre}»: ${(e as Error).message}`) }
  }

  private async cambiar(trozos: (string | Marca)[], cambio: (m: Marca) => Promise<string>) {
    let salida = ''
    for (const t of trozos) salida += typeof t === 'string' ? t : await cambio(t)
    return salida
  }

  private async base64(nombre: string, abiertos?: string[]) { return Buffer.from(await this.contenido(nombre, abiertos)).toString('base64') }

  private async marca(m: Marca, comillas: Comillas) {
    if (m.clase === 'etiquetas') return this.etiquetas(m.nombre, m.papel)
    if (m.clase === 'fichero') return citar([await this.fichero(m.nombre)], comillas)
    if (m.clase === 'fichero64') return citar([await this.base64(m.nombre)], comillas)
    const { datos, pendiente } = await this.resolver(m)
    return pendiente ? datos[0] : citar(datos, comillas)
  }

  private async fichero(nombre: string) {
    const { leerFichero, escribirFichero, pendiente } = this.e
    if (!leerFichero || !escribirFichero) {
      if (pendiente) return `<fichero:${nombre}>`
      throw new Error(`no se puede usar el fichero «${nombre}» aquí`)
    }
    return escribirFichero(nombre, await this.contenido(nombre))
  }

  private falta(m: Marca, porque: string): Resuelto {
    if (this.e.pendiente) return { datos: [`<${m.texto}>`], pendiente: true }
    throw new Error(`«{${m.texto}}» no se sabe todavía: ${porque}`)
  }

  // El dato, o los datos si es una lista.
  private async resolver(m: Marca): Promise<Resuelto> {
    const { form, cuenta, region, elemento, guardados, miIP } = this.e
    const uno = (dato: string) => ({ datos: [dato] })
    if (m.clase === 'patron') return uno(form.resolver(`{${m.texto}}`))
    if (m.clase) throw new Error(`«{${m.texto}}» no es una sustitución que nubeiro conozca`)
    switch (m.nombre) {
      case 'perfil': return uno(datoDePerfil(form.perfil, m.campo) ?? sinDato(m.campo))
      case 'cuenta': return cuenta ? uno(m.campo === 'fin' ? cuenta.slice(-4) : cuenta) : this.falta(m, 'sin conectar no se sabe la cuenta')
      case 'region': return uno(region)
      case 'escenario': return uno(this.e.escenario ?? '')
      case 'mi_ip':
        if (!this.ip) {
          if (!miIP) return this.falta(m, 'no se sabe cómo averiguar tu ip')
          try { this.ip = (await miIP()).trim() + '/32' }
          catch (e) { throw new Error(`no se pudo averiguar tu ip: ${(e as Error).message}`) }
        }
        return uno(this.ip)
      case 'elemento': {
        if (!elemento) throw new Error(`«{${m.texto}}» solo vale en un paso con «repite»`)
        const { dato } = elemento
        // En el plan el elemento es «<lista>»: su campo tampoco se sabe.
        if (this.e.pendiente && m.campo && typeof dato === 'string' && dato.startsWith('<')) return this.falta(m, '')
        return uno(campo(dato, m.campo))
      }
    }
    if (Object.hasOwn(guardados, m.nombre)) {
      const g = guardados[m.nombre]
      return Array.isArray(g) && !m.campo ? { datos: g.map(x => campo(x)) } : uno(campo(g, m.campo))
    }
    const v = form.valor(m.nombre)
    if (v) return { datos: Array.isArray(v.dato) ? v.dato : [v.dato] }
    return this.falta(m, 'ningún paso anterior lo ha guardado')
  }

  // La opción de etiquetas del proveedor para ese tipo: Name (del valor que se
  // diga, o de <tipo>_nombre), las del perfil y las de la receta, que ganan.
  private async etiquetas(tipo: string, valorNombre: string) {
    const { opcion, forma, una } = etiquetasNube, { form, etiquetasDeFuera = {} } = this.e
    if (!opcion) throw new Error(`el proveedor ${nombreProveedor} no dice cómo se ponen etiquetas`)
    const puestas = new Map<string, string>()
    // Una etiqueta vacía no se pone: un «proyecto» que la variante no da.
    const poner = (k: string, v: string) => { if (v) puestas.set(k, v) }
    const nombre = valorNombre || tipo + '_nombre'
    try {
      const { datos } = await this.resolver({ texto: nombre, clase: '', nombre, campo: '', papel: '' })
      if (datos.length === 1) poner('Name', datos[0])
    } catch { /* sin nombre no lleva Name */ }
    for (const [k, v] of Object.entries(form.perfil.etiquetas)) poner(k, form.resolver(v))
    for (const [k, v] of Object.entries(form.receta.etiquetas ?? {})) poner(k, await this.texto(v))
    for (const [k, v] of Object.entries(etiquetasDeFuera)) poner(k, v)
    const lista = [...puestas].map(([k, v]) => una.replaceAll('{clave}', () => k).replaceAll('{valor}', () => v)).join(',')
    return `${opcion} ${mostrar([forma.replaceAll('{tipo}', () => tipo).replaceAll('{lista}', () => lista)])}`
  }
}

// Fuera de comillas, cada dato citado si hace falta y separados por espacios
// (varios argumentos); dentro, escapados y separados por comas.
function citar(datos: string[], comillas: Comillas) {
  if (comillas === "'") return datos.map(d => d.replaceAll("'", "'\\''")).join(',')
  if (comillas === '"') return datos.map(d => d.replace(/[\\"$`]/g, '\\$&')).join(',')
  return mostrar(datos)
}

// Un campo de un dato guardado («elemento.Key»), o el dato entero.
function campo(dato: any, nombre = ''): string {
  if (nombre) return dato && typeof dato === 'object' && !Array.isArray(dato) && Object.hasOwn(dato, nombre) ? campo(dato[nombre]) : ''
  if (dato == null) return ''
  if (typeof dato === 'number') return decimal(dato)
  return typeof dato === 'object' ? escribirJSON(dato) : String(dato)
}
