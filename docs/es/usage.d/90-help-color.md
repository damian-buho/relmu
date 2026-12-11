<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu color

```console
$ relmu color --help
Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco.

A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.

Toda notación impresa se puede leer de nuevo como entrada. Modelos: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, cam16-ucs, hct, jzazbz, jzczhz, ictcp, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Words used here:
  colour model  A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more.
  gamut         The range of colours a screen or file format can show.
  OKLCH         A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB          The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # a hex code in every notation
  relmu color '#eab308'
  # a CSS name, only its OKLCH notation
  relmu color gold --to oklch
  # a wide-gamut red in Material’s HCT
  relmu color 'color(display-p3 1 0 0)' --to hct
  # everything as JSON, for scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # one notation per line, tab-separated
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
