import { expect, test } from 'bun:test'
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Conduce la vista 011 en Go y en TypeScript con las mismas teclas y compara
// cada pantalla entera. Sin aws en el PATH: la línea de contexto es la misma.
function abrir(bin: string, ancho: number, alto: number) {
  const casa = mkdtempSync(join(tmpdir(), 'acciones '))
  const piezas = join(casa, '.config/nubeiro/aws/piezas')
  mkdirSync(piezas, { recursive: true })
  writeFileSync(join(piezas, 'mia.yaml'), 'pieza: mia\ntitulo: una pieza mía sin servicio con un título bastante largo que no cabe en su sitio\npasos: []\n')
  symlinkSync(join(process.env.PARIDAD!, bin), join(casa, 'nubeiro'))
  const tmux = (...args: string[]) => {
    const p = Bun.spawnSync(['tmux', '-S', join(casa, 's'), '-f', '/dev/null', ...args], { cwd: casa, env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' } })
    return p.stdout.toString()
  }
  tmux('new-session', '-d', '-x', String(ancho), '-y', String(alto), 'PATH="$PWD" ./nubeiro -vista piezas; exec /bin/sh')
  return {
    pulsar: (tecla: string) => { tmux('send-keys', tecla) },
    // tmux puede devolver los huecos como tabuladores.
    ver: () => tmux('capture-pane', '-p').split('\n').map(linea => {
      let salida = ''
      for (const c of linea) {
        if (c !== '\t') { salida += c; continue }
        do salida += ' '; while (Bun.stringWidth(salida) % 8)
      }
      return salida.trimEnd()
    }).join('\n').trimEnd(),
    cerrar: () => { tmux('kill-server'); rmSync(casa, { recursive: true, force: true }) },
  }
}

const recorrido = ['j', 'j', 'Enter', 'G', 'k', 'l', 'j', 'Enter', 'g', 'f', 'p', 'u', 'e', 'r', 't', 'BSpace', 'Enter', 'End', 'Left', 'Left', 'G', 'Enter', 'Escape', '/', 'v', 'p', 'c', 'Enter', 'Down', 'l', 'Escape', 'f', 'z', 'z', 'Escape', 'Home', 'Up']
for (const [ancho, alto] of [[100, 40], [80, 24], [56, 25], [140, 20]]) {
  test(`vista 011: la misma pantalla que Go tras cada tecla en ${ancho}x${alto}`, async () => {
    const go = abrir('go9', ancho, alto), ts = abrir('nubeiro-ts', ancho, alto)
    try {
      for (const [i, tecla] of ['', ...recorrido].entries()) {
        if (tecla) for (const p of [go, ts]) p.pulsar(tecla)
        if (tecla === 'Escape') await Bun.sleep(80)
        const fin = Date.now() + 2500
        let base = '', nueva = '-'
        // Dos lecturas seguidas iguales: que no sea la pantalla de antes.
        for (let iguales = 0; iguales < 2 && Date.now() < fin;) {
          await Bun.sleep(30)
          base = go.ver()
          nueva = ts.ver()
          iguales = base === nueva && base.includes('011  ACCIONES') ? iguales + 1 : 0
        }
        expect(nueva, `tecla ${i}: ${recorrido.slice(0, i).join(' ')}`).toBe(base)
        expect(base).toContain('011  ACCIONES')
      }
    } finally { go.cerrar(); ts.cerrar() }
  }, 40_000)
}
