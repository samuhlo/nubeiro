interface Peticion {
  args: string[]
  entrada?: string
  entorno?: Record<string, string>
}

export class ProgramaAusente extends Error {}

export function abrir<T>(programa: string, iniciar: () => T) {
  try { return iniciar() }
  catch (e) {
    if ((e as NodeJS.ErrnoException).code !== 'ENOENT') throw e
    throw new ProgramaAusente(`${programa}: programa no encontrado`)
  }
}

export async function lanzar({ args, entorno, entrada }: Peticion, señal?: AbortSignal) {
  if (!args.length) throw new Error('petición sin programa')
  señal?.throwIfAborted()
  const proceso = abrir(args[0], () => Bun.spawn(args, {
    env: { ...process.env, ...entorno },
    stdin: entrada === undefined ? 'ignore' : Buffer.from(entrada),
    stdout: 'pipe',
    stderr: 'pipe',
  }))
  const cancelar = () => proceso.kill('SIGKILL')
  señal?.addEventListener('abort', cancelar, { once: true })
  try {
    const [codigo, salida, error] = await Promise.all([
      proceso.exited,
      new Response(proceso.stdout).text(),
      new Response(proceso.stderr).text(),
    ])
    return { codigo: proceso.signalCode ? -1 : codigo, salida, error }
  } finally {
    señal?.removeEventListener('abort', cancelar)
  }
}
