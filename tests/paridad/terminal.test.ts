import { expect, test } from 'bun:test'
import { mkdtempSync, rmSync, symlinkSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { ejecutar } from './comparar'

const dir = process.env.PARIDAD
if (!dir) throw new Error('Prepara la referencia según tests/paridad/README.md')

for (const args of [['-vista', 'recetas'], ['--vista', 'recetas', '--once'], ['-once', '-vista', 'recetas']]) {
  test(`sin terminal: ${args.join(' ')}`, () => {
    const base = ejecutar(`${dir}/go9`, args)
    expect(base.salida).toContain('RED PÚBLICA Y PRIVADA')
    expect(ejecutar(`${dir}/nubeiro-ts`, args)).toEqual(base)
  })
}

for (const programa of ['go9', 'nubeiro-ts']) {
  for (const salida of ['q', 'C-c']) {
    test(`${programa}: navegar, redimensionar y recuperar la terminal con ${salida}`, async () => {
      const hogar = mkdtempSync(join(tmpdir(), 'terminal-'))
      symlinkSync(join(dir, programa), join(hogar, 'nubeiro'))
      function tmux(...args: string[]) {
        const proceso = Bun.spawnSync(['tmux', '-S', join(hogar, 'socket'), '-f', '/dev/null', ...args], {
          cwd: hogar,
          env: { HOME: hogar, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' },
          stderr: 'pipe',
        })
        if (proceso.exitCode !== 0) throw new Error(proceso.stderr.toString())
        return proceso.stdout.toString()
      }
      async function ver(texto: string) {
        const fin = Date.now() + 1800
        let pantalla: string
        do {
          pantalla = tmux('capture-pane', '-p')
          if (pantalla.includes(texto)) return pantalla
          await Bun.sleep(25)
        } while (Date.now() < fin)
        throw new Error(`No apareció ${texto}:\n${pantalla}`)
      }
      const ajustes = programa === 'go9' && process.platform === 'darwin'
        ? "stty -a | sed 's/ -pendin / pendin /g'"
        : 'stty -g'
      try {
        tmux('new-session', '-d', '-x', '110', '-y', '32',
          `antes=$(${ajustes}); PATH=. ./nubeiro -vista recetas; test -n "$antes" && test "$antes" = "$(${ajustes})" && echo restaurada; exec /bin/sh`)
        expect(await ver('RED PÚBLICA Y PRIVADA')).toContain('▸ red pública y privada')
        tmux('send-keys', 'g')
        await ver('▸ + receta nueva')
        tmux('send-keys', 'G')
        expect(await ver('ETIQUETAR Y VERIFICAR')).toContain('▸ etiquetar y verificar')
        tmux('send-keys', 'Home', 'j')
        await ver('RED PÚBLICA Y PRIVADA')
        tmux('send-keys', 'Down')
        expect(await ver('PEERING ENTRE DOS VPC')).toContain('▸ peering entre dos vpc')
        tmux('resize-window', '-x', '56', '-y', '25')
        expect(await ver('\n  PEERING ENTRE DOS VPC')).toContain('▸ peering entre dos vpc')
        tmux('send-keys', 'k')
        await ver('RED PÚBLICA Y PRIVADA')
        tmux('resize-window', '-x', '110', '-y', '32')
        await ver('│  RED PÚBLICA Y PRIVADA')
        tmux('send-keys', 'Left')
        await ver('▸ r  Recetas')
        tmux('send-keys', '?')
        await ver('013  AYUDA')
        tmux('send-keys', 'Escape')
        await ver('▸ r  Recetas')
        tmux('send-keys', 'r')
        await ver('RED PÚBLICA Y PRIVADA')
        tmux('send-keys', 'm')
        await ver('por módulo')
        tmux('send-keys', 'f', 'p', 'e', 'e', 'r', 'i', 'n', 'g')
        await ver('▸ peering entre dos vpc')
        tmux('send-keys', 'Enter')
        tmux('send-keys', salida)
        expect(await ver('restaurada')).not.toContain('RED PÚBLICA Y PRIVADA')
      } finally {
        try { tmux('kill-server') } finally { rmSync(hogar, { recursive: true, force: true }) }
      }
    }, 12000)
  }
}
