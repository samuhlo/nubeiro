import { expect, test } from 'bun:test'
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const doble = `#!/bin/sh
programa=\${0##*/}
printf '%s' "$programa" >> "$LLAMADAS"
printf ' <%s>' "$@" >> "$LLAMADAS"
printf '\\n' >> "$LLAMADAS"
case "$programa $*" in
  'ssh -o '*macmini' sh -s')
    guion=$(/bin/cat)
    printf '%s\\n' "$guion" >> "$LLAMADAS"
    case "$guion" in
      *'uname -s'*)
        if [ "$CASO" = ausente ]; then echo 'sin conexión' >&2; exit 255; fi
        printf '/Users/prueba\\nDarwin\\narm64\\n501\\n20\\n';;
      *'command -v'*) if [ "$CASO" = falta ]; then echo docker; fi;;
      *'docker ps -q'*)
        if [ "$CASO" = fallo ]; then echo 'no responde docker' >&2; exit 1; fi
        if [ "$CASO" != parado ]; then echo id; fi;;
      *'docker run --rm'*) echo 'Version: 1.2.3';;
      *'docker stop'*) if [ "$CASO" = ocupado ]; then echo ocupado >&2; exit 1; fi;;
      *'docker ps -aq'*) :;;
      *) exit 92;;
    esac;;
  'ssh -S '*'-O check macmini') if [ "$CASO" = cerrado ]; then exit 1; fi;;
  'ssh -S '*'-O exit macmini') if [ "$CASO" = cierre ]; then echo 'no se cerró' >&2; exit 1; fi;;
  'curl '*https://127.0.0.1:9297/__admin/health) if [ "$CASO" != cerrado ]; then echo ok; fi;;
  'aws configure get endpoint_url --profile emulador') if [ "$CASO" = externo ] || [ "$CASO" = ajeno ]; then echo https://example.org; else echo https://127.0.0.1:9297; fi;;
  'aws sts get-caller-identity '*) if [ "$CASO" = caducado ]; then echo InvalidClientTokenId >&2; exit 1; fi; echo '{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:root"}';;
  *) exit 91;;
esac
`

function simular(bin: string, accion: string, caso: string, ver = true) {
  const casa = mkdtempSync(join(tmpdir(), 'remoto-'))
  const ficheros = join(casa, '.aws/emulator/9297')
  try {
    if (caso === 'enlace') {
      mkdirSync(join(casa, '.aws/emulator'), { recursive: true })
      mkdirSync(join(casa, 'ajenos'))
      symlinkSync(join(casa, 'ajenos'), ficheros)
    } else mkdirSync(ficheros, { recursive: true })
    if (caso !== 'externo') {
      mkdirSync(join(casa, '.config/nubeiro'), { recursive: true })
      writeFileSync(join(casa, '.config/nubeiro/contextos.yaml'), 'contextos:\n  emulador: { proveedor: aws, perfil: emulador, clase: emulador, region: us-east-1 }\n')
    }
    for (const nombre of ['ca.pem', 'emulator_credentials', 'ajeno']) writeFileSync(join(ficheros, nombre), 'prueba')
    for (const programa of ['ssh', 'aws', 'docker', 'curl', 'scp']) writeFileSync(join(casa, programa), doble, { mode: 0o700 })
    writeFileSync(join(casa, 'llamadas'), '')
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'emulador', accion, ...ver ? ['--ordenes'] : []], {
      cwd: casa, env: { HOME: casa, PATH: casa, CASO: caso, LLAMADAS: join(casa, 'llamadas') }, stdin: 'ignore',
    })
    const normalizar = (b: Buffer) => b.toString().replaceAll(casa, '<casa>')
    return { codigo: p.exitCode, salida: normalizar(p.stdout), error: normalizar(p.stderr), llamadas: normalizar(readFileSync(join(casa, 'llamadas'))), quedan: readdirSync(ficheros).sort() }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

for (const accion of ['estado', 'parar']) for (const caso of ['parado', 'activo', 'cerrado', 'ausente', 'falta', 'fallo', ...accion === 'parar' ? ['ocupado'] : []]) {
  test(`emulador ${accion}: ${caso}`, () => {
    const base = simular('go9', accion, caso)
    expect(base.codigo).toBe(['parado', 'activo', 'cerrado'].includes(caso) ? 0 : 1)
    expect(base.llamadas).not.toMatch(/^docker </m)
    expect(base.quedan).toHaveLength(accion === 'parar' && !base.codigo ? 1 : 3)
    expect(base.quedan).toContain('ajeno')
    expect(simular('nubeiro-ts', accion, caso)).toEqual(base)
  })
}

for (const caso of ['ajeno', 'caducado']) test(`estado con perfil ${caso}`, () => {
  const base = simular('go9', 'estado', caso, false)
  expect(base.codigo).toBe(0)
  if (caso === 'ajeno') expect(base.llamadas).not.toContain('aws <sts>')
  expect(simular('nubeiro-ts', 'estado', caso, false)).toEqual(base)
})

test('estado no consulta la cuenta con destino externo aunque todavía no haya contextos guardados', () => {
  const r = simular('nubeiro-ts', 'estado', 'externo', false)
  expect(r.llamadas).not.toContain('aws <sts>')
  expect(r.salida).toContain('sin endpoint')
})

test('parar no borra los ficheros de otra carpeta ni da por cerrado un túnel que falló', () => {
  const enlace = simular('nubeiro-ts', 'parar', 'enlace')
  expect(enlace.codigo).toBe(1)
  expect(enlace.quedan).toEqual(['ajeno', 'ca.pem', 'emulator_credentials'])
  const cierre = simular('nubeiro-ts', 'parar', 'cierre')
  expect(cierre.codigo).toBe(1)
  expect(cierre.error).toContain('paso: túnel · reason: no se cerró')
  expect(cierre.salida).not.toContain('cerrado')
})

function probar(bin: string, opciones: string, dobles: boolean) {
  const casa = mkdtempSync(join(tmpdir(), "emulador de 'prueba' "))
  try {
    if (dobles) for (const programa of ['ssh', 'aws', 'docker', 'curl', 'scp']) {
      writeFileSync(join(casa, programa), '#!/bin/sh\necho "$0" >> "$HOME/lanzados"\nexit 41\n', { mode: 0o700 })
    }
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'emulador', ...opciones.split(' ').filter(Boolean)], {
      cwd: casa, env: { HOME: casa, PATH: casa, XDG_RUNTIME_DIR: join(casa, 'túnel') }, stdin: 'ignore',
    })
    const normalizar = (b: Buffer) => b.toString().replaceAll(casa.replaceAll("'", "'\\''"), "<casa>'\\''").replaceAll(casa, '<casa>')
    return { codigo: p.exitCode, salida: normalizar(p.stdout), error: normalizar(p.stderr), archivos: readdirSync(casa).sort() }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

for (const opciones of ['', 'estado', 'parar', 'vaciar', 'arrancar', '--en-seco', 'arrancar --en-seco --reconstruir', '-en-seco parar', 'vaciar --ordenes --en-seco', 'mal', 'estado mal', '--otra', '--en-seco=no']) {
  test(`emulador ${opciones}: plan sin procesos o rechazo antes de conectar`, () => {
    const seco = opciones.includes('en-seco')
    const base = probar('go9', opciones, seco)
    expect(base.archivos).not.toContain('lanzados')
    if (opciones.startsWith('arrancar --')) {
      expect(base.salida).toContain('127.0.0.1:9297:127.0.0.1:9297 macmini')
      expect(base.salida).toContain('LabInstanceProfile')
    }
    expect(probar('nubeiro-ts', opciones, seco)).toEqual(base)
  })
}
