import { expect, test } from 'bun:test'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import type { Caja } from '../src/cajas'

// GUARD -> Antes de cargar nada: el catálogo lee también lo propio, y no puede ser lo de
// quien lanza las pruebas.
for (const x of ['XDG_CONFIG_HOME', 'XDG_STATE_HOME', 'XDG_DATA_HOME']) process.env[x] = mkdtempSync(join(tmpdir(), 'esquema-'))
const propias: Record<string, string> = {}, propia = (nombre: string, texto: string) => { propias[nombre] = `receta: ${nombre}\ntitulo: ${nombre}\n${texto}` }
propia('suelta', 'pasos:\n  - { id: cola, titulo: cola, orden: "aws sqs create-queue --queue-name x", deshace: "no" }\n')
propia('de-la-cuenta', `valores:
  vpc: { titulo: vpc, tipo: recurso, de: vpc, defecto: vpc-0abc }
pasos:
  - { id: subred, usa: subred-crear, con: { vpc_id: "{vpc}", subred_nombre: una } }
  - { id: grupo, usa: grupo-crear, con: { vpc_id: "{vpc}", grupo_nombre: solo } }
  - { id: regla, usa: regla-anadir, con: { grupo_id: "{grupo_id}", protocolo: tcp, puerto: "443", origen: 0.0.0.0/0 } }
`)
propia('por-dentro', `pasos:
  - { id: vpc, usa: vpc-crear, con: { vpc_nombre: red, vpc_cidr: 10.0.0.0/16 } }
  - { id: subred, usa: subred-crear, con: { vpc_id: "{vpc_id}", subred_nombre: una } }
  - { id: grupo, usa: grupo-crear, con: { vpc_id: "{vpc_id}", grupo_nombre: web } }
  - { id: regla, usa: regla-anadir, con: { grupo_id: "{grupo_id}", protocolo: icmp, puerto: "-1", origen: 10.0.0.0/16 } }
  - { id: maquina, usa: maquina-crear, con: { subred_id: "{subred_id}", grupo_id: "{grupo_id}", maquina_nombre: m } }
`)
const { fuentes, todas } = await import('../src/catalogo')
const { decodificar } = await import('../src/decodificar')
const { formatos } = await import('../src/formato')
const { Formulario } = await import('../src/valores')
const { hogar } = await import('../src/opciones')
const { esquemaDe, pasosSinDibujo, pintarEsquema } = await import('../src/esquema')
const { avisosEsquema, esquemaDeSerie, esquemaVivo } = await import('../src/ver-esquema')
const { documento } = await import('../src/documento')

function buscar(nombre: string) {
  if (!propias[nombre]) return todas.find(r => r.receta === nombre)!
  const r = decodificar(propias[nombre], formatos.receta)
  fuentes.set(r, { ruta: `/${nombre}/receta.yaml`, declarado: nombre })
  return r
}

function con(receta: string, cambios: Record<string, string> = {}, variante = '') {
  const f = new Formulario(buscar(receta), hogar().perfil)
  f.ponerContexto('123456789012', 'us-east-1')
  if (variante) f.elegirVariante(variante)
  for (const [k, v] of Object.entries(cambios)) f.cambiar(k, v)
  return f
}

// El esquema en frases: «web < publica < red» y «web → bd · 22».
function frases(f: ReturnType<typeof con>) {
  const { cajas, uniones } = esquemaDe(f), nombres = new Map<string, string>(), sitios: string[] = [], notas = new Map<string, string[]>()
  const mirar = (c: Caja, encima: string[]) => {
    const nombre = c.suelto ? c.titulo : c.dentro ? c.titulo.replace(/^.* · /, '') : c.lineas![0]
    nombres.set(c.id, nombre)
    notas.set(nombre, c.dentro ? c.lineas ?? [] : (c.lineas ?? []).slice(1))
    if (encima.length) sitios.push([nombre, ...encima].join(' < '))
    c.dentro?.forEach(d => mirar(d, [nombre, ...encima]))
  }
  cajas.forEach(c => mirar(c, []))
  return { sitios, notas, completo: !pasosSinDibujo(f.receta).length, uniones: uniones.map(u => `${nombres.get(u.de)} → ${nombres.get(u.a)}${u.texto ? ` · ${u.texto}` : ''}`).sort() }
}

test('la red pública y privada: qué va dentro de qué y quién llega a quién', () => {
  const { sitios, uniones, notas, completo } = frases(con('red-publica-privada', { vpc_nombre: 'red', publica_nombre: 'publica', privada_nombre: 'privada', maquina_publica: 'web', maquina_privada: 'bd', grupo_publica: 'g-web', nat: 'sí', nat_nombre: 'salida', igw_nombre: 'puerta' }))
  expect(completo).toBe(true)
  expect(sitios.sort()).toEqual(['bd < privada < red', 'privada < red', 'publica < red', 'puerta < red', 'salida < publica < red', 'web < publica < red'])
  expect(uniones).toEqual(['internet → web · 80', 'mi ip → web · 22', 'privada → salida · a internet', 'publica → puerta · a internet', 'web → bd · 22, ping'])
  expect(notas.get('web')).toContain('sg g-web')
  expect(notas.get('red')).toEqual(['10.0.0.0/16'])
})

test('lo que se elige cambia el esquema', () => {
  const sin = frases(con('red-publica-privada', { maquinas: 'no', privada: 'no' }))
  expect(sin.sitios.length).toBe(2)
  expect(sin.uniones.length).toBe(1)
  expect(frases(con('red-publica-privada', { bucket: 'sí', bucket_nombre: 'cosas' })).notas.get('cosas')).toEqual(['proba.txt'])
})

test('detrás del balanceador, el grupo de auto scaling lleva la plantilla y sus reglas', () => {
  const f = { alb_nombre: 'alb', tg_nombre: 'tg', asg_nombre: 'asg', grupo_web: 'g' }
  const { uniones, notas } = frases(con('web-balanceada', f))
  for (const u of ['internet → alb · 80', 'alb → tg · 80', 'tg → asg', 'alb → asg · 80']) expect(uniones).toContain(u)
  expect(notas.get('asg')).toContain('sg g')
  // Con máquinas fijas, los destinos son ellas.
  expect(frases(con('web-balanceada', { ...f, auto_scaling: 'no', maquina_a: 'a', maquina_b: 'b' })).uniones).toEqual(expect.arrayContaining(['tg → a', 'tg → b', 'alb → a · 80', 'alb → b · 80']))
})

test('dos regiones son dos cajas, y la réplica va de una a otra', () => {
  const { sitios, uniones } = frases(con('dos-regiones', { bucket_a: 'uno', bucket_b: 'otro' }))
  expect(sitios).toContain('uno < región us-east-1')
  expect(sitios).toContain('otro < región us-west-2')
  expect(uniones).toContain('uno → otro · réplica datos/')
  expect(frases(con('web-estatica', { replicacion: 'sí', bucket_nombre: 'web', copia_nombre: 'copia' })).uniones).toContain('web → copia · réplica')
})

test('una tarea parada y vuelta a lanzar sale una vez', () => {
  const { sitios } = frases(con('fargate', { relanzar: 'sí' }))
  expect(sitios.filter(s => s.startsWith('web-') && s.includes('<')).length).toBe(1)
})

test('lo que ya estaba en la cuenta sale con el id que se dio, y un grupo sin nadie se ve solo', () => {
  const { sitios, uniones, completo } = frases(con('de-la-cuenta'))
  expect(completo).toBe(true)
  expect(sitios.sort()).toEqual(['solo < vpc-0abc', 'una < vpc-0abc'])
  expect(uniones).toEqual(['internet → solo · 443'])
})

test('una regla desde toda la vpc se dice dentro de la máquina: ya está dentro', () => {
  const { uniones, notas } = frases(con('por-dentro'))
  expect(uniones).toEqual([])
  expect(notas.get('m')).toContain('ping desde red')
})

test('una orden suelta que no dice qué monta deja el esquema incompleto', () => {
  expect(frases(con('suelta')).completo).toBe(false)
})

test('leer, el informe y la ficha enseñan el esquema de los pasos; uno a mano, solo si falta algo', () => {
  const texto = (r: ReturnType<typeof buscar>) => esquemaDeSerie(r, 72).lineas.join('\n')
  for (const r of todas) if (!r.pasos.every(p => p.calcula)) expect(texto(r), r.receta).toContain('┌ ')
  expect(texto(buscar('servidor-web'))).toContain('subred · por defecto')
  expect(documento(buscar('servidor-web')).join('\n')).toContain(texto(buscar('servidor-web')))
  expect(documento(todas.find(r => r.receta === 'coste-s3')!).join('\n')).not.toContain('┌')
  propia('a-mano', 'esquema: "\\n  a -> b"\npasos:\n  - { id: cola, orden: "aws sqs x", deshace: "no" }\n')
  propia('de-sobra', 'esquema: "\\n  a -> b"\npasos:\n  - { id: vpc, usa: vpc-crear, con: { vpc_nombre: red } }\n')
  expect(texto(buscar('a-mano'))).toBe('  a -> b')
  expect(texto(buscar('de-sobra'))).toContain('red')
  const razones = (n: string) => avisosEsquema(buscar(n)).map(a => a.razon)
  expect(razones('suelta')).toEqual(['el esquema sale incompleto: «cola» no dice qué monta (dibuja: …)'])
  expect(razones('a-mano')).toEqual([])
})

test('el esquema cambia con los valores', () => {
  const f = con('red-publica-privada', { maquina_publica: 'antes' }), ver = () => esquemaVivo(f, 76).join('\n')
  expect(ver()).toContain('antes')
  f.cambiar('maquina_publica', 'ahora')
  expect(ver()).toContain('ahora')
  expect(ver()).not.toContain('antes')
})

// Todas las de serie, con cada variante y con todo lo que se puede elegir puesto a sí.
test('las recetas de serie se dibujan enteras a 44, 76 y 120 columnas', () => {
  for (const r of todas.filter(r => !r.fuente)) {
    const casos = ['', ...Object.keys(r.variantes ?? {})].map(v => con(r.receta, {}, v)), todo = con(r.receta)
    for (const v of todo.valores) if (v.def.tipo === 'si_no') try { todo.cambiar(v.nombre, 'sí') } catch { /* no se pregunta */ }
    for (const f of [...casos, todo]) {
      expect(pasosSinDibujo(r), r.receta).toEqual([])
      for (const columnas of [44, 76, 120]) {
        const { lineas, uniones, palabras, sitios } = pintarEsquema(f, columnas), texto = lineas.join('\n')
        for (const l of lineas) expect(Bun.stringWidth(l), texto).toBeLessThanOrEqual(columnas)
        expect(texto).not.toMatch(/undefined|sin elegir|\{|…/)
        for (const u of uniones) expect(sitios.has(u.de) && sitios.has(u.a)).toBe(true)
        // Con sitio, casi todo son líneas.
        if (columnas > 44) expect(palabras.length, `${r.receta} a ${columnas}\n${texto}`).toBeLessThanOrEqual(1)
      }
    }
  }
}, 120000)
