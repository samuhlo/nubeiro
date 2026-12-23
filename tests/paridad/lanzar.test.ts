import { expect, test } from 'bun:test'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, watch, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { lanzar } from '../../src/lanzar'

test('cancelar antes de empezar impide lanzar el programa', async () => {
  const señal = AbortSignal.abort()
  await expect(lanzar({ args: ['/usr/bin/true'] }, señal)).rejects.toHaveProperty('name', 'AbortError')
})

test('cancelar una orden ya iniciada espera a que desaparezca su proceso', async () => {
  const hogar = mkdtempSync(join(tmpdir(), 'cancelación '))
  const control = new AbortController()
  const aviso = watch(hogar, (_, archivo) => {
    if (archivo === 'listo') control.abort()
  })
  try {
    const args = ['/bin/sh', '-c', 'echo $$; : > "$1/listo"; exec sleep 2', 'consulta', hogar]
    const resultado = await lanzar({ args }, control.signal)
    expect(control.signal.aborted).toBe(true)
    expect(resultado.codigo).toBe(-1)
    const pid = Number(resultado.salida)
    expect(pid).toBeGreaterThan(1)
    expect(() => process.kill(pid, 0)).toThrow(/ESRCH|no such process/i)
  } finally {
    aviso.close()
    rmSync(hogar, { recursive: true, force: true })
  }
})

test('la guardia decide con el perfil de la orden, el contexto y el destino vigentes', () => {
  const casa = mkdtempSync(join(tmpdir(), 'guardia-'))
  try {
    const dir = join(casa, '.config/nubeiro')
    mkdirSync(dir, { recursive: true })
    for (const programa of ['aws', 'curl', 'docker', 'ssh', 'scp']) writeFileSync(join(casa, programa), `#!/bin/sh
case "$*" in
  'configure get endpoint_url --profile ensayo') echo consulta >> llamadas; read -r url < destino; echo "$url";;
  *) echo "\${0##*/} $*" >> llamadas;;
esac
`, { mode: 0o700 })
    const prueba = `
      import { Guardia } from ${JSON.stringify(join(import.meta.dir, '../../src/contextos.ts'))}
      import { writeFileSync } from 'node:fs'
      const g = new Guardia([])
      const orden = async (args, perfil = '', entorno) => {
        try { await g.lanzar({ args, entorno }, perfil); return 'lanzada' }
        catch (e) { return e.message }
      }
      const ruta = '.config/nubeiro/contextos.yaml', vetadas = []
      const args = ['aws', 'sts', '--profile', 'ensayo']
      writeFileSync('destino', 'https://fuera.invalid')
      writeFileSync(ruta, 'contextos: {local: {proveedor: aws, perfil: ensayo, clase: emulador}}')
      const estados = [await orden(args), await orden(['aws', 'sts', '--profile=ensayo'])]
      writeFileSync('destino', 'https://127.0.0.1:9297')
      estados.push(await orden(args), await orden(['aws', 'sts', '--profile=ensayo']))
      for (const programa of ['curl', 'ssh', 'scp', 'docker']) estados.push(await orden([programa, 'destino'], 'ensayo'))
      estados.push(await orden(['aws', 'sts'], 'ensayo'))
      vetadas.push(await orden(['aws', 'configure', 'set', 'endpoint_url', 'https://fuera.invalid', '--profile', 'ensayo']))
      vetadas.push(await orden(['aws', '--region', 'x', 'configure', 'set', 'a', 'b', '--profile', 'ensayo']), await orden(['aws', 'sso', 'login', '--profile', 'ensayo']))
      estados.push(await orden([...args, '--endpoint-url=https://fuera.invalid']), await orden([...args, '--profile', 'aula']))
      estados.push(await orden(args, 'ensayo', { AWS_ENDPOINT_URL_STS: 'https://fuera.invalid' }))
      estados.push(await orden(['aws', 'sts', '--profile', 'aula'], 'ensayo'))
      estados.push(await orden(['aws', 'sts', '--profile', 'aula'], 'aula'), await orden(['curl', 'destino'], 'aula'))
      const antes = Date.now()
      Date.now = () => antes + 11000
      writeFileSync('destino', 'https://fuera.invalid')
      estados.push(await orden(args))
      writeFileSync(ruta, 'contextos: [')
      estados.push(await orden(['aws', 'sts', '--profile', 'aula']))
      console.log(JSON.stringify([estados, vetadas]))`
    const p = Bun.spawnSync([process.execPath, '-e', prueba], { cwd: casa, env: { HOME: casa, PATH: casa } })
    expect(p.stderr.toString()).toBe('')
    const [estados, vetadas] = JSON.parse(p.stdout.toString())
    expect(vetadas).toHaveLength(3)
    for (const v of vetadas) expect(v).toContain('aquí no se lanza')
    expect(estados.slice(0, 2)).toEqual(['sin endpoint', 'sin endpoint'])
    expect(estados.slice(2, 4)).toEqual(['lanzada', 'lanzada'])
    for (const [i, programa] of ['curl', 'ssh', 'scp', 'docker'].entries()) expect(estados[i + 4]).toContain(`aquí no se lanza «${programa}»`)
    expect(estados[8]).toBe('sin endpoint')
    expect(estados.slice(9, 13)).not.toContain('lanzada')
    expect(estados.slice(13)).toEqual(['lanzada', 'lanzada', 'sin endpoint', 'no se pueden leer los contextos; no se lanza nada'])
    expect(readFileSync(join(casa, 'llamadas'), 'utf8').trim().split('\n')).toEqual([
      'consulta', 'consulta', 'consulta', 'aws sts --profile ensayo', 'aws sts --profile=ensayo', 'aws sts --profile aula', 'curl destino', 'consulta',
    ])
  } finally { rmSync(casa, { recursive: true, force: true }) }
})

const aws = join(import.meta.dir, '../aws-falso/aws')

test('la consulta falsa devuelve JSON y el rechazo conserva el código de AWS CLI', async () => {
  const hogar = mkdtempSync(join(tmpdir(), 'consulta falsa '))
  try {
    const args = [aws, 'sts', 'get-caller-identity']
    const entorno = { HOME: hogar, AWS_FALSO_DIR: hogar, AWS_FALSO_FALLA: '' }
    const respuesta = await lanzar({ args, entorno })
    expect(respuesta.codigo).toBe(0)
    expect(JSON.parse(respuesta.salida).Account).toBe('471200008830')
    expect(respuesta.error).toBe('')
    entorno.AWS_FALSO_FALLA = 'sts get-caller-identity=UnauthorizedOperation'
    const fallo = await lanzar({ args, entorno })
    expect(fallo.codigo).toBe(254)
    expect(fallo.salida).toBe('')
    expect(fallo.error).toContain('UnauthorizedOperation')
  } finally {
    rmSync(hogar, { recursive: true, force: true })
  }
})
