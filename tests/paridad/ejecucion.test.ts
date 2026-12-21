import { expect, test } from 'bun:test'
import { cpSync, mkdirSync, mkdtempSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { completarPasoManual } from '../../src/ejecucion'

const receta = `receta: mano
titulo: con un paso a mano
valores:
  punto: { titulo: dónde se monta, defecto: /datos }
pasos:
  - id: vpc
    titulo: vpc
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: montar
    titulo: montar el disco
    manual: montar en {punto}
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances --instance-type t3.micro --subnet {vpc_id}
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
`

function go(hogar: string, ...args: string[]) {
  const proceso = Bun.spawnSync([`${process.env.PARIDAD}/go9`, ...args], {
    cwd: hogar,
    env: { HOME: hogar, AWS_FALSO_DIR: hogar, PATH: join(hogar, 'bin') },
    stdin: 'ignore', stderr: 'pipe', timeout: 5000,
  })
  expect(proceso.exitCode, proceso.stderr.toString()).toBe(0)
  return proceso.stdout.toString()
}

test('rechaza estados ambiguos, no manuales o dañados sin modificar el archivo', () => {
  const dir = mkdtempSync(join(tmpdir(), 'avance rechazado '))
  const archivo = join(dir, 'ejecucion.json')
  const manual = '{"id":"montar","estado":"a mano"}'
  try {
    for (const datos of [
      '{',
      `{"estado":"hecha","pasos":[${manual}]}`,
      `{"estado":"a medias","pasos":[${manual},${manual}]}`,
      `{"estado":"a medias","pasos":[{"id":"montar","estado":"hecho","estado":"a mano"}]}`,
      `{"estado":"a medias","pasos":[{"id":"montar","estado":"pendiente"}]}`,
      `{"estado":"a medias","pasos":[]}`,
    ]) {
      writeFileSync(archivo, datos)
      expect(() => completarPasoManual(dir, 'montar', new Date())).toThrow()
      expect(readFileSync(archivo, 'utf8')).toBe(datos)
    }
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
})

test('conserva campos desconocidos y cifras que no caben en un entero de JavaScript', () => {
  const dir = mkdtempSync(join(tmpdir(), 'avance preciso '))
  const archivo = join(dir, 'ejecucion.json')
  const extra = '"futuro": {"cada": 9007199254740993, "texto": "a mano"}'
  try {
    writeFileSync(archivo, `{"estado":"a medias","pasos":[{"id":"montar","estado":"a mano"}],${extra}}`)
    completarPasoManual(dir, 'montar', new Date())
    const avance = readFileSync(archivo, 'utf8')
    expect(avance).toContain(extra)
    expect(() => completarPasoManual(dir, 'montar', new Date())).toThrow()
    expect(readFileSync(archivo, 'utf8')).toBe(avance)
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
})

test('Go retoma el avance manual de TypeScript sin recrear la vpc y limpia en orden inverso', () => {
  const raiz = mkdtempSync(join(tmpdir(), 'ida y vuelta '))
  try {
    const original = join(raiz, 'original')
    const copia = join(raiz, 'copia')
    const carpeta = join(original, '.config/nubeiro/aws/recetas/mano')
    mkdirSync(carpeta, { recursive: true })
    writeFileSync(join(carpeta, 'receta.yaml'), receta)
    mkdirSync(join(original, 'bin'))
    symlinkSync(join(import.meta.dir, '../aws-falso/aws'), join(original, 'bin/aws'))
    symlinkSync(Bun.which('python3')!, join(original, 'bin/python3'))
    expect(go(original, 'receta', 'mano', '--contexto', 'academy', '--si')).toContain('nubeiro seguir 0001')
    const ruta = '.local/state/nubeiro/ejecuciones/0001'
    const leer = (hogar: string) => readFileSync(join(hogar, ruta, 'ejecucion.json'), 'utf8')
    const pausa = leer(original)
    const esperado = JSON.parse(pausa)
    expect(esperado.estado).toBe('a medias')
    expect(esperado.pasos[1].estado).toBe('a mano')
    cpSync(original, copia, { recursive: true })
    const fin = new Date()
    completarPasoManual(join(copia, ruta), 'montar', fin)
    esperado.pasos[1].estado = 'hecho'
    esperado.pasos[1].fin = fin.toISOString()
    expect(JSON.parse(leer(copia))).toEqual(esperado)
    expect(statSync(join(copia, ruta, 'ejecucion.json')).mode & 0o777).toBe(0o600)
    const salida = go(copia, 'seguir', '0001')
    expect(salida).toContain('hecha · 3 de 3')
    expect(salida).not.toContain('hecho a mano')
    expect(go(copia, 'limpiar', '0001', '--confirmar', '0001')).toContain('limpiada')
    const ordenes = readFileSync(join(copia, 'ordenes.log'), 'utf8').split('\n')
    expect(ordenes.filter(l => l.startsWith('aws ec2 ')).map(l => l.split(' --profile')[0])).toEqual([
      'aws ec2 create-vpc --cidr-block 10.0.0.0/16',
      'aws ec2 run-instances --instance-type t3.micro --subnet vpc-0001',
      'aws ec2 terminate-instances --instance-ids i-0002',
      'aws ec2 delete-vpc --vpc-id vpc-0001',
    ])
    expect(leer(original)).toBe(pausa)
  } finally {
    rmSync(raiz, { recursive: true, force: true })
  }
})
