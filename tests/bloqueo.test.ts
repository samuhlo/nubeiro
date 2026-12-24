import { afterEach, beforeEach, expect, test } from 'bun:test'
import { existsSync, mkdtempSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { bloquear, Ocupada, soltar } from '../src/bloqueo'

// El bloqueo por ejecución con procesos de verdad. En macOS se mira el arranque con ps y
// no con /proc: esta prueba corre en los dos sistemas.

let carpeta = ''
beforeEach(() => { carpeta = mkdtempSync(join(tmpdir(), 'bloqueo-')) })
afterEach(() => rmSync(carpeta, { recursive: true, force: true }))

async function otroNubeiro() {
  const p = Bun.spawn([process.execPath, '-e', `
    const { bloquear } = await import(${JSON.stringify(join(import.meta.dir, '../src/bloqueo.ts'))})
    bloquear(${JSON.stringify(carpeta)})
    console.log('tomado')
    setInterval(() => {}, 1000)`], { stdout: 'pipe', stderr: 'inherit' })
  const { value } = await p.stdout.getReader().read()
  expect(new TextDecoder().decode(value)).toBe('tomado\n')
  return p
}

test('mientras otro proceso la tiene no se toma, y el de uno muerto se retira', async () => {
  const otro = await otroNubeiro()
  try {
    expect(() => bloquear(carpeta)).toThrow(Ocupada)
    // El rechazo no deja el suyo ni quita el del otro.
    expect(readdirSync(carpeta)).toHaveLength(1)
    expect(readdirSync(carpeta)[0]).toStartWith(`.en-marcha-${otro.pid}-`)
  } finally { otro.kill('SIGKILL'); await otro.exited }
  bloquear(carpeta)
  expect(readdirSync(carpeta)).toHaveLength(1)
  expect(readdirSync(carpeta)[0]).toMatch(new RegExp(`^\\.en-marcha-${process.pid}-\\w+$`))
  soltar(carpeta)
  expect(readdirSync(carpeta)).toEqual([])
}, 20_000)

test('un proceso vivo que arrancó a otra hora no es el que la tomó', () => {
  const viejo = join(carpeta, `.en-marcha-${process.ppid}-1`)
  writeFileSync(viejo, '')
  bloquear(carpeta)
  expect(existsSync(viejo)).toBe(false)
  soltar(carpeta)
})
