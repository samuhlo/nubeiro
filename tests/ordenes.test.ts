import { afterEach, beforeEach, expect, test } from 'bun:test'
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// nubeiro por fuera, sin compilar y con el aws de mentira: lo que tiene que valer en cada
// plataforma aunque no haya otra versión con la que comparar.

const raiz = join(import.meta.dir, '..')
let casa = ''
beforeEach(() => {
  casa = mkdtempSync(join(tmpdir(), 'ordenes '))
  mkdirSync(join(casa, 'bin'))
  cpSync(join(raiz, 'tests/aws-falso/aws'), join(casa, 'bin/aws'))
})
afterEach(() => rmSync(casa, { recursive: true, force: true }))

function nubeiro(...args: string[]) {
  const p = Bun.spawnSync([process.execPath, join(raiz, 'src/nubeiro.ts'), ...args], {
    cwd: casa, stdin: 'ignore', env: { HOME: casa, TMPDIR: casa, AWS_FALSO_DIR: casa, PATH: `${join(casa, 'bin')}:${process.env.PATH}` },
  })
  return { codigo: p.exitCode, salida: p.stdout.toString(), error: p.stderr.toString() }
}
const ordenes = () => readFileSync(join(casa, 'ordenes.log'), 'utf8')

// Las cifras del ejercicio de MP5162: las comprobaciones de la receta las llevan escritas.
test('la calculadora da las cifras del ejercicio de s3', () => {
  for (const [variante, cifras] of Object.entries({ 'ud2-costes': ['11,50', '6,25', '1.039,36', '985,60'], 'ud2-costes-recuperacion': ['7,25', '1.088,00'], 'ud2-costes-franquicia': ['1.030,36', '976,60'] })) {
    const { codigo, salida } = nubeiro('comprobar', 'coste-s3', '--variante', variante)
    expect(codigo, salida).toBe(0)
    expect(salida.match(/^\[ok\].* ([\d.,]+) \$$/gm)?.map(l => l.split(' ').at(-2))).toEqual(cifras)
  }
}, 20_000)

test('un grupo de seguridad y una tabla de rutas se leen bien', () => {
  const grupo = { SecurityGroups: [{ GroupId: 'sg-1', GroupName: 'SG-cloud-publica', VpcId: 'vpc-1', Description: 'web', Tags: [],
    IpPermissions: [{ IpProtocol: 'tcp', FromPort: 22, ToPort: 22, IpRanges: [{ CidrIp: '83.44.12.7/32' }], UserIdGroupPairs: [] }, { IpProtocol: 'tcp', FromPort: 80, ToPort: 80, IpRanges: [{ CidrIp: '0.0.0.0/0' }], UserIdGroupPairs: [{ GroupId: 'sg-alb' }] }],
    IpPermissionsEgress: [{ IpProtocol: '-1', IpRanges: [{ CidrIp: '0.0.0.0/0' }] }] }] }
  const tabla = { RouteTables: [{ RouteTableId: 'rtb-1', VpcId: 'vpc-1', Associations: [{ Main: false, SubnetId: 'subnet-1' }],
    Routes: [{ DestinationCidrBlock: '10.0.0.0/16', GatewayId: 'local' }, { DestinationCidrBlock: '0.0.0.0/0', GatewayId: 'igw-1' }] }] }
  writeFileSync(join(casa, 'bin/aws'), `#!/bin/sh\ncase "$1 $2 $3" in\n"ec2 describe-security-groups --group-ids") echo '${JSON.stringify(grupo)}'; exit;;\n"ec2 describe-route-tables --route-table-ids") echo '${JSON.stringify(tabla)}'; exit;;\nesac\nexec '${join(raiz, 'tests/aws-falso/aws')}' "$@"\n`)
  const sg = nubeiro('ver', 'grupo-seguridad', 'sg-1').salida, rt = nubeiro('ver', 'tabla-rutas', 'rtb-1').salida
  for (const trozo of ['SG-cloud-publica', 'tcp 22 desde 83.44.12.7/32', 'tcp 80 desde 0.0.0.0/0,sg-alb', '-1 todos hacia 0.0.0.0/0']) expect(sg).toContain(trozo)
  for (const trozo of ['10.0.0.0/16 → local', '0.0.0.0/0 → igw-1', 'subnet-1']) expect(rt).toContain(trozo)
}, 20_000)

test('a1 monta el disco donde lo hizo la práctica; sin decir nada, xfs en /datos', () => {
  const a1 = nubeiro('receta', 'guion', 'servidor-web', '--variante', 'a1').salida, otra = nubeiro('receta', 'guion', 'servidor-web', '--valor', 'segundo_disco=sí').salida
  for (const trozo of ["DISCO2_PUNTO='/mnt/disco_aux'", "DISCO2_FS='ext4'", 'DISCO_PUNTO="${DISCO2_PUNTO}"', 'mkfs.${DISCO_FS}', '${DISCO_PUNTO} ${DISCO_FS} defaults,nofail']) expect(a1).toContain(trozo)
  for (const trozo of ["DISCO2_PUNTO='/datos'", "DISCO2_FS='xfs'"]) expect(otra).toContain(trozo)
}, 20_000)

test('una práctica se monta, se sigue sin repetir nada y se limpia del todo', () => {
  expect(nubeiro('receta', 'red-publica-privada', '--si', '--hasta', 'vpc').codigo).toBe(0)
  expect(nubeiro('seguir', '1')).toMatchObject({ codigo: 0, error: '' })
  expect(ordenes().match(/ec2 create-vpc /g)).toHaveLength(1)
  expect(nubeiro('limpiar', '1')).toMatchObject({ codigo: 1 })
  expect(ordenes()).not.toContain('delete-vpc')
  expect(nubeiro('limpiar', '1', '--confirmar', '0001')).toMatchObject({ codigo: 0, error: '' })
  expect(ordenes().match(/ec2 delete-vpc /g)).toHaveLength(1)
  expect(JSON.parse(nubeiro('ejecuciones', '--json').salida.split('\n')[0]).estado).toBe('limpiada')
}, 30_000)

test('una errata en cómo se dibuja se dice, y los esquemas siguen saliendo', () => {
  const aws = join(casa, '.config/nubeiro/aws'), serie = (f: string) => readFileSync(join(raiz, 'catalogo/aws', f), 'utf8')
  mkdirSync(join(aws, 'recursos'), { recursive: true })
  writeFileSync(join(aws, 'proveedor.yaml'), serie('proveedor.yaml').replace("si: '^tcp '", "si: '^tcp ('"))
  writeFileSync(join(aws, 'recursos/subred.yaml'), serie('recursos/subred.yaml').replace('dentro_de: [vpc]', 'dentro_de: [vpc, nadie]'))
  const { codigo, salida } = nubeiro('receta', 'comprobar')
  expect(codigo).toBe(1)
  expect(salida).toContain('«dibujo.cambia»: «^tcp (» no es una expresión regular')
  expect(salida).toContain('el tipo de recurso «subred» va dentro de «nadie», que no es un tipo de recurso')
  expect(nubeiro('receta', 'leer', 'servidor-web').salida).toContain('┌ subred · por defecto')
}, 20_000)

test('el informe lleva el esquema con los valores de esa ejecución', () => {
  expect(nubeiro('receta', 'servidor-web', '--si', '--informe', '--hasta', 'grupo', '--valor', 'maquina_nombre=la-mia').codigo).toBe(0)
  const informe = readFileSync(join(casa, '.local/state/nubeiro/ejecuciones/0001/informe.md'), 'utf8')
  expect(informe).toMatch(/```\n[^`]*│ la-mia[^`]*```/)
  expect(informe).not.toContain('\x1b')
}, 20_000)

test('la skill y la ayuda van dentro, y una orden que no existe sale con 2', () => {
  expect(nubeiro('skill').salida).toStartWith('---\nname: nubeiro\n')
  expect(nubeiro('ayuda').salida).toContain('nubeiro receta')
  expect(nubeiro('nada')).toEqual({ codigo: 2, salida: '', error: '[ERR] :: ORDEN_DESCONOCIDA :: orden: nada · reason: mira «nubeiro ayuda»\n' })
}, 20_000)
