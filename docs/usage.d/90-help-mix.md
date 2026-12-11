<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu mix

```console
$ relmu mix --help
Mix two colours like CSS color-mix().

--amount is the share of the second colour. --space picks the path between them: oklab (default) looks even to the eye, oklch keeps the colourfulness by turning round the hue circle, srgb mixes the raw red, green and blue numbers as old CSS did and dulls the middle.

Words used here:
  mix    Blending two colours: mix(a, b, 20) is 20 % of b in a.
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
  # 60 % white into gold: a pastel gold
  relmu mix gold white --amount 60
  # red and blue the way old CSS mixed them
  relmu mix red blue --space srgb
  # keep the colourfulness through the middle
  relmu mix red blue --space oklch

Usage:
  relmu mix <colour> <colour> [flags]

Flags:
      --amount percent  percent of the second colour, 0 to 100 (default 50)
      --space space     interpolation space: srgb, oklab or oklch (default oklab)
  -h, --help            show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-mix

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
