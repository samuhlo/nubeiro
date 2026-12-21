import { lanzar } from '../../src/lanzar'

const directorio = process.env.AWS_FALSO_DIR
if (!directorio) throw new Error('Falta el hogar de prueba AWS_FALSO_DIR')
const resultado = await lanzar({
  args: [`${directorio}/aws`, 'sts', 'get-caller-identity'],
})
if (resultado.codigo !== 0 || resultado.error || JSON.parse(resultado.salida).Account !== '471200008830') {
  throw new Error('La consulta al AWS falso no devolvió la cuenta de prueba')
}
