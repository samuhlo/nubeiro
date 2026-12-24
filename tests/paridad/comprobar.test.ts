import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, correr, cruzar, cuantas, iguales, piezasRapidas, receta, type Escenario, type Pasada } from './casa'

// Comprobar y el historial, en las dos versiones: qué sale bien, mal, a mano o no
// se puede, qué se pregunta a la nube, el informe y el JSON.

const lineas = async (args: string[]) => (await correr('go9', args)).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l))

test('todas las recetas, variantes y piezas de serie, contra nada montado', async () => {
  const casos = [...(await lineas(['recetas', '--json'])).flatMap(r => [[r.nombre], ...r.variantes.map((v: { nombre: string }) => [r.nombre, '--variante', v.nombre])]), ...(await lineas(['piezas', '--json'])).map(p => [p.nombre]),
    ['coste-s3'], ...['ud2-costes', 'ud2-costes-recuperacion', 'ud2-costes-franquicia'].map(v => ['coste-s3', '--variante', v])]
  const formas = [['--ordenes'], ['--json', '--ordenes'], ['--informe']]
  await Promise.all([0, 1, 2, 3, 4, 5].map(async i => { for (let n = i; n < casos.length; n += 6) await iguales(['comprobar', ...casos[n], ...formas[n % 3]], { archivos: piezasRapidas }) }))
  expect(casos.length).toBeGreaterThan(130)
}, 240_000)

test('lo que montó una ejecución de serie, la comprueben Go o TypeScript', async () => {
  for (const { nombre } of await lineas(['recetas', '--json'])) {
    await cruzar(['receta', nombre, '--si'], [{ args: ['comprobar', '1', '--ordenes', '--informe'] }, { args: ['ejecuciones'] }, { args: ['ejecuciones', '--json'] }], { archivos: piezasRapidas })
  }
}, 240_000)

const variada = receta('variada', `programas: [aws, curl]
valores:
  nom: { titulo: nombre, defecto: "red de {perfil.alumno}" }
  num: { titulo: num, defecto: 3 }
  extra: { titulo: extra, tipo: si_no, defecto: no }
variantes: { una: { num: 4 }, otra: { extra: sí } }
pasos:
  - { id: base, titulo: la de siempre, orden: "aws ec2 describe-vpcs --d", guarda: { base_id: "Vpcs[0].VpcId" }, deshace: "no" }
  - { id: muda, titulo: no se ve, orden: "aws ec2 describe-nada", guarda: { nada_id: Nada.Id }, deshace: "no" }
  - { id: escribe, titulo: escribe, orden: "aws ec2 create-vpc", guarda: { nueva: Vpc.VpcId }, deshace: "no" }
  - { id: img, titulo: la imagen, existe: "aws ec2 describe-images --n {nom}", guarda_si_existe: { otra: "Images[0].Name", img_id: "Images[0].ImageId" }, orden: "aws x" }
  - { id: lista, existe: "aws ec2 describe-lista", orden: "aws x" }
  - { id: vacia, titulo: vacía, region: us-west-2, existe: "aws ec2 describe-vacia", orden: "aws x" }
  - { id: cuelga, titulo: cuelga, existe: "aws ec2 describe-x --v {nada_id} {nada_id} {otro}", orden: "aws x" }
  - { id: falla, titulo: falla, existe: "aws ec2 describe-falla", orden: "aws x" }
  - { id: mano, titulo: a mano, manual: "entra en  {img_id}\\n y {nadie}" }
  - { id: pieza, titulo: pieza, usa: mia, con: { cosa: "{img_id}" }, guarda: { p_id: cosa_id } }
  - { id: pieza2, titulo: pieza dos, usa: mia, region: us-west-1, con: { cosa: "{nada_id}" } }
  - { id: pieza3, titulo: pieza tres, usa: mia, con: { cosa: x, mas: sí } }
  - { id: nopieza, titulo: no hay, usa: nadie }
  - { id: varias, titulo: varias, repite: img_id, existe: "aws ec2 describe-images", orden: "aws x" }
  - { id: salta, titulo: salta, cuando: extra, existe: "aws ec2 describe-images", orden: "aws x" }
comprobaciones:
  - { titulo: contiene, orden: "aws ec2 describe-lista", contiene: "a-{num}" }
  - { titulo: no contiene, orden: "aws ec2 describe-lista", contiene: zz, pista: "mira  {img_id} y {nadie}" }
  - { titulo: es, orden: "aws ec2 describe-lista", extrae: "length(L)", es: 2 }
  - { titulo: es decimal, orden: "aws ec2 describe-lista", extrae: "N", es: 1.5 }
  - { titulo: no es, orden: "aws ec2 describe-lista", extrae: "L[0]", es: "{num}" }
  - { titulo: es verdad, orden: "aws ec2 describe-lista", extrae: "B", es: true }
  - { titulo: no hay, orden: "aws ec2 describe-lista", extrae: "Z", es: null }
  - { titulo: sí hay, orden: "aws ec2 describe-lista", extrae: "L", es: null }
  - { titulo: responde, orden: "aws ec2 describe-lista" }
  - { titulo: enseña, orden: "aws ec2 describe-lista", extrae: "L[?@=='a-{num}'] | [0]" }
  - { titulo: depende, orden: "aws ec2 describe-x {nada_id}" }
  - { titulo: falla, region: us-west-2, orden: "aws ec2 describe-falla" }
  - { titulo: por http, orden: "curl -s http://{img_id}", contiene: "113" }
  - { titulo: usa, usa: mia, con: { cosa: "{img_id}" }, extrae: cosa_id, contiene: vpc }
  - { titulo: usa y no trae, usa: mia, con: { cosa: x }, extrae: nadie, es: null }
  - { titulo: usa y falla, usa: rota, con: {} }
  - { titulo: usa y depende, usa: mia, con: { cosa: "{nada_id}" } }
  - { titulo: usa y no hay, usa: nadie }
  - { titulo: fichero, orden: "aws x {fichero:a.sh}" }
  - { titulo: expresión, orden: "aws ec2 describe-lista", extrae: "L[" }
  - { titulo: total, total: { grupo: a, escenario: b }, es: 3 }
  - { titulo: a mano, manual: "mira {nada_id}  a mano | con barra" }
  - { titulo: solo una, variante: una, orden: "aws ec2 describe-lista" }
  - { titulo: solo extra, cuando: [extra], orden: "aws ec2 describe-lista" }
`, { 'a.sh': 'hola\n' })
const suyas = {
  ...variada,
  '.config/nubeiro/aws/piezas/mia.yaml': `pieza: mia
titulo: mía
valores: { cosa: { titulo: cosa }, mas: { titulo: más, tipo: si_no, defecto: no } }
pasos:
  - { id: crea, titulo: crea, existe: "aws ec2 describe-vpcs --c {cosa}", guarda_si_existe: { cosa_id: "Vpcs[0].VpcId" }, orden: "aws ec2 create-vpc --n {cosa}", guarda: { cosa_id: Vpc.VpcId }, deshace: "aws x {cosa_id}" }
  - { id: lee, titulo: lee, existe: "aws ec2 describe-images --lee {cosa_id}", orden: "aws ec2 describe-images --lee {cosa_id}", guarda_si_existe: { ip: "Images[0].Name" }, guarda: { ip: "Images[0].Name" }, deshace: "no" }
  - { id: mas, titulo: más, cuando: mas, region: eu-west-1, existe: "aws ec2 describe-vacia --m", orden: "aws x", deshace: "aws y" }
`,
  '.config/nubeiro/aws/piezas/rota.yaml': 'pieza: rota\ntitulo: rota\npasos: [{ id: a, titulo: a, orden: "aws ec2 describe-falla", deshace: "no" }]\n',
}
const programas = aws(`"ec2 describe-vpcs") ${apunta}echo '{"Vpcs":[{"VpcId":"vpc-9"}]}'; exit 0;;
"ec2 describe-lista") ${apunta}echo '{"L":["a-3","b"],"N":1.5,"B":true}'; exit 0;;
"ec2 describe-vacia") ${apunta}echo '{"L":[],"M":[]}'; exit 0;;
"ec2 describe-nada") ${apunta}echo '{}'; exit 0;;
"ec2 describe-falla") ${apunta}echo "An error occurred (Nada.NotFound) when calling the X operation: no" >&2; exit 254;;`)

test('cada forma de comprobación, sola y contra una ejecución', async () => {
  const escenario = { archivos: suyas, programas }
  for (const args of [['--ordenes'], ['--json'], ['--json', '--ordenes'], ['--informe'], ['--variante', 'una'], ['--variante', 'otra', '--ordenes'], ['--valor', 'num=2'], ['--region', 'eu-west-1', '--ordenes'], ['--contexto', 'academy']]) {
    const r = await iguales(['comprobar', 'variada', ...args], escenario)
    expect(codigos(r)).toEqual([1])
    expect(cuantas(r, 'create')).toBe(0)
  }
  await cruzar(['receta', 'variada', '--si', '--valor', 'nom=mi red'], [{ args: ['comprobar', '0001', '--ordenes'] }, { args: ['comprobar', '1', '--json'] }], escenario)
  await iguales(['comprobar', 'variada'], { ...escenario, archivos: { ...suyas, '.config/nubeiro/preferencias.yaml': 'ver_ordenes: siempre\n' } })
  await iguales(['comprobar', 'variada'], { ...escenario, entorno: { SIN_RED: '1' } })
}, 240_000)

test('una receta que calcula se comprueba sin nube', async () => {
  for (const mas of [[], ['--json'], ['--informe'], ['--valor', 'b1_salida=5 TB'], ['--valor', 'clases=standard'], ['--valor', 'b1_region=eu-west-1']]) {
    const r = await iguales(['comprobar', 'coste-s3', '--variante', 'ud2-costes', ...mas], { programas: { aws: '' } })
    expect(Object.keys(r.estado).join()).not.toContain('ejecucion.json')
  }
}, 240_000)

test('lo que no se puede comprobar se dice', async () => {
  const ruta = '.local/state/nubeiro/ejecuciones/0001/ejecucion.json', suelta = (mas: string) => ({ [ruta]: `{"numero":"0001","receta":"variada","titulo":"t","proveedor":"aws","contexto":"academy","region":"us-east-1","estado":"a medias","inicio":"2026-12-01T10:00:00Z"${mas}}` })
  for (const [args, mas = {}] of [
    [[]], [['nadie']], [['--nada']], [['variada', '--variante', 'nadie']], [['variada', '--valor', 'x']], [['variada', '--valor', 'nadie=1']], [['variada', '--hoja', 'no.yaml']], [['7']], [['variada', '--contexto', 'nadie']],
    [['variada'], { entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } }], [['1'], { archivos: { ...suyas, ...suelta('') } }], [['1'], { archivos: suelta('') }],
    [['1'], { archivos: { ...suyas, ...suelta(',"proveedor":"nube"') } }], [['1'], { archivos: { ...suyas, ...suelta(',"contexto":"nadie"') } }], [['1'], { archivos: { ...suyas, ...suelta(',"valores":[{"nombre":"extra","dato":{"texto":"quizá"},"origen":"tú"}]') } }],
  ] as [string[], Escenario?][]) await iguales(['comprobar', ...args], { archivos: suyas, programas, ...mas })
}, 240_000)

test('en el emulador, comprobar no lanza lo que saldría de este equipo', async () => {
  const contextos = { '.config/nubeiro/contextos.yaml': 'actual: ensayo\ncontextos:\n  ensayo: {proveedor: aws, perfil: academy, clase: emulador, region: us-east-1, real: no}\n' }
  const local = aws(`"configure get") if [ "$3" = endpoint_url ]; then ${apunta}echo https://127.0.0.1:9297; exit 0; fi;;`)
  const pieza = { '.config/nubeiro/aws/piezas/fuera.yaml': 'pieza: fuera\ntitulo: f\nprogramas: [curl]\npasos: [{ id: a, titulo: a, orden: "curl http://x", deshace: "no" }]\n' }
  const archivos = { ...contextos, ...pieza, ...receta('una', 'programas: [aws, curl]\npasos: []\ncomprobaciones:\n  - { titulo: web, orden: "curl http://x", contiene: a }\n  - { titulo: pieza, usa: fuera }\n  - { titulo: nube, orden: "aws ec2 describe-vpcs" }\n') }
  const r = await iguales(['comprobar', 'una', '--ordenes'], { archivos, programas: local })
  expect(r.ordenes.join('\n')).not.toMatch(/^curl/m)
}, 240_000)

test('el historial, con encargos, estados y fechas', async () => {
  const una = (n: string, mas: string) => ({ [`.local/state/nubeiro/ejecuciones/${n}/ejecucion.json`]: `{"numero":"${n}","receta":"x","titulo":"la ${n}","contexto":"aula","region":"us-east-1","pasos":[{"id":"a","estado":"hecho"},{"id":"b","estado":"a mano"},{"id":"c","estado":"saltado"}],${mas}}` })
  const archivos = {
    ...una('0001', '"estado":"hecha","inicio":"2026-11-30T23:30:00.123+01:00"'), ...una('0002', '"estado":"limpiada","inicio":"2026-12-01T10:00:00Z","encargo":"a1"'), ...una('0011', '"estado":"a medias","inicio":"2025-01-02T03:04:05-05:00","encargo":"un encargo"'),
    '.local/state/nubeiro/ejecuciones/0012/ejecucion.json': '{', '.local/state/nubeiro/ejecuciones/nota/x': '',
  }
  for (const args of [[], ['--json'], ['x'], ['--nada']]) for (const datos of [archivos, {}] as Record<string, string>[]) await iguales(['ejecuciones', ...args], { archivos: datos, entorno: { TZ: 'Europe/Madrid' } })
}, 240_000)

test('solo TypeScript: tras un borrado a medias no se sigue, porque daría por hecho lo borrado', async () => {
  const red = receta('red', `pasos:
  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --v {v}" }
  - { id: sub, titulo: sub, orden: "aws ec2 create-subnet", guarda: { s: Subnet.SubnetId }, deshace: "aws ec2 delete-subnet --s {s}" }
  - { id: maq, titulo: maq, orden: "aws x maquina {s}", deshace: "no" }
`)
  const falla = aws(['ec2 delete-vpc', 'x maquina'].map((o, i) => `"${o}") if [ ! -e "$HOME/ya${i}" ]; then : > "$HOME/ya${i}"; ${apunta}echo "An error occurred (Denied) when calling the X operation: no" >&2; exit 254; fi;;`).join('\n'))
  const luego = (bin: string): Pasada[] => [{ args: ['limpiar', '1', '--confirmar', '0001'], bin }, { args: ['seguir', '1'], bin }, { args: ['limpiar', '1', '--confirmar', '0001'], bin }]
  // Go la da por «hecha» con la subred ya borrada.
  const go = await correr('go9', ['receta', 'red', '--si'], { archivos: red, programas: falla, luego: luego('go9') })
  expect([codigos(go), cuantas(go, 'create-subnet')]).toEqual([[1, 1, 0, 0], 1])
  const ts = await correr('nubeiro-ts', ['receta', 'red', '--si'], { archivos: red, programas: falla, luego: luego('nubeiro-ts') })
  expect(codigos(ts), JSON.stringify(ts.pasadas)).toEqual([1, 1, 1, 0])
  expect(ts.pasadas[2].error).toContain('A_MEDIO_LIMPIAR')
  expect(cuantas(ts, 'x maquina')).toBe(1)
}, 240_000)
