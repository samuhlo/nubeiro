# 0010 · TypeScript, compilado con Bun

Fecha: 2026-12-21 · Estado: en vigor, sustituye al [0001](0001-go.md) · Decide: Samu («Monta un plan para lanzar la nueva version alpha en typescript y que funcione todo igual que en la version actual»)

## Decisión

nubeiro se escribe en TypeScript y se reparte como un ejecutable por plataforma, compilado a código máquina con Bun. La última versión en Go es la `0.1.0-alpha.9`; desde la `0.1.1-alpha.1` no queda código Go en la rama.

## Por qué

- Samu domina TypeScript: era la segunda opción del ADR 0001.
- Lo que la descartó entonces se puede asumir. Las pantallas se hacen con OpenTUI y salen iguales, tecla a tecla y color a color; el tamaño sí crece, y mucho (abajo).

## Cómo se sabe que hace lo mismo

`scripts/paridad.sh` construye la versión en Go desde su commit (`fa9e99e`) y la compara con esta: salida, códigos, órdenes lanzadas, archivos y pantallas. Las diferencias son a propósito, casi todas de seguridad, y están en `tests/paridad/README.md`.

## Consecuencias

- El ejecutable pasa de unos 12 MB a 111 en Linux.
- Bun compila solo para el sistema en que corre: cada plataforma construye el suyo y una release sale si están los dos (`docs/distribucion.md`).
- Los archivos del usuario y los de cada ejecución no cambian de forma: se puede volver a la versión en Go, y una ejecución a medias pasa de una a otra.
- Los lectores de YAML y de JMESPath son ports de las librerías que usaba Go (`src/yaml.ts`, `src/jmespath.ts`): con otras, un archivo mal escrito daba otra línea u otra razón, y se aceptaban expresiones que antes no.
- El ejecutable lleva dentro Bun y varias librerías; sus avisos van en `LICENCIAS.txt`, junto a cada release.
