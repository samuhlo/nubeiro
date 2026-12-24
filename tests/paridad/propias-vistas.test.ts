import { expect, test } from 'bun:test'
import { abrir, conducir, type Escena } from './conducir'

// Las recetas propias desde la pantalla, en las dos versiones: crear a mano y con la ia
// (vista 016), editar, fijar y quitar. El editor y la ia son de mentira.

type Casa = ReturnType<typeof abrir>
const programas = {
  nvim: '#!/bin/sh\necho "nvim $*" >> "$AWS_FALSO_DIR/ordenes.log"\n[ ! -e "$AWS_FALSO_DIR/rompe" ] || echo "nada: x" >> "$1"\n',
  nein: `#!/bin/sh
while IFS= read -r l; do :; done
[ ! -e "$AWS_FALSO_DIR/lenta" ] || while [ ! -e "$AWS_FALSO_DIR/ya" ]; do :; done
if [ -e "$AWS_FALSO_DIR/falla" ]; then echo "se rompió" >&2; exit 3; fi
if [ -e "$AWS_FALSO_DIR/rota" ]; then echo "pasos: ["; exit 0; fi
echo 'titulo: una red
grupo: redes
servicios: [vpc]
describe: Una vpc sola.
esquema: vpc
pasos: [{ id: a, titulo: a, explica: algo, orden: aws x y, deshace: "no" }]'
`,
}
const mia = (nombre: string) => ({ [`aws/borradores/${nombre}/receta.yaml`]: `receta: ${nombre}\ntitulo: receta ${nombre}\ngrupo: redes\npasos: [{ id: a, titulo: a, orden: aws x y, deshace: "no" }]\n` })
const suyas = (c: Casa) => ['recetas/mia', 'borradores/mia', 'borradores/otra', 'recetas/red-publica-privada'].map(d => c.leer('aws/' + d))
const recorrer = (escena: Partial<Escena> & { teclas: string }, igual = true) => conducir({ vista: 'recetas', conAws: true, tamaño: [120, 40], programas, ...escena }, (go, ts) => {
  if (igual) expect(suyas(ts)).toEqual(suyas(go))
})
const conIA = { 'preferencias.yaml': 'ia: { motor: claude }\n' }

for (const tamaño of [[120, 40], [80, 24], [56, 40]] as [number, number][]) {
  test(`a mano, editar, fijar y quitar, en ${tamaño.join('x')}`, async () => {
    const vistas = await recorrer({ tamaño, archivos: mia('otra'), teclas: 'g l e d F Enter Escape n j Enter m I Enter BSpace Escape Enter i a ~Enter e d x d Enter k F e d x @rompe e F e Escape' })
    for (const texto of ['nombre: m', 'quitar «mia»: se borra']) expect(vistas.join('\n')).toContain(texto)
  }, 240_000)

  test(`con la ia, en ${tamaño.join('x')}`, async () => {
    const vistas = await recorrer({ tamaño, archivos: conIA, teclas: 'n Enter m i a Enter Enter %Práctica_7||Monta_una_cola_SQS_con_su_cola_de_errores_y_un_tema_que_avise_a_quien_toque_de_lo_que_pasa|y_nada x Enter Escape Enter C-u %una_vpc @falla Enter ~Enter Escape Escape Escape' })
    expect(vistas.join('\n')).toContain('│ y nada')
    await recorrer({ tamaño, archivos: conIA, teclas: 'n Enter m i a Enter %una_vpc Enter ~Enter j Escape' })
  }, 240_000)
}

test('dejar de esperar, y lo que no se lee', async () => {
  await recorrer({ archivos: conIA, teclas: '@lenta n Enter m i a Enter %una_vpc Enter Enter j Escape @ya' })
  await recorrer({ archivos: conIA, teclas: '@rota n Enter m i a Enter %una_vpc Enter ~Enter x r ~x d Enter ~x Escape n' })
}, 240_000)

test('sin editor y al leer', async () => {
  await recorrer({ programas: { nein: programas.nein }, teclas: '~e n j Enter m i a Enter Escape ~Escape' })
  await recorrer({ archivos: mia('mia'), teclas: 'l e @rompe e Escape' })
  await recorrer({ vista: 'calculadora', teclas: 'e d F d Enter n' })
}, 240_000)

test('una pieza se edita desde acciones', async () => {
  const ts = abrir('nubeiro-ts', { vista: 'acciones', conAws: true, tamaño: [120, 40], programas, teclas: '' })
  try {
    const hasta = async (texto: string) => { for (const fin = Date.now() + 10_000; !ts.ver().includes(texto) && Date.now() < fin;) await Bun.sleep(30) }
    await hasta('ACCIONES')
    for (const t of ['f', 'c', 'r', 'e', 'a', 'r', ' ', 'u', 'n', 'a', ' ', 'v', 'p', 'c', 'Enter', 'e']) { ts.pulsar(t); await Bun.sleep(60) }
    await hasta('sin errores')
    expect(ts.ver()).toMatch(/copia propia en .*piezas\/vpc-crear.yaml; gana a la de serie · «vpc-crear»: sin errores/)
    expect(ts.ordenes()).toMatch(/nvim .*\/aws\/piezas\/vpc-crear.yaml/)
  } finally { ts.cerrar() }
}, 240_000)
