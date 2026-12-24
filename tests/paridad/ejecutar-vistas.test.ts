import { expect, test } from 'bun:test'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { abrir, conducir, type Escena } from './conducir'

// Las vistas 005 y 006: una ejecución desde los valores hasta lo creado, con sus
// fallos, sus pausas y sus pasos a mano. Al acabar se compara también lo que
// queda en disco y las órdenes que han salido.

const doble = JSON.stringify(join(import.meta.dir, '../aws-falso/aws'))
const aws = (casos: string) => `#!/bin/sh\ncase "$1 $2" in\n${casos}\nesac\nexec ${doble} "$@"\n`
const apunta = 'echo "aws $*" >> "$AWS_FALSO_DIR/ordenes.log"; '
const error = (codigo: string) => `${apunta}echo "An error occurred (${codigo}) when calling the X operation: no se puede" >&2; exit 254`

const receta = (texto: string) => ({ 'aws/recetas/una/receta.yaml': `receta: una\ntitulo: la mía\norigen: MP1 · x\n${texto}` })
const crear = '/ l a Space m í a Enter Enter x x'       // buscarla, sus valores, el plan y crear

type Casa = ReturnType<typeof abrir>
// TypeScript pregunta otra vez la cuenta al reintentar y al deshacer: se mira aparte.
const sinConsultas = (c: Casa) => c.ordenes().split('\n').filter(l => !/^aws (configure|sts)/.test(l))
function mismoResultado(go: Casa, ts: Casa) {
  expect(ts.ejecuciones()).toEqual(go.ejecuciones())
  expect(sinConsultas(ts)).toEqual(sinConsultas(go))
}
const recorrer = (escena: Partial<Escena> & { teclas: string }, alAcabar = mismoResultado) =>
  conducir({ vista: 'recetas', conAws: true, tamaño: [120, 60], ...escena }, alAcabar)

for (const tamaño of [[120, 60], [80, 24], [56, 40]] as [number, number][]) {
  test(`de los valores a lo hecho, en ${tamaño.join('x')}`, async () => {
    const abre = '#!/bin/sh\necho "abre $*" >> "$AWS_FALSO_DIR/ordenes.log"\n'
    const vistas = await recorrer({
      tamaño, entorno: 'PAGER=visor', programas: { 'xdg-open': abre, open: abre, visor: '#!/bin/sh\necho "visor ${1##*/}"; read -r x; [ "$x" ] && echo "$x"\n' },
      archivos: receta(`valores: { redes: { titulo: redes, tipo: lista, defecto: [a, b] } }
pasos:
  - { id: vpc, titulo: vpc, consola: vpc, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "no" }
  - { id: no, titulo: no toca, cuando: con, orden: "aws x" }
  - { id: subredes, titulo: las subredes de la vpc, consola: subred, region: us-west-2, repite: redes, orden: "aws ec2 create-subnet --v {vpc_id} --c {elemento}", guarda: { s: Subnet.SubnetId }, deshace: "no" }
  - { id: calla, titulo: sin nada que enseñar, orden: "aws ec2 create-tags", deshace: "no" }
  - { id: imagen, titulo: imagen, existe: "aws ec2 describe-images", guarda_si_existe: { i: "Images[0].ImageId" }, orden: "aws x" }
`.replace('redes: {', 'con: { tipo: si_no, defecto: no }, redes: {')),
      teclas: `${crear} v j v V V Enter j Enter c x m ? o =visor a Enter k G Enter Left`,
    }, (go, ts) => {
      mismoResultado(go, ts)
      expect(ts.ordenes()).toContain('abre https://us-west-2.console.aws.amazon.com/')
      expect(ts.copiado()).toContain('vpc: vpc-0001\nlas subredes de la vpc: subnet-0002 · subnet-0003')
      expect(ts.copiado()).toBe(go.copiado())
    })
    expect(vistas.join('\n')).toContain('006  HECHO')
    expect(vistas.join('\n')).toContain('visor ordenes.sh')
  }, 240_000)
}

test('un fallo propone su arreglo; se corrige, se reintenta, se salta y se sigue', async () => {
  const archivos = {
    ...receta(`valores: { tipo: { titulo: tipo de máquina, defecto: t3.large }, otro: { titulo: otro, defecto: x } }
pasos:
  - { id: vpc, titulo: vpc, explica: "Tu RED privada, larga de contar en una sola línea de las que caben en la pantalla", orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "no" }
  - { id: maq, titulo: máquina, orden: "aws x crea --t {tipo}", guarda: { m: Id }, deshace: "no", si_falla: { NoDeja: { cambia: tipo, dice: prueba otro } } }
  - { id: saltado, titulo: no toca, cuando: con, orden: "aws x nada" }
  - { id: roto, titulo: roto, orden: "aws x rota", deshace: "no" }
  - { id: fin, titulo: fin, repite: lista, orden: "aws x fin {elemento}", guarda: { f: Id }, deshace: "no" }
`.replace("otro: {", "con: { tipo: si_no, defecto: no }, lista: { tipo: lista, defecto: [a, b] }, otro: {")),
  }
  const programas = { aws: aws(`"x crea") if [ "$4" = t3.large ]; then ${error('NoDeja')}; fi; ${apunta}echo '{"Id":"i-1"}'; exit 0;;
"x rota") ${error('AccessDenied')};;\n"x fin") ${apunta}echo "{\\"Id\\":\\"f-$3\\"}"; exit 0;;`) }
  const cambia = 'BSpace '.repeat(8)
  await recorrer({ archivos, programas, teclas: `${crear} v ? V v r j k ~t Escape ~Enter ${cambia} Enter r j j Enter r s V Left` })
  await recorrer({ archivos, programas, teclas: `${crear} s v`, tamaño: [70, 40] })
  const salir = await recorrer({ archivos, programas, teclas: `${crear} G k Enter` })
  expect(salir.at(-1)).not.toContain('EJECUTANDO')
}, 240_000)

test('un paso a mano para, dice qué hacer y sigue', async () => {
  const archivos = receta(`valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc", guarda: { vpc_id: Vpc.VpcId }, deshace: "no" }
  - { id: monta, titulo: montar el disco, manual: "entra en {vpc_id} y monta el disco en /mnt/disco_aux, que es donde lo busca la aplicación al arrancar", sugiere: "sudo mount {vpc_id}" }
  - { id: otro, titulo: mirar, manual: "míralo" }
  - { id: fin, titulo: fin, existe: "aws ec2 describe-images", guarda_si_existe: { i: "Images[0].ImageId" }, orden: "aws x" }
`)
  await recorrer({ archivos, teclas: `${crear} j s v ? x x Left` })
  await recorrer({ archivos, teclas: `${crear} Escape` })
}, 240_000)

// Se queda en marcha hasta que aparece el archivo «suelta».
const lenta = `while [ ! -e "$AWS_FALSO_DIR/suelta" ]; do /bin/sleep 0.05; done; `
const dosPasos = receta(`valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: uno, titulo: el primero, explica: Porque SÍ, orden: "aws x lenta", guarda: { u: Id }, deshace: "no" }
  - { id: dos, titulo: el segundo, orden: "aws x dos", guarda: { d: Id }, deshace: "no" }
`)
const programasLentos = { aws: aws(`"x lenta") ${apunta}${lenta}echo '{"Id":"u-1"}'; exit 0;;\n"x dos") ${apunta}echo '{"Id":"d-1"}'; exit 0;;`) }

test('en marcha solo valen ver, el porqué y la pausa, que no corta la orden', async () => {
  const vistas = await recorrer({ archivos: dosPasos, programas: programasLentos, corriendo: true, teclas: `${crear} v ? V ? v q Escape d x s C-c v v @suelta x Left` })
  const todo = vistas.join('\n')
  expect(todo).toContain('0 de 2 · si algo falla no se borra nada')
  expect(todo).toContain('se para al acabar lo que está haciendo; no se corta ninguna orden')
  expect(todo).toContain('pausada · ejecución 0001 guardada')
}, 240_000)

test('una espera larga dice qué espera, y con la pausa se retoma sin repetir la orden', async () => {
  const archivos = receta(`valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: uno, titulo: punto, orden: "aws x crea", guarda: { u: Id }, deshace: "no", espera: { orden: "aws x estado", extrae: E, hasta: LISTO, falla_si: MAL, dice: D, cada: 200ms, maximo: 1m } }
`)
  const programas = (final: string) => ({ aws: aws(`"x crea") ${apunta}echo '{"Id":"u-1"}'; exit 0;;\n"x estado") if [ -e "$AWS_FALSO_DIR/suelta" ]; then printf '%s\\n' '${final}'; else echo '{"E":"CREANDO"}'; fi; exit 0;;`) })
  // Cuántas veces ha preguntado depende del reloj: aquí no se comparan los archivos.
  const soloPantalla = (go: Casa, ts: Casa) => { for (const c of [go, ts]) expect(c.ordenes().match(/x crea/g)).toHaveLength(1) }
  await recorrer({ archivos, programas: programas('{"E":"LISTO"}'), corriendo: true, teclas: `${crear} C-c =pausada @suelta x Left` }, soloPantalla)
  const mal = await recorrer({ archivos, programas: programas('{"E":"MAL","D":"se rompió\\nal final"}'), corriendo: true, teclas: `${crear} @suelta j` }, soloPantalla)
  expect(mal.at(-1)).toContain('la espera terminó en «MAL»: se rompió')
}, 240_000)

test('sesión caducada, programa que falta y cuenta real', async () => {
  const caduca = await recorrer({ archivos: dosPasos, programas: { aws: aws(`"x lenta") ${error('ExpiredToken')};;`) }, teclas: `${crear} v r q` })
  expect(caduca.join('\n')).toContain('la sesión ha caducado')
  const falta = await recorrer({ archivos: receta('programas: [aws, nadie]\nvalores: { a: { titulo: a, defecto: b } }\npasos: [{ id: a, titulo: a, orden: aws x, deshace: "no" }]\n'), teclas: `${crear} x v q` })
  expect(falta.join('\n')).toContain('la receta usa «nadie» y no está instalado')
  await recorrer({
    archivos: { ...receta('valores: { a: { titulo: a, defecto: b } }\npasos: [{ id: vpc, titulo: vpc, orden: aws ec2 create-vpc, guarda: { v: Vpc.VpcId }, deshace: "no" }]\n'), 'contextos.yaml': 'actual: aula\ncontextos:\n  aula: {proveedor: aws, perfil: academy, region: us-east-1, real: sí}\n' },
    teclas: `${crear} a u l a Enter Left`,
  })
}, 240_000)

const creaDos = receta(`valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: uno, titulo: la vpc, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {v}" }
  - { id: dos, titulo: la clave, orden: "aws x clave", guarda_en_fichero: { ruta: "~/k.pem", extrae: K }, deshace: ["aws x borra-clave", "aws x olvida"] }
  - { id: tres, titulo: rota, orden: "aws x rota", deshace: "no" }
`)
const conClave = `"x clave") ${apunta}echo '{"K":"SECRETO"}'; exit 0;;`

for (const tamaño of [[120, 60], [80, 24], [56, 40]] as [number, number][]) {
  test(`deshacer lo creado tras un fallo, en ${tamaño.join('x')}`, async () => {
    const programas = { aws: aws(`${conClave}\n"x rota") ${error('Nadie')};;`) }
    // Se cancela, se escribe otra cosa y a la tercera se borra.
    const vistas = await recorrer({ tamaño, archivos: creaDos, programas, teclas: `${crear} d q 1 BSpace Escape v G Enter 1 Enter d 0 0 0 1 Enter j Left` })
    const todo = vistas.join('\n')
    expect(todo).toContain('escribe 0001 para borrar: ')
    expect(todo).toContain('no se ha escrito 0001; no se borra nada')
    expect(todo).toContain('✓ limpiada · ejecución 0001')
  }, 240_000)
}

test('deshacer desde un paso a mano, desde una pausa y con un borrado que falla', async () => {
  const mano = receta(`valores: { a: { titulo: a, defecto: b } }
pasos:
  - { id: uno, titulo: la vpc, orden: "aws ec2 create-vpc", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {v}" }
  - { id: dos, titulo: mira, manual: "mira {v}" }
`)
  await recorrer({ archivos: mano, teclas: `${crear} d 0 0 0 1 Enter Enter` })
  const mal = await recorrer({ archivos: mano, programas: { aws: aws(`"ec2 delete-vpc") ${error('DependencyViolation')};;`) }, teclas: `${crear} d 0 0 0 1 Enter Escape` })
  expect(mal.join('\n')).toContain('lo borrado queda apuntado · sigue con: nubeiro limpiar 0001')
  const pausa = await recorrer({ archivos: dosPasos, programas: programasLentos, corriendo: true, teclas: `${crear} C-c @suelta d 0 0 0 1 Enter q` })
  expect(pausa.join('\n')).toContain('limpiada · ejecución 0001')
}, 240_000)

// -----------------------------------------------------------------------------
// SOLO TYPESCRIPT
// -----------------------------------------------------------------------------

async function conTS(escena: Partial<Escena>, hacer: (c: Casa, hasta: (texto: string) => Promise<void>) => Promise<void>) {
  const c = abrir('nubeiro-ts', { vista: 'recetas', conAws: true, tamaño: [120, 60], teclas: '', ...escena })
  async function hasta(texto: string) {
    for (const fin = Date.now() + 15_000; !c.ver().includes(texto); await Bun.sleep(30)) if (Date.now() > fin) throw new Error(`no sale «${texto}»\n${c.ver()}`)
  }
  try {
    await hasta('RECETAS')
    await hacer(c, hasta)
  } finally { c.cerrar() }
}
// Espera a que pase algo que no se ve en pantalla.
async function cuando(pasa: () => boolean) {
  for (const fin = Date.now() + 15_000; !pasa(); await Bun.sleep(30)) if (Date.now() > fin) throw new Error(`no ha pasado: ${pasa}`)
}
const vivo = (pid: number) => { try { return process.kill(pid, 0) } catch { return false } }
const pulsarTodo = (c: Casa, teclas: string) => { for (const t of teclas.split(' ')) c.pulsar(t) }

test('las teclas que llegan antes que el plan no lo pierden', async () => {
  await conTS({ archivos: dosPasos, programas: programasLentos }, async (c, hasta) => {
    pulsarTodo(c, crear)
    await hasta('⠋ el primero')
    await hasta('· el segundo')
  })
})

test('cerrar mientras se prepara el plan no crea nada, aunque la tecla de crear ya estuviera dada', async () => {
  const curl = '#!/bin/sh\nwhile [ ! -e "$AWS_FALSO_DIR/suelta" ]; do /bin/sleep 0.05; done\necho 203.0.113.7\n'
  const archivos = receta('programas: [aws, curl]\nvalores: { a: { titulo: a, defecto: b } }\npasos: [{ id: a, titulo: a, orden: "aws x crea --ip {mi_ip}", deshace: "no" }]\n')
  await conTS({ archivos, programas: { curl } }, async (c, hasta) => {
    pulsarTodo(c, crear)
    await hasta('004  VA A CREAR')
    await Bun.sleep(200)
    c.pulsar('C-c')
    await Bun.sleep(200)
    c.pulsar('@suelta')
    await Bun.sleep(700)
    expect(c.ordenes()).not.toContain('x crea')
    expect(c.ejecuciones()).toEqual({})
  })
})

test('si la terminal se cierra a mitad, acaba la orden, la apunta y no lanza más', async () => {
  await conTS({ archivos: dosPasos, programas: programasLentos }, async (c, hasta) => {
    pulsarTodo(c, crear)
    await hasta('⠋ el primero')
    const pid = Bun.spawnSync(['pgrep', '-f', `^./nubeiro -vista recetas$`]).stdout.toString().trim().split('\n').find(p => {
      try { return readFileSync(`/proc/${p}/environ`, 'utf8').includes(c.casa) } catch { return false }
    })
    if (!existsSync('/proc') || !pid) return expect(process.platform).not.toBe('linux')
    process.kill(Number(pid), 'SIGTERM')
    await Bun.sleep(300)
    c.pulsar('@suelta')
    await cuando(() => !vivo(Number(pid)))
    const e = JSON.parse(c.ejecuciones()['0001/ejecucion.json 600'])
    expect([e.estado, e.pasos[0].tramos[0].resumen, e.pasos[1].estado]).toEqual(['a medias', 'u-1', 'pendiente'])
    expect(c.ordenes()).not.toContain('x dos')
  })
})

test('con un encargo abierto, lo creado en pantalla queda dentro y lleva sus etiquetas', async () => {
  const encargo = { '../../.local/state/nubeiro/encargos/a1.json': '{"nombre":"a1","creado":"2026-12-01T10:00:00Z","etiquetas":[{"clave":"Practica","valor":"a 1"}],"identidad":"bea"}', '../../.local/state/nubeiro/encargos/.abierto': 'a1\n' }
  const una = receta('valores: { nom: { titulo: nombre, defecto: "v-{perfil.alumno}" } }\npasos: [{ id: uno, titulo: la vpc, orden: "aws ec2 create-vpc {etiquetas:vpc:nom}", guarda: { v: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {v}" }]\n')
  await recorrer({ archivos: { ...una, ...encargo, 'perfil.yaml': 'alumno: ana\nregion: us-east-1\nidentidades: { bea: { alumno: bea } }\n' }, teclas: `${crear} V Left` }, (go, ts) => {
    mismoResultado(go, ts)
    expect(ts.ordenes()).toContain('Tags=[{Key=Name,Value=v-bea},{Key=Practica,Value=a 1}]')
    expect(JSON.parse(ts.ejecuciones()['0001/ejecucion.json 600'])).toMatchObject({ encargo: 'a1', identidad: 'bea' })
  })
}, 240_000)

test('si el perfil entra ahora en otra cuenta, ni reintenta ni deshace', async () => {
  const otra = `"sts get-caller-identity") if [ -e "$AWS_FALSO_DIR/otra" ]; then echo '{"Account":"999900001111","Arn":"a","UserId":"x"}'; exit 0; fi;;`
  await conTS({ archivos: creaDos, programas: { aws: aws(`${otra}\n${conClave}\n"x rota") ${error('Nadie')};;`) } }, async (c, hasta) => {
    pulsarTodo(c, crear)
    await hasta('deshacer lo creado')
    c.pulsar('@otra')
    for (const teclas of ['r', 's', 'd 0 0 0 1 Enter']) {
      pulsarTodo(c, teclas)
      await hasta('ahora se entra en 999900001111')
      c.pulsar('v')
      await cuando(() => !c.ver().includes('999900001111'))
    }
    expect(c.ordenes()).not.toMatch(/delete|borra/)
    expect(c.ordenes().match(/x rota/g)).toHaveLength(1)
    const e = JSON.parse(c.ejecuciones()['0001/ejecucion.json 600'])
    expect([e.estado, e.pasos[2].estado]).toEqual(['a medias', 'pendiente'])
  })
})

test('cerrar mientras se borra acaba esa orden, la apunta y no borra más; y una abierta en pantalla no la toca nadie', async () => {
  const lento = `"x borra-clave") ${apunta}${lenta}exit 0;;`
  await conTS({ archivos: creaDos, programas: { aws: aws(`${conClave}\n${lento}\n"x rota") ${error('Nadie')};;`) } }, async (c, hasta) => {
    pulsarTodo(c, crear)
    await hasta('deshacer lo creado')
    const otro = Bun.spawnSync(['./nubeiro', 'limpiar', '1', '--confirmar', '0001'], { cwd: c.casa, env: { HOME: c.casa, PATH: c.casa, AWS_FALSO_DIR: c.casa } })
    expect(otro.stderr.toString()).toContain('EN_MARCHA')
    pulsarTodo(c, 'd 0 0 0 1 Enter')
    // «borrando…» sale ya al comprobar la cuenta: se corta con la orden lanzada.
    await cuando(() => c.ordenes().includes('x borra-clave'))
    c.pulsar('C-c')
    await Bun.sleep(300)
    c.pulsar('@suelta')
    // Al acabar suelta la ejecución.
    await cuando(() => !readdirSync(join(c.casa, '.local/state/nubeiro/ejecuciones/0001')).some(f => f.startsWith('.en-marcha-')))
    const e = JSON.parse(c.ejecuciones()['0001/ejecucion.json 600'])
    expect([e.estado, e.pasos[1].tramos[0].deshacer[0].hechas]).toEqual(['a medias', 1])
    expect(c.ordenes()).not.toMatch(/x olvida|delete-vpc/)
  })
})
