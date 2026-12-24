import { expect, test } from 'bun:test'
import fotogramas from './logo.txt' with { type: 'text' }
import { comparar, leerVersion } from '../src/entrega'
import { logo } from '../src/logo'

// Los fotogramas salen de la fuente del diseño (docs/design/marca/fuente): si cambia el
// logo, cambian los dos.
test('la apertura del logo es la del diseño', () => {
  const cuadros = String(fotogramas).split(/^t=([\d.]+)\n/m).slice(1)
  expect(cuadros.length).toBeGreaterThan(8)
  for (let i = 0; i < cuadros.length; i += 2) expect(logo(Number(cuadros[i])), `t=${cuadros[i]}`).toEqual(cuadros[i + 1].split('\n').slice(0, 6))
})

test('las versiones se ordenan como en semver', () => {
  const orden = ['0.0.9', '0.1.0-alpha', '0.1.0-alpha.1', '0.1.0-alpha.2', '0.1.0-alpha.10', '0.1.0-alpha.x', '0.1.0-beta', '0.1.0-rc.1', '0.1.0', '0.1.1-alpha.1', '0.2.0', '1.0.0'].map(v => leerVersion(v)!)
  for (const [i, a] of orden.entries()) for (const [j, b] of orden.entries()) expect(Math.sign(comparar(a, b)), `${a.texto} y ${b.texto}`).toBe(Math.sign(i - j))
  for (const mala of ['1.0', 'v1.0.0', '01.0.0', '1.0.0-', '1.0.0-a..b', '']) expect(leerVersion(mala)).toBeUndefined()
})
