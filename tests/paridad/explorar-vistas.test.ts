import { expect, test } from 'bun:test'
import { aws } from './casa'
import { abrir, conducir, type Escena } from './conducir'

// La vista 007 en las dos versiones: tipos, lista, un recurso, saltar a otro, su
// región, etiquetar, borrar, sus acciones y entrar.

const apunta = 'echo "aws $*" >> "$AWS_FALSO_DIR/ordenes.log"; '
const maquinas = '{"Reservations":[{"Instances":[{"InstanceId":"i-1","InstanceType":"t3.micro","State":{"Name":"running"},"VpcId":"vpc-1","SubnetId":"subnet-1","PublicIpAddress":"1.2.3.4","KeyName":"vockey","Tags":[{"Key":"Name","Value":"web"}],"SecurityGroups":[{"GroupId":"sg-1","GroupName":"a"}]},{"InstanceId":"i-2","State":{"Name":"stopped"}}]}]}'
const nube = (mas = '') => aws(`${mas}
"ec2 describe-vpcs") ${apunta}echo '{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","State":"available","IsDefault":false,"Tags":[{"Key":"Name","Value":"roja"}]},{"VpcId":"vpc-2","CidrBlock":"10.1.0.0/16","IsDefault":true}]}'; exit 0;;
"ec2 describe-subnets") ${apunta}echo '{"Subnets":[{"SubnetId":"subnet-1","VpcId":"vpc-1","CidrBlock":"10.0.1.0/24","Tags":[{"Key":"Name","Value":"pública"}]},{"SubnetId":"subnet-2","VpcId":"vpc-1"}]}'; exit 0;;
"ec2 describe-instances") ${apunta}if [ -e "$AWS_FALSO_DIR/borrada" ]; then echo '{"Reservations":[]}'; else echo '${maquinas}'; fi; exit 0;;
"ec2 describe-key-pairs") exit 254;;
"ec2 terminate-instances") ${apunta}: > "$AWS_FALSO_DIR/borrada"; exit 0;;
"rds describe-db-instances") echo "An error occurred (AccessDenied) when calling the X operation: no tienes permiso para mirar esto aquí" >&2; exit 254;;`)
const ejecucion = { '../../.local/state/nubeiro/ejecuciones/0003/ejecucion.json': '{"numero":"0003","receta":"x","titulo":"t","contexto":"academy","region":"us-east-1","estado":"hecha","inicio":"2026-12-01T10:00:00Z","fin":"2026-12-01T10:01:00Z","pasos":[{"id":"a","titulo":"a","estado":"hecho","tramos":[{"clave":"","titulo":"a","estado":"hecho","guardados":{"v":"vpc-1"},"deshacer":[{"paso":"a","titulo":"a","ordenes":["aws x"],"region":"us-east-1"}]}]}],"guardados":{}}' }

type Casa = ReturnType<typeof abrir>
const cambios = (c: Casa) => c.ordenes().split('\n').filter(l => !/^aws (configure|sts)|describe|list|get-/.test(l))
const recorrer = (escena: Partial<Escena> & { teclas: string }) => conducir({ vista: 'explorar', conAws: true, tamaño: [120, 70], programas: nube(), ...escena, archivos: { ...ejecucion, ...escena.archivos } }, (go, ts) => expect(cambios(ts)).toEqual(cambios(go)))

for (const tamaño of [[120, 70], [80, 24], [56, 40]] as [number, number][]) {
  test(`tipos, lista y recurso, en ${tamaño.join('x')}`, async () => {
    const vistas = await recorrer({ tamaño, teclas: 'j j k G g f v p c Enter Enter j v m m r Enter v j j j Enter Escape Left Left / Escape f d a t o s Enter Enter Escape Escape Left' })
    const todo = vistas.join('\n')
    for (const texto of ['007  EXPLORAR · us-east-1', tamaño[0] > 60 ? 'mía · 0003' : 'mía · 00…', ...tamaño[0] > 60 ? ['no se puede mirar', 'con uno se puede'] : []]) expect(todo).toContain(texto)
  }, 240_000)
}

test('otra región, solo las mías y refrescar', async () => {
  const vistas = await recorrer({ teclas: 'R j j Escape R k j Enter m r Enter Enter Left Left m' })
  expect(vistas.join('\n')).toContain('región que se mira')
  expect(vistas.join('\n')).toContain('· solo las mías')
}, 240_000)

test('etiquetar, borrar tras escribir el nombre, y la consola', async () => {
  const abre = '#!/bin/sh\necho "abre $*" >> "$AWS_FALSO_DIR/ordenes.log"\n'
  await recorrer({ programas: { ...nube(), 'xdg-open': abre, open: abre }, teclas: 'Enter Enter t a = b Enter t - a Enter t x Enter t q Escape o B r o BSpace Escape B x Enter' })
  // Al borrar se vuelve a la lista, ya sin ella.
  const vistas = await recorrer({ teclas: 'f m a q u i n a s Enter Enter Enter B w e b Enter' })
  expect(vistas.at(-1)).toContain('borrado «web»')
  await recorrer({ programas: nube(`"ec2 delete-vpc"|"ec2 create-tags") ${apunta}echo "An error occurred (EnUso) when calling the X operation: no" >&2; exit 254;;`), teclas: 'Enter Enter B r o j a Enter t a = Enter' })
}, 240_000)

test('las acciones de un recurso van con él puesto; y entrar, si su tipo dice cómo', async () => {
  const vistas = await recorrer({ teclas: 'Enter Enter e a j Escape a Enter Left Left Left Left' })
  expect(vistas.join('\n')).toContain('003  RECETA')
  const ssh = '#!/bin/sh\necho "ssh ${@: -1}" >> "$AWS_FALSO_DIR/ordenes.log" 2>/dev/null; echo "dentro de la máquina"; read -r x; exit ${x:-0}\n'.replace('${@: -1}', '$#')
  await recorrer({ programas: { ...nube(), ssh }, teclas: 'f m a q u i n a s Enter Enter Enter e' })
  await conducir({ vista: 'explorar', conAws: true, tamaño: [120, 70], programas: { ...nube(), ssh }, archivos: { '../../.ssh/labsuser.pem': 'x' }, teclas: 'f m a q u i n a s Enter Enter Enter e =dentro a Enter e =dentro 3 Enter v e =dentro Enter Escape' })
}, 240_000)

test('sin aws, sin sesión y con un tipo que falla', async () => {
  await recorrer({ conAws: false, programas: {}, teclas: 'Enter j r Escape' })
  await recorrer({ entorno: "AWS_FALSO_FALLA='sts get-caller-identity=ExpiredToken'", teclas: 'r Enter R Enter Escape' })
  await recorrer({ teclas: 'f d a t o s Enter Enter v r Escape' })
}, 240_000)

// -----------------------------------------------------------------------------
// SOLO TYPESCRIPT
// -----------------------------------------------------------------------------

test('una acción sobre un recurso de otra región cae en esa región; Go la lanza en la del contexto', async () => {
  const c = abrir('nubeiro-ts', { vista: 'explorar', conAws: true, tamaño: [120, 70], programas: nube(), teclas: '' })
  async function hasta(texto: string) {
    for (const fin = Date.now() + 15_000; !c.ver().includes(texto); await Bun.sleep(30)) if (Date.now() > fin) throw new Error(`no sale «${texto}»\n${c.ver()}`)
  }
  try {
    await hasta('us-east-1 ·')
    for (const t of ['R', 'j', 'Enter', 'Enter', 'Enter', 'a', 'Enter']) c.pulsar(t)
    await hasta('003  RECETA')
    expect(c.ver()).not.toContain('academy · us-east-1')
  } finally { c.cerrar() }
}, 240_000)
