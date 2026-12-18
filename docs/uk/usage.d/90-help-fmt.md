<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fmt

```console
$ relmu fmt --help
Переписує кожен колір палітри як канонічний oklch().

Переписує кожен файл на місці й зберігає коментарі. Кольори палітри сортуються за назвою; кольори варіантів зберігають свій порядок, бо перший колір, що претендує на тег, володіє ним. Використайте -, щоб читати stdin і писати в stdout.

Слова, вжиті тут:
  OKLCH    Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  tag      Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant  Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
relmu glossary <word> розповість більше.

Приклади:
  # переписує кожен колір як oklch(), на місці
  relmu fmt ember.yaml
  # які файли змінилися б, нічого не записуючи
  relmu fmt --dry-run palettes/*.yaml
  # з конвеєра в stdout
  relmu fmt - < ember.yaml
  # почніть власну палітру з прикладу, потім упорядкуйте її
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
