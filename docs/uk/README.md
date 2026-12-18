<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
pf-cli-managed: yes
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../../README.md) · [Español](../es/README.md)

# relmu

relmu (“веселка” мовою мапудунгун) зберігає колірну схему як одну семантичну палітру й записує її темою кожного застосунку: терміналів, редакторів, стільниць і CSS, а кожен колір тексту відповідає WCAG 2 та APCA у темному і світлому варіантах. Конвертує теми між форматами, показує колір у понад 40 моделях; кольорова математика — пакети Go.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT%20OR%20Apache-2.0&color=1e5913&style=flat-square)](../../LICENSE) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/relmu)](https://api.reuse.software/info/codeberg.org/damian-buho/relmu)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=experimental&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

[![Publish pipeline on GitHub](https://github.com/damian-buho/relmu/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/relmu/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/relmu/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/relmu/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions)

## Що надає цей проєкт

- **Виконуваний файл** `relmu` — команда `relmu`

## Встановлення

### Інструменти Go

Встановіть за допомогою інструментів Go:

```sh
go install kiota.ch/damian-buho/relmu/app/cmd/relmu@latest
```

Потім виконайте `relmu --help`.

### Готовий бінарний файл

Завантажте готовий бінарний файл для своєї платформи з випусків на GitHub:

```sh
mkdir -p ~/.local/bin
curl --fail --location --output ~/.local/bin/relmu https://github.com/damian-buho/relmu/releases/latest/download/relmu-$(uname -s | tr A-Z a-z)-$(uname -m)
chmod +x ~/.local/bin/relmu
~/.local/bin/relmu --help
```

Опубліковано для: `linux/amd64`, `linux/arm64`, `linux/riscv64`

Щоб видалити, зітріть цей єдиний файл: `rm ~/.local/bin/relmu`.

## Використання

### relmu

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

Приклади й довідка кожної команди — у [Використання](USAGE.md).

## Збирання

Клонуйте репозиторій і виконайте `make` — кожен крок збирання, ціль і точка входу описані в [Збирання](BUILD.md).

## Документація

- [Glossary](../how-to/glossary.md)
- [Go packages](../how-to/go-packages.md)

## Політики

- [Як зробити внесок](CONTRIBUTING.md)
- [Політика безпеки](SECURITY.md)
- [Як отримати підтримку](SUPPORT.md)
- [Кодекс поведінки](CODE_OF_CONDUCT.md)
- [Політика щодо ШІ та LLM](AI_POLICY.md)

## Посилання

- [Специфікація Projectfile](https://projectfile.org)

## Ліцензія

Цей проєкт ліцензовано на умовах MIT OR Apache-2.0 — див. файл [LICENSE](../../LICENSE) для подробиць.

<!-- textlint-enable -->
