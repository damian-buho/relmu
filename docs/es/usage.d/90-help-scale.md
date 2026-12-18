<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu scale

```console
$ relmu scale --help
Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo.

La rampa son nueve matices de un color, 100 el más claro y 900 el más oscuro, como los nombran sistemas de diseño como Tailwind; el tono se conserva y el croma se reduce donde una pantalla no puede mostrar el matiz. Con --on, relmu encuentra en cambio el matiz que alcanza cada ratio de contraste sobre ese fondo, para texto que debe seguir siendo legible.

Palabras usadas aquí:
  lightness       Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  hue             A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  chroma          Cuán colorido es un color: 0 es gris, más alto es más vivo.
  contrast ratio  La medida de contraste de WCAG 2, de 1:1 (mismo color) a 21:1 (negro sobre blanco).
relmu glossary <word> dice más.

Ejemplos:
  # nueve matices de naranja
  relmu scale orange
  # los azules legibles sobre blanco a 3, 4.5 y 7 a 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # los ratios por defecto sobre un fondo oscuro
  relmu scale teal --on '#0c0e12'

Uso:
  relmu scale <colour> [flags]

Opciones:
      --on fondo     color de fondo con el que deben contrastar los pasos
      --ratio ratio  ratio WCAG que debe alcanzar un paso sobre --on (repetible; por defecto 3, 4.5, 7)
  -h, --help         muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-scale

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
