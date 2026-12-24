import { expect, test } from 'bun:test'
import { join } from 'node:path'
import { codigos, correr, cruzar, iguales, receta, type Pasada } from './casa'

// nubeiro visto por un agente de fuera: la skill que lleva dentro y una práctica entera
// conducida solo con sus órdenes, con un fallo a mitad y su arreglo.

const paso = (...args: string[]): Pasada => ({ args })
const cerrado = (...args: string[]) => Bun.spawnSync([join(process.env.PARIDAD!, 'nubeiro-ts'), ...args], { env: { HOME: '/nada', PATH: '' }, stdin: 'ignore' })

// GUARD -> La skill es lo que un agente sabe de nubeiro: una orden o una opción que ya no
// existe lo manda a un fallo.
test('la skill solo nombra órdenes y opciones que existen', () => {
  const skill = cerrado('skill').stdout.toString(), ayuda = cerrado('ayuda').stdout.toString()
  const ordenes = new Set([...skill.matchAll(/`nubeiro ([a-z]+)/g)].map(m => m[1])), opciones = new Set(skill.match(/--[a-z][a-z-]+/g))
  expect(skill).toMatch(/^---\nname: nubeiro\ndescription: .*enunciado.*\n---\n/)
  expect(ordenes.size).toBeGreaterThan(8)
  for (const o of ordenes) {
    expect(ayuda).toMatch(new RegExp(`^  nubeiro ${o}\\b`, 'm'))
    expect(cerrado(o, '--opcion-que-no-existe').stderr.toString()).not.toContain(`ORDEN_DESCONOCIDA :: orden: ${o} ·`)
  }
  for (const o of opciones) expect(ayuda).toContain(o)
  for (const o of new Set(skill.match(/nubeiro receta (leer|hoja|guion|editar|nueva|comprobar)/g))) expect(ayuda).toContain(o)
})

// Todas las órdenes de la ayuda se reparten, y la ayuda de las dos versiones es la misma.
test('cada orden de la ayuda existe', async () => {
  const ayuda = cerrado('ayuda').stdout.toString(), ordenes = new Set([...ayuda.matchAll(/^  nubeiro ([a-z]+)/gm)].map(m => m[1]))
  expect(ordenes.size).toBeGreaterThan(35)
  for (const o of ordenes) expect(cerrado(o, '--opcion-que-no-existe').stderr.toString()).not.toContain(`ORDEN_DESCONOCIDA :: orden: ${o} ·`)
  await iguales(['ayuda'], {})
})

const falla = { aws: `#!/bin/sh
if [ "$1 $2" = "ec2 run-instances" ] && [ ! -e "$HOME/ya" ]; then
  : > "$HOME/ya"; echo "aws $*" >> "$HOME/ordenes.log"
  echo "An error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized" >&2; exit 254
fi
exec ${join(import.meta.dir, '../aws-falso/aws')} "$@"
` }

// TypeScript mira la cuenta otra vez antes de borrar: esa consulta no cuenta.
test('una práctica entera desde fuera, con un fallo a mitad', async () => {
  const hoja = 'vpc_nombre: vpc-examen\nvpc_cidr: 10.0.0.0/16\n'
  const r = await cruzar(['recetas', '--json'], [
    paso('buscar', 'subred', '--json'), paso('receta', 'leer', 'servidor-web'), paso('piezas', '--json'), paso('contexto'), paso('identidad', '--json'),
    paso('receta', 'hoja', 'red-publica-privada', '-o', 'red.yaml'), { ...paso('receta', 'red-publica-privada', '--hoja', 'claves/red.yaml', '--en-seco', '--json'), archivos: { 'claves/red.yaml': hoja } },
    paso('encargo', 'abrir', 'examen', '--etiqueta', 'Practica=1'), paso('receta', 'red-publica-privada', '--hoja', 'claves/red.yaml', '--si', '--json'),
    paso('ejecuciones', '--json'), paso('seguir', '1', '--json'), paso('receta', 'servidor-web', '--si', '--json'), paso('comprobar', '1', '--json'), paso('comprobar', '2', '--json'),
    paso('orden', '--deshace', 'aws sns delete-topic --topic-arn x', '--si', '--json', '--', 'aws', 'sns', 'create-topic', '--name', 'x'),
    paso('encargo', 'ver', '--json'), paso('encargo', 'guion'), paso('encargo', 'comprobar', '--json'), paso('encargo', 'limpiar', '--confirmar', 'examen'), paso('ejecuciones', '--json'), paso('encargo', 'cerrar'),
  ], { programas: falla }, r => ({ ...r, ordenes: r.ordenes.filter(l => !l.startsWith('aws sts')) }))
  const salidas = r.pasadas.map(p => p.salida)
  expect(codigos(r).slice(0, 9)).toEqual(Array(9).fill(0))
  const lineas = (i: number) => salidas[i].trim().split('\n').map(l => JSON.parse(l))
  expect(lineas(9).at(-1)).toMatchObject({ tipo: 'fin', estado: 'a medias' })
  expect(codigos(r)[9]).toBe(1)
  expect(lineas(11).at(-1)).toMatchObject({ tipo: 'fin', estado: 'hecha' })
  for (const e of lineas(r.pasadas.length - 2)) expect(e.estado).toBe('limpiada')
}, 240_000)

// Con --json, el arreglo de un fallo va en la línea de fin: un agente lo lee de ahí.
test('el arreglo de un fallo sale en la línea de fin', async () => {
  const red = receta('red', 'valores: { tipo: { titulo: tipo, defecto: t3.large } }\npasos:\n  - { id: m, titulo: máquina, orden: "aws ec2 run-instances --instance-type {tipo}", deshace: "no", si_falla: { UnauthorizedOperation: { cambia: tipo, dice: este lab no deja usar ese tipo } } }\n')
  const r = await iguales(['receta', 'red', '--si', '--json'], { archivos: red, programas: falla, luego: [paso('seguir', '1', '--valor', 'tipo=t3.micro', '--json')] })
  expect(JSON.parse(r.pasadas[0].salida.trim().split('\n').at(-1)!).arreglo).toEqual({ cambia: 'tipo', dice: 'este lab no deja usar ese tipo', sigue: 'nubeiro seguir 0001 --valor tipo=…' })
  expect(codigos(r)).toEqual([1, 0])
}, 240_000)

test('en la salida de errores solo van errores, y con --json no sale nada más', async () => {
  for (const args of [['recetas', '--json'], ['piezas', '--json'], ['receta', 'vpc-crear', '--si', '--json'], ['ejecuciones', '--json'], ['opciones', '--json']]) {
    const { pasadas: [{ salida, error }] } = await correr('nubeiro-ts', args)
    expect(error).toBe('')
    for (const l of salida.trim().split('\n').filter(Boolean)) expect(() => JSON.parse(l)).not.toThrow()
  }
}, 240_000)
