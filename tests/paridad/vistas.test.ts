import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { abrir, conducir } from './conducir'

const mia = { 'aws/piezas/mia.yaml': 'pieza: mia\ntitulo: una pieza mía sin servicio con un título bastante largo que no cabe en su sitio\npasos: []\n' }
const rara = Object.fromEntries(['receta.yaml', 'a.sh', 'b.txt'].map(f => [`aws/recetas/rara/${f}`, readFileSync(join(import.meta.dir, 'receta-rara', f), 'utf8')]))
const tamaños: [number, number][] = [[100, 40], [80, 24], [56, 25], [140, 20]]

for (const tamaño of tamaños) {
  test(`acciones sin aws, en ${tamaño.join('x')}`, async () => {
    const vistas = await conducir({ vista: 'piezas', tamaño, archivos: mia, teclas: 'j j Enter G k l j Enter g f p u e r t BSpace Enter End Left Left G Enter Escape / v p c Enter Down l Escape f z z Escape Home Up' })
    for (const v of vistas) expect(v).toContain('011  ACCIONES')
  }, 40_000)

  test(`listas de recetas, en ${tamaño.join('x')}`, async () => {
    const archivos = {
      'aws/borradores/mia/receta.yaml': 'receta: mia\ntitulo: receta mía\norigen: MP1 · x\npasos: [{id: a, titulo: uno, orden: aws x}]\n',
      'aws/recetas/otra/receta.yaml': 'receta: otra\ntitulo: otra mía\nservicios: [s3]\nesquema: "\\n  a\\n  b"\npasos: []\n',
    }
    await conducir({ vista: 'recetas', tamaño, archivos, teclas: 'k k j G m m m f l o t BSpace Enter g Escape / z z Escape End d F Tab ? ? BTab G Left' })
    await conducir({ vista: 'comprobar', tamaño, teclas: 'j G m f m p Enter Escape' })
    await conducir({ vista: 'calculadora', tamaño, teclas: 'j m d f x Escape' })
  }, 180_000)
}

for (const tamaño of [[100, 60], [80, 24], [56, 40]] as [number, number][]) {
  test(`valores y lo que va a crear, en ${tamaño.join('x')}`, async () => {
    const vistas = await conducir({
      vista: 'recetas', conAws: true, tamaño, archivos: rara,
      // Una variante, un sí/no, una elección, un dato que no vale y otro que sí,
      // los avanzados, la explicación y de ahí al plan con sus órdenes.
      teclas: 'f r a r a Enter Enter Enter Enter j Enter BSpace p Enter j BSpace BSpace 9 Enter 2 0 Enter Escape End Enter Escape Home j j j j j Enter Enter a ? G ? g Escape x v V V ? j ? s Left x Escape Left',
    }, (go, ts) => expect(ts.guiones()).toEqual(go.guiones()))
    expect(vistas.join('\n')).toContain('004  VA A CREAR')
    expect(vistas.join('\n')).toContain('guion en')
  }, 240_000)
}

test('guardar variantes deja el mismo archivo, y se eligen sin volver a abrir', async () => {
  await conducir({
    vista: 'recetas', conAws: true, tamaño: [110, 50], archivos: rara,
    teclas: 'f r a r a Enter Enter j Enter a : Space # Enter g m í a Space : Enter g 2 Enter g 1 Enter g Enter G g a Enter Home Enter j j Enter Left l Left',
  }, (go, ts) => {
    expect(go.leer('aws/variantes')).toHaveLength(1)
    expect(ts.leer('aws/variantes')).toEqual(go.leer('aws/variantes'))
  })
}, 240_000)

test('leer, y de leer a los valores; una pieza se prepara igual que una receta', async () => {
  await conducir({ vista: 'recetas', conAws: true, tamaño: [90, 30], teclas: 'j l j Space G k g s x j Left l Left' })
  await conducir({ vista: 'acciones', conAws: true, tamaño: [90, 30], teclas: 'Enter j Enter j x v Left Left l Left Left' })
  await conducir({ vista: 'calculadora', conAws: true, tamaño: [90, 40], teclas: 'Enter Enter Enter j Left l Left' })
}, 240_000)

test('cuenta real: sin escribir su nombre no se crea nada', async () => {
  const vistas = await conducir({
    vista: 'recetas', conAws: true, tamaño: [100, 60], teclas: 'j Enter x x a u l Enter x Escape x BSpace Enter Left',
    archivos: { 'contextos.yaml': 'actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: academy, region: us-east-1, real: sí}\n' },
  })
  expect(vistas.join('\n')).toContain('no se ha escrito «aula»; no se crea nada')
}, 180_000)

test('sin sesión se preparan los valores, y crear dice cómo conectarse', async () => {
  const vistas = await conducir({ vista: 'recetas', conAws: true, tamaño: [180, 60], entorno: "AWS_FALSO_FALLA='sts get-caller-identity=ExpiredToken'", teclas: 'j Enter x x' })
  expect(vistas.at(-1)).toContain('conéctate en la vista de contexto')
  await conducir({ vista: 'recetas', conAws: true, tamaño: [100, 40], archivos: { 'contextos.yaml': 'a: [' }, teclas: 'Enter l j' })
}, 180_000)

test('inicio: el estado y la ficha de cada entrada, con contexto y sin él', async () => {
  for (const conAws of [true, false]) for (const tamaño of [[100, 40], [80, 24], [56, 25]] as [number, number][]) {
    await conducir({ vista: 'inicio', conAws, tamaño, teclas: 'j j j j j j j j k g ? j Escape' })
  }
}, 240_000)

test('aún no ejecuta: con todo listo lo dice y no lanza nada que cree', async () => {
  const ts = abrir('nubeiro-ts', { vista: 'recetas', conAws: true, tamaño: [100, 60], teclas: '' })
  try {
    await Bun.sleep(500)
    for (const tecla of ['j', 'Enter', 'x', 'x']) { ts.pulsar(tecla); await Bun.sleep(600) }
    expect(ts.ver()).toContain('004  VA A CREAR · en academy')
    expect(ts.ver()).toContain('prepara la receta y aún no la ejecuta')
    expect(ts.ordenes()).toContain('get-caller-identity')
    expect(ts.ordenes()).not.toContain('create')
  } finally { ts.cerrar() }
}, 10_000)
