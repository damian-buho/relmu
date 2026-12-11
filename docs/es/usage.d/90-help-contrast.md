<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu contrast

```console
$ relmu contrast --help
Mide el contraste WCAG 2 y APCA de un color sobre un fondo.

Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. The report also gives, per tier, the nearest colour that reaches it.

Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, a pair below it exits 4.

Words used here:
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
  APCA            Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read.
  tier            The least contrast a tag must keep on every background it sits on: body 7:1 (Lc 75), text 4.5:1 (Lc 60), dim 3:1 (Lc 45), legible 3:1 (Lc 30).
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
      --tier nivel  sale con 4 salvo que el par alcance este nivel: body, text, dim o legible
  -h, --help        muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-contrast

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
