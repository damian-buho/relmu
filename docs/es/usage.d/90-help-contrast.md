<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu contrast

```console
$ relmu contrast --help
Mide el contraste WCAG 2 y APCA de un color sobre un fondo.

Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. contrast then says what the pair suits and, for every use it is too faint for, the closest colour of the same hue that would do with the numbers it reaches, the closest background instead, and the closest readable pair.

Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, contrast checks that one tier: a pair below it exits 4 and shows the colours that reach it.

Words used here:
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
  APCA            Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read.
  tier            The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  floor           The two numbers that make a tier: a WCAG ratio and an APCA Lc.
  rule pack       A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
relmu glossary <word> says more.

Ejemplos:
  # how readable is brown text on cream?
  relmu contrast '#7a5c21' '#fcf9f0'
  # exit 4 unless gold on black suits body text
  relmu contrast gold black --tier body
  # the numbers alone, tab-separated, for scripts
  relmu contrast white '#3b82f6' --format tsv

Uso:
  relmu contrast <foreground> <background> [flags]

Opciones:
      --tier tier  exit 4 unless the pair reaches this tier: body, text, dim, legible, critical, structural, semantic, contextual or ambient
  -h, --help       muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-contrast

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
