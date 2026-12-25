import { expect, test } from 'bun:test'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

// Lo que tiene que cumplir el catálogo de serie, venga de donde venga el cambio.

// GUARD -> Antes de cargar nada: el catálogo lee también lo propio, y no puede ser lo de
// quien lanza las pruebas.
for (const x of ['XDG_CONFIG_HOME', 'XDG_STATE_HOME', 'XDG_DATA_HOME']) process.env[x] = mkdtempSync(join(tmpdir(), 'catalogo-'))
const { piezas, recursos, todas, buscarPieza, buscarRecurso, instalacionNube, ordenVersion } = await import('../src/catalogo')
const { compilar } = await import('../src/jmespath')
const { validar } = await import('../src/validar')
const { hogar } = await import('../src/opciones')
const { leerFallo, partir } = await import('../src/orden')
const { Formulario } = await import('../src/valores')
const { planear } = await import('../src/plan')

const casos = [...todas.map(r => [r.receta, r] as const), ...piezas.map(p => [p.pieza, p] as const)]

test('todo pasa «receta comprobar» sin errores ni avisos, con los patrones de la plantilla', () => {
  const patrones = Object.keys(hogar().perfil.patrones ?? {})
  expect(patrones).toContain('vpc')
  for (const [nombre, r] of casos) expect(validar(r, patrones), nombre).toEqual([])
})

// Textos de error copiados de AWS CLI 2.37.9.
test('los errores de aws se leen', () => {
  for (const [error, codigo, caducada] of [
    ['\naws: [ERROR]: An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: The security token included in the request is invalid.\n', 'InvalidClientTokenId', false],
    ['\naws: [ERROR]: An error occurred (NoCredentials): Unable to locate credentials. You can configure credentials by running "aws login".\n', 'NoCredentials', false],
    ['\naws: [ERROR]: Waiter VpcAvailable failed: An error occurred (RequestExpired): Request has expired.\n', 'RequestExpired', true],
    ['\naws: [ERROR]: The config profile (no-existe) could not be found\n', 'PerfilNoExiste', false],
    ['\nError when retrieving token from sso: Token has expired and refresh failed\n', 'SesionSSOCaducada', true],
  ] as const) {
    const f = leerFallo({ codigo: 254, error })
    expect(f).toMatchObject({ codigo, caducada })
    expect(f.claro).not.toBe(f.mensaje)
  }
})

// Una errata en un JMESPath dejaría el explorador vacío sin decir por qué.
test('las expresiones de los tipos de recurso compilan', () => {
  expect(recursos.length).toBeGreaterThan(32)
  for (const { recurso, lista, ver, entrar } of recursos) {
    const expresiones = [
      lista?.elementos, lista?.id, lista?.nombre, ...Object.values(lista?.columnas ?? {}), ver?.elemento, ...(ver?.campos ?? []).map(c => c.valor), ...(ver?.listas ?? []).flatMap(l => [l.elementos, l.texto]),
      entrar?.direccion, entrar?.privada, entrar?.clave, entrar?.estado,
    ].filter(x => !!x) as string[]
    for (const x of expresiones) expect(() => compilar(x), `${recurso}: ${x}`).not.toThrow()
    expect(lista?.orden && lista.elementos && lista.id, `${recurso}: cómo listarlo`).toBeTruthy()
    if (entrar) expect(entrar.usuario && entrar.direccion && entrar.ficheros?.length, `${recurso}: cómo entrar`).toBeTruthy()
  }
})

// En el lab, dos vpc con una máquina del mismo nombre: la segunda receta encontró la
// máquina de la otra vpc y la dio por suya.
test('lo que se crea en una subred se busca dentro de ella', () => {
  for (const p of piezas) if (p.valores?.subred_id) for (const { id, existe = '', orden = '' } of p.pasos) {
    if (existe.includes('tag:Name') && /--subnet-ids? \{subred_id\}/.test(orden)) expect(existe, `${p.pieza} · ${id}`).toContain('{subred_id}')
  }
})

// En el guion, los valores y lo guardado son variables de bash del mismo espacio: una pieza
// que guardaba «versionado», como el sí/no de la receta, lo dejaba vacío antes de mirarlo.
test('lo que guarda una pieza no se llama como un valor de la receta', () => {
  for (const r of todas) for (const { id, usa, guarda } of r.pasos) {
    if (!usa || Object.keys(guarda ?? {}).length) continue
    for (const p of buscarPieza(usa)!.pasos) for (const k of [...Object.keys(p.guarda ?? {}), ...Object.keys(p.guarda_si_existe ?? {})]) {
      expect(Object.hasOwn(r.valores ?? {}, k), `${r.receta} · ${id}: ${usa} guarda «${k}»`).toBe(false)
    }
  }
})

test('cada paso dice por qué se hace', () => {
  for (const r of todas) for (const p of r.pasos) expect(p.explica || p.usa && buscarPieza(p.usa)?.pasos.some(s => s.explica), `${r.receta} · ${p.id}`).toBeTruthy()
  for (const z of piezas) for (const p of z.pasos) expect(p.explica, `${z.pieza} · ${p.id}`).toBeTruthy()
})

// En la cuenta del instituto (eu-south-2) la subred se buscaba en us-east-1a.
test('la zona por defecto sigue la región del contexto, no la del perfil', () => {
  for (const [nombre, r] of casos) for (const [k, v] of Object.entries(r.valores ?? {})) if (v.de === 'zonas') expect(String(v.defecto ?? ''), `${nombre} · ${k}`).not.toContain('perfil.region')
})

// Lo que una pieza crea se reconoce después por su id: así el explorador lo marca como
// «mío» y, dentro de un encargo, la acción siguiente lo trae puesto.
test('la pieza que crea un recurso guarda el id con el que se lista', () => {
  // Los tipos cuya lista es de textos sueltos (id «@»): qué texto es.
  const listaDa: Record<string, string> = { 'cluster-ecs': 'clusterArn', 'definicion-tarea': 'taskDefinitionArn', tarea: 'taskArn', 'tabla-dynamodb': 'TableName' }
  // Su orden de crear no devuelve nada de lo que sacar el nombre: no salen como «mío».
  const pendientes = ['bucket-crear', 'alarma-cpu', 'presupuesto-crear', 'auto-scaling-crear'], ultimo = (x: string) => x.match(/\w+/g)?.at(-1) ?? ''
  for (const z of piezas) for (const p of z.pasos) {
    const tipo = p.consola && p.orden && [p.deshace].flat()[0] && [p.deshace].flat()[0] !== 'no' ? buscarRecurso(p.consola) : undefined
    if (!tipo) continue
    const id = tipo.lista!.id === '@' ? listaDa[p.consola!] : ultimo(tipo.lista!.id!), guarda = [...Object.values(p.guarda ?? {}), ...typeof p.espera === 'object' ? Object.values(p.espera.guarda ?? {}) : []]
    // Un literal con un valor entre llaves es el nombre que se dio.
    expect(guarda.some(e => /^'\{.*\}'$/.test(e) || ultimo(e) === id), `${z.pieza} · ${p.id}: ${p.consola} se identifica por ${id} y guarda ${guarda}`).toBe(!pendientes.includes(z.pieza))
  }
})

// El esquema sale de los pasos: uno que no dice qué es dejaría un hueco sin avisar.
test('cada pieza y cada orden suelta dice qué pone en el esquema', () => {
  for (const z of piezas) expect(z.pasos.some(p => p.consola || p.dibuja), z.pieza).toBe(true)
  for (const r of todas) for (const p of r.pasos) if (p.orden) expect(p.consola || p.dibuja, `${r.receta} · ${p.id}`).toBeTruthy()
  for (const { recurso, dibujo } of recursos) for (const t of dibujo?.dentro_de ?? []) expect(buscarRecurso(t), `${recurso} dentro de ${t}`).toBeTruthy()
})

// Lo que un tipo pide en un montaje tiene que poder conectarse con él.
test('lo que le conviene a cada tipo de recurso existe y actúa sobre él', () => {
  let cuantas = 0
  for (const { recurso, conviene } of recursos) for (const { pieza, si_dentro, dice } of conviene ?? []) {
    cuantas++
    expect(dice, recurso).toBeTruthy()
    for (const p of pieza ?? []) expect(Object.values(buscarPieza(p)?.valores ?? {}).some(v => v.de === recurso), `${recurso} · ${p}`).toBe(true)
    for (const t of si_dentro ?? []) expect(buscarRecurso(t)?.dibujo?.dentro_de, `${recurso} · ${t}`).toContain(recurso)
  }
  expect(cuantas).toBeGreaterThan(15)
})

// En el lab, el balanceador se daba por borrado al segundo y sus tarjetas de red, con ip
// pública, no dejaban quitar el internet gateway.
test('borrar un balanceador espera a que se vayan sus tarjetas de red', () => {
  const [borra, , espera] = [buscarPieza('balanceador-crear')!.pasos[0].deshace].flat() as [string, string, { orden: string; hasta: string }]
  expect(borra).toContain('delete-load-balancer')
  expect(espera.orden).toContain('ELB app/{alb_nombre}/')
  expect(espera.hasta).toBe('0')
})

test('nubeiro sabe instalar el programa de la nube en cada plataforma que publica', () => {
  expect(ordenVersion.orden && ordenVersion.patron).toBeTruthy()
  for (const plataforma of ['linux-amd64', 'darwin-arm64']) {
    const { descarga, ordenes = [] } = instalacionNube[plataforma]!
    expect(descarga).toStartWith('https://awscli.amazonaws.com/')
    expect(ordenes.length).toBeGreaterThan(0)
    for (const o of ordenes) expect(partir(o).length, o).toBeGreaterThan(0)
  }
})

// -----------------------------------------------------------------------------
// LO QUE PIDEN LOS ENUNCIADOS
// -----------------------------------------------------------------------------

async function plan(receta: string, variante: string, cambios: Record<string, string> = {}) {
  const f = new Formulario(todas.find(r => r.receta === receta)!, hogar().perfil)
  f.elegirVariante(variante)
  for (const [k, v] of Object.entries(cambios)) f.cambiar(k, v)
  const pasos = (await planear(f, { perfil: 'x', region: 'us-east-1', esEmulador: false, cuenta: '' })).filter(p => p.hace)
  // El número del paso que lanza una orden con todos esos trozos.
  return (...trozos: string[]) => pasos.find(p => p.ordenes.some(o => trozos.every(t => o.includes(t))))?.numero
}

// El enunciado de A1 (MP5161 UD2): «En ec2-web ampliar disco_aux de 8 a 12 GiB y cambiar a
// un tipo con más vCPU y RAM». La variante lo hacía en ec2-base y antes de la AMI.
test('la variante a1 amplía y cambia el tipo en la copia', async () => {
  const paso = await plan('servidor-web', 'a1')
  const copia = paso('run-instances', "--image-id '<imagen_id>'")!, tipo = paso('modify-instance-attribute', "--instance-id '<copia_id>'", '--instance-type Value=t2.medium')!
  expect(paso('modify-volume', "--volume-id '<copia_disco2_id>'", '--size 12')!).toBeGreaterThan(copia)
  expect(tipo).toBeGreaterThan(copia)
  for (const enLaBase of [['modify-volume', "'<disco2_id>'"], ['--instance-type Value=', "'<base_id>'"], ['stop-instances', "'<base_id>'"]]) expect(paso(...enLaBase)).toBeUndefined()
  // Ampliar el volumen no agranda lo de dentro: se hace por ssm, y al final se enseña.
  const crecer = paso('ssm send-command', "--instance-ids '<copia_id>'", 'disco-crecer.json')!
  expect(crecer).toBeGreaterThan(tipo)
  expect(paso('ssm send-command', "--instance-ids '<copia_id>'", 'maquina-por-dentro.json')!).toBeGreaterThan(crecer)
  expect((await plan('servidor-web', 'a1', { perfil_lab: 'no' }))('ssm send-command')).toBeUndefined()
})

test('sin pedirlo, ampliar y cambiar el tipo caen en la máquina, antes de la ami', async () => {
  const paso = await plan('servidor-web', 'a1', { cambios_en_copia: 'no' }), ami = paso('create-image')!
  expect(paso('modify-volume', "--volume-id '<disco2_id>'", '--size 12')!).toBeLessThan(ami)
  expect(paso("--instance-id '<base_id>'", '--instance-type Value=t2.medium')!).toBeLessThan(ami)
  expect(paso('modify-volume', 'copia_disco2_id')).toBeUndefined()
})
