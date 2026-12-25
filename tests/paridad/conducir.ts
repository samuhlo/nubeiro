import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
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
                                          // «%a_b|c» pega «a b», salto y «c», y «~x» no compara tras esa tecla;
                                          // «=x» no pulsa nada: espera a que las dos pantallas digan x
  archivos?: Record<string, string>       // de ~/.config/nubeiro
  conAws?: boolean
  entorno?: string                        // «CLAVE=valor », delante de la orden
  programas?: Record<string, string>      // guiones de sh que se ponen en el PATH
  instalado?: boolean                     // se lanza desde donde lo deja el instalador
  corriendo?: boolean                     // se compara también con una ejecución en marcha
}

const raiz = join(import.meta.dir, '../..')
const perfil = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/perfil.yaml'), 'utf8').replace('{usuario}', 'ana')

export function abrir(bin: string, { vista, tamaño: [ancho, alto], archivos = {}, conAws, entorno = '', programas = {}, instalado }: Escena) {
  const casa = mkdtempSync(join(tmpdir(), 'vista-')), dir = join(casa, '.config/nubeiro')
  for (const [ruta, texto] of Object.entries({ 'perfil.yaml': perfil, ...archivos })) {
    mkdirSync(dirname(join(dir, ruta)), { recursive: true })
    writeFileSync(join(dir, ruta), texto)
  }
  const suyo = join(casa, '.local/share/nubeiro/versiones/0.1.0-alpha.1/nubeiro')
  if (instalado) {
    mkdirSync(dirname(suyo), { recursive: true })
    copyFileSync(join(process.env.PARIDAD!, bin), suyo)
    mkdirSync(join(casa, '.local/bin'), { recursive: true })
    symlinkSync(suyo, join(casa, '.local/bin/nubeiro'))
  }
  symlinkSync(instalado ? suyo : join(process.env.PARIDAD!, bin), join(casa, 'nubeiro'))
  if (conAws) {
    if (!programas.aws) symlinkSync(join(raiz, 'tests/aws-falso/aws'), join(casa, 'aws'))
    symlinkSync(Bun.which('python3')!, join(casa, 'python3'))
  }
  for (const [nombre, guion] of Object.entries(programas)) writeFileSync(join(casa, nombre), guion, { mode: 0o755 })
  const tmux = (...args: string[]) => Bun.spawnSync(['tmux', '-S', join(casa, 's'), '-f', '/dev/null', ...args], {
    cwd: casa, env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' },
  }).stdout.toString()
  tmux('new-session', '-d', '-x', String(ancho), '-y', String(alto), `AWS_FALSO_DIR="$PWD" PATH="$PWD" ${entorno} ./nubeiro -vista ${vista}; exec /bin/sh`)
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
    ver: () => tmux('capture-pane', '-p').split('\n').map(enderezar).join('\n').trimEnd().replaceAll(casa, 'CASA').replace(/\b(hoy|ayer) \d\d:\d\d/g, 'hoy AHORA').replace(/(sincronizado · )\d\d:\d\d/g, '$1AHORA').replace(/comprobaciones\/[-\d]{17}-/, 'comprobaciones/2026-12-01-000000-').replace(/0\.1\.\d-alpha\.\d+/g, 'VERSION')
      // El giro y los segundos de una ejecución dependen de cuándo se mira.
      .replace(/^  [⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏] /gm, '  ⠋ ').replace(/-?\d+ s$/gm, 'N s'),
    // El texto con una marca donde cambia el color de lo que se ve; los huecos los mira
    // ya «ver». Las cifras dependen de cuándo se mira, y el color de siempre es el claro.
    colores() {
      let color = '.', dicho = '.', fuerte = ''
      return tmux('capture-pane', '-pe').replace(/\x1b\[([\d;]*)m|(\S)/g, (_, codigo?: string, letra = '') => {
        if (codigo === undefined) {
          const cambia = color + fuerte !== dicho
          dicho = color + fuerte
          return (cambia ? `‹${dicho}›` : '') + letra
        }
        if (codigo === '' || codigo === '0') color = '.', fuerte = ''
        // Go los rebaja a 256 dentro de tmux.
        for (const [, pinta] of codigo.matchAll(/38;(2;\d+;\d+;\d+|5;\d+)/g)) color = { '2;250;243;240': '.', '5;255': '.', '2;115;115;115': 'gris', '5;243': 'gris', '2;255;202;64': 'amarillo', '5;221': 'amarillo' }[pinta] ?? pinta
        if (/(^|;)39(;|$)/.test(codigo)) color = '.'
        if (/^1(;|$)/.test(codigo)) fuerte = '!'
        if (/(^|;)22(;|$)/.test(codigo)) fuerte = ''
        return ''
      }).replaceAll(casa, 'CASA').replace(/[⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏]/g, '⠋').replace(/\d+/g, 'N').replace(/[ \t]+/g, ' ').split('\n').map(l => l.trimEnd()).join('\n').trimEnd()
    },
    leer: (carpeta: string) => existsSync(join(dir, carpeta)) ? readdirSync(join(dir, carpeta), { withFileTypes: true }).filter(e => e.isFile()).map(({ name: f }) => [f, readFileSync(join(dir, carpeta, f), 'utf8')]) : [],
    guiones: () => { const d = join(casa, '.local/state/nubeiro/guiones'); return existsSync(d) ? readdirSync(d) : [] },
    ordenes: () => existsSync(join(casa, 'ordenes.log')) ? readFileSync(join(casa, 'ordenes.log'), 'utf8').replaceAll(casa, 'CASA') : '',
    ejecuciones: () => JSON.parse(JSON.stringify(guardado(casa, '.local/state/nubeiro/ejecuciones')).replaceAll(casa, 'CASA')) as Record<string, string>,
    copiado: () => tmux('show-buffer'),
    casa,
    cerrar: () => { tmux('kill-server'); rmSync(casa, { recursive: true, force: true }) },
  }
}

const titulo = (pantalla: string) => pantalla.match(/\/\/ \d{3} .*/)?.[0]
// Go sigue donde estaba, aunque su lista se haya acabado de rellenar, y TypeScript no.
const sinCaso = (antes: string, go: string, ts: string) => go !== ts && (go === antes || !go || titulo(go) === titulo(antes) && titulo(ts) !== titulo(go))

// Abren otra vista: la de Go pierde las teclas que llegan mientras la carga.
const abren = ['Enter', 'Right', 'Left', 'l', 'x', 's', 'b']

// Go pinta un paso mientras el motor sigue: a veces deja girando uno que ya está
// hecho. Si TypeScript lo da por hecho y lo demás es igual, vale.
function sinGiros(go: string, ts: string) {
  const lineas = ts.split('\n')
  return go.split('\n').map((l, i) => l.startsWith('  ⠋ ') && lineas[i]?.replace(/^  ✓ /, '  ⠋ ') === l ? lineas[i] : l).join('\n')
}
// Y al reintentar cuenta segundos negativos: se le quita el signo solo a ella.
function sinGirosDeColor(go: string, ts: string) {
  const lineas = ts.split('\n'), limpia = (l = '') => l.replace(/‹[^›]*›/g, '').replace(/^ [✓⠋] /, ' ✓ ')
  return go.replace(/-(?=N s$)/gm, '').split('\n').map((l, i) => /⠋/.test(l) && /^ (‹\.›)?✓/.test(lineas[i] ?? '') && limpia(l) === limpia(lineas[i]) ? lineas[i] : l).join('\n')
}

type Acabada = (go: ReturnType<typeof abrir>, ts: ReturnType<typeof abrir>) => void
class GoCaido extends Error {}

// Go alpha.9 a veces se cae al abrir la 004 (calcula el plan dos veces a la vez).
// Entonces no hay con qué comparar: se repite la escena. También si no hace caso a una
// tecla que TypeScript sí atiende (pierde las que llegan mientras carga) o se queda en
// blanco al volver de otro programa. Una diferencia de verdad se repite las cinco veces,
// y la última se compara; si es TypeScript quien se cae o no hace caso, falla a la primera.
export async function conducir(escena: Escena, alAcabar?: Acabada) {
  for (let intento = 1; ; intento++) {
    try { return await recorrer(escena, alAcabar, intento === 5) }
    catch (e) {
      if (!(e instanceof GoCaido) || intento === 5) throw e
      console.warn(`[otra vez] ${e.message}`)
    }
  }
}

async function recorrer(escena: Escena, alAcabar: Acabada | undefined, ultima: boolean) {
  const go = abrir('go9', escena), ts = abrir('nubeiro-ts', escena), teclas = escena.teclas.split(' ').filter(Boolean), vistas: string[] = []
  try {
    for (const [i, escrita] of ['', ...teclas].entries()) {
      if (escrita.startsWith('=')) {
        const dice = () => [go, ts].every(p => p.ver().includes(escrita.slice(1)))
        for (const fin = Date.now() + 15_000; !dice() && Date.now() < fin;) await Bun.sleep(30)
      }
      const tecla = escrita.replace(/^~|^=.*/, '')
      const antes = go.ver()
      if (tecla) for (const p of [go, ts]) p.pulsar(tecla)
      if (tecla === 'Escape') await Bun.sleep(90)
      if (!tecla || escena.conAws && abren.includes(tecla)) await Bun.sleep(escena.vista === 'inicio' && !tecla ? 3200 : 450)
      const fin = Date.now() + 15_000, perdida = Date.now() + 5000
      let base = '', nueva = '-'
      // Varias lecturas seguidas iguales: que no sea la pantalla de antes. Más si la tecla
      // abre algo, que en una máquina lenta tarda en verse.
      for (let iguales = 0; iguales < (base !== antes ? 2 : escena.conAws && abren.includes(tecla) ? 25 : 4) && Date.now() < (sinCaso(antes, base, nueva) ? perdida : fin);) {
        await Bun.sleep(30)
        nueva = ts.ver()
        base = sinGiros(go.ver(), nueva)
        // Cargando coinciden, pero cada una acaba cuando acaba: la tecla caería en otro sitio.
        const enMarcha = !escena.corriendo && base.includes('ctrl+c pausa') || /^  (mirando la cuenta|leyendo las recetas)…/m.test(base)
        iguales = base && base === nueva && !enMarcha ? iguales + 1 : 0
      }
      if (tecla !== escrita) continue
      if (/goroutine \d|\.go:\d+|concurrent map/.test(base)) throw new GoCaido('la referencia se ha caído')
      const cuando = `${escena.vista}, tecla ${i}: ${teclas.slice(0, i).join(' ')}`
      if (tecla && !ultima && sinCaso(antes, base, nueva)) throw new GoCaido(`la referencia no hizo caso · ${cuando}`)
      expect(nueva, cuando).toBe(base)
      const mirar = () => { const nuestros = ts.colores(); return [sinGirosDeColor(go.colores(), nuestros), nuestros] }
      let [suyos, nuestros] = mirar()
      // La apertura del logo dura 2,4 s y cada versión va por su fotograma.
      for (let vez = 0; suyos !== nuestros && vez < 50; vez++) {
        await Bun.sleep(60)
        ;[suyos, nuestros] = mirar()
      }
      expect(nuestros, `colores · ${cuando}`).toBe(suyos)
      vistas.push(base)
    }
    alAcabar?.(go, ts)
    return vistas
  } finally { go.cerrar(); ts.cerrar() }
}
