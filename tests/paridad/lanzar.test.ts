import { expect, test } from 'bun:test'
import { mkdtempSync, rmSync, watch } from 'node:fs'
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
