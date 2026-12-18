<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu example

```console
$ relmu example --help
Lista las paletas de ejemplo que incluye relmu, o imprime una para empezar la tuya.

Cada comando de paleta acepta example:<name> donde acepte un archivo de paleta, así los ejemplos funcionan sin ningún archivo a mano. Dusk explica cada clave del formato de paleta en un comentario; Beacon muestra una variante de alto contraste con mínimos elevados.

Palabras usadas aquí:
  palette  Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant  Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  floor    Los dos números que forman un nivel: un ratio WCAG y un Lc de APCA.
relmu glossary <word> dice más.

Ejemplos:
  # lista los ejemplos con sus descripciones
  relmu example
  # copia una para editarla como tu propia paleta
  relmu example dusk > my-palette.yaml
  # comprobar un ejemplo sin guardarlo
  relmu build example:beacon
  # solo nombres, uno por línea
  relmu example --quiet

Uso:
  relmu example [name] [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-example

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
