<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu glossary

```console
$ relmu glossary --help
Explain the colour and relmu words the help and reports use.

With no term, every entry. A term matches its name or another spelling (lc finds APCA, cvd finds colour-vision deficiency); relmu help <term> does the same.

Приклади:
  # every entry
  relmu glossary
  # what tier and tone mean
  relmu glossary tier tone
  # the same through help, by another spelling
  relmu help lc
  # every entry as JSON, for other tools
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
