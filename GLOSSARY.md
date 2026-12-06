# Glosario

Palabras con un significado fijo en nubeiro. Se usan igual en el código, en la pantalla y en los documentos.

- **proveedor** — una nube vista por nubeiro: su programa oficial (`aws`) y la carpeta con sus archivos. Ver ADR 0005.
- **contexto** — dónde caen las operaciones: un perfil de AWS CLI con su región, y si es real o no. `academy`, `instituto`, `emulador`.
- **servicio** — un servicio de la nube como lo enseña su consola: VPC, EC2, S3, ECS · Fargate. Los declara el proveedor, con su «qué es» y sus tipos de recurso; cada receta y cada pieza dice cuáles usa. VPC va aparte de EC2 aunque las órdenes de los dos sean `aws ec2 …`. No confundir con el origen `[EC2]` de una fila del explorador, que dice quién contestó.
- **región** — la del contexto, salvo en los pasos que dicen otra. Una receta puede usar varias, cada una con su **apodo** para los nombres (`Virginia`, `Oregon`).
- **real** — marca de un contexto que cuesta dinero o es de trabajo. Avisa en amarillo y pide confirmación también al crear.
- **perfil** — `perfil.yaml`: quién eres, patrones de nombres, etiquetas y valores por defecto. No confundir con el perfil de AWS CLI, que aquí se llama siempre «perfil de AWS CLI».
- **orden** — una línea de `aws …` (u otro programa declarado) que nubeiro lanza. Es lo que enseña la tecla `v`.
- **pieza** — archivo que describe una operación sobre una sola cosa. Se lanza sola o dentro de una receta; en la pantalla se ve como **acción**.
- **receta** — archivo que describe una práctica entera como secuencia de pasos.
- **paso** — unidad de ejecución de una receta: una orden o una pieza, con su `explica`, su `espera` y su `deshace`. Un paso **a mano** es algo que haces tú: la ejecución para ahí, lo dice y sigue cuando se lo pides.
- **valor** — un dato que la receta necesita. Siempre tiene valor por defecto y origen.
- **origen** — de dónde sale un valor: `[perfil]`, `[receta]`, `[variante]`, `[patrón]`, `[detectado]`, `[tú]`.
- **patrón** — plantilla de nombre por tipo de recurso, por ejemplo `VPC-{alumno}`.
- **variante** — juego de valores con nombre dentro de una receta; normalmente los de una práctica concreta.
- **hoja de valores** — los valores de una receta en un fichero suelto, para rellenarlos de una vez con lo que pide un enunciado. Como una variante sin nombre y sin guardar; lo que cambia queda con origen `[tú]`.
- **tipo de recurso** — archivo que dice cómo listar, ver y manejar una clase de recurso en el explorador.
- **acción** — lo que hace una pieza cuando se lanza: una sola operación, sin receta. En la pantalla las piezas se llaman así: en el menú «Acciones», agrupadas por el tipo de recurso del que parten, y en el explorador, sobre el recurso elegido. «Pieza» queda para el archivo y para el modo plano (`nubeiro pieza`).
- **ejecución** — una pasada de una receta, con número. Guarda valores, ids creados y órdenes lanzadas.
- **seguir** — retomar una ejecución desde el paso que falló.
- **limpiar** — borrar, en orden inverso, lo que creó una ejecución y nada más.
- **comprobación** — una pregunta a la nube con una respuesta esperada. Si nubeiro no puede hacerla, es «a mano».
- **tarifa** — archivo con precios de lista de un servicio, con fecha y fuente. Se edita o se refresca desde la nube (`nubeiro tarifa actualizar`).
- **calculadora** — la parte de nubeiro que estima costes: una entrada propia del menú y `nubeiro coste`. Enseña los cálculos, que no son recetas para quien usa nubeiro ni dejan ejecución.
- **cálculo** — paso que multiplica cantidades por una tarifa, y también el archivo cuyos pasos son todos así (`coste-s3`), que es lo que ofrece la calculadora. No toca la nube. Sus **escenarios** son alternativas que se comparan (clases de almacenamiento), no se suman.
- **explica** — el texto de un paso que dice qué es y por qué se hace.
- **ficha** — lo que la pantalla enseña a la derecha de una lista sobre lo señalado: qué es, sin pulsar nada. La hay de receta, de servicio, de acción, de tipo de recurso, de ejecución y de cada entrada del inicio.
- **esquema** — el dibujo, en texto, de lo que monta una receta. Está en su archivo y se ve en su ficha, al leerla y en el informe.
- **módulo** — la asignatura de la que sale una receta: lo primero de su `origen` (`MP5163`, `AWS Academy`). Es una de las maneras de agrupar las recetas.
- **guion** — una receta exportada como bash con AWS CLI, que corre sin nubeiro.
- **mías** — recursos creados en una ejecución de nubeiro.
- **modo plano** — lo mismo sin pantalla completa, línea a línea.
- **versión** — el número de una entrega de nubeiro, SemVer de tres números: `0.1.0-alpha.1`, `0.1.0`. No confundir con la versión de AWS CLI que mira `doctor`.
- **canal** — la serie de versiones que sigue una instalación: `preview` (alphas y candidatas, y también las estables) o `estable`.
- **candidata** — los binarios de una versión ya construidos y probados en todas las plataformas, antes de publicarse. Se publican esos mismos bytes.
- **adjunto** — un archivo de una release: el binario de una plataforma, su `.sha256` o `install.sh`.
- **volver** — poner en uso la versión anterior, que se guarda al actualizar. No confundir con **seguir** ni con **limpiar**, que son de ejecuciones.
