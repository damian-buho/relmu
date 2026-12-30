<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu harmony

```console
$ relmu harmony --help
Build a colour wheel or a harmonic scheme from one colour.

OKLCH is the default wheel, with perceptually even hue steps. RYB follows the painter’s wheel, where red’s complement is green. Munsell is offered only when a named set called munsell is installed in your user names or a pack; its entries must be ordered around the hue circle. Omit --scheme to print 24 steps of 15 degrees; choose a scheme to print its colours.

Words used here:
  OKLCH      A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  hue wheel  The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
relmu glossary <word> says more.

Examples:
  # 24 OKLCH hues around gold
  relmu harmony gold
  # a painter’s triadic scheme
  relmu harmony red --wheel ryb --scheme triadic
  # 24 painter hues around red
  relmu harmony red --wheel ryb

Usage:
  relmu harmony <colour> [flags]

Flags:
      --scheme complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic  harmonic scheme; omit to print the 24-step wheel
      --wheel oklch|ryb|munsell                                                                    colour wheel: oklch (default), ryb, or munsell when its named set is installed (default oklch)
  -h, --help                                                                                       show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-harmony

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
