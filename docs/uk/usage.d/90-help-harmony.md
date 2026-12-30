<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu harmony

```console
$ relmu harmony --help
Будує колесо кольорів або гармонійну схему з одного кольору.

OKLCH — типове колесо з перцептивно рівномірними кроками відтінків. RYB спирається на колесо художника, де доповняльним до червоного є зелений. Munsell пропонується лише коли іменований набір munsell встановлено у вашому каталозі names або в пакеті; його записи мають бути впорядковані за колом відтінків. Якщо опустити --scheme, буде надруковано 24 кроки по 15 градусів; оберіть схему, щоб надрукувати її кольори.

Слова, вжиті тут:
  OKLCH      Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  named set  Список назв кольорів з їхніми кольорами (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  hue wheel  Коло відтінків 360°, розрізане на 24 кроки по 15°, з тегами h000, h015 … h345, для застосунків, що просять відтінок за кутом.
  pack       Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
relmu glossary <word> розповість більше.

Приклади:
  # 24 відтінки OKLCH навколо золота
  relmu harmony gold
  # тріадична схема художника
  relmu harmony red --wheel ryb --scheme triadic
  # 24 художні відтінки навколо червоного
  relmu harmony red --wheel ryb

Використання:
  relmu harmony <colour> [flags]

Прапорці:
      --scheme complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic  гармонійна scheme; опустіть, щоб надрукувати колесо з 24 кроками
      --wheel oklch|ryb|munsell                                                                    колір wheel: oklch (типово), ryb або munsell, коли його іменований набір встановлено (типово oklch)
  -h, --help                                                                                       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-harmony

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
