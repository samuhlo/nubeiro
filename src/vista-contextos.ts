import proveedor from '../catalogo/aws/proveedor.yaml'
import emulador from '../catalogo/aws/emulador.yaml'
import { archivo, clases, guardar, listar, retirar, sesion, si } from './contextos'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { contexto, rellenar } from './recetas'
import { cabecera } from './vistas'

interface Fila {
  nombre: string
  resumen: string
  estado: string
  orden: string
  origen: string
  temporal: boolean
  emulador: boolean
  actual: boolean
}

export class VistaContextos {
  filas: Fila[] = []
  cursor = 0
  todas = false
  ver = new Set<number>()
  linea = contexto
  aviso = ''
  error = ''
  confirmar = ''
  ocupado = false

  async cargar() {
    this.ocupado = true
    this.error = ''
    this.filas = []
    try {
      prepararHogar()
      const a = archivo(), h = hogar(), region = h.perfil.region ?? ''
      this.todas = h.prefs.ver_ordenes === 'siempre'
      const { actual } = await listar(a, region)
      const { cs, guardia } = await listar(a, region)
      const filas = await Promise.all(cs.map(async c => {
        const detalle = { cuenta: '', orden: '' }
        const estado = c.sinPerfil ? `el perfil «${c.perfil}» ya no existe` : await sesion(c, guardia, detalle)
        if (c.nombre === actual?.nombre) {
          const cuenta = detalle.cuenta.length > 8 ? detalle.cuenta.slice(0, 4) + '…' + detalle.cuenta.slice(-4) : detalle.cuenta
          const extra = estado.startsWith('conectado') || estado === 'en marcha' ? [cuenta, estado.split(' · ')[1]] : [estado]
          this.linea = [c.nombre, c.region, ...extra].filter(Boolean).join(' · ')
        }
        return {
          nombre: c.nombre, estado, orden: detalle.orden, origen: c.origen, actual: c.nombre === actual?.nombre,
          resumen: `${c.clase} · ${c.region}` + (si(c.real) ? ' · real' : ''), temporal: c.esTemporal, emulador: si(clases[c.clase]?.emulador),
        }
      }))
      if (!filas.some(f => f.nombre === emulador.contexto)) filas.push({
        nombre: emulador.contexto, resumen: `${emulador.clase} · ${emulador.region}`, estado: `sin arrancar · en ${emulador.equipo}`,
        orden: '', origen: 'catálogo', temporal: false, emulador: true, actual: false,
      })
      this.filas = filas.sort((a, b) => Number(a.temporal) - Number(b.temporal))
      this.cursor = Math.max(0, this.filas.findIndex(f => f.actual))
    } catch {
      this.error = Bun.which(proveedor.programa) ? 'no se pudieron leer los contextos' : contexto
      this.linea = this.error
    } finally { this.ocupado = false }
  }

  private async cambiar(f: Fila, quitar: boolean) {
    this.ocupado = true
    try {
      const a = archivo()
      const { cs, actual } = await listar(a, hogar().perfil.region ?? '')
      const c = cs.find(c => c.nombre === f.nombre)
      if (!c) { this.aviso = `no hay ningún contexto «${f.nombre}»`; return }
      if (quitar) {
        if (!c.esTemporal || si(clases[c.clase]?.emulador)) { this.aviso = `«${f.nombre}» no se quita`; return }
        const filas = retirar(a, c, cs, actual)
        this.aviso = `«${c.nombre}» quitado`
        for (const [, clave, valor] of filas) {
          if (clave === 'perfil') this.aviso += ' · perfil ' + valor.replace(`${c.nombre} · `, '')
          if (clave === 'sin limpiar') this.aviso += ' · sin limpiar ' + valor
        }
      } else {
        a.actual = c.nombre
        guardar(a)
        this.aviso = `ahora en «${c.nombre}»`
      }
      await this.cargar()
    } catch { this.aviso = 'no se pudo cambiar el contexto' }
    finally { this.ocupado = false }
  }

  tecla(t: { name: string; shift: boolean }) {
    if (this.ocupado) return false
    const f = this.filas[this.cursor]
    const confirmado = this.confirmar === f?.nombre
    this.confirmar = this.aviso = ''
    if (!f) return false
    switch (t.name) {
      case 'j': case 'down': this.cursor = Math.min(this.filas.length - 1, this.cursor + 1); break
      case 'k': case 'up': this.cursor = Math.max(0, this.cursor - 1); break
      case 'g': this.cursor = t.shift ? this.filas.length - 1 : 0; break
      case 'return': return this.cambiar(f, false)
      case 'v':
        if (t.shift) this.todas = !this.todas
        else if (this.ver.has(this.cursor)) this.ver.delete(this.cursor)
        else this.ver.add(this.cursor)
        break
      case 'p': case 's':
        if (!f.emulador) return false
        this.aviso = `«${f.nombre}» no se conecta: a lo arranca y x lo para`
        break
      case 'd':
        if (f.emulador) this.aviso = `«${f.nombre}» es el emulador y no se quita: x lo para`
        else if (!f.temporal) this.aviso = `«${f.nombre}» es fijo y no se quita · si es de usar y tirar: nubeiro contexto ${f.nombre} --temporal sí`
        else if (confirmado) return this.cambiar(f, true)
        else {
          this.confirmar = f.nombre
          this.aviso = `d otra vez para quitar «${f.nombre}»: se borra su perfil, con sus credenciales`
        }
        break
      default: return false
    }
    return true
  }

  pintar() {
    const lineas: string[] = []
    if (this.ocupado) lineas.push('  mirando los contextos…')
    if (this.error) lineas.push('  ✗ ' + this.error)
    const ancho = (campo: 'nombre' | 'resumen' | 'estado') => Math.max(0, ...this.filas.map(f => Bun.stringWidth(f[campo]))) + 3
    const nombre = ancho('nombre'), resumen = ancho('resumen'), estado = ancho('estado')
    this.filas.forEach((f, i) => {
      if (this.filas[i - 1]?.temporal !== f.temporal) lineas.push(f.temporal ? '  temporales' : '  fijos')
      lineas.push((i === this.cursor ? '  ▸ ' : '    ') + rellenar(f.nombre, nombre) + rellenar(f.resumen, resumen) + rellenar(f.estado, estado) + `[${f.origen}]`)
      if ((this.todas || this.ver.has(i)) && f.orden) lineas.push('      $ ' + f.orden)
    })
    const f = this.filas[this.cursor]
    const acciones = f?.emulador ? 'a arrancar · x parar' : 'p pegar credenciales · ' + (f?.temporal ? 'd quitar' : 's iniciar sso')
    lineas.push(this.aviso ? '  ' + this.aviso : '', `  enter usar · ${acciones} · n nuevo · v ver órdenes · esc inicio · q salir`)
    return cabecera('contexto', undefined, this.linea) + lineas.join('\n')
  }
}
