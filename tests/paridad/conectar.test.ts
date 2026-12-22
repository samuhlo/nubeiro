import { expect, test } from 'bun:test'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { tmpdir } from 'node:os'

const valores = ['EJEMPLO1234', 'simulada-sin-valor', 'prueba=sin=valor']
const bloque = `[default]\naws_access_key_id=${valores[0]}\naws_secret_access_key = ${valores[1]}\naws_session_token=${valores[2]}\n`

function ejecutar(programa: string, args: string[], entrada: string, falla: string, clase: string) {
  const hogar = mkdtempSync(join(tmpdir(), 'conectar '))
  try {
    const dir = join(hogar, '.config/nubeiro')
    const archivo = join(dir, 'contextos.yaml')
    mkdirSync(dir, { recursive: true })
    if (clase) writeFileSync(archivo, `actual: curso\ncontextos:\n  curso: {proveedor: aws, perfil: academy, clase: ${clase}, region: us-east-1, real: no}\n`)
    symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
    const falso = join(process.cwd(), 'tests/aws-falso/aws')
    writeFileSync(join(hogar, 'aws'), `#!/bin/sh
if [ "$FALLA" = escribir ] && [ "$3" = aws_secret_access_key ]; then
  echo "rechazado: $4" >&2
  exit 1
fi
exec "$FALSO" "$@"
`, { mode: 0o700 })
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${programa}`, 'conectar', ...args], {
      cwd: hogar, stdin: Buffer.from(entrada), timeout: 5000,
      env: { HOME: hogar, PATH: hogar, AWS_FALSO_DIR: hogar, AWS_FALSO_FALLA: falla, FALSO: falso, FALLA: falla },
    })
    const salida = p.stdout.toString(), error = p.stderr.toString()
    const datos = existsSync(archivo) ? readFileSync(archivo, 'utf8') : ''
    for (const valor of valores) expect((salida + error + datos).includes(valor)).toBe(false)
    if (datos.includes('conectado:')) expect(statSync(archivo).mode & 0o777).toBe(0o600)
    const log = readFileSync(join(hogar, 'ordenes.log'), 'utf8')
    return { salida, error, codigo: p.exitCode, datos: datos.replace(/conectado: [^\n]+/, 'conectado: FECHA'), log }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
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
