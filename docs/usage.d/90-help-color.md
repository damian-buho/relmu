<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu color

```console
$ relmu color --help
Show a colour in every colour model, its gamut and its contrast on black and white.

A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.

Every notation printed reads back as input. Models: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Words used here:
  colour model  A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more.
  gamut         The range of colours a screen or file format can show.
  OKLCH         A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB          The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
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

Usage:
  relmu color <colour> [flags]

Aliases:
  colour

Flags:
      --to model  print only this colour model, e.g. hct or display-p3
  -h, --help      show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-color

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
