import { expect, test } from 'bun:test'
import { chmodSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { correr, iguales, type Escenario } from './casa'

// Ejecuta recetas de verdad contra programas de mentira. Cada caso compara la
// salida, las órdenes en el orden en que salen, ejecucion.json, ordenes.sh, los
// ficheros que se escriben y todos los permisos.

const listar = async (orden: string) => (await correr('go9', [orden, '--json'])).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l) as { nombre: string; variantes?: { nombre: string }[] })

// Un aws que contesta lo que diga cada guion y deja lo demás al doble de siempre.
const aws = (casos: string) => ({
  aws: `#!/bin/sh\ncase "$1 $2" in\n${casos}\nesac\nexec ${JSON.stringify(import.meta.dir + '/../aws-falso/aws')} "$@"\n`,
})
const apunta = 'echo "aws $*" >> "$HOME/ordenes.log"; '
// Un error como los escribe AWS CLI. El del doble no nombra la operación y sale sin código.
const conError = (orden: string, codigo: string) => aws(`"${orden}") ${apunta}echo "An error occurred (${codigo}) when calling the X operation: no" >&2; exit 254;;`)

function receta(nombre: string, texto: string, mas: Record<string, string> = {}): Record<string, string> {
  const dir = `.config/nubeiro/aws/recetas/${nombre}`
  return { [`${dir}/receta.yaml`]: `receta: ${nombre}\ntitulo: receta ${nombre}\n${texto}`, ...Object.fromEntries(Object.entries(mas).map(([k, v]) => [`${dir}/${k}`, v])) }
}

// Las piezas de serie como propias, con las esperas de minutos en milisegundos.
const dirPiezas = join(import.meta.dir, '../../catalogo/aws/piezas')
const piezasRapidas = Object.fromEntries(readdirSync(dirPiezas).filter(f => statSync(join(dirPiezas, f)).isFile())
  .map(f => [`.config/nubeiro/aws/piezas/${f}`, readFileSync(join(dirPiezas, f), 'utf8').replace(/\bcada: *\w+/g, 'cada: 2ms').replace(/\bmaximo: *\w+/g, 'maximo: 5ms')]))

const estadoDe = (r: Awaited<ReturnType<typeof correr>>, n = '0001') => JSON.parse(r.estado[`ejecuciones/${n}/ejecucion.json 600`])

test('todas las recetas, variantes y piezas hacen lo mismo que en Go', async () => {
  const casos = [
    ...(await listar('recetas')).flatMap(r => [[r.nombre], ...r.variantes!.map(v => [r.nombre, '--variante', v.nombre])]), ...(await listar('piezas')).map(p => [p.nombre]),
  ]
  expect(casos.length).toBeGreaterThan(130)
  let hechas = 0
  const formas = [['--ordenes', '--explica'], ['--json'], ['--informe']]
  await Promise.all(Array.from({ length: 6 }, async (_, i) => {
    for (let n = i; n < casos.length; n += 6) {
      const args = ['receta', ...casos[n], '--si', ...formas[n % 3]]
      let [{ codigo, error }] = (await iguales(args)).pasadas
      // A una pieza suelta se le dan los recursos que echa en falta.
      const faltan = [...error.matchAll(/FALTA_VALOR :: valor: (\S+)/g)].flatMap(([, k]) => ['--valor', `${k}=dado-${k}`])
      if (faltan.length) [{ codigo, error }] = (await iguales([...args, ...faltan], { archivos: piezasRapidas })).pasadas
      expect(error, args.join(' ')).toBe('')
      if (!codigo) hechas++
    }
  }))
  expect(hechas).toBeGreaterThan(80)
}, 240_000)

const cadena = receta('cadena', `programas: [aws, cat]
describe: |
  Una cadena de
  pasos.
esquema: "\\n  a -> b"
valores:
  nom: { titulo: nombre, defecto: "red de {perfil.alumno}" }
  redes: { titulo: redes, tipo: lista, defecto: [10.0.1.0/24, 10.0.2.0/24] }
  extra: { titulo: extra, tipo: si_no, defecto: no }
  copia: { titulo: copia, tipo: carpeta, crea: sí, defecto: "~/copias/hoy" }
  vacia: { titulo: vacía, defecto: "" }
  nada: { titulo: nada }
pasos:
  - { id: vpc, titulo: vpc, explica: Donde va TODO, orden: "aws ec2 create-vpc --cidr-block 10.0.0.0/16 {etiquetas:vpc:nom}", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }
  - { id: subredes, titulo: subredes, repite: redes, orden: "aws ec2 create-subnet --vpc-id {vpc_id} --cidr-block {elemento}", guarda: { subred_ids: Subnet.SubnetId }, deshace: ["aws ec2 delete-subnet --subnet-id {subred_ids}", { orden: "aws ec2 describe-network-interfaces --subnet {subred_ids}", extrae: "length(NetworkInterfaces)", hasta: "0", falla_si: "no {extra}", cada: 1m5s, maximo: 5m }] }
  - { id: extra, titulo: extra, cuando: extra, orden: "aws ec2 create-vpc" }
  - { id: maquinas, titulo: máquinas, repite: subred_ids, region: us-west-2, orden: "aws ec2 run-instances --subnet {elemento} --user-data {fichero:a.sh}", opciones: { extra: --no, "no extra": "--si '{nom}'" }, espera: "aws ec2 wait instance-running", guarda: { maquina_id: "Instances[0].InstanceId", entera: "Instances[0]" }, deshace: "no" }
  - { id: mira, titulo: mira, existe: "aws ec2 describe-vpcs", orden: "aws  ec2 describe-vpcs", guarda: { cual: "Vpcs[?VpcId!='{vpc_id}'].VpcId" }, guarda_si_existe: { cual: "Vpcs[?VpcId!='{vpc_id}'].VpcId" } }
  - { id: ya, titulo: ya estaba, existe: "aws ec2 describe-images", guarda_si_existe: { imagen: "Images[0].ImageId", disco: "Images[0].BlockDeviceMappings[0].Ebs.VolumeSize" }, orden: "aws ec2 create-image" }
  - { id: lee, titulo: "lee <esto> & más", orden: "cat {fichero:a.sh}", deshace: "no" }
  - { id: nada, titulo: no trae nada, orden: "aws ec2 describe-nada", guarda: { nada_id: Nada.Id }, deshace: "no" }
  - { id: disco, titulo: disco, orden: "aws ec2 describe-images --n {disco} --e '{entera}'", guarda: { listas: "Images[].BlockDeviceMappings[].Ebs.VolumeSize", si: "\`true\`" } }
`, { 'a.sh': '#!/bin/bash\necho "{nom}" ${HOME} {vpc_id}\n' })
const conCat = { cat: '#!/bin/sh\necho "cat $*" >> "$HOME/ordenes.log"\nwhile read -r l; do echo "$l"; done < "$1"\n' }

test('lo que guarda un paso llega a los siguientes, y se apunta cómo se borra', async () => {
  for (const args of [['--ordenes', '--explica', '--informe'], ['--json'], ['--valor', 'extra=sí', '--valor', 'redes=10.0.7.0/24', '--valor', "nom=a 'b' <c>"], ['--hasta', 'subredes'], ['--hasta', 'disco', '--json'], ['--hasta', 'vpc', '--json']]) {
    const r = await iguales(['receta', 'cadena', '--si', ...args], { archivos: cadena, programas: conCat })
    expect(r.pasadas[0].codigo, r.pasadas[0].salida).toBe(0)
  }
  expect((await iguales(['receta', 'cadena', '--si', '--valor', 'redes='], { archivos: cadena, programas: conCat })).pasadas[0].codigo).toBe(1)
  const { pasos, guardados } = estadoDe(await correr('nubeiro-ts', ['receta', 'cadena', '--si'], { archivos: cadena, programas: conCat }))
  expect(guardados.subred_ids).toEqual(['subnet-0002', 'subnet-0003'])
  expect(pasos[1].tramos[1].deshacer[0].preguntas['1'].cada).toBe(65e9)
  expect(pasos[3].region).toBe('us-west-2')
}, 30_000)

test('Go sigue y limpia lo que TypeScript deja a medias', async () => {
  const luego = [{ args: ['seguir', '1'], bin: 'go9' }, { args: ['limpiar', '1', '--confirmar', '0001'], bin: 'go9' }]
  for (const [args, mas] of [
    [['--hasta', 'subredes'], {}],
    [[], { entorno: { AWS_FALSO_FALLA: 'ec2 run-instances=Unsupported' } }],
    [[], {}],
  ] as [string[], Escenario][]) {
    const r = await iguales(['receta', 'cadena', '--si', ...args], { archivos: cadena, programas: conCat, luego: luego.map(l => ({ ...l, entorno: {} })), ...mas })
    expect(r.pasadas.slice(1).map(p => p.codigo), JSON.stringify(r.pasadas)).toEqual([0, 0])
    expect(estadoDe(r).estado).toBe('limpiada')
    expect(r.ordenes.filter(l => l.includes('create-vpc'))).toHaveLength(1)
  }
}, 30_000)

test('una pieza recibe su con, sus etiquetas y renombra lo que guarda', async () => {
  const archivos = {
    ...receta('usa', `etiquetas: { proyecto: "{proyecto}", vacia: "" }
valores:
  proyecto: { titulo: proyecto, defecto: tienda }
  redes: { titulo: redes, tipo: lista, defecto: [uno, dos] }
  a_cidr: { titulo: cidr, tipo: cidr, defecto: 10.0.0.0/16 }
pasos:
  - { id: a, titulo: a, usa: mia, con: { cosa_id: "{proyecto}", red: "{a_cidr}" }, guarda: { a_id: cosa_id, a_otra: otra_id }, etiquetas: { papel: "uno {a_cidr}" } }
  - { id: b, titulo: b, usa: mia, repite: redes, region: us-west-2, con: { cosa_id: "{elemento}", con_mas: sí, lista: [x, "{elemento}"] }, guarda: { b_ids: cosa_id } }
  - { id: c, titulo: c, usa: mia, con: { cosa_id: "{a_id}", falta: "{no_esta}" } }
  - { id: d, titulo: d, orden: "aws ver {a_id} {b_ids} {a_otra} {cosa_id}", deshace: "no" }
`),
    '.config/nubeiro/aws/piezas/mia.yaml': `pieza: mia
titulo: una pieza
valores:
  cosa_id: { titulo: cosa, defecto: "{cuenta}-{region}" }
  red: { titulo: red, tipo: cidr, defecto: 10.9.0.0/16 }
  con_mas: { titulo: más, tipo: si_no, defecto: no }
  falta: { titulo: falta, cuando: con_mas }
  lista: { titulo: lista, tipo: lista, defecto: [a, b] }
pasos:
  - { id: uno, titulo: primero, orden: "aws ec2 create-vpc --cidr {red} --n {cosa_id} --l {lista} {etiquetas:vpc:cosa_id}", guarda: { cosa_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {cosa_id}", si_falla: { Limite: { cambia: red, dice: ya hay demasiadas }, Otro: { cambia: con_mas } } }
  - { id: dos, titulo: segundo, cuando: con_mas, region: eu-west-1, orden: "aws ec2 create-subnet --v {cosa_id}", guarda: { otra_id: Subnet.SubnetId }, deshace: "no" }
  - { id: tres, titulo: tercero, cuando: no con_mas, orden: "aws ec2 create-security-group --v {cosa_id} --r {region}", guarda: { otra_id: GroupId }, deshace: "no" }
`,
  }
  for (const forma of ['--ordenes', '--json']) {
    expect((await iguales(['receta', 'usa', '--si', forma], { archivos })).pasadas[0].codigo).toBe(0)
    // El arreglo nombra el valor de la receta, no el de la pieza.
    for (const codigo of ['Limite', 'Otro', 'Nadie']) {
      const r = await iguales(['receta', 'usa', '--si', forma], { archivos, programas: conError('ec2 create-vpc', codigo) })
      expect(r.pasadas[0].codigo).toBe(1)
      if (codigo === 'Limite') expect(estadoDe(r).pasos[0].tramos[0].error.arreglo.cambia).toBe('a_cidr')
    }
    await iguales(['receta', 'usa', '--si', forma], { archivos, programas: conError('ec2 create-subnet', 'Nadie') })
    await iguales(['receta', 'usa', '--si', forma, '--valor', 'a_cidr=10.0.0.0/8', '--valor', 'redes=solo'], { archivos })
  }
}, 30_000)

test('las esperas preguntan hasta la respuesta, fallan o se agotan', async () => {
  const espera = (mas: string) => receta('espera', `valores: { fin: { titulo: fin, defecto: LISTO }, corta: { titulo: corta, defecto: s } }
pasos:
  - { id: a, titulo: crea, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}", espera: { orden: "aws x estado {vpc_id}", extrae: "E[?a=='{fin}'||a!='z'].b | [0]", hasta: "{fin}", falla_si: MAL, dice: Dice, guarda: { hora: Hora, nada: Nada }, ${mas} } }
  - { id: b, titulo: sigue, orden: "aws ver {hora}", guarda: { v: V }, deshace: "no" }
`)
  // Cada pregunta gasta una línea de «respuestas».
  const programas = aws(`"x estado") ${apunta}read -r r < "$HOME/respuestas"; n=0; while IFS= read -r l; do n=$((n+1)); [ $n = 1 ] || echo "$l"; done < "$HOME/respuestas" > "$HOME/resto"; while IFS= read -r l; do echo "$l"; done < "$HOME/resto" > "$HOME/respuestas"
  case "$r" in "!"*) echo "An error occurred (\${r#!}) when calling the X operation: no" >&2; exit 254;; esac; echo "$r"; exit 0;;`)
  const r = (e: string, mas = '') => `{"E":[{"a":"y","b":"${e}"}],"Hora":12.5${mas}}`
  for (const [mas, respuestas, codigo] of [
    ['cada: 10ms', [r('NO'), '!VpcNotFound', r('YA'), r('LISTO')], 0], ['cada: 10ms', [r('LISTO')], 0], ['cada: 10ms', [r('NO'), r('MAL', ',"Dice":"\\n se rompió\\nal final \\n"')], 1], ['cada: 10ms', [r('MAL')], 1],
    ['cada: 10ms', [r('NO'), '!AccessDenied'], 1], ['cada: 10ms', [r('NO'), '!ExpiredToken'], 1], ['cada: 10ms, maximo: 25ms', [r('NO'), r('NO'), r('CASI')], 1], ['cada: 2s, maximo: 1s', ['[]'], 1],
  ] as [string, string[], number][]) {
    for (const forma of ['--ordenes', '--json']) {
      const hecha = await iguales(['receta', 'espera', '--si', forma], { programas, archivos: { ...espera(mas), respuestas: respuestas.join('\n') + '\n' } })
      expect(hecha.pasadas[0].codigo, respuestas.join()).toBe(codigo)
    }
  }
}, 30_000)

test('un dato secreto va a su fichero y no sale en ningún otro sitio', async () => {
  const archivos = receta('clave', `programas: [aws, docker]
valores: { nom: { titulo: nombre, defecto: mia } }
pasos:
  - { id: a, titulo: clave, orden: "aws ec2 create-key-pair", guarda_en_fichero: { ruta: "~/claves/{nom}.pem", extrae: KeyMaterial }, guarda: { huella: KeyFingerprint }, deshace: "aws ec2 delete-key-pair" , si_falla: { FICHERO_EXISTE: { cambia: nom, dice: "ya tienes una" } } }
  - { id: b, titulo: entrar, entrada: "aws ecr get-login-password", orden: "docker login --password-stdin", deshace: "no" }
`)
  const programas = aws(`"ec2 create-key-pair") ${apunta}echo '{"KeyMaterial":"-----SECRETO-----\\nx","KeyFingerprint":"aa:bb"}'; exit 0;;`)
  const bien = await iguales(['receta', 'clave', '--si', '--ordenes'], { archivos, programas })
  expect(bien.claves).toEqual({ 'mia.pem 600': '-----SECRETO-----\nx\n' })
  expect(bien.ordenes).toContain('entrada aws-falso-no-es-una-contraseña')
  expect(JSON.stringify([bien.pasadas, bien.estado])).not.toMatch(/SECRETO|no-es-una/)
  // Lo que ya existe no se pisa ni se lanza la orden, y vacío no se escribe.
  const hay = await iguales(['receta', 'clave', '--si'], { programas, archivos: { ...archivos, 'claves/mia.pem': 'antes\n' } })
  expect([hay.pasadas[0].codigo, Object.values(hay.claves), hay.ordenes.join().includes('create-key-pair')]).toEqual([1, ['antes\n'], false])
  expect((await iguales(['receta', 'clave', '--si'], { archivos })).claves).toEqual({})
  // Un docker que repite por error lo que recibe no lo deja apuntado.
  const chiva = await iguales(['receta', 'clave', '--si', '--ordenes'], { archivos, programas: { ...programas, docker: '#!/bin/sh\nread -r x\necho "mal: $x" >&2\nexit 1\n' } })
  expect(chiva.pasadas[0].codigo).toBe(1)
  expect(JSON.stringify([chiva.pasadas, chiva.estado])).not.toContain('no-es-una')
}, 30_000)

test('un paso a mano para, y otros fallos dicen por qué', async () => {
  const paso = (p: string, mas = '') => receta('uno', `${mas}pasos:\n  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }\n  - { id: x, titulo: equis, ${p} }\n  - { id: fin, titulo: fin, orden: "aws fin", deshace: "no" }\n`)
  for (const [p, mas, codigo] of [
    ['manual: "monta  el disco\\n en {vpc_id}", sugiere: "sudo mount {vpc_id}"', '', 0], ['manual: a mano', '', 0], ['manual: "{nadie}"', '', 1], ['manual: x, sugiere: "{nadie}"', '', 1],
    ['orden: "aws {nadie}"', '', 1], ['orden: "docker ps"', '', 1], ['orden: "aws \'mal"', '', 1], ['region: "{nadie}", orden: aws x', '', 1], ['repite: nadie, orden: aws x', '', 1], ['usa: nadie', '', 1],
    ['existe: "aws {nadie}", orden: aws x', '', 1], ['etiquetas: { a: "{nadie}" }, orden: aws x', '', 1], ['orden: aws x, deshace: "aws {nadie}"', '', 1], ['orden: aws x, espera: { orden: aws y, extrae: a, hasta: "{nadie}" }', '', 1],
    ['orden: "aws {fichero:no.sh}"', '', 1], ['repite: vpc_id, orden: "aws x {elemento}", deshace: "no"', '', 0], ['orden: "aws x {mi_ip}", deshace: "no"', '', 0],
    ['orden: "nadie x", deshace: "no"', 'programas: [aws, nadie]\n', 1], ['orden: "docker x", deshace: "no"', 'programas: [aws, docker]\n', 0], ['orden: "docker x"', 'programas: [docker]\n', 1],
  ] as [string, string, number][]) {
    for (const forma of ['--ordenes', '--json']) {
      const r = await iguales(['receta', 'uno', '--si', forma], { archivos: paso(p, mas) })
      expect(r.pasadas[0].codigo, p + r.pasadas[0].salida).toBe(codigo)
    }
  }
  await iguales(['receta', 'uno', '--si'], { archivos: paso('orden: "aws x {mi_ip}"'), entorno: { SIN_RED: '1' } })
  await iguales(['receta', 'uno', '--si'], { archivos: paso('orden: "docker x"', 'programas: [aws, docker]\n'), programas: { docker: '#!/bin/sh\nexit 3\n' } })
  await iguales(['receta', 'uno', '--si'], { archivos: paso('orden: "docker x"', 'programas: [aws, docker]\n'), programas: { docker: '#!/bin/sh\necho; echo " se cayó " >&2; echo dos >&2; exit 1\n' } })
  await iguales(['receta', 'uno', '--si'], { archivos: { ...paso('orden: aws x', 'valores: { c: { titulo: c, tipo: carpeta, crea: sí, defecto: "~/f/x" } }\n'), f: 'fichero' } })
}, 60_000)

test('si no se puede apuntar lo hecho, para y no lo cuenta como un fallo del paso', async () => {
  const archivos = receta('una', 'pasos:\n  - { id: a, titulo: uno, orden: "aws x cierra", deshace: "no" }\n  - { id: b, titulo: dos, orden: "aws ec2 create-vpc", deshace: "no" }\n')
  const programas = aws(`"x cierra") ${apunta}/bin/chmod 500 "$HOME/.local/state/nubeiro/ejecuciones/0001"; exit 0;;`)
  const [base, nueva] = await Promise.all(['go9', 'nubeiro-ts'].map(async bin => {
    const { pasadas: [{ codigo, salida }], ordenes } = await correr(bin, ['receta', 'una', '--si'], { archivos, programas })
    return { codigo, salida: salida.replace(/\.ejecucion-\d+|ejecucion\.json(?=:)/, 'ARCHIVO'), ordenes }
  }))
  expect(nueva).toEqual(base)
  expect(base.salida).toContain('EJECUCION_FALLA')
  expect(base.ordenes.join()).not.toContain('create-vpc')
}, 30_000)

test('cada ejecución lleva su número, su contexto y quién la lanzó', async () => {
  const vacia = { '.local/state/nubeiro/ejecuciones/0041/x': '', '.local/state/nubeiro/ejecuciones/nota/x': '', '.local/state/nubeiro/ejecuciones/0099': 'no es una carpeta' }
  const archivos = { ...vacia, '.config/nubeiro/contextos.yaml': 'actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: academy, region: eu-west-1, real: sí}\n' }
  const r = await iguales(['receta', 'vpc-crear', '--si', '--confirmar', 'aula'], { archivos, luego: [{ args: ['receta', 'vpc-crear', '--si', '--region', 'us-west-2'], entorno: {} }] })
  expect(r.pasadas.map(p => p.codigo)).toEqual([0, 1])
  expect(estadoDe(r, '0042')).toMatchObject({ contexto: 'aula', perfil: 'academy', region: 'eu-west-1', cuenta: '471200008830', identidad: 'ana' })
  const otra = '.config/nubeiro/perfil.yaml'
  await iguales(['--identidad', 'bea', 'receta', 'vpc-crear', '--si'], { archivos: { [otra]: 'alumno: ana\nregion: us-east-1\npatrones: { vpc: "v-{alumno}" }\nidentidades: { bea: { alumno: bea, etiquetas: { Owner: bea } } }\n' } })
  // Preguntando, con lo escrito y el sí de la confirmación.
  const escrita = await iguales(['receta', 'vpc-crear'], { entrada: 'mi red\n\ns\n' })
  expect(escrita.pasadas[0].codigo, escrita.pasadas[0].salida).toBe(0)
  await iguales(['receta', 'vpc-crear', '--si'], { archivos: { '.config/nubeiro/preferencias.yaml': 'ver_ordenes: siempre\n' } })
}, 30_000)

test('si la sesión caduca a mitad, sin terminal dice cómo seguir', async () => {
  for (const forma of ['--ordenes', '--json']) {
    const r = await iguales(['receta', 'vpc-crear', '--si', forma], { programas: conError('ec2 create-vpc', 'ExpiredToken') })
    expect(r.pasadas[0].salida).toContain('conéctate con «nubeiro conectar academy» y sigue')
    expect(estadoDe(r).pasos[0].tramos[0].error.caducada).toBe(true)
  }
  // Con SSO vuelve a entrar y repite la misma orden.
  const programas = aws(`"configure get") if [ "$3" = sso_session ]; then echo aula; exit 0; fi;;
"sso login") ${apunta}: > "$HOME/dentro"; exit 0;;
"ec2 create-vpc") if [ ! -e "$HOME/dentro" ]; then ${apunta}echo "An error occurred (ExpiredToken) when calling the X operation: no" >&2; exit 254; fi;;`)
  const sso = await iguales(['receta', 'vpc-crear', '--si'], { programas })
  expect(sso.pasadas[0].codigo, JSON.stringify(sso.pasadas)).toBe(0)
  expect(sso.ordenes.filter(l => l.includes('create-vpc'))).toHaveLength(2)
}, 30_000)

// En una terminal, la sesión que caduca a mitad se arregla pegando otra.
async function pegarAMitad(bin: string) {
  const casa = mkdtempSync(join(tmpdir(), 'pegar-')), dir = join(casa, 'bin')
  const tmux = (...args: string[]) => Bun.spawnSync(['tmux', '-S', join(casa, 's'), '-f', '/dev/null', ...args], { cwd: casa, env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' } }).stdout.toString()
  const ver = () => tmux('capture-pane', '-p').split('\n').map(l => l.trimEnd()).filter(Boolean).join('\n').replaceAll(casa, 'CASA')
  async function hasta(texto: string) {
    for (const fin = Date.now() + 8000; !ver().includes(texto);) {
      if (Date.now() > fin) throw new Error(`${bin}: no sale «${texto}»\n${ver()}`)
      await Bun.sleep(40)
    }
  }
  try {
    for (const d of [dir, join(casa, '.config/nubeiro')]) mkdirSync(d, { recursive: true })
    writeFileSync(join(casa, '.config/nubeiro/contextos.yaml'), 'actual: lab\ncontextos:\n  lab: {proveedor: aws, perfil: academy, clase: learner-lab, region: us-east-1, real: no}\n')
    writeFileSync(join(dir, 'aws'), aws(`"configure set") : > "$HOME/dentro"; ${apunta}exit 0;;
"ec2 create-vpc") if [ ! -e "$HOME/dentro" ]; then ${apunta}echo "An error occurred (ExpiredToken) when calling the X operation: no" >&2; exit 254; fi;;`).aws)
    chmodSync(join(dir, 'aws'), 0o755)
    symlinkSync(Bun.which('python3')!, join(dir, 'python3'))
    tmux('new-session', '-d', '-x', '150', '-y', '45', `PATH="$PWD/bin" AWS_FALSO_DIR="$PWD" ${join(process.env.PARIDAD!, bin)} receta vpc-crear; echo "codigo $?"; exec /bin/sh`)
    for (const [espera, ...teclas] of [['nombre [', 'Enter'], ['cidr [', 'Enter'], ['¿crear?', 's', 'Enter'], ['enter dos veces', '[default]', 'Enter'], ['│ [default]', 'aws_access_key_id=ASIAFALSA1234', 'Enter'],
      ['id=ASIA·', 'aws_secret_access_key=falsafalsa', 'Enter'], ['access_key=·', 'aws_session_token=falsofalso', 'Enter'], ['token=·', 'Enter'], ['codigo 0']]) {
      await hasta(espera)
      if (teclas.length) tmux('send-keys', ...teclas)
    }
    return { pantalla: ver().split('codigo 0')[0], ordenes: readFileSync(join(casa, 'ordenes.log'), 'utf8').split('\n').filter(l => !l.includes('configure get')) }
  } finally { tmux('kill-server'); rmSync(casa, { recursive: true, force: true }) }
}

test('si la sesión caduca a mitad, en una terminal se pega otra y sigue sola', async () => {
  const [base, nueva] = await Promise.all(['go9', 'nubeiro-ts'].map(pegarAMitad))
  expect(nueva).toEqual(base)
  expect(base.ordenes.filter(l => l.includes('create-vpc'))).toHaveLength(2)
  expect(nueva.pantalla).not.toContain('falsa')
}, 30_000)

test('en el emulador no sale nada hacia fuera', async () => {
  const contextos = { '.config/nubeiro/contextos.yaml': 'actual: ensayo\ncontextos:\n  ensayo: {proveedor: aws, perfil: academy, clase: emulador, region: us-east-1, real: no}\n' }
  const destino = (url: string) => aws(`"configure get") if [ "$3" = endpoint_url ]; then ${apunta}echo ${url}; exit 0; fi;;`)
  const local = destino('https://127.0.0.1:9297')
  const pasos = (orden: string) => ({ ...contextos, ...receta('uno', `programas: [aws, curl, docker, cat]\npasos:\n  - { id: a, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "no" }\n  - { id: b, titulo: fuera, orden: "${orden}", deshace: "no" }\n`, { 'a.sh': 'hola\n' }) })
  for (const [orden, codigo] of [['curl http://x', 1], ['docker push x', 1], ['cat {fichero:a.sh}', 0], ['aws ec2 describe-vpcs', 0]] as [string, number][]) {
    for (const forma of ['--ordenes', '--json']) {
      const r = await iguales(['receta', 'uno', '--si', forma], { archivos: pasos(orden), programas: { ...local, ...conCat } })
      expect(r.pasadas[0].codigo, orden + r.pasadas[0].salida).toBe(codigo)
      if (codigo) expect(r.ordenes.join('\n')).not.toMatch(/^(curl|docker)/m)
    }
  }
  // Lo que Go sí deja salir: cambiar el perfil, otro destino en la orden y otra ruta del programa.
  for (const orden of ['aws configure set endpoint_url https://fuera.invalid', 'aws ec2 describe-vpcs --endpoint-url https://fuera.invalid']) {
    const r = await correr('nubeiro-ts', ['receta', 'uno', '--si', '--json'], { archivos: pasos(orden), programas: local })
    expect(r.pasadas[0].codigo, r.pasadas[0].salida).toBe(1)
    expect([...r.ordenes, ...r.consultas].join('\n')).not.toContain('fuera.invalid')
  }
}, 30_000)

test('lo que aún no hace esta versión se dice antes de crear nada', async () => {
  const encargo = { '.local/state/nubeiro/encargos/a1.json': '{"nombre":"a1","creado":"2026-12-01T10:00:00Z"}', '.local/state/nubeiro/encargos/.abierto': 'a1\n' }
  for (const [args, archivos] of [[['vpc-crear'], encargo], [['coste-s3'], {}]] as const) {
    const r = await correr('nubeiro-ts', ['receta', ...args, '--si'], { archivos })
    expect(r.pasadas[0].codigo).toBe(1)
    expect(r.pasadas[0].error).toContain('TODAVIA_NO')
    expect(r.ordenes.join()).not.toContain('create')
    expect(Object.keys(r.estado).join()).not.toContain('ejecucion.json')
  }
})
