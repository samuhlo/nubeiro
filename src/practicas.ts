// =============================================================================
// [FLOW] PRÁCTICAS
// nubeiro simulacros · simulacro <nombre> [--corregir|--solucion]: enunciados para
// practicar sin instrucciones, que corrige la receta que los resolvería sobre lo que
// haya en la cuenta. nubeiro llega <recurso>: por qué no se llega a él.
// =============================================================================

import { argumentos } from './argumentos'
import { buscarPieza, fuentes, simulacros } from './catalogo'
import { clavesDe } from './decodificar'
import { ordenComprobar } from './ejecuciones'
import { Explorador } from './explorar'
import { mostrar } from './orden'
import { lista } from './plano'
import { abrirHogar, falla, ordenReceta } from './receta'
import { buscarTrabajo } from './trabajo'

export function listarSimulacros(args: string[]) {
  if (args.length) falla('OPCION_NO_VALE', 'nubeiro simulacros', '', 2)
  console.log('nubeiro · simulacros')
  if (!simulacros.length) return console.log('  ninguno')
  lista(simulacros.map(s => [s.simulacro, s.titulo, s.tiempo ?? '', s.origen ?? '', `[${fuentes.has(s) ? 'propia' : 'serie'}]`]))
}

export async function simulacro(args: string[], temporal: string) {
  const o = argumentos(args, ['corregir', 'solucion', 'json', 'ordenes'], ['region', 'contexto']), puesta = (k: string) => !!o?.activas.has(k)
  if (o?.sueltos.length !== 1 || puesta('corregir') && puesta('solucion')) {
    return falla('FALTA_SIMULACRO', 'di cuál: nubeiro simulacro <nombre> [--corregir|--solucion]; mira «nubeiro simulacros»', '', 2)
  }
  const [nombre] = o.sueltos, s = simulacros.find(s => s.simulacro === nombre)
  if (!s) return falla('NO_EXISTE', `no hay ningún simulacro «${nombre}»; mira «nubeiro simulacros»`, `simulacro: ${nombre}`)
  // Con sus valores se corrige, y con ellos se enseña la solución.
  const suyos = [...s.variante ? ['--variante', s.variante] : [], ...clavesDe(s.valores).flatMap(k => ['--valor', `${k}=${[s.valores![k]].flat().map(v => v ?? '').join(',')}`])]
  const donde = ['region', 'contexto'].flatMap(k => o.datos.get(k) ? [`--${k}`, o.datos.get(k)!] : [])
  if (puesta('corregir')) return ordenComprobar([s.receta, ...suyos, ...donde, ...['json', 'ordenes'].filter(puesta).map(k => `--${k}`)], temporal)
  if (puesta('solucion')) {
    await ordenReceta([s.receta, ...suyos, ...donde, '--en-seco'], temporal)
    if (!process.exitCode) console.log(`para que lo monte nubeiro: nubeiro receta ${s.receta} ${suyos.map(copiable).join(' ')}`)
    return
  }
  console.log([
    ['nubeiro · simulacro', s.titulo, s.tiempo].filter(Boolean).join(' · '), '', (s.enunciado ?? '').replace(/\n+$/, ''), '',
    'móntalo como quieras: en la consola, con aws o con nubeiro', `corrígelo:   nubeiro simulacro ${nombre} --corregir`, `la solución: nubeiro simulacro ${nombre} --solucion`,
  ].join('\n'))
}

// Para pegarlo en la terminal.
const copiable = (arg: string) => /[ \t'"$`\\*?[\]{}()<>|&;]/.test(arg) ? mostrar([arg]) : arg

// Busca el recurso y pasa las comprobaciones de la pieza que su tipo señala («llega» en
// su archivo). Solo lee.
export async function llega(args: string[], temporal: string) {
  const o = argumentos(args, ['ordenes', 'json'], ['puerto', 'region', 'contexto']), puerto = o?.datos.get('puerto') ?? ''
  if (o?.sueltos.length !== 1 || puerto && !/^[+-]?\d+$/.test(puerto)) return falla('FALTA_RECURSO', 'di a qué: nubeiro llega <máquina o balanceador> [--puerto n]', '', 2)
  const [que] = o.sueltos, contexto = o.datos.get('contexto'), region = o.datos.get('region')
  const x = new Explorador(await buscarTrabajo(abrirHogar(temporal).perfil, { contexto, region, exigirSesion: true }))
  const { r, elementos } = await x.hallar(que, r => !!r.llega)
  if (!r || !elementos.length) return falla('NO_EXISTE', `no hay ninguna máquina ni balanceador «${que}»; mira «nubeiro ver»`, `recurso: ${que}`)
  if (elementos.length > 1) falla('VARIAS', `hay ${elementos.length} que se llaman así: ${elementos.map(e => e.id).join(', ')}; di cuál por su id`, `recurso: ${que}`)
  const pieza = buscarPieza(r.llega!) ?? falla('CATALOGO_ROTO', `el tipo «${r.recurso}» señala la pieza «${r.llega}», que no existe`)
  const campo = clavesDe(pieza.valores).find(k => pieza.valores![k].tipo === 'recurso' && pieza.valores![k].de === r.recurso)
  if (!campo) falla('CATALOGO_ROTO', `la pieza «${r.llega}» no tiene un valor para un recurso de tipo «${r.recurso}»`)
  await ordenComprobar([
    r.llega!, '--valor', `${campo}=${elementos[0].id}`, ...Number(puerto) ? ['--valor', `puerto=${Number(puerto)}`] : [], ...['ordenes', 'json'].filter(k => o.activas.has(k)).map(k => `--${k}`),
    ...region ? ['--region', region] : [], ...contexto ? ['--contexto', contexto] : [],
  ], temporal)
}
