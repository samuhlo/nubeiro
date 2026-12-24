import { createHash, createPublicKey, generateKeyPairSync } from 'node:crypto'
import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, iguales, type Escenario } from './casa'

// Entrar en una máquina y copiar ficheros, con ssh y scp de mentira que apuntan sus
// argumentos: la orden entera, los permisos de la clave y cada rechazo.

const maquinas = `{"Reservations":[{"Instances":[
{"InstanceId":"i-pub","State":{"Name":"running"},"PublicIpAddress":"54.1.2.3","PrivateIpAddress":"10.0.1.10","KeyName":"vockey","Tags":[{"Key":"Name","Value":"web"}]},
{"InstanceId":"i-priv","State":{"Name":"running"},"PrivateIpAddress":"10.0.2.10","KeyName":"la privada","Tags":[{"Key":"Name","Value":"privada"}]},
{"InstanceId":"i-parada","State":{"Name":"stopped"},"PublicIpAddress":"1.1.1.1","KeyName":"vockey","Tags":[{"Key":"Name","Value":"parada"}]},
{"InstanceId":"i-otra","State":{"Name":"running"},"PublicIpAddress":"54.9.9.9","KeyName":"perdida"},
{"InstanceId":"i-g1","State":{"Name":"running"},"PublicIpAddress":"54.7.7.1","KeyName":"vockey","Tags":[{"Key":"Name","Value":"gemela"}]},
{"InstanceId":"i-g2","State":{"Name":"running"},"PublicIpAddress":"54.7.7.2","KeyName":"vockey","Tags":[{"Key":"Name","Value":"gemela"}]}]}]}`.replaceAll('\n', '')
const nube = (huella = '') => aws(`"ec2 describe-instances") ${apunta}echo '${maquinas}'; exit 0;;
"ec2 describe-key-pairs") ${apunta}${huella ? `echo '{"KeyPairs":[{"KeyFingerprint":"${huella}"}]}'; exit 0` : 'echo no >&2; exit 254'};;`)
const claves = { '.ssh/labsuser.pem': 'clave', '.ssh/la privada.pem': 'otra' }
// Dejan dicho con qué permisos encuentran la clave, y acaban como se les pida.
const programa = '#!/bin/sh\necho "${0##*/} $*" >> "$HOME/ordenes.log"\nfor k in "$HOME"/.ssh/*; do [ -f "$k" ] && /bin/ls -l "$k" | /usr/bin/cut -c1-10 >> "$HOME/ordenes.log"; done\necho "dentro"; [ -z "$LEE" ] || /bin/cat; echo "por el error" >&2; exit ${SALIDA:-0}\n'
const base: Escenario = { archivos: { ...claves, 'index.html': 'x', 'web/a': 'x' }, programas: { ...nube(), ssh: programa, scp: programa } }

test('entra por su nombre o su id, por otra y con lo que se le diga', async () => {
  for (const args of [['web'], ['web', '--ordenes'], ['i-pub', '--en-seco'], ['web', '--', 'ls', '-l', 'a b'], ['web', '--usuario', 'ubuntu', '--clave', 'index.html'], ['privada', '--por', 'web', '--ordenes'], ['i-pub', '--por', 'web'],
    ['web', '--region', 'eu-west-1', '--contexto', 'academy'], ['privada'], ['privada', '--por', 'privada'], ['parada'], ['otra'], ['i-otra'], ['gemela'], ['web', '--clave', 'no'], ['nadie'], [], ['a', 'b'], ['web', '--nada'], ['web', '--contexto', 'nadie'], ['web', '--por', 'parada']]) {
    const r = await iguales(['entrar', ...args], base)
    if (args[0] === 'web' && args.length === 1) expect(r.ordenes.slice(-3).join()).toContain('-rw-------')
  }
  for (const SALIDA of ['3', '255']) for (const args of [['web'], ['web', '--', 'ls']]) await iguales(['entrar', ...args], { ...base, entorno: { SALIDA } })
  await iguales(['entrar', 'web'], { ...base, programas: { ...nube(), ssh: '' } })
  await iguales(['entrar', 'web'], { ...base, archivos: { ...base.archivos, '.config/nubeiro/preferencias.yaml': 'ver_ordenes: siempre\n' } })
}, 240_000)

test('un guion tuyo o el de una pieza corre dentro como root', async () => {
  const archivos = { ...base.archivos, 'g.sh': 'echo {hola} ${HOME}\n' }
  for (const args of [['--guion', 'g.sh'], ['--guion', 'g.sh', '--ordenes'], ['--guion', 'g.sh', '--en-seco'], ['--guion', 'no.sh'], ['--pieza', 'disco-montar', '--en-seco'], ['--pieza', 'disco-montar', '--valor', 'nadie=1'], ['--pieza', 'disco-montar', '--valor', 'x'],
    ['--pieza', 'maquina-carga', '--ordenes'], ['--pieza', 'vpc-crear'], ['--pieza', 'nadie'], ['--guion', 'g.sh', '--pieza', 'x'], ['--guion', 'g.sh', '--', 'ls']]) await iguales(['entrar', 'web', ...args], { ...base, archivos, entorno: { LEE: '1' } })
  for (const SALIDA of ['2', '255']) await iguales(['entrar', 'web', '--guion', 'g.sh'], { ...base, archivos, entorno: { SALIDA } })
}, 240_000)

test('copia ficheros y carpetas, a la máquina y desde ella', async () => {
  for (const args of [['web', 'index.html', ':/var/www/'], ['web', 'web', 'index.html', ':', '--ordenes'], ['web', ':/etc/a b', 'web'], ['privada', 'index.html', ':x', '--por', 'web', '--en-seco'], ['web', 'a', 'b'], ['web', ':a'], ['web'], [], ['nadie', 'a', ':b'], ['web', 'a', ':b', '--nada']]) {
    await iguales(['copiar', ...args], base)
  }
  for (const SALIDA of ['1', '255']) await iguales(['copiar', 'web', 'a', ':b'], { ...base, entorno: { SALIDA } })
}, 240_000)

test('la clave que no es la de esta cuenta no se usa, y se elige la que sí', async () => {
  const [una, otra] = [0, 1].map(() => generateKeyPairSync('rsa', { modulusLength: 1024 }).privateKey), puntos = (h: string) => h.match(/../g)!.join(':')
  const creada = puntos(createHash('sha1').update(una.export({ type: 'pkcs8', format: 'der' })).digest('hex')), subida = puntos(createHash('md5').update(createPublicKey(una).export({ type: 'spki', format: 'der' })).digest('hex'))
  const pem = (k: typeof una, type: 'pkcs1' | 'pkcs8') => 'antes\n' + k.export({ type, format: 'pem' })
  const curva = String(generateKeyPairSync('ec', { namedCurve: 'P-256' }).privateKey.export({ type: 'pkcs8', format: 'pem' }))
  for (const huella of [creada, subida, 'ab:cd', '']) for (const [ssh, descargas] of [[pem(una, 'pkcs1')], [pem(otra, 'pkcs8'), pem(una, 'pkcs8')], [pem(otra, 'pkcs1')], ['no es', pem(otra, 'pkcs1')], [curva], [pem(otra, 'pkcs1'), 'no es']]) {
    const archivos = { '.ssh/labsuser.pem': ssh, ...descargas ? { 'Descargas/labsuser.pem': descargas } : {} } as Record<string, string>
    await iguales(['entrar', 'web', '--en-seco'], { archivos, programas: { ...nube(huella), ssh: programa } })
  }
}, 240_000)

test('en el emulador no se entra ni se copia', async () => {
  const contextos = { '.config/nubeiro/contextos.yaml': 'actual: ensayo\ncontextos:\n  ensayo: {proveedor: aws, perfil: academy, clase: emulador, region: us-east-1, real: no}\n' }
  const local = aws(`"configure get") if [ "$3" = endpoint_url ]; then ${apunta}echo https://127.0.0.1:9297; exit 0; fi;;`)
  for (const args of [['entrar', 'web'], ['copiar', 'web', 'a', ':b'], ['entrar', 'web', '--en-seco']]) {
    const r = await iguales(args, { archivos: { ...claves, ...contextos }, programas: { ...local, ssh: programa, scp: programa } })
    expect(codigos(r)).toEqual([1])
    expect(r.ordenes.join('\n')).not.toMatch(/^(ssh|scp)/m)
  }
}, 240_000)
