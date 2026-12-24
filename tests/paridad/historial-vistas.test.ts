import { expect, test } from 'bun:test'
import { aws, correr, receta } from './casa'
import { abrir, conducir, type Escena } from './conducir'

// Las vistas 009 y 010: comprobar, el historial, el detalle de una a medias, seguir
// y limpiar desde la pantalla, sobre ejecuciones que ha hecho Go.

const red = receta('red', `valores: { redes: { titulo: redes, tipo: lista, defecto: [a, b] }, tipo: { titulo: tipo, defecto: x } }
variantes: { una: { tipo: y } }
pasos:
  - { id: vpc, titulo: la vpc, consola: vpc, existe: "aws ec2 describe-nada", guarda_si_existe: { vpc_id: Nada }, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }
  - { id: no, titulo: no toca, cuando: con, orden: "aws x" }
  - { id: subredes, titulo: las subredes, repite: redes, orden: "aws ec2 create-subnet --c {elemento}", guarda: { s: Subnet.SubnetId }, deshace: ["aws ec2 delete-subnet --subnet-id {s}", "aws ec2 wait x --subnet-ids '{s}'"] }
  - { id: mano, titulo: a mano, manual: "monta {vpc_id}" }
  - { id: maq, titulo: la máquina, orden: "aws x maquina {tipo}", guarda: { m: Id }, deshace: "no" }
comprobaciones:
  - { titulo: hay subredes, orden: "aws ec2 describe-subnets --v {vpc_id}", extrae: "length(Subnets)", es: 7, pista: "tendría que haber siete en una vpc por defecto como la de siempre" }
  - { titulo: responde, orden: "aws ec2 describe-images" }
  - { titulo: entra, manual: "entra en {m}" }
`)
const responde = (casos = '') => aws(`"ec2 describe-nada") echo '{}'; exit 0;;\n${casos}\n"x maquina") if [ -e "$AWS_FALSO_DIR/falla" ]; then echo "An error occurred (NoCabe) when calling the X operation: no cabe" >&2; exit 254; fi; echo '{"Id":"i-0abc12345"}'; exit 0;;`)

// Las que deja Go: hecha, fallada, a mano, limpiada y dentro de un encargo.
async function historial() {
  const seguir = { args: ['seguir', '1'] }, otra = { args: ['receta', 'red', '--si', '--variante', 'una', '--valor', 'redes=a'] }
  const r = await correr('go9', ['receta', 'red', '--si', '--valor', 'tipo=grande', '--valor', 'redes=a,b,c'], {
    archivos: red, programas: responde(), luego: [seguir, otra, { args: ['seguir', '2'], archivos: { falla: '' } }, otra, otra, { args: ['limpiar', '4', '--confirmar', '0004'] }],
  })
  const archivos = Object.entries(r.estado).filter(([k]) => k.startsWith('ejecuciones/') && k.endsWith(' 600')).map(([k, v]) => [`../../.local/state/nubeiro/${k.replace(' 600', '')}`, v
    .replaceAll('"inicio": "HORA"', '"inicio": "2026-12-01T10:00:00Z"').replaceAll('"fin": "HORA"', '"fin": "2026-12-01T11:12:13Z"').replace('"numero": "0003",', '"numero": "0003",\n  "encargo": "a1",')])
  expect(archivos.filter(([k]) => k.endsWith('ejecucion.json'))).toHaveLength(4)
  return { ...Object.fromEntries(Object.entries(red).map(([k, v]) => [k.replace('.config/nubeiro/', ''), v])), ...Object.fromEntries(archivos) } as Record<string, string>
}
const suyas = historial()

// Lo guardado como dato: las sembradas no tienen los permisos ni el orden de claves de
// las que escribe nubeiro.
const leidas = (c: ReturnType<typeof abrir>) => Object.fromEntries(Object.entries(c.ejecuciones()).map(([k, v]) => [k.replace(/ \d+$/, ''), k.includes('.json') ? JSON.parse(v) : v]))
const recorrer = async (escena: Partial<Escena> & { teclas: string }) => conducir({
  vista: 'ejecuciones', conAws: true, tamaño: [120, 50], programas: responde(), entorno: 'TZ=Europe/Madrid', ...escena, archivos: { ...await suyas, ...escena.archivos },
}, (go, ts) => expect(leidas(ts)).toEqual(leidas(go)))

for (const tamaño of [[120, 50], [80, 24], [56, 40]] as [number, number][]) {
  test(`el historial, su ficha, lo hecho y el detalle, en ${tamaño.join('x')}`, async () => {
    const visor = '#!/bin/sh\necho "visor ${1##*/}"; read -r x; [ "$x" ] && echo "$x"\n'
    const vistas = await recorrer({ tamaño, entorno: 'TZ=Europe/Madrid PAGER=visor', programas: { ...responde(), visor }, teclas: 'j j j k G g L Enter v v o =visor a Enter Escape s j Enter Escape e z o =visor a Enter j Enter v Left G Enter v V Left' })
    const todo = vistas.join('\n')
    for (const texto of ['010  EJECUCIONES', 'cambiaste', '010  EJECUCIÓN 0002', '006  HECHO', 'visor ordenes.sh', 'ya está limpiada']) expect(todo).toContain(texto)
  }, 240_000)

  test(`comprobar una ejecución y una receta, en ${tamaño.join('x')}`, async () => {
    const vistas = await recorrer({ tamaño, teclas: 'j b v j j V G v m r Enter Left j b Escape' })
    expect(vistas.join('\n')).toContain('009  COMPROBAR · receta red · ejecución 0003')
    await recorrer({ vista: 'comprobar', tamaño, teclas: 'G k k Enter j x v j v m r Left Left' })
  }, 240_000)
}

test('limpiar desde la lista: sin el número no borra; con él, borra eso y nada más', async () => {
  const vistas = await recorrer({ teclas: 'j L V v BSpace 1 Enter V 0 0 0 3 Enter Enter' })
  expect(vistas.join('\n')).toContain('010  LIMPIAR · ejecución 0003 · receta red')
  expect(vistas.join('\n')).toContain('se borra, en este orden')
  await recorrer({ teclas: 'G L q Escape Enter L Escape' })
  await recorrer({ teclas: 'j L 0 0 0 3 Enter q', programas: responde('"ec2 delete-subnet") echo "An error occurred (EnUso) when calling the X operation: no" >&2; exit 254;;') })
}, 240_000)

test('seguir desde la lista y desde el detalle', async () => {
  const vistas = await recorrer({ teclas: 'j j s Left' })
  expect(vistas.join('\n')).toContain('006  HECHO · 5 de 5')
  await recorrer({ teclas: 'j j Enter s Left' })
  await recorrer({ teclas: 'j s x v Left' })
}, 240_000)

test('con un encargo abierto, solo las suyas; sin historial, sin aws y con lo que no se puede', async () => {
  const encargo = { '../../.local/state/nubeiro/encargos/a1.json': '{"nombre":"a1","creado":"2026-12-01T10:00:00Z"}', '../../.local/state/nubeiro/encargos/.abierto': 'a1\n' }
  const vistas = await recorrer({ archivos: encargo, teclas: 'G e e e j b Escape' })
  expect(vistas.join('\n')).toContain('010  EJECUCIONES · encargo a1')
  await conducir({ vista: 'ejecuciones', conAws: true, tamaño: [100, 30], teclas: 'j Enter s L b o e Escape' })
  await recorrer({ conAws: false, programas: {}, teclas: 'Enter j L b' })
  await recorrer({ archivos: { 'aws/recetas/red/receta.yaml': 'receta: red\ntitulo: r\nvalores: { tipo: { tipo: cidr } }\npasos: []\n' }, teclas: 'j Enter s L b' })
}, 240_000)

// -----------------------------------------------------------------------------
// SOLO TYPESCRIPT
// -----------------------------------------------------------------------------

async function conTS(escena: Partial<Escena>, hacer: (c: ReturnType<typeof abrir>, hasta: (texto: string) => Promise<void>) => Promise<void>) {
  const c = abrir('nubeiro-ts', { vista: 'ejecuciones', conAws: true, tamaño: [120, 50], teclas: '', programas: responde(), ...escena, archivos: { ...await suyas, ...escena.archivos } })
  async function hasta(texto: string) {
    for (const fin = Date.now() + 15_000; !c.ver().includes(texto); await Bun.sleep(30)) if (Date.now() > fin) throw new Error(`no sale «${texto}»\n${c.ver()}`)
  }
  try { await hasta('0003'); await hacer(c, hasta) } finally { c.cerrar() }
}
const desdeFuera = (c: ReturnType<typeof abrir>, ...args: string[]) => Bun.spawnSync(['./nubeiro', ...args], { cwd: c.casa, env: { HOME: c.casa, PATH: c.casa, AWS_FALSO_DIR: c.casa } })

test('si otro la cambia mientras se confirma, se vuelve a enseñar lo que se borra', async () => {
  await conTS({}, async (c, hasta) => {
    for (const t of ['j', 'L']) c.pulsar(t)
    await hasta('escribe 0003 para borrar')
    c.pulsar('@falla')
    expect(desdeFuera(c, 'limpiar', '3', '--confirmar', '0003').exitCode).toBe(0)
    for (const t of ['0', '0', '0', '3', 'Enter']) c.pulsar(t)
    await hasta('ha cambiado mientras tanto')
    expect(c.ver()).toContain('nada que borrar')
  })
}, 240_000)

test('una a medio limpiar no se sigue, y mirarla no la bloquea', async () => {
  await conTS({ programas: responde('"ec2 delete-vpc") echo "An error occurred (EnUso) when calling the X operation: no" >&2; exit 254;;') }, async (c, hasta) => {
    c.pulsar('j')
    c.pulsar('Enter')
    await hasta('010  EJECUCIÓN 0003')
    expect(desdeFuera(c, 'limpiar', '3', '--confirmar', '0003').stdout.toString()).toContain('EnUso')
    c.pulsar('s')
    await hasta('ya se ha borrado parte')
    expect(desdeFuera(c, 'seguir', '3').stderr.toString()).toContain('A_MEDIO_LIMPIAR')
  })
}, 240_000)
