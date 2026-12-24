import { expect, test } from 'bun:test'
import { apuntaAws as apunta, aws, codigos, correr, cruzar, cuantas, iguales, receta, type Pasada } from './casa'

// Los encargos: lo que se lanza dentro queda junto, con su identidad y sus etiquetas,
// y se comprueba, se exporta y se limpia entero. Los abre y los sigue cualquiera de
// las dos versiones.

type Hecha = Awaited<ReturnType<typeof correr>>
const sinCuenta = (r: Hecha) => ({ ...r, ordenes: r.ordenes.filter(l => !l.includes('sts get-caller-identity')), consultas: [] })
const paso = (...args: string[]): Pasada => ({ args })
const abierto = (mas = '') => ({
  '.local/state/nubeiro/encargos/a1.json': `{"nombre":"a1","creado":"2026-12-01T10:00:00Z"${mas}}`, '.local/state/nubeiro/encargos/viejo.json': '{"nombre":"viejo","creado":"2026-11-01T10:00:00+01:00","identidad":"ana"}',
  '.local/state/nubeiro/encargos/.abierto': 'a1\n',
})
const red = {
  ...receta('red', `valores: { nom: { titulo: nombre, defecto: "{patron:vpc}" } }
pasos:
  - { id: vpc, titulo: vpc, orden: "aws ec2 create-vpc {etiquetas:vpc:nom}", guarda: { vpc_id: Vpc.VpcId }, deshace: "aws ec2 delete-vpc --vpc-id {vpc_id}" }
comprobaciones: [{ titulo: responde, orden: "aws ec2 describe-vpcs" }]
`),
  ...receta('mal', 'pasos: [{ id: a, titulo: a, orden: "aws x a", deshace: "aws x borra" }]\ncomprobaciones: [{ titulo: hay, orden: "aws ec2 describe-vpcs", extrae: Nada, es: 3 }]\n'),
}

test('abrir, cerrar y listar, y lo que no vale', async () => {
  for (const args of [[], ['abrir'], ['abrir', 'A1'], ['abrir', 'a1', 'b'], ['abrir', '../x'], ['abrir', 'a1', '--etiqueta', 'x'], ['abrir', 'a1', '--etiqueta', ' =x'], ['abrir', 'a1', '--nada'], ['abrir', 'a1', '--identidad', 'nadie'], ['cerrar'], ['ver'], ['ver', 'nadie'], ['limpiar'], ['guion'], ['comprobar'], ['nada'], ['limpiar', '--nada'], ['guion', '--nada']]) {
    await iguales(['encargo', ...args])
  }
  await cruzar(['encargo', 'abrir', 'a1', '--etiqueta', ' a =b=c <d>', '--etiqueta', 'e='], [
    paso('encargo'), paso('encargo', 'abrir', 'b-2', '--identidad', 'ana'), paso('encargo', 'abrir', 'a1', '--etiqueta', 'e=otra', '--etiqueta', 'f=g', '--identidad=ana'), paso('encargo'), paso('encargo', 'ver', 'a1'), paso('encargo', 'cerrar'), paso('encargo', 'cerrar'), paso('encargo'),
  ])
  for (const args of [[], ['ver'], ['ver', 'viejo'], ['limpiar'], ['guion'], ['comprobar']]) await iguales(['encargo', ...args], { archivos: abierto() })
  await iguales(['encargo'], { archivos: { ...abierto(), '.local/state/nubeiro/encargos/.abierto': 'borrado\n', '.local/state/nubeiro/encargos/roto.json': '{' } })
}, 240_000)

test('lo que se lanza dentro queda junto, y se comprueba, se exporta y se limpia entero', async () => {
  const dentro = [paso('receta', 'mal', '--si'), paso('orden', '--si', '--deshace', 'aws x deshaz', '--', 'aws', 'x', 'y'), paso('encargo'), paso('encargo', 'ver'), paso('ejecuciones'), paso('ejecuciones', '--json')]
  const despues = [
    paso('encargo', 'cerrar'), paso('receta', 'red', '--si'), paso('encargo', 'comprobar', 'a1'), paso('encargo', 'comprobar', 'a1', '--json', '--ordenes'), paso('encargo', 'guion', 'a1'), paso('encargo', 'guion', 'a1', '-o', 'claves/g.sh'),
    paso('encargo', 'limpiar', 'a1'), paso('encargo', 'limpiar', 'a1', '--confirmar', 'a1', '--ordenes'), paso('encargo', 'limpiar', 'a1'), paso('encargo'), paso('encargo', 'comprobar', 'a1'),
  ]
  const r = await cruzar(['encargo', 'abrir', 'a1', '--etiqueta', 'Practica=a 1'], [paso('receta', 'red', '--si'), ...dentro, ...despues], { archivos: { ...red, 'claves/x': '' } }, sinCuenta)
  expect(r.ordenes.filter(l => /delete|borra|deshaz/.test(l)).map(l => l.split(' ')[2])).toEqual(['deshaz', 'borra', 'delete-vpc'])
  expect(r.ordenes.find(l => l.includes('create-vpc'))).toContain('{Key=Practica,Value=a 1}')
  expect(cuantas(r, 'create-vpc')).toBe(2)
  expect(Object.keys(r.claves)).toContain('g.sh 755')
}, 240_000)

test('si algo no se borra, el encargo queda a medio limpiar y sigue por ahí', async () => {
  const falla = aws(`"x borra") ${apunta}if [ ! -e "$HOME/ya" ]; then : > "$HOME/ya"; echo "An error occurred (EnUso) when calling the X operation: no" >&2; exit 254; fi; exit 0;;`)
  const limpiar = paso('encargo', 'limpiar', '--confirmar', 'a1')
  const r = await cruzar(['receta', 'red', '--si'], [paso('receta', 'mal', '--si'), limpiar, paso('encargo'), limpiar, paso('encargo')], { archivos: { ...red, ...abierto() }, programas: falla }, sinCuenta)
  expect(codigos(r)).toEqual([0, 0, 1, 0, 0, 0])
  expect(cuantas(r, 'delete-vpc')).toBe(1)
}, 240_000)

test('la identidad y las etiquetas del encargo mandan sobre las que están en uso', async () => {
  const perfil = { '.config/nubeiro/perfil.yaml': 'alumno: ana\nregion: us-east-1\nidentidad: cris\netiquetas: { Owner: "{alumno}", Curso: daw }\npatrones: { vpc: "v-{alumno}" }\nidentidades: { bea: { alumno: bea, etiquetas: { Grupo: b } }, cris: { alumno: cris } }\n' }
  const archivos = { ...red, ...perfil, ...abierto(',"identidad":"bea","etiquetas":[{"clave":"Practica","valor":"{alumno}"}]') }
  for (const args of [['receta', 'red', '--en-seco'], ['--identidad', 'ana', 'receta', 'red', '--en-seco'], ['receta', 'guion', 'red'], ['receta', 'hoja', 'red'], ['opciones'], ['opciones', '--json'], ['opciones', 'identidad'], ['--identidad', 'cris', 'opciones', 'identidad'], ['opciones', 'etiquetas.Practica'],
    ['opciones', 'alumno', 'otro'], ['opciones', 'etiquetas.Practica', 'x'], ['opciones', 'etiquetas.Grupo', 'x'], ['opciones', 'etiquetas.Curso', '--quitar'], ['identidad'], ['identidad', '--json'], ['identidad', 'ana'], ['identidad', 'quitar', 'bea'], ['identidad', 'quitar', 'cris'], ['identidad', 'guardar', 'bea', '--alumno', 'b2'], ['identidad', 'guardar', 'dani', '--alumno', 'd']]) {
    await iguales(args, { archivos })
  }
  const r = await cruzar(['receta', 'red', '--si'], [paso('encargo', 'cerrar'), paso('receta', 'red', '--si')], { archivos }, sinCuenta)
  expect(r.ordenes.filter(l => l.includes('create-vpc')).map(l => /Tags=\[(.*)\]/.exec(l)![1])).toEqual([
    '{Key=Name,Value=v-bea},{Key=Owner,Value=bea},{Key=Curso,Value=daw},{Key=Grupo,Value=b},{Key=Practica,Value=bea}', '{Key=Name,Value=v-cris},{Key=Owner,Value=cris},{Key=Curso,Value=daw}',
  ])
  // Una que ya no está: no se lanza nada con otra.
  for (const args of [['receta', 'red', '--si'], ['ver'], ['conectar']]) {
    const mal = await iguales(args, { archivos: { ...archivos, ...abierto(',"identidad":"nadie"') } })
    expect(mal.pasadas[0].error).toContain('usa una identidad que ya no está')
  }
}, 240_000)

test('una acción parte de lo último que creó el encargo', async () => {
  const pieza = { '.config/nubeiro/aws/piezas/subred-en.yaml': 'pieza: subred-en\ntitulo: subred en\nsobre: vpc\nvalores: { vpc_id: { titulo: vpc, tipo: recurso, de: vpc }, otra: { titulo: otra, tipo: recurso, de: subred }, rara: { titulo: rara, tipo: recurso, de: nadie } }\npasos: [{ id: a, titulo: a, orden: "aws ec2 create-subnet --v {vpc_id} --o {otra}", deshace: "no" }]\n' }
  const programas = aws(`"ec2 create-vpc") ${apunta}n=1; [ -e "$HOME/dos" ] && n=2; : > "$HOME/dos"; echo "{\\"Vpc\\":{\\"VpcId\\":\\"vpc-$n\\"}}"; exit 0;;\n"ec2 describe-vpcs") ${apunta}echo '{"Vpcs":[{"VpcId":"vpc-2"},{"VpcId":"vpc-1"},{"VpcId":"vpc-ajena"}]}'; exit 0;;`)
  const pedir = (...mas: string[]) => paso('pieza', 'subred-en', '--en-seco', ...mas)
  const r = await cruzar(['receta', 'red', '--si'], [
    pedir(), paso('receta', 'red', '--si'), pedir(), pedir('--valor', 'vpc_id=vpc-ajena'), paso('receta', 'hoja', 'subred-en'), pedir('--contexto', 'nadie'), paso('limpiar', '2', '--confirmar', '0002'), pedir(), paso('encargo', 'cerrar'), pedir(),
  ], { archivos: { ...red, ...pieza, ...abierto() }, programas }, sinCuenta)
  const puesta = (i: number) => /--v (\S+)/.exec(r.pasadas[i].salida)?.[1]
  expect([1, 3, 4, 8, 10].map(puesta)).toEqual(['vpc-1', 'vpc-2', 'vpc-ajena', 'vpc-1', "''"])
  await iguales(['pieza', 'subred-en', '--en-seco'], { archivos: { ...red, ...pieza, ...abierto() }, entorno: { AWS_FALSO_FALLA: 'sts get-caller-identity=ExpiredToken' } })
}, 240_000)

test('solo TypeScript: una identidad que falta se puede guardar sin cerrar el encargo, y uno roto no se ignora', async () => {
  const archivos = { ...red, ...abierto(',"identidad":"nadie"') }
  const r = await correr('nubeiro-ts', ['identidad', 'guardar', 'nadie', '--alumno', 'n'], { archivos, luego: [paso('receta', 'red', '--en-seco')] })
  expect(codigos(r), JSON.stringify(r.pasadas)).toEqual([0, 0])
  // Go lanzaría sin sus etiquetas ni su identidad.
  const roto = await correr('nubeiro-ts', ['receta', 'red', '--si'], { archivos: { ...red, ...abierto(), '.local/state/nubeiro/encargos/a1.json': '{' } })
  expect([codigos(roto), cuantas(roto, 'create')]).toEqual([[1], 0])
})
