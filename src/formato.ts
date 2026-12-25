// =============================================================================
// [DATA] FORMATO DE LOS ARCHIVOS
// Qué claves lleva cada archivo, del catálogo o de configuración, y de qué tipo
// es cada una. Lo explican docs/design/recetas.md, motores.md y emulador.md.
// =============================================================================

import { apartarEs, conLinea, cuando, dato, decimal, dibuja, duracion, entero, espera, forma, leerPreguntas, etiquetas, fecha, libre, lista, mapa, ordenado, ordenes, siempre, siNo, texto, textos, textosSiempre, variante } from './decodificar'

const listaTextos = lista(texto)

const valor = conLinea('Valor', {
  ...textos('titulo tipo cuando dentro_de explica distintas'), defecto: dato, avanzado: siNo, de: dato, sin_solape: dato, crea: siNo,
})

const paso = conLinea('Paso', {
  ...textosSiempre('id'), ...textos('titulo explica region repite existe orden manual sugiere entrada consola usa'), cuando, dibuja,
  guarda_si_existe: ordenado(texto), opciones: ordenado(texto), etiquetas: ordenado(texto), guarda: ordenado(texto),
  espera, deshace: ordenes, con: ordenado(dato),
  calcula: forma('Calcula', {
    ...textosSiempre('tarifa escenarios'), cuenta_por_grupo: texto, lineas: lista(forma('LineaCalculo', { ...textosSiempre('concepto'), ...textos('grupo region cantidad'), cuando: dato })),
  }),
  si_falla: mapa(forma('Arreglo', textos('cambia dice'))),
  guarda_en_fichero: forma('GuardaFichero', textos('ruta extrae')),
}, leerPreguntas)

const comprobacion = conLinea('Comprobacion', {
  ...textosSiempre('titulo'), ...textos('orden region extrae contiene manual usa variante pista'), con: ordenado(dato), cuando,
  total: forma('TotalCalculo', textosSiempre('grupo escenario')),
}, apartarEs)

const cabecera = {
  ...textosSiempre('titulo grupo origen describe resumen esquema'), proveedor: texto, programas: siempre(listaTextos), servicios: siempre(listaTextos), orden: entero,
  patrones: mapa(texto), etiquetas: ordenado(texto), valores: ordenado(valor), variantes: ordenado(variante),
  pasos: siempre(lista(paso)), comprobaciones: siempre(lista(comprobacion)),
}

const campos = (nombre: string, claves: string) => lista(forma(nombre, textos(claves)))
const tramos = lista(forma('Tramo', { gb: decimal, precio: decimal }))
const version = forma('VersionOrden', textos('orden patron'))
const comprobaciones = campos('ComprobacionClase', 'titulo orden origen')
const clavesPerfil = lista(forma('ClaveCredencial', { nombre: texto, muestra: entero }))

const identidad = { ...textos('alumno nombre_completo'), etiquetas }

export const formatos = {
  perfil: forma('hogar.Perfil', {
    ...identidad, ...textos('region identidad'), patrones: mapa(texto), defecto: mapa(libre), identidades: mapa(forma('hogar.Identidad', identidad)),
  }),
  preferencias: forma('hogar.Preferencias', {
    ver_ordenes: { ...texto, go: 'hogar.Cuando' }, ...textos('recetas_por agente'), ia: forma('hogar.IA', textos('motor modelo esfuerzo')), mirar_versiones: siNo,
  }),
  contextos: forma('contexto.Archivo', {
    actual: texto, contextos: mapa(forma('contexto.Guardado', {
      ...textosSiempre('proveedor perfil'), ...textos('region clase endpoint cuenta'), real: siNo, temporal: siNo, conectado: fecha,
    })),
  }),
  ia: forma('ia.archivoMotores', {
    motores: ordenado(forma('ia.Motor', {
      ...textosSiempre('programa pregunta'), ...textos('titulo por entrar salir como_entrar con_modelo con_esfuerzo'), esfuerzos: listaTextos,
      sesion: forma('ia.Sesion', textos('orden vale contiene dice')),
      modelos: forma('ia.Modelos', { ...textos('orden solo'), lista: listaTextos, columna: entero }),
      de_serie: forma('ia.Eleccion', textos('modelo esfuerzo')),
    })),
  }),
  receta: forma('Receta', { receta: texto, ...cabecera }),
  pieza: forma('Pieza', { pieza: texto, sobre: texto, ...cabecera }),
  variantes: ordenado(variante),
  recurso: forma('Recurso', {
    ...textosSiempre('titulo'), ...textos('recurso plural que_es grupo servicio consola etiquetar desetiquetar explica llega'), orden: entero, global: siNo, borrar: ordenes,
    conviene: lista(forma('Conviene', { pieza: listaTextos, dice: texto, si_dentro: listaTextos, si_abierto: siNo, en_nuevo: siNo })),
    dibujo: forma('DibujoRecurso', { nombre: texto, dentro_de: listaTextos, puesto: siNo }),
    lista: forma('ListaRecurso', { ...textos('orden region desde elementos id nombre'), columnas: ordenado(texto) }),
    detalle: lista(forma('DetalleRecurso', { ...textosSiempre('titulo'), ...textos('recurso filtro') })),
    ver: forma('VerRecurso', {
      ...textos('orden elemento'), campos: lista(forma('CampoRecurso', { ...textosSiempre('titulo valor'), recurso: texto })), listas: campos('ListaDeCampos', 'titulo elementos texto'),
    }),
    entrar: forma('EntrarRecurso', {
      ...textos('usuario direccion privada clave estado encendida si_parada si_no_conecta si_otra_clave'), ficheros: listaTextos, alias: mapa(texto),
      huella: forma('HuellaClave', textos('orden extrae')),
    }),
  }),
  lista: forma('Lista', textos('lista titulo orden region elementos valor texto')),
  tarifa: forma('Tarifa', {
    ...textos('tarifa titulo moneda fecha fuente'), tb_en_gb: decimal, regiones: listaTextos,
    actualiza: forma('Actualiza', textos('orden region fuente productos tramos desde hasta precio')),
    conceptos: mapa(forma('Concepto', {
      unidad: texto, precio: decimal, tramos, de_la_cuenta: siNo, pide: forma('Pide', { servicio: texto, filtros: listaTextos, antes: tramos }),
    })),
  }),
  simulacro: forma('Simulacro', { ...textosSiempre('titulo receta enunciado'), ...textos('simulacro origen tiempo variante'), valores: ordenado(dato) }),
  emulador: forma('Emulador', {
    ...textos('emulador titulo contexto clase region equipo carpeta ficheros'), puerto: entero, programas: listaTextos,
    imagen: forma('ImagenEmulador', { ...textos('nombre dockerfile hay construye'), paquete: mapa(texto), version }),
    contenedor: forma('ContenedorEmulador', { ...textos('nombre memoria corre arranca para queda registro'), reposo: entero, prepara: listaTextos, usuario: mapa(texto) }),
    salud: forma('SaludEmulador', { ...textos('orden dice'), espera: duracion }),
    perfil: forma('PerfilEmulador', { ...textos('donde credenciales'), claves: clavesPerfil, escribe: listaTextos }),
    siembra: comprobaciones,
    remoto: forma('RemotoEmulador', { ...textos('lanza camino como_es memoria lee'), trae: listaTextos, tunel: forma('TunelEmulador', textos('abre esta cierra')) }),
  }),
  proveedor: forma('Proveedor', {
    ...textos('proveedor programa version_minima consola mi_ip solo_lee'), version, regiones: listaTextos, grupos: listaTextos,
    entorno: mapa(texto), palabras: mapa(texto), dibujo: forma('DibujoNube', { cambia: campos('CambiaTexto', 'si pon') }),
    quien_soy: forma('QuienSoyOrden', textos('orden cuenta identidad corta origen')),
    etiquetas: forma('Etiquetas', textos('opcion forma una')),
    guion: forma('Guion', { ...textos('nulo si no'), extrae: listaTextos, quita: listaTextos }),
    anade: forma('Anade', { perfil: listaTextos, region: listaTextos, siempre: listaTextos }),
    errores: forma('Errores', {
      forma: texto, textos: campos('TextoError', 'contiene codigo'), caducada: listaTextos, sin_conectar: listaTextos, no_existe: listaTextos, claros: mapa(texto),
    }),
    contextos: forma('Contextos', {
      ...textos('donde perfiles region'), sso: listaTextos,
      clases: mapa(forma('Clase', {
        ...textos('como inicia endpoint limites'), dura: duracion, pega: siNo, temporal: siNo, emulador: siNo,
        comprueba: comprobaciones, parado: listaTextos, de_otro: listaTextos, no_lanza: mapa(texto),
      })),
      conectar: forma('Conectar', { donde: texto, claves: clavesPerfil, escribe: listaTextos }),
      quitar: campos('QuitaPerfil', 'archivo variable seccion solo'),
    }),
    servicios: lista(forma('Servicio', { ...textosSiempre('servicio titulo grupo que_es'), recursos: listaTextos })),
    instalacion: mapa(forma('InstalacionPrograma', { ...textos('descarga escribe'), ordenes: listaTextos })),
  }),
}
