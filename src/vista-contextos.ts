import { archivo, clases, ErrorContextos, esDelEmulador, guardar, listar, retirar, sesion, si, sinPerfil } from './contextos'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { contexto, rellenar } from './recetas'
import { cabecera } from './vistas'
import { emuladorDisponible as emulador, manejarEmulador } from './emulador'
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

const sinContextos = 'no hay contextos; di uno: nubeiro conectar <nombre>'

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
  private pasos: (PasoConexion & { nota?: boolean })[] = []
  private mostrarOrdenes = false
  private sso = false
  private siempre = false

  private accion?: 'arrancar' | 'parar'
  private ahora?: PasoConexion

  constructor(private terminal?: TerminalSesion, private repintar?: () => void) {}

  private async operar(nombre: string, accion: 'arrancar' | 'parar') {
    this.nombre = nombre
    this.accion = accion
    this.pasos = []
    this.modo = 'resultado'
    this.mostrarOrdenes = false
    this.ocupado = true
    this.repintar?.()
    try {
      await manejarEmulador(nombre, accion, {
        hecho: p => {
          this.ahora = undefined
          this.pasos.push({ ...p, ordenes: p.orden.split('\n') })
          this.repintar?.()
        },
        progreso: (clave, valor) => {
          this.ahora = { clave, valor }
          this.repintar?.()
        },
      })
    } catch (e) { this.aviso = (e as Error).message }
    finally {
      this.ahora = undefined
      await this.refrescarLinea()
      this.mostrarOrdenes = this.siempre
      this.ocupado = false
    }
  }

  private actualizarLinea(nombre: string, region: string, estado: string, id: string) {
    const cuenta = id.length > 8 ? id.slice(0, 4) + '…' + id.slice(-4) : id
    const extra = estado.startsWith('conectado') || estado === 'en marcha' ? [cuenta, estado.split(' · ')[1]] : [estado]
    this.linea = [nombre, region, ...extra].filter(Boolean).join(' · ')
  }

  private async refrescarLinea() {
    try {
      const { actual, guardia } = await listar(archivo(), hogar().perfil.region ?? '')
      if (!actual) { this.linea = sinContextos; return }
      const { estado, cuenta } = await sesion(actual, guardia)
      this.actualizarLinea(actual.nombre, actual.region, estado, cuenta)
    } catch { this.linea = 'no se pudieron leer los contextos' }
  }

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

  async cargar(seleccion?: string) {
    this.ocupado = true
    this.error = ''
    this.filas = []
    try {
      prepararHogar()
      const a = archivo(), h = hogar(), region = h.perfil.region ?? ''
      this.todas = this.siempre = h.prefs.ver_ordenes === 'siempre'
      const { actual } = await listar(a, region)
      const { cs, guardia } = await listar(a, region)
      if (!actual) this.linea = sinContextos
      const filas = await Promise.all(cs.map(async c => {
        const falta = sinPerfil(c), esActual = c.nombre === actual?.nombre
        const s = falta && !esActual ? undefined : await sesion(c, guardia)
        if (s && esActual) this.actualizarLinea(c.nombre, c.region, s.estado, s.cuenta)
        return {
          nombre: c.nombre, estado: falta ?? s!.estado, orden: falta ? '' : s!.orden, origen: c.origen, actual: esActual,
          resumen: `${c.clase} · ${c.region}` + (si(c.real) ? ' · real' : ''), temporal: c.esTemporal, emulador: si(clases[c.clase]?.emulador),
        }
      }))
      if (emulador && !filas.some(f => f.nombre === emulador.contexto)) filas.push({
        nombre: emulador.contexto, resumen: `${emulador.clase} · ${emulador.region}`, estado: `sin arrancar · en ${emulador.equipo}`,
        orden: '', origen: 'catálogo', temporal: false, emulador: true, actual: false,
      })
      this.filas = filas.sort((a, b) => Number(a.temporal) - Number(b.temporal))
      this.cursor = Math.max(0, this.filas.findIndex(f => seleccion ? f.nombre === seleccion : f.actual))
    } catch (e) {
      this.error = e instanceof ErrorContextos ? e.message : 'no se pudieron leer los contextos'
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
        if (!c.esTemporal || esDelEmulador(a, c)) { this.aviso = `«${f.nombre}» no se quita`; return }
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
    if (this.ocupado && this.accion) {
      if (t.name === 'v') this.mostrarOrdenes = !this.mostrarOrdenes
      return t.name !== 'q'
    }
    if (this.ocupado) return !!this.modo
    if (this.modo) {
      if (t.name === 'escape' || (this.modo === 'resultado' && (t.name === 'return' || t.name === 'left'))) {
        const seleccion = this.accion ? this.nombre : undefined
        this.accion = undefined
        this.modo = ''
        this.bloque = this.aviso = ''
        return this.cargar(seleccion)
      }
      if (this.modo === 'resultado') {
        if (t.name === 'q') return false
        if (t.name === 'v') this.mostrarOrdenes = !this.mostrarOrdenes
        if (!this.accion && !this.sso && t.name === 'r') { this.modo = 'pegar'; this.aviso = ''; this.pasos = [] }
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
      case 'a': case 'x':
        if (f.emulador) return this.operar(f.nombre, t.name === 'a' ? 'arrancar' : 'parar')
        this.aviso = `«${f.nombre}» es una cuenta, no un emulador`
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

  pintar(columnas = 80, alto = 0) {
    if (this.modo === 'nuevo') return cabecera('contexto', '001  CONTEXTO · nuevo', this.linea, { dentro: true }) + `  nombre del contexto (será también el del perfil de aws cli)\n\n  ▸ ${this.nombre}▏\n\n  enter seguir · esc volver`
    const lineas: string[] = []
    if (this.modo) {
      const accion = this.accion ?? (this.sso ? 'iniciar sesión' : 'pegar credenciales')
      if (!this.sso && !this.accion) lineas.push('  ' + this.como, '')
      if (this.modo === 'pegar') {
        for (const l of this.bloque.split('\n').filter(Boolean)) lineas.push('  │ ' + enmascarar(l))
        if (!this.bloque) lineas.push('  │')
        lineas.push('', '  pega y pulsa enter dos veces · esc volver')
      } else {
        if (this.aviso) lineas.push('  ✗ ' + this.aviso)
        const pasos = this.ahora ? [...this.pasos, { ...this.ahora, nota: true }] : this.pasos
        if (this.accion && this.ocupado && !pasos.length) lineas.push(this.accion === 'arrancar'
          ? '  arrancando… la primera vez construye la imagen y tarda un minuto' : '  esperando a que termine…')
        const ancho = (campo: 'clave' | 'valor') => Math.max(0, ...pasos.map(p => Bun.stringWidth(p[campo]))) + 3
        const clave = ancho('clave'), valor = ancho('valor')
        for (const p of pasos) {
          const marca = p.codigo ? '✗' : p.nota ? '·' : '✓'
          lineas.push(`  ${marca} ${rellenar(p.clave, clave)}` + (p.origen ? `${rellenar(p.valor, valor)}[${p.origen}]` : p.valor))
          if (this.mostrarOrdenes) for (const orden of p.ordenes ?? []) lineas.push('      $ ' + orden)
        }
        lineas.push('', `  enter seguir · ${this.sso || this.accion ? '' : 'r pegar otra vez · '}v ver órdenes · q salir`)
      }
      return cabecera('contexto', `001  CONTEXTO · ${this.nombre} · ${accion}`, this.linea, { dentro: true }) + lineas.join('\n')
    }
    if (this.ocupado) lineas.push('  mirando los contextos…')
    else if (this.error) lineas.push('  ✗ ' + this.error)
    else if (!this.filas.length) lineas.push('  ninguno · n para crear uno')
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
    return cabecera('contexto', undefined, this.linea, { columnas, alto }) + lineas.join('\n')
  }
}
