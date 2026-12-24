import { afterAll, expect, test } from 'bun:test'
import { correr, cruzar, estadoDe, piezasRapidas, type Pasada } from './casa'

// La vida entera de todo el catálogo en las dos versiones: ejecutar, comprobar y limpiar
// cada receta, variante y pieza con el aws de mentira, creando con una versión y limpiando
// con la otra. Aquí no basta con que las dos coincidan: tienen que llegar al final y no
// dejar nada.

const paso = (...args: string[]): Pasada => ({ args })
const lista = async (orden: string) => (await correr('go9', [orden, '--json'])).pasadas[0].salida.trim().split('\n').map(l => JSON.parse(l))
const recetas: { nombre: string; variantes?: { nombre: string }[] }[] = await lista('recetas'), piezas: { nombre: string }[] = await lista('piezas')
const programas = { cat: `#!/bin/sh\nexec ${Bun.which('cat')} "$@"\n`, sleep: '#!/bin/sh\n' }

// Lo que se le da a un valor que no tiene defecto, por cómo se llama.
const dado = (clave: string) => clave.endsWith('_pem') ? '~/clave.pem' : /cidr|destino/.test(clave) ? '10.0.0.0/16' : /puerto|numero|version/.test(clave) ? '80' : clave === 'correo' ? 'ana@example.com'
  : clave.endsWith('_arn') ? `arn:aws:x:us-east-1:471200008830:${clave}/x` : clave === 'orden' || clave === 'comando' ? 'uptime' : `x-${clave.replaceAll('_', '-')}`

// Corre hasta que no falte ningún valor.
async function conLoQueFalta(args: string[]) {
  for (let puestos: string[] = []; ;) {
    const { error } = (await correr('nubeiro-ts', [...args, ...puestos, '--en-seco'], { archivos: piezasRapidas, programas })).pasadas[0], falta = /FALTA_VALOR :: valor: (\S+)/.exec(error)?.[1]
    if (!falta) return [...args, ...puestos]
    if (puestos.includes(`${falta}=${dado(falta)}`)) throw new Error(`${args.join(' ')}: ${error}`)
    puestos = [...puestos, '--valor', `${falta}=${dado(falta)}`]
  }
}

const aMedias: string[] = []
afterAll(() => { if (aMedias.length) console.log('a medias:\n' + aMedias.join('\n')) })

const casos = [
  ...recetas.flatMap(r => [['receta', r.nombre], ...(r.variantes ?? []).map(v => ['receta', r.nombre, '--variante', v.nombre])]), ...piezas.map(p => ['pieza', p.nombre]),
]
for (const caso of casos) test(caso.slice(1).join(' '), async () => {
  const args = await conLoQueFalta([...caso, '--si'])
  // TypeScript mira la cuenta otra vez antes de borrar.
  const r = await cruzar(args, [paso('comprobar', '1'), paso('limpiar', '1', '--confirmar', '0001', '--ordenes'), paso('ejecuciones')], { archivos: { ...piezasRapidas, 'clave.pem': 'x' }, programas },
    r => ({ ...r, ordenes: r.ordenes.filter(l => !l.startsWith('aws sts')) }))
  // Solo pregunta o calcula: no hay ejecución que limpiar.
  if (!r.estado['ejecuciones/0001/ejecucion.json 600']) return
  if (r.pasadas[0].codigo) aMedias.push(`${caso.slice(1).join(' ')}: ${r.pasadas[0].salida.split('\n').find(l => l.startsWith('[ERR]')) ?? r.pasadas[0].error}`)
  expect(r.pasadas[0]).toMatchObject({ codigo: 0, error: '' })
  expect(estadoDe(r).estado, r.pasadas[2].salida + r.pasadas[2].error).toBe('limpiada')
}, 240_000)
