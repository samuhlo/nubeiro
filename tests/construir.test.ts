import { afterAll, expect, test } from 'bun:test'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import type { Respuesta, Vista } from '../src/pantalla'

// La pantalla de construir, tecla a tecla, y lo que sale de ella lanzado con nubeiro contra
// el aws de mentira.

const raiz = join(import.meta.dir, '..'), casa = mkdtempSync(join(tmpdir(), 'construir-'))
// GUARD -> Antes de cargar nada: el catálogo lee también lo propio, y no puede ser lo de
// quien lanza las pruebas.
for (const x of ['XDG_CONFIG_HOME', 'XDG_STATE_HOME', 'XDG_DATA_HOME']) process.env[x] = mkdtempSync(join(tmpdir(), 'construir-'))
process.env.NO_COLOR = '1'
process.env.PATH = `${join(casa, 'bin')}:${process.env.PATH}`
process.env.AWS_FALSO_DIR = casa
mkdirSync(join(casa, 'bin'))
symlinkSync(join(raiz, 'tests/aws-falso/aws'), join(casa, 'bin/aws'))
writeFileSync(join(casa, 'bin/curl'), '#!/bin/sh\necho 203.0.113.7\n', { mode: 0o755 })
afterAll(() => rmSync(casa, { recursive: true, force: true }))
const { VistaConstruir } = await import('../src/vista-construir')
const { VistaNueva } = await import('../src/vista-nueva')
const { VistaRecetas } = await import('../src/vista-recetas')
const catalogo = await import('../src/catalogo')
// Con varios archivos de prueba en un proceso, manda la carpeta del primero que cargó.
const { configuracion, estado } = await import('../src/hogar')
const borradores = join(configuracion, 'aws/borradores')

function nubeiro(...args: string[]) {
  const p = Bun.spawnSync(['bun', join(raiz, 'src/nubeiro.ts'), ...args], {
    cwd: casa, stdin: 'ignore', env: { HOME: casa, XDG_CONFIG_HOME: dirname(configuracion), XDG_STATE_HOME: dirname(estado), TMPDIR: casa, AWS_FALSO_DIR: casa, PATH: process.env.PATH },
  })
  return { codigo: p.exitCode, salida: p.stdout.toString() + p.stderr.toString() }
}

const nombres: Record<string, string> = { '⏎': 'return', '←': 'escape', '↓': 'down', '↑': 'up', '␣': 'space' }

// Pulsa cada letra; «⏎←↓↑␣» son teclas con nombre y «^u», ctrl+u.
async function pulsar(vista: Vista, teclas: string) {
  let ultima: Respuesta | undefined
  for (const [t] of teclas.matchAll(/\^.|[^]/gu)) {
    const ctrl = t.length === 2 && t[0] === '^', letra = ctrl ? t[1] : t, mayuscula = /^[A-ZÁÉÍÓÚÑ]$/.test(letra)
    ultima = await vista.tecla({ name: nombres[letra] ?? letra.toLowerCase(), sequence: nombres[letra] ? letra === '␣' ? ' ' : '\r' : letra, shift: mayuscula, ctrl }) ?? undefined
  }
  return ultima
}
const ver = (v: Vista, columnas = 120, alto = 40) => v.pintar(columnas, alto)
const añadir = (que: string) => `af${que}⏎⏎`
const nueva = (nombre: string) => VistaConstruir.nueva(nombre, () => {})

test('desde «receta nueva» se llega a construir, y el nombre tiene que valer y estar libre', async () => {
  const v = new VistaNueva(() => {})
  expect(ver(v)).toContain('construir')
  await pulsar(v, '↓⏎')
  expect((await pulsar(v, 'Mal⏎'))?.aviso).toContain('minúsculas')
  const otra = new VistaNueva(() => {})
  expect((await pulsar(otra, '↓⏎peering⏎'))?.aviso).toContain('ya hay una receta')
  const buena = new VistaNueva(() => {}), r = await pulsar(buena, '↓⏎tienda⏎')
  expect(r?.cambiar && ver(r.cambiar)).toContain('018  CONSTRUIR · tienda')
})

test('una práctica entera solo con teclas: se ve crecer, se guarda, se lanza y se limpia', async () => {
  const v = nueva('tienda')
  await pulsar(v, añadir('crear una vpc'))
  expect(ver(v)).toContain('┌ vpc ')
  await pulsar(v, '←' + añadir('crear una subred') + '⏎^upublica⏎')
  // Lo de dentro sale dentro, y su vpc no se ha preguntado.
  expect(ver(v)).toMatch(/┌ vpc · [^┐]*┐/)
  expect(ver(v)).toContain('│ publica')
  await pulsar(v, '←' + añadir('lanzar una máquina'))
  expect(ver(v)).toContain('✗ falta elegir')
  // Crea ahí mismo el grupo que le falta, y vuelve a ella.
  await pulsar(v, '⏎⏎')
  expect(ver(v)).not.toContain('✗')
  expect(ver(v)).toContain('sg SG-Web-')
  await pulsar(v, '←G' + añadir('abrir un puerto a mi ip'))
  expect(ver(v)).toContain('mi ip')
  expect((await pulsar(v, '←g'))?.aviso).toBe('«tienda» guardada')
  catalogo.recargar()
  expect(catalogo.todas.find(r => r.receta === 'tienda')).toMatchObject({ borrador: true })
  expect(nubeiro('receta', 'comprobar', 'tienda').salida).toContain('sin errores · sin avisos')
  const hecha = nubeiro('receta', 'tienda', '--si')
  expect(hecha.salida).toContain('hecha · 5 de 5')
  const ordenes = readFileSync(join(casa, 'ordenes.log'), 'utf8')
  expect(ordenes).toMatch(/run-instances .*--subnet-id subnet-\S+ --security-group-ids sg-/)
  const n = /ejecución (\d+)/.exec(hecha.salida)![1]
  expect(nubeiro('limpiar', n, '--confirmar', n).salida).toContain('limpiada')
}, 60_000)

test('al salir con cambios pregunta, y sin guardar no deja nada', async () => {
  const v = nueva('olvidada')
  expect(await pulsar(v, '←')).toMatchObject({ volver: true })
  await pulsar(v, añadir('crear un bucket') + '←')
  expect(ver(v)).toContain('sin guardar')
  expect((await pulsar(v, '←'))?.volver).toBeUndefined()
  expect(ver(v)).toContain('tiene cambios sin guardar')
  expect((await pulsar(v, '←'))?.volver).toBeUndefined()
  expect(await pulsar(v, '←s')).toMatchObject({ volver: true })
  expect(existsSync(join(borradores, 'olvidada'))).toBe(false)
  const otra = nueva('recordada')
  expect(await pulsar(otra, añadir('crear un bucket') + '←←g')).toMatchObject({ volver: true })
  expect(existsSync(join(borradores, 'recordada/receta.yaml'))).toBe(true)
})

test('un dato que no vale se dice y se sigue escribiendo; lo que se elige sale de su lista', async () => {
  const v = nueva('datos')
  await pulsar(v, añadir('crear una vpc'))
  expect((await pulsar(v, '↓⏎^uhola⏎'))?.aviso).toContain('no es un cidr')
  expect(ver(v)).toContain('hola▏')
  await pulsar(v, '^u192.168.0.0/16⏎')
  expect(ver(v)).toContain('192.168.0.0/16')
  // «s» vuelve a lo de serie.
  await pulsar(v, 's')
  expect(ver(v)).toContain('10.0.0.0/16')
})

test('al abrir algo a medias, el cursor va a lo que le falta', async () => {
  const v = nueva('medias')
  await pulsar(v, añadir('crear una vpc') + '←' + añadir('crear una subred') + '←' + añadir('lanzar una máquina') + '←')
  await pulsar(v, '⏎')
  expect(ver(v)).toMatch(/▸ grupo de seguridad +✗ falta elegir/)
})

test('quitar dice qué depende de ello y deja elegir', async () => {
  const v = nueva('quitar')
  await pulsar(v, añadir('crear una vpc') + '←' + añadir('crear una subred') + '←')
  await pulsar(v, '↑d')
  expect(ver(v)).toMatch(/quitar «VPC-[^»]*»: depende de ella Subred-/)
  await pulsar(v, 'x')
  expect(ver(v)).toContain('subred')
  await pulsar(v, 'd⏎')
  expect(ver(v)).toContain('falta elegir: vpc')
  expect((await pulsar(v, 'x'))?.aviso).toContain('falta elegir: vpc')
})

test('con varias que valen, las del montaje van primero; en una lista se marcan varias', async () => {
  const v = nueva('varias')
  await pulsar(v, añadir('crear una vpc') + '←' + añadir('crear una subred') + '⏎^ua⏎←↑' + añadir('crear una subred') + '⏎^ub⏎←')
  await pulsar(v, añadir('crear un balanceador de aplicación'))
  // Las dos subredes se conectan solas; se desmarca una.
  expect(ver(v)).toMatch(/subredes .* a, b /)
  await pulsar(v, '↑'.repeat(9) + '⏎')
  expect(ver(v)).toMatch(/● a/)
  await pulsar(v, '␣⏎')
  expect(ver(v)).toMatch(/subredes .* b /)
})

test('una receta tuya hecha de piezas se vuelve a abrir con «c»; una de serie, no', async () => {
  const lista = new VistaRecetas('recetas')
  await pulsar(lista, 'g')
  let r: Respuesta | undefined
  for (let i = 0; i < 12 && !r?.abrir; i++) { await pulsar(lista, '↓'); if (ver(lista).includes('nubeiro receta tienda')) r = await pulsar(lista, 'c') }
  expect(r?.abrir && ver(r.abrir)).toContain('018  CONSTRUIR · tienda')
  await pulsar(r!.abrir!, añadir('crear un bucket') + '←')
  // Si otro la ha cambiado mientras tanto, no se pisa.
  const ruta = join(borradores, 'tienda/receta.yaml'), antes = readFileSync(ruta, 'utf8')
  writeFileSync(ruta, antes + '# otro\n')
  expect((await pulsar(r!.abrir!, 'g'))?.aviso).toContain('ha cambiado fuera')
  expect(readFileSync(ruta, 'utf8')).toBe(antes + '# otro\n')
  writeFileSync(ruta, antes)
  expect((await pulsar(r!.abrir!, 'g'))?.aviso).toContain('guardada')
  expect(readFileSync(ruta, 'utf8')).toContain('bucket-crear')
  expect(() => VistaConstruir.abrir('peering', () => {})).toThrow('es de serie')
})

test('lo que falta se dice, y «o» lo pone con lo que necesite', async () => {
  const v = nueva('coja')
  await pulsar(v, añadir('crear una vpc') + '←' + añadir('crear una subred') + '←' + añadir('lanzar una máquina') + '⏎⏎←↑')
  expect(ver(v)).toContain('no sale a internet')
  expect(ver(v)).toContain('o asociar una tabla a una subred, y antes crear una tabla de rutas')
  expect((await pulsar(v, 'o'))?.aviso).toBe('añadido: asociar una tabla a una subred, crear una tabla de rutas')
  // La tabla no lleva a ningún sitio, y hay varias maneras: se elige.
  await pulsar(v, 'G')
  expect(ver(v)).toContain('no tiene rutas')
  await pulsar(v, 'o')
  expect(ver(v)).toContain('para arreglarlo')
  expect(ver(v)).toMatch(/▸ añadir ruta a internet/)
  await pulsar(v, '⏎←')
  expect(ver(v)).toContain('internet gateway IGW-')
  expect(ver(v)).toContain('a internet')
  // El grupo sigue sin dejar entrar a nadie: se avisa, pero se puede lanzar.
  expect((await pulsar(v, 'g'))?.aviso).toBe('«coja» guardada')
})

test('se conecta con lo que ya hay en la cuenta, sin escribir su id', async () => {
  const v = nueva('ya-hecha')
  await pulsar(v, añadir('crear una subred'))
  expect(ver(v)).toContain('✗ falta elegir')
  await pulsar(v, '⏎')
  expect(ver(v)).toContain('buscar en la cuenta…')
  await pulsar(v, '↓↓⏎')
  expect(ver(v)).toMatch(/▸ vpc-serie/)
  await pulsar(v, '⏎')
  expect(ver(v)).not.toContain('✗')
  // Con la red de esa vpc, no con la de serie.
  expect(ver(v)).toMatch(/cidr +172\.31\.1\.0\/24/)
  await pulsar(v, '←')
  expect(ver(v)).toContain('vpc vpc-serie · de la cuenta')
  expect(ver(v)).toContain('┌ vpc · vpc-serie')
  await pulsar(v, 'g')
  const hecha = nubeiro('receta', 'ya-hecha', '--si', '--ordenes')
  expect(hecha.salida).toContain('hecha · 1 de 1')
  expect(hecha.salida).toContain('create-subnet --vpc-id vpc-serie')
  expect(hecha.salida).toContain('--cidr-block 172.31.1.0/24')
  // La vpc no la creó ella: limpiar no la toca.
  const n = /ejecución (\d+)/.exec(hecha.salida)![1], limpia = nubeiro('limpiar', n, '--confirmar', n).salida
  expect(limpia).toContain('delete-subnet')
  expect(limpia).not.toContain('delete-vpc')
}, 60_000)

test('en los valores de cualquier receta, «c» elige un recurso de la cuenta', async () => {
  const { abrirValores } = await import('../src/vista-receta')
  const v = (await abrirValores(catalogo.buscarPieza('grupo-crear')!)).abrir!
  expect(ver(v)).not.toContain('elegir de la cuenta')
  await pulsar(v, '↓')
  expect(ver(v)).toContain('c elegir de la cuenta')
  await pulsar(v, 'c')
  expect(ver(v)).toMatch(/▸ vpc-serie/)
  await pulsar(v, '⏎')
  expect(ver(v)).toMatch(/vpc +vpc-serie +\[tú\]/)
  // Escribirlo a mano sigue valiendo, y sin sesión se dice.
  await pulsar(v, '⏎^u')
  process.env.AWS_FALSO_FALLA = 'ec2 describe-vpcs=UnauthorizedOperation'
  await pulsar(v, '←')
  expect((await pulsar(v, 'c'))?.aviso).toContain('no se han podido mirar')
  delete process.env.AWS_FALSO_FALLA
})

test('nada se sale del ancho, en cada paso y en terminales pequeñas', async () => {
  const pasos = [...(añadir('crear una vpc') + '←' + añadir('crear una subred') + '←' + añadir('lanzar una máquina') + '⏎⏎a←d←a↓↓').matchAll(/\^.|[^]/gu)].map(m => m[0])
  for (const [columnas, alto] of [[56, 24], [80, 24], [140, 45]]) {
    const v = nueva('ancho')
    for (const t of pasos) {
      await pulsar(v, t)
      const lineas = ver(v, columnas, alto).split('\n')
      for (const l of lineas) expect(Bun.stringWidth(l), `${columnas}x${alto}\n${lineas.join('\n')}`).toBeLessThanOrEqual(columnas)
      expect(lineas.length, `${columnas}x${alto}\n${lineas.join('\n')}`).toBeLessThanOrEqual(alto)
    }
  }
})
