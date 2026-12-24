import { expect, test } from 'bun:test'
import { codigos, correr, iguales, receta, type Escenario, type Pasada } from './casa'

// Recetas propias en modo plano: crear a mano y con la ia, editar, fijar y quitar, con
// un editor, un herdr y una ia de mentira.

const paso = (...args: string[]): Pasada => ({ args })
const apunta = 'echo "${0##*/} $*" >> "$HOME/ordenes.log"; '
const nvim = `#!/bin/sh\n${apunta}[ -z "$PONE" ] || printf "$PONE" >> "$1"\nexit \${SALE:-0}\n`
const nein = `#!/bin/sh\necho "--- pide" >> "$HOME/ordenes.log"; while IFS= read -r l || [ -n "$l" ]; do echo "$l"; done >> "$HOME/ordenes.log"
n=0; while [ -e "$HOME/v$n" ]; do n=$((n+1)); done; : > "$HOME/v$n"; [ -e "$HOME/respuesta$n" ] || exit 3
while IFS= read -r l || [ -n "$l" ]; do echo "$l"; done < "$HOME/respuesta$n"\n`
const programas = { nvim, nein }, conIA = { '.config/nubeiro/preferencias.yaml': 'ia: { motor: claude }\n' }
const borrador = (nombre: string, texto: string) => ({ [`.config/nubeiro/aws/borradores/${nombre}/receta.yaml`]: texto })
// El formato que se manda es el documento de cada versión, y ha cambiado.
const sinFormato = (r: Awaited<ReturnType<typeof correr>>) => ({ ...r, ordenes: r.ordenes.join('\n').replace(/^# El formato\n[^]*?(?=^# Tu respuesta anterior|^--- pide|$(?![^]))/gm, '').split('\n') })
const simple = 'receta: mia\ntitulo: mia\npasos:\n  - { id: a, titulo: a, orden: aws x y, deshace: "no" }\n'

test('nueva desde la plantilla, editarla, fijarla y quitarla', async () => {
  const r = await iguales(['receta', 'nueva', 'mia'], { programas, luego: [
    paso('recetas'), paso('receta', 'mia', '--en-seco'), paso('receta', 'nueva', 'mia'), paso('receta', 'editar', 'mia'), { args: ['receta', 'editar', 'mia'], entorno: { PONE: 'nada: x\\n' } },
    paso('receta', 'comprobar'), paso('receta', 'quitar', 'mia'), paso('receta', 'nueva', 'mia'), paso('receta', 'fijar', 'mia'), paso('receta', 'fijar', 'mia'), paso('receta', 'editar', 'mia'), paso('receta', 'quitar', 'mia'), paso('receta', 'quitar', 'mia'),
  ] })
  expect(codigos(r).slice(0, 3)).toEqual([0, 0, 0])
  for (const args of [['nueva'], ['nueva', 'Mi Red'], ['nueva', '../x'], ['nueva', 'bucket'], ['nueva', 'vpc-crear'], ['nueva', 'x', 'y'], ['nueva', 'x', '--desde'], ['editar'], ['editar', 'nadie'], ['fijar'], ['fijar', '-x'], ['fijar', 'bucket'], ['fijar', 'nadie'], ['quitar'], ['quitar', 'a', 'b'], ['quitar', 'bucket'], ['quitar', '../recetas'], ['quitar', 'vpc-crear']]) {
    await iguales(['receta', ...args], { programas })
  }
  for (const escenario of [{ programas: {} }, { programas, entorno: { SALE: '3' } }] as Escenario[]) await iguales(['receta', 'nueva', 'mia'], { ...escenario, luego: [paso('recetas', '--json')] })
}, 240_000)

test('editar una de serie hace una copia que gana, y quitarla la devuelve', async () => {
  const variantes = { '.config/nubeiro/aws/variantes/bucket.yaml': 'otra: { describe: la mía }\n' }
  for (const nombre of ['bucket', 'servidor-web', 'coste-s3']) {
    await iguales(['receta', 'editar', nombre], { archivos: variantes, programas, luego: [paso('receta', 'editar', nombre), paso('receta', 'fijar', nombre), paso('receta', nombre, '--en-seco'), paso('receta', 'quitar', nombre), paso('receta', 'comprobar', nombre)] })
  }
}, 240_000)

test('no se quita una receta con ejecuciones que limpiar', async () => {
  const lanzada = { archivos: { ...receta('mia', 'pasos: [{ id: a, titulo: a, orden: "aws x y", deshace: "aws x z" }]\n'), '.config/nubeiro/aws/variantes/mia.yaml': 'v: { describe: x }\n' }, programas }
  await iguales(['receta', 'mia', '--si'], { ...lanzada, luego: [paso('receta', 'quitar', 'mia'), paso('limpiar', '1', '--si'), paso('receta', 'quitar', 'mia')] })
}, 240_000)

test('lo que el catálogo no usa también se quita', async () => {
  for (const archivos of [borrador('mia', 'a: ['), { ...borrador('mia', 'a: ['), ...receta('mia', 'pasos: []\n') }, borrador('bucket', simple), receta('mia', 'nada: x\n')] as Record<string, string>[]) {
    for (const orden of ['quitar', 'fijar', 'editar']) for (const nombre of ['mia', 'bucket']) await iguales(['receta', orden, nombre], { archivos, programas, luego: [paso('receta', 'comprobar')] })
  }
  await iguales(['receta', 'fijar', 'mia'], { archivos: { ...borrador('mia', simple), '.config/nubeiro/aws/recetas/mia/notas.txt': 'x' }, programas })
}, 240_000)

test('dentro de herdr se edita en otra pestaña y se espera', async () => {
  const tab = '{"result":{"root_pane":{"pane_id":"w1:p9"},"tab":{"tab_id":"w1:t9"}}}', entorno = { HERDR_ENV: '1', HERDR_TAB_ID: 'w1:t1' }
  const herdr = (crea: string, corre = 'exit 0') => ({ ...programas, herdr: `#!/bin/sh\n${apunta}case "$1 $2" in "tab create") ${crea};; "pane run") ${corre};; "tab get") [ -e "$HOME/ya" ] && exit 1; : > "$HOME/ya";; esac\n` })
  for (const suyos of [herdr(`echo '${tab}'`), herdr('exit 1'), herdr('echo nada'), herdr(`echo '${tab}'`, 'exit 1'), programas]) {
    await iguales(['receta', 'nueva', 'mia'], { programas: suyos, entorno })
    await iguales(['_editar', 'claves/x y'], { archivos: { 'claves/x y': '' }, programas: suyos, entorno })
  }
  await iguales(['_editar'], { programas })
  await iguales(['_editar', 'x'], { programas, entorno: { SALE: '2' } })
}, 240_000)

const buena = `Aquí la tienes:
\`\`\`yaml

receta: otra-cosa
titulo: una red mínima
servicios: [vpc]
grupo: redes
describe: Una vpc sola.
esquema: |
  vpc
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: "{patron:vpc}" }
  vpc_cidr: { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada.
    usa: vpc-crear
    con: { vpc_nombre: "{vpc_nombre}", vpc_cidr: "{vpc_cidr}" }
\`\`\`
`
const mala = buena.replace('usa: vpc-crear', 'usa: vpc-crea'), muda = buena.replace(/describe.*\n|esquema.*\n.*\n| +explica.*\n/g, ''), rota = '```\npasos: [\n```'

test('con la ia: la misma petición, una sola vuelta para corregir y lo que falta', async () => {
  const casos: Record<string, string>[] = [{ respuesta0: buena }, { respuesta0: mala, respuesta1: buena }, { respuesta0: mala, respuesta1: mala }, { respuesta0: muda, respuesta1: muda }, { respuesta0: muda }, { respuesta0: rota, respuesta1: rota }, { respuesta0: rota, respuesta1: buena }, { respuesta0: 'titulo: x\npasos: []' }, {}]
  for (const respuestas of casos) {
    const r = await iguales(['receta', 'nueva', 'mi-red', '--desde', 'una', 'vpc', 'sola'], { archivos: { ...conIA, ...respuestas }, programas, luego: [paso('receta', 'mi-red', '--en-seco'), paso('receta', 'fijar', 'mi-red')] }, sinFormato)
    expect(r.ordenes.join('\n')).not.toMatch(/^aws (?!sts|configure)/m)
  }
  const fichero = { ...conIA, 'e.txt': 'monta\nuna vpc\n\n', respuesta0: buena }
  for (const [args, mas] of [[['e.txt']], [['e.txt', 'más']], [['claves'], { 'claves/x': '' }], [['-']], [['']], [['una vpc', '--modelo', 'haiku', '--esfuerzo=low']], [['e.pdf'], { 'e.pdf': '' }]] as [string[], Record<string, string>?][]) {
    await iguales(['receta', 'nueva', 'mi-red', '--desde', ...args], { archivos: { ...fichero, ...mas }, programas, entrada: 'de la entrada\n' }, sinFormato)
  }
  for (const nombre of ['bucket', 'Mi Red']) await iguales(['receta', 'nueva', nombre, '--desde', 'x'], { archivos: fichero, programas })
  // Con un bucket propio de ejemplo, piezas propias y una cuenta con límites.
  const lab = { '.config/nubeiro/contextos.yaml': 'actual: academy\ncontextos:\n  academy: { proveedor: aws, perfil: academy, region: us-west-2, clase: learner lab }\n' }
  const pieza = { '.config/nubeiro/aws/piezas/mia.yaml': 'pieza: mia\ntitulo: mía\nvalores: { a: { tipo: lista, defecto: [x, "010"] }, b: { titulo: b }, c: { tipo: numero, defecto: 007, cuando: d }, d: { tipo: si_no, defecto: no } }\npasos: [{ id: a, orden: aws x y, guarda: { z: Z, y: Y }, guarda_si_existe: { y: Y, w: W } }]\n' }
  const r = await iguales(['receta', 'nueva', 'mi-red', '--desde', 'x'], { archivos: { ...fichero, ...lab, ...pieza, ...receta('bucket', 'pasos: []\n') }, programas }, sinFormato)
  expect(r.ordenes.join('\n')).toContain('# Dónde se va a lanzar')
}, 240_000)

// -----------------------------------------------------------------------------
// DONDE GO FALLA
// -----------------------------------------------------------------------------

test('una receta que no se lee no se pisa al crear otra con su nombre', async () => {
  const archivos = { ...borrador('mia', 'a: [ # lo mío'), ...conIA, respuesta0: buena }
  for (const args of [[], ['--desde', 'x']]) {
    const r = await correr('nubeiro-ts', ['receta', 'nueva', 'mia', ...args], { archivos, programas })
    expect(r.pasadas[0]).toMatchObject({ codigo: 1, error: expect.stringContaining('YA_EXISTE') })
    expect(Object.values(r.config)).toContain('a: [ # lo mío')
    expect(r.ordenes.join('')).not.toContain('pide')
  }
})

test('una pieza se edita en piezas/, con los ficheros que nombra', async () => {
  const r = await correr('nubeiro-ts', ['receta', 'editar', 'efs-access-point'], { programas, luego: [paso('receta', 'editar', 'batch-definicion'), paso('receta', 'editar', 'batch-definicion'), paso('receta', 'comprobar'), paso('pieza', 'batch-definicion', '--en-seco')] })
  const suyos = Object.keys(r.config).filter(f => f.startsWith('aws/'))
  expect(r.pasadas.at(-2)!.salida).not.toContain('ERR')
  expect(suyos.filter(f => f.includes('recetas/'))).toEqual([])
  expect(suyos).toContain('aws/piezas/batch-definicion.yaml 600')
  expect(suyos.some(f => f.endsWith('.json 600'))).toBe(true)
  expect(suyos.length).toBeLessThan(10)
})
