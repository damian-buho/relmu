<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu gradient

```console
$ relmu gradient --help
Друкує рівномірно розташовані точки між двома кольорами.

Обидва кінці включено. --space обирає шлях: oklch (типово) зберігає насиченість, обертаючись по колу відтінків, oklab іде прямо й може пройти близько сірого, srgb змішує сирі числа, як старі градієнти CSS.

Слова, вжиті тут:
  OKLCH  Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB   Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # п’ять точок від чорного до золота
  relmu gradient black gold --steps 5
  # прямий шлях, без обертання по колу відтінків
  relmu gradient red cyan --space oklab
  # лише кольори, один на рядок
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
