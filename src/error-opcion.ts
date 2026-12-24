export class ErrorOpcion extends Error {
  constructor(readonly codigo: string, razon: string, readonly detalle: string, readonly salida = 2) {
    super(razon)
  }
}
