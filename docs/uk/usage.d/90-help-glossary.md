<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu glossary

```console
$ relmu glossary --help
Пояснює слова про колір і relmu, які вживають довідка та звіти.

Без терміна — кожна стаття. Термін збігається з назвою або іншим написанням (lc знаходить APCA, cvd знаходить colour-vision deficiency); relmu help <term> робить те саме.

Приклади:
  # кожна стаття
  relmu glossary
  # що означають рівень і тон
  relmu glossary tier tone
  # те саме через help, з іншим написанням
  relmu help lc
  # кожна стаття як JSON, для інших інструментів
  relmu glossary --format json

Використання:
  relmu glossary [term]... [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-glossary

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
