<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu name

```console
$ relmu name --help
Називає колір: назва відтінку, крок кола, найближчий запис кожного іменованого набору та палітри.

Кожна назва каже, наскільки вона близька: від «однаково для ока» (ΔE00 менше 1, CIEDE2000) до «далеко»; --format json дає числа. Іменовані набори — це вбудовані (CSS, X11, xkcd, ISCC–NBS, Tailwind …), файли *.tsv у $XDG_DATA_HOME/relmu/names і каталог names кожного пакета. З --palette — найближчий тег кожного варіанта: до якої ролі вашої палітри колір найближчий.

Слова, вжиті тут:
  hue         До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  hue wheel   Коло відтінків 360°, розрізане на 24 кроки по 15°, з тегами h000, h015 … h345, для застосунків, що просять відтінок за кутом.
  named set   Список назв кольорів з їхніми кольорами (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          Наскільки різними виглядають два кольори.
  pack        Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  tag         Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant     Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # назва відтінку, крок колеса й найближча назва кожного набору
  relmu name '#eab308'
  # лише назви xkcd і CSS
  relmu name gold --set xkcd --set css
  # найближчий тег палітри, лише темний варіант
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # проти прикладу палітри
  relmu name '#3b82f6' --palette example:dusk
  # з вашим словником тегів
  relmu name teal --palette ember.yaml --vocabulary vocabulary.yaml

Використання:
  relmu name <colour> [flags]

Прапорці:
      --palette file     також найближчий тег цієї палітри file
      --set set          лише цей іменований набір set; повторіть для інших
  -h, --help             показати цю довідку
      --variant variant  лише цей варіант variant палітри
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-name

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
