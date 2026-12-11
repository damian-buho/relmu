<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu gradient

```console
$ relmu gradient --help
Print evenly spaced stops between two colours.

Both ends are included. --space picks the path: oklch (default) keeps the colourfulness by turning round the hue circle, oklab goes straight and may pass near grey, srgb blends the raw numbers as old CSS gradients did.

Words used here:
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # five stops from black to gold
  relmu gradient black gold --steps 5
  # a straight path, no turn round the hue circle
  relmu gradient red cyan --space oklab
  # only the colours, one per line
  relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet

Uso:
  relmu gradient <from> <to> [flags]

Opciones:
      --steps int      número de puntos, 2 o más (por defecto 5)
  -h, --help           muestra esta ayuda
      --space espacio  espacio de interpolación: srgb, oklab u oklch (por defecto oklch)

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-gradient

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
