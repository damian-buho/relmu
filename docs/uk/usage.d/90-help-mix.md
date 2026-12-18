<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu mix

```console
$ relmu mix --help
Змішує два кольори як CSS color-mix().

--amount — частка другого кольору. --space обирає шлях між ними: oklab (типово) виглядає рівномірно для ока, oklch зберігає насиченість, обертаючись по колу відтінків, srgb змішує сирі числа червоного, зеленого й синього, як старий CSS, і приглушує середину.

Слова, вжиті тут:
  mix    Змішування двох кольорів: mix(a, b, 20) — це 20 % b у a.
  OKLCH  Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB   Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # 60 % білого в золото: пастельне золото
  relmu mix gold white --amount 60
  # червоний і синій, як змішував старий CSS
  relmu mix red blue --space srgb
  # зберігає насиченість через середину
  relmu mix red blue --space oklch

Використання:
  relmu mix <colour> <colour> [flags]

Прапорці:
      --amount відсоток  відсоток другого кольору, від 0 до 100 (типово 50)
      --space простір    простір інтерполяції: srgb, oklab або oklch (типово oklab)
  -h, --help             показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-mix

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
