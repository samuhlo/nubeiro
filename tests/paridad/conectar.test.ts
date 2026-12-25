import { expect, test } from 'bun:test'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { tmpdir } from 'node:os'

const valores = ['EJEMPLO1234', 'simulada-sin-valor', 'prueba=sin=valor']
const bloque = `[default]\naws_access_key_id=${valores[0]}\naws_secret_access_key = ${valores[1]}\naws_session_token=${valores[2]}\n`

function ejecutar(programa: string, args: string[], entrada: string, falla: string, clase: string, proveedor?: string, responde: Record<string, string> = {}) {
  const hogar = mkdtempSync(join(tmpdir(), 'conectar '))
  try {
    const dir = join(hogar, '.config/nubeiro')
    const archivo = join(dir, 'contextos.yaml')
    mkdirSync(dir, { recursive: true })
    if (proveedor) {
      mkdirSync(join(dir, 'aws'))
      writeFileSync(join(dir, 'aws/proveedor.yaml'), proveedor)
    }
    if (clase) writeFileSync(archivo, `actual: curso\ncontextos:\n  curso: {proveedor: aws, clase: ${clase}${clase.includes('perfil:') ? '' : ', perfil: academy'}, region: us-east-1, real: no}\n`)
    symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
    const falso = join(process.cwd(), 'tests/aws-falso/aws')
    writeFileSync(join(hogar, 'aws'), `#!/bin/sh
if [ "$1" = sts ] && [ -n "$FALSO_CODIGO" ]; then
  echo "aws $* · $AWS_EC2_METADATA_DISABLED $TZ" >> "$HOME/ordenes.log"
  printf '%s' "$FALSO_SALIDA"
  printf '%s' "$FALSO_ERROR" >&2
  exit "$FALSO_CODIGO"
fi
if [ "$FALLA" = escribir ] && [ "$3" = aws_secret_access_key ]; then
  echo "rechazado: $4" >&2
  exit 1
fi
exec "$FALSO" "$@"
`, { mode: 0o700 })
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${programa}`, 'conectar', ...args], {
      cwd: hogar, stdin: Buffer.from(entrada), timeout: 5000,
      env: { HOME: hogar, PATH: hogar, AWS_FALSO_DIR: hogar, AWS_FALSO_FALLA: falla, FALSO: falso, FALLA: falla, ...responde },
    })
    const salida = p.stdout.toString(), error = p.stderr.toString()
    const datos = existsSync(archivo) ? readFileSync(archivo, 'utf8') : ''
    for (const valor of valores) expect((salida + error + datos).includes(valor)).toBe(false)
    if (datos.includes('conectado:')) expect(statSync(archivo).mode & 0o777).toBe(0o600)
    const log = readFileSync(join(hogar, 'ordenes.log'), 'utf8')
    return { salida, error, codigo: p.exitCode, datos: datos.replace(/conectado: [^\n]+/, 'conectado: FECHA'), log }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
}

const anidada = { FALSO_CODIGO: '0', FALSO_SALIDA: '{"Sesion":{"Cuentas":["123456789012"],"Nombre":"equipo/alumna"}}' }
for (const [patron, esperado] of [['^equipo/(.+)$', 'alumna'], ['[', 'equipo/alumna'], ['otro/(.+)', 'equipo/alumna'],
  ['(?i)^EQUIPO/(?P<quien>.+)$', 'alumna'], ['(nadie)?equipo', '']]) {
  test(`conectar: identidad y cuenta anidadas del proveedor propio, patrón ${patron}`, () => {
    const propio = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/aws/proveedor.yaml'), 'utf8')
      .replace('cuenta: Account', 'cuenta: Sesion.Cuentas[0]').replace('identidad: Arn', 'identidad: Sesion.Nombre')
      .replace(/  corta: .+/, () => `  corta: '${patron}'`).replace('origen: STS', 'origen: Directorio')
    const probar = (bin: string) => ejecutar(bin, ['--ordenes'], '', '', 'sso', propio, anidada)
    const base = probar('go9')
    expect(base.codigo).toBe(0)
    expect(base.salida).toContain('1234 5678 9012')
    expect(base.salida).toContain('[Directorio]')
    expect(base.salida).toMatch(new RegExp(`identidad +${esperado && esperado + ' +'}\\[Directorio\\]`))
    expect(base.datos).toContain('123456789012')
    expect(probar('nubeiro-ts')).toEqual(base)
  })
}

const fallo = (codigo: string, mensaje: string) => `An error occurred (${codigo}) when calling the GetCallerIdentity operation: ${mensaje}`
for (const [titulo, error, esperado] of [
  ['caducada', fallo('ExpiredToken', 'token'), 'la sesión ha caducado'],
  ['sin permiso', fallo('AccessDenied', 'denied'), 'no tienes permiso para esto en esta cuenta'],
  ['sin traducir', fallo('Raro', 'en inglés'), 'en inglés'],
  ['mensaje partido', fallo('Raro', 'sigue:') + '\n  aquí\n  y aquí', 'sigue: aquí y aquí'],
  ['sin código', '\nUnable to locate credentials. You can configure them', 'este perfil no tiene credenciales'],
  ['texto suelto', '\nprimera\nsegunda', 'primera'],
  ['sin mensaje', ' ', 'salida 254 sin mensaje'],
]) {
  test(`conectar: dice en claro por qué no vale la identidad, ${titulo}`, () => {
    const probar = (bin: string) => ejecutar(bin, [], '', '', 'sso', undefined, { FALSO_CODIGO: '254', FALSO_ERROR: error })
    const base = probar('go9')
    expect(base.codigo).toBe(1)
    expect(base.salida).toEndWith(`reason: ${esperado}\n`)
    expect(probar('nubeiro-ts')).toEqual(base)
  })
}

test('conectar: repone el perfil de un contexto que lo había perdido', () => {
  const perdido = 'learner lab, perfil: fantasma'
  const base = ejecutar('go9', ['--ordenes'], bloque, '', perdido)
  expect(base.codigo).toBe(0)
  expect(base.log).toContain('configure set region us-east-1 --profile fantasma')
  expect(ejecutar('nubeiro-ts', ['--ordenes'], bloque, '', perdido)).toEqual(base)
})

for (const respuesta of ['', 'hola', '{"Account":', '["a"]', '{"Account":123456789012,"Arn":true}', '{"Account":{"b":1,"a":"<x>"}}']) {
  test(`conectar: respuesta de identidad inesperada «${respuesta}»`, () => {
    const probar = (bin: string) => ejecutar(bin, [], '', '', 'sso', undefined, { FALSO_CODIGO: '0', FALSO_SALIDA: respuesta })
    const base = probar('go9')
    expect(base.codigo).toBe(0)
    expect(probar('nubeiro-ts')).toEqual(base)
  })
}

for (const [dura, esperado] of [['90m', '1 h 30 min'], ['2h', '2 h'], ['1h0m30s', '1 h'], ['45m', '45 min']]) {
  test(`conectar: duración propia de la clase, ${dura}`, () => {
    const propio = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/aws/proveedor.yaml'), 'utf8').replace('dura: 4h', `dura: ${dura}`)
    const probar = (bin: string) => ejecutar(bin, [], bloque, '', 'learner lab', propio)
    const base = probar('go9')
    expect(base.salida).toContain(`en unas ${esperado}, contadas desde ahora`)
    expect(probar('nubeiro-ts')).toEqual(base)
  })
}

for (const [titulo, args, entrada, falla, clase, codigo] of [
  ['perfil nuevo', ['nuevo', '--ordenes'], bloque, '', '', 0],
  ['región elegida', ['--region=us-west-2', 'academy'], bloque, '', '', 0],
  ['incompleto', ['academy'], bloque.split('aws_session_token')[0], '', '', 1],
  ['escritura rechazada', ['academy', '--ordenes'], bloque, 'escribir', '', 1],
  ['sesión fallida', [], bloque, 'sts get-caller-identity=ExpiredToken', '', 1],
  ['comprobación fallida', [], bloque, 'iam get-role=Denied', '', 1],
  ['emulador', [], bloque, '', 'emulador', 1],
  ['sso', [], '', '', 'sso', 0],
] as const) {
  test(`conectar: ${titulo}`, () => {
    const base = ejecutar('go9', [...args], entrada, falla, clase)
    expect(base.codigo).toBe(codigo)
    if (titulo === 'incompleto' || clase) expect(base.log).not.toContain('configure set')
    expect(ejecutar('nubeiro-ts', [...args], entrada, falla, clase)).toEqual(base)
  })
}
