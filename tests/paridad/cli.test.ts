import { expect, test } from 'bun:test'
import { ejecutar } from './comparar'

const dir = process.env.PARIDAD
if (!dir) throw new Error('Prepara la referencia según tests/paridad/README.md')
test('recetas --json incluye las recetas de serie en orden y separa los cálculos', () => {
  const args = ['recetas', '--json']
  const base = ejecutar(`${dir}/go9`, args)
  expect(base.codigo).toBe(0)
  expect(base.salida.trimEnd().split('\n')).toHaveLength(13)
  expect(ejecutar(`${dir}/nubeiro-ts`, args)).toEqual(base)
})

test('recetas rechaza opciones desconocidas sin emitir JSON', () => {
  const args = ['recetas', '--json', '--mal']
  const base = ejecutar(`${dir}/go9`, args)
  expect(base.codigo).toBe(2)
  expect(base.salida).toBe('')
  expect(ejecutar(`${dir}/nubeiro-ts`, args)).toEqual(base)
})

const version = (await Bun.file(new URL('../../VERSION', import.meta.url)).text()).trim()

for (const orden of ['version', '-version', '--version', 'ayuda', '-h', '-help', '--help', 'desconocida']) {
  test(`mismo contrato para ${orden}`, () => {
    const base = ejecutar(`${dir}/go9`, [orden])
    const nueva = ejecutar(`${dir}/nubeiro-ts`, [orden])
    expect(nueva).toEqual({
      ...base,
      salida: base.salida.replace(/^nubeiro 0\.1\.0-alpha\.9\b/, `nubeiro ${version}`),
    })
  })
}
