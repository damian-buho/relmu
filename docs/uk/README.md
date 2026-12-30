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

![Project status](https://badges.kiota.ch/static/v1?label=status&message=maintained&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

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
Одна палітра для теми кожного застосунку, кожен текст читабельний.

Тримайте кольори в одному файлі палітри, що каже, для чого кожен колір (тло, текст, акцент, помилка …). build перевіряє, що кожен текст лишається читабельним на своєму тлі; use пише тему кожного застосунку з палітри й перемикає застосунок на неї. Окремі кольори мають власні команди: relmu color, contrast, mix, scale та інші.

Уперше тут? relmu example перелічує палітри для спроби, relmu glossary пояснює кожне слово про колір.

Приклади:
  # чи кожен текст прикладу палітри читабельний?
  relmu build example:dusk
  # оформи kitty нею й перемкни kitty на неї
  relmu use example:dusk --for kitty --yes
  # створіть власну палітру з одного кольору
  relmu generate '#eab308' > mine.yaml
  # чи цей текст читабельний на цьому тлі, а якщо ні — то який?
  relmu contrast '#999' white

Використання:
  relmu <команда> [прапорці]

Команди для кольорів:
  color     Показує колір у кожній колірній моделі, його гамут і контраст на чорному та білому
  contrast  Вимірює контраст WCAG 2 і APCA кольору на тлі
  gradient  Виводить рівномірно розташовані точки між двома кольорами
  harmony   Будує колесо кольорів або гармонійну схему з одного кольору
  mix       Змішує два кольори, як color-mix() у CSS
  name      Називає колір: назва відтінку, крок кола, найближчий запис кожного іменованого набору та палітри
  scale     Будує рампу світлоти 100…900 або кроки, що досягають співвідношень контрасту на тлі
  spectrum  Виводить видимий спектр: колір, частоту та енергію фотона для кожної довжини хвилі

Команди палітри:
  apply     Збирає кожну палітру конфігурації хоста й записує всі її цілі
  build     Визначає кожен тег палітри, вимагає від кожного його рівня контрасту й звітує
  convert   Перетворює тему застосунку в інший формат, колір за кольором
  env       Друкує кожен тег варіанта палітри як змінні оболонки
  example   Перелічує приклади палітр, які постачає relmu, або друкує одну, щоб почати свою
  fix       Робить так, щоб тема застосунку відповідала кожному рівню контрасту, у її власному форматі
  fmt       Переписує кожен колір палітри як канонічний oklch()
  generate  Створює темну й світлу палітру з початкового кольору, набору кольорів або зображення
  inspect   Описує кожен колір палітри та підсумовує кожен варіант
  pack      Показує й перевіряє пакети, які знаходить relmu
  recolor   Перефарбовує зображення в палітру або записує відображення як Hald CLUT
  use       Оформлює ваші застосунки палітрою й перемикає їх на неї

Команди інструментів:
  check-updates  Порівнює цю версію з останнім випуском (один запит HTTPS до kiota.ch)
  completion     Виводить скрипт автодоповнення для bash, zsh або fish
  glossary       Пояснює слова про колір і relmu, які вживають довідка та звіти
  help           Показує довідку relmu або однієї команди, або пояснює слово
  notices        Друкує ліцензії та повідомлення про код і дані, які постачає relmu

Прапорці:
      --format human|json|yaml|markdown|tsv  формат виводу: human для термінала, json або yaml для скриптів, markdown для документів, tsv для одного запису через табуляцію на рядок (типово human)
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
