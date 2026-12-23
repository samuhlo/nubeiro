import { expect, test } from 'bun:test'
import { ejecutar } from './comparar'
import { readdirSync } from 'node:fs'

const dir = process.env.PARIDAD
if (!dir) throw new Error('Prepara la referencia según tests/paridad/README.md')
const version = (await Bun.file(new URL('../../VERSION', import.meta.url)).text()).trim()

function comparar(...casos: string[]) {
  for (const caso of casos) {
    test(`fase B: ${caso || 'inicio'}`, () => {
      const args = caso ? caso.split(' ') : []
      const base = ejecutar(`${dir}/go9`, args)
      const nueva = ejecutar(`${dir}/nubeiro-ts`, args)
      expect(nueva).toEqual({ ...base, salida: base.salida.replace('nubeiro 0.1.0-alpha.9', `nubeiro ${version}`) })
    })
  }
}

const catalogo = new URL('../../catalogo/aws/', import.meta.url)
const recetas = readdirSync(new URL('recetas/', catalogo))
const piezas = readdirSync(new URL('piezas/', catalogo)).filter(n => n.endsWith('.yaml')).map(n => 'aws/piezas/' + n.slice(0, -5))
comparar('receta', 'receta leer', 'receta leer desconocida', 'receta leer bucket-crear', ...[...recetas, ...piezas].map(n => `receta leer ${n}`))

comparar('receta comprobar', 'receta comprobar desconocida', 'receta comprobar aws/piezas/bucket-crear', ...[...recetas, ...piezas.map(p => p.split('/').at(-1))].map(n => `receta comprobar ${n}`))

comparar('conectar', 'conectar --json', 'conectar --region', 'conectar --ordenes', 'conectar --ordenes=mal')
comparar('contexto', 'contexto --json', 'contexto --region', 'contexto --temporal no', 'contexto --real mal')
comparar('opciones', 'opciones --json', 'opciones region', 'opciones nada', 'opciones recetas_por modulo', 'opciones recetas_por otro', 'opciones mirar_versiones no', 'opciones ver_ordenes siempre', 'identidad', 'identidad --json', 'identidad guardar curso', 'identidad nadie')
comparar('opciones -json region', 'opciones --json=false region', 'opciones --quitar etiquetas.Owner', 'opciones -renombrar=Alumno etiquetas.Owner', 'opciones --quitar --renombrar Nuevo etiquetas.Owner', 'opciones region --quitar=false', 'opciones --json=no', 'identidad --alumno=ana guardar curso', 'identidad guardar -etiqueta Equipo=web curso --alumno ana', 'identidad -json=true', 'identidad --etiqueta mal', 'identidad --identidad nadie', 'recetas --identidad', 'piezas --identidad=nadie', '--identidad nadie opciones', 'buscar --identidad= peering')
comparar('recetas', 'recetas --por modulo', 'recetas --por servicio --json', 'piezas', 'piezas --json', 'piezas --mal', 'buscar peering', 'buscar target group --json', 'buscar s3 --json', 'buscar inexistente', 'buscar', 'buscar máquina --json')
comparar('', '--once', '-vista inicio', '--vista ayuda', '-vista nada', '-vista', '-vista opciones', '-vista contexto', '-vista explorar', '-vista acciones', '-vista piezas', '-vista ejecuciones', '-vista comprobar')
