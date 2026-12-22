import { expect, test } from 'bun:test'
import { mkdtempSync, rmSync, mkdirSync, readFileSync, writeFileSync, statSync, existsSync } from 'node:fs'
import { tmpdir, userInfo } from 'node:os'
import { join } from 'node:path'

function ejecutar(programa: string, hogar: string, args: string[], xdg?: string) {
  const p = Bun.spawnSync([`${process.env.PARIDAD}/${programa}`, ...args], {
    cwd: hogar, env: { HOME: hogar, PATH: hogar, XDG_CONFIG_HOME: xdg, XDG_STATE_HOME: xdg && join(hogar, 'estado') }, stdin: 'ignore', stderr: 'pipe', timeout: 5000,
  })
  return [p.exitCode, p.stdout.toString(), p.stderr.toString()]
}

for (const caso of ['emulador incompleto', 'equipo y órdenes', 'clave desconocida', 'servicios repetidos', 'proveedor mal escrito', 'clase sin emulador', 'sin servicios', 'puerto inválido', 'servicios como mapa', 'claves como mapa', 'tipo de recurso como mapa', 'emulador válido']) test(`comprobar valida el catálogo propio: ${caso}`, () => {
  const casa = mkdtempSync(join(tmpdir(), 'catalogo-'))
  const dir = join(casa, '.config/nubeiro/aws')
  const serie = (nombre: string) => readFileSync(join(import.meta.dir, '../../catalogo/aws', nombre), 'utf8')
  try {
    mkdirSync(dir, { recursive: true })
    const archivo = join(dir, 'emulador.yaml')
    const proveedor = join(dir, 'proveedor.yaml')
    switch (caso) {
      case 'sin servicios': writeFileSync(proveedor, 'proveedor: aws\nprograma: aws\ncontextos: {clases: {emulador: {emulador: sí}}}\n'); break
      case 'puerto inválido': writeFileSync(archivo, 'puerto: texto\n'); break
      case 'servicios como mapa': writeFileSync(proveedor, 'proveedor: aws\nservicios: {a: b}\n'); break
      case 'claves como mapa': writeFileSync(archivo, 'perfil:\n  claves: {a: b}\n'); break
      case 'tipo de recurso como mapa': writeFileSync(proveedor, 'servicios:\n  - servicio: vpc\n    recursos: {a: b}\n'); break
      case 'emulador válido': writeFileSync(archivo, serie('emulador.yaml')); break
      case 'emulador incompleto': writeFileSync(archivo, 'clase: desconocida\npuerto: 65536\nimagen: {version: {patron: "["}}\n'); break
      case 'equipo y órdenes': writeFileSync(archivo, serie('emulador.yaml').replace('equipo: macmini', 'equipo: -opcion').replace('docker build', 'otro build')); break
      case 'clave desconocida': writeFileSync(archivo, 'imagen:\n  desconocida: sí\n'); break
      case 'servicios repetidos': writeFileSync(proveedor, serie('proveedor.yaml').replace('\nservicios:\n', '\nservicios:\n  - servicio: vpc\n    recursos: [vpc, desconocido]\n  - titulo: sin nombre\n')); break
      case 'proveedor mal escrito': writeFileSync(proveedor, 'proveedor: aws\nversio_minima: "2"\n'); break
      case 'clase sin emulador': writeFileSync(proveedor, serie('proveedor.yaml').replace('emulador: sí', 'emulador: no')); break
    }
    const args = ['receta', 'comprobar']
    const base = ejecutar('go9', casa, args)
    if (caso !== 'sin servicios') expect(base[0]).toBe(caso === 'emulador válido' ? 0 : 1)
    expect(ejecutar('nubeiro-ts', casa, args)).toEqual(base)
  } finally { rmSync(casa, { recursive: true, force: true }) }
})

test('comprobar conserva la línea y el diagnóstico de YAML roto también en archivos sueltos', () => {
  const casa = mkdtempSync(join(tmpdir(), 'diagnosticos-'))
  const ejemplos = {
    'recetas/repetida/receta': 'receta: repetida\ntitulo: uno\ntitulo: dos',
    'recetas/comillas/receta': 'receta: comillas\ntitulo: "sin cerrar',
    'recetas/dos/receta': 'receta: dos\ntitulo: uno: dos',
    'recetas/tab/receta': 'receta: tab\npasos:\n\t- id: hola',
    'recetas/lista/receta': 'receta: lista\npasos: [uno, dos',
    'recetas/calculo/receta': 'receta: calculo\npasos:\n  - calcula:\n      lineas: [{grupo: a, cantidads: 2}]',
    'recetas/espera/receta': 'receta: espera\npasos:\n  - espera: {minuto: 1}',
    'recetas/mapa/receta': 'receta: mapa\npasos: {id: uno}',
    'recetas/valor/receta': 'receta: valor\nvalores:\n  nombre: {titulo: Ejemplo, con espacios}',
    'recursos/grupo': 'recurso: grupo\nlista: {columna: una}\nver:\n  campos: [{titu: algo}]',
    'listas/algo': 'lista: algo\nelemento: a',
    'tarifas/precio': 'tarifa: precio\nconceptos:\n  primero:\n    tramos: [{gb: 1, coste: 0}]',
    'simulacros/reloj': 'simulacro: reloj\nminutos: 5',
  }
  try {
    for (const [ruta, contenido] of Object.entries(ejemplos)) {
      const nombre = join(casa, '.config/nubeiro/aws', ruta + '.yaml')
      mkdirSync(join(nombre, '..'), { recursive: true })
      writeFileSync(nombre, contenido + '\n')
    }
    const args = ['receta', 'comprobar']
    const base = ejecutar('go9', casa, args)
    expect(base[0]).toBe(1)
    for (const ruta of Object.keys(ejemplos)) expect(base[1]).toContain(ruta + '.yaml')
    expect(ejecutar('nubeiro-ts', casa, args)).toEqual(base)
  } finally { rmSync(casa, { recursive: true, force: true }) }
})

test('comprobar separa los errores de lectura, las referencias y los avisos por línea sin lanzar órdenes', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'comprobar '))
  function poner(nombre: string, texto: string) {
    const ruta = join(hogar, '.config/nubeiro/aws', nombre)
    mkdirSync(join(ruta, '..'), { recursive: true })
    writeFileSync(ruta, texto)
  }
  try {
    poner('recetas/rara/receta.yaml', `receta: mal
valores:
  red: { tipo: nada, dentro_de: falta }
pasos:
  - id: uno
    orden: otro {nada} {fichero:datos.json} {fichero:ausente} {fichero:../fuera}
    guarda: { dato: 'mal[' }
  - id: uno
    usa: ausente
    region: inventada
comprobaciones:
  - titulo: coste
    total: { grupo: algo }
    es: texto
  - titulo: guardado
    orden: aws {dato}
    variante: falta
`)
    poner('recetas/rota/receta.yaml', 'receta: rota\nerror: aquí\n')
    poner('recetas/rara/datos.json', '{"v":"{fichero64:otro.sh}","nombre":"{inventado}","otro":"{fichero:otro.sh}"}')
    poner('recetas/rara/otro.sh', 'echo ${HOME} {fichero64:datos.json} {etiquetas:vpc}')
    const malformadas = ['valores: {a: null}', 'pasos: texto', 'comprobaciones: [texto]', 'pasos: [{id: a, usa: 123}]', 'pasos: [{id: a, orden: aws, calcula: {lineas: mal}}]', 'titulo: [']
    malformadas.forEach((dato, i) => poner(`recetas/r${i}/receta.yaml`, `receta: r${i}\n${dato}\n`))
    poner('recetas/rota2/receta.yaml', 'receta: rota2\nvalores:\n  red: { tipe: texto }\n')
    poner('variantes/rara.yaml', 'externa:\n  desconocido: texto\n')
    poner('piezas/bucket-crear.yaml', 'pieza: bucket-crear\ndescribe: prueba\nservicios: [s3]\npasos:\n  - id: falla\n    orden: aws {fichero:ausente}\n    deshace: no\n')
    poner('borradores/bucket/receta.yaml', 'receta: bucket\n')
    poner('recursos/nuevo.yaml', 'recurso: nuevo\nlista: { desde: nada }\nconsola: "{invalida}"\n')
    poner('listas/nueva.yaml', 'lista: otra\n')
    poner('tarifas/prueba.yaml', 'tarifa: prueba\nconceptos:\n  a: { precio: 0, tramos: [{gb: -1}] }\n  b: {}\n')
    poner('simulacros/reto.yaml', 'simulacro: reto\nreceta: rara\nvariante: ninguna\n')
    for (const args of [['receta', 'comprobar', 'rara'], ['receta', 'comprobar']]) {
      const ref = ejecutar('go9', hogar, args)
      expect(ref[0]).toBe(1)
      expect(ref[1]).toContain('línea: 5')
      expect(ref[1]).not.toContain('«{dato}»')
      expect(ref[1]).toContain('fichero «otro.sh»')
      expect(ref[1]).toContain('variantes/rara.yaml · línea: 2')
      expect(ejecutar('nubeiro-ts', hogar, args)).toEqual(ref)
    }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('la carpeta decide el nombre, el borrador no tapa y una copia rota no vuelve a la de serie', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'prioridad '))
  const dir = join(hogar, '.config/nubeiro/aws')
  function copiar(nombre: string, texto: string) {
    const ruta = join(dir, nombre)
    mkdirSync(ruta, { recursive: true })
    writeFileSync(join(ruta, 'receta.yaml'), texto)
  }
  function comparar(...args: string[]) {
    const referencia = ejecutar('go9', hogar, args)
    expect(ejecutar('nubeiro-ts', hogar, args), args.join(' ')).toEqual(referencia)
    return referencia
  }
  try {
    copiar('borradores/bucket', 'receta: bucket\ntitulo: no debe aparecer\n')
    copiar('borradores/nueva', 'titulo: borrador visible\ngrupo: redes\n')
    expect(comparar('receta', 'leer', 'bucket')[1]).toContain('bucket con ficheros')
    copiar('recetas/bucket', 'receta: otro\ntitulo: copia propia\n')
    expect(comparar('receta', 'leer', 'bucket')[1]).toContain('copia propia')
    comparar('recetas', '--json')
    comparar('buscar', 'borrador', '--json')
    const variantes = join(dir, 'variantes')
    mkdirSync(variantes)
    writeFileSync(join(variantes, 'red-publica-privada.yaml'), 'lab-9-pasos: { describe: cambia sin moverse }\nprueba: { describe: añadida }\n')
    writeFileSync(join(variantes, 'nueva.yaml'), 'otra: { describe: del borrador }\n')
    comparar('recetas', '--json')
    comparar('-vista', 'recetas')
    for (const por of ['módulo', 'servicio', 'inexistente', '[']) {
      writeFileSync(join(hogar, '.config/nubeiro/preferencias.yaml'), `recetas_por: ${por}\n`)
      comparar('-vista', 'recetas')
    }
    for (const datos of ['titulo: [', 'titulo: mala\nerrata: sí', 'titulo: mal\npasos: texto']) {
      copiar('recetas/peering', datos)
      expect(comparar('receta', 'leer', 'peering')[0]).toBe(1)
      comparar('recetas', '--json')
    }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('cambiar de motor descarta solo elecciones incompatibles y valida modelos con el programa declarado', () => {
  function probar(programa: string) {
    const hogar = mkdtempSync(join(tmpdir(), 'motor local '))
    const preferencias = join(hogar, '.config/nubeiro/preferencias.yaml')
    const resultados: ReturnType<typeof ejecutar>[] = []
    function opcion(clave: string, dato?: string, codigo = 0) {
      const anterior = existsSync(preferencias) && readFileSync(preferencias, 'utf8')
      const args = ['opciones', `ia.${clave}`]
      if (dato !== undefined) args.push(dato)
      const resultado = ejecutar(programa, hogar, args)
      expect(resultado[0], args.join(' ')).toBe(codigo)
      if (codigo && anterior) expect(readFileSync(preferencias, 'utf8')).toBe(anterior)
      resultados.push(resultado)
    }
    try {
      opcion('motor')
      opcion('motor', 'inexistente', 2)
      opcion('esfuerzo', 'high', 1)
      opcion('motor', 'claude')
      opcion('modelo', 'otro-alias')
      opcion('esfuerzo', 'high')
      opcion('motor', 'openai')
      opcion('modelo')
      opcion('esfuerzo')
      opcion('esfuerzo', 'invalido', 2)
      opcion('modelo', 'sol', 1)
      writeFileSync(join(hogar, 'nein'), `#!/bin/sh
printf '%s\\n' "$@" > "$HOME/argumentos"
printf '%s\\n' 'otro falso' 'openai modelo-sol' 'openai modelo-sol' 'openai modelo-luna'
`, { mode: 0o700 })
      opcion('modelo', 'modelo', 2)
      opcion('modelo', 'falso', 2)
      opcion('modelo', 'SOL')
      expect(readFileSync(join(hogar, 'argumentos'), 'utf8').trim().split('\n')).toEqual(['-project', join(hogar, '.config/nubeiro/ia/openai'), '-runtime', 'pi', '--', '--list-models'])
      opcion('motor', 'openai')
      opcion('modelo')
      writeFileSync(join(hogar, 'nein'), '#!/bin/sh\nexit 1\n')
      opcion('modelo', 'sol', 1)
      opcion('motor', 'openai-pi')
      writeFileSync(join(hogar, 'pi'), `#!/bin/sh
if [ "$3" = auth ]; then printf '%s' '{"status":"ready"}'; exit 0; fi
printf 'no disponible' >&2
exit 3
`, { mode: 0o700 })
      opcion('modelo', 'sol', 1)
      opcion('esfuerzo', 'off')
      opcion('motor', 'claude')
      opcion('esfuerzo')
      writeFileSync(join(hogar, '.config/nubeiro/ia.yaml'), 'motores:\n  claude: {programa: propio, pregunta: propio}\n')
      opcion('esfuerzo', 'high', 2)
      return resultados
    } finally { rmSync(hogar, { recursive: true, force: true }) }
  }
  const referencia = probar('go9')
  expect(probar('nubeiro-ts')).toEqual(referencia)
})

for (const orden of ['opciones', 'identidad', 'receta comprobar']) {
  test(`${orden} crea las mismas plantillas y carpetas que Go solo tras aceptar las opciones`, () => {
    function estrenar(programa: string) {
      const hogar = mkdtempSync(join(tmpdir(), 'estreno '))
      const xdg = join(hogar, 'config')
      const estado = join(hogar, 'estado/nubeiro')
      const dir = join(xdg, 'nubeiro')
      try {
        if (orden !== 'receta comprobar') expect(ejecutar(programa, hogar, [orden, '--mal'], xdg)[0]).toBe(2)
        expect(existsSync(xdg) || existsSync(estado)).toBe(false)
        expect(ejecutar(programa, hogar, orden.split(' '), xdg)[0]).toBe(0)
        const archivos = ['perfil.yaml', 'preferencias.yaml'].map(n => join(dir, n))
        const permisos = [dir, estado, join(estado, 'ejecuciones'), ...archivos].map(ruta => statSync(ruta).mode & 0o777)
        expect(existsSync(join(hogar, '.local'))).toBe(false)
        return { permisos, datos: archivos.map(ruta => readFileSync(ruta, 'utf8')) }
      } finally { rmSync(hogar, { recursive: true, force: true }) }
    }
    const referencia = estrenar('go9')
    expect(estrenar('nubeiro-ts')).toEqual(referencia)
  })
}

test('estrenar solo las preferencias conserva el perfil sin etiquetas y su salida JSON', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'perfil existente '))
  const dir = join(hogar, '.config/nubeiro')
  try {
    mkdirSync(dir, { recursive: true })
    const archivo = join(dir, 'perfil.yaml'), perfil = 'alumno: casa\n# conservar\n'
    writeFileSync(archivo, perfil)
    const args = ['identidad', '--json']
    const resultado = ejecutar('nubeiro-ts', hogar, args)
    expect(readFileSync(archivo, 'utf8')).toBe(perfil)
    expect(statSync(join(dir, 'preferencias.yaml')).mode & 0o777).toBe(0o600)
    expect(resultado).toEqual(ejecutar('go9', hogar, args))
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('una identidad de TypeScript se puede usar desde Go y no se quita mientras se usa', () => {
  const raiz = mkdtempSync(join(tmpdir(), 'perfiles '))
  const hogares = ['go9', 'nubeiro-ts'].map(programa => join(raiz, programa))
  try {
    for (const hogar of hogares) mkdirSync(hogar)
    for (const args of [
      ['identidad', 'guardar', 'curso', '--alumno', 'curso1', '--nombre-completo', 'Ana Pérez', '--etiqueta', 'Equipo=web'],
      ['identidad', 'curso'], ['identidad', '--json'], ['opciones', 'alumno', 'nuevo'],
      ['identidad', 'quitar', 'curso'], ['identidad', userInfo().username], ['identidad', 'quitar', 'curso'],
    ]) {
      const base = ejecutar('go9', hogares[0], args)
      expect(ejecutar('nubeiro-ts', hogares[1], args), args.join(' ')).toEqual(base)
      expect(ejecutar('go9', hogares[1], ['identidad', '--json'])).toEqual(ejecutar('go9', hogares[0], ['identidad', '--json']))
    }
  } finally { rmSync(raiz, { recursive: true, force: true }) }
})

test('las dos versiones comparten el perfil XDG sin tapar identidades ni perder comentarios', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'perfil XDG '))
  const xdg = join(hogar, 'otra configuración')
  const dir = join(xdg, 'nubeiro')
  const archivo = join(dir, 'perfil.yaml')
  const ejecutarEn = (programa: string, ...args: string[]) => ejecutar(programa, hogar, args, xdg)
  try {
    mkdirSync(dir, { recursive: true })
    writeFileSync(archivo, 'alumno: casa\nregion: us-east-1\netiquetas:\n  Equipo: web  # mantener\n  Otra: valor\ndefecto:\n  disco: { gib: 8, tipo: gp3 }\n')
    expect(ejecutarEn('go9', 'identidad', 'guardar', 'curso', '--alumno', 'ana')[0]).toBe(0)
    const antes = readFileSync(archivo, 'utf8')
    for (const args of [
      ['--identidad', 'curso', 'opciones', 'alumno'], ['opciones', '--identidad=curso', 'identidad', '--json'],
      ['opciones', 'alumno', '-identidad=curso', '-identidad', 'casa'], ['opciones', 'alumno'],
    ]) {
      const referencia = ejecutarEn('go9', ...args)
      expect(referencia[0]).toBe(0)
      expect(ejecutarEn('nubeiro-ts', ...args)).toEqual(referencia)
      expect(readFileSync(archivo, 'utf8')).toBe(antes)
    }
    for (const args of [
      ['opciones', 'defecto.disco', '--quitar'], ['opciones', 'defecto.disco', 'grande'],
      ['opciones', 'alumno', 'curso'], ['opciones', 'region', '--mal'], ['opciones', 'alumno', '--quitar'],
      ['opciones', 'etiquetas.Equipo', '--renombrar', 'Otra'], ['identidad', 'guardar', 'otro', '--alumno', 'no vale'],
    ]) {
      const referencia = ejecutarEn('go9', ...args)
      expect(referencia[0]).toBe(2)
      expect(ejecutarEn('nubeiro-ts', ...args), args.join(' ')).toEqual(referencia)
      expect(readFileSync(archivo, 'utf8')).toBe(antes)
    }
    expect(ejecutarEn('nubeiro-ts', 'opciones', 'etiquetas.Equipo', '--renombrar', 'Grupo')[0]).toBe(0)
    expect(readFileSync(archivo, 'utf8')).toBe(antes.replace('Equipo:', 'Grupo:'))
    expect(statSync(archivo).mode & 0o777).toBe(0o600)
    expect(ejecutarEn('go9', 'opciones', 'etiquetas.Grupo', '--json')).toEqual(ejecutarEn('nubeiro-ts', 'opciones', 'etiquetas.Grupo', '--json'))
    expect(ejecutarEn('nubeiro-ts', 'opciones', 'defecto.disco.gib', '--quitar')[0]).toBe(0)
    expect(ejecutarEn('go9', 'opciones', 'defecto.disco.tipo')).toEqual([0, '[ok]   defecto.disco.tipo   gp3   [perfil]\n', ''])
    expect(existsSync(join(hogar, '.config'))).toBe(false)
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('añadir una clave respeta la sangría y el formato en línea del grupo', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'sangría '))
  const dir = join(hogar, '.config/nubeiro')
  try {
    mkdirSync(dir, { recursive: true })
    const archivo = join(dir, 'perfil.yaml')
    const datos = 'alumno: casa\netiquetas:\n    Otra: uno\nregion: vieja\ndefecto: { tipo: t3.micro } # seguir aquí\n'
    writeFileSync(archivo, datos)
    for (const [clave, valor] of [['etiquetas.Equipo', 'web'], ['defecto.ami', 'prueba']]) {
      expect(ejecutar('nubeiro-ts', hogar, ['opciones', clave, valor])[0]).toBe(0)
      expect(ejecutar('go9', hogar, ['opciones', clave])).toEqual([0, `[ok]   ${clave}   ${valor}   [perfil]\n`, ''])
    }
    expect(readFileSync(archivo, 'utf8')).toBe(datos.replace('region:', '    Equipo: "web"\nregion:').replace('micro }', 'micro, ami: "prueba" }'))
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('no se escribe sobre un perfil incompleto ni se corta un texto de varias líneas', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'perfil incompleto '))
  const dir = join(hogar, '.config/nubeiro')
  try {
    mkdirSync(dir, { recursive: true })
    const archivo = join(dir, 'perfil.yaml')
    for (const datos of ['region: vieja\n', 'alumno: casa\nnombre_completo: |\n  Nombre\nregion: vieja\n']) {
      writeFileSync(archivo, datos)
      const args = ['opciones', 'nombre_completo', 'Ana']
      const referencia = ejecutar('go9', hogar, args)
      expect(referencia[0]).not.toBe(0)
      expect(ejecutar('nubeiro-ts', hogar, args)).toEqual(referencia)
      expect(readFileSync(archivo, 'utf8')).toBe(datos)
    }
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})

test('una opción modifica solo el valor y un rechazo deja el archivo intacto', () => {
  const hogar = mkdtempSync(join(tmpdir(), 'opciones '))
  const dir = join(hogar, '.config/nubeiro')
  try {
    mkdirSync(dir, { recursive: true })
    const archivo = join(dir, 'perfil.yaml')
    const datos = '# perfil de prueba\nalumno: casa\nregion: us-east-1  # aquí\ndefecto: { tipo: t3.micro }\n'
    writeFileSync(archivo, datos)
    expect(ejecutar('nubeiro-ts', hogar, ['opciones', 'region', 'eu-west-1'])[0]).toBe(0)
    expect(ejecutar('nubeiro-ts', hogar, ['opciones', 'alumno', 'mal sufijo'])[0]).toBe(2)
    expect(readFileSync(archivo, 'utf8')).toBe(datos.replace('us-east-1', 'eu-west-1'))
  } finally { rmSync(hogar, { recursive: true, force: true }) }
})
