// =============================================================================
// [CHECK] EL CATÁLOGO CONTRA EL AWS CLI INSTALADO
// Cada orden «aws …» del catálogo contra los modelos que trae AWS CLI (botocore/data):
// que la operación exista, que cada opción sea un parámetro suyo y que no falte ninguno
// obligatorio. Sin red. Sale con 3 si no encuentra los modelos.
// =============================================================================

import { existsSync, globSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { listas, piezas, recursos, tarifas, todas, type Paso } from '../src/catalogo'
import { partir } from '../src/orden'
import proveedor from '../catalogo/aws/proveedor.yaml'

const raiz = process.env.NUBEIRO_BOTOCORE || globSync('/usr/lib/python3*/site-packages/awscli/botocore/data')[0]
if (!raiz) process.exit(3)

// CreateVpc → create-vpc, como hace botocore, que trata «ARNs» como una palabra.
const guiones = (s: string) => s.replaceAll('ARNs', 'Arns').replace(/([a-z0-9])([A-Z])|([A-Z]+)([A-Z][a-z])/g, (_, a, b, c, d) => a ? `${a}-${b}` : `${c}-${d}`).toLowerCase()

interface Forma { required?: string[]; members?: Record<string, { idempotencyToken?: boolean }> }
interface Servicio { ordenes: Map<string, string>; formas: Record<string, Forma>; esperas: Set<string> }
const servicios = new Map<string, Servicio | undefined>()

function leerServicio(nombre: string): Servicio | undefined {
  const ruta = globSync(join(raiz, nombre === 's3api' ? 's3' : nombre, '*', 'service-2.json')).sort().at(-1)
  if (!ruta) return
  const m = JSON.parse(readFileSync(ruta, 'utf8')), esperas = join(dirname(ruta), 'waiters-2.json')
  return {
    ordenes: new Map(Object.entries<{ input?: { shape: string } }>(m.operations).map(([op, o]) => [guiones(op), o.input?.shape ?? ''])), formas: m.shapes,
    esperas: new Set(existsSync(esperas) ? Object.keys(JSON.parse(readFileSync(esperas, 'utf8')).waiters).map(guiones) : []),
  }
}

const globales = ['--profile', '--region', '--output', '--query', '--no-cli-pager', '--endpoint-url', '--no-paginate', '--max-items', '--page-size', '--starting-token', '--cli-input-json']
// Opciones que AWS CLI añade a una operación y no están en el modelo: las reglas de un
// grupo de seguridad (secgroupsimplify.py), el sentido de una regla de nacl, la clave para
// descifrar la contraseña de windows y lo que se añade a run-instances.
const deGrupo = ['--protocol', '--port', '--cidr', '--source-group', '--group-owner']
const personalizadas: Record<string, string[]> = {
  ...Object.fromEntries(['authorize', 'revoke'].flatMap(v => ['ingress', 'egress'].map(s => [`ec2 ${v}-security-group-${s}`, deGrupo]))),
  ...Object.fromEntries(['create', 'delete', 'replace'].map(v => [`ec2 ${v}-network-acl-entry`, ['--ingress']])),
  'ec2 get-password-data': ['--priv-launch-key'], 'sns subscribe': ['--notification-endpoint'],
  'ec2 run-instances': ['--count', '--associate-public-ip-address', '--no-associate-public-ip-address', '--secondary-private-ip-addresses', '--secondary-private-ip-address-count'],
}
// Obligatorias que AWS CLI rellena solo, y lo que no sale del modelo.
const rellena = ['ec2 run-instances --min-count', 'ec2 run-instances --max-count']
const aMano = ['s3', 'configure', 'sso', 'ecr get-login-password', 'ssm start-session']

const malas = new Set<string>()
let miradas = 0

function revisar(donde: string, linea: unknown) {
  const texto = String(linea ?? '').trim().replace(/\s+/g, ' ')
  if (!texto.startsWith('aws ')) return
  const [, svc, op, ...opciones] = partir(texto), orden = `${svc} ${op}`, mal = (razon: string) => malas.add(`${donde}: ${razon}`)
  if (!op || aMano.includes(svc) || aMano.includes(orden)) return
  miradas++
  if (!servicios.has(svc)) servicios.set(svc, leerServicio(svc))
  const s = servicios.get(svc)
  if (!s) return mal(`no hay ningún servicio «${svc}» en AWS CLI: ${texto}`)
  if (op === 'wait') return s.esperas.has(opciones[0]) ? undefined : mal(`«${svc} wait» no tiene la espera «${opciones[0]}»`)
  if (!s.ordenes.has(op)) return mal(`«aws ${svc}» no tiene la operación «${op}»`)
  const { members = {}, required = [] } = s.formas[s.ordenes.get(op)!] ?? {}
  const suyas = new Set([...globales, ...personalizadas[orden] ?? [], ...Object.keys(members).flatMap(k => [`--${guiones(k)}`, `--no-${guiones(k)}`])])
  const puestas = new Set(opciones.filter(a => a.startsWith('--')).map(a => a.split('=')[0]))
  for (const a of puestas) if (!suyas.has(a)) mal(`«aws ${orden}» no tiene la opción «${a}»`)
  // «--ingress» es el no de «--egress».
  if (puestas.has('--ingress')) puestas.add('--egress')
  if (puestas.has('--cli-input-json')) return
  for (const r of required) {
    const a = `--${guiones(r)}`
    if (!members[r]?.idempotencyToken && !puestas.has(a) && !rellena.includes(`${orden} ${a}`)) mal(`«aws ${orden}» necesita «${a}»`)
  }
}

const lineas = (dato: Paso['deshace']) => [dato].flat().map(d => typeof d === 'object' ? d.orden : d)
for (const [nombre, r] of [...todas.map(r => [r.receta, r] as const), ...piezas.map(p => [p.pieza, p] as const)]) {
  for (const p of r.pasos) {
    // Con todas sus opciones puestas: cada una tiene que valer.
    for (const l of [p.existe, p.entrada, [p.orden, ...Object.values(p.opciones ?? {})].join(' '), ...lineas(p.espera), ...lineas(p.deshace)]) revisar(`${nombre} · paso ${p.id}`, l)
  }
  for (const c of r.comprobaciones ?? []) revisar(`${nombre} · comprobación ${c.titulo}`, c.orden)
}
for (const r of recursos) for (const l of [r.lista?.orden, r.ver?.orden, r.etiquetar, r.desetiquetar, ...[r.borrar].flat()]) revisar(r.recurso, l)
for (const l of listas) revisar(l.lista, (l as { orden?: string }).orden)
for (const t of tarifas) revisar(t.tarifa, (t as { actualiza?: { orden?: string } }).actualiza?.orden)
revisar('proveedor.yaml', proveedor.quien_soy.orden)

for (const m of malas) console.error(m)
if (malas.size) process.exit(1)
console.log(`${miradas} órdenes`)
