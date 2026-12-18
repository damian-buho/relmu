<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu

```console
$ relmu --help
One palette for every app’s theme, every text readable.

Keep your colours in one palette file that says what each colour is for (background, text, accent, error …). build checks every text stays readable on its background; use writes each app’s theme from the palette and switches the app to it. Single colours have their own commands: relmu color, contrast, mix, scale and more.

New here? relmu example lists palettes to try, relmu glossary explains every colour word.

Приклади:
  # is every text of an example palette readable?
  relmu build example:dusk
  # theme kitty with it and switch kitty to it
  relmu use example:dusk --for kitty --yes
  # make your own palette from one colour
  relmu generate '#eab308' > mine.yaml
  # is this text readable on this background, and if not, what is?
  relmu contrast '#999' white

Використання:
  relmu <команда> [прапорці]

Команди для кольорів:
  color     Показує колір у кожній колірній моделі, його гамут і контраст на чорному та білому
  contrast  Вимірює контраст WCAG 2 і APCA кольору на тлі
  gradient  Виводить рівномірно розташовані точки між двома кольорами
  mix       Змішує два кольори, як color-mix() у CSS
  name      Називає колір: назва відтінку, крок кола, найближчий запис кожного іменованого набору та палітри
  scale     Будує рампу світлоти 100…900 або кроки, що досягають співвідношень контрасту на тлі
  spectrum  Виводить видимий спектр: колір, частоту та енергію фотона для кожної довжини хвилі

Команди палітри:
  apply     Build every palette of the host config and write all its targets
  build     Визначає кожен тег палітри, вимагає від кожного його рівня контрасту й звітує
  convert   Перетворює тему застосунку в інший формат, колір за кольором
  env       Print every tag of a palette variant as shell variables
  example   List the example palettes relmu ships, or print one to start your own from
  fix       Робить так, щоб тема застосунку відповідала кожному рівню контрасту, у її власному форматі
  fmt       Переписує кожен колір палітри як канонічний oklch()
  generate  Make a dark and light palette from a seed colour, a set of colours or an image
  inspect   Описує кожен колір палітри та підсумовує кожен варіант
  pack      Показує й перевіряє пакети, які знаходить relmu
  recolor   Recolour an image to a palette, or write the mapping as a Hald CLUT
  use       Theme your apps with a palette and switch them to it

Команди інструментів:
  check-updates  Порівнює цю версію з останнім випуском (один запит HTTPS до kiota.ch)
  completion     Print the tab-completion script for bash, zsh or fish
  glossary       Explain the colour and relmu words the help and reports use
  help           Show the help of relmu or of one command, or explain a word
  notices        Print the licences and notices of the code and data relmu ships

Прапорці:
      --format human|json|yaml|markdown|tsv  output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line (типово human)
  -q, --quiet                                виводити лише основний результат
      --color auto|always|never              коли розфарбовувати вивід (типово auto)
  -h, --help                                 показати цю довідку
      --no-input                             ніколи не питати; натомість завершуватися помилкою, коли бракує аргументу
  -v, --verbose                              записувати в stderr кожне рішення і кожен прочитаний файл
  -V, --version                              вивести версію й вийти

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues

Запустіть relmu <команда> --help, щоб побачити прапорці команди.
```
