import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, cuantas, iguales, receta } from './casa'

// Simulacros y «llega», en las dos versiones: enunciado, corrección sobre lo montado,
// solución y por qué no se llega a un recurso. Nada de esto crea.

test('los simulacros de serie: enunciado, corrección y solución', async () => {
  await iguales(['simulacros'])
  const nombres = ['red-con-bastion', 'servidor-desde-imagen', 'web-que-escala']
  for (const n of nombres) for (const mas of [[], ['--corregir'], ['--corregir', '--json', '--ordenes'], ['--solucion'], ['--corregir', '--region', 'eu-west-1', '--contexto', 'academy']]) {
    const r = await iguales(['simulacro', n, ...mas])
    expect(cuantas(r, 'create')).toBe(0)
  }
  for (const args of [[], ['nadie'], ['a', 'b'], ['red-con-bastion', '--corregir', '--solucion'], ['red-con-bastion', '--nada'], ['red-con-bastion', '--corregir', '--contexto', 'nadie']]) await iguales(['simulacro', ...args])
  await iguales(['simulacros', 'x'])
}, 240_000)

test('uno propio, con su variante y valores que hay que citar', async () => {
  const archivos = {
    ...receta('red', 'valores: { nom: { titulo: nombre, defecto: x }, redes: { titulo: redes, tipo: lista, defecto: [a] }, n: { titulo: n, defecto: 1 } }\nvariantes: { una: { n: 2 } }\npasos: [{ id: a, titulo: a, existe: "aws ec2 describe-vpcs --n {nom} --r {redes} --q {n}", orden: "aws x {nom}" }]\n'),
    '.config/nubeiro/aws/simulacros/mio.yaml': 'simulacro: mio\ntitulo: mío\nreceta: red\nvariante: una\nvalores: { nom: "a \'b\' $c", redes: [x, "y z"] }\nenunciado: "haz\\n\\nesto\\n\\n"\n',
    '.config/nubeiro/aws/simulacros/roto.yaml': 'simulacro: roto\ntitulo: roto\nreceta: nadie\nenunciado: x\n',
  }
  for (const args of [['simulacros'], ['simulacro', 'mio'], ['simulacro', 'mio', '--corregir', '--ordenes'], ['simulacro', 'mio', '--solucion'], ['simulacro', 'roto', '--corregir'], ['simulacro', 'roto', '--solucion']]) await iguales(args, { archivos })
}, 240_000)

test('por qué no se llega a una máquina o a un balanceador', async () => {
  const programas = aws(`"ec2 describe-instances") ${apunta}echo '{"Reservations":[{"Instances":[{"InstanceId":"i-1","State":{"Name":"running"},"SubnetId":"subnet-1","VpcId":"vpc-1","PublicIpAddress":"1.2.3.4","SecurityGroups":[{"GroupId":"sg-1"}],"Tags":[{"Key":"Name","Value":"web"}]},{"InstanceId":"i-2","Tags":[{"Key":"Name","Value":"dos"}]},{"InstanceId":"i-3","Tags":[{"Key":"Name","Value":"dos"}]}]}]}'; exit 0;;
"elbv2 describe-load-balancers") ${apunta}echo '{"LoadBalancers":[{"LoadBalancerArn":"arn:lb/uno","LoadBalancerName":"lb","DNSName":"lb.example","VpcId":"vpc-1","SecurityGroups":["sg-1"],"State":{"Code":"active"}}]}'; exit 0;;`)
  for (const args of [['web'], ['i-1', '--puerto', '443', '--ordenes'], ['lb', '--json', '--ordenes'], ['lb', '--region', 'eu-west-1'], ['dos'], ['nadie'], [], ['a', 'b'], ['web', '--puerto', 'x'], ['web', '--puerto', '0'], ['web', '--contexto', 'nadie'], ['web', '--nada']]) {
    expect(cuantas(await iguales(['llega', ...args], { programas }), 'create')).toBe(0)
  }
  const roto = (llega: string) => ({ '.config/nubeiro/aws/recursos/maquina.yaml': `recurso: maquina\ntitulo: máquina\nlista: { orden: "aws ec2 describe-instances", elementos: "Reservations[].Instances[]", id: InstanceId }\nllega: ${llega}\n` })
  for (const p of ['nadie', 'vpc-crear']) await iguales(['llega', 'i-1'], { programas, archivos: roto(p) })
}, 240_000)
