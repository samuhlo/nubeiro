import { expect, test } from 'bun:test'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// GUARD -> Antes de cargar nada: el catálogo lee también lo propio, y no puede ser lo de
// quien lanza las pruebas.
for (const x of ['XDG_CONFIG_HOME', 'XDG_STATE_HOME', 'XDG_DATA_HOME']) process.env[x] = mkdtempSync(join(tmpdir(), 'montaje-'))
const { buscarPieza, buscarRecurso, piezas } = await import('../src/catalogo')
const { hogar } = await import('../src/opciones')
const { Montaje } = await import('../src/montaje')
const { planear } = await import('../src/plan')
const { validar } = await import('../src/validar')

const { perfil } = hogar(), patrones = Object.keys(perfil.patrones ?? {})
const nuevo = () => new Montaje('mi-red', perfil, { cuenta: '123456789012', region: 'us-east-1' })
const errores = (m: InstanceType<typeof Montaje>) => validar(m.form().receta, patrones).filter(a => !a.leve).map(a => a.razon)
const ordenes = async (m: InstanceType<typeof Montaje>) => (await planear(m.form(), { perfil: 'x', region: 'us-east-1', esEmulador: false, cuenta: '123456789012' })).flatMap(p => p.ordenes)

// Una red con una máquina fuera y otra dentro, sin escribir un solo id.
function red() {
  const m = nuevo(), vpc = m.añadir('vpc-crear'), igw = m.añadir('igw-crear'), publica = m.añadir('subred-crear'), privada = m.añadir('subred-crear')
  m.cambiar(publica, 'subred_nombre', 'publica')
  m.cambiar(privada, 'subred_nombre', 'privada')
  const web = m.añadir('grupo-crear'), bd = m.añadir('grupo-crear')
  m.cambiar(web, 'grupo_nombre', 'g-web'); m.cambiar(bd, 'grupo_nombre', 'g-bd')
  const fuera = m.añadir('maquina-crear', publica), dentro = m.añadir('maquina-crear', privada)
  m.conectar(fuera, 'grupo_id', [web]); m.conectar(dentro, 'grupo_id', [bd])
  m.cambiar(fuera, 'maquina_nombre', 'web'); m.cambiar(dentro, 'maquina_nombre', 'bd')
  // Las reglas y las rutas, después de las máquinas, como se le ocurriría a cualquiera.
  const regla = m.añadir('regla-desde-grupo', bd)
  m.conectar(regla, 'desde_id', [web]); m.cambiar(regla, 'puerto', '3306')
  const tabla = m.añadir('tabla-crear', vpc)
  m.añadir('tabla-asociar', publica); m.añadir('ruta-internet', tabla)
  return { m, vpc, igw, publica, privada, web, bd, fuera, dentro, regla, tabla }
}

test('lo único posible se conecta solo, y desde lo señalado', () => {
  const { m, vpc, igw, publica, web, fuera, tabla, regla, bd } = red()
  expect(m.refs(igw, 'vpc_id')).toEqual([vpc])
  expect(m.refs(fuera, 'subred_id')).toEqual([publica])
  expect(m.refs(web, 'vpc_id')).toEqual([vpc])
  expect(m.refs(tabla, 'vpc_id')).toEqual([vpc])
  expect(m.refs(regla, 'grupo_id')).toEqual([bd])
  expect(m.faltas()).toEqual([])
})

test('con varias posibles no elige por ti, y lo dice', () => {
  const { m, publica, privada } = red(), otra = m.añadir('maquina-crear')
  expect(m.refs(otra, 'subred_id')).toEqual([])
  expect(m.candidatas(otra, 'subred_id')).toEqual([publica, privada])
  expect(m.faltas().map(f => f.razon)).toEqual(['falta elegir: subred', 'falta elegir: grupo de seguridad'])
})

test('lo que sale es una receta que vale, con las conexiones puestas en sus órdenes', async () => {
  const { m } = red()
  expect(errores(m)).toEqual([])
  const lanza = await ordenes(m), con = (...trozos: string[]) => lanza.findIndex(o => trozos.every(t => o.includes(t)))
  expect(con('run-instances', 'Value=web', '<subred_id>')).toBeGreaterThan(-1)
  expect(con('run-instances', 'Value=bd', '<subred_2_id>', '<grupo_2_id>')).toBeGreaterThan(-1)
  expect(con('authorize-security-group-ingress', '<grupo_2_id>', '--port 3306', '--source-group', '<grupo_id>')).toBeGreaterThan(-1)
})

test('lo que prepara la red va antes que las máquinas, se añada cuando se añada', async () => {
  const lanza = await ordenes(red().m), en = (t: string) => lanza.findIndex(o => o.includes(t))
  for (const antes of ['create-route ', 'associate-route-table', 'authorize-security-group-ingress']) expect(en(antes), antes).toBeLessThan(en('run-instances'))
  expect(en('create-route ')).toBeGreaterThan(en('create-internet-gateway'))
})

// En el emulador, un balanceador sin nada dentro de sus subredes se creaba antes que su salida:
// «VPC has no internet gateway».
test('un balanceador espera a que sus subredes salgan a internet', async () => {
  const m = nuevo()
  m.añadir('vpc-crear')
  const [a, b] = [m.añadir('subred-crear'), m.añadir('subred-crear')]
  m.añadir('grupo-crear'); m.añadir('balanceador-crear')
  m.aceptar('tabla-asociar', a); m.aceptar('ruta-internet', 'tabla'); m.añadir('tabla-asociar', b)
  const lanza = await ordenes(m), en = (t: string) => lanza.findLastIndex(o => o.includes(t))
  for (const antes of ['attach-internet-gateway', 'create-route ', 'associate-route-table']) expect(en(antes), antes).toBeLessThan(en('create-load-balancer'))
})

test('dos del mismo tipo no se llaman igual ni pisan sus direcciones', () => {
  const m = nuevo()
  m.añadir('vpc-crear')
  const [a, b, c] = [m.añadir('subred-crear'), m.añadir('subred-crear'), m.añadir('subred-crear')], f = m.form()
  expect(new Set([a, b, c].map(id => m.nombre(id))).size).toBe(3)
  expect(f.valores.filter(v => v.def.tipo === 'cidr').map(v => v.texto)).toEqual(['10.0.0.0/16', '10.0.1.0/24', '10.0.2.0/24', '10.0.3.0/24'])
  expect(f.validar()).toEqual([])
  // El nombre de serie sigue siendo el patrón: cambia con la identidad.
  expect(f.valores[0].origen).toBe('patrón')
  // Dos nat no comparten la ip elástica: si no, el segundo cogería la del primero.
  const n = nuevo()
  n.añadir('vpc-crear'); n.añadir('subred-crear'); n.añadir('nat-crear'); n.añadir('nat-crear')
  const eips = n.form().valores.filter(v => v.nombre.endsWith('eip_nombre')).map(v => v.texto)
  expect(new Set(eips).size).toBe(2)
  const titulos = n.form().valores.map(v => v.titulo)
  expect(titulos).toContain('nat gateway 2 · ip elástica · nombre')
  expect(new Set(titulos).size).toBe(titulos.length)
  expect(n.faltas()).toEqual([])
})

test('las subredes siguen a su vpc mientras no las cambies tú', () => {
  const m = nuevo(), vpc = m.añadir('vpc-crear'), a = m.añadir('subred-crear'), b = m.añadir('subred-crear')
  m.cambiar(vpc, 'vpc_cidr', '192.168.0.0/16')
  expect([a, b].map(id => m.valor(id, 'subred_cidr'))).toEqual(['192.168.1.0/24', '192.168.2.0/24'])
  m.cambiar(a, 'subred_cidr', '192.168.7.0/24')
  expect(() => m.cambiar(b, 'subred_cidr', '192.168.7.0/24')).toThrow('pisa a')
  expect(() => m.cambiar(b, 'subred_cidr', '10.0.0.0/24')).toThrow('no cabe')
  expect(() => m.cambiar(b, 'subred_cidr', 'hola')).toThrow('no es un cidr')
  expect(m.valor(b, 'subred_cidr')).toBe('192.168.2.0/24')
})

test('quitar algo dice qué depende de ello, y lo deja sin conectar o se lo lleva', () => {
  const { m, publica, fuera } = red()
  expect(m.dependen(publica)).toEqual(expect.arrayContaining([fuera, 'tabla_asociar']))
  m.quitar(publica)
  expect(m.refs(fuera, 'subred_id')).toEqual([])
  expect(m.faltas().map(f => f.cosa)).toEqual(expect.arrayContaining([fuera, 'tabla_asociar']))
  const otro = red(), antes = otro.m.cosas.length, van = otro.m.dependen(otro.publica).length + 1
  otro.m.quitar(otro.publica, true)
  expect(otro.m.cosas.length).toBe(antes - van)
  expect(otro.m.faltas()).toEqual([])
})

test('nada se puede conectar en círculo', () => {
  const m = nuevo(), a = m.añadir('maquina-crear'), imagen = m.añadir('imagen-crear', a)
  expect(m.candidatas(a, 'ami')).toEqual([])
  expect(() => m.conectar(a, 'ami', [imagen])).toThrow()
})

test('un bucket y su aviso se unen por su nombre; una clave, por el suyo', async () => {
  const m = nuevo(), b = m.añadir('bucket-crear')
  m.añadir('sns-tema'); m.añadir('bucket-aviso', b); m.cambiar(b, 'bucket_nombre', 'mis-fotos')
  expect((await ordenes(m)).some(o => o.includes('put-bucket-notification-configuration --bucket mis-fotos'))).toBe(true)
  const n = nuevo()
  n.añadir('red-por-defecto')
  const maquina = n.añadir('maquina-crear'), clave = n.añadir('par-claves-crear')
  n.conectar(maquina, 'clave', [clave])
  expect(n.faltas()).toEqual([])
  expect(errores(n)).toEqual([])
  expect((await ordenes(n)).find(o => o.includes('run-instances'))).toMatch(/--subnet-id '?<red_por_defecto_subred_id>'? .*--key-name '?<clave_creada>/)
})

test('dos cosas que la nube tomaría por la misma se avisan', () => {
  const m = nuevo(), g = (m.añadir('vpc-crear'), m.añadir('grupo-crear'))
  m.añadir('regla-mi-ip', g); m.añadir('regla-mi-ip', g)
  expect(m.avisos().map(a => a.razon)).toEqual(['es igual que «abrir un puerto a mi ip»: al lanzarla se daría por hecha'])
})

test('con algo de la cuenta se conecta igual, y su id es un valor de la receta', async () => {
  const m = nuevo(), vpc = m.traer('vpc', 'vpc-0abc', 'la-de-siempre'), s = m.añadir('subred-crear')
  expect(m.refs(s, 'vpc_id')).toEqual([vpc])
  expect(m.form().valor('vpc')?.def).toMatchObject({ tipo: 'recurso', de: 'vpc', defecto: 'vpc-0abc' })
  expect(errores(m)).toEqual([])
  expect((await ordenes(m)).find(o => o.includes('create-subnet'))).toContain('--vpc-id vpc-0abc')
})

test('dentro de una vpc de la cuenta, se busca hueco entre lo que ya hay', () => {
  const m = nuevo()
  m.traer('vpc', 'vpc-0abc', 'mía', '172.31.0.0/16', ['172.31.0.0/20', '172.31.16.0/20'])
  const a = m.añadir('subred-crear'), b = m.añadir('subred-crear')
  expect([a, b].map(id => m.valor(id, 'subred_cidr'))).toEqual(['172.31.32.0/24', '172.31.33.0/24'])
  expect(() => m.cambiar(a, 'subred_cidr', '10.0.0.0/24')).toThrow('no cabe en mía (172.31.0.0/16)')
  expect(() => m.cambiar(a, 'subred_cidr', '172.31.5.0/24')).toThrow('pisa a una que ya hay en mía (172.31.0.0/20)')
  expect(m.valor(a, 'subred_cidr')).toBe('172.31.32.0/24')
  expect(errores(m)).toEqual([])
  // Al volver a abrirla se sabe su red.
  const otro = Montaje.leer(m.leer(m.texto()), m.texto(), perfil, { cuenta: '', region: '' })
  expect(otro.texto()).toBe(m.texto())
  expect(otro.valor(otro.añadir('subred-crear'), 'subred_cidr')).toMatch(/^172\.31\./)
  expect(otro.nombre('vpc')).toBe('mía')
})

test('se guarda y se vuelve a abrir igual', () => {
  const { m } = red()
  m.traer('grupo-seguridad', 'sg-0abc', 'viejo: "raro" #1')
  const otro = Montaje.leer(m.leer(m.texto()), m.texto(), perfil, { cuenta: '123456789012', region: 'us-east-1' })
  expect(otro.texto()).toBe(m.texto())
  otro.añadir('bucket-crear')
  expect(otro.cosas.length).toBe(m.cosas.length + 1)
})

test('al volver a guardar se queda lo escrito a mano fuera de los pasos y los valores', () => {
  const { m, fuera } = red(), aMano = m.texto().replace('titulo: mi-red', 'titulo: la tienda  # mía') + '\ncomprobaciones:\n  - { titulo: se ve, manual: abre la página }\n'
  const otro = Montaje.leer(m.leer(aMano), aMano, perfil, { cuenta: '', region: 'us-east-1' })
  otro.cambiar(fuera, 'tipo', 't3.small')
  expect(otro.texto()).toContain('titulo: la tienda  # mía')
  expect(otro.texto()).toContain('- { titulo: se ve, manual: abre la página }')
  expect(otro.texto()).toContain('t3.small')
})

test('lo que no se podría volver a escribir igual no se abre, y dice por qué', () => {
  const { m } = red(), t = m.texto(), abrir = (x: string) => () => Montaje.leer(m.leer(x), x, perfil, { cuenta: '', region: '' })
  expect(abrir(t.replace('    usa: vpc-crear', '    cuando: x\n    usa: vpc-crear'))).toThrow('«cuando»')
  expect(abrir(t.replace('pasos:\n', 'pasos:\n  # a mano\n'))).toThrow('comentarios')
  expect(abrir(t + '  - { id: suelto, orden: aws ec2 describe-vpcs, deshace: "no" }\n')).toThrow('orden')
})

// Cualquier acción del catálogo se puede añadir, sola o con todo lo que pide.
test('cada pieza de serie se añade, se conecta con lo que pide y deja una receta que vale', () => {
  const crea = (tipo: string) => piezas.find(p => p.pieza !== 'red-por-defecto' && Montaje.ofrece(p).includes(tipo) && !Object.values(p.valores ?? {}).some(v => v.tipo === 'recurso' && v.de === tipo))
  expect(piezas.filter(p => !Montaje.sirve(p)).map(p => p.pieza)).toEqual(['bucket-vaciar'])
  for (const p of piezas.filter(Montaje.sirve)) {
    const m = nuevo()
    const poner = (nombre: string, hondo = 0): string => {
      const z = buscarPieza(nombre)!, id = m.añadir(nombre)
      for (const { valor, def, obligatorio } of m.pide(id)) if (obligatorio && !m.refs(id, valor).length) {
        const otra = crea(buscarRecurso(def.de as string)!.recurso)
        if (!otra) continue            // un mrap ya hecho: solo de la cuenta
        expect(hondo, z.pieza).toBeLessThan(8)
        m.conectar(id, valor, [poner(otra.pieza, hondo + 1)])
      }
      return id
    }
    poner(p.pieza)
    // Un texto sin defecto solo lo sabe quien construye; y la carpeta es la de cada equipo.
    for (const c of m.cosas) for (const [k, d] of Object.entries(c.pieza?.valores ?? {})) if (d.tipo === 'carpeta') m.cambiar(c.id, k, tmpdir())
    for (const f of m.faltas()) if (f.razon.startsWith('falta escribir')) m.cambiar(f.cosa, f.valor!, 'x')
    expect(m.faltas().map(f => f.razon), p.pieza).toEqual([])
    expect(errores(m), `${p.pieza}\n${m.texto()}`).toEqual([])
    expect(Montaje.leer(m.leer(m.texto()), m.texto(), perfil, { cuenta: '123456789012', region: 'us-east-1' }).texto(), p.pieza).toBe(m.texto())
  }
})

// -----------------------------------------------------------------------------
// LO QUE FALTA
// -----------------------------------------------------------------------------

test('una máquina abierta a internet en una subred que no sale: se dice, y se arregla aceptando', () => {
  const m = nuevo()
  m.añadir('vpc-crear')
  const subred = m.añadir('subred-crear'), grupo = m.añadir('grupo-crear')
  expect(m.avisos().filter(a => a.cosa === subred)).toEqual([])
  const maquina = m.añadir('maquina-crear'), de = (id: string) => m.avisos().filter(a => a.cosa === id).map(a => a.ofrece?.[0])
  expect(de(grupo)).toEqual(['regla-mi-ip'])
  expect(de(subred)).toEqual(['tabla-asociar'])
  m.añadir('regla-anadir', grupo)
  expect(de(grupo)).toEqual([])
  // Ahora se puede entrar desde fuera: hace falta la ip pública.
  expect(de(subred)).toEqual(['tabla-asociar', 'subred-ip-publica'])
  m.añadir('subred-ip-publica', subred)
  // Aceptar pone también lo que eso necesita: la tabla, y luego la puerta a internet.
  expect(m.conLoSuyo('tabla-asociar', subred).map(p => p.pieza)).toEqual(['tabla-crear'])
  m.aceptar('tabla-asociar', subred)
  expect(m.avisos().map(a => [a.cosa, a.ofrece?.[0]])).toEqual([['tabla', 'ruta-internet']])
  m.aceptar('ruta-internet', 'tabla')
  expect(m.avisos()).toEqual([])
  expect(m.faltas()).toEqual([])
  expect(m.cosas.map(c => c.id)).toEqual(['vpc', subred, grupo, maquina, 'regla_anadir', 'subred_ip_publica', 'tabla_asociar', 'tabla', 'ruta_internet', 'igw'])
})

test('lo que solo se habla por dentro no pide salida ni ip pública', () => {
  const { m, privada, bd } = red()
  expect(m.avisos().filter(a => a.cosa === privada).map(a => a.ofrece?.[0])).toEqual(['tabla-asociar'])
  expect(m.avisos().filter(a => a.cosa === bd)).toEqual([])
})

test('lo que ya viene hecho en la cuenta no necesita nada', () => {
  const m = nuevo()
  m.añadir('red-por-defecto'); m.añadir('maquina-crear')
  expect(m.avisos()).toEqual([])
  const n = nuevo(), s = n.traer('subred', 'subnet-0a'), g = n.traer('grupo-seguridad', 'sg-0a')
  n.conectar(n.añadir('maquina-crear', s), 'grupo_id', [g])
  expect(n.avisos()).toEqual([])
  // Una subred nueva en una vpc de la cuenta: no se sabe si su tabla principal sale (la de la
  // vpc por defecto, sí), y no se afirma.
  const o = nuevo()
  o.traer('vpc', 'vpc-0a', '', '172.31.0.0/16'); o.traer('grupo-seguridad', 'sg-0a')
  o.añadir('maquina-crear', o.añadir('subred-crear'))
  expect(o.faltas()).toEqual([])
  expect(o.avisos()).toEqual([])
})

test('un balanceador pide listener, y subredes en dos zonas', () => {
  const m = nuevo()
  m.añadir('vpc-crear')
  const [a, b] = [m.añadir('subred-crear'), m.añadir('subred-crear')], alb = (m.añadir('grupo-crear'), m.añadir('balanceador-crear'))
  const razones = () => m.avisos().filter(x => x.cosa === alb).map(x => x.razon)
  expect(razones().join()).toContain('listener')
  expect(razones().join()).toContain(`«${m.nombre(a)}» y «${m.nombre(b)}» están en la misma zona`)
  m.cambiar(b, 'zona', 'us-east-1b')
  m.aceptar('listener-crear', alb)
  expect(razones()).toEqual([])
  // El grupo de destino nuevo no tiene a quién mandar.
  expect(m.avisos().find(x => x.cosa === 'tg')?.ofrece).toEqual(['destinos-registrar', 'auto-scaling-crear'])
})

// Lo que haría cualquiera: añadir, conectar, cambiar y quitar sin orden, con semilla fija.
test('en montajes al azar, lo que se escribe siempre se vuelve a abrir igual y vale', async () => {
  let semilla = 3
  const azar = (n: number) => (semilla = (semilla * 1103515245 + 12345) & 0x7fffffff) % n, valen = piezas.filter(Montaje.sirve)
  let completos = 0
  for (let caso = 0; caso < 60; caso++) {
    const m = nuevo()
    for (const p of ['vpc-crear', 'subred-crear', 'grupo-crear', 'maquina-crear']) m.añadir(p)
    for (let i = 0; i < 14; i++) {
      const c = m.cosas[azar(m.cosas.length)], que = azar(8)
      if (que < 4 || !c) m.añadir(valen[azar(valen.length)].pieza, c?.id)
      else if (que === 4) m.quitar(c.id, !azar(2))
      else if (c.pieza) {
        const pide = m.pide(c.id), p = pide[azar(pide.length)], valen = p ? m.candidatas(c.id, p.valor) : []
        if (que < 7 && valen.length) m.conectar(c.id, p.valor, [valen[azar(valen.length)]])
        else for (const v of m.formDe(c.id).valores) if (!azar(4)) try { m.cambiar(c.id, v.nombre, ['sí', 'no', '10.0.9.0/24', '7', 'a: "b" #c', "l'{perfil.alumno}", '~', 'null', '010'][azar(9)]) } catch { /* no vale para su tipo */ }
      }
    }
    const texto = m.texto(), otro = Montaje.leer(m.leer(texto), texto, perfil, { cuenta: '123456789012', region: 'us-east-1' })
    expect(otro.texto()).toBe(texto)
    const ordenadas = (x: typeof m) => x.faltas().map(f => `${f.cosa} ${f.razon}`).sort()
    expect(ordenadas(otro)).toEqual(ordenadas(m))
    for (const c of m.cosas) for (const [k, d] of Object.entries(c.pieza?.valores ?? {})) if (d.tipo === 'carpeta') m.cambiar(c.id, k, tmpdir())
    for (let f = m.faltas()[0]; f; f = m.faltas()[0]) m.quitar(f.cosa, true)
    if (!m.cosas.length) continue
    completos++
    expect(errores(m), m.texto()).toEqual([])
    // Cada dato sale entero en la orden, o entre los que se sabrán al lanzarla.
    expect((await ordenes(m)).join('\n')).not.toMatch(/\{\w+\}|undefined/)
  }
  expect(completos).toBeGreaterThan(30)
}, 120_000)
