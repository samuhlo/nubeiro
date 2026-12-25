import { expect, test } from 'bun:test'
import { lstatSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import casos from './jmespath.json'
import { consultar } from '../../src/jmespath'

const catalogo = join(process.env.PARIDAD!, 'ts/catalogo/aws')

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
  // Salieron de romper archivos al azar.
  'llaves vacías y más': 'pasos:\n  - {} id: a, orden: aws }', 'corchetes vacíos y más': 'programas:\n  - [] a: b',
  'lista con etiqueta suelta': 'valores: !- []', 'mapa con etiqueta suelta': 'pasos: !- {a: b}',
  'marca sin clase': 'valores: {a: {}}\npasos: [{id: a, orden: "aws {:a} {:b} {: a}", deshace: "no"}]', 'llave suelta tras una eñe': 'pasos: [{id: a, orden: "aws --descripción ñandú} x", deshace: "no"}]',
  'pregunta sin extrae': 'pasos: [{id: a, orden: aws, deshace: [{orden: aws, hasta: b}]}]', 'expresión que acaba en guion': 'pasos: [{id: a, orden: aws, deshace: "no", guarda: {b: "a | [- "}}]',
  'es nulo': 'comprobaciones: [{titulo: a, orden: aws, es: null}]', 'tipos dentro de un paso': 'pasos: [{id: a, calcula: {lineas: [uno, [dos]]}, si_falla: [a]}]',
}

test('un yaml roto o con datos de otro tipo da la misma línea y la misma razón que en Go', () => {
  const nombres = Object.keys(rotos).map(n => n.replaceAll(' ', '-'))
  const { lineas } = comparar(Object.fromEntries(Object.values(rotos).map((texto, i) => [`recetas/${nombres[i]}/receta.yaml`, texto])))
  const leida = ['corchetes-vacíos-y-más', 'decimal-como-número', 'dos-documentos', 'binario', 'nulos', 'vacio', 'comentario', 'número-como-texto', 'lista-con-nulos', 'es-nulo', 'mezcla']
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
    const fuentes = readdirSync(join(catalogo, carpeta)).sort().filter(n => archivo || n.endsWith('.yaml')).map(n => readFileSync(join(catalogo, carpeta, n, archivo), 'utf8'))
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

const plantilla = (nombre: string) => readFileSync(join(catalogo, '..', nombre), 'utf8').replace('{usuario}', 'ana')
const guardado = (cambio: [string, string] = ['', '']) => `actual: curso
contextos:
  curso:
    proveedor: aws
    perfil: academy
    region: us-east-1
    clase: learner lab
    real: no
    conectado: 2026-01-02T10:00:00Z
    cuenta: "471200008830"
`.replace(...cambio)

// Lanza una orden sobre un archivo de configuración y devuelve también cómo queda.
function configurar(bin: string, archivo: string, texto: string, args: string[]) {
  const casa = mkdtempSync(join(tmpdir(), 'configuración '))
  try {
    const dir = join(casa, '.config/nubeiro')
    mkdirSync(dir, { recursive: true })
    writeFileSync(join(dir, archivo), texto)
    symlinkSync(Bun.which('python3')!, join(casa, 'python3'))
    symlinkSync(join(import.meta.dir, '../aws-falso/aws'), join(casa, 'aws'))
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, ...args], { cwd: casa, env: { HOME: casa, PATH: casa, AWS_FALSO_DIR: casa }, stdin: 'ignore', timeout: 8000 })
    return { codigo: p.exitCode, salida: p.stdout.toString().replaceAll(casa, 'CASA'), error: p.stderr.toString().replaceAll(casa, 'CASA'), queda: readFileSync(join(dir, archivo), 'utf8') }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

const perfil = plantilla('perfil.yaml'), preferencias = plantilla('preferencias.yaml'), ia = plantilla('ia.yaml')
const configuraciones: [string, string, string[][], [string, string][]][] = [
  ['contextos.yaml', 'CONTEXTOS_ROTOS', [['contexto'], ['contexto', 'curso', '--real', 'sí'], ['conectar'], ['contexto', 'quitar', 'curso'], ['-vista', 'contexto']], [
    ['sin cerrar', 'a: ['], ['lista', 'contextos: [a]'], ['texto', 'contextos: {a: b}'], ['actual en lista', 'actual: [a]'], ['clave de más', 'otra: 1'],
    ['marca que no es sí ni no', guardado(['real: no', 'real: quizá'])], ['errata', guardado(['real: no', 'raal: no'])],
    ['fecha que no lo es', guardado(['2026-01-02T10:00:00Z', 'ayer'])], ['fecha a medias', guardado(['2026-01-02T10:00:00Z', '"2026-01-02 10"'])], ['dos veces', guardado() + '  curso: {}\n'],
  ]],
  ['perfil.yaml', 'HOGAR_ROTO', [['opciones'], ['identidad'], ['contexto'], ['receta', 'comprobar', 'bucket'], ['opciones', 'region', 'eu-west-1']], [
    ['sin cerrar', 'a: ['], ['clave de más', perfil + '\notra: 1\n'], ['lista', '- a'], ['vacío', ''], ['tabulador', '\ta: b'],
    ['dos veces', perfil + '\nalumno: x\nalumno: y\n'], ['identidades en lista', 'identidades: [a]'], ['identidad de texto', 'identidades: {a: b}'],
    ['etiquetas en lista', 'alumno: ana\netiquetas: [a]'], ['etiqueta en lista', 'alumno: ana\netiquetas: {a: [b]}'], ['etiqueta repetida', 'alumno: ana\netiquetas: {a: b, a: c}'],
    ['patrón en lista', 'alumno: ana\npatrones: {a: [b]}'], ['región en lista', 'alumno: ana\nregion: [a]'], ['identidad que no existe', 'alumno: ana\nidentidad: nadie'],
  ]],
  ['preferencias.yaml', 'HOGAR_ROTO', [['opciones'], ['identidad'], ['contexto'], ['opciones', 'ver_ordenes', 'siempre']], [
    ['clave de más', 'otra: 1'], ['lista', '- a'], ['tabulador', '\ta: b'], ['ia de texto', 'ia: x'], ['motor en lista', 'ia: {motor: [a]}'],
    ['ver_ordenes en lista', 'ver_ordenes: [a]'], ['ver_ordenes con cero delante', 'ver_ordenes: 010'], ['mirar_versiones', 'mirar_versiones: quizá'], ['recetas_por', 'recetas_por: color'],
  ]],
  ['ia.yaml', 'IA_ROTA', [['opciones', 'ia.motor', 'n']], [
    ['sin cerrar', 'a: ['], ['lista', 'motores: [a]'], ['texto', 'motores: {a: b}'], ['clave de más', 'motores: {a: {otra: 1}}'], ['errata', ia.replace('pregunta: ', 'preguntas: ')],
    ['orden mal escrita', 'motores: {a: {programa: a, pregunta: a, con_modelo: "\'x"}}'], ['columna de texto', 'motores: {a: {programa: a, pregunta: a, modelos: {columna: uno}}}'],
  ]],
]
for (const [archivo, codigo, ordenes, textos] of configuraciones) for (const [titulo, texto] of textos) {
  test(`${archivo} con erratas lo dice y no se toca: ${titulo}`, () => {
    for (const args of ordenes) {
      const base = configurar('go9', archivo, texto, args)
      expect(base.queda).toBe(texto)
      if (args[0] !== '-vista') expect(base.error).toContain(codigo)
      expect(configurar('nubeiro-ts', archivo, texto, args)).toEqual(base)
    }
  })
}

for (const [archivo, titulo, texto, ...ordenes] of [
  ['preferencias.yaml', 'vacío', '', ['opciones'], ['opciones', 'ver_ordenes', 'siempre'], ['opciones', 'recetas_por', '--quitar']],
  ['preferencias.yaml', 'solo comentarios', '# nada\n', ['opciones'], ['opciones', 'mirar_versiones', 'no']],
  ['preferencias.yaml', 'sí y no en inglés', 'mirar_versiones: true\nver_ordenes:\n', ['opciones'], ['opciones', 'ver_ordenes', 'siempre']],
  ['perfil.yaml', 'números y fechas como texto', 'alumno: 007\nnombre_completo: 2026-01-02\netiquetas: {a: 010, b: 1e3}\nregion: us-east-1\n', ['opciones'], ['identidad'], ['opciones', 'etiquetas.a', 'x']],
  ['perfil.yaml', 'identidad con huecos', 'alumno: ana\netiquetas: {a: 1, b: 2}\nidentidad: otra\nidentidades:\n  otra: {alumno: "", etiquetas: {b: 3}}\n  nada:\n', ['opciones'], ['identidad'], ['opciones', 'etiquetas.b', '4']],
  ['contextos.yaml', 'vacío', '', ['contexto'], ['contexto', 'academy', '--real', 'sí']],
  ['contextos.yaml', 'contexto sin datos', 'contextos:\n  a:\n', ['contexto'], ['contexto', 'academy']],
  ['contextos.yaml', 'ancla', guardado(['  curso:', '  curso: &a']) + '  otro: *a\n', ['contexto'], ['contexto', 'otro', '--real', 'sí']],
  ['contextos.yaml', 'fecha sin hora', guardado(['2026-01-02T10:00:00Z', '2026-1-2']), ['contexto', 'curso', '--real', 'sí']],
  ['contextos.yaml', 'cuenta con ceros', guardado(['"471200008830"', '000123']), ['contexto', 'curso', '--real', 'sí']],
] as [string, string, string, ...string[][]][]) {
  test(`${archivo}: ${titulo}`, () => {
    for (const args of ordenes) {
      const base = configurar('go9', archivo, texto, args)
      expect(base.codigo).toBe(0)
      expect(configurar('nubeiro-ts', archivo, texto, args)).toEqual(base)
    }
  })
}

const perfiles = {
  'el de serie': perfil,
  'con comentarios y huecos': '# mío\nalumno: casa   # el sufijo\nnombre_completo: ""\n\netiquetas:\n    Otra: uno\n    # seguir\n\nregion: vieja\ndefecto: { tipo: t3.micro, disco: { gib: 8, tipo: "gp3" } } # aquí\n\npatrones:\n\nidentidades:\n  curso:\n    alumno: ana\n    etiquetas: { a: b }\n',
  'sin fin de línea': "alumno: 'ca''sa'\nnombre_completo: |\n  Ana\n  Pérez\ndefecto:\n  gib: 8\n  medio: 1.5\n  lista: [a]\nidentidad: curso\nidentidades: {curso: {alumno: ana}}",
  'con saltos de Windows': 'alumno: casa\r\nregion: vieja\r\netiquetas:\r\n  a: b\r\n',
  'con anclas': 'alumno: &a casa\nnombre_completo: *a\netiquetas: &e {a: b}\npatrones: *e\n',
}
const cambios = [
  ['alumno', 'pepe'], ['alumno', '010'], ['nombre_completo', 'Ana: Pérez #1'], ['nombre_completo', 'di "hola" \\'], ['nombre_completo', '--quitar'], ['region', 'eu-west-1'], ['region', '--quitar'],
  ['etiquetas.Equipo', 'web'], ['etiquetas.a', '1e3'], ['etiquetas.Otra', ''], ['etiquetas.Otra', '--quitar'], ['etiquetas.a', '--quitar'], ['etiquetas.a', '--renombrar', 'con espacio'], ['etiquetas.a', '--renombrar', 'true'],
  ['patrones.vpc', 'Red-{alumno}'], ['patrones.nuevo', 'x'], ['patrones.vpc', '--quitar'], ['defecto.disco.gib', '20'], ['defecto.disco.gib', 'mucho'], ['defecto.disco.gib', '--quitar'], ['defecto.disco.tipo', '--quitar'],
  ['defecto.gib', '1000000.5'], ['defecto.gib', '1e+06'], ['defecto.medio', '--quitar'], ['defecto.lista', 'b'], ['defecto.lista.uno', 'b'], ['defecto.tipo.uno', 'b'], ['defecto.a.b.c', 'true'], ['defecto.tipo', 'null'], ['defecto', 'x'], ['identidad', 'curso'],
]
for (const [titulo, texto] of Object.entries(perfiles)) {
  test(`cambiar una opción deja el mismo archivo que Go: perfil ${titulo}`, () => {
    for (const args of [...cambios.map(c => ['opciones', ...c]), ['identidad', 'quitar', 'curso'], ['identidad', 'guardar', 'curso', '--nombre-completo', 'Ana Mar', '--etiqueta', 'x=y z'], ['identidad', 'guardar', 'otra', '--alumno', 'eva']]) {
      expect(configurar('nubeiro-ts', 'perfil.yaml', texto, args), args.join(' ')).toEqual(configurar('go9', 'perfil.yaml', texto, args))
    }
  })
}

test('cambiar una preferencia deja el mismo archivo que Go', () => {
  for (const texto of ['', '# nada', preferencias, 'ia: {motor: claude, esfuerzo: high}\n', 'ia:\nagente:\n', 'ver_ordenes: "siempre" # a mano\n\n\nia:\n  motor: claude\n  modelo: opus\n']) {
    for (const args of [['ver_ordenes', 'A Petición'], ['ver_ordenes', '--quitar'], ['mirar_versiones', 'YES'], ['mirar_versiones', 'quizá'], ['recetas_por', 'modulo'], ['agente', 'claude -p --tools ""'], ['ia.motor', 'openai'], ['ia.motor', ''], ['ia.modelo', '--quitar'], ['ia', 'x']]) {
      expect(configurar('nubeiro-ts', 'preferencias.yaml', texto, ['opciones', ...args]), `${texto} ${args.join(' ')}`).toEqual(configurar('go9', 'preferencias.yaml', texto, ['opciones', ...args]))
    }
  }
})

test('cambiar una opción de un archivo enlazado escribe el de verdad con sus permisos', () => {
  const cambiar = (bin: string) => {
    const casa = mkdtempSync(join(tmpdir(), 'enlace '))
    try {
      const enlace = join(casa, '.config/nubeiro/perfil.yaml'), real = join(casa, 'mío.yaml')
      mkdirSync(join(enlace, '..'), { recursive: true })
      writeFileSync(real, 'alumno: casa\n', { mode: 0o640 })
      symlinkSync(real, enlace)
      const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'opciones', 'alumno', 'ana'], { cwd: casa, env: { HOME: casa, PATH: casa } })
      return [p.exitCode, lstatSync(enlace).isSymbolicLink(), statSync(real).mode & 0o777, readFileSync(real, 'utf8')]
    } finally { rmSync(casa, { recursive: true, force: true }) }
  }
  expect(cambiar('nubeiro-ts')).toEqual([0, true, 0o640, 'alumno: ana\n'])
  expect(cambiar('go9')).toEqual(cambiar('nubeiro-ts'))
})

test('un contexto sin perfil, o con uno que parece una opción, no llega a lanzar nada', () => {
  for (const malo of ['""', '--endpoint-url=https://fuera.invalid']) {
    const r = configurar('nubeiro-ts', 'contextos.yaml', guardado(['perfil: academy', `perfil: ${malo}`]), ['contexto'])
    expect(r.codigo).toBe(1)
    expect(r.error).toContain('el contexto «curso» no tiene un perfil válido')
  }
})

test('unas anclas que se multiplican se rechazan sin llenar la memoria', () => {
  const niveles = Array.from({ length: 30 }, (_, i) => `  a${i + 1}: &a${i + 1} [${Array(9).fill('*a' + i).join(', ')}]`)
  const bomba = `alumno: ana\ndefecto:\n  a0: &a0 x\n${niveles.join('\n')}\n`
  const base = configurar('go9', 'perfil.yaml', bomba, ['opciones'])
  expect(base.error).toContain('excessive aliasing')
  expect(configurar('nubeiro-ts', 'perfil.yaml', bomba, ['opciones'])).toEqual(base)
})
