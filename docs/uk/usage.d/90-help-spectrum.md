<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu spectrum

```console
$ relmu spectrum --help
Виводить видимий спектр: колір, частоту та енергію фотона для кожної довжини хвилі.

Екран не може показати чисте спектральне світло; кожен колір — це найнасиченіший колір sRGB відтінку цього світла.

Слова, вжиті тут:
  sRGB  Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # кожні 50 нм по видимому діапазону
  relmu spectrum --step 50
  # лише зелені, кожні 5 нм
  relmu spectrum --from 495 --to 570 --step 5
  # кожні 10 нм як JSON
  relmu spectrum --format json

Використання:
  relmu spectrum [flags]

Прапорці:
      --step nm  відстань між довжинами хвиль у nm (типово 10)
      --from nm  перша довжина хвилі в nm (типово 380)
  -h, --help     показати цю довідку
      --to nm    остання довжина хвилі в nm (типово 750)

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-spectrum

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
