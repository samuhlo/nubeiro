import { expect, test } from 'bun:test'
import { chmodSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, symlinkSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Los dos ejecutables de verdad por el camino de quien usa nubeiro: instalar la última
// alpha en Go, actualizar a TypeScript, volver y actualizar otra vez, con una ejecución a
// medias que pasa de una versión a otra. Hogar desechable, servidor de este equipo y aws
// de mentira.

const plataforma = `${process.platform}-${process.arch === 'x64' ? 'amd64' : process.arch}`, raiz = join(import.meta.dir, '../..')
const binario = (nombre: string) => readFileSync(join(process.env.PARIDAD!, nombre))
const version = (nombre: string) => Bun.spawnSync([join(process.env.PARIDAD!, nombre), 'version']).stdout.toString().trim().split(' ')[1]

test('de Go a TypeScript, vuelta y otra vez', async () => {
  const [go, ts] = [version('go9'), version('nubeiro-ts')], bytes: Record<string, Buffer> = { [go]: binario('go9'), [ts]: binario('nubeiro-ts') }
  let publicadas = [go]
  const servidor = Bun.serve({
    port: 0, hostname: '127.0.0.1',
    fetch(pide) {
      const { pathname, origin } = new URL(pide.url), [, v, sha] = /^\/d\/nubeiro-(.*?)-(?:linux|darwin)-[a-z\d]+(\.sha256)?$/.exec(pathname) ?? []
      if (v) return new Response(sha ? `${new Bun.CryptoHasher('sha256').update(bytes[v]).digest('hex')}  nubeiro-${v}-${plataforma}\n` : new Uint8Array(bytes[v]))
      return Response.json(publicadas.map(v => ({ tag_name: 'v' + v, assets: ['', '.sha256'].map(s => ({ name: `nubeiro-${v}-${plataforma}${s}`, browser_download_url: `${origin}/d/nubeiro-${v}-${plataforma}${s}` })) })))
    },
  })
  const casa = mkdtempSync(join(tmpdir(), 'vuelta ')), dir = join(casa, 'bin')
  try {
    mkdirSync(dir)
    symlinkSync(join(raiz, 'tests/aws-falso/aws'), join(dir, 'aws'))
    symlinkSync(Bun.which('python3')!, join(dir, 'python3'))
    const env = { HOME: casa, PATH: `${dir}:${join(casa, '.local/bin')}`, TMPDIR: casa, AWS_FALSO_DIR: casa, NUBEIRO_RELEASES_API: servidor.url.origin }
    // Sin esperar en bloque: el servidor corre en este mismo proceso.
    const lanzar = async (programa: string, ...args: string[]) => {
      const p = Bun.spawn([programa, ...args], { cwd: casa, env, stdin: 'ignore', stdout: 'pipe', stderr: 'pipe' })
      const [salida, error, codigo] = await Promise.all([new Response(p.stdout).text(), new Response(p.stderr).text(), p.exited])
      return { salida, error, codigo }
    }
    const nubeiro = async (...args: string[]) => {
      const r = await lanzar(join(casa, '.local/bin/nubeiro'), ...args)
      expect(r, args.join(' ')).toMatchObject({ error: '', codigo: 0 })
      return r.salida
    }
    const foto = () => ['.config/nubeiro', '.local/state/nubeiro'].flatMap(c => readdirSync(join(casa, c), { recursive: true }).map(String).sort().filter(f => statSync(join(casa, c, f)).isFile()).map(f => `${c}/${f} ${readFileSync(join(casa, c, f), 'utf8')}`))

    expect((await lanzar(join(process.env.PARIDAD!, 'go9'), 'instalar')).codigo).toBe(0)
    expect(await nubeiro('version')).toBe(`nubeiro ${go}\n`)
    // Con un paso a mano, la ejecución queda a medias en la versión en Go.
    await nubeiro('opciones', 'alumno', 'ana')
    const receta = join(casa, '.config/nubeiro/aws/recetas/mia')
    mkdirSync(receta, { recursive: true })
    await Bun.write(join(receta, 'receta.yaml'), 'receta: mia\ntitulo: mía\nservicios: [vpc]\nesquema: x\npasos:\n  - { id: vpc, titulo: vpc, usa: vpc-crear, con: { vpc_nombre: x, vpc_cidr: 10.0.0.0/16 } }\n  - { id: mano, titulo: a mano, manual: hazlo }\n  - { id: otra, titulo: otra, usa: vpc-crear, con: { vpc_nombre: y, vpc_cidr: 10.1.0.0/16 } }\n')
    await lanzar(join(casa, '.local/bin/nubeiro'), 'receta', 'mia', '--si')
    const antes = foto()

    publicadas = [go, ts]
    expect(await nubeiro('actualizar')).toContain(`${go} → ${ts}`)
    expect(await nubeiro('version')).toBe(`nubeiro ${ts}\n`)
    expect(await nubeiro('ejecuciones')).toContain('a medias')
    expect(await nubeiro('volver')).toContain(go)
    expect(foto()).toEqual(antes)
    expect(await nubeiro('actualizar')).toContain(`${go} → ${ts}`)
    expect(await nubeiro('actualizar')).toContain('al día')
    expect(await nubeiro('seguir', '1')).toContain('ejecución 0001')
    await nubeiro('volver')
    expect(await nubeiro('version')).toBe(`nubeiro ${go}\n`)
    expect(await nubeiro('limpiar', '1', '--confirmar', '0001')).toContain('limpiada')
    expect(readFileSync(join(casa, 'ordenes.log'), 'utf8').match(/create-vpc|delete-vpc/g)).toEqual(['create-vpc', 'create-vpc', 'delete-vpc', 'delete-vpc'])
    await nubeiro('volver')
    await nubeiro('doctor').catch(() => {})
    expect(await nubeiro('desinstalar')).toContain('quitado')
    expect(existsSync(join(casa, '.local/share/nubeiro'))).toBe(false)
    expect(existsSync(join(casa, '.config/nubeiro/perfil.yaml'))).toBe(true)
  } finally {
    servidor.stop(true)
    chmodSync(casa, 0o700)
    rmSync(casa, { recursive: true, force: true })
  }
}, 240_000)
