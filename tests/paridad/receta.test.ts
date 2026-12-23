import { expect, test } from 'bun:test'
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Prepara recetas con Go y con TypeScript: valores, hoja, en seco y guion. El
// aws y el curl son dobles; ninguna de estas órdenes crea nada.

const raiz = join(import.meta.dir, '../..')
const patrones = readFileSync(join(raiz, 'catalogo/perfil.yaml'), 'utf8').split('\npatrones:\n')[1].split('\n\n')[0]
const perfil = `alumno: ana\nnombre_completo: Ana Pérez\nregion: us-east-1\netiquetas: { Owner: "{alumno}", Curso: "2 daw", Vacia: "" }\npatrones:\n${patrones}\ndefecto:\n  tipo: t3.small\n  clave: vockey\n  disco: { gib: 9, tipo: gp3 }\n`

interface Mas { entrada?: string; hoja?: string; contextos?: string; entorno?: Record<string, string>; sinAws?: boolean }

async function lanzar(bin: string, args: string[], { entrada = '', hoja, contextos, entorno = {}, sinAws }: Mas = {}) {
  const casa = mkdtempSync(join(tmpdir(), 'receta '))
  try {
    const dir = join(casa, '.config/nubeiro')
    mkdirSync(join(dir, 'aws/recetas'), { recursive: true })
    for (const carpeta of ['initial-images', 'Descargas/static-website']) mkdirSync(join(casa, carpeta), { recursive: true })
    cpSync(join(import.meta.dir, 'receta-rara'), join(dir, 'aws/recetas/rara'), { recursive: true })
    writeFileSync(join(dir, 'perfil.yaml'), perfil)
    if (contextos) writeFileSync(join(dir, 'contextos.yaml'), contextos)
    if (hoja !== undefined) writeFileSync(join(casa, 'hoja.yaml'), hoja)
    symlinkSync(Bun.which('python3')!, join(casa, 'python3'))
    if (!sinAws) writeFileSync(join(casa, 'aws'), `#!/bin/sh
if [ "$3" = endpoint_url ]; then echo "aws $*" >> "$HOME/ordenes.log"; echo "$DESTINO"; exit 0; fi
exec ${join(raiz, 'tests/aws-falso/aws')} "$@"
`, { mode: 0o755 })
    writeFileSync(join(casa, 'curl'), '#!/bin/sh\necho "curl $*" >> "$HOME/ordenes.log"\n[ -z "$SIN_RED" ] || exit 6\necho 203.0.113.7\n', { mode: 0o755 })
    const p = Bun.spawn([join(process.env.PARIDAD!, bin), ...args], {
      cwd: casa, env: { HOME: casa, PATH: casa, AWS_FALSO_DIR: casa, ...entorno }, stdin: Buffer.from(entrada), stdout: 'pipe', stderr: 'pipe',
    })
    const [salida, error, codigo] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text(), p.exited])
    const leer = (n: string) => existsSync(join(casa, n)) ? readFileSync(join(casa, n), 'utf8') : ''
    const limpiar = (s: string) => s.replaceAll(casa, 'CASA').replace(/exportado por nubeiro \S+/g, 'exportado por nubeiro V')
    return {
      codigo, salida: limpiar(salida), error: limpiar(error), ordenes: leer('ordenes.log').split('\n').sort(),
      fichero: limpiar(leer('salida')), permisos: existsSync(join(casa, 'salida')) ? statSync(join(casa, 'salida')).mode & 0o777 : 0,
    }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

async function comparar(args: string[], mas?: Mas) {
  const [base, nueva] = await Promise.all(['go9', 'nubeiro-ts'].map(bin => lanzar(bin, args, mas)))
  expect(nueva, args.join(' ')).toEqual(base)
  return base
}

const listar = async (orden: string) => (await lanzar('go9', [orden, '--json'])).salida.trim().split('\n').map(l => JSON.parse(l) as { nombre: string; variantes?: { nombre: string }[] })

for (const [titulo, previos, despues] of [
  ['en seco', ['receta'], ['--en-seco', '--explica']], ['en seco como json', ['receta'], ['--en-seco', '--json']],
  ['hoja', ['receta', 'hoja'], []], ['guion', ['receta', 'guion'], []],
] as const) {
  test(`${titulo}: igual que Go en todas las recetas, variantes y piezas`, async () => {
    const recetas = [...(await listar('recetas')).filter(r => r.nombre !== 'rara'), { nombre: 'coste-s3', variantes: [{ nombre: 'ud2-costes' }] }]
    const casos = [
      ...recetas.flatMap(r => [[r.nombre], ...r.variantes!.map(v => [r.nombre, '--variante', v.nombre])]), ...(await listar('piezas')).map(p => [p.nombre]),
      ['rara', '--variante', 'una'], ['rara', '--variante', 'dos', '--valor', 'sub=192.168.1.0/24', '--valor', 'otra=192.168.2.0/24'],
    ]
    expect(casos.length).toBeGreaterThan(130)
    for (let i = 0; i < casos.length; i += 8) {
      const hechos = await Promise.all(casos.slice(i, i + 8).map((c, j) => comparar([...previos, ...c, ...despues], { sinAws: titulo === 'hoja' && (i + j) % 7 === 0 })))
      for (const r of hechos) expect(r.codigo, r.error).toBe(0)
    }
  }, 60_000)
}

const rara = (...valores: string[]) => ['receta', 'hoja', 'rara', ...valores.flatMap(v => ['--valor', v])]

test('un valor recalcula los que salen de él, y uno que no vale dice por qué', async () => {
  const bien = [
    ['proyecto=p', 'con=sí', 'lis=a, b,,c'], ['nom= un nombre '], ['red=10.0.0.0/8', 'sub=10.200.0.0/16'], ['con=SI', 'con2=n', 'otra=10.0.3.0/24'], ['num=3,5', 'tam=1,5 gb'],
    ['num=0x1p-2', 'num=inf'], ['car=~/no-esta', 'car2=/etc'], ['reg=us-west-2', 'ele=y'], ['rec=vpc-1', 'dep={nom'], ['proba_fecha=null', 'nom=a: b', 'dep=é😀', 'buc=- x #y'], ['lis='], ['nom='],
  ]
  for (const valores of bien) for (const variante of [[], ['--variante', 'una']]) expect((await comparar([...rara(...valores), ...variante])).codigo).toBe(0)
  for (const valor of ['red=10.0.0.1/16', 'red=010.0.0.0/8', 'red=::/0', 'red=x', 'sub=10.1.0.0/24', 'sub=10.0.0.0/8', 'num=', 'num=1e999', 'tam=5', 'con=quizá', 'ele=z', 'reg=eu-x', 'car2=/no', 'car2=/etc/passwd', 'car=/etc/passwd/x', 'nadie=1', 'sin igual']) {
    expect((await comparar(rara(valor))).codigo, valor).toBe(2)
  }
  // El solape solo se mira entre los que se preguntan, y al lanzar se revisan todos.
  await comparar(rara('con=sí', 'otra=10.0.1.0/25'))
  await comparar(['receta', 'rara', '--en-seco', '--valor', 'red=10.9.0.0/16'])
}, 30_000)

test('una hoja cambia solo lo que dice distinto, y sus fallos llevan la línea', async () => {
  const ida = (await lanzar('go9', ['receta', 'hoja', 'servidor-web'])).salida
  const vuelta = await comparar(['receta', 'hoja', 'servidor-web', '--hoja', 'hoja.yaml'], { hoja: ida })
  expect(vuelta.salida).toBe(ida)
  for (const hoja of ['nom: otra\nlis: [x, "y, z"]\n', '', '# nada', 'num: 7 # siete', 'con: sí\notra: 10.0.7.0/24', 'nom: |\n  dos\n', 'nom: ~', 'red: mal', 'nom: a\nnom: b', '- a', 'a: [', 'nadie: 1', 'nom: {a: b}', 'nom: *a']) {
    await comparar(['receta', 'hoja', 'rara', '--hoja', 'hoja.yaml', '--valor', 'proyecto=gana'], { hoja })
  }
  for (const ruta of ['no.yaml', '.']) await comparar(['receta', 'rara', '--en-seco', '--hoja', ruta])
})

test('hoja y guion se escriben en un fichero con sus permisos', async () => {
  expect((await comparar(['receta', 'hoja', 'bucket', '-o', 'salida'])).permisos).toBe(0o600)
  const guion = await comparar(['receta', 'guion', 'servidor-web', '-o', 'salida'])
  expect(guion.permisos & 0o700).toBe(0o700)
  const p = Bun.spawnSync(['bash', '-n'], { stdin: Buffer.from(guion.fichero) })
  expect(p.stderr.toString()).toBe('')
  for (const que of ['hoja', 'guion']) await comparar(['receta', que, 'bucket', '-o', 'no/existe'])
})

test('sin confirmar no se crea nada: valores, aviso y nombre de una cuenta real', async () => {
  const real = 'actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: academy, region: us-east-1, real: sí}\n'
  for (const [args, mas] of [
    [['receta', 'vpc-crear'], { entrada: '' }], [['receta', 'vpc-crear', '--ordenes'], { entrada: 'mi vpc\nmal\n10.0.0.0/20\nn\n' }], [['receta', 'vpc-crear', '--explica'], { entrada: '\r\n\nNO\r\n' }],
    [['receta', 'rara'], { entrada: 'p\n1\n2\n3\n4\n5\n' }], [['receta', 'vpc-crear', '--si'], { contextos: real, entrada: 'otra\n' }], [['receta', 'vpc-crear', '--si', '--confirmar', 'mal'], { contextos: real }],
    [['receta', 'vpc-crear'], { contextos: real, entrada: '\n\n\n\ns\n' }],
  ] as [string[], Mas][]) {
    const base = await comparar(args, mas)
    expect(base.codigo, args.join(' ')).not.toBe(0)
    expect(base.ordenes.join('\n')).not.toMatch(/create|delete/)
  }
})

test('sin sesión no se empieza, y en seco se enseña igual', async () => {
  const local = 'contextos:\n  ensayo: {proveedor: aws, perfil: academy, clase: emulador, region: us-east-1, real: no}\n'
  const casos: Mas[] = [
    { entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } }, { entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=AccessDenied' } }, { sinAws: true },
    { contextos: local, entorno: { DESTINO: 'https://127.0.0.1:9297', AWS_FALSO_FALLA: 'sts get-caller-identity=InvalidClientTokenId' } },
    { contextos: local, entorno: { DESTINO: 'https://fuera.invalid' } }, { contextos: local, entorno: { DESTINO: '' } }, { contextos: 'a: [' },
  ]
  for (const mas of casos) {
    expect((await comparar(['receta', 'vpc-crear', '--si'], mas)).codigo).toBe(1)
    await comparar(['receta', 'vpc-crear', '--en-seco'], mas)
    await comparar(['receta', 'guion', 'vpc-crear'], mas)
  }
  // La ip se pregunta también en seco, y con el emulador: no es una dirección suya.
  await comparar(['receta', 'regla-mi-ip', '--en-seco'], { entorno: { SIN_RED: '1' } })
  expect((await comparar(['receta', 'regla-mi-ip', '--en-seco'], { contextos: local, entorno: { DESTINO: 'https://127.0.0.1:9297' } })).salida).toContain('203.0.113.7/32')
})

test('las opciones que no valen se dicen como en Go', async () => {
  for (const args of [['-x'], ['nadie'], ['rara', '--mal'], ['rara', '-h'], ['rara', '---x'], ['rara', '--valor'], ['rara', '--si=quizá'], ['rara', '--en-seco', '--hasta', 'zz'], ['rara', '--en-seco', '--hasta', 'c'],
    ['rara', '--en-seco', '--variante', 'no'], ['rara', '--en-seco', '--contexto', 'no'], ['rara', '--en-seco', '--region', 'us-west-2'], ['hoja'], ['hoja', 'a', 'b'], ['hoja', 'rara', '--mal'], ['guion'], ['guion', 'nadie'], ['coste-s3', '--en-seco', '--json'],
    ['vpc-crear', '--si', '--valor', 'vpc_cidr=mal'], ['volumen-ampliar', '--si'], ['volumen-ampliar', '--en-seco']]) await comparar(['receta', ...args])
})

test('aún no ejecuta: lo dice antes de lanzar ninguna orden que cree', async () => {
  const r = await lanzar('nubeiro-ts', ['receta', 'vpc-crear', '--si'])
  expect([r.codigo, r.salida]).toEqual([1, ''])
  expect(r.error).toContain('TODAVIA_NO')
  expect(r.ordenes.join('\n')).not.toContain('create')
})
