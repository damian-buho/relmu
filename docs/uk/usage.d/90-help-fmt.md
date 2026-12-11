<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fmt

```console
$ relmu fmt --help
Переписує кожен колір палітри як канонічний oklch().

Переписує кожен файл на місці й зберігає коментарі. Кольори палітри сортуються за назвою; кольори варіантів зберігають свій порядок, бо перший колір, що претендує на тег, володіє ним. Використайте -, щоб читати stdin і писати в stdout.

Words used here:
  OKLCH    A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  tag      A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
relmu glossary <word> says more.

Приклади:
  # rewrite every colour as oklch(), in place
  relmu fmt ember.yaml
  # which files would change, writing nothing
  relmu fmt --dry-run palettes/*.yaml
  # from a pipe to stdout
  relmu fmt - < ember.yaml
  # start your own palette from an example, then tidy it
  relmu example paper > paper.yaml && relmu fmt paper.yaml

Використання:
  relmu fmt <palette.yaml>... [flags]

Прапорці:
  -n, --dry-run  повідомляє, які файли змінилися б, нічого не записує
  -h, --help     показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-fmt

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
