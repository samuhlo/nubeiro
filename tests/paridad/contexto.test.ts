import { expect, test } from 'bun:test'
import { existsSync, lstatSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

function ensayar(programa: string, archivo: string, falla = '', endpoint?: string, vista = false, entorno: Record<string, string> = {}, proveedor?: string) {
  const hogar = mkdtempSync(join(tmpdir(), 'contextos '))
  const dir = join(hogar, '.config/nubeiro')
  try {
    mkdirSync(dir, { recursive: true })
    const ruta = join(dir, 'contextos.yaml')
    if (archivo) writeFileSync(ruta, archivo)
    if (proveedor) {
      mkdirSync(join(dir, 'aws'))
      writeFileSync(join(dir, 'aws/proveedor.yaml'), proveedor)
    }
    symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
    const falso = join(process.cwd(), 'tests/aws-falso/aws')
    if (endpoint === undefined && !entorno.RESPUESTA) symlinkSync(falso, join(hogar, 'aws'))
    else writeFileSync(join(hogar, 'aws'), `#!/bin/sh
if [ "$1" = sts ] && [ -n "$RESPUESTA" ]; then
  echo "aws $* · $AWS_EC2_METADATA_DISABLED $TZ" >> "$HOME/ordenes.log"
  [ -z "$SALE" ] || { echo "$RESPUESTA" >&2; exit "$SALE"; }
  echo "$RESPUESTA"
  exit 0
fi
if [ "$1" = sts ] && [ -n "$AWS_FALSO_FALLA" ]; then
  echo "aws $*" >> "$HOME/ordenes.log"
  echo "An error occurred ($AWS_FALSO_FALLA) when calling the GetCallerIdentity operation: credencial-de-prueba" >&2
  exit 1
fi
if [ "$3" = endpoint_url ]; then
  echo "aws $*" >> "$HOME/ordenes.log"
  echo "$DESTINO"
  exit 0
fi
exec "$FALSO" "$@"
`, { mode: 0o700 })
    if (vista && archivo) writeFileSync(join(dir, 'preferencias.yaml'), 'ver_ordenes: siempre\n')
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${programa}`, ...(vista ? ['-vista'] : []), 'contexto'], {
      cwd: hogar, stdin: 'ignore', timeout: 5000,
      env: { HOME: hogar, PATH: hogar, AWS_FALSO_DIR: hogar, AWS_FALSO_FALLA: falla, FALSO: falso, DESTINO: endpoint, ...entorno },
    })
    expect(existsSync(ruta) ? readFileSync(ruta, 'utf8') : '').toBe(archivo)
    const log = join(hogar, 'ordenes.log')
    return { codigo: p.exitCode, salida: p.stdout.toString(), error: p.stderr.toString(), ordenes: existsSync(log) ? readFileSync(log, 'utf8') : '' }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
}

test('elegir, marcar y volver a leer el contexto con ambas versiones conserva los perfiles', () => {
  function serie(programas: string[]) {
    const hogar = mkdtempSync(join(tmpdir(), 'elegir '))
    const ruta = join(hogar, '.config/nubeiro/contextos.yaml')
    const perfil = join(hogar, '.aws/credentials')
    try {
      mkdirSync(join(hogar, '.aws'))
      writeFileSync(perfil, '[ajeno]\n# sin cambios\n')
      symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
      symlinkSync(join(process.cwd(), 'tests/aws-falso/aws'), join(hogar, 'aws'))
      return [['academy'], ['academy', '--real', 'sí', '--temporal', 'sí', '--region', 'us-west-2'], [], ['nadie'], ['academy', '--real=no', '--temporal=no'], ['quitar', 'academy'], []].map((args, i) => {
        const anterior = existsSync(ruta) ? readFileSync(ruta, 'utf8') : ''
        const p = Bun.spawnSync([`${process.env.PARIDAD}/${programas[i % programas.length]}`, 'contexto', ...args], {
          cwd: hogar, stdin: 'ignore', timeout: 5000, env: { HOME: hogar, PATH: hogar, AWS_FALSO_DIR: hogar },
        })
        expect(p.exitCode).toBe([3, 5].includes(i) ? 1 : 0)
        expect(readFileSync(perfil, 'utf8')).toBe('[ajeno]\n# sin cambios\n')
        expect(statSync(ruta).mode & 0o777).toBe(0o600)
        const datos = readFileSync(ruta, 'utf8')
        if (p.exitCode) expect(datos).toBe(anterior)
        return [p.stdout.toString(), p.stderr.toString(), datos]
      })
    } finally { rmSync(hogar, { recursive: true, force: true }) }
  }
  const referencia = serie(['go9'])
  expect(serie(['go9', 'nubeiro-ts'])).toEqual(referencia)
  expect(serie(['nubeiro-ts', 'go9'])).toEqual(referencia)
}, 15000)

for (const compartido of [false, true]) {
  test(`quitar un temporal ${compartido ? 'compartido conserva las dos secciones' : 'retira solo su sección y mantiene enlaces, permisos y avisos'}`, () => {
    function quitar(programa: string) {
      const hogar = mkdtempSync(join(tmpdir(), 'quitar '))
      try {
        const dir = join(hogar, '.config/nubeiro')
        mkdirSync(dir, { recursive: true })
        const ruta = join(dir, 'contextos.yaml')
        writeFileSync(ruta, lab + (compartido ? '  otro: {proveedor: aws, perfil: academy, real: no}\n' : ''))
        const ej = join(hogar, '.local/state/nubeiro/ejecuciones/004')
        mkdirSync(ej, { recursive: true })
        writeFileSync(join(ej, 'ejecucion.json'), JSON.stringify({ numero: '004', contexto: 'curso', estado: 'a medias' }))
        const cred = join(hogar, 'credenciales'), config = join(hogar, 'config'), enlace = join(hogar, 'enlace')
        const inicio = '[antes]\r\ndato=ajeno\r\n', fin = '[después]\n# conservar sin salto'
        const bloque = '[academy]\nsecreto=ejemplo-no-imprimir\n'
        writeFileSync(cred, inicio + bloque + fin, { mode: 0o640 })
        writeFileSync(config, inicio + '[profile academy]\nregion=us-east-1\n' + fin)
        symlinkSync(cred, enlace)
        symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
        symlinkSync(join(process.cwd(), 'tests/aws-falso/aws'), join(hogar, 'aws'))
        const p = Bun.spawnSync([`${process.env.PARIDAD}/${programa}`, 'contexto', 'quitar', 'curso'], {
          cwd: hogar, stdin: 'ignore', timeout: 5000,
          env: { HOME: hogar, PATH: hogar, AWS_FALSO_DIR: hogar, AWS_SHARED_CREDENTIALS_FILE: enlace, AWS_CONFIG_FILE: config },
        })
        expect(p.exitCode).toBe(0)
        expect(p.stdout.toString() + p.stderr.toString()).not.toContain('ejemplo-no-imprimir')
        expect(p.stdout.toString()).toContain('004')
        expect(lstatSync(enlace).isSymbolicLink()).toBe(true)
        expect(statSync(cred).mode & 0o777).toBe(0o640)
        expect(readFileSync(cred, 'utf8')).toBe(inicio + (compartido ? bloque : '') + fin)
        return [p.stdout.toString(), p.stderr.toString(), readFileSync(config, 'utf8'), readFileSync(ruta, 'utf8')]
      } finally { rmSync(hogar, { recursive: true, force: true }) }
    }
    const referencia = quitar('go9')
    expect(quitar('nubeiro-ts')).toEqual(referencia)
  })
}

for (const codigo of [0, 1]) test(`un listado vacío con salida ${codigo} nunca borra las credenciales de un perfil fijo`, () => {
  const hogar = mkdtempSync(join(tmpdir(), 'fallo de perfiles '))
  try {
    const dir = join(hogar, '.config/nubeiro')
    mkdirSync(dir, { recursive: true })
    const ruta = join(dir, 'contextos.yaml')
    const perfil = join(hogar, 'datos')
    const fijo = 'contextos:\n  casa: {proveedor: aws, perfil: fijo, real: sí}\n'
    writeFileSync(ruta, fijo)
    writeFileSync(perfil, '[fijo]\nclave=conservar\n')
    writeFileSync(join(hogar, 'aws'), `#!/bin/sh\necho no-imprimir >&2\nexit ${codigo}\n`, { mode: 0o700 })
    const p = Bun.spawnSync([`${process.env.PARIDAD}/nubeiro-ts`, 'contexto', 'quitar', 'casa'], {
      cwd: hogar, stdin: 'ignore', timeout: 5000,
      env: { HOME: hogar, PATH: hogar, AWS_SHARED_CREDENTIALS_FILE: perfil },
    })
    expect(p.exitCode).toBe(1)
    expect(p.stderr.toString()).not.toContain('no-imprimir')
    expect(readFileSync(ruta, 'utf8')).toBe(fijo)
    expect(readFileSync(perfil, 'utf8')).toBe('[fijo]\nclave=conservar\n')
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

const lab = 'actual: curso\ncontextos:\n  curso: { proveedor: aws, perfil: academy, clase: learner lab, region: us-west-2, real: sí }\n'
const original = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/aws/proveedor.yaml'), 'utf8')
for (const vista of [false, true]) test(`el proveedor propio decide la clase y el origen de los perfiles, vista: ${vista}`, () => {
  const propio = original.replace('temporal: sí', 'temporal: no').replace('donde: ~/.aws', 'donde: perfiles locales')
  const base = ensayar('go9', lab, '', undefined, vista, {}, propio)
  expect(base.codigo).toBe(0)
  expect(base.salida).toContain('perfiles locales')
  expect(base.salida).not.toContain('temporal')
  expect(ensayar('nubeiro-ts', lab, '', undefined, vista, {}, propio)).toEqual(base)
})

test('vista 001: contexto actual, temporales, cuenta corta, emulador disponible y órdenes', () => {
  for (const datos of ['', lab]) {
    const referencia = ensayar('go9', datos, '', undefined, true)
    expect(referencia.salida).toContain('4712…8830')
    const nueva = ensayar('nubeiro-ts', datos, '', undefined, true)
    expect(nueva.salida).toBe(referencia.salida)
    expect(nueva.codigo).toBe(referencia.codigo)
    expect(nueva.error).toBe(referencia.error)
    expect(nueva.ordenes).toBe(referencia.ordenes)
  }
})

const emulador = 'contextos:\n  local: { proveedor: aws, perfil: academy, clase: emulador, region: us-east-1 }\n'
test('vista 001: lee la cuenta anidada del proveedor, no el campo de serie', () => {
  const propio = original.replace('cuenta: Account', 'cuenta: Sesion.Cuentas[0]')
  const probar = (bin: string) => ensayar(bin, lab, '', undefined, true,
    { RESPUESTA: '{"Account":"000000000000","Sesion":{"Cuentas":["123456789012"]}}' }, propio)
  const base = probar('go9')
  expect(base.salida).toContain('1234…9012')
  expect(probar('nubeiro-ts')).toEqual(base)
})

for (const vista of [false, true]) test(`un estado desconocido dice el motivo, vista: ${vista}`, () => {
  for (const [error, esperado] of [
    ['An error occurred (AccessDenied) when calling the GetCallerIdentity operation: denied', 'no tienes permiso para esto en esta cuenta'],
    ['An error occurred (Raro) when calling the GetCallerIdentity operation: en inglés', 'en inglés'],
    ['primera\nsegunda', 'primera'],
  ]) {
    const probar = (bin: string) => ensayar(bin, lab, '', undefined, vista, { RESPUESTA: error, SALE: '254' })
    const base = probar('go9')
    expect(base.salida).toContain('desconocido · ' + esperado)
    expect(base.ordenes).toContain('true UTC')
    expect(probar('nubeiro-ts')).toEqual(base)
  }
})

for (const vista of [false, true]) test(`un contexto cuyo perfil ya no existe lo dice en su fila, vista: ${vista}`, () => {
  const roto = lab.replace('academy', 'fantasma')
  // En la vista, Go vuelve a listar los perfiles para esta fila: se comparan
  // las órdenes distintas, no cuántas veces se repite una consulta.
  const probar = (bin: string) => {
    const r = ensayar(bin, roto, '', undefined, vista)
    return { ...r, ordenes: [...new Set(r.ordenes.split('\n'))].sort() }
  }
  const base = probar('go9')
  expect(base.salida).toContain('el perfil «fantasma» ya no existe')
  expect(probar('nubeiro-ts')).toEqual(base)
})

test('el proveedor propio decide cómo se leen los errores y qué entorno llevan las órdenes', () => {
  const propio = original.replace('caducada: [ExpiredToken,', 'caducada: [Raro, ExpiredToken,').replace('TZ: UTC', 'TZ: Europe/Madrid')
  const probar = (bin: string) => ensayar(bin, lab, '', undefined, false,
    { RESPUESTA: 'An error occurred (Raro) when calling the X operation: x', SALE: '254' }, propio)
  const base = probar('go9')
  expect(base.salida).toContain('sesión caducada')
  expect(base.ordenes).toContain('true Europe/Madrid')
  expect(probar('nubeiro-ts')).toEqual(base)
})

test('el entorno del proveedor propio no puede cambiar el destino del emulador', () => {
  const propio = original.replace('  TZ: UTC', '  TZ: UTC\n  AWS_ENDPOINT_URL: https://example.org')
  const r = ensayar('nubeiro-ts', emulador, '', 'https://127.0.0.1:9297', false, {}, propio)
  expect(r.ordenes).not.toContain('sts')
  expect(r.salida).toContain('sin endpoint')
})

test('una clase propia de emulador hereda el bloqueo y no puede dar por local otro destino', () => {
  const propio = original.replace('    emulador:\n', '    copia:\n      emulador: sí\n      endpoint: aws configure get region --profile {perfil}\n    emulador:\n')
  const r = ensayar('nubeiro-ts', emulador.replace('clase: emulador', 'clase: copia'), '', 'https://fuera.invalid', false, {}, propio)
  expect(r.ordenes).toContain('get endpoint_url')
  expect(r.ordenes).not.toContain('sts')
  expect(r.salida).toContain('sin endpoint')
})

test('un proveedor propio no puede desactivar la guardia ni sustituir la consulta de destino', () => {
  for (const propio of [original.replace('emulador: sí', 'emulador: no'), original.replace('get endpoint_url', 'get region')]) {
    const r = ensayar('nubeiro-ts', emulador, '', 'https://fuera.invalid', false, {}, propio)
    expect(r.ordenes).not.toContain('sts')
    expect(r.salida).toContain('sin endpoint')
  }
})

for (const [nombre, destino, entorno] of [
  ['ignorar la configuración', 'https://127.0.0.1:9297', { AWS_IGNORE_CONFIGURED_ENDPOINT_URLS: 'true' }],
  ['endpoint global', 'https://127.0.0.1:9297', { AWS_ENDPOINT_URL: 'https://example.org' }],
  ['endpoint del servicio', 'https://127.0.0.1:9297', { AWS_ENDPOINT_URL_STS: 'https://example.org' }],
  ['dos respuestas', 'https://localhost:9297\nhttps://example.org', {}],
  ['dirección ambigua', 'https://127.001.0.1:9297', {}],
  ['nombre parecido', 'https://localhost.example.org', {}],
  ['usuario en la dirección', 'https://localhost@example.org', {}],
] as const) {
  test(`el emulador no consulta la cuenta con ${nombre}, tampoco por un alias de perfil`, () => {
    const alias = emulador + '  alias: { proveedor: aws, perfil: academy, clase: perfil }\n'
    const r = ensayar('nubeiro-ts', alias, '', destino, false, entorno)
    expect(r.codigo).toBe(0)
    expect(r.ordenes).not.toContain(' sts ')
    expect(r.salida.match(/sin endpoint/g)).toHaveLength(2)
  })
}

for (const [titulo, archivo, falla, endpoint] of [
  ['perfil sin guardar', ''], ['región guardada y temporal', lab], ['caducada', lab, 'ExpiredToken', ''],
  ['sin conectar', '', 'InvalidClientTokenId', ''], ['sin endpoint', emulador],
  ['endpoint externo', emulador, '', 'https://example.org:7654'], ['endpoint local', emulador, '', 'https://127.0.0.1:7654'],
  ['endpoint local', emulador, '', 'https://[::1]:7654'], ['endpoint local', emulador, '', 'https://localhost:7654'],
]) {
  test(`contexto: ${titulo}`, () => {
    const referencia = ensayar('go9', archivo, falla, endpoint)
    expect(referencia.codigo).toBe(0)
    expect(referencia.salida + referencia.error).not.toContain('credencial-de-prueba')
    if (archivo === emulador && titulo !== 'endpoint local') expect(referencia.ordenes).not.toContain(' sts ')
    else expect(referencia.ordenes).toContain(' sts ')
    expect(ensayar('nubeiro-ts', archivo, falla, endpoint)).toEqual(referencia)
  })
}
