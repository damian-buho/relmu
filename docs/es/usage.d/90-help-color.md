<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu color

```console
$ relmu color --help
Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco.

Un color es cualquier color CSS: un código hex (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) o un nombre (gold). Debajo de las notaciones vienen los gamuts que lo contienen, sus nombres más cercanos y su legibilidad como texto sobre negro y sobre blanco.

Toda notación impresa se puede leer de nuevo como entrada. Modelos: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Palabras usadas aquí:
  colour model  Una forma de escribir un color como números: hex, rgb(), hsl(), oklch() y muchas más.
  gamut         El rango de colores que una pantalla o un formato de archivo puede mostrar.
  OKLCH         Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  sRGB          El espacio de color estándar de las pantallas y la web.
relmu glossary <word> dice más.

Ejemplos:
  # un código hex en cada notación
  relmu color '#eab308'
  # un nombre CSS, solo su notación OKLCH
  relmu color gold --to oklch
  # un rojo de gamut amplio en HCT de Material
  relmu color 'color(display-p3 1 0 0)' --to hct
  # todo como JSON, para scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # una notación por línea, separadas por tabulaciones
  relmu color teal --format tsv

Uso:
  relmu color <colour> [flags]

Alias:
  colour

Opciones:
      --to modelo  imprime solo este modelo de color, p. ej. hct o display-p3
  -h, --help       muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-color

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
