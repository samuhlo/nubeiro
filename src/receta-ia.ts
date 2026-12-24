// =============================================================================
// [FLOW] RECETA NUEVA CON LA IA
// Le pide a la ia la receta que monta lo descrito, con el formato y las piezas delante,
// y la pasa por el validador. Si sale con errores, o sin esquema ni explicación, se la
// devuelve una vez. Queda de borrador y no lanza nada (ADR 0007).
// =============================================================================

import { rmSync } from 'node:fs'
import { join } from 'node:path'
import formato from '../docs/design/recetas.md' with { type: 'text' }
import { completa, ficherosDe } from './adjuntos'
import { clasesCatalogo, ejecutable, nombreProveedor, piezas, soloCalcula, todas, type Pieza } from './catalogo'
import { prepararHogar } from './configuracion'
import { archivo, listar } from './contextos'
import { clavesDe } from './decodificar'
import { bloqueYAML } from './enunciado'
import { ErrorOpcion } from './error-opcion'
import type { Eleccion } from './motores'
import { hogar } from './opciones'
import { contar } from './plano'
import { preguntar, seguida, type Prefs } from './preguntar'
import { avisosDe, escribirReceta, plantillaDe, sitioNuevo } from './propias'
import type { Aviso } from './validar'

export interface Escrita {
  ruta: string
  corregida: boolean            // se le devolvió una vez con lo que estaba mal o faltaba
  avisos: Aviso[]
  faltas: string[]              // lo que explica la receta y se quedó sin poner; vale sin ello
}

export async function crearConIA(nombre: string, descripcion: string, leerPrefs: () => Prefs, eleccion: Eleccion, señal?: AbortSignal): Promise<Escrita> {
  const dir = sitioNuevo(nombre), ruta = join(dir, 'receta.yaml')
  if (!descripcion.trim()) throw new ErrorOpcion('FALTA_TEXTO', 'di qué tiene que montar: un enunciado o una descripción', '', 2)
  const prefs = leerPrefs(), peticion = await escribirPeticion(nombre, descripcion)
  const escribir = (respuesta: string) => {
    // GUARD -> La receta se llama como se pidió, diga lo que diga la ia.
    const cuerpo = bloqueYAML(respuesta).replace(/^\n+/, ''), suyo = /^receta:[^\n]*$/gm, titular = `receta: ${nombre}`
    escribirReceta(ruta, (suyo.test(cuerpo) ? cuerpo.replace(suyo, titular) : `${titular}\n${cuerpo}`).replace(/\n+$/, '') + '\n')
    return { avisos: avisosDe(nombre), ...faltasDe(nombre) }
  }
  const respuesta = await preguntar(peticion, prefs, eleccion, señal)
  let queda = escribir(respuesta), corregida = false
  // Lo pedido queda junto a la receta: dice de dónde salió.
  escribirReceta(join(dir, 'enunciado.txt'), descripcion.replace(/\n+$/, '') + '\n')
  const errores = queda.avisos.filter(a => !a.leve)
  if (errores.length || queda.faltas.length) {
    const queja = [...errores.map(a => `línea ${a.linea}: ${a.razon}`), ...queda.paraLaIA].map(l => `- ${l}\n`).join('')
    const otra = await preguntar(`${peticion}\n# Tu respuesta anterior\n${respuesta}\n\n# Lo que el validador de nubeiro ha encontrado en ella\n${queja}Devuelve el archivo entero otra vez, corregido.\n`, prefs, eleccion, señal).catch(() => undefined)
    // GUARD -> Quien dejó de esperar no quiere lo que quedó de la primera vuelta: sin
    // esto, volver a pedirla diría que ya existe.
    if (señal?.aborted) {
      rmSync(dir, { recursive: true, force: true })
      throw new ErrorOpcion('CANCELADO', 'se dejó de esperar a la ia', '', 1)
    }
    if (otra !== undefined) { queda = escribir(otra); corregida = true }
  }
  return { ruta, corregida, avisos: queda.avisos, faltas: queda.faltas }
}

// Lo que hace que una receta se explique sola, dicho corto para quien la pidió y con
// detalle para que la ia lo ponga.
function faltasDe(nombre: string) {
  const faltas: string[] = [], paraLaIA: string[] = [], r = ejecutable(nombre)
  if (!r) return { faltas, paraLaIA }
  if (!r.describe?.trim()) {
    faltas.push('su «describe»')
    paraLaIA.push('no tiene «describe»: qué monta y cuándo se usa, en dos o tres frases')
  }
  if (!r.esquema?.trim() && !soloCalcula(r as Parameters<typeof soloCalcula>[0])) {
    faltas.push('su esquema')
    paraLaIA.push('no tiene «esquema»: el dibujo en texto de lo que monta, de 44 columnas como mucho, con «esquema: |2»')
  }
  const sin = r.pasos.filter(p => !p.explica?.trim())
  if (sin.length) faltas.push('el «explica» de ' + contar(sin.length, 'paso'))
  return { faltas, paraLaIA: [...paraLaIA, ...sin.map(p => `el paso «${p.id ?? ''}» no lleva «explica»: qué es y por qué se hace`)] }
}

// -----------------------------------------------------------------------------
// LO QUE SE LE PIDE
// -----------------------------------------------------------------------------

// MOTIVO -> Varias frases vienen de recetas que salieron mal: montaban en Fargate lo que
// el enunciado pedía en EC2, pedían llenar una carpeta que tenía que existir antes de
// abrir el formulario, o funcionaban sin explicar nada.
const encargo = 'Escribe una receta de nubeiro, una herramienta que monta infraestructura en la nube lanzando AWS CLI. '
  + 'Una receta es un archivo YAML con los pasos de una práctica entera. Sigue el formato de abajo al pie de la letra: las claves que no existen son un error. '
  + 'Usa las piezas del catálogo («usa:» y «con:») siempre que haya una para lo que toca; una orden de aws escrita a mano, solo para lo que ninguna pieza hace, con su «existe», su «guarda» y su «deshace». '
  + 'Una pieza vale si hace lo que pide el enunciado: lee qué hace y qué valores admite antes de usarla. '
  + 'Una variante distinta de lo pedido (Fargate donde se pide EC2, otro motor, otro tipo de recurso) no vale: si ninguna pieza hace exactamente lo pedido, escribe la orden a mano. '
  + 'El título y el «explica» de cada paso cuentan lo que el paso hace de verdad, no lo que dice el enunciado. '
  + 'Si el enunciado trae ficheros en un adjunto (un .zip) o manda escribirlos en una carpeta del equipo, declara esa carpeta con «tipo: carpeta» y «crea: sí», '
  + 'y pon un primer paso «manual» que diga qué ficheros copiar en ella, con «sugiere:» la orden que lo hace (por ejemplo «unzip {zip} -d {proyecto}», con el .zip como otro valor). '
  + 'Lo que el enunciado pide y la receta no puede hacer (algo de la consola, una captura), dilo en un paso «manual» o en una comprobación «manual»; no lo des por hecho. '
  + 'La receta se explica sola: lleva «describe» (qué monta y cuándo se usa, en dos o tres frases), «resumen», «servicios» y «esquema», '
  + 'el dibujo en texto de lo que monta, con sus cajas y quién habla con quién, de 44 columnas como mucho y escrito con «esquema: |2». '
  + 'Cada paso lleva «explica»: qué es y por qué se hace. Todo valor lleva «defecto». Escribe en castellano. '
  + 'Devuelve solo el archivo, dentro de un bloque ```yaml, sin nada más.\n\n'

async function escribirPeticion(nombre: string, descripcion: string) {
  const ejemplo = todas.find(r => r.receta === 'bucket'), leida = ejemplo && ficherosDe(ejemplo)
  return `${encargo}# La receta se llama\n${nombre}\n\n# Qué tiene que montar\n${descripcion}\n\n${await dondeSeLanza()}`
    + '# Piezas del catálogo (nombre · título; qué hace; los valores que recibe en «con», cada uno con su tipo, sus opciones y su defecto; lo que guarda)\n'
    + piezas.map(piezaParaIA).join('') + `\n# Plantilla de una receta\n${plantillaDe(nombre)}\n`
    + (leida ? `\n# Una receta de ejemplo\n${leida.junto.get('receta.yaml')}\n` : '') + `\n# El formato\n${formato}\n`
}

function piezaParaIA(pieza: Pieza) {
  const p = completa(pieza), hace = seguida(p.describe)
  const valores = clavesDe(p.valores).map(k => {
    const { tipo = '', de, defecto, cuando } = p.valores![k], texto = (d?: string | string[]) => Array.isArray(d) ? d.join(', ') : d ?? ''
    const suyo = de?.length ? `${tipo}: ${texto(de)}` : tipo, partes = [suyo, Array.isArray(defecto) || defecto ? `defecto ${texto(defecto)}` : '', cuando ? `solo si ${cuando}` : ''].filter(Boolean)
    return partes.length ? `${k} (${partes.join(' · ')})` : k
  })
  const guarda = new Set(p.pasos.flatMap(p => [...clavesDe(p.guarda), ...clavesDe(p.guarda_si_existe)]))
  return `- ${pieza.pieza} · ${p.titulo ?? ''}\n${hace && `  qué hace: ${hace}\n`}  con: ${valores.join(', ')}\n  guarda: ${[...guarda].join(', ')}\n`
}

// Para qué cuenta escribe: la clase del contexto actual y sus límites.
// MOTIVO -> Un enunciado manda crear un rol y en un Learner Lab no se puede: sin esto la
// receta lo pedía a mano y no había forma de hacerlo.
async function dondeSeLanza() {
  try {
    prepararHogar()
    const { actual } = await listar(archivo(), hogar().perfil.region ?? '')
    const limites = actual?.proveedor === nombreProveedor ? seguida(clasesCatalogo[actual.clase]?.limites) : ''
    if (!actual || !limites) return ''
    return `# Dónde se va a lanzar\nUna cuenta de clase «${actual.clase}», en la región ${actual.region}. ${limites}\n`
      + 'La receta tiene que poder lanzarse ahí. Donde el enunciado pide algo que esa cuenta no deja (crear un rol, otra región), usa lo que la cuenta trae '
      + 'y dilo en el «explica» del paso: qué pedía el enunciado y qué se usa en su lugar. La región y el perfil no se escriben en la receta: son los del contexto.\n\n'
  } catch { return '' }
}
