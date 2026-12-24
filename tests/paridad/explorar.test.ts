import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, correr, cruzar, cuantas, iguales, receta, type Escenario } from './casa'

// Ver lo que hay en la cuenta, etiquetar, borrar, lanzar una pieza y una orden
// libre: la salida, el JSON y las órdenes, iguales que en Go.

const lineas = async (args: string[]) => (await correr('go9', args)).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l))
// Los tipos se preguntan todos a la vez: el orden en que salen no cuenta.
const enOrden = (r: Awaited<ReturnType<typeof correr>>) => ({ ...r, ordenes: [...r.ordenes].sort() })

const cuenta = `"ec2 describe-vpcs") ${apunta}case "$*" in *vpc-1\\ *|*"--vpc-ids vpc-1"|*describe-vpcs\\ --profile*) echo '{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","State":"available","IsDefault":false,"Tags":[{"Key":"Name","Value":"red & una"},{"Key":"b","Value":"c"}]}]}';; *) echo '{"Vpcs":[]}';; esac; exit 0;;
"ec2 describe-subnets") ${apunta}echo '{"Subnets":[{"SubnetId":"subnet-1","VpcId":"vpc-1","CidrBlock":"10.0.1.0/24","AvailabilityZone":"us-east-1a","MapPublicIpOnLaunch":true,"AvailableIpAddressCount":251,"Tags":[{"Key":"Name","Value":"pública"}]},{"SubnetId":"subnet-2","VpcId":"vpc-1"}]}'; exit 0;;
"ec2 describe-instances") ${apunta}echo '{"Reservations":[{"Instances":[{"InstanceId":"i-1","InstanceType":"t3.micro","State":{"Name":"running"},"VpcId":"vpc-1","SubnetId":"subnet-1","PublicIpAddress":"1.2.3.4","PrivateIpAddress":"10.0.1.5","KeyName":"vockey","Tags":[{"Key":"Name","Value":"web"}],"SecurityGroups":[{"GroupId":"sg-1","GroupName":"a"},{"GroupId":"sg-2","GroupName":"b"}]},{"InstanceId":"i-2","State":{"Name":"stopped"}},{"InstanceId":"i-3","State":{"Name":"terminated"}}]}]}'; exit 0;;
"ecs list-clusters"|"ecs describe-clusters") ${apunta}echo '{"clusterArns":["arn:c/uno","arn:c/dos"],"clusters":[{"clusterArn":"arn:c/uno","clusterName":"uno"}]}'; exit 0;;
"ecs list-tasks"|"ecs describe-tasks") ${apunta}echo '{"taskArns":["arn:t/1"],"tasks":[{"taskArn":"arn:t/1","lastStatus":"RUNNING"}]}'; exit 0;;
"s3api list-buckets") ${apunta}echo '{"Buckets":[{"Name":"cubo","CreationDate":"2026-01-02T03:04:05Z"}]}'; exit 0;;
"rds describe-db-instances") ${apunta}echo "An error occurred (AccessDenied) when calling the X operation: no" >&2; exit 254;;`

test('todos los tipos, y cada uno con su lista y un recurso', async () => {
  const programas = aws(cuenta)
  for (const args of [[], ['--json'], ['--region', 'eu-west-1'], ['--contexto', 'academy', '--mias']]) await iguales(['ver', ...args], { programas }, enOrden)
  const tipos = (await lineas(['ver', '--json'])).map(t => t.nombre as string)
  expect(tipos.length).toBeGreaterThan(35)
  await Promise.all([0, 1, 2, 3].map(async i => {
    for (let n = i; n < tipos.length; n += 4) for (const escenario of [{}, { programas }] as Escenario[]) {
      await iguales(['ver', tipos[n], ...n % 2 ? ['--ordenes'] : ['--json']], escenario)
      await iguales(['ver', tipos[n], ({ vpc: 'vpc-1', subred: 'subnet-1', maquina: 'i-1', bucket: 'cubo', cluster: 'arn:c/uno', tarea: 'arn:t/1' } as Record<string, string>)[tipos[n]] ?? 'x-1', ...n % 2 ? ['--json'] : ['--ordenes']], escenario)
    }
  }))
}, 240_000)

test('un recurso entero, con lo que lleva y lo relacionado', async () => {
  const programas = aws(cuenta)
  const r = await iguales(['ver', 'máquinas', 'i-1'], { programas })
  expect(r.pasadas[0].salida).toContain('grupos de seguridad\n  sg-1 · a\n  sg-2 · b\n')
  for (const args of [['vpc', 'vpc-1'], ['vpc', 'vpc-1', '--json'], ['máquina', 'i-1', '--json'], ['vpc', 'vpc-9'], ['subred', 'subnet-2'], ['nadie'], ['nadie', 'x'], ['--nada'], ['vpc', '--region'], ['base-datos'], ['base-datos', '--json'], ['base-datos', '--ordenes']]) await iguales(['ver', ...args], { programas })
  await iguales(['ver', 'vpc'], { programas, archivos: { '.config/nubeiro/preferencias.yaml': 'ver_ordenes: siempre\n' } })
  await iguales(['ver'], { entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } })
  await iguales(['ver', 'vpc', '--contexto', 'nadie'])
}, 240_000)

test('un tipo de recurso propio, con lo que las de serie no juntan', async () => {
  const recurso = (texto: string) => ({ '.config/nubeiro/aws/recursos/mio.yaml': `recurso: mio\ntitulo: mío\n${texto}` })
  const programas = aws(`"x lista") ${apunta}echo '{"L":[{"Id":"a b","N":3,"O":{"b":1,"a":[2]}},{"Id":7},{"Id":"a b","N":1.5}],"M":["uno","dos"]}'; exit 0;;\n"x ve") ${apunta}echo '{"E":[{"N":"con | barra","L":[{"q":1},{"q":"z"}]}]}'; exit 0;;`)
  const lista = 'lista: { orden: "aws x lista --r {region} --c {cuenta} {nada}", elementos: L, id: Id, nombre: N, columnas: { o: O, "sí": "N", mal: "[" } }\n'
  for (const mas of [lista, lista + 'plural: míos\ngrupo: raro\nservicio: Z\nver: { orden: "aws x ve --id {id}", elemento: "E[0]", campos: [{ titulo: n, valor: N, recurso: vpc }, { titulo: v, valor: Z }], listas: [{ titulo: l, elementos: L, texto: q }, { titulo: z, elementos: N, texto: q }] }\nconsola: "x?r={region}&n={nombre}&i={id}&c={cuenta}&{Otra}"\ndetalle: [{ titulo: vpcs, recurso: vpc, filtro: "--f {id}" }, { titulo: no, recurso: nadie, filtro: x }]\n',
    'lista: { orden: "aws x lista", elementos: M, id: "@", nombre: "@" }\n', 'lista: { orden: "aws x lista", elementos: "L[", id: Id }\n', 'lista: { desde: nadie }\n', 'lista: { desde: vpc }\n', 'lista: { orden: "aws \'x" }\n', '']) {
    for (const args of [['mio'], ['mio', '--json', '--ordenes'], ['mio', '--ordenes'], ['mio', 'uno', '--ordenes'], ['mio', '7', '--json'], ['mío', 'x']]) await iguales(['ver', ...args], { archivos: recurso(mas), programas })
  }
}, 240_000)

test('lo creado en una ejecución sale como mío hasta que se limpia', async () => {
  const red = receta('red', `pasos:
  - { id: a, titulo: a, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --v {v}" }
  - { id: b, titulo: b, orden: "aws ec2 describe-subnets", guarda: { s: "Subnets[].SubnetId" }, deshace: "aws x {s}" }
  - { id: c, titulo: c, orden: "aws ec2 describe-instances", guarda: { m: "Reservations[].Instances[].InstanceId" }, deshace: "no" }
`)
  const programas = aws(`"ec2 create-vpc") echo '{"Vpc":{"VpcId":"vpc-1"}}'; exit 0;;\n${cuenta}`), ver = [['ver', 'subred', '--mias'], ['ver', 'vpc', 'vpc-1'], ['ver', 'vpc', '--json'], ['ver', 'maquina', '--mias']].map(args => ({ args }))
  const r = await cruzar(['receta', 'red', '--si'], [...ver, { args: ['ver'] }, { args: ['limpiar', '1', '--confirmar', '0001'] }, ...ver], { archivos: red, programas }, r => ({ ...enOrden(r), ordenes: enOrden(r).ordenes.filter(l => !l.includes('sts get-caller')) }))
  expect(r.pasadas[1].salida).toContain('mía · ejecución 0001')
  expect(r.pasadas[4].salida).toContain('ninguno')
}, 240_000)

test('etiquetar y quitar etiquetas, con espacios y lo que no vale', async () => {
  const programas = aws(cuenta)
  for (const args of [['vpc', 'vpc-1', "a=b c 'd' {id}"], ['vpc', 'vpc-1', 'a='], ['vpc', 'vpc-1', '-a b'], ['vpc', 'vpc-1', '--region', 'eu-west-1', 'x=y=z'], ['vpc', 'vpc-1', 'sin'], ['vpc', 'vpc-1', '=x'], ['vpc', '', 'a=b'], ['vpc', ' ', '-a'],
    ['vpc', 'vpc-1'], [], ['nadie', 'x', 'a=b'], ['bucket', 'cubo', 'a=b'], ['cluster', 'uno', '-a'], ['vpc', 'vpc-1', '-region'], ['vpc', 'vpc-1', '--region', 'x', '-a']]) await iguales(['etiquetar', ...args], { programas })
  await iguales(['etiquetar', 'vpc', 'vpc-1', 'a=b'], { entorno: { AWS_FALSO_FALLA: 'ec2 create-tags=Denied' } })
}, 240_000)

test('borrar pide el nombre, dice quién lo usa y lanza sus órdenes', async () => {
  const programas = aws(cuenta)
  for (const [args, entrada = ''] of [[['vpc', 'vpc-1'], 'red & una\n'], [['vpc', 'vpc-1'], 'vpc-1\n'], [['vpc', 'vpc-1']], [['vpc', 'vpc-1', '--confirmar', 'red & una']], [['maquina', 'i-1', '--confirmar', 'web']], [['subred', 'subnet-2', '--confirmar', 'pública', '--region', 'eu-west-1']],
    [['vpc', 'vpc-9', '--confirmar', 'x']], [['vpc', '']], [['vpc']], [['vpc', 'a', 'b']], [['nadie', 'x']], [['bucket', 'cubo', '--confirmar', 'cubo']], [['vpc', 'vpc-1', '--si']]] as [string[], string?][]) await iguales(['borrar', ...args], { programas, entrada })
  const r = await iguales(['borrar', 'maquina', 'i-1', '--confirmar', 'web'], { programas: aws(`${cuenta}\n"ec2 terminate-instances") echo "An error occurred (Denied) when calling the X operation: no" >&2; exit 254;;`) })
  expect([codigos(r), cuantas(r, 'wait')]).toEqual([[1], 0])
}, 240_000)

test('una pieza suelta y una orden libre se lanzan, se apuntan y se limpian', async () => {
  const limpiar = [{ args: ['ejecuciones'] }, { args: ['seguir', '1'] }, { args: ['comprobar', '1'] }, { args: ['limpiar', '1', '--confirmar', '0001', '--ordenes'] }]
  const sinCuenta = (r: Awaited<ReturnType<typeof correr>>) => ({ ...r, ordenes: r.ordenes.filter(l => !l.includes('sts get-caller')) })
  await cruzar(['pieza', 'vpc-crear', '--si', '--ordenes'], limpiar, {}, sinCuenta)
  const r = await cruzar(['orden', '--deshace', "aws rds delete-db-instance --id 'mi bd'", '-deshace=aws rds espera {a1}', '--si', '--ordenes', '--', 'aws', 'rds', 'create-db', '--tags', '[{"Key":"a","Value":"b {c}"}]', '--json', 'con "comillas"', ''], limpiar, {}, sinCuenta)
  expect(r.ordenes.filter(l => l.includes('rds')).map(l => l.split(' --profile')[0])).toEqual(['aws rds create-db --tags [{"Key":"a","Value":"b {c}"}] --json con "comillas" ', 'aws rds delete-db-instance --id mi bd', 'aws rds espera {a1}'])
  for (const [args, entrada = ''] of [[['pieza']], [['pieza', 'nadie']], [['pieza', 'maquina-parar', '--si']], [['orden']], [['orden', '--si']], [['orden', '--si', '--', 'rm', '-rf', '/']], [['orden', '--deshace', 'rm x', '--', 'aws', 's3', 'ls']], [['orden', '--deshace', "aws 'x", '--', 'aws', 's3']], [['orden', '--deshace', '', '--', 'aws', 's3']],
    [['orden', '--nada', '--', 'aws', 's3']], [['orden', '--en-seco', '--', 'aws', 's3', 'ls', 's3://a b']], [['orden', '--en-seco', '--json', '--explica', '--', 'aws', 's3']], [['orden', '--json', '--si', '--region', 'eu-west-1', '--', 'aws', 's3', 'ls']], [['orden', '--', 'aws', 's3', 'ls'], 'sí\n'], [['orden', '--', 'aws', 's3', 'ls'], 'no\n'], [['orden', '--si', '--', 'aws']]] as [string[], string?][]) await iguales(args, { entrada })
  const falla = await iguales(['orden', '--si', '--', 'aws', 'x', 'y'], { entorno: { AWS_FALSO_FALLA: 'x y=Nada' }, luego: [{ args: ['seguir', '1'] }] })
  expect(codigos(falla)).toEqual([1, 1])
}, 240_000)

test('solo TypeScript: un id con espacios es un solo argumento', async () => {
  // Go lo parte: «borrar maquina "i-1 i-2"» daría dos máquinas a la orden de borrado.
  const r = await correr('nubeiro-ts', ['borrar', 'maquina', 'i-1 i-2', '--confirmar', 'web', '--region', 'us-east-1'], { programas: { aws: `#!/bin/sh\necho "$# $*" >> "$HOME/ordenes.log"\nexec ${import.meta.dir}/../aws-falso/aws "$@"\n` } })
  expect(r.ordenes.find(l => l.includes('describe-instances'))).toStartWith('11 ec2')
  // Un id vacío no llega a la nube: contestaría con todos.
  const vacio = await correr('nubeiro-ts', ['ver', 'maquina', ''])
  expect(vacio.pasadas[0].error).toContain('FALTA_RECURSO')
  expect(vacio.ordenes.join()).not.toContain('describe-instances')
})
