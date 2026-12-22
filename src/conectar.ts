import proveedor from '../catalogo/aws/proveedor.yaml'
import { argumentos } from './argumentos'
import { archivo, clases, guardar, listar, ordenPerfil, si, type Contexto } from './contextos'
import { prepararHogar } from './configuracion'
import { hogar } from './opciones'
import { fallo } from './plano'
import { lanzar } from './lanzar'

const cfg = proveedor.contextos.conectar
const claves: { nombre: string; muestra?: number }[] = cfg.claves
interface Paso {
  clave: string
  valor: string
  origen?: string
  ordenes?: string[]
  codigo?: string
}

async function leerBloque() {
  if (!process.stdin.isTTY) return Bun.stdin.text()
  const entrada = process.stdin
  const lineas: string[] = []
  let linea = ''
  const anterior = entrada.isRaw
  entrada.setRawMode(true)
  try {
    for await (const trozo of entrada.iterator({ destroyOnReturn: false })) {
      for (const c of trozo.toString().replaceAll('\r\n', '\n')) {
        if (c === '\x03' || c === '\x04') return ''
        if (c === '\x7f' || c === '\b') { linea = linea.slice(0, -1); continue }
        if (c !== '\n' && c !== '\r') { linea += c; continue }
        if (!linea.trim() && lineas.length) return lineas.join('\n')
        if (linea.trim()) {
          lineas.push(linea)
          const campo = claves.find(k => k.nombre === linea.split('=', 1)[0].trim())
          const valor = linea.slice(linea.indexOf('=') + 1).trim()
          if (campo) console.log(`│ ${campo.nombre}=${valor.slice(0, campo.muestra ?? 0)}············`)
        }
        linea = ''
      }
    }
  } finally {
    entrada.setRawMode(anterior)
    entrada.pause()
    entrada.unref()
  }
  return lineas.join('\n')
}

function mostrar(pasos: Paso[], ver: boolean) {
  const buenas = pasos.filter(p => !p.codigo)
  const ancho = Math.max(0, ...buenas.map(p => Bun.stringWidth(p.clave)))
  const largo = Math.max(0, ...buenas.filter(p => p.origen).map(p => Bun.stringWidth(p.valor)))
  for (const p of pasos) {
    if (p.codigo) {
      console.log(`[ERR] :: ${p.codigo} :: comprobación: ${p.clave} · reason: ${p.valor}`)
      process.exitCode = 1
    } else {
      const origen = p.origen ? ' '.repeat(largo + 3 - Bun.stringWidth(p.valor)) + `[${p.origen}]` : ''
      console.log(`[ok]   ${p.clave.padEnd(ancho + 3)}${p.valor}${origen}`)
    }
    if (ver) for (const orden of p.ordenes ?? []) console.log('       $ ' + orden)
  }
}

function motivo(error: string, secretos: string[]) {
  let texto = error.trim()
  for (const secreto of secretos) texto = texto.replaceAll(secreto, '<oculto>')
  return texto.replace(/[\r\n]+/g, ' ')
}

async function conectarPerfil(c: Contexto, clase: string, ver: boolean, a: ReturnType<typeof archivo>) {
  const tipo = clases[clase]
  const pasos: Paso[] = []
  const secretos: string[] = []
  console.log(`nubeiro · conectar · ${c.nombre} · ${clase}`)
  if (tipo.inicia) {
    const args = tipo.inicia.split(/\s+/).map(v => v === '{perfil}' ? c.perfil : v)
    const orden = args.join(' ')
    const codigo = await Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit' }).exited
    if (codigo) return mostrar([{ clave: 'sesión', codigo: 'SESION_NO_INICIADA', valor: `«${orden}» terminó con salida ${codigo}`, ordenes: [orden] }], ver)
    pasos.push({ clave: 'sesión', valor: `iniciada con «${orden}»`, ordenes: [orden] })
  } else {
    if (tipo.como) console.log(tipo.como)
    const valores = new Map<string, string>()
    const texto = await leerBloque()
    for (const linea of texto.split('\n')) {
      const pos = linea.indexOf('=')
      const k = linea.slice(0, pos).trim(), valor = linea.slice(pos + 1).trim()
      if (pos > 0 && valor && claves.some(c => c.nombre === k)) valores.set(k, valor)
    }
    for (const { nombre } of claves) if (!valores.has(nombre)) return fallo('PEGADO_INCOMPLETO', `falta «${nombre}» en lo pegado`, '', 1)
    secretos.push(...[...valores.values()].sort((a, b) => b.length - a.length))
    const ordenes: string[] = []
    for (const orden of cfg.escribe as string[]) {
      const plantilla = orden.split(/\s+/)
      const args = plantilla.map(v => {
        if (v === '{perfil}') return c.perfil
        if (v === '{region}') return c.region
        return /^\{[^}]+\}$/.test(v) ? valores.get(v.slice(1, -1)) ?? v : v
      })
      ordenes.push(plantilla.map((v, i) => valores.has(v.slice(1, -1)) ? "'<oculto>'" : args[i]).join(' '))
      const r = await lanzar({ args })
      if (r.codigo) return mostrar([{ clave: 'credenciales', codigo: 'CREDENCIALES_NO_GUARDADAS', valor: motivo(r.error, secretos), ordenes }], ver)
    }
    pasos.push({ clave: 'credenciales', valor: `guardadas en el perfil «${c.perfil}»`, origen: cfg.donde, ordenes })
  }
  const quien = proveedor.quien_soy
  const args = ordenPerfil(quien.orden, c)
  const r = await lanzar({ args })
  const ordenes = [args.join(' ')]
  if (r.codigo) return mostrar([...pasos, { clave: 'identidad', codigo: 'CREDENCIALES_NO_VALEN', valor: motivo(r.error, secretos), ordenes }], ver)
  const respuesta = JSON.parse(r.salida)
  const id = String(respuesta[quien.identidad] ?? ''), cuenta = String(respuesta[quien.cuenta] ?? '')
  const identidad = id.match(new RegExp(quien.corta))?.[1] ?? id
  pasos.push({ clave: 'identidad', valor: identidad, origen: quien.origen, ordenes },
    { clave: 'cuenta', valor: cuenta.match(/.{1,4}/g)?.join(' ') ?? '', origen: quien.origen },
    { clave: 'región', valor: c.region, origen: c.origenRegion })
  for (const comp of tipo.comprueba ?? []) {
    const orden = ordenPerfil(comp.orden, c)
    const res = await lanzar({ args: orden })
    const codigo = res.codigo ? res.error.match(new RegExp(proveedor.errores.forma))?.[1] ?? 'COMPROBACION_FALLA' : undefined
    pasos.push({ codigo, clave: comp.titulo, origen: comp.origen, valor: codigo ? motivo(res.error, secretos) : 'existe', ordenes: [orden.join(' ')] })
  }
  if (tipo.dura) pasos.push({ clave: 'caduca', valor: `en unas ${tipo.dura.replace('h', ' h')}, contadas desde ahora` })
  a.actual = c.nombre
  a.contextos = { ...a.contextos, [c.nombre]: { ...c, cuenta, clase, conectado: new Date().toISOString() } }
  guardar(a)
  mostrar(pasos, ver)
}

export async function conectar(args: string[]) {
  let razon = 'nubeiro conectar [nombre] [--region región] [--ordenes]'
  const opcion = argumentos(args, ['ordenes'], ['region'], texto => { razon = texto })
  if (!opcion) return fallo('OPCION_NO_VALE', razon)
  prepararHogar()
  const h = hogar(), a = archivo()
  if (!Bun.which(proveedor.programa)) return fallo('CONTEXTOS_ROTOS', `${proveedor.proveedor}: no se pueden listar los perfiles: ${proveedor.programa}: programa no encontrado`, '', 1)
  const { cs, actual } = await listar(a, h.perfil.region ?? '')
  const nombre = opcion.sueltos[0] || actual?.nombre
  if (!nombre) return fallo('SIN_CONTEXTO', 'no hay contextos; di uno: nubeiro conectar <nombre>', '', 1)
  const c: Contexto = cs.find(c => c.nombre === nombre) ?? {
    nombre, proveedor: proveedor.proveedor, perfil: nombre, region: h.perfil.region ?? '', clase: '', origenRegion: 'perfil',
    origen: proveedor.contextos.donde, sinPerfil: false, esTemporal: true,
  }
  if (cs.some(v => v.perfil === c.perfil && si(clases[v.clase]?.emulador))) return fallo('NO_SE_CONECTA', 'un emulador no se conecta: se arranca con «nubeiro emulador arrancar»', `contexto: ${nombre}`, 1)
  const clase = clases[c.clase] ? c.clase : Object.keys(clases).sort().find(k => si(clases[k].pega))
  if (!clase || !(clases[clase].inicia || si(clases[clase].pega))) return fallo('NO_SE_CONECTA', `la clase «${c.clase}» no se conecta pegando ni iniciando sesión`, `contexto: ${nombre}`, 1)
  const region = opcion.datos.get('region')
  if (region) { c.region = region; c.origenRegion = 'tú' }
  await conectarPerfil(c, clase, opcion.activas.has('ordenes') || h.prefs.ver_ordenes === 'siempre', a)
}
