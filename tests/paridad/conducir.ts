import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { expect } from 'bun:test'
import { guardado } from './casa'

// Conduce una vista en Go y en TypeScript con las mismas teclas, cada una en su
// tmux y su casa, y compara la pantalla entera tras cada tecla.

export interface Escena {
  vista: string
  tamaño: [ancho: number, alto: number]
  teclas: string                          // separadas por espacios, como las nombra tmux; «@x» crea el archivo x
                                          // «%a_b|c» pega «a b», salto y «c», y «~x» no compara tras esa tecla
  archivos?: Record<string, string>       // de ~/.config/nubeiro
  conAws?: boolean
  entorno?: string                        // «CLAVE=valor », delante de la orden
  programas?: Record<string, string>      // guiones de sh que se ponen en el PATH
  corriendo?: boolean                     // se compara también con una ejecución en marcha
}

const raiz = join(import.meta.dir, '../..')
const perfil = readFileSync(join(raiz, 'catalogo/perfil.yaml'), 'utf8').replace('{usuario}', 'ana')

export function abrir(bin: string, { vista, tamaño: [ancho, alto], archivos = {}, conAws, entorno = '', programas = {} }: Escena) {
  const casa = mkdtempSync(join(tmpdir(), 'vista-')), dir = join(casa, '.config/nubeiro')
  for (const [ruta, texto] of Object.entries({ 'perfil.yaml': perfil, ...archivos })) {
    mkdirSync(dirname(join(dir, ruta)), { recursive: true })
    writeFileSync(join(dir, ruta), texto)
  }
  symlinkSync(join(process.env.PARIDAD!, bin), join(casa, 'nubeiro'))
  if (conAws) {
    if (!programas.aws) symlinkSync(join(raiz, 'tests/aws-falso/aws'), join(casa, 'aws'))
    symlinkSync(Bun.which('python3')!, join(casa, 'python3'))
  }
  for (const [nombre, guion] of Object.entries(programas)) writeFileSync(join(casa, nombre), guion, { mode: 0o755 })
  const tmux = (...args: string[]) => Bun.spawnSync(['tmux', '-S', join(casa, 's'), '-f', '/dev/null', ...args], {
    cwd: casa, env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' },
  }).stdout.toString()
  tmux('new-session', '-d', '-x', String(ancho), '-y', String(alto), `${entorno} AWS_FALSO_DIR="$PWD" PATH="$PWD" ./nubeiro -vista ${vista}; exec /bin/sh`)
  tmux('set', '-g', 'set-clipboard', 'on')
  // tmux puede devolver los huecos como tabuladores, que no pasan del borde.
  function enderezar(linea: string) {
    let salida = ''
    for (const c of linea) {
      if (c !== '\t') { salida += c; continue }
      do salida += ' '; while (Bun.stringWidth(salida) % 8 && Bun.stringWidth(salida) < ancho - 1)
    }
    return salida.trimEnd()
  }
  return {
    pulsar(tecla: string) {
      if (tecla.startsWith('@')) writeFileSync(join(casa, tecla.slice(1)), '')
      else if (tecla.startsWith('%')) {
        tmux('set-buffer', '--', tecla.slice(1).replaceAll('_', ' ').replaceAll('|', '\n'))
        tmux('paste-buffer', '-p')
      } else tmux('send-keys', tecla)
    },
    ver: () => tmux('capture-pane', '-p').split('\n').map(enderezar).join('\n').trimEnd().replaceAll(casa, 'CASA').replace(/\b(hoy|ayer) \d\d:\d\d/g, '$1 AHORA').replace(/comprobaciones\/[-\d]{17}-/, 'comprobaciones/2026-12-01-000000-').replace(/0\.1\.\d-alpha\.\d+/g, 'VERSION')
      // El giro y los segundos de una ejecución dependen de cuándo se mira.
      .replace(/^  [⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏] /gm, '  ⠋ ').replace(/-?\d+ s$/gm, 'N s'),
    leer: (carpeta: string) => existsSync(join(dir, carpeta)) ? readdirSync(join(dir, carpeta), { withFileTypes: true }).filter(e => e.isFile()).map(({ name: f }) => [f, readFileSync(join(dir, carpeta, f), 'utf8')]) : [],
    guiones: () => { const d = join(casa, '.local/state/nubeiro/guiones'); return existsSync(d) ? readdirSync(d) : [] },
    ordenes: () => existsSync(join(casa, 'ordenes.log')) ? readFileSync(join(casa, 'ordenes.log'), 'utf8').replaceAll(casa, 'CASA') : '',
    ejecuciones: () => JSON.parse(JSON.stringify(guardado(casa, '.local/state/nubeiro/ejecuciones')).replaceAll(casa, 'CASA')) as Record<string, string>,
    copiado: () => tmux('show-buffer'),
    casa,
    cerrar: () => { tmux('kill-server'); rmSync(casa, { recursive: true, force: true }) },
  }
}

// Abren otra vista: la de Go pierde las teclas que llegan mientras la carga.
const abren = ['Enter', 'Right', 'Left', 'l', 'x']

// Go pinta un paso mientras el motor sigue: a veces deja girando uno que ya está
// hecho. Si TypeScript lo da por hecho y lo demás es igual, vale.
function sinGiros(go: string, ts: string) {
  const lineas = ts.split('\n')
  return go.split('\n').map((l, i) => l.startsWith('  ⠋ ') && lineas[i]?.replace(/^  ✓ /, '  ⠋ ') === l ? lineas[i] : l).join('\n')
}

type Acabada = (go: ReturnType<typeof abrir>, ts: ReturnType<typeof abrir>) => void
class GoCaido extends Error {}

// Go alpha.9 a veces se cae al abrir la 004 (calcula el plan dos veces a la vez).
// Entonces no hay con qué comparar: se repite la escena. Solo por su traza; si se
// cae TypeScript, la comparación falla.
export async function conducir(escena: Escena, alAcabar?: Acabada) {
  for (let intento = 1; ; intento++) {
    try { return await recorrer(escena, alAcabar) }
    catch (e) { if (!(e instanceof GoCaido) || intento === 5) throw e }
  }
}

async function recorrer(escena: Escena, alAcabar?: Acabada) {
  const go = abrir('go9', escena), ts = abrir('nubeiro-ts', escena), teclas = escena.teclas.split(' ').filter(Boolean), vistas: string[] = []
  try {
    for (const [i, escrita] of ['', ...teclas].entries()) {
      const tecla = escrita.replace(/^~/, '')
      const antes = go.ver()
      if (tecla) for (const p of [go, ts]) p.pulsar(tecla)
      if (tecla === 'Escape') await Bun.sleep(90)
      if (!tecla || escena.conAws && abren.includes(tecla)) await Bun.sleep(escena.vista === 'inicio' && !tecla ? 3200 : 450)
      const fin = Date.now() + 3500
      let base = '', nueva = '-'
      // Varias lecturas seguidas iguales: que no sea la pantalla de antes.
      for (let iguales = 0; iguales < (base === antes ? 4 : 2) && Date.now() < fin;) {
        await Bun.sleep(30)
        nueva = ts.ver()
        base = sinGiros(go.ver(), nueva)
        const enMarcha = !escena.corriendo && base.includes('ctrl+c pausa')
        iguales = base && base === nueva && !enMarcha ? iguales + 1 : 0
      }
      if (tecla !== escrita) continue
      if (/goroutine \d|\.go:\d+|concurrent map/.test(base)) throw new GoCaido('la referencia se cayó cinco veces')
      expect(nueva, `${escena.vista}, tecla ${i}: ${teclas.slice(0, i).join(' ')}`).toBe(base)
      vistas.push(base)
    }
    alAcabar?.(go, ts)
    return vistas
  } finally { go.cerrar(); ts.cerrar() }
}
