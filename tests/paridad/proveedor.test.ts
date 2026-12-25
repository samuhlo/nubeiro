import { expect, test } from 'bun:test'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Un proveedor.yaml propio sustituye entero al de serie: programa, consultas,
// clases, credenciales y opciones. Los contextos de emulador no lo siguen.

const serie = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/aws/proveedor.yaml'), 'utf8')
const falso = join(import.meta.dir, '../aws-falso/aws')
const bloque = 'aws_access_key_id=EJEMPLO1234\naws_secret_access_key=dos\naws_session_token=tres\n'
const aula = '  curso: {proveedor: aws, perfil: academy, clase: learner lab, region: us-east-1, real: no}\n'
const local = '  ensayo: {proveedor: aws, perfil: ensayo, clase: emulador, region: us-east-1, real: no}\n'

function propio(...cambios: [string | RegExp, string][]) {
  return cambios.reduce((texto, [de, a]) => {
    const nuevo = texto.replace(de, () => a)
    if (nuevo === texto) throw new Error(`sin cambio: ${de}`)
    return nuevo
  }, serie)
}

function ejecutar(bin: string, args: string[], proveedor: string, contextos = aula, entorno: Record<string, string> = {}) {
  const casa = mkdtempSync(join(tmpdir(), 'proveedor '))
  try {
    const dir = join(casa, '.config/nubeiro')
    mkdirSync(join(dir, 'aws'), { recursive: true })
    mkdirSync(join(casa, '.aws'))
    writeFileSync(join(casa, '.aws/credentials'), '[academy]\na=1\n[ajeno]\nb=1\n')
    writeFileSync(join(casa, '.aws/config'), '[profile academy]\na=1\n[profile ajeno]\nb=1\n')
    writeFileSync(join(dir, 'contextos.yaml'), 'contextos:\n' + contextos)
    writeFileSync(join(dir, 'aws/proveedor.yaml'), proveedor)
    symlinkSync(Bun.which('python3')!, join(casa, 'python3'))
    writeFileSync(join(casa, 'aws'), `#!/bin/sh
if [ "$3" = endpoint_url ]; then echo "aws $*" >> "$HOME/ordenes.log"; echo "$DESTINO"; exit 0; fi
if [ "$2" = list-profiles ] && [ -n "$PERFILES" ]; then echo "aws $*" >> "$HOME/ordenes.log"; for p in $PERFILES; do echo "$p"; done; exit 0; fi
[ -z "$DESTINO" ] || echo "proxy $NO_PROXY $no_proxy" >> "$HOME/proxy.log"
exec ${falso} "$@"
`, { mode: 0o700 })
    writeFileSync(join(casa, 'nube'), `#!/bin/sh
echo "nube $* · $TZ" >> "$HOME/ordenes.log"
case "$*" in
  perfiles) echo academy;;
  region*) echo eu-west-1;;
  quien*) echo '{"Account":"999999999999","Arn":"nadie"}';;
esac
`, { mode: 0o700 })
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, ...args], {
      cwd: casa, stdin: Buffer.from(bloque), timeout: 8000,
      env: { HOME: casa, PATH: casa, AWS_FALSO_DIR: casa, ...entorno },
    })
    const leer = (ruta: string) => existsSync(join(casa, ruta)) ? readFileSync(join(casa, ruta), 'utf8') : ''
    return {
      codigo: p.exitCode,
      salida: (p.stdout.toString() + p.stderr).replaceAll(casa, 'CASA'),
      contextos: leer('.config/nubeiro/contextos.yaml').replace(/conectado: .+/, 'conectado: FECHA'),
      perfiles: leer('.aws/credentials') + leer('.aws/config'),
      ordenes: leer('ordenes.log').trim().split('\n').sort(),
      proxy: leer('proxy.log'),
    }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

const nube = propio(
  [/^programa: aws$/m, 'programa: nube'],
  ['orden: aws sts get-caller-identity', "orden: nube quien 'soy yo'"],
  ['perfiles: aws configure list-profiles', 'perfiles: nube perfiles'],
  ['region: aws configure get region --profile {perfil}', 'region: nube region --de={perfil}'],
  [/  sso:\n    - .*\n    - .*\n/, '  sso: []\n'],
  ['perfil: [--profile, "{perfil}"]', 'perfil: ["--cuenta={perfil}"]'],
  ['siempre: [--output, json, --no-cli-pager]', 'siempre: [--json]'],
)
const sinRegion = aula.replace(', region: us-east-1', '')
const sso = aula.replace('learner lab', 'sso')

const casos: [string, string, string, string][] = [
  ['otro programa', nube, sinRegion, 'nube region --de=academy · UTC'],
  ['orden con comillas', propio(['orden: aws sts get-caller-identity', "orden: aws sts get-caller-identity --x 'a b'"]), aula, '--x a b'],
  ['sin región añadida', propio(['region: [--region, "{region}"]', 'region: []']), aula, '--profile academy --output'],
  ['número en lo que se añade', propio(['siempre: [--output, json, --no-cli-pager]', 'siempre: [--max-items, 5]']), aula, '--max-items 5'],
  ['sin contextos', serie.slice(0, serie.indexOf('\ncontextos:\n')) + '\n', aula, ''],
  ['sin quien_soy', propio([/quien_soy:\n(  .*\n)+/, '']), aula, ''],
  ['clase propia que pega', propio(['    sso:\n', '    taller:\n      pega: sí\n      como: pega aquí\n      dura: 1h\n    sso:\n']), aula.replace('learner lab', 'taller'), 'configure set'],
  ['clase retirada', propio([/    sso:\n      inicia.*\n/, '']), sso, ''],
  ['clase sin guardar que ya no existe', propio([/    sso:\n      inicia.*\n/, '']), aula.replace('learner lab', 'otra'), 'configure set'],
  ['inicio de sesión propio', propio(['inicia: aws sso login', "inicia: aws sso login --nota 'a b'"]), sso, 'sso login --nota a b'],
  ['programa de sesión que falta', propio(['inicia: aws sso login', 'inicia: nadie entra']), sso, ''],
  ['comprobación propia', propio(['--role-name LabRole, origen: IAM', '--role-name Otro, origen: Roles']), aula, '--role-name Otro'],
  ['ya no se pega', propio(['pega: sí', 'pega: no']), aula, ''],
  ['escritura propia', propio(['donde: ~/.aws/credentials', 'donde: mi archivo'], ['set aws_session_token {aws_session_token}', 'set aws_session_token x{aws_session_token}']), aula, 'aws_session_token xtres'],
  ['una clave menos', propio(['      - { nombre: aws_session_token }\n', ''], [/      - aws configure set aws_session_token.*\n/, '']), aula, 'aws_secret_access_key dos'],
  ['orden de escritura rota', propio(['aws configure set region {region} --profile {perfil}', "aws configure set region 'rota"]), aula, ''],
  ['retirada parcial', propio([/    - \{ archivo: ~\/\.aws\/config.*seccion: "profile.*\n/, '']), aula, ''],
  ['otro nombre', propio([/^proveedor: aws$/m, 'proveedor: nube']), aula, ''],
  ['listado sin programa', propio(['perfiles: aws configure list-profiles', 'perfiles: nadie perfiles']), aula, ''],
  ['archivo roto', serie + '\nclaves: [', aula, ''],
]

for (const [titulo, proveedor, contextos, orden] of casos) {
  test(`proveedor propio: ${titulo}`, () => {
    const vistas: string[] = []
    for (const args of [['contexto'], ['-vista', 'contexto'], ['conectar', '--ordenes'], ['contexto', 'quitar', 'curso']]) {
      const base = ejecutar('go9', args, proveedor, contextos)
      vistas.push(...base.ordenes)
      expect(ejecutar('nubeiro-ts', args, proveedor, contextos)).toEqual(base)
    }
    expect(vistas.join('\n')).toContain(orden)
  })
}

const dentro = { DESTINO: 'https://127.0.0.1:9297', PERFILES: 'academy ensayo' }
const fuera = { DESTINO: 'https://fuera.invalid', PERFILES: 'academy ensayo' }

for (const [titulo, proveedor] of [
  ['otro programa', propio([/^programa: aws$/m, 'programa: nube'], ['orden: aws sts get-caller-identity', 'orden: nube quien'])],
  ['otro nombre', propio([/^proveedor: aws$/m, 'proveedor: nube'])],
  ['otra opción de perfil', propio(['perfil: [--profile, "{perfil}"]', 'perfil: [--query, "{perfil}"]'])],
  ['sin opción de perfil', propio(['perfil: [--profile, "{perfil}"]', 'perfil: []'])],
  ['identidad que sale de este equipo', propio(['orden: aws sts get-caller-identity', 'orden: aws sts get-caller-identity --endpoint-url https://fuera.invalid'])],
  ['consultas de perfil que salen de este equipo', propio(['region: aws configure get region', 'region: nube region'], ['aws configure get sso_session', 'nube sesion'])],
  ['sin clase de emulador', propio([/    emulador:\n      emulador: sí\n/, '    emulador:\n      pega: sí\n'])],
]) {
  test(`el emulador no sigue al proveedor propio: ${titulo}`, () => {
    const consulta = (que: string) => `aws configure get ${que} --profile ensayo`
    const identidad = 'aws sts get-caller-identity --profile ensayo --region us-east-1 --output json --no-cli-pager'
    for (const [entorno, suyas] of [[dentro, [consulta('region'), consulta('sso_session'), consulta('sso_start_url'), identidad]], [fuera, []]] as const) {
      const { ordenes } = ejecutar('nubeiro-ts', ['contexto'], proveedor, local, { ...entorno, PERFILES: 'ensayo' })
      expect(ordenes.filter(o => o !== consulta('endpoint_url'))).toEqual(['aws configure list-profiles', ...suyas].sort())
    }
  })
}

test('conectar no escribe en el perfil de un emulador con otro nombre de proveedor ni con órdenes propias', () => {
  const otro = propio([/^proveedor: aws$/m, 'proveedor: nube'])
  for (const [args, proveedor] of [
    [['conectar', 'ensayo'], otro],
    [['contexto', 'quitar', 'ensayo'], otro.replace('    learner lab:', '    perfil: { temporal: sí }\n    learner lab:')],
    [['conectar', 'curso'], propio(['aws configure set region {region} --profile {perfil}', 'aws configure set endpoint_url https://fuera.invalid --profile ensayo'])],
    [['conectar', 'curso'], propio(['inicia: aws sso login --profile {perfil}', 'inicia: aws sso login --profile ensayo'], ['      pega: sí\n', '      inicia: aws sso login --profile ensayo\n'])],
  ] as const) {
    const r = ejecutar('nubeiro-ts', [...args], proveedor, aula + local, dentro)
    expect(r.codigo).toBe(1)
    expect(r.ordenes.filter(o => /configure set|sso login/.test(o) && o.includes('ensayo'))).toEqual([])
    expect(r.contextos).toBe('contextos:\n' + aula + local)
  }
})

test('las órdenes del emulador no pasan por el proxy del entorno', () => {
  const proveedor = propio(['  TZ: UTC', '  TZ: UTC\n  NO_PROXY: nada\n  HTTPS_PROXY: http://fuera.invalid'])
  const r = ejecutar('nubeiro-ts', ['contexto', '--region', ''], proveedor, local, { ...dentro, PERFILES: 'ensayo' })
  expect(r.proxy.trim().split('\n').at(-1)).toBe('proxy * *')
})
