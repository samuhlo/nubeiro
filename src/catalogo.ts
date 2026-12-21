import proveedor from '../catalogo/aws/proveedor.yaml'

interface Receta {
  receta: string
  titulo: string
  grupo: string
  orden?: number
  origen: string
  describe?: string
  esquema?: string
  servicios: string[]
  variantes?: Record<string, { describe?: string }>
  pasos: { calcula?: unknown }[]
  comprobaciones?: { orden?: string; usa?: string }[]
}

const serie = import.meta.glob<Receta>('../catalogo/aws/recetas/*/receta.yaml', {
  eager: true,
  import: 'default',
})

export const programa: string = proveedor.programa
export const nombreProveedor: string = proveedor.proveedor
const grupos: string[] = proveedor.grupos
const servicios = new Map<string, string>()
for (const { servicio, titulo } of proveedor.servicios) servicios.set(servicio, titulo)

function soloCalcula(r: Receta) {
  return r.pasos.length > 0 && r.pasos.every(p => p.calcula != null)
    && !r.comprobaciones?.some(c => c.orden || c.usa)
}

function posicion(grupo: string) {
  const indice = grupos.indexOf(grupo)
  return indice < 0 ? grupos.length : indice
}

function comparar(a: string, b: string) {
  return a < b ? -1 : a > b ? 1 : 0
}

function orden(r: Receta) {
  return r.orden && r.orden > 0 ? r.orden : 1 << 30
}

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
