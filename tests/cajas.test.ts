import { expect, test } from 'bun:test'
import { activarColor } from '../src/color'
import { dibujar, type Caja, type Union } from '../src/cajas'

const caja = (id: string, ...dentro: Caja[]): Caja => ({ id, titulo: 'ec2', lineas: [id], ...dentro.length ? { titulo: `red ${id}`, lineas: [], dentro } : {} })
const suelto = (id: string): Caja => ({ id, titulo: id, suelto: true })

// Sigue en el dibujo cada flecha hacia atrás, como lo haría quien lo lee, y dice qué une.
// Se guía solo por los caracteres: los sitios de las cajas dicen dónde empieza y acaba.
function flechas({ lineas: todas, sitios, palabras }: ReturnType<typeof dibujar>) {
  // Las frases van debajo, tras una línea en blanco, y no son del dibujo.
  const lineas = palabras.length ? todas.slice(0, todas.lastIndexOf('')) : todas
  const en = (x: number, y: number) => [...lineas[y] ?? ''][x] ?? ' ', vistas: string[] = []
  const mover = { '▲': [0, 1], '▼': [0, -1], '►': [-1, 0], '◄': [1, 0] } as Record<string, [number, number]>
  // La más pequeña que toca ese punto por fuera.
  const junto = (x: number, y: number) => [...sitios].filter(([, s]) => x >= s.x && x < s.x + s.ancho && y >= s.y && y < s.y + s.alto).sort(([, a], [, b]) => a.ancho * a.alto - b.ancho * b.alto)[0]?.[0]
  for (let y = 0; y < lineas.length; y++) for (const [x0, c] of [...lineas[y]].entries()) {
    if (!mover[c]) continue
    let [dx, dy] = mover[c], x = x0, yy = y
    const a = junto(x - dx, y - dy)
    for (let pasos = 0; ; pasos++) {
      expect(pasos, `la flecha de ${x0},${y} no llega a ningún sitio\n${lineas.join('\n')}`).toBeLessThan(2000)
      const [nx, ny] = [x + dx, yy + dy], s = en(nx, ny)
      if (s === '┐' || s === '┌' || s === '└' || s === '┘') {
        // Una esquina que no abre hacia aquí es de una caja.
        const abre = { '┐': [[-1, 0], [0, 1]], '┌': [[1, 0], [0, 1]], '└': [[1, 0], [0, -1]], '┘': [[-1, 0], [0, -1]] }[s]!
        const viene = abre.findIndex(([ax, ay]) => ax === -dx && ay === -dy)
        if (viene < 0) { vistas.push(`${junto(nx, ny)}>${a}`); break }
        ;[dx, dy] = abre[1 - viene] as [number, number]
      } else if (dy && s === '─' || dx && s === '│' || s === ' ' && en(nx + dx, ny + dy) !== '─' && !/[\w,]/.test(en(nx + dx, ny + dy)) || !!junto(nx, ny) && [...sitios.values()].some(z => z.suelto && ny === z.y && nx >= z.x && nx < z.x + z.ancho)) { vistas.push(`${junto(nx, ny)}>${a}`); break }
      ;[x, yy] = [nx, ny]
    }
  }
  return vistas.sort()
}

const pares = (us: Union[]) => us.map(u => `${u.de}>${u.a}`).sort()

test('una caja dentro de otra, y una línea con su rótulo', () => {
  const d = dibujar([suelto('internet'), caja('vpc', caja('web'))], [{ de: 'internet', a: 'web', texto: '80' }], 44)
  expect(d.palabras).toEqual([])
  expect(flechas(d)).toEqual(['internet>web'])
  const texto = d.lineas.join('\n')
  expect(texto).toContain('┌ red vpc ')
  expect(texto).toContain('┌ ec2 ')
  expect(texto).toMatch(/\b80\b/)
  const [fuera, dentro] = [d.sitios.get('vpc')!, d.sitios.get('web')!]
  expect(dentro.x > fuera.x && dentro.y > fuera.y && dentro.x + dentro.ancho < fuera.x + fuera.ancho && dentro.y + dentro.alto < fuera.y + fuera.alto).toBe(true)
})

test('un texto que no cabe se parte, no se corta', () => {
  const nombre = 'un-nombre-larguisimo-que-no-cabe-de-ninguna-manera-en-treinta-columnas'
  const d = dibujar([caja('vpc', { id: 'web', titulo: 'ec2', lineas: [nombre, 'sg con varias palabras seguidas'] })], [], 30)
  for (const l of d.lineas) expect(Bun.stringWidth(l)).toBeLessThanOrEqual(30)
  expect(d.lineas.join('').replace(/[│┌┐└┘─\s]/g, '')).toContain(nombre)
})

test('lo que no se puede dibujar como línea se dice con palabras', () => {
  // Una caja y otra que está dentro de ella: no hay línea que las una.
  const d = dibujar([caja('vpc', caja('web'))], [{ de: 'vpc', a: 'web', texto: '443' }], 44)
  expect(d.palabras).toEqual(['red vpc ──► web · 443'])
  expect(d.lineas.join('\n')).toContain('red vpc ──► web · 443')
})

// Más líneas de las que admiten los bordes de una caja pequeña, y un rótulo más largo que
// cualquier tramo.
test('en un dibujo lleno, lo que no cabe sigue estando, con palabras', () => {
  const otras = Array.from({ length: 24 }, (_, i) => caja(`m${i}`)), us = otras.map(o => ({ de: o.id, a: 'bd', texto: '' }))
  const d = dibujar([...otras, caja('bd')], us, 44)
  expect(d.palabras.length).toBeGreaterThan(0)
  expect([...flechas(d), ...d.palabras.map(p => p.replace(' ──► ', '>'))].sort()).toEqual(pares(us))
  const largo = 'tcp de todos los puertos entre el mil y el dos mil', l = dibujar([caja('web'), caja('bd')], [{ de: 'web', a: 'bd', texto: largo }], 40)
  expect(flechas(l)).toEqual(['web>bd'])
  expect(l.lineas.join(' ').replace(/\s+/g, ' ')).toContain(largo)
})

test('van en el orden dado, aunque se apunten la una a la otra, y sin márgenes vacíos', () => {
  const d = dibujar([caja('publica', caja('web'), caja('nat')), caja('privada', caja('bd'))], [{ de: 'web', a: 'bd' }, { de: 'privada', a: 'nat' }], 44)
  const [a, b] = [d.sitios.get('publica')!, d.sitios.get('privada')!]
  expect(a.y < b.y || a.x < b.x).toBe(true)
  expect(d.lineas[0].trim()).not.toBe('')
  expect(Math.min(...d.lineas.filter(Boolean).map(l => l.search(/\S/)))).toBe(0)
  expect([...d.lineas[a.y]].slice(a.x, a.x + 5).join('')).toBe('┌ red')
})

test('con pocas filas, aprieta sin quitar nada', () => {
  const cajas = [suelto('internet'), caja('vpc', caja('publica', caja('web')), caja('privada', caja('bd')))], us = [{ de: 'internet', a: 'web', texto: '80' }, { de: 'web', a: 'bd', texto: '3306' }]
  const [largo, corto] = [Infinity, 12].map(alto => dibujar(cajas, us, 44, { alto }))
  expect(corto.lineas.length).toBeLessThan(largo.lineas.length)
  expect(flechas(corto)).toEqual(flechas(largo))
})

test('una unión con algo que no está falla: es un error de quien llama', () => {
  expect(() => dibujar([caja('web')], [{ de: 'web', a: 'nada' }], 44)).toThrow('nada')
})

test('con color sale el mismo dibujo, y lo señalado en amarillo', () => {
  const { NO_COLOR, TERM } = process.env
  delete process.env.NO_COLOR
  process.env.TERM = 'xterm-256color'
  activarColor()
  const cajas = [suelto('internet'), caja('red', caja('web'), caja('bd'))], us = [{ de: 'internet', a: 'web', texto: '80' }, { de: 'web', a: 'bd', texto: '3306' }]
  const llano = dibujar(cajas, us, 44).lineas, conColor = dibujar(cajas, us, 44, { color: true, señalada: 'bd' }).lineas
  process.env.NO_COLOR = '1'
  activarColor()
  Object.assign(process.env, { TERM })
  if (NO_COLOR === undefined) delete process.env.NO_COLOR
  expect(llano.join('')).not.toContain('\x1b')
  expect(conColor.map(l => Bun.stripANSI(l))).toEqual(llano)
  const amarillas = conColor.flatMap(l => [...l.matchAll(/\x1b\[38;2;255;202;64m(.*?)\x1b\[39m/g)].map(m => m[1])).join(' ')
  expect(amarillas).toContain('bd')
  expect(amarillas).not.toContain('web')
})

// Montajes al azar, con semilla fija: nada se pierde y nada se sale del ancho.
test('en montajes al azar, cada unión sale una vez: como línea o con palabras', () => {
  let semilla = 7, perdidas = 0, total = 0
  const azar = (n: number) => (semilla = (semilla * 1103515245 + 12345) & 0x7fffffff) % n
  for (let caso = 0; caso < 120; caso++) {
    const hojas: string[] = [], raices: Caja[] = [suelto('internet')]
    hojas.push('internet')
    for (let v = 0; v <= azar(2); v++) {
      const subredes = Array.from({ length: 1 + azar(3) }, (_, s) => caja(`v${v}s${s}`, ...Array.from({ length: 1 + azar(3) }, (_, m) => { hojas.push(`v${v}s${s}m${m}`); return caja(`v${v}s${s}m${m}`) })))
      raices.push(caja(`v${v}`, ...subredes))
    }
    const uniones = new Map<string, Union>()
    for (let i = 0; i < 1 + azar(6); i++) {
      const de = hojas[azar(hojas.length)], a = hojas.slice(1)[azar(hojas.length - 1)]
      if (de !== a) uniones.set(`${de}>${a}`, { de, a, texto: ['', '22', '80, 443', '3306'][azar(4)] })
    }
    const us = [...uniones.values()], ancho = [44, 76, 120][caso % 3], d = dibujar(raices, us, ancho), texto = d.lineas.join('\n')
    for (const l of d.lineas) expect(Bun.stringWidth(l), texto).toBeLessThanOrEqual(ancho)
    for (const h of hojas) expect(texto).toContain(h)
    const enPalabras = us.filter(u => d.palabras.some(p => p.startsWith(`${u.de} ──► ${u.a}`)) && !flechas(d).includes(`${u.de}>${u.a}`))
    expect([...flechas(d), ...pares(enPalabras)].sort(), texto).toEqual(pares(us))
    for (const u of us) if (u.texto) expect(texto, `falta el rótulo ${u.texto}`).toContain(u.texto)
    perdidas += enPalabras.length; total += us.length
  }
  // Con palabras, solo de vez en cuando: si no, no es un esquema.
  expect(perdidas / total).toBeLessThan(0.05)
}, 60000)
