<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu env

```console
$ relmu env --help
Друкує кожен тег варіанта палітри як змінні оболонки.

Кожен тег стає RELMU_<TAG>_HEX і RELMU_<TAG>_R, _G та _B (0–255): тег у верхньому регістрі, кожен неалфанумеричний символ — _. --shell обирає sh (export NAME=value) або fish (set -gx NAME value); --format json або yaml друкує їх одним об’єктом. Як build, env нічого не друкує й завершується з кодом 4, коли текст лишається нижче свого рівня. Використайте - щоб читати палітру зі stdin, example:<name> для прикладу палітри.

Слова, вжиті тут:
  tag         Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant     Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  tier        Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  rule pack   Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # завантажує перший варіант у цю оболонку
  eval "$(relmu env ember.yaml)"
  # світлий варіант для fish, збережений, щоб завантажити пізніше
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # кожна змінна як JSON
  relmu env example:beacon --format json
  # з вашими пакетами правил і словником
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu env <palette.yaml> [flags]

Прапорці:
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --shell shell      синтаксис shell: sh або fish (типово sh)
      --variant variant  variant для друку: назва, dark або light (типово перший у палітрі)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-env

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
