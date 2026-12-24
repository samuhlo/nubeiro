import { expect, test } from 'bun:test'
import { codigos, correr, iguales, receta, type Escenario, type Pasada } from './casa'

// La ia en las dos versiones, con programas de mentira que apuntan sus argumentos y lo
// que les entra: motores, sesión, modelos, esfuerzo, preguntas, arreglo y enunciado.
// No se pregunta a ninguna ia de verdad.

const paso = (...args: string[]): Pasada => ({ args })
const apunta = 'echo "${0##*/} $*" >> "$HOME/ordenes.log"; '
const pide = `echo "--- pide" >> "$HOME/ordenes.log"; while IFS= read -r l || [ -n "$l" ]; do echo "$l"; done >> "$HOME/ordenes.log"; `
// Contesta lo de respuestaN la vez N; con «salida», acaba mal.
const contesta = `${pide}n=0; while [ -e "$HOME/v$n" ]; do n=$((n+1)); done; : > "$HOME/v$n"; if [ -e "$HOME/respuesta$n" ]; then while IFS= read -r l || [ -n "$l" ]; do echo "$l"; done < "$HOME/respuesta$n"; fi; [ -z "$MAL" ] || { echo "[WARN] nada" >&2; echo " se rompió" >&2; echo dos >&2; exit $MAL; }; exit 0`
const guion = (casos: string) => `#!/bin/sh\n${apunta}case "$*" in\n${casos}\nesac\nexit 9\n`
const listado = 'provider model ctx\\nopenai gpt-5.5 272K\\nopenai gpt-5.5-pro 1M\\nopenai gpt-5.3-codex 4K\\nopenai gpt-5.5 otra\\nclaude-bridge fable 1M\\n'
const ia: Escenario['programas'] = {
  nein: guion(`*"auth status"*) if [ -e "$HOME/sin" ] && [ ! -e "$HOME/entro" ]; then echo '{"loggedIn":false}'; exit 1; fi; echo '{"loggedIn":true,"subscriptionType":"pro"}'; exit 0;;
*"auth login"*) : > "$HOME/entro"; echo "entrando"; exit 3;;
*--list-models*) if [ -e "$HOME/sinpi" ]; then echo "claude-bridge x"; exit 0; fi; [ -z "$ROTO" ] || { echo " mal " >&2; exit 4; }; printf '${listado}'; exit 0;;
*" -p "*) ${contesta};;`),
  claude: guion(`"auth status"*) [ -e "$HOME/dentro" ] && { echo '{"loggedIn":true}'; exit 0; }; echo nada; exit 1;;
"auth login") [ -n "$NOENTRA" ] || : > "$HOME/dentro"; exit 0;;
"auth logout") [ -z "$MAL" ] || { echo " no se puede " >&2; exit 2; }; exit 0;;
"-p"*) ${contesta};;`),
  pi: guion(`*"auth check"*) echo '{"status":"ready"}'; exit 0;;\n*--list-models*) exit 5;;\n*" -p "*) ${contesta};;`),
  agente: `#!/bin/sh\n${apunta}${contesta}\n`,
}
// Go mira el contexto otra vez al pedir la corrección.
type Hecha = Awaited<ReturnType<typeof correr>>
const sinCuenta = (r: Hecha) => ({ ...r, consultas: [], ordenes: r.ordenes.filter(l => !l.startsWith('aws sts')) })
const con = (elegido: string, mas = '') => ({ '.config/nubeiro/preferencias.yaml': `ver_ordenes: a petición\n${mas}ia: { ${elegido} }\n` })
const propio = (texto: string) => ({ '.config/nubeiro/ia.yaml': `motores:\n${texto}` })

test('qué motores hay, cómo están y elegir uno', async () => {
  for (const archivos of [{}, { sin: '', sinpi: '' }, con('motor: claude'), con('motor: claude, modelo: haiku'), con('motor: openai, esfuerzo: high'), con('motor: claude, modelo: x', 'agente: "agente a"\n'), con('motor: nadie'),
    propio('  mio: { programa: agente, pregunta: "agente x" }\n  claude: { titulo: otro, programa: nadie, pregunta: x, por: b }\n'), propio('  10: { programa: agente, pregunta: "agente x", sesion: { orden: "agente y", contiene: "z" } }\n'), propio('  malo: { programa: x }\n'), propio('  malo: { programa: x, pregunta: "x \'" }\n')] as Record<string, string>[]) {
    for (const args of [['ia'], ['ia', '--json']]) await iguales(args, { archivos, programas: ia })
  }
  await iguales(['ia'], { programas: { ...ia, nein: '', pi: '' } })
  for (const args of [['volar'], ['motor'], ['motor', 'a', 'b'], ['motor', 'nadie'], ['motor', 'openai', '--json'], ['motor', ''], ['modelo'], ['esfuerzo'], ['modelo', 'x'], ['salir'], ['entrar'], ['entrar', 'nadie'], ['modelo', 'a', 'b']]) await iguales(['ia', ...args], { programas: ia })
}, 240_000)

test('modelos y esfuerzos del motor elegido', async () => {
  for (const motor of ['claude', 'openai', 'openai-pi', 'claude-code']) {
    for (const args of [['modelo'], ['modelo', '--json'], ['modelo', 'haiku'], ['modelo', 'codex'], ['modelo', 'gpt-5.5'], ['modelo', 'PRO', '--json'], ['modelo', 'gpt'], ['modelo', 'nada'], ['esfuerzo'], ['esfuerzo', '--json'], ['esfuerzo', 'high'], ['esfuerzo', 'nada']]) {
      await iguales(['ia', ...args], { archivos: con(`motor: ${motor}, modelo: gpt-5.5, esfuerzo: low`), programas: ia })
    }
  }
  await iguales(['ia', 'modelo'], { archivos: con('motor: openai'), programas: ia, entorno: { ROTO: '1' } })
  const mudo = propio('  mio: { programa: agente, pregunta: "agente x" }\n')
  for (const args of [['modelo'], ['modelo', 'x'], ['esfuerzo'], ['esfuerzo', 'x']]) await iguales(['ia', ...args], { archivos: { ...con('motor: mio'), ...mudo }, programas: ia })
}, 240_000)

test('entrar suelta la terminal al programa y mira cómo quedó; salir la cierra', async () => {
  for (const [args, escenario] of [
    [['entrar', 'claude'], {}], [['entrar', 'claude'], { archivos: { sin: '', ...con('motor: openai') } }], [['entrar', 'openai'], { archivos: { sinpi: '' } }], [['entrar', 'claude-code'], {}], [['entrar', 'claude-code'], { entorno: { NOENTRA: '1' } }],
    [['entrar', 'openai-pi'], {}], [['entrar', 'claude'], { programas: { ...ia, nein: '' } }], [['entrar', 'mio'], { archivos: { ...propio('  mio: { programa: agente, pregunta: "agente x" }\n'), ...con('', 'agente: "agente x"\n') } }],
    [['salir', 'claude-code'], {}], [['salir', 'claude-code'], { entorno: { MAL: '2' } }], [['salir', 'claude'], {}], [['salir'], { archivos: con('motor: openai-pi') }], [['salir', 'claude-code'], { programas: { ...ia, claude: '' } }],
  ] as [string[], Escenario][]) await iguales(['ia', ...args], { programas: ia, ...escenario })
}, 240_000)

test('preguntar lleva la misma petición, sin herramientas, y dice por qué falla', async () => {
  const respuesta = { respuesta0: '\nusa «nubeiro receta red»\n\n' }
  const catalogo = { ...receta('mia', 'describe: "una\\n receta  mía"\nvariantes: { a: {}, b: {} }\npasos: []\n') }
  for (const elegido of ['motor: claude', 'motor: openai, modelo: gpt-5.5', 'motor: claude-code, esfuerzo: max', 'motor: openai-pi']) {
    const r = await iguales(['pregunta', 'cómo', 'monto', '--json', 'una vpc'], { archivos: { ...respuesta, ...catalogo, ...con(elegido) }, programas: ia })
    expect(codigos(r)).toEqual([0])
    expect(r.ordenes[0]).toMatch(/--no-tools|--tools /)
    expect(r.ordenes.length).toBeGreaterThan(100)
  }
  for (const [args, escenario] of [
    [['--modelo', 'haiku', 'hola', '--esfuerzo=low'], { archivos: { ...respuesta, ...con('motor: claude, modelo: opus') } }], [['hola', '--esfuerzo', 'nada'], { archivos: con('motor: claude') }], [['hola', '--modelo'], {}], [['hola', '--', '--modelo'], { archivos: { ...respuesta, ...con('motor: claude') } }],
    [['hola'], {}], [['hola'], { programas: {} }], [[], {}], [['hola'], { archivos: con('motor: claude') }], [['hola'], { archivos: { ...respuesta, ...con('motor: claude') }, entorno: { MAL: '7' } }], [['hola'], { archivos: { sin: '', ...con('motor: claude') } }],
    [['hola'], { archivos: { ...respuesta, ...con('motor: claude', 'agente: "agente a \'b c\'"\n') } }], [['hola', '--modelo', 'x'], { archivos: con('', 'agente: agente\n') }], [['hola'], { archivos: con('', 'agente: agente\n') }], [['hola'], { archivos: con('', 'agente: "nadie x"\n') }],
    [['hola'], { archivos: con('', 'agente: "x \'"\n') }], [['hola'], { archivos: con('motor: nadie') }], [['hola'], { archivos: con('motor: openai-pi'), programas: { ...ia, pi: '' } }],
  ] as [string[], Escenario][]) await iguales(['pregunta', ...args], { programas: ia, ...escenario })
}, 240_000)

test('el arreglo de una ejecución propone y nubeiro mira que valga', async () => {
  const red = receta('red', 'valores: { tipo: { titulo: tipo, tipo: eleccion, de: [a, "b c"], defecto: a }, oculto: { titulo: o, cuando: con }, con: { titulo: con, tipo: si_no, defecto: no } }\npasos:\n  - { id: a, titulo: crea, explica: "por\\n qué", orden: "aws x crea {tipo}", deshace: "no" }\n')
  const falla = { ...ia, aws: `#!/bin/sh\ncase "$1" in x) echo "An error occurred (Nada) when calling the X operation: no cabe" >&2; exit 254;; esac\nexec ${import.meta.dir}/../aws-falso/aws "$@"\n` }
  for (const respuesta0 of ['CAUSA: no cabe\nARREGLO: otro tipo\nVALOR: tipo=b c\n', 'causa:x\narreglo: y\nvalor: tipo = nada', 'CAUSA: x\nVALOR: Ninguno', 'CAUSA: x\nVALOR: nadie=1', 'no sé\nqué decir', 'CAUSA: a\nCAUSA: b\nVALOR: =x']) {
    await iguales(['receta', 'red', '--si'], { archivos: { ...red, ...con('motor: claude'), respuesta0 }, programas: falla, luego: [paso('arreglo', '1')] })
  }
  for (const args of [[], ['x'], ['7'], ['1', '2']]) await iguales(['arreglo', ...args], { archivos: con('motor: claude'), programas: ia })
  await iguales(['receta', 'vpc-crear', '--si'], { archivos: con('motor: claude'), programas: ia, luego: [paso('arreglo', '1')] })
}, 240_000)

test('de un enunciado sale la receta, el reparto y una hoja que vale', async () => {
  const red = receta('red', `valores:
  vpc_nombre: { titulo: vpc, defecto: "{patron:vpc}" }
  vpc_cidr: { titulo: cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  nat: { titulo: nat gateway, tipo: si_no, defecto: no }
  nat_nombre: { titulo: nat · nombre, cuando: nat, defecto: "ng-{perfil.alumno}" }
  zonas: { titulo: zonas, tipo: lista, defecto: [a] }
variantes: { lab: { vpc_nombre: lab } }
pasos: [{ id: a, titulo: a, orden: "aws x {vpc_nombre} {vpc_cidr}", deshace: "no" }]
`), texto = 'ENCARGO\n01 una red con ñ\n02 un nat\n'
  const elige = (receta: string, variante = 'ninguna') => `RECETA: ${receta}\nVARIANTE: ${variante}\nREQUISITOS:\n- 01 red ñandú => receta\n-02 nat=>pieza nat\n- 03 suelto\nfin\n`
  const buena = 'Aquí va:\n```yaml\nvpc_nombre: "red: examen"\nvpc_cidr: 10.9.0.0/16\nnat: sí\nzonas: [a, "b c"]\n```\nREQUISITOS:\n- 01 red => receta\n', mala = '```yaml\nvpc_cidr: 10.9.0.5\nnada: x\nnat: sí\n```\n'
  const casos: [string[], Record<string, string>][] = [
    [['e.txt'], { respuesta0: elige('red'), respuesta1: buena }], [['e.txt', '-o', 'claves/h.yaml'], { 'claves/x': '', respuesta0: elige('red', 'lab'), respuesta1: '```\nnat: no\n```' }], [['e.txt'], { respuesta0: elige('red'), respuesta1: mala, respuesta2: buena }],
    [['e.txt'], { respuesta0: elige('red', 'otra'), respuesta1: mala, respuesta2: mala }], [['e.txt'], { respuesta0: elige('red'), respuesta1: 'a: [\n', respuesta2: '- a\n' }], [['e.txt'], { respuesta0: elige('nadie') }], [['e.txt'], { respuesta0: elige('vpc-crear') }], [['e.txt'], { respuesta0: 'no sé' }],
    [['e.txt', '--receta', 'red', '--variante', 'lab'], { respuesta0: 'vpc_nombre: suelta\nREQUISITOS:\n- a => b\n' }], [['e.txt', '--receta', 'red', '--variante', 'nadie', '--esfuerzo', 'low'], { respuesta0: 'nat: sí' }], [['-'], { respuesta0: elige('red'), respuesta1: buena }], [['e.PDF'], { respuesta0: elige('red'), respuesta1: buena }],
  ]
  for (const [args, respuestas] of casos) {
    const r = await iguales(['enunciado', ...args], {
      archivos: { ...red, ...con('motor: claude'), 'e.txt': texto, 'e.PDF': 'x', ...respuestas }, entrada: texto, programas: { ...ia, pdftotext: `#!/bin/sh\n${apunta}echo "del pdf"\n` },
      luego: args[0] === 'e.txt' && !args[1] ? [paso('receta', 'red', '--hoja', 'e.hoja.yaml', '--en-seco')] : [],
    }, sinCuenta)
    expect(r.ordenes.join('\n')).not.toMatch(/^aws x/m)
  }
  for (const [args, mas] of [[[]], [['a', 'b']], [['no.txt']], [['-']], [['claves']], [['e.PDF'], { pdftotext: '#!/bin/sh\nexit 1\n' }], [['e.PDF']], [['e.txt', '-o', 'nadie/x']], [['e.txt', '--modelo', 'x', '--nada']]] as [string[], Record<string, string>?][]) {
    await iguales(['enunciado', ...args], { archivos: { ...red, ...con('motor: claude'), 'e.txt': texto, 'e.PDF': 'x', 'claves/x': '', respuesta0: elige('red'), respuesta1: buena }, programas: { ...ia, ...mas } })
  }
}, 240_000)

test('a la ia no le llega nada de las credenciales', async () => {
  const r = await correr('nubeiro-ts', ['pregunta', 'hola'], { archivos: { ...con('motor: claude'), respuesta0: 'x', '.aws/credentials': '[academy]\naws_secret_access_key=SECRETISIMO\n' }, programas: ia, entorno: { AWS_SECRET_ACCESS_KEY: 'OTROSECRETO' } })
  expect(r.ordenes.length).toBeGreaterThan(100)
  expect(r.ordenes.join('\n')).not.toMatch(/SECRETISIMO|OTROSECRETO/)
})
