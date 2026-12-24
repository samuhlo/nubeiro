import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { apuntaAws as apunta, aws, codigos, iguales, receta, type Escenario } from './casa'
import { conducir } from './conducir'

// La calculadora y las tarifas, en las dos versiones: las cifras, las cuentas, el
// informe, lo que pregunta a la nube y la tarifa propia que escribe.

const estados = (r: { estado: Record<string, string> }) => Object.keys(r.estado).join()
const uno = async (args: string[], escenario?: Escenario) => (await iguales(args, escenario)).pasadas[0]

test('los cálculos de serie dan las mismas cifras, y no dejan ejecución', async () => {
  for (const args of [[], ['s3', '--si'], ...['ud2-costes', 'ud2-costes-recuperacion', 'ud2-costes-franquicia'].map(v => ['s3', '--si', '--variante', v]), ['coste-s3', '--si', '--ordenes', '--explica'],
    ['s3', '--si', '--variante', 'ud2-costes', '--ordenes', '--informe'], ['s3', '--si', '--json'], ['s3', '--en-seco'], ['s3', '--valor', 'b1_almacenado=1,5 TB', '--valor', 'b1_salida=80 TB', '--si'],
    ['s3', '--si', '--valor', 'b1_almacenado=60 TB'], ['s3', '--si', '--valor', 'clases=standard,deep-archive', '--valor', 'b1_salida=2,5 GB', '--valor', 'b1_entrada=300 MB', '--ordenes'], ['s3', '--si', '--valor', 'clases='],
    ['s3', '--si', '--valor', 'b1_region=eu-west-1'], ['s3', '--si', '--valor', 'clases=nadie', '--json'], ['s3', '--si', '--valor', 'b1_salida=mucho'], ['nadie'], ['red-publica-privada'], ['--si'], ['s3', '--nada']]) {
    const r = await iguales(['coste', ...args])
    expect(estados(r)).not.toContain('ejecucion.json')
    expect(r.ordenes.join()).not.toContain('create')
  }
  const r = await uno(['coste', 's3', '--variante', 'ud2-costes', '--si'])
  expect(r.salida).toContain('  total                            1.039,36 $        985,60 $\n')
  expect((await uno(['receta', 'coste-s3', '--si'])).error).toContain('ahora es «nubeiro coste s3»')
}, 240_000)

test('calcula sin contextos, con aws ausente, preguntando y con un encargo abierto', async () => {
  await iguales(['coste', 's3', '--si'], { programas: { aws: '' } })
  await iguales(['coste', 's3', '--si'], { archivos: { '.config/nubeiro/contextos.yaml': 'actual: [' } })
  const r = await uno(['coste', 's3'], { entrada: 'mi bucket\n\n2 TB\n\nmal\n200 GB\nsí\n' })
  expect(r.salida).toContain('mi bucket · us-east-1')
  await iguales(['coste', 's3', '--si', '--informe'], { archivos: { '.local/state/nubeiro/encargos/a1.json': '{"nombre":"a1","creado":"2026-12-01T10:00:00Z"}', '.local/state/nubeiro/encargos/.abierto': 'a1\n' } })
}, 240_000)

const tarifa = (conceptos: string, mas = '') => ({ '.config/nubeiro/aws/tarifas/mia.yaml': `# de prueba
tarifa: mia
titulo: precios míos
moneda: EUR   # euros
fecha: 2026-01-01
fuente: a mano
regiones: [us-east-1, us-west-2]
${mas}conceptos:
${conceptos}` })
const cuenta = (lineas: string) => receta('gasto', `valores: { gente: { titulo: gente, tipo: lista, defecto: [ana, bea] }, mucho: { titulo: mucho, tipo: si_no, defecto: no } }
pasos:
  - { id: a, titulo: gasto, calcula: { tarifa: mia, escenarios: "{gente}", lineas: [${lineas}] } }
  - { id: b, titulo: otro, cuando: mucho, calcula: { tarifa: aws/tarifas/mia, escenarios: "", cuenta_por_grupo: "sí", lineas: [${lineas}] } }
`)

test('tramos, franquicias, mitades y errores de una tarifa propia', async () => {
  const conceptos = `  fijo: { precio: 0.0000001 }
  caro: { precio: 1234567.891 }
  tramos: { tramos: [{ gb: 0.5, precio: 0 }, { gb: 2, precio: 0.125 }, { precio: 3 }], de_la_cuenta: sí }
  corto: { tramos: [{ gb: 10, precio: 1 }] }
`
  const linea = (concepto: string, cantidad: string, grupo = '{escenario}') => `{ grupo: "${grupo}", region: us-east-1, concepto: ${concepto}, cantidad: "${cantidad}" }`
  for (const lineas of [[linea('fijo', '1 GB'), linea('caro', '2,5 GB'), linea('caro', '3 TB', 'x')], [linea('tramos', '0,5 GB'), linea('tramos', '1.5 GB', 'otro'), linea('tramos', '4 GB', 'otro'), linea('tramos', '2,5 gb', 'z')],
    []]) {
    for (const mas of [['--ordenes', '--informe'], ['--json'], ['--valor', 'mucho=sí', '--ordenes', '--informe']]) await iguales(['coste', 'gasto', '--si', ...mas], { archivos: { ...tarifa(conceptos), ...cuenta(lineas.join(', ')) } })
  }
  for (const mala of [linea('nadie', '1 GB'), linea('fijo', 'x'), linea('fijo', '{nadie}'), linea('fijo', '1 GB').replace('us-east-1', 'x')]) await iguales(['coste', 'gasto', '--si', '--ordenes'], { archivos: { ...tarifa(conceptos), ...cuenta(mala) } })
  for (const [de, concepto] of [[tarifa(conceptos), 'corto'], [{}, 'fijo']] as const) for (const forma of ['--ordenes', '--json']) {
    expect((await uno(['coste', 'gasto', '--si', forma], { archivos: { ...de, ...cuenta(linea(concepto, '11 GB')) } })).codigo).toBe(1)
  }
}, 240_000)

test('una receta que crea y además calcula guarda la tabla en su ejecución', async () => {
  const mixta = receta('mixta', `valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "no" }
  - { id: c, titulo: cuánto, calcula: { tarifa: mia, escenarios: "x, y", lineas: [{ grupo: "{v}", region: us-east-1, concepto: "p.{escenario}", cantidad: 3 GB }] } }
`)
  for (const mas of [['--informe', '--ordenes'], ['--json']]) {
    const r = await iguales(['receta', 'mixta', '--si', ...mas], { archivos: { ...tarifa('  p.x: { precio: 0.33 }\n  p.y: { precio: 1e-7 }\n'), ...mixta } })
    expect(r.estado['ejecuciones/0001/ejecucion.json 600']).toContain('"Coste": 0.99')
  }
}, 240_000)

// -----------------------------------------------------------------------------
// ACTUALIZAR
// -----------------------------------------------------------------------------

const actualiza = `actualiza:
  orden: "aws pricing get-products --service-code {servicio} --filters"
  region: us-east-1
  fuente: aws pricing get-products
  productos: PriceList
  tramos: "values(terms.OnDemand)[].values(priceDimensions)[]"
  desde: beginRange
  hasta: endRange
  precio: pricePerUnit.USD
`
const conceptos = `  # lo que se guarda
  guardar:
    unidad: GB-mes
    precio: 0.025       # a mano
    pide: { servicio: Uno, filtros: ["R={region}", "Con espacio=x y"] }
  salida: { unidad: GB, tramos: [{ gb: 100, precio: 0 }, { gb: 10240, precio: 0.09 }], pide: { servicio: Dos, filtros: [], antes: [{ gb: 100, precio: 0 }] } }
  entrada: { unidad: GB, precio: 0 }
`
const producto = (...tramos: [string, string, string][]) => JSON.stringify(JSON.stringify({ terms: { OnDemand: { X: { priceDimensions: Object.fromEntries(tramos.map(([beginRange, endRange, USD], i) => ['d' + i, { beginRange, endRange, pricePerUnit: { USD } }])) } } } }))
const responde = (uno: string, dos: string, oeste = uno) => aws(`"pricing get-products") ${apunta}case "$*" in *us-west-2*Con*) echo '{"PriceList":[${oeste}]}';; *Uno*) echo '{"PriceList":[${uno}]}';; *) echo '{"PriceList":[${dos}]}';; esac; exit 0;;`)
const a = producto(['51200', 'Inf', '0.0220000000'], ['0', '51200', '0.0230000000']), igual = producto(['0', 'Inf', '0.025'])
const salida = producto(['0', '10240', '0.09'], ['10240', 'Inf', '0.000085'])

test('actualizar una tarifa enseña qué cambia y escribe la misma copia propia', async () => {
  const archivos = { ...tarifa(conceptos, actualiza), ...cuenta('{ grupo: g, region: us-east-1, concepto: guardar, cantidad: 60 TB }') }
  const luego = [{ args: ['receta', 'comprobar'] }, { args: ['coste', 'gasto', '--si', '--ordenes'] }]
  const propia = { luego: [...luego, { args: ['tarifa', 'actualizar', 'mia', '--si'] }] }
  for (const [args, programas, entrada] of [[['--si', '--ordenes'], responde(a, salida), ''], [[], responde(igual, salida), 'Sí\n'], [[], responde(a, salida), 'no\n'], [[], responde(a, salida), ''], [['--si'], responde(igual, producto(['0', 'Inf', '0'])), '']] as [string[], Record<string, string>, string][]) {
    const r = await iguales(['tarifa', 'actualizar', 'mia', ...args], { archivos, programas, entrada, ...propia })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 0, 0, 0])
  }
}, 240_000)

test('lo que no se puede leer de la nube se dice y se queda como está', async () => {
  const mas = (texto: string) => ({ archivos: tarifa(conceptos, texto) })
  for (const [uno, oeste] of [[''], [`${a},${a}`], ['{}'], [a, igual], [producto(['0', '10', '1'], ['20', 'Inf', '2'])], [producto(['0', 'Inf', '1'], ['5', '9', '2'])], [producto(['0', 'mucho', '1'])], [producto(['', 'Inf', '1'])]]) {
    await iguales(['tarifa', 'actualizar', 'mia', '--si', '--ordenes'], { ...mas(actualiza), programas: responde(uno, salida, oeste) })
  }
  const roto = aws(`"pricing get-products") ${apunta}echo "An error occurred (AccessDeniedException) when calling the GetProducts operation: no" >&2; exit 254;;`)
  expect((await uno(['tarifa', 'actualizar', 'mia', '--si'], { ...mas(actualiza), programas: roto })).salida).toContain('no se pudo preguntar ningún precio')
  await iguales(['tarifa', 'actualizar', 's3', '--si'], { programas: roto })
  for (const args of [[], ['otra'], ['actualizar'], ['actualizar', 'nadie'], ['actualizar', 'mia', 'x'], ['actualizar', 'mia', '--nada'], ['actualizar', 'mia', '--contexto', 'nadie'], ['actualizar', 'mia']]) await iguales(['tarifa', ...args], mas(''))
  await iguales(['tarifa', 'actualizar', 'mia'], { ...mas(actualiza), entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } })
}, 240_000)

test('la tarifa de serie actualizada queda igual que con Go', async () => {
  const uno = `"pricing get-products") echo '{"PriceList":[${producto(['0', 'Inf', '0.5'])}]}'; exit 0;;`
  const r = await iguales(['tarifa', 'actualizar', 's3', '--si'], { programas: aws(uno), luego: [{ args: ['coste', 's3', '--si', '--ordenes'] }] })
  expect(codigos(r)).toEqual([0, 0])
  expect(Object.keys(r.config)).toContain('aws/tarifas/s3.yaml 644')
}, 240_000)

for (const tamaño of [[100, 45], [80, 24]] as [number, number][]) {
  test(`el resultado en pantalla, con sus cuentas, su tarifa y su informe, en ${tamaño.join('x')}`, async () => {
    const visor = '#!/bin/sh\necho "visor ${1##*/}"; read -r x; [ "$x" ] && echo "$x"\n'
    const vistas = await conducir({ vista: 'calculadora', conAws: true, tamaño, entorno: 'PAGER=visor', programas: { visor }, teclas: 'Enter Enter j Enter x v ? v r r m t =visor a Enter j Escape' })
    expect(vistas.join('\n')).toContain('006  CALCULADO · coste de s3 · al mes · tarifas del 2026-12-04')
    expect(vistas.join('\n')).toContain('visor s3.yaml')
  }, 240_000)
}

test('ctrl+c en un programa al que se cede la terminal no cierra nubeiro; ya de vuelta, sí', async () => {
  const visor = `#!/bin/sh\ntrap 'echo corte' INT\necho "visor \${1##*/}"\nuntil read -r x && [ "$x" ]; do :; done\n`
  const vistas = await conducir({ vista: 'calculadora', conAws: true, tamaño: [100, 45], entorno: 'PAGER=visor', programas: { visor }, teclas: 'Enter x t =visor C-c a Enter v ~C-c' }, (go, ts) => {
    for (const c of [go, ts]) expect(c.ver()).not.toContain('CALCULADO')
  })
  expect(vistas.join('\n')).toContain('corte')
  expect(vistas.at(-1)).toContain('006  CALCULADO')
}, 240_000)

test('en pantalla se actualiza la tarifa y se calcula con lo guardado; y lo que falla se dice', async () => {
  const pone = (casos: string) => ({ aws: aws(casos.replaceAll('$HOME', '$AWS_FALSO_DIR')).aws, bash: `#!/bin/sh\nexec ${Bun.which('bash')} "$@"\n` })
  const vistas = await conducir({
    vista: 'calculadora', conAws: true, tamaño: [120, 50], programas: pone(`"pricing get-products") echo '{"PriceList":[${producto(['0', 'Inf', '0.5'])}]}'; exit 0;;`), teclas: 'Enter x a s Enter Enter v Left',
  })
  expect(vistas.join('\n')).toContain('500 × 0,5 = 250,00')
  const mal = { 'aws/recetas/gasto/receta.yaml': 'receta: gasto\ntitulo: gasto\norigen: MP1 · x\nvalores: { a: { titulo: a, defecto: b } }\npasos: [{ id: a, titulo: gasto, calcula: { tarifa: nadie, escenarios: "", lineas: [] } }]\n' }
  await conducir({ vista: 'calculadora', conAws: true, tamaño: [120, 50], archivos: mal, teclas: 'j Enter x v r t Escape' })
  await conducir({ vista: 'calculadora', tamaño: [120, 50], teclas: 'Enter x v Escape' })
}, 240_000)
