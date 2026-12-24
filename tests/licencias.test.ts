import { expect, test } from 'bun:test'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

// LICENCIAS.txt acompaña a cada release: lleva la licencia de todo lo que va dentro del
// ejecutable. Al cambiar una dependencia o Bun, se cambia ahí.

const raiz = join(import.meta.dir, '..'), modulos = join(raiz, 'node_modules')
const limpio = (texto: string) => texto.replaceAll('\r\n', '\n').trim(), avisos = readFileSync(join(raiz, 'LICENCIAS.txt'), 'utf8')
const ficha = (nombre: string) => JSON.parse(readFileSync(join(modulos, nombre, 'package.json'), 'utf8'))

test('LICENCIAS.txt lleva la licencia de cada dependencia, con su versión', () => {
  const vistas = new Set<string>(), faltan: string[] = []
  const mirar = (nombre: string) => {
    // TypeScript lo pide una de ellas solo para sus tipos: no va dentro.
    if (nombre === 'typescript' || vistas.has(nombre) || !existsSync(join(modulos, nombre))) return
    vistas.add(nombre)
    const { version, dependencies, optionalDependencies, peerDependencies } = ficha(nombre), licencias = readdirSync(join(modulos, nombre)).filter(f => /^licen[cs]e/i.test(f))
    expect(licencias, nombre).not.toBeEmpty()
    if (!avisos.split('\n').some(l => l.includes(nombre) && l.includes(` ${version}`))) faltan.push(`${nombre} ${version}`)
    for (const l of licencias) if (!avisos.includes(limpio(readFileSync(join(modulos, nombre, l), 'utf8')))) faltan.push(`${nombre}/${l}`)
    Object.keys({ ...dependencies, ...optionalDependencies, ...peerDependencies }).forEach(mirar)
  }
  const { dependencies, packageManager } = JSON.parse(readFileSync(join(raiz, 'package.json'), 'utf8'))
  Object.keys(dependencies).forEach(mirar)
  expect(vistas.size).toBeGreaterThan(8)
  expect(faltan).toEqual([])
  expect(avisos).toContain(`Bun ${packageManager.split('@')[1]} · `)
})
