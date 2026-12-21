import proveedor from '../catalogo/aws/proveedor.yaml'

export interface Receta {
  resumen?: string
  receta: string
  titulo: string
  grupo: string
  orden?: number
  origen: string
  describe?: string
  esquema?: string
  servicios: string[]
  variantes?: Record<string, { describe?: string }>
  pasos: { calcula?: unknown; usa?: string; titulo?: string }[]
  comprobaciones?: { orden?: string; usa?: string }[]
}

const serie = import.meta.glob<Receta>('../catalogo/aws/recetas/*/receta.yaml', {
  eager: true,
  import: 'default',
})

export const programa: string = proveedor.programa
export const nombreProveedor: string = proveedor.proveedor
export interface Pieza {
  pieza: string
  titulo: string
  sobre?: string
  servicios?: string[]
  describe?: string
  resumen?: string
}

export const piezas = Object.values(import.meta.glob<Pieza>('../catalogo/aws/piezas/*.yaml', {
  eager: true, import: 'default',
})).sort((a, b) => comparar(a.pieza, b.pieza))

export const serviciosNube: { servicio: string; titulo: string; recursos?: string[]; grupo: string; que_es: string }[] = proveedor.servicios
export const palabras: Record<string, string> = proveedor.palabras
export const grupos: string[] = proveedor.grupos
const servicios = new Map<string, string>()
for (const { servicio, titulo } of proveedor.servicios) servicios.set(servicio, titulo)

export function soloCalcula(r: Receta) {
  return r.pasos.length > 0 && r.pasos.every(p => p.calcula != null)
    && !r.comprobaciones?.some(c => c.orden || c.usa)
}

function posicion(grupo: string) {
  const indice = grupos.indexOf(grupo)
  return indice < 0 ? grupos.length : indice
}

export function comparar(a: string, b: string) {
  return a < b ? -1 : a > b ? 1 : 0
}

function orden(r: Receta) {
  return r.orden && r.orden > 0 ? r.orden : 1 << 30
}

export const calculos = Object.values(serie).filter(soloCalcula)

export function listaDeSerie() {
  return Object.values(serie)
    .filter(r => !soloCalcula(r))
    .sort((a, b) => posicion(a.grupo) - posicion(b.grupo)
      || comparar(a.grupo, b.grupo) || orden(a) - orden(b) || comparar(a.receta, b.receta))
}

export function resumen(r: Receta) {
  return {
    describe: r.describe?.trim().replace(/\s+/g, ' ') || undefined,
    fuente: 'serie',
    grupo: r.grupo,
    modulo: r.origen.split(' · ', 1)[0],
    nombre: r.receta,
    origen: r.origen,
    servicios: r.servicios.map(id => servicios.get(id) || id),
    tipo: 'receta',
    titulo: r.titulo,
    variantes: Object.entries(r.variantes ?? {}).map(([nombre, v]) => ({
      describe: v.describe ?? '', nombre,
    })),
  }
}

export function recetasDeSerie() {
  return listaDeSerie().map(resumen)
}
