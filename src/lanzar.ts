interface Peticion {
  args: string[]
  entrada?: string
  entorno?: Record<string, string>
}

export async function lanzar({ args, entorno, entrada }: Peticion, señal?: AbortSignal) {
  if (!args.length) throw new Error('petición sin programa')
  señal?.throwIfAborted()
  const proceso = Bun.spawn(args, {
    env: { ...process.env, ...entorno },
    stdin: entrada === undefined ? 'ignore' : Buffer.from(entrada),
    stdout: 'pipe',
    stderr: 'pipe',
  })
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
