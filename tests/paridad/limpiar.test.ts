import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, correr, cruzar as cruzarTodo, cuantas, estadoDe, otraCuenta, piezasRapidas, receta, type Escenario, type Pasada } from './casa'

// Limpiar lo que creó Go o TypeScript, con Go o con TypeScript: la misma salida,
// los mismos borrados en el mismo orden y región, y el mismo estado guardado.

type Hecha = Awaited<ReturnType<typeof correr>>
// TypeScript pregunta la cuenta otra vez justo antes de borrar: se mira aparte.
const sinCuenta = (r: Hecha) => ({ ...r, ordenes: r.ordenes.filter(l => !l.startsWith('aws sts get-caller-identity')) })
const cruzar = (args: string[], luego: Pasada[], escenario?: Escenario) => cruzarTodo(args, luego, escenario, sinCuenta)

const limpiar = (...args: string[]): Pasada => ({ args: ['limpiar', '1', '--confirmar', '0001', ...args] })
const borrados = (r: Hecha) => r.ordenes.filter(l => /delete|terminate|borra/.test(l)).map(l => l.replace(/^aws (ec2 )?/, '').split(' --profile')[0])
const falla = (codigo: string) => `${apunta}echo "An error occurred (${codigo}) when calling the X operation: no" >&2; exit 254`

test('todas las recetas y piezas de serie se limpian igual', async () => {
  const listar = async (orden: string) => (await correr('go9', [orden, '--json'])).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l).nombre as string)
  const nombres = [...await listar('recetas'), ...await listar('piezas')]
  let limpias = 0
  await Promise.all([0, 1, 2].map(async i => {
    for (let n = i; n < nombres.length; n += 3) {
      const args = ['receta', nombres[n], '--si']
      const faltan = [...(await correr('go9', args, { archivos: piezasRapidas })).pasadas[0].error.matchAll(/FALTA_VALOR :: valor: (\S+)/g)].flatMap(([, k]) => ['--valor', `${k}=dado-${k}`])
      const r = await cruzar([...args, ...faltan], [limpiar(...n % 2 ? ['--ordenes'] : [])], { archivos: piezasRapidas })
      if (r.pasadas[1].codigo === 0 && borrados(r).length) limpias++
    }
  }))
  expect(nombres.length).toBeGreaterThan(110)
  expect(limpias).toBeGreaterThan(20)
}, 900_000)

const red = receta('red', `programas: [aws, docker]
valores: { redes: { titulo: redes, tipo: lista, defecto: [a, b] }, nom: { titulo: n, defecto: x } }
pasos:
  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }
  - { id: ya, titulo: ya estaba, existe: "aws ec2 describe-images", guarda_si_existe: { i: "Images[0].ImageId" }, orden: "aws x", deshace: "aws borra {i}" }
  - { id: clave, titulo: la clave, orden: "aws ec2 create-key-pair", guarda_en_fichero: { ruta: "~/claves/{nom}.pem", extrae: KeyMaterial }, deshace: "aws ec2 delete-key-pair --n '{nom} y'" }
  - { id: subredes, titulo: subredes, repite: redes, region: us-west-2, orden: "aws ec2 create-subnet --c {elemento}", guarda: { s: Subnet.SubnetId }, deshace: "aws ec2 delete-subnet --subnet-id {s}" }
  - { id: maq, titulo: máquina, orden: "aws ec2 run-instances", guarda: { m: "Instances[0].InstanceId" }, deshace: ["aws ec2 terminate-instances --instance-ids {m}", { orden: "aws x estado {m}", extrae: E, hasta: FUERA, falla_si: MAL, cada: 5ms, maximo: 12ms }, "aws ec2 delete-tags {m}"] }
  - { id: nada, titulo: nada, orden: "docker ps", deshace: "no" }
`)
// Cada pregunta gasta una línea de «respuestas»; sin más, contesta FUERA.
const pregunta = `"x estado") ${apunta}r=FUERA; if [ -s "$HOME/respuestas" ]; then read -r r < "$HOME/respuestas"; { read -r x; while IFS= read -r l; do echo "$l"; done; } < "$HOME/respuestas" > "$HOME/resto"; while IFS= read -r l; do echo "$l"; done < "$HOME/resto" > "$HOME/respuestas"; fi
  case "$r" in "!"*) echo "An error occurred (\${r#!}) when calling the X operation: no" >&2; exit 254;; esac; echo "{\\"E\\":\\"$r\\"}"; exit 0;;
"ec2 create-key-pair") ${apunta}echo '{"KeyMaterial":"SECRETO"}'; exit 0;;`
// Falla una vez, con ese código, la orden que diga.
const unaVez = (orden: string, codigo: string) => `"${orden}") if [ ! -e "$HOME/ya" ]; then : > "$HOME/ya"; ${falla(codigo)}; fi;;`
const todo = ['delete-tags i-0004', 'delete-subnet --subnet-id subnet-0003', 'delete-subnet --subnet-id subnet-0002', "delete-key-pair --n x y", 'delete-vpc --vpc-id vpc-0001']

test('borra en orden inverso, en su región, sin lo que ya existía y con sus ficheros al final', async () => {
  for (const forma of [[], ['--ordenes']]) {
    const r = await cruzar(['receta', 'red', '--si'], [limpiar(...forma), limpiar(), { args: ['seguir', '1'] }], { archivos: { ...red, respuestas: 'VIVA\n' }, programas: aws(pregunta) })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 0, 0, 0].slice(0, 3).concat(1))
    expect(borrados(r)).toEqual(['terminate-instances --instance-ids i-0004', ...todo])
    expect(r.ordenes.filter(l => l.includes('delete-subnet')).every(l => l.includes('--region us-west-2'))).toBe(true)
    expect(r.claves).toEqual({})
    expect(estadoDe(r).estado).toBe('limpiada')
  }
}, 240_000)

test('si algo falla, para, lo dice y volver a limpiar sigue por ahí', async () => {
  for (const [orden, codigo] of [['ec2 terminate-instances', 'Denied'], ['ec2 delete-subnet', 'DependencyViolation'], ['ec2 delete-tags', 'ExpiredToken'], ['ec2 delete-vpc', 'DependencyViolation'], ['ec2 delete-vpc', '']]) {
    const r = await cruzar(['receta', 'red', '--si'], [limpiar('--ordenes'), limpiar('--ordenes')], { archivos: red, programas: aws(`${pregunta}\n${unaVez(orden, codigo)}`) })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 1, 0])
    expect(r.pasadas[1].salida).toContain('lo borrado queda apuntado · sigue con: nubeiro limpiar 0001')
    // Solo se repite la que falló.
    expect(borrados(r).length).toBe(7)
    expect(cuantas(r, orden.split(' ')[1])).toBe(orden.includes('subnet') ? 3 : 2)
  }
}, 240_000)

test('lo que ya no existe cuenta como borrado', async () => {
  const no = (orden: string, codigo: string) => `"${orden}") ${falla(codigo)};;`
  const r = await cruzar(['receta', 'red', '--si'], [limpiar()], {
    archivos: { ...red, respuestas: '!InvalidInstanceID.NotFound\n' }, programas: aws([pregunta, no('ec2 delete-subnet', 'InvalidSubnetID.NotFound'), no('ec2 delete-vpc', 'NoSuchEntity')].join('\n')),
  })
  expect(codigos(r)).toEqual([0, 0])
  expect(estadoDe(r).estado).toBe('limpiada')
}, 240_000)

test('las preguntas esperan la respuesta, fallan o se agotan', async () => {
  for (const [respuestas, codigo] of [['A\nB', 0], ['A\nMAL', 1], ['A\nB\nC\nD\nE', 1], ['!AccessDenied', 1]] as [string, number][]) {
    const r = await cruzar(['receta', 'red', '--si'], [limpiar('--ordenes'), limpiar()], { archivos: { ...red, respuestas: respuestas + '\n' }, programas: aws(pregunta) })
    expect(codigos(r), respuestas + JSON.stringify(r.pasadas)).toEqual([0, codigo, 0])
    expect(cuantas(r, 'terminate-instances')).toBe(1)
  }
}, 240_000)

test('sin escribir el número no se borra nada, y lo que no vale se dice', async () => {
  const ruta = '.local/state/nubeiro/ejecuciones/0001/ejecucion.json'
  const escrita = (entrada: string): [Pasada, number, string] => [{ args: ['limpiar', '1'] }, entrada.trim() === '0001' ? 0 : 1, entrada]
  for (const [pasada, codigo, entrada = ''] of [
    escrita(''), escrita('\n'), escrita('1\n'), escrita('sí\n'), escrita(' 0001 \n'), escrita('0001'),
    [{ args: ['limpiar'] }, 2], [{ args: ['limpiar', 'x'] }, 2], [{ args: ['limpiar', '9'] }, 1], [limpiar('--json'), 2], [limpiar('--si'), 2], [{ args: ['limpiar', '1', '--confirmar', '1'] }, 1], [{ args: ['limpiar', '1', '--confirmar='] }, 1],
    [{ ...limpiar(), entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } }, 1],
    [{ ...limpiar(), archivos: { [ruta]: '{"numero":"0001","proveedor":"nube"}' } }, 1],
    [{ ...limpiar(), archivos: { [ruta]: '{"numero":"0001","titulo":"t","receta":"r","region":"us-east-1","proveedor":"aws","contexto":"nadie","perfil":"nadie","inicio":"2026-12-01T10:00:00Z"}' } }, 1],
  ] as [Pasada, number, string?][]) {
    const r = await cruzar(['receta', 'red', '--si'], [pasada], { archivos: red, programas: aws(pregunta), entrada })
    expect(codigos(r), JSON.stringify([pasada.args, r.pasadas[1]])).toEqual([0, codigo])
    if (codigo) expect(borrados(r)).toEqual([])
    else expect(borrados(r)).toHaveLength(6)
  }
}, 240_000)

test('limpia una ejecución a medias, sin nada creado, de una receta que ya no está o de otro perfil', async () => {
  const una = receta('una', 'pasos:\n  - { id: a, titulo: a, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {v}" }\n  - { id: b, titulo: b, orden: "aws x b" }\n')
  const rota = await cruzar(['receta', 'una', '--si'], [{ ...limpiar(), archivos: { '.config/nubeiro/aws/recetas/una/receta.yaml': 'receta: otra\ntitulo: o\npasos: []\n' } }], { archivos: una, programas: aws(`"x b") ${falla('Nada')};;`) })
  expect([codigos(rota), borrados(rota)]).toEqual([[1, 0], ['delete-vpc --vpc-id vpc-0001']])
  const vacia = await cruzar(['receta', 'una', '--si'], [limpiar()], { archivos: una, programas: aws(`"ec2 create-vpc") ${falla('Nada')};;`) })
  expect(vacia.pasadas[1].salida).toContain('nada que borrar: esta ejecución no creó nada')
  // El contexto usa ahora otro perfil: se borra con el de la ejecución.
  const contexto = (perfil: string) => ({ '.config/nubeiro/contextos.yaml': `actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: ${perfil}, region: us-east-1, real: no}\n` })
  const otro = await cruzar(['receta', 'una', '--si'], [{ ...limpiar(), archivos: contexto('nuevo') }], { archivos: { ...una, ...contexto('academy') } })
  expect(otro.ordenes.find(l => l.includes('delete-vpc'))).toContain('--profile academy')
}, 240_000)

test('un fichero que no se deja borrar deja la ejecución sin limpiar', async () => {
  const cierra = `"ec2 delete-vpc") ${apunta}/bin/chmod 500 "$HOME/claves"; exit 0;;`
  const r = await cruzar(['receta', 'red', '--si'], [limpiar()], { archivos: red, programas: aws(`${pregunta}\n${cierra}`) })
  expect(codigos(r)).toEqual([0, 1])
  expect(r.pasadas[1].salida).toContain('borrar ~/claves/x.pem: ')
  expect(estadoDe(r).estado).toBe('hecha')
}, 240_000)

test('si nubeiro muere a mitad, se sigue borrando desde lo apuntado', async () => {
  const muere = `"ec2 delete-subnet") if [ ! -e "$HOME/ya" ]; then ${apunta}: > "$HOME/ya"; kill -9 $PPID; exit 1; fi;;`
  const r = await cruzar(['receta', 'red', '--si'], [limpiar(), limpiar()], { archivos: red, programas: aws(`${pregunta}\n${muere}`) })
  expect(codigos(r)[2]).toBe(0)
  expect([cuantas(r, 'terminate-instances'), cuantas(r, 'delete-subnet'), cuantas(r, 'delete-vpc')]).toEqual([1, 3, 1])
}, 240_000)

// -----------------------------------------------------------------------------
// SOLO TYPESCRIPT
// -----------------------------------------------------------------------------

test('solo TypeScript: no da por borrado lo que no encuentra en otra cuenta', async () => {
  // En la otra cuenta nada existe: Go dejaría la ejecución «limpiada» con todo vivo.
  const nada = `"ec2 delete-"*) ${falla('InvalidX.NotFound')};;`
  const contexto = (perfil: string) => `actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: ${perfil}, region: us-east-1, real: no}\n`
  for (const archivos of [{ otra: '' }, { otra: '', '.config/nubeiro/contextos.yaml': contexto('nuevo') }] as Record<string, string>[]) {
    const r = await correr('nubeiro-ts', ['receta', 'red', '--si'], {
      archivos: { ...red, '.config/nubeiro/contextos.yaml': contexto('academy') }, programas: aws(`${otraCuenta}\n${pregunta}\n${nada}`), luego: [{ ...limpiar(), archivos }],
    })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 1])
    expect(r.pasadas[1].error).toContain('OTRA_CUENTA')
    expect(borrados(r)).toEqual([])
    expect(estadoDe(r).estado).toBe('hecha')
    expect(Object.keys(r.claves)).toEqual(['x.pem 600'])
  }
  // La cuenta cambia, o deja de saberse, entre la lista y el borrado.
  for (const segunda of [`echo '{"Account":"999900001111","Arn":"a","UserId":"x"}'; exit 0`, 'echo "Could not connect to the endpoint URL" >&2; exit 255']) {
    const cambia = `"sts get-caller-identity") ${apunta}if [ -e "$HOME/v2" ]; then ${segunda}; elif [ -e "$HOME/v1" ]; then : > "$HOME/v2"; else : > "$HOME/v1"; fi;;`
    const r = await correr('nubeiro-ts', ['receta', 'red', '--si'], { archivos: red, programas: aws(`${cambia}\n${pregunta}`), luego: [limpiar()] })
    expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 1])
    expect(borrados(r)).toEqual([])
  }
}, 240_000)

test('solo TypeScript: en el emulador limpiar no lanza lo que saldría de este equipo', async () => {
  const contextos = { '.config/nubeiro/contextos.yaml': 'actual: ensayo\ncontextos:\n  ensayo: {proveedor: aws, perfil: academy, clase: emulador, region: us-east-1, real: no}\n' }
  const archivos = { ...contextos, ...receta('una', 'pasos: [{ id: a, titulo: a, orden: "aws ec2 create-vpc", deshace: ["aws ec2 delete-vpc", "docker logout x"] }]\n') }
  const programas = aws('"configure get") if [ "$3" = endpoint_url ]; then echo https://127.0.0.1:9297; exit 0; fi;;')
  const r = await correr('nubeiro-ts', ['receta', 'una', '--si'], { archivos, programas, luego: [limpiar()] })
  expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 1])
  expect(r.pasadas[1].salida).toContain('aquí no se lanza «docker»')
  expect(r.ordenes.join('\n')).not.toMatch(/^docker/m)
}, 240_000)
