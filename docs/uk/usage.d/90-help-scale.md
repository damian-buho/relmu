<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu scale

```console
$ relmu scale --help
Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background.

The ramp is nine shades of one colour, 100 the lightest and 900 the darkest, as design systems such as Tailwind name them; the hue stays, and chroma shrinks where a screen cannot show the shade. With --on, relmu finds instead the shade that reaches each contrast ratio on that background, for text that must stay readable.

Words used here:
  lightness       How light a colour looks, from 0 % (black) to 100 % (white).
  hue             Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma          How colourful a colour is: 0 is grey, higher is more vivid.
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
relmu glossary <word> says more.

Приклади:
  # nine shades of orange
  relmu scale orange
  # the blues readable on white at 3, 4.5 and 7 to 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # the default ratios on a dark background
  relmu scale teal --on '#0c0e12'

Використання:
  relmu scale <colour> [flags]

Прапорці:
      --on тла                колір тла, з яким мають контрастувати кроки
      --ratio співвідношення  співвідношення WCAG, яке має досягти крок на --on (повторюване; типово 3, 4.5, 7)
  -h, --help                  показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-scale

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
