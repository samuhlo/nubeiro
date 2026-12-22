import proveedor from '../catalogo/aws/proveedor.yaml'
import emulador from '../catalogo/aws/emulador.yaml'
import { archivo, clases, guardar, listar, retirar, sesion, si } from './contextos'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { contexto, rellenar } from './recetas'
import { cabecera } from './vistas'
import { enmascarar, prepararConexion, type PasoConexion, type TerminalSesion } from './conectar'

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

  private modo: 'nuevo' | 'pegar' | 'resultado' | '' = ''
  private nombre = ''
  private bloque = ''
  private como = ''
  private pasos: PasoConexion[] = []
  private mostrarOrdenes = false
  private sso = false

  constructor(private terminal?: TerminalSesion) {}

  pegar(texto: string) {
    if (this.modo !== 'pegar' || this.ocupado) return
    this.bloque += texto.replace(/\r\n?/g, '\n')
  }

  private async abrirConexion(nombre: string, sso: boolean) {
    this.ocupado = true
    this.sso = sso
    this.nombre = nombre
    this.bloque = ''
    this.pasos = []
    this.mostrarOrdenes = false
    this.modo = ''
    try {
      const e = await prepararConexion(nombre)
      if (sso && !e.tipo.inicia) { this.aviso = `«${nombre}» no se conecta con sso; pulsa p para pegar credenciales`; return }
      if (!sso && e.tipo.inicia) { this.aviso = `«${nombre}» se conecta con sso; pulsa s`; return }
      if (sso) {
        this.modo = 'resultado'
        this.pasos = await e.iniciar(undefined, this.terminal)
      } else {
        this.como = e.tipo.como || 'pega el bloque de credenciales y pulsa enter dos veces'
        this.modo = 'pegar'
      }
    } catch (e) { this.aviso = (e as Error).message }
    finally { this.ocupado = false }
  }

  private async enviar() {
    this.ocupado = true
    try {
      const e = await prepararConexion(this.nombre)
      if (e.tipo.inicia) throw new Error('este contexto usa sso')
      this.pasos = await e.iniciar(this.bloque)
    } catch (e) { this.aviso = (e as Error).message }
    finally {
      this.bloque = ''
      this.modo = 'resultado'
      this.ocupado = false
    }
  }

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

  tecla(t: { name: string; shift: boolean; sequence: string }) {
    if (this.ocupado) return !!this.modo
    if (this.modo) {
      if (t.name === 'escape' || (this.modo === 'resultado' && t.name === 'return')) {
        this.modo = ''
        this.bloque = this.aviso = ''
        return this.cargar()
      }
      if (this.modo === 'resultado') {
        if (t.name === 'q') return false
        if (t.name === 'v') this.mostrarOrdenes = !this.mostrarOrdenes
        if (!this.sso && t.name === 'r') { this.modo = 'pegar'; this.aviso = ''; this.pasos = [] }
        return true
      }
      if (t.name === 'return') {
        if (this.modo === 'nuevo') return this.nombre ? this.abrirConexion(this.nombre, false) : true
        if (this.bloque.endsWith('\n') && this.bloque.trim()) return this.enviar()
        this.bloque += '\n'
      } else if (t.name === 'backspace') {
        if (this.modo === 'nuevo') this.nombre = [...this.nombre].slice(0, -1).join('')
        else if (!this.bloque.endsWith('\n')) this.bloque = [...this.bloque].slice(0, -1).join('')
      } else if ([...t.sequence].length === 1 && t.sequence >= ' ') {
        if (this.modo === 'pegar') this.pegar(t.sequence)
        else if (!/[ /]/.test(t.sequence)) this.nombre += t.sequence
      }
      return true
    }
    const f = this.filas[this.cursor]
    const confirmado = this.confirmar === f?.nombre
    this.confirmar = this.aviso = ''
    if (t.name === 'n') { this.nombre = ''; this.modo = 'nuevo'; return true }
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
        if (!f.emulador) return this.abrirConexion(f.nombre, t.name === 's')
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
    if (this.modo === 'nuevo') return cabecera('contexto', '001  CONTEXTO · nuevo', this.linea) + `  nombre del contexto (será también el del perfil de aws cli)\n\n  ▸ ${this.nombre}▏\n\n  enter seguir · esc volver`
    const lineas: string[] = []
    if (this.modo) {
      const accion = this.sso ? 'iniciar sesión' : 'pegar credenciales'
      if (!this.sso) lineas.push('  ' + this.como, '')
      if (this.modo === 'pegar') {
        for (const l of this.bloque.split('\n').filter(Boolean)) lineas.push('  │ ' + enmascarar(l))
        if (!this.bloque) lineas.push('  │')
        lineas.push('', '  pega y pulsa enter dos veces · esc volver')
      } else {
        if (this.aviso) lineas.push('  ✗ ' + this.aviso)
        for (const p of this.pasos) {
          lineas.push(`  ${p.codigo ? '✗' : '✓'} ${p.clave}   ${p.valor}` + (p.origen ? `   [${p.origen}]` : ''))
          if (this.mostrarOrdenes) for (const orden of p.ordenes ?? []) lineas.push('      $ ' + orden)
        }
        lineas.push('', `  enter seguir · ${this.sso ? '' : 'r pegar otra vez · '}v ver órdenes · q salir`)
      }
      return cabecera('contexto', `001  CONTEXTO · ${this.nombre} · ${accion}`, this.linea) + lineas.join('\n')
    }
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
