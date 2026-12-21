import { expect, test } from 'bun:test'
import { comparar, ejecutar } from './comparar'

if (!process.env.PARIDAD) throw new Error('Prepara la referencia según tests/paridad/README.md')
const referencia = process.env.PARIDAD + '/go9'

test('una diferencia en cada flujo o en el código se detecta por separado', () => {
  const original = ejecutar(referencia, ['desconocida'])
  expect(original.codigo).toBe(2)
  expect(original.error).toContain('ORDEN_DESCONOCIDA')
  expect(comparar(original, original)).toEqual([])
  expect(comparar(original, { ...original, salida: ' ' })).toEqual(['salida'])
  expect(comparar(original, { ...original, error: '' })).toEqual(['error'])
  expect(comparar(original, { ...original, codigo: 1 })).toEqual(['codigo'])
})

for (const orden of ['version', 'ayuda', 'desconocida']) {
  test(`referencia repetible: ${orden}`, () => {
    const primera = ejecutar(referencia, [orden])
    expect(primera.codigo).toBe(orden === 'desconocida' ? 2 : 0)
    if (orden !== 'desconocida') expect(primera.salida).toStartWith('nubeiro 0.1.0-alpha.9')
    expect(comparar(primera, ejecutar(referencia, [orden]))).toEqual([])
  })
}
