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

Приклади:
  # five stops from black to gold
  relmu gradient black gold --steps 5
  # a straight path, no turn round the hue circle
  relmu gradient red cyan --space oklab
  # only the colours, one per line
  relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet

Використання:
  relmu gradient <from> <to> [flags]

Прапорці:
      --steps int      кількість точок, 2 або більше (типово 5)
  -h, --help           показати цю довідку
      --space простір  простір інтерполяції: srgb, oklab або oklch (типово oklch)

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-gradient

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
