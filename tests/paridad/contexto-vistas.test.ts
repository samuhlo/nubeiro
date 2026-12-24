import { expect, test } from 'bun:test'
import { join } from 'node:path'
import { abrir, conducir } from './conducir'

// La vista 001 en las dos versiones con las mismas teclas: elegir, ver órdenes, crear,
// pegar, iniciar sesión y quitar. Las credenciales son inventadas. Dos diferencias: de una
// línea pegada que no se reconoce no asoma nada (Go la enseña entera), y no se elige un
// emulador que nunca se arrancó (Go lo apunta como actual sin que exista).

const contextos = `actual: aula
contextos:
  aula: { proveedor: aws, perfil: aula, region: eu-south-2, clase: sso, real: sí }
  lab: { proveedor: aws, perfil: lab, region: us-east-1, clase: learner lab }
  viejo: { proveedor: aws, perfil: viejo, region: us-west-2, clase: learner lab }
  sin: { proveedor: aws, perfil: ya-no-esta, region: us-east-1 }
`
const programas = { aws: `#!/bin/sh
case "$*" in
"configure list-profiles"*) printf 'aula\\nlab\\nviejo\\nacademy\\n'; exit;;
"configure get sso_session --profile aula"*) echo instituto; exit;;
"configure get "*) exit 1;;
"sso login"*) echo 'abre el navegador'; exit \${SSO:-0};;
"sts "*"--profile viejo"*) echo 'An error occurred (ExpiredToken) when calling the GetCallerIdentity operation: no' >&2; exit 254;;
esac
exec '${join(import.meta.dir, '../aws-falso/aws')}' "$@"
` }
const base = { vista: 'contexto', conAws: true, programas, archivos: { 'contextos.yaml': contextos } }

for (const tamaño of [[140, 40], [80, 24], [56, 30]] as [number, number][]) {
  test(`recorrer, ver órdenes, elegir y quitar, en ${tamaño.join('x')}`, async () => {
    const vistas = await conducir({ ...base, tamaño, teclas: 'j v j k v V V G g a x d s G d j d d Enter j Enter ? Escape Tab' }, (go, ts) => {
      expect(ts.leer('.')).toEqual(go.leer('.'))
    })
    expect(vistas.join('\n')).toContain('temporales')
    expect(vistas.join('\n')).toContain('d otra vez para quitar')
  }, 240_000)
}

test('uno nuevo: el nombre, un bloque que no vale, pegar otra vez y conectado', async () => {
  const vistas = await conducir({
    ...base, tamaño: [110, 40],
    teclas: 'n Enter p r x BSpace _ 1 Enter ~x BSpace [default] Enter aws_access_key_id=ASIAEJEMPLO12345 Enter ~Enter r aws_access_key_id=ASIAEJEMPLO12345 Enter aws_secret_access_key=simulada Enter aws_session_token=token Enter ~Enter v v Enter G Escape',
  })
  const todo = vistas.join('\n')
  expect(todo).toContain('001  CONTEXTO · pr_1 · pegar credenciales')
  expect(todo).toContain('pr_1')
  expect(todo).not.toContain('simulada')
}, 240_000)

// Si la orden falla, Go solo dice «exit status 1».
test('iniciar sesión, y lo que no se conecta así', async () => {
  for (const [entorno, ver] of [['', 'v'], ['SSO=1', '~v']]) await conducir({ ...base, tamaño: [120, 40], entorno, teclas: `p Escape ~s ${ver} Enter G s k p Escape Escape` })
}, 240_000)

test('sin contextos, sin aws y con un archivo roto', async () => {
  const nadie = { aws: '#!/bin/sh\nexit 0\n' }
  await conducir({ vista: 'contexto', conAws: true, programas: nadie, tamaño: [100, 30], teclas: 'j v d ~Enter j n Escape' })
  await conducir({ vista: 'contexto', tamaño: [100, 30], archivos: { 'contextos.yaml': contextos }, teclas: 'j v d s Escape' })
  await conducir({ vista: 'contexto', conAws: true, tamaño: [100, 30], archivos: { 'contextos.yaml': 'a: [' }, teclas: 'j n Escape Tab' })
}, 240_000)

test('de una línea que no se reconoce no asoma nada', async () => {
  const p = abrir('nubeiro-ts', { ...base, tamaño: [110, 40], teclas: '' })
  try {
    for (const [t, sale] of [['', '▸ aula'], ['n', 'nombre del contexto'], ['x', 'x▏'], ['Enter', 'pega y pulsa enter dos veces'], ['%trozo-de-un-secreto|otra=secreta|', '│ ············\n  │ ·'], ['aws_secret_access_key=mia', 'aws_secret_access_key=···']]) {
      if (t) p.pulsar(t)
      for (const fin = Date.now() + 10_000; !p.ver().includes(sale) && Date.now() < fin;) await Bun.sleep(30)
    }
    expect(p.ver()).toContain('pegar credenciales')
    expect(p.ver().match(/│ (.*)/g)).toEqual(['│ ············', '│ ············', '│ aws_secret_access_key=············'])
  } finally { p.cerrar() }
}, 240_000)

// Go enseña el resultado y atiende sus teclas a la vez. Con la sesión tardando, un fallo a
// la vista que aún no las atiende se traga lo que se pega después.
test('un bloque que falla no se enseña hasta que se puede pegar otra vez', async () => {
  const lenta = { aws: programas.aws.replace('case "$*" in', 'case "$*" in\n"sts "*) [ ! -e "$AWS_FALSO_DIR/lenta" ] || /bin/sleep 1.5;;\nesac\ncase "$*" in') }
  const ts = abrir('nubeiro-ts', { ...base, programas: lenta, tamaño: [120, 40], teclas: '' })
  const hasta = async (texto: string) => {
    for (const fin = Date.now() + 15_000; Date.now() < fin; await Bun.sleep(25)) if (ts.ver().includes(texto)) return ts.ver()
    throw new Error(`no apareció «${texto}»:\n${ts.ver()}`)
  }
  try {
    await hasta('▸ aula')
    ts.pulsar('n')
    await hasta('nombre del contexto')
    for (const t of ['curso', 'Enter']) ts.pulsar(t)
    await hasta('pega y pulsa enter dos veces')
    ts.pulsar('@lenta')
    for (const t of ['aws_secret_access_key=x', 'Enter', 'Enter']) ts.pulsar(t)
    await hasta('guardando y comprobando')
    await Bun.sleep(300)
    ts.pulsar('r') // repinta mientras se comprueba
    expect(await hasta('falta «aws_access_key_id»')).toContain('r pegar otra vez')
    ts.pulsar('r')
    await hasta('pega y pulsa enter dos veces')
    ts.pulsar('aws_access_key_id=y')
    expect(await hasta('aws_access_key_id=')).not.toContain('falta «')
  } finally { ts.cerrar() }
}, 240_000)
