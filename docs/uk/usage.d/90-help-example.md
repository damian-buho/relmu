<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu example

```console
$ relmu example --help
Перелічує приклади палітр, які постачає relmu, або друкує одну, щоб почати свою.

Кожна команда палітри приймає example:<name> там, де приймає файл палітри, тож приклади працюють без жодного файлу під рукою. Dusk пояснює кожен ключ формату палітри в коментарі; Beacon показує висококонтрастний варіант із піднятими порогами.

Слова, вжиті тут:
  palette  YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  variant  Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  floor    Два числа, з яких складається рівень: відношення WCAG і Lc APCA.
relmu glossary <word> розповість більше.

Приклади:
  # перелічує приклади з їхніми описами
  relmu example
  # скопіюйте одну, щоб редагувати як власну палітру
  relmu example dusk > my-palette.yaml
  # перевірити приклад, не зберігаючи його
  relmu build example:beacon
  # лише назви, одна на рядок
  relmu example --quiet

Використання:
  relmu example [name] [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-example

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
