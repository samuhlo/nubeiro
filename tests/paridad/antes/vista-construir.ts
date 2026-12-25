// Go no tiene la vista 018: ocupa el sitio de src/vista-construir.ts en el ejecutable que se
// compara con la referencia, para que «receta nueva» y la lista de recetas ofrezcan lo de
// entonces. La vista se prueba en tests/construir.test.ts.

export const ofrecer = { maneras: [] as string[][], ficha: [] as string[], cuantas: 'dos', tecla: '' }

export class VistaConstruir {
  static nueva(_nombre: string, _alGuardar: (nombre: string) => void): never { throw new Error('no está') }
  static abrir(_nombre: string, _alGuardar: (nombre: string) => void): never { throw new Error('no está') }
}
