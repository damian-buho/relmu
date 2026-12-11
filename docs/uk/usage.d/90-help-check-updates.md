<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu check-updates

```console
$ relmu check-updates --help
Порівнює цю версію з останнім випуском (один запит HTTPS до kiota.ch).

Приклади:
  # is a newer relmu out?
  relmu check-updates
  # only the answer, waiting up to 30 seconds on a slow line
  relmu check-updates --quiet --timeout 30s

Використання:
  relmu check-updates [flags]

Прапорці:
      --timeout тривалість  тривалість, яку може тривати кожен запит, наприклад 10s (типово 10s)
  -h, --help                показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-check-updates

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
