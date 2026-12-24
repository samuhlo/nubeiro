import { expect, test } from 'bun:test'
import { abrir, conducir, type Escena } from './conducir'

// La vista 015 en las dos versiones, tecla a tecla: cambiar, elegir, buscar, añadir,
// renombrar, quitar y todo el apartado de ia con programas de mentira. Al acabar, los
// archivos tienen que ser iguales.

type Casa = ReturnType<typeof abrir>
const archivos = (c: Casa) => ['perfil.yaml', 'preferencias.yaml'].map(f => c.leer('.').find(([n]) => n === f)?.[1])
const recorrer = (escena: Partial<Escena> & { teclas: string }) => conducir({ vista: 'opciones', conAws: true, tamaño: [120, 50], ...escena }, (go, ts) => expect(archivos(ts)).toEqual(archivos(go)))
const bajar = (n: number) => 'j '.repeat(n)

for (const tamaño of [[120, 50], [80, 24], [56, 40]] as [number, number][]) {
  test(`cambiar, añadir, renombrar y quitar, en ${tamaño.join('x')}`, async () => {
    const perfil = 'alumno: ana\nregion: us-east-1\netiquetas: { Owner: "{alumno}" }\npatrones: { vpc: "v-{alumno}" }\ndefecto: { tipo: t3.micro, disco: { gib: 8 } }\nidentidades: { bea: { alumno: bea, etiquetas: { Grupo: b } } }\n'
    await recorrer({ tamaño, archivos: { 'perfil.yaml': perfil }, teclas: `Enter j Enter n r d j Enter 2 Enter Enter BSpace BSpace BSpace BSpace Enter x Escape ${bajar(2)} n a Enter = Enter BSpace BSpace b = c Enter r Enter z Enter d j d d G k k k Enter j Enter` })
    await recorrer({ tamaño, archivos: { 'perfil.yaml': perfil }, teclas: 'G g End Home Enter f b e Enter Enter f x Escape Escape Tab' })
  }, 240_000)
}

const programa = (casos: string) => `#!/bin/sh\necho "\${0##*/} $*" >> "$AWS_FALSO_DIR/ordenes.log"\ncase "$*" in\n${casos}\nesac\nexit 9\n`
const ia = {
  nein: programa(`*"auth status"*) if [ -e "$AWS_FALSO_DIR/sin" ]; then echo '{"loggedIn":false}'; exit 1; fi; echo '{"loggedIn":true,"subscriptionType":"pro"}'; exit 0;;\n*--list-models*) printf 'x y\\nopenai gpt-5.5 1\\nopenai gpt-5.5-pro 1\\nopenai codex 1\\n'; exit 0;;`),
  claude: programa(`"auth status"*) [ -e "$AWS_FALSO_DIR/dentro" ] && { echo '{"loggedIn":true}'; exit 0; }; echo nada; exit 1;;\n"auth login") echo "entra aquí"; read -r x; [ -n "$x" ] || : > "$AWS_FALSO_DIR/dentro"; exit 0;;\n"auth logout") exit 0;;`),
}
// Los motores se miran aparte: se espera a que la ficha los diga.
for (const tamaño of [[130, 60], [80, 30]] as [number, number][]) {
  test(`el motor, su modelo y su esfuerzo, en ${tamaño.join('x')}`, async () => {
    const vistas = await recorrer({ tamaño, programas: ia, teclas: `G k k k e s ~Enter Escape e Enter j Enter j e ~Enter j j Enter ~Enter f p r o Enter Enter ~Enter Escape j ~Enter j j Enter k k ~Enter k Enter e s ~Enter G Enter` })
    const todo = vistas.join('\n')
    for (const texto of ['elige antes un motor', 'sesión abierta · pro']) expect(todo).toContain(texto)
  }, 240_000)
}

test('entrar y salir de un motor suelto, y un modelo escrito entero', async () => {
  const vistas = await recorrer({ programas: ia, tamaño: [130, 60], teclas: 'G k k k ~Enter k k ~e x Enter ~Enter k k ~e Enter j Enter G Enter m Enter s k ~s ~Enter Escape' })
  expect(vistas.join('\n')).toContain('claude-code · en uso · sesión abierta')
  await recorrer({ programas: ia, tamaño: [130, 60], archivos: { 'preferencias.yaml': 'ver_ordenes: a petición\nagente: "x y"\nia: { motor: openai-pi }\n' }, teclas: 'G k k Enter e k ~Enter j Enter s' })
  await recorrer({ tamaño: [130, 60], archivos: { 'ia.yaml': 'motores: [' }, teclas: 'G k k k Enter e Enter' })
}, 240_000)

test('con un perfil roto lo dice y deja salir', async () => {
  await recorrer({ archivos: { 'perfil.yaml': 'region: x\n' }, teclas: 'j Enter Escape' })
}, 240_000)
