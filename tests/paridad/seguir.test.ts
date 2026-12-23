import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, correr, cruzar, cuantas, estadoDe, otraCuenta, receta, type Pasada } from './casa'

// Una ejecución que se para y se retoma. Cada caso se hace cuatro veces: la
// empieza Go o TypeScript y la sigue Go o TypeScript. Tienen que coincidir la
// salida, las órdenes y lo que queda guardado: nada se crea dos veces.

const seguir = (...args: string[]): Pasada => ({ args: ['seguir', '1', ...args] })
const limpiar: Pasada = { args: ['limpiar', '1', '--confirmar', '0001'], bin: 'go9' }   // limpiar.test.ts prueba el de TypeScript

test('todas las recetas de serie, paradas por la mitad, siguen igual', async () => {
  const lineas = async (args: string[]) => (await correr('go9', args)).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l))
  const recetas = await lineas(['recetas', '--json'])
  let hechas = 0
  for (const { nombre } of recetas) {
    const pasos = (await lineas(['receta', nombre, '--en-seco', '--json'])).filter(l => l.tipo === 'plan')
    const r = await cruzar(['receta', nombre, '--si', '--hasta', pasos[Math.floor((pasos.length - 1) / 2)].paso], [seguir('--ordenes'), seguir('--json')])
    if (estadoDe(r).estado === 'hecha') hechas++
  }
  expect(recetas.length).toBeGreaterThan(10)
  expect(hechas).toBeGreaterThan(3)
}, 240_000)

const cadena = receta('cadena', `esquema: "\\n  a -> b"
describe: una cadena
valores:
  tipo: { titulo: tipo, defecto: t3.large }
  redes: { titulo: redes, tipo: lista, defecto: [10.0.1.0/24, "10.0.2.0/24"] }
  extra: { titulo: extra, tipo: si_no, defecto: no }
  vacia: { titulo: vacía, defecto: "" }
  nada: { titulo: nada }
  nom: { titulo: nombre, defecto: "{patron:vpc}-{tipo}" }
pasos:
  - { id: vpc, titulo: vpc, explica: Donde va TODO, orden: "aws ec2 create-vpc {etiquetas:vpc:nom}", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }
  - { id: extra, titulo: extra, cuando: extra, orden: "aws ec2 create-security-group --n {nom}", guarda: { g: GroupId }, deshace: "aws ec2 delete-security-group --group-id {g}" }
  - { id: subredes, titulo: subredes, repite: redes, orden: "aws ec2 create-subnet --vpc-id {vpc_id} --cidr-block {elemento}", guarda: { subred_ids: Subnet.SubnetId }, deshace: "aws ec2 delete-subnet --subnet-id {subred_ids}" }
  - { id: monta, titulo: montar, manual: "monta {vpc_id}", sugiere: "sudo mount {subred_ids}" }
  - { id: maq, titulo: máquina, orden: "aws ec2 run-instances --t {tipo} --s {subred_ids}", guarda: { m: "Instances[0].InstanceId" }, deshace: "aws ec2 terminate-instances --instance-ids {m}", si_falla: { NoDeja: { cambia: tipo, dice: prueba otro } } }
`)
const noDeja = aws(`"ec2 run-instances") if [ "$4" = t3.large ]; then ${apunta}echo "An error occurred (NoDeja) when calling the X operation: no" >&2; exit 254; fi;;`)

test('tras parar, a mano y con un fallo: se corrige, termina y se limpia sin crear nada dos veces', async () => {
  for (const forma of [['--ordenes', '--explica'], ['--json'], ['--informe']]) {
    const r = await cruzar(['receta', 'cadena', '--si', '--hasta', 'vpc'], [
      seguir('--hasta', 'vpc'), seguir(...forma), seguir(...forma), seguir('--valor', 'tipo=t3.micro', ...forma), seguir(), { args: ['seguir', '0001', '--json'] }, limpiar, seguir(),
    ], { archivos: cadena, programas: noDeja })
    expect(codigos(r)).toEqual([0, 0, 0, 1, 0, 0, 0, 0, 1])
    expect([cuantas(r, 'create-vpc'), cuantas(r, 'create-subnet'), cuantas(r, 'run-instances')]).toEqual([1, 2, 2])
    expect(r.ordenes.filter(l => /delete|terminate/.test(l)).map(l => l.split(' --profile')[0].split(' ').slice(2).join(' ')))
      .toEqual(['terminate-instances --instance-ids i-0004', 'delete-subnet --subnet-id subnet-0003', 'delete-subnet --subnet-id subnet-0002', 'delete-vpc --vpc-id vpc-0001'])
  }
}, 60_000)

test('al seguir valen una hoja y un sí/no cambiado: lo que se saltó y ahora toca, se hace', async () => {
  const r = await cruzar(['receta', 'cadena', '--si', '--variante', 'v'], [seguir('--hoja', 'hoja.yaml', '--valor', 'extra=sí')], {
    archivos: { ...cadena, 'hoja.yaml': 'tipo: t3.nano\nredes: [10.0.1.0/24, 10.0.2.0/24]\n', '.config/nubeiro/aws/variantes/cadena.yaml': 'v: { tipo: t3.small, vacia: algo }\n' },
    programas: noDeja,
  })
  expect(codigos(r)).toEqual([0, 0])
  expect(estadoDe(r).valores.find((v: { nombre: string }) => v.nombre === 'tipo')).toMatchObject({ dato: { texto: 't3.nano' }, origen: 'tú' })
  expect(estadoDe(r).pasos.map((p: { estado: string }) => p.estado)).toEqual(Array(5).fill('hecho'))
}, 30_000)

// Una pieza de dos pasos por cada red; falla una vez donde diga «falla».
const usaPieza = (guarda: string, ver: string) => ({
  ...receta('usa', `valores: { redes: { titulo: redes, tipo: lista, defecto: [uno, dos, tres] } }
pasos:
  - { id: a, titulo: a, usa: mia, repite: redes, con: { cosa: "{elemento}" }${guarda} }
  - { id: b, titulo: b, orden: "aws ver ${ver}", deshace: "no" }
`),
  '.config/nubeiro/aws/piezas/mia.yaml': `pieza: mia
titulo: mía
valores: { cosa: { titulo: cosa } }
pasos:
  - { id: crea, titulo: crea, orden: "aws ec2 create-vpc --n {cosa}", guarda: { cosa_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {cosa_id}" }
  - { id: pone, titulo: pone, orden: "aws x pone {cosa_id} {cosa}", guarda: { puesta: P }, deshace: "no" }
`,
})
const fallaEn = (falla: string) => aws([['ec2 create-vpc', ''], ['x pone', `echo '{"P":"p"}'; exit 0`]].map(([orden, hace]) =>
  `"${orden}") if [ "$2 $4" = "${falla}" ] && [ ! -e "$HOME/ya" ]; then ${apunta}: > "$HOME/ya"; echo "An error occurred (Espera) when calling the X operation: no" >&2; exit 254; fi; ${hace && apunta + hace};;`).join('\n').replaceAll('; ;;', ';;'))

test('una pieza y una lista a medias siguen por el elemento que faltaba', async () => {
  const r = await cruzar(['receta', 'usa', '--si'], [seguir('--ordenes'), limpiar], { archivos: usaPieza('', '{cosa_id}'), programas: fallaEn('pone dos') })
  expect(codigos(r)).toEqual([1, 0, 0])
  expect([cuantas(r, 'create-vpc'), cuantas(r, 'x pone'), cuantas(r, 'delete-vpc')]).toEqual([3, 4, 3])
}, 30_000)

// Go alpha.9 se cae aquí: escribe en un tramo que leyó sin nada guardado.
test('solo TypeScript: al seguir una lista de piezas, cada elemento guarda lo suyo una vez', async () => {
  for (const [falla, vpcs] of [['create-vpc dos', 4], ['create-vpc tres', 4], ['pone dos', 3], ['pone tres', 3]] as [string, number][]) {
    const r = await correr('nubeiro-ts', ['receta', 'usa', '--si'], { archivos: usaPieza(', guarda: { a_ids: cosa_id }', '{a_ids}'), programas: fallaEn(falla), luego: [seguir()] })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([1, 0])
    expect(cuantas(r, 'create-vpc'), falla).toBe(vpcs)
    expect(cuantas(r, 'aws ver vpc-0001 vpc-0002 vpc-0003 --profile'), falla).toBe(1)
  }
}, 30_000)

test('una espera cortada se retoma sin repetir la orden', async () => {
  const archivos = receta('espera', `pasos:
  - { id: a, titulo: crea, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}", espera: { orden: "aws x estado {vpc_id}", extrae: E, hasta: LISTO, cada: 5ms, guarda: { hora: H } } }
  - { id: b, titulo: sigue, orden: "aws ver {hora}", deshace: "no" }
`)
  const programas = aws(`"x estado") ${apunta}if [ ! -e "$HOME/ya" ]; then : > "$HOME/ya"; echo "An error occurred (ExpiredToken) when calling the X operation: no" >&2; exit 254; fi; echo '{"E":"LISTO","H":"10"}'; exit 0;;`)
  const r = await cruzar(['receta', 'espera', '--si'], [seguir('--ordenes')], { archivos, programas })
  expect(codigos(r)).toEqual([1, 0])
  expect([cuantas(r, 'create-vpc'), cuantas(r, 'aws ver 10')]).toEqual([1, 1])
}, 30_000)

test('si nubeiro muere a mitad, se sigue desde lo apuntado', async () => {
  // La orden mata a quien la lanza, la primera vez: en la segunda subred.
  const muere = aws(`"ec2 create-subnet") if [ "$6" = 10.0.2.0/24 ] && [ ! -e "$HOME/ya" ]; then : > "$HOME/ya"; kill -9 $PPID; exit 1; fi;;`)
  const r = await cruzar(['receta', 'cadena', '--si'], [seguir(), seguir('--valor', 'tipo=t3.micro')], { archivos: cadena, programas: muere })
  expect(codigos(r).slice(1)).toEqual([0, 0])
  expect([cuantas(r, 'create-vpc'), cuantas(r, 'create-subnet')]).toEqual([1, 2])
  expect(estadoDe(r).estado).toBe('hecha')
}, 30_000)

test('sigue con la identidad, el contexto y la región con que se lanzó', async () => {
  const identidades = (mas: string) => ({ '.config/nubeiro/perfil.yaml': `alumno: ana\nregion: us-east-1\netiquetas: { Owner: "{alumno}" }\npatrones: { vpc: "v-{alumno}" }\n${mas}` })
  const dos = identidades('identidades: { bea: { alumno: bea, etiquetas: { Grupo: b } }, cris: { alumno: cris } }\n')
  const conContexto = (actual: string, real = 'no') => ({ '.config/nubeiro/contextos.yaml': `actual: ${actual}\ncontextos:\n  aula: {proveedor: aws, perfil: academy, region: eu-west-1, real: ${real}}\n  otro: {proveedor: aws, perfil: academy, region: us-west-2, real: no}\n` })
  const dueno = receta('dueno', 'pasos:\n  - { id: a, titulo: a, orden: "aws x a", deshace: "no" }\n  - { id: b, titulo: b, orden: "aws x b {patron:vpc} {etiquetas:vpc:c}", deshace: "no" }\n'.replace('pasos:', 'valores: { c: { titulo: c, defecto: "{perfil.alumno}" } }\npasos:'))
  const lanza = ['--identidad', 'bea', 'receta', 'dueno', '--si', '--region', 'us-west-1', '--hasta', 'a']
  const archivos = { ...dueno, ...dos, ...conContexto('aula', 'sí') }
  for (const [pasada, dueña] of [
    [{ ...seguir(), archivos: conContexto('otro', 'sí') }, 'bea'],
    [{ args: ['--identidad', 'cris', 'seguir', '1'] }, 'cris'],
    [{ ...seguir(), archivos: identidades('identidad: cris\nidentidades: { cris: { alumno: cris } }\n') }, 'cris'],     // la suya ya no está
  ] as [Pasada, string][]) {
    const r = await cruzar([...lanza, '--confirmar', 'aula'], [pasada], { archivos })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 0])
    const orden = r.ordenes.find(l => l.startsWith('aws x b'))!
    expect(orden).toContain(`v-${dueña}`)
    expect(orden).toContain('--region us-west-1')
  }
}, 60_000)

test('lo que no se puede seguir se dice y no toca la ejecución', async () => {
  const parar = ['receta', 'cadena', '--si', '--hasta', 'vpc']
  const ruta = '.local/state/nubeiro/ejecuciones/0001/ejecucion.json', suelta = (mas: string) => `{"numero":"0001","receta":"cadena","titulo":"t","proveedor":"aws","contexto":"academy","perfil":"academy","region":"us-east-1","inicio":"2026-12-01T10:00:00Z","estado":"a medias","pasos":null${mas}}`
  for (const [pasada, codigo] of [
    [{ args: ['seguir'] }, 2], [{ args: ['seguir', 'x'] }, 2], [{ args: ['seguir', '7'] }, 1], [seguir('--nada'), 2], [seguir('--valor'), 2], [seguir('--valor', 'x'), 2],
    [seguir('--valor', 'nadie=1'), 2], [seguir('--hasta', 'nadie'), 2], [seguir('--hoja', 'no.yaml'), 2],
    [{ ...seguir(), entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } }, 1],
    [{ ...seguir(), archivos: { [ruta]: '{' } }, 1], [{ ...seguir(), archivos: { [ruta]: '{"pasos":3}' } }, 1],
    [{ ...seguir(), archivos: { [ruta]: suelta(',"receta":"orden-libre"') } }, 1], [{ ...seguir(), archivos: { [ruta]: suelta(',"proveedor":"nube"') } }, 1],
    [{ ...seguir(), archivos: { [ruta]: suelta(',"contexto":"ninguno"') } }, 1], [{ ...seguir(), archivos: { [ruta]: suelta(',"receta":"se-fue"') } }, 1],
    [{ ...seguir(), archivos: receta('cadena', 'valores: { redes: { titulo: redes, tipo: cidr } }\npasos: []\n') }, 1],
  ] as [Pasada, number][]) {
    const r = await cruzar(parar, [pasada], { archivos: cadena })
    expect(codigos(r), JSON.stringify([pasada, r.pasadas[1]])).toEqual([0, codigo])
    expect(cuantas(r, 'create')).toBe(1)
  }
  // Una guardada sin valores ni pasos, y con los campos vacíos que Go omite, se sigue igual.
  const r = await cruzar(parar, [{ ...seguir('--hasta', 'subredes'), archivos: { [ruta]: suelta('') } }], { archivos: cadena })
  expect(codigos(r)).toEqual([0, 0])
}, 90_000)

test('solo TypeScript: en seco no crea, y con un encargo abierto se niega', async () => {
  const parar = ['receta', 'cadena', '--si', '--hasta', 'vpc'], antes = estadoDe(await correr('nubeiro-ts', parar, { archivos: cadena }))
  for (const [pasada, codigo, dice] of [
    [seguir('--en-seco'), 2, 'OPCION_NO_VALE'],
    [{ ...seguir(), archivos: { '.local/state/nubeiro/encargos/a1.json': '{"nombre":"a1"}', '.local/state/nubeiro/encargos/.abierto': 'a1\n' } }, 1, 'TODAVIA_NO'],
  ] as [Pasada, number, string][]) {
    const r = await correr('nubeiro-ts', parar, { archivos: cadena, luego: [pasada] })
    expect(r.pasadas[1].codigo).toBe(codigo)
    expect(r.pasadas[1].error).toContain(dice)
    expect(cuantas(r, 'create')).toBe(1)
    expect(estadoDe(r).pasos).toEqual(antes.pasos)
  }
})

// Dos nubeiro sobre la misma ejecución, que Go permite: haría dos veces lo que falta.
const lenta = receta('lenta', `pasos:
  - { id: a, titulo: a, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {v}" }
  - { id: b, titulo: b, orden: "aws x lenta {v}", deshace: "no" }
`)
const casosLentos = `"x lenta") ${apunta}/bin/sleep 0.6; exit 0;;`
// Un aws que en la orden pedida lanza a la vez otros nubeiro y apunta cómo acaban.
const otroEn = (orden: string, args: string, veces = 1) => aws(`"${orden}") ${apunta}for n in ${Array.from({ length: veces }, (_, i) => i).join(' ')}; do ${process.env.PARIDAD}/nubeiro-ts ${args} > "$HOME/.local/state/nubeiro/otro$n" 2>&1; done; echo '{"Vpc":{"VpcId":"vpc-0001"}}'; exit 0;;`)

test('solo TypeScript: mientras una ejecución está en marcha, nadie más la toca', async () => {
  const parar = ['receta', 'lenta', '--si', '--hasta', 'a']
  // Recién creada, seguida y al limpiarla.
  for (const [orden, luego] of [['ec2 create-vpc', []], ['x lenta', [seguir()]]] as [string, Pasada[]][]) {
    for (const otro of ['seguir 1', 'limpiar 1 --confirmar 0001']) {
      const r = await correr('nubeiro-ts', parar, { archivos: lenta, programas: otroEn(orden, otro), luego })
      expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, ...luego.map(() => 0)])
      expect(r.estado['otro0 644']).toContain('[ERR] :: EN_MARCHA :: ejecución: 1 · reason: ')
      expect([cuantas(r, 'create-vpc'), cuantas(r, 'x lenta'), cuantas(r, 'delete-vpc')]).toEqual([1, luego.length, 0])
    }
  }
}, 30_000)

test('solo TypeScript: de varios a la vez, como mucho uno sigue; los demás lo dicen', async () => {
  for (let vez = 0; vez < 5; vez++) {
    const todos = Array.from({ length: 6 }, (_, i) => `${process.env.PARIDAD}/nubeiro-ts seguir 1 > "$HOME/.local/state/nubeiro/s${i}" 2>&1 &`).join(' ')
    // El primer nubeiro hace de lanzadera: su orden «x todos» los suelta y espera.
    const r = await correr('nubeiro-ts', ['receta', 'lenta', '--si', '--hasta', 'a'], {
      archivos: { ...lenta, ...receta('lanza', 'pasos: [{ id: a, titulo: a, orden: "aws x todos", deshace: "no" }]\n') },
      programas: aws(`${casosLentos}\n"x todos") ${todos} wait; exit 0;;`), luego: [{ args: ['receta', 'lanza', '--si'] }],
    })
    const salidas = Array.from({ length: 6 }, (_, i) => r.estado[`s${i} 644`])
    expect(cuantas(r, 'x lenta'), salidas.join('\n')).toBeLessThanOrEqual(1)
    for (const s of salidas) expect(s).toMatch(/EN_MARCHA|hecha/)
  }
}, 60_000)

test('solo TypeScript: el bloqueo de un nubeiro muerto no estorba y se retira', async () => {
  const mata = aws(`"x lenta") ${apunta}if [ ! -e "$HOME/ya" ]; then : > "$HOME/ya"; kill -9 $PPID; exit 1; fi; ls -A "$HOME/.local/state/nubeiro/ejecuciones/0001" > "$HOME/.local/state/nubeiro/dentro"; exit 0;;`)
  const programas = { ...mata, ls: `#!/bin/sh\nexec ${Bun.which('ls')} "$@"\n` }
  // Uno de otro arranque que tenía un número de proceso que hoy está vivo.
  const ajeno = { [`.local/state/nubeiro/ejecuciones/0001/.en-marcha-${process.pid}-1`]: '' }
  const r = await correr('nubeiro-ts', ['receta', 'lenta', '--si'], { archivos: lenta, programas, luego: [{ ...seguir(), archivos: ajeno }] })
  expect(codigos(r)[1], JSON.stringify(r.pasadas)).toBe(0)
  expect(r.estado['dentro 644'].match(/\.en-marcha-/g)).toHaveLength(1)
}, 30_000)

test('solo TypeScript: no sigue en una cuenta que no es la de la ejecución', async () => {
  const parar = ['receta', 'lenta', '--si', '--hasta', 'a']
  for (const forma of [[], ['--json']]) {
    const r = await correr('nubeiro-ts', parar, { archivos: lenta, programas: aws(otraCuenta), luego: [{ ...seguir(...forma), archivos: { otra: '' } }] })
    expect(r.pasadas[1]).toMatchObject({ codigo: 1, salida: '' })
    expect(r.pasadas[1].error).toContain('[ERR] :: OTRA_CUENTA :: ejecución: 0001 · reason: ')
    expect(r.pasadas[1].error).toMatch(/471200008830.*999900001111/)
    expect(cuantas(r, 'x lenta')).toBe(0)
    expect(estadoDe(r).estado).toBe('a medias')
  }
  // La sesión caduca a mitad y al entrar otra vez resulta que es otra cuenta.
  const sso = aws(`${otraCuenta}
"configure get") if [ "$3" = sso_session ]; then echo aula; exit 0; fi;;
"sso login") ${apunta}: > "$HOME/otra"; exit 0;;
"x lenta") if [ ! -e "$HOME/otra" ]; then ${apunta}echo "An error occurred (ExpiredToken) when calling the X operation: no" >&2; exit 254; fi;;`)
  const r = await correr('nubeiro-ts', ['receta', 'lenta', '--si'], { archivos: lenta, programas: sso })
  expect(r.pasadas[0].codigo).toBe(1)
  expect(r.pasadas[0].error).toContain('OTRA_CUENTA')
  expect([cuantas(r, 'sso login'), cuantas(r, 'x lenta')]).toEqual([1, 1])
}, 30_000)
