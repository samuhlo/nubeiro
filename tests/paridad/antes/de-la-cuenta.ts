// En Go no se elige de la cuenta al rellenar los valores: ocupa el sitio de
// src/de-la-cuenta.ts en el ejecutable que se compara con la referencia. Se prueba en
// tests/construir.test.ts.

export const teclaCuenta = ''
export const tipoElegible = (_valor: string, _def: unknown): string | undefined => undefined
export const recursosDe = async (_t: unknown, _tipo: string): Promise<{ id: string; nombre: string; texto: string }[]> => []
