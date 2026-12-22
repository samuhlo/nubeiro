import { expect, test } from 'bun:test'
import { mkdtempSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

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
