<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu inspect

```console
$ relmu inspect --help
Описує кожен колір палітри та підсумовує кожен варіант.

Кожен оголошений колір отримує свій паспорт — дані, які друкує relmu color (повністю з --format json). Далі кожен варіант показує найширший гамут, потрібний його тегам, два найближчі імена відтінків і те, чи його теги стану (error, warning, success) лишаються розрізненними за симуляції сприйняття кольорів.

Слова, вжиті тут:
  gamut                     Діапазон кольорів, які може показати екран або формат файлу.
  hue                       До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  tag                       Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant                   Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  colour-vision deficiency  Бачить менше різниці кольорів, ніж більшість людей.
  rule pack                 Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary                Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # паспорт кожного кольору й підсумок на варіант
  relmu inspect ember.yaml
  # приклад палітри, файл не потрібен
  relmu inspect example:meadow
  # повні паспорти як JSON
  relmu inspect ember.yaml --format json
  # з вашими пакетами правил і словником
  relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu inspect <palette.yaml> [flags]

Прапорці:
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-inspect

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
