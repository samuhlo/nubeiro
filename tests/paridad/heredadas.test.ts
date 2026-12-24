import { expect, test } from 'bun:test'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { iguales, type Pasada } from './casa'

// Las recetas, piezas, recursos y tarifas escritos dentro de las pruebas de Go, y cada
// variación que esas pruebas hacen de ellos, por los dos ejecutables. No se mira lo que
// cada prueba esperaba: se compara todo lo que se ve desde fuera.

const base = join(process.env.PARIDAD!, 'base'), cabeza = /^(receta|pieza|recurso|tarifa|lista|simulacro): *(\w[\w-]*) *$/m
const carpetas = { receta: 'recetas', pieza: 'piezas', recurso: 'recursos', tarifa: 'tarifas', lista: 'listas', simulacro: 'simulacros' } as Record<string, string>

// Una espera que no dice cada cuánto pregunta usa los minutos de serie.
const deprisa = (texto: string) => /\bcada:/.test(texto) ? texto : texto.replace(/^( +)hasta: .*$/gm, '$&\n$1cada: 2ms\n$1maximo: 5ms')

// Los textos de un archivo de Go, con lo que hay entre cada uno y el anterior.
function textos(go: string) {
  const salen: { texto: string; antes: string }[] = []
  let antes = ''
  for (const [trozo, crudo, comillas] of go.matchAll(/\/\/[^\n]*|'(?:[^'\\\n]|\\.)+'|`([^`]*)`|("(?:[^"\\\n]|\\.)*")|[\s\S]/g)) {
    let texto = crudo
    if (comillas) try { texto = JSON.parse(comillas) } catch { /* un escape que solo es de Go */ }
    if (texto === undefined) { antes += trozo; continue }
    salen.push({ texto, antes })
    antes = ''
  }
  return salen
}

interface Caso { clase: string; nombre: string; texto: string; junto: Record<string, string>; de: string }
const casos = new Map<string, Caso>()
const ruta = (clase: string, nombre: string) => `.config/nubeiro/aws/${carpetas[clase]}/${nombre}${clase === 'receta' ? '/receta' : ''}.yaml`

for (const archivo of readdirSync(base, { recursive: true }).map(String).filter(f => f.endsWith('_test.go')).sort()) {
  // Las esperas de minutos, en milisegundos.
  const lista = textos(readFileSync(join(base, archivo), 'utf8').replace(/\bcada: *\w+/g, 'cada: 2ms').replace(/\bmaximo: *\w+/g, 'maximo: 5ms')), documentos = lista.map(l => l.texto).filter(t => cabeza.test(t) && t.includes('\n'))
  const junto = Object.fromEntries(documentos.map(d => { const [, clase, nombre] = cabeza.exec(d)!; return [ruta(clase, nombre), deprisa(d)] }))
  const cambios = lista.flatMap(({ texto, antes }, i) => i && /^\s*,\s*$/.test(antes) && lista[i - 1].texto.length > 3 ? [[lista[i - 1].texto, texto]] : [])
  for (const d of documentos) for (const [viejo, nuevo] of [['', ''], ...cambios]) {
    const texto = viejo ? d.replace(viejo, () => nuevo) : d, [, clase, nombre] = cabeza.exec(texto) ?? []
    if (clase && (!viejo || texto !== d)) casos.set(archivo + texto, { clase, nombre, texto, junto, de: archivo })
  }
}

const paso = (...args: string[]): Pasada => ({ args })
const ordenes: Record<string, (n: string) => string[][]> = {
  receta: n => [['receta', 'comprobar', n], ['receta', 'leer', n], ['receta', 'hoja', n], ['receta', n, '--en-seco', '--json'], ['receta', 'guion', n], ['receta', n, '--si', '--ordenes'], ['comprobar', '1'], ['seguir', '1'], ['limpiar', '1', '--confirmar', '0001']],
  pieza: n => [['receta', 'comprobar', n], ['receta', 'leer', n], ['pieza', n, '--en-seco'], ['pieza', n, '--si', '--ordenes'], ['limpiar', '1', '--confirmar', '0001']],
  recurso: n => [['receta', 'comprobar'], ['ver'], ['ver', n], ['ver', n, 'x-1'], ['ver', n, 'x-1', '--json']],
  tarifa: n => [['receta', 'comprobar'], ['tarifa', n], ['tarifa', 'actualizar', n, '--si']],
  lista: () => [['receta', 'comprobar']],
  simulacro: n => [['receta', 'comprobar'], ['simulacros'], ['simulacro', n]],
}

test('hay casos de todas las clases', () => {
  expect(new Set([...casos.values()].map(c => c.clase))).toEqual(new Set(Object.keys(carpetas)))
  expect(casos.size).toBeGreaterThan(150)
})

let numero = 0
for (const { clase, nombre, texto, junto, de } of casos.values()) test.concurrent(`${++numero} · ${de} · ${clase} ${nombre}`, async () => {
  const ficheros = Object.fromEntries([...texto.matchAll(/\{fichero(?:64)?:([\w.-]+)\}/g)].map(m => [join(ruta(clase, nombre), '..', m[1]), 'echo {perfil.alumno}\n']))
  const [primera, ...resto] = ordenes[clase](nombre)
  await iguales(primera, {
    archivos: { ...ficheros, ...junto, [ruta(clase, nombre)]: deprisa(texto) }, programas: { sleep: '#!/bin/sh\n' }, luego: resto.map(a => paso(...a)),
  }, r => {
    const lanzadas = r.ordenes.filter(l => !l.startsWith('aws sts'))
    // «ver» lista los tipos a la vez: el orden de sus consultas no cuenta.
    return { ...r, ordenes: clase === 'recurso' ? lanzadas.sort() : lanzadas }
  })
}, 240_000)
