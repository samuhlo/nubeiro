import { afterAll, beforeEach, expect, test } from 'bun:test'
import { chmodSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { abrir, conducir, type Escena } from './conducir'
import { codigos, correr, iguales, type Escenario, type Pasada } from './casa'

// Doctor, instalar, actualizar, volver, desinstalar y novedades en las dos versiones,
// contra un servidor de releases de este equipo. Los binarios publicados son guiones que
// solo dicen su versión.

const plataforma = `${process.platform}-${process.arch === 'x64' ? 'amd64' : process.arch}`
const suma = (texto: string | Uint8Array) => new Bun.CryptoHasher('sha256').update(texto).digest('hex')
let publicado: { v: string; draft?: boolean; body?: string; faltan?: boolean }[] = [], estado = 200, pedidas = 0
// Rutas que se sirven distintas de lo normal.
let trampa: Record<string, () => Response> = {}
const reabierta = '#!/bin/sh\n[ "$1" = version ] && { echo nubeiro 0.2.1; exit; }\necho "soy la nueva $*"\n'
const guion = (v: string) => v === '0.2.0' ? '#!/bin/sh\nexit 3\n' : `#!/bin/sh\necho "nubeiro ${v === '0.3.0' ? 'otra' : v}"\n`

const release = ({ v, draft, body, faltan }: typeof publicado[number], base: string) => {
  const nombre = `nubeiro-${v}-${plataforma}`
  return { tag_name: 'v' + v, draft: !!draft, body, assets: [nombre, ...faltan ? [] : [nombre + '.sha256']].map(name => ({ name, browser_download_url: `${base}/d/${name}` })) }
}
const servidor = Bun.serve({
  port: 0, hostname: '127.0.0.1',
  fetch(pide) {
    const { pathname, origin } = new URL(pide.url), releases = '/repos/samuhlo/nubeiro/releases'
    pedidas++
    if (trampa[pathname]) return trampa[pathname]()
    if (estado !== 200) return new Response('no', { status: estado })
    if (pathname === releases) return Response.json(publicado.map(r => release(r, origin)))
    const pedida = publicado.find(r => pathname === `${releases}/tags/v${r.v}`), bajada = /^\/d\/nubeiro-(.*)-(linux|darwin)-[^-.]*(\.sha256)?$/.exec(pathname)
    if (pedida) return Response.json(release(pedida, origin))
    if (!bajada) return new Response('no', { status: 404 })
    const [, v, , sha] = bajada, nombre = `nubeiro-${v}-${plataforma}`
    return new Response(sha ? `${suma(guion(v))}  ${nombre}\n` : guion(v))
  },
})
const base = servidor.url.origin, API = { NUBEIRO_RELEASES_API: base, NUBEIRO_PROGRAMAS_BASE_URL: base + '/d', NO_COLOR: '1' }
afterAll(() => servidor.stop(true))
beforeEach(() => { publicado = [{ v: '0.1.0-alpha.1' }]; estado = 200; trampa = {} })

const paso = (...args: string[]): Pasada => ({ args, entorno: API })
type Hecha = Awaited<ReturnType<typeof correr>>
// Go no dice nunca que falta la carpeta en el PATH: la añade antes de mirarlo.
const sinPath = (r: Hecha) => ({
  ...r, pasadas: r.pasadas.map(p => ({
    ...p, salida: p.salida.replace(/^(\[--\] +PATH .*| +~\/\.local\/bin no está en tu PATH.*)\r?\n/gm, '').replace('ábrelo con ~/.local/bin/nubeiro', 'ábrelo con nubeiro').replace(/· \d\d:\d\d/g, '· HORA')
      // La red se cae con las palabras de cada una.
      .replaceAll(base, 'BASE').replace(/((?:no se pudo pedir|no contestó lo esperado|se cortó)[^:]*:?[^:\n]*): .*/g, '$1'),
    error: p.error.replaceAll(base, 'BASE').replace(/(no se pudo pedir \S*|no contestó lo esperado|se cortó|instalacion\.json): .*/g, '$1').replace(/descarga-\w+/g, 'descarga-X'),
  })),
  instalado: r.instalado.map(l => l.replaceAll(base, 'BASE')),
  estado: Object.fromEntries(Object.entries(r.estado).map(([k, v]) => [k, v.replace(/"mirado":"[^"]*"/, '"mirado":"X"')])),
})
const comparar = (args: string[], escenario: Escenario = {}) => iguales(args, { ...escenario, entorno: { ...API, ...escenario.entorno } }, sinPath)

test('instalar, actualizar, volver y desinstalar', async () => {
  const r = await comparar(['instalar'], { luego: [paso('actualizar'), paso('instalar'), paso('instalar', '--canal', 'preview'), paso('volver'), paso('novedades'), paso('desinstalar'), paso('desinstalar'), paso('actualizar'), paso('volver')] })
  expect(codigos(r)).toEqual([0, 0, 0, 0, 1, 0, 0, 0, 1, 1])
  publicado = [{ v: '0.1.0-alpha.2' }, { v: '0.1.0-alpha.10', body: '# título\n\ntrae x\r\ny z\n' }, { v: '0.1.0-rc.1', body: '' }, { v: '9.0.0', draft: true }, { v: '8.0.0', faltan: true }, { v: '7.0.0+local' }, { v: 'x' }, { v: '0.1.0-alpha.1', body: 'uno' }]
  const p = ['instalar', '--version', '0.1.0-alpha.1', '--solo-nubeiro']
  await comparar(p, { luego: [paso('novedades'), paso('actualizar', '--en-seco'), paso('actualizar'), paso('actualizar'), paso('volver'), paso('volver'), paso('novedades'), paso('actualizar', '--version', '0.1.0-alpha.2'), paso('actualizar'), paso('novedades', '--version', '0.1.0-alpha.1'), paso('desinstalar')] })
  publicado.push({ v: '0.1.0' }, { v: '0.0.9' })
  await comparar(['instalar'], { luego: [paso('actualizar'), paso('novedades', '--canal', 'preview'), paso('actualizar', '--canal', 'preview'), paso('instalar', '--version', '0.0.9'), paso('actualizar', '--canal', 'estable')] })
  await comparar(p, { luego: [paso('actualizar', '--canal', 'estable'), paso('actualizar', '--version', '0.1.0-rc.1'), paso('actualizar', '--canal', 'estable')] })
}, 240_000)

test('lo que no vale se dice y no toca nada', async () => {
  publicado = [{ v: '0.1.0' }, { v: '0.0.9' }]
  for (const args of [['instalar', '--nada'], ['instalar', 'a', 'b'], ['instalar', 'gcloud'], ['instalar', 'aws', '--doctor'], ['instalar', '--en-seco', '--doctor'], ['instalar', '--canal', 'x'], ['instalar', '--canal', 'estable', '--version', '0.1.0'], ['instalar', '--version', 'v0.1.0'], ['instalar', '--version', '0.1.0+x'], ['instalar', '--version', '4.0.0'],
    ['actualizar', 'aws'], ['actualizar', '--solo-nubeiro'], ['volver', 'x'], ['desinstalar', 'x'], ['desinstalar', '--todo'], ['novedades', 'x'], ['novedades', '--version', '4.0.0'], ['novedades', '--canal', 'x'], ['instalar', '--en-seco'], ['doctor', 'x'], ['skill', 'x']]) await comparar(args)
  await comparar(['instalar'], { archivos: { '.local/bin/nubeiro': 'mío' } })
  await comparar(['instalar'], { archivos: { '.local/share/nubeiro/instalacion.json': '{' } })
  await comparar(['instalar'], { archivos: { '.local/share/nubeiro/descarga-vieja/x': '', '.local/share/nubeiro/versiones/0.0.1/nubeiro': '' } })
  for (const entrada of ['nubeiro\n', 'no\n', '']) await comparar(['instalar'], { entrada, luego: [paso('desinstalar', '--todo')] })
  await comparar(['instalar'], { luego: [paso('desinstalar', '--todo', '--confirmar', 'nubeiro')] })
}, 240_000)

test('una descarga torcida, que no arranca o sin red deja la de antes', async () => {
  publicado = [{ v: '0.1.0' }]
  const nombre = `nubeiro-0.1.1-${plataforma}`, casos: (() => void)[] = [
    () => { trampa['/d/' + nombre] = () => new Response('otra cosa') },
    () => { trampa[`/d/${nombre}.sha256`] = () => new Response(`${suma(guion('0.1.1'))}  otro\n`) },
    () => { trampa[`/d/${nombre}.sha256`] = () => new Response('x') },
    () => { trampa['/d/' + nombre] = () => new Response('no', { status: 503 }) },
    () => { trampa['/d/' + nombre] = () => Response.redirect('http://example.invalid/x') },
    () => { trampa['/d/' + nombre] = () => Response.redirect(`${base}/d/aqui`); trampa['/d/aqui'] = () => new Response(guion('0.1.1')) },
    () => { publicado = [{ v: '0.2.0' }] }, () => { publicado = [{ v: '0.3.0' }] }, () => { estado = 500 }, () => { trampa['/repos/samuhlo/nubeiro/releases'] = () => new Response('<html>') }, () => { publicado = [] },
  ]
  for (const caso of casos) {
    publicado = [{ v: '0.1.1' }]
    trampa = {}
    estado = 200
    caso()
    const puesta = { '.local/share/nubeiro/instalacion.json': '{"version":"0.1.0","canal":"estable"}', '.local/share/nubeiro/versiones/0.1.0/nubeiro': 'la de antes' }
    const r = await comparar(['actualizar'], { archivos: puesta, luego: [paso('instalar', '--solo-nubeiro'), paso('novedades')] })
    expect(r.instalado.join('\n')).toContain('versiones/0.1.0/nubeiro')
  }
  for (const api of ['http://127.0.0.1:1', 'http://example.invalid', 'ftp://x', 'x']) await comparar(['instalar'], { entorno: { NUBEIRO_RELEASES_API: api } })
}, 240_000)

test('doctor mira el equipo sin crear nada', async () => {
  const reloj = (dice: string) => ({ timedatectl: `#!/bin/sh\necho ${dice}\n` }), aws = (v: string) => ({ aws: `#!/bin/sh\necho "aws-cli/${v} Python/3"\n` })
  const casos: Escenario[] = [
    {}, { programas: reloj('yes') }, { programas: { ...reloj('no'), ...aws('2.9.0') } }, { programas: { ...reloj('no; exit 1'), aws: '' } }, { programas: aws('nada') }, { programas: { aws: '#!/bin/sh\necho aws-cli/2.15.0. >&2; exit 1\n' } },
    { archivos: { '.config/nubeiro/perfil.yaml': 'region: x\n' } }, { archivos: { '.config/nubeiro/preferencias.yaml': 'nada: x\n' } }, { archivos: { '.config/nubeiro/perfil.yaml': 'alumno: ana\n', '.local/state/nubeiro': '' } }, { archivos: { '.config/nubeiro/ia.yaml': '[' } },
    ...['agente: "a b"', 'ia: { motor: nadie }', 'ia: { motor: claude-code }', 'ver_ordenes: siempre'].map(p => ({ archivos: { '.config/nubeiro/preferencias.yaml': p + '\n' }, programas: { claude: '#!/bin/sh\necho \'{"loggedIn":true}\'\n' } })),
    { archivos: { '.config/nubeiro/preferencias.yaml': 'ia: { motor: claude-code, modelo: x, esfuerzo: high }\n' } }, { archivos: { '.config/nubeiro/aws/proveedor.yaml': 'nada: [\n' } }, { entorno: { XDG_CONFIG_HOME: 'relativa', XDG_STATE_HOME: '/dev/null/x' } },
    { archivos: { '.config/nubeiro/contextos.yaml': 'contextos:\n  emulador: { proveedor: aws, perfil: emulador, region: us-east-1, clase: emulador }\n' }, programas: { ssh: '#!/bin/sh\necho no llego >&2; exit 255\n' } },
  ]
  for (const e of casos) {
    const r = await comparar(['doctor'], e)
    expect(r.instalado).toEqual([])
    expect(Object.keys(r.estado).filter(k => k !== '(archivo)')).toEqual([])
  }
}, 240_000)

test('doctor dice si hay versión nueva y no lo apunta', async () => {
  const instala = ['instalar', '--version', '0.1.0-alpha.1', '--solo-nubeiro'], apuntado = (n: object) => ({ '.local/state/nubeiro/novedad.json': JSON.stringify({ mirado: new Date().toISOString(), instalada: '0.1.0-alpha.1', canal: 'preview', al_dia: false, ...n }) })
  publicado.push({ v: '0.1.0-alpha.2' })
  for (const archivos of [{}, { '.config/nubeiro/preferencias.yaml': 'mirar_versiones: no\n' }, apuntado({ al_dia: true }), apuntado({ ultima: '9.9.9' }), apuntado({ fallo: 'sin red' }), apuntado({ instalada: 'otra', ultima: '9.9.9' }), apuntado({ mirado: '2020-01-01T00:00:00Z', al_dia: true })] as Record<string, string>[]) {
    const r = await comparar(instala, { luego: [{ ...paso('doctor'), archivos }] })
    expect(Object.keys(r.estado).length).toBe('.local/state/nubeiro/novedad.json' in archivos ? 1 : 0)
  }
  await comparar(instala, { luego: [{ args: ['doctor'], entorno: { ...API, NUBEIRO_RELEASES_API: 'http://127.0.0.1:1' } }] })
}, 240_000)

// -----------------------------------------------------------------------------
// EL PROGRAMA DE LA NUBE
// -----------------------------------------------------------------------------

// El zip oficial, de mentira: su instalador deja «aws» donde le dicen.
function zip(guion: string, mas = '') {
  const dir = mkdtempSync(join(tmpdir(), 'zip-')), ruta = join(dir, 'a.zip')
  const p = Bun.spawnSync(['python3', '-c', `import sys, zipfile
def pon(z, n, t, m):
    i = zipfile.ZipInfo(n); i.external_attr = m << 16; i.compress_type = zipfile.ZIP_DEFLATED; z.writestr(i, t)
with zipfile.ZipFile(sys.argv[1], "w") as z:
    pon(z, "aws/", "", 0o040755); pon(z, "aws/dist/lib", "x" * 70000, 0o100644); pon(z, "aws/enlace", "dist/lib", 0o120777); pon(z, "aws/install", sys.argv[2], 0o100755)
${mas}`, ruta, guion])
  const datos = Buffer.from(readFileSync(ruta))
  rmSync(dir, { recursive: true })
  if (p.exitCode) throw new Error(p.stderr.toString())
  return datos
}
const instalador = `#!/bin/sh
set -e
echo "install $*" >> "$HOME/ordenes.log"
[ -L "\${0%/*}/enlace" ] && [ "$(wc -c < "\${0%/*}/enlace")" -eq 70000 ]
mkdir -p "$2/v2"
printf '#!/bin/sh\\necho "aws-cli/2.37.9 Python/3"\\n' > "$2/v2/aws"
chmod 755 "$2/v2/aws"
ln -s "$2/v2/aws" "$4/aws"
`
const herramientas = Object.fromEntries(['mkdir', 'chmod', 'ln', 'wc'].map(h => [h, `#!/bin/sh\nexec ${Bun.which(h)} "$@"\n`]))

test.if(process.platform === 'linux')('instala el programa de la nube si falta, y desinstalar se lo lleva', async () => {
  const sirve = (datos: Buffer<ArrayBuffer> | string) => { trampa['/d/awscli-exe-linux-x86_64.zip'] = () => new Response(datos) }, programas = { aws: '', ...herramientas }
  sirve(zip(instalador))
  const r = await comparar(['instalar', 'aws'], { programas, luego: [paso('instalar', 'aws'), paso('instalar', 'aws', '--en-seco'), paso('doctor'), paso('instalar', '--doctor'), paso('desinstalar')] })
  expect(codigos(r).slice(0, 2)).toEqual([0, 0])
  await comparar(['instalar', '--en-seco'], { programas })
  await comparar(['instalar', '--solo-nubeiro'], { programas, luego: [paso('instalar', 'aws')] })
  await comparar(['instalar', 'aws'])
  await comparar(['instalar', 'aws'], { programas: { aws: '#!/bin/sh\necho aws-cli/2.1.0\n' } })
  await comparar(['instalar', 'aws'], { programas, archivos: { '.local/bin/aws': 'mío' } })
  const malos = [
    () => sirve('no es un zip'), () => sirve(zip('#!/bin/sh\necho uno; echo " dos " >&2; exit 4\n')), () => sirve(zip('#!/bin/sh\nexit 4\n')), () => sirve(zip('#!/bin/sh\n')), () => { trampa = {} },
    () => sirve(zip(instalador, '    pon(z, "../fuera", "x", 0o100644)')), () => sirve(zip(instalador, '    pon(z, "aws/mal", "/etc", 0o120777)')), () => sirve(zip(instalador, '    pon(z, "aws/mal", "../../x", 0o120777)')),
  ]
  for (const malo of malos) {
    malo()
    const r = await comparar(['instalar'], { programas, luego: [paso('version')] })
    expect(codigos(r)).toEqual([1, 0])
    expect(r.instalado.some(l => /programas\/aws|bin\/aws|descarga-/.test(l))).toBe(false)
  }
}, 240_000)

test('en una terminal se cuenta paso a paso', async () => {
  const terminal = { terminal: true, entrada: '' }
  await comparar(['instalar', '--en-seco'], terminal)
  const r = await comparar(['instalar', '--doctor'], { ...terminal, luego: [paso('actualizar'), paso('actualizar', '--doctor'), paso('instalar', '--canal', 'estable')] })
  expect(r.pasadas[0].salida).toContain('// 000  INSTALAR')
  publicado.push({ v: '0.1.0-alpha.2' })
  await comparar(['instalar', '--version', '0.1.0-alpha.1', '--solo-nubeiro'], { ...terminal, luego: [paso('actualizar', '--doctor')] })
  await comparar(['instalar', '--doctor'], { ...terminal, programas: { aws: '#!/bin/sh\necho aws-cli/2.1.0\n' } })
  await comparar(['instalar'], { ...terminal, programas: { aws: '' } })
  publicado = [{ v: '0.2.0' }]
  await comparar(['instalar'], terminal)
}, 240_000)

test('la skill es la misma, por la salida o en una carpeta', async () => {
  await iguales(['skill', '--en', 'claves'], { luego: [paso('skill', '--en', 'claves/nubeiro/SKILL.md'), paso('skill')] })
}, 240_000)

// Los colores del logo y de los pasos, como los deja la terminal al acabar.
test('el logo y los pasos llevan los mismos colores', async () => {
  const pantallas = await Promise.all(['go9', 'nubeiro-ts'].map(async bin => {
    const casa = mkdtempSync(join(tmpdir(), 'pasos-')), tmux = (...args: string[]) => Bun.spawnSync(['tmux', '-S', join(casa, 's'), '-f', '/dev/null', ...args], { env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8' } }).stdout.toString()
    try {
      mkdirSync(join(casa, 'bin'))
      writeFileSync(join(casa, 'bin/aws'), '#!/bin/sh\necho aws-cli/2.1.0\n')
      chmodSync(join(casa, 'bin/aws'), 0o755)
      symlinkSync(Bun.which('sh')!, join(casa, 'bin/sh'))
      tmux('new-session', '-d', '-x', '120', '-y', '40', `PATH="$HOME/bin:$HOME/.local/bin" NUBEIRO_RELEASES_API=${base} ${process.env.PARIDAD}/${bin} instalar --doctor; exec /bin/sh`)
      await Bun.sleep(1200)
      const enMedio = tmux('capture-pane', '-p')
      expect(enMedio.split('\n').filter(l => /[▀▄█]/.test(l)).length).toBeGreaterThan(3)
      await Bun.sleep(4000)
      return tmux('capture-pane', '-pe').split('\n').slice(0, 24).join('\n').replaceAll(casa, 'CASA').replace(/· \d\d:\d\d/g, '')
    } finally { tmux('kill-server'); rmSync(casa, { recursive: true, force: true }) }
  }))
  expect(pantallas[0]).toContain('\x1b[38;2;255;202;64m')
  expect(pantallas[1]).toBe(pantallas[0])
}, 240_000)

// -----------------------------------------------------------------------------
// DESDE LA PANTALLA
// -----------------------------------------------------------------------------

const dato = '../../.local/share/nubeiro', apuntado = '../../.local/state/nubeiro/novedad.json'
const puesta = (canal = 'preview', anterior = '') => ({
  [`${dato}/instalacion.json`]: JSON.stringify({ version: '0.1.0-alpha.1', canal, ...anterior && { anterior } }), [`${dato}/versiones/${anterior || 'x'}/nubeiro`]: '',
})
const nueva = { mirado: new Date().toISOString(), instalada: '0.1.0-alpha.1', canal: 'preview', ultima: '0.1.0-alpha.7', al_dia: false }

for (const tamaño of [[120, 45], [80, 24], [56, 40]] as [number, number][]) {
  test(`la vista de sistema y el aviso del inicio, en ${tamaño.join('x')}`, async () => {
    const ver = (escena: Partial<Escena> & { teclas: string }) => conducir({ vista: 'sistema', conAws: true, tamaño, ...escena, entorno: `NUBEIRO_RELEASES_API=${base} PATH="$PWD:/usr/bin" ${escena.entorno ?? ''}` })
    await ver({ teclas: 'r i u n a j Escape' })
    await ver({ teclas: 'i ~Enter ~Enter r Tab', programas: { aws: '#!/bin/sh\necho aws-cli/2.1.0\n' }, archivos: { 'preferencias.yaml': 'nada: x\n' } })
    const alDia = await ver({ teclas: 'r n a ~u ~Enter Escape', archivos: puesta() })
    expect(alDia.join('\n')).toContain('al día · mirado')
    publicado = [{ v: '0.1.0-alpha.7', body: 'trae cosas' }]
    const hay = await ver({ teclas: 'r ~n ~Enter ~a ~Enter Escape', archivos: puesta('preview', '0.0.9') })
    expect(hay.join('\n')).toContain('u actualizar a VERSION')
    // En el inicio, el aviso entra cuando se asienta el logo.
    await ver({ vista: 'inicio', teclas: '~j j ~n ~Enter j G Enter', archivos: { ...puesta(), [apuntado]: JSON.stringify(nueva) } })
    await ver({ teclas: 'r Escape', entorno: 'NUBEIRO_RELEASES_API=http://127.0.0.1:1', archivos: puesta('estable') })
    publicado = [{ v: '0.1.0-alpha.1' }]
    await ver({ teclas: 'j', archivos: { ...puesta(), 'preferencias.yaml': 'mirar_versiones: no\n' } })
  }, 240_000)
}

test('tras actualizar desde la pantalla se sigue en la versión nueva', async () => {
  publicado = [{ v: '0.2.1' }]
  trampa[`/d/nubeiro-0.2.1-${plataforma}`] = () => new Response(reabierta)
  trampa[`/d/nubeiro-0.2.1-${plataforma}.sha256`] = () => new Response(`${suma(reabierta)}  nubeiro-0.2.1-${plataforma}\n`)
  for (const [bin, instalado] of [['go9', true], ['nubeiro-ts', true], ['nubeiro-ts', false]] as const) {
    const casa = abrir(bin, { vista: 'sistema', conAws: true, tamaño: [100, 40], teclas: '', instalado, archivos: puesta(), entorno: `NUBEIRO_RELEASES_API=${base} PATH="$PWD:/usr/bin"` })
    try {
      const espera = async (texto: string) => {
        for (let i = 0; i < 100 && !casa.ver().includes(texto); i++) await Bun.sleep(100)
        expect(casa.ver()).toContain(texto)
      }
      await espera('u actualizar a 0.2.1')
      casa.pulsar('u')
      await espera('enter para volver')
      casa.pulsar('Enter')
      await espera(instalado ? 'soy la nueva -vista sistema' : 'anterior VERSION')
    } finally { casa.cerrar() }
  }
}, 240_000)

// -----------------------------------------------------------------------------
// DONDE GO FALLA
// -----------------------------------------------------------------------------

test('dice que la carpeta de los enlaces no está en el PATH', async () => {
  const r = await correr('nubeiro-ts', ['instalar', '--solo-nubeiro'], { entorno: API })
  expect(r.pasadas[0].salida).toContain('[--]   PATH      ~/.local/bin no está en tu PATH: añádela para escribir solo «nubeiro»')
  expect((await correr('go9', ['instalar', '--solo-nubeiro'], { entorno: API })).pasadas[0].salida).not.toContain('PATH')
})
