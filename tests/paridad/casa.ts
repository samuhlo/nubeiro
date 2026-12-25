import { cpSync, existsSync, lstatSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, readlinkSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { expect } from 'bun:test'

// Ejecuta recetas con Go y con TypeScript, cada una en su casa desechable, y
// compara todo lo que se ve desde fuera: salida, códigos, órdenes en su orden,
// lo que queda guardado y sus permisos. Los programas de la nube son dobles.

const raiz = join(import.meta.dir, '../..')
const patrones = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/perfil.yaml'), 'utf8').split('\npatrones:\n')[1].split('\n\n')[0]
export const perfil = `alumno: ana\nnombre_completo: Ana Pérez\nregion: us-east-1\netiquetas: { Owner: "{alumno}", Curso: "2 daw" }\npatrones:\n${patrones}\ndefecto:\n  tipo: t3.small\n  clave: vockey\n  disco: { gib: 9, tipo: gp3 }\n`

export interface Escenario {
  archivos?: Record<string, string>         // de la casa
  programas?: Record<string, string>        // guiones de sh que se ponen en el PATH
  entorno?: Record<string, string>
  entrada?: string
  terminal?: boolean                        // con terminal: la salida y los fallos van juntos
  // Otra orden en la misma casa después de la primera, con su propio entorno y
  // los archivos que cambien antes de lanzarla.
  luego?: { args: string[]; entorno?: Record<string, string>; bin?: string; archivos?: Record<string, string> }[]
}

// Apuntan sus argumentos y lo que reciben, como el doble de aws.
const apunta = '#!/bin/sh\necho "${0##*/} $*" >> "$HOME/ordenes.log"\n'
const dobles = {
  curl: apunta + '[ -z "$SIN_RED" ] || exit 6\necho 203.0.113.7\n',
  docker: apunta + 'case "$1" in login) read -r x; echo "entrada $x" >> "$HOME/ordenes.log";; esac\n',
  ssh: apunta, scp: apunta,
}

const hora = /\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[-+]\d\d:\d\d)/g

// Lo que hay en una carpeta: cada archivo con sus permisos y su texto.
export function guardado(casa: string, carpeta: string) {
  const dir = join(casa, carpeta), archivos: Record<string, string> = {}
  if (!existsSync(dir)) return archivos
  if (!statSync(dir).isDirectory()) return { '(archivo)': readFileSync(dir, 'utf8') }
  // Go calcula en una carpeta aparte; TypeScript, en memoria.
  // El bloqueo de TypeScript queda si a nubeiro lo matan: tiene su propia prueba.
  for (const ruta of readdirSync(dir, { recursive: true }).map(String).filter(r => !r.includes('.en-marcha-') && !/^calculos(\/\.trabajo.*)?$/.test(r)).sort()) {
    const { mode } = statSync(join(dir, ruta)), carpeta = statSync(join(dir, ruta)).isDirectory()
    archivos[`${ruta.replace(/\d{4}-\d\d-\d\d-\d{6}-/, 'CUANDO-')} ${(mode & 0o777).toString(8)}`] = carpeta ? '' : readFileSync(join(dir, ruta), 'utf8').replace(hora, 'HORA').replace(/· \d{4}-\d\d-\d\d \d\d:\d\d ·/, '· CUANDO ·').replace(/^# \d\d:\d\d:\d\d/gm, '# HORA')
  }
  return archivos
}

// Lo que deja el instalador: cada archivo y enlace con a dónde apunta.
function puesto(casa: string) {
  return ['.local/share/nubeiro', '.local/bin'].flatMap(c => existsSync(join(casa, c)) ? readdirSync(join(casa, c), { recursive: true }).map(String).sort().map(f => {
    const ruta = join(casa, c, f), info = lstatSync(ruta)
    return `${c}/${f} ` + (info.isSymbolicLink() ? '→ ' + readlinkSync(ruta).replaceAll(casa, 'CASA') : info.isDirectory() ? '' : `${(info.mode & 0o777).toString(8)} ${readFileSync(ruta, 'utf8').slice(0, 300).replaceAll(casa, 'CASA')}`)
  }) : [])
}

export async function correr(bin: string, args: string[], { archivos = {}, programas = {}, entorno = {}, entrada = '', terminal = false, luego = [] }: Escenario = {}) {
  const casa = mkdtempSync(join(tmpdir(), 'corre ')), dir = join(casa, 'bin')
  try {
    for (const c of ['initial-images', 'Descargas/static-website', 'bin']) mkdirSync(join(casa, c), { recursive: true })
    const escribir = (textos: Record<string, string>) => {
      for (const [ruta, texto] of Object.entries(textos)) {
        mkdirSync(dirname(join(casa, ruta)), { recursive: true })
        writeFileSync(join(casa, ruta), texto)
      }
    }
    escribir({ '.config/nubeiro/perfil.yaml': perfil, ...archivos })
    cpSync(join(raiz, 'tests/aws-falso/aws'), join(dir, 'aws'))
    for (const p of ['python3', 'sh']) symlinkSync(Bun.which(p)!, join(dir, p))
    for (const [nombre, guion] of Object.entries({ ...dobles, ...programas })) {
      if (guion) { rmSync(join(dir, nombre), { force: true }); writeFileSync(join(dir, nombre), guion, { mode: 0o755 }) }
      else rmSync(join(dir, nombre), { force: true })
    }
    const limpiar = (s: string) => s.replaceAll(casa, 'CASA').replace(/^# \d\d:\d\d:\d\d/gm, '# HORA').replace(/comprobaciones\/[-\d]{17}-/, 'comprobaciones/CUANDO-').replace(/nubeiro-pieza-\w+/g, 'nubeiro-pieza-X').replace(/("inicio":")[-\dT:]+Z/g, '$1HORA')
      // Por qué no vale una expresión lo dice cada versión con sus palabras.
      .replace(/(la expresión «[^»]*» no vale): .*/g, '$1').replace(/\b(hoy|ayer) \d\d:\d\d/g, 'DÍA HORA').replaceAll(process.env.PARIDAD!, 'PARIDAD').replace(/0\.1\.\d-alpha\.\d+/g, 'VERSION')
    const pasadas = []
    for (const o of [{ args, entorno, bin, archivos: {} }, ...luego]) {
      escribir(o.archivos ?? {})
      const p = Bun.spawn(terminal ? [Bun.which('script')!, '-qec', [join(process.env.PARIDAD!, o.bin ?? bin), ...o.args].map(a => `'${a}'`).join(' '), '/dev/null'] : [join(process.env.PARIDAD!, o.bin ?? bin), ...o.args], {
        cwd: casa, env: { HOME: casa, PATH: dir, TMPDIR: casa, AWS_FALSO_DIR: casa, ...o.entorno }, stdin: Buffer.from(entrada), stdout: 'pipe', stderr: 'pipe',
      })
      const [salida, error, codigo] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text(), p.exited])
      pasadas.push({ codigo, salida: limpiar(salida), error: limpiar(error) })
    }
    const log = join(casa, 'ordenes.log'), ordenes = existsSync(log) ? limpiar(readFileSync(log, 'utf8')).split('\n') : []
    const estado = Object.fromEntries(Object.entries(guardado(casa, '.local/state/nubeiro')).map(([k, v]) => [k, limpiar(v)]))
    // Al listar los contextos las consultas van a la vez: su orden no cuenta.
    return { pasadas, consultas: ordenes.filter(l => l.startsWith('aws configure')).sort(), ordenes: ordenes.filter(l => !l.startsWith('aws configure')), estado, claves: guardado(casa, 'claves'), config: guardado(casa, '.config/nubeiro'), instalado: puesto(casa) }
  } finally {
    // Alguna prueba deja carpetas sin permiso de escritura.
    Bun.spawnSync(['chmod', '-R', 'u+w', casa])
    rmSync(casa, { recursive: true, force: true })
  }
}

// La skill dice de cada versión lo que hace esa versión: las líneas que han cambiado se
// comparan como las de la referencia. Tienen que ser tantas como en ella.
const skill = (de: string) => readFileSync(join(de, 'skills/nubeiro/SKILL.md'), 'utf8').split('\n')
const cambiadas = (() => { const antes = skill(join(process.env.PARIDAD!, 'base')); return skill(raiz).map((l, i) => [l, antes[i]] as const).filter(([l, antes]) => l !== antes) })()
export const conSuSkill = <T>(r: T): T => JSON.parse(cambiadas.reduce((s, [l, antes]) => s.replaceAll(JSON.stringify(l).slice(1, -1), () => JSON.stringify(antes).slice(1, -1)), JSON.stringify(r)))

export async function iguales(args: string[], escenario?: Escenario, igualar = (r: Awaited<ReturnType<typeof correr>>) => r) {
  const [base, nueva] = (await Promise.all(['go9', 'nubeiro-ts'].map(bin => correr(bin, args, escenario)))).map(r => igualar(conSuSkill(r)))
  expect(nueva, args.join(' ')).toEqual(base)
  return base
}

// Un aws que contesta lo que diga cada guion y deja lo demás al doble de siempre. Un «\n»
// dentro de un JSON se escribe con printf '%s\n': el echo de dash, el sh de Ubuntu, lo parte.
export const aws = (casos: string) => ({
  aws: `#!/bin/sh\ncase "$1 $2" in\n${casos}\nesac\nexec ${JSON.stringify(join(raiz, 'tests/aws-falso/aws'))} "$@"\n`,
})
export const apuntaAws = 'echo "aws $*" >> "$HOME/ordenes.log"; '

export function receta(nombre: string, texto: string, mas: Record<string, string> = {}): Record<string, string> {
  const dir = `.config/nubeiro/aws/recetas/${nombre}`
  return { [`${dir}/receta.yaml`]: `receta: ${nombre}\ntitulo: receta ${nombre}\n${texto}`, ...Object.fromEntries(Object.entries(mas).map(([k, v]) => [`${dir}/${k}`, v])) }
}

export const estadoDe = (r: Awaited<ReturnType<typeof correr>>, n = '0001') => JSON.parse(r.estado[`ejecuciones/${n}/ejecucion.json 600`])

// Las piezas de serie como propias, con las esperas de minutos en milisegundos.
const dirPiezas = join(process.env.PARIDAD!, 'ts/catalogo/aws/piezas')
export const piezasRapidas = Object.fromEntries(readdirSync(dirPiezas).filter(f => statSync(join(dirPiezas, f)).isFile())
  .map(f => [`.config/nubeiro/aws/piezas/${f}`, readFileSync(join(dirPiezas, f), 'utf8').replace(/\bcada: *\w+/g, 'cada: 2ms').replace(/\bmaximo: *\w+/g, 'maximo: 5ms')]))

// Quien empieza una ejecución y quien hace lo demás: las cuatro parejas tienen que
// dar lo mismo.
export type Pasada = NonNullable<Escenario['luego']>[number]
const cruces = [['go9', 'go9'], ['nubeiro-ts', 'nubeiro-ts'], ['go9', 'nubeiro-ts'], ['nubeiro-ts', 'go9']]

export async function cruzar(args: string[], luego: Pasada[], escenario: Escenario = {}, igualar = (r: Awaited<ReturnType<typeof correr>>) => r) {
  const [base, ...otras] = (await Promise.all(cruces.map(([empieza, sigue]) =>
    correr(empieza, args, { ...escenario, luego: luego.map(p => ({ bin: sigue, ...p })) })))).map(igualar)
  otras.forEach((r, i) => expect(r, `${cruces[i + 1].join(' → ')}: ${args.join(' ')} · ${luego.map(p => p.args.join(' ')).join(' · ')}`).toEqual(base))
  return base
}
export const cuantas = (r: { ordenes: string[] }, trozo: string) => r.ordenes.filter(l => l.includes(trozo)).length
export const codigos = (r: { pasadas: { codigo: number | null }[] }) => r.pasadas.map(p => p.codigo)

// Otra cuenta en el mismo perfil: un Learner Lab nuevo, por ejemplo.
export const otraCuenta = `"sts get-caller-identity") if [ -e "$HOME/otra" ]; then ${apuntaAws}echo '{"Account":"999900001111","Arn":"arn:aws:sts::999900001111:assumed-role/voclabs/user1","UserId":"x"}'; exit 0; fi;;`
