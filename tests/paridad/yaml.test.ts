import { expect, test } from 'bun:test'
import { mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import casos from './jmespath.json'
import { consultar } from '../../src/jmespath'

const catalogo = join(import.meta.dir, '../../catalogo/aws')

// Comprueba muchos archivos propios de una vez con las dos versiones.
function comparar(archivos: Record<string, string>) {
  const casa = mkdtempSync(join(tmpdir(), 'yaml '))
  try {
    for (const [ruta, texto] of Object.entries(archivos)) {
      const destino = join(casa, '.config/nubeiro/aws', ruta)
      mkdirSync(join(destino, '..'), { recursive: true })
      writeFileSync(destino, texto)
    }
    const [base, nueva] = ['go9', 'nubeiro-ts'].map(bin => {
      const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'receta', 'comprobar'], { cwd: casa, env: { HOME: casa, PATH: casa }, stdin: 'ignore', timeout: 20_000 })
      return { codigo: p.exitCode, error: p.stderr.toString(), lineas: p.stdout.toString().split('\n') }
    })
    // Go corta los textos largos por bytes y puede partir una tilde.
    const iguales = nueva.lineas.map((l, i) => base.lineas[i]?.includes('\ufffd') ? base.lineas[i] : l)
    expect({ ...nueva, lineas: iguales }).toEqual(base)
    return base
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

const rotos = {
  sangria: 'titulo: a\n grupo: b', tabulador: 'titulo: a\n\tgrupo: b', 'llave abierta': 'titulo: {', 'llave de más': 'titulo: a }\norigen: "b" }',
  'guion de más': 'titulo: a\n- pasos: []', 'sin dos puntos': 'titulo: a\ngrupo\norigen: b', 'coma que falta': 'patrones: {a: b c: d}',
  'comilla suelta': 'titulo: "a" b', 'escape raro': 'titulo: "\\q"', 'arroba': 'titulo: @a', 'ancla que no existe': 'titulo: *a',
  'ancla recursiva': 'patrones: &a {b: *a}', mezcla: 'patrones: &a {b: c}\netiquetas: {<<: *a}', 'mezcla de texto': 'patrones: {<<: a}',
  'dos documentos': 'titulo: a\n---\ntitulo: [', directiva: '%YAML 1.2\n---\ntitulo: a', 'etiqueta sin definir': 'titulo: !a!b c',
  'número como texto': 'titulo: 1e3\norigen: 010\ngrupo: 2026-01-02', 'texto como número': 'orden: primero', 'decimal como número': 'orden: 1.9',
  'lista como texto': 'titulo: [a]', 'mapa como texto': 'titulo: {a: b}', 'texto como lista': 'programas: aws', 'lista con nulos': 'programas: [aws, null, ~]',
  'número a la fuerza': 'orden: !!int uno', binario: 'titulo: !!binary aG9sYQ==', 'control': 'titulo: a\x01b', nulos: 'pasos: [null]\nvalores: {a: null}\nvariantes: {b: null}',
  'clave repetida': 'valores: {a: {}, a: {}}', 'dos claves repetidas': 'titulo: a\ntitulo: b\ngrupo: a\ngrupo: b', vacio: '', comentario: '# nada\n\t# más',
  'sí y no': 'valores: {a: {avanzado: quizá}}', 'cuando con mapa': 'pasos: [{id: a, cuando: {b: c}}]', 'duración': 'pasos: [{id: a, espera: {orden: aws, hasta: b, cada: 10}}]',
  'pregunta sin hasta': 'pasos: [{id: a, orden: aws, deshace: [{orden: aws}]}]', 'deshace con lista': 'pasos: [{id: a, orden: aws, deshace: [[a]]}]',
  'bloque con tabulador': 'describe: |\n \t a\n\t b', 'bloque sin sangría': 'describe: |0\n a', 'CRLF': 'titulo: a\r\norigen: b\r\n x: y\r\n',
  'marca con dos puntos de más': 'etiquetas: {a: "{etiquetas:vpc::x}", b: "{patron:a:b}"}',
  'es nulo': 'comprobaciones: [{titulo: a, orden: aws, es: null}]', 'tipos dentro de un paso': 'pasos: [{id: a, calcula: {lineas: [uno, [dos]]}, si_falla: [a]}]',
}

test('un yaml roto o con datos de otro tipo da la misma línea y la misma razón que en Go', () => {
  const nombres = Object.keys(rotos).map(n => n.replaceAll(' ', '-'))
  const { lineas } = comparar(Object.fromEntries(Object.values(rotos).map((texto, i) => [`recetas/${nombres[i]}/receta.yaml`, texto])))
  const leida = ['decimal-como-número', 'dos-documentos', 'binario', 'nulos', 'vacio', 'comentario', 'número-como-texto', 'lista-con-nulos', 'es-nulo', 'mezcla']
  for (const n of nombres) if (!leida.includes(n)) expect(lineas.some(l => l.startsWith('[ERR]') && l.includes(`/${n}/`)), n).toBe(true)
})

function azar(semilla: number) {
  return () => {
    semilla = semilla + 0x6d2b79f5 | 0
    let t = Math.imul(semilla ^ semilla >>> 15, 1 | semilla)
    t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t
    return ((t ^ t >>> 14) >>> 0) / 4294967296
  }
}

for (const [carpeta, archivo] of [['recetas', 'receta.yaml'], ['piezas', ''], ['recursos', ''], ['tarifas', '']]) {
  test(`trescientas roturas al azar de ${carpeta} se diagnostican igual que en Go`, () => {
    const dado = azar(20261223), uno = <T>(l: T[]) => l[Math.floor(dado() * l.length)]
    const fuentes = readdirSync(join(catalogo, carpeta)).filter(n => archivo || n.endsWith('.yaml')).map(n => readFileSync(join(catalogo, carpeta, n, archivo), 'utf8'))
    const trozos = ['{', '}', '[', ']', ',', ':', '#', '&a ', '*a', '!', '|', '>', "'", '"', '%', '@', '`', '-', '?', '\t', ' ', ': ', ' #', '- ', '\n', '\r\n', '!!int ', '<<: ', '---\n', '\\', 'ñ', '1e3', 'null']
    const archivos = Object.fromEntries(Array.from({ length: 300 }, (_, i) => {
      let texto = uno(fuentes)
      for (let n = Math.ceil(dado() * 2); n > 0; n--) {
        const p = Math.floor(dado() * texto.length)
        texto = texto.slice(0, p) + (dado() < 0.8 ? uno(trozos) : '') + texto.slice(p + Math.floor(dado() * 3))
      }
      return [archivo ? `${carpeta}/r${i}/${archivo}` : `${carpeta}/r${i}.yaml`, texto]
    }))
    expect(comparar(archivos).codigo).toBe(1)
  })
}

test('las expresiones JMESPath dan lo mismo que en Go, y lo que no es del lenguaje se rechaza', () => {
  for (const [expresion, esperado] of casos.expresiones) {
    let salida: unknown
    try { salida = consultar(structuredClone(casos.datos), expresion as string) }
    catch { salida = 'ERROR' }
    expect(salida, expresion as string).toEqual(esperado)
  }
})

test('una expresión con extensiones de otras librerías no pasa la comprobación', () => {
  const expresiones = ['a.mi-clave', 'a + b', '$.a', 'a ? b : c', '`sin comillas`', "'sin cerrar", 'a.', 'a[0]b']
  const { lineas } = comparar(Object.fromEntries(expresiones.map((x, i) => [`recetas/x${i}/receta.yaml`,
    `receta: x${i}\npasos:\n  - id: a\n    orden: aws\n    deshace: "no"\n    guarda: { b: ${JSON.stringify(x)} }\n`])))
  for (const x of expresiones) expect(lineas.join('\n')).toContain(`«${x}» no es una expresión válida`)
})
