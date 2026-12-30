<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../USAGE.md) · [Español](../es/USAGE.md)

# Використання

## relmu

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

## Кольори, які читає relmu

relmu перетворює, змішує, масштабує та перевіряє контраст кольорів у командному рядку й у вигляді пакетів Go.

Кожна команда приймає будь-який колір CSS: hex (`#eab308`, `#f00`, `#eab30880`), назву CSS (`gold`, `rebeccapurple`,
`transparent`), `rgb()`, `hsl()`, `oklch()` або `oklab()`, з `/ alpha` або без нього. Беріть у лапки колір, що містить
`#`, пробіли чи дужки, щоб оболонка передала його цілим: `relmu color 'oklch(70% 0.3 150)'`.

relmu записує колір як `oklch(L% C H)`, округлений до двох знаків для L і H та до чотирьох для C.

## Команди та спільні опції

Вивід у наведених нижче прикладах англійською; програма друкує його мовою користувача (`LANG=uk`).

| Команда | Що робить |
|---|---|
| `relmu color` | показує колір в усіх нотаціях, його гамут і контраст на чорному та білому |
| `relmu contrast` | вимірює контраст WCAG 2 і APCA кольору на тлі |
| `relmu gradient` | виводить рівномірно розташовані точки між двома кольорами |
| `relmu harmony` | будує колірне коло або гармонійну схему з одного кольору |
| `relmu mix` | змішує два кольори, як `color-mix()` у CSS |
| `relmu scale` | будує рампу світлоти 100…900 або кроки, що досягають співвідношень контрасту на тлі |
| `relmu build` | визначає кожен тег палітри, вимагає від кожного його рівня контрасту й виводить звіт |
| `relmu fmt` | переписує кожен колір палітри як канонічний `oklch()` |
| `relmu convert` | перетворює тему застосунку в інший формат або в палітру, колір за кольором |
| `relmu packs` | показує пакети, які знаходить relmu, і звідки походить кожен |
| `relmu check-updates` | порівнює цю версію з останнім випуском (один запит HTTPS до kiota.ch) |
| `relmu completion` | виводить скрипт автодоповнення для bash, zsh, fish або PowerShell |

Прапорці, які приймає кожна команда:

- `--json`: JSON з відступами замість тексту, для скриптів. Типово: текст.
- `--color auto|always|never`: зразки кольору в truecolor поруч із кольорами. `auto` (типове значення) друкує їх лише
  у терміналі й ніколи, якщо задано `NO_COLOR`, `RELMU_NO_COLOR` або `TERM=dumb`; `FORCE_COLOR` їх вмикає.
- `-q`, `--quiet`: лише основний результат, одне значення в рядку.
- `-v`, `--verbose`: записує кожне рішення в stderr. Не можна поєднувати з `--quiet`.
- `-h`, `--help`; `-V`, `--version`.

Повідомлення залежать від `LANGUAGE`, `LC_ALL`, `LC_MESSAGES` або `LANG`: англійська, іспанська й українська входять
до складу виконуваного файлу.

## Команди кольору

### `relmu color`

```text
relmu color <colour> [--json]
```

```console
$ relmu color 'oklch(70% 0.3 150)'
oklch(70% 0.3 150)
  oklab  oklab(70% -0.2598 0.15)
  hex    #00cb00
  rgb    rgb(0 203 0)
  hsl    hsl(120 100% 39.84%)
  outside sRGB; CSS gamut mapping gives oklch(70.91% 0.2103 147.07) (#00c248), ΔE 0.0910
  on black: WCAG 8.81:1, APCA Lc -55.9
  on white: WCAG 2.38:1, APCA Lc 46.2
```

`hex`, `rgb` і `hsl` кольору поза sRGB обрізаються окремо для кожного каналу; відображений колір у наступному рядку —
це відображення гамута CSS Color 4, яке краще зберігає відтінок і світлоту. Контраст вимірюється на відображеному
кольорі. Munsell і Pantone залишено поза вбудованими моделями: relmu не постачає жодної проприєтарної колірної
системи. Власний набір Munsell, створений користувачем, замість цього може забезпечити необовʼязкове коло гармонії
нижче.

### `relmu harmony`

```text
relmu harmony <colour> [--wheel oklch|ryb|munsell] [--scheme SCHEME] [--format FORMAT]
```

```console
$ relmu harmony red --wheel ryb --scheme complementary
  base        oklch(62.8% 0.2577 29.23)   #ff0000
  complement  oklch(86.64% 0.2948 142.5)  #00ff00
```

OKLCH — типове коло, з перцептивно рівномірними кроками відтінків. RYB слідує малярському колу, де доповненням
червоного є зелений, використовуючи працю Sugita та Takahashi
[`Computational RYB Color Model and its Applications`](https://doi.org/10.11371/tievciieej.5.2_110) (2017). Munsell
пропонується лише тоді, коли користувацький набір іменованих кольорів `munsell` встановлено в
`$XDG_DATA_HOME/relmu/names/` або в `names/` пакета, з принаймні двома записами в порядку відтінків; relmu ніколи не
постачає ці проприєтарні дані.

Якщо опустити `--scheme`, виводить 24 кроки по 15 градусів навколо вхідного кольору. Схеми: `complementary` (180°),
`split-complementary` (150° і 210°), `analogous` (±30°), `triadic` (120° і 240°), `square` (кроки по 90°), `rectangle`
(60°, 180° і 240°), і `monochromatic` (рампа світлоти 100…900). `--format json`, `yaml` і `tsv` дають ті самі кольори
як машиночитані рядки.

### `relmu contrast`

```text
relmu contrast <foreground> <background> [--tier body|text|dim|legible] [--json]
```

```console
$ relmu contrast '#777' '#888' --tier legible
oklch(56.93% 0 0)  oklch(62.68% 0 0)
  WCAG 2 ratio  1.26:1
  APCA Lc       0.0
  passes        no tier
  FAILS         legible (needs WCAG 3 and Lc 30)
```

Пара досягає рівня, коли і її співвідношення WCAG, і абсолютне значення APCA Lc досягають порога:

| Рівень | WCAG 2 | APCA Lc |
|---|---|---|
| `body` | 7 | 75 |
| `text` | 4.5 | 60 |
| `dim` | 3 | 45 |
| `legible` | 3 | 30 |

APCA Lc має знак: додатний для темного тексту на світлому тлі, відʼємний для світлого тексту на темному. Без `--tier`
команда завжди завершується з кодом 0.

### `relmu mix`

```text
relmu mix <colour> <colour> [--amount 0…100] [--space srgb|oklab|oklch]
```

```console
$ relmu mix gold white --amount 60
mix    oklch(95.47% 0.0729 95.33)   #fff0b9
```

`--amount` — частка другого кольору (типово 50). `--space` типово `oklab`; `oklch` іде коротшим шляхом по колу
відтінків, а сірий бере відтінок іншого кольору, як і в CSS.

### `relmu scale`

```text
relmu scale <colour> [--on <background> [--ratio R]…]
```

```console
$ relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
3:1    oklch(62.31% 0.188 259.81)   #3b82f6
4.5:1  oklch(57.4% 0.188 259.81)    #2b72e5
7:1    oklch(47.2% 0.188 259.81)    #0352c2
```

Без `--on` виводить кроки 100…900: відтінок і хроматичність зберігаються, світлота OKLCH спадає від 95% до 25% рівними
кроками, а хроматичність зменшується там, де крок вийшов би за межі sRGB. З `--on` кожен крок — це світлота, найближча
до власної світлоти кольору, що досягає співвідношення (типово 3, 4.5 і 7).

### `relmu gradient`

```text
relmu gradient <from> <to> [--steps N] [--space srgb|oklab|oklch]
```

```console
$ relmu gradient black gold --steps 3
1      oklch(0% 0 95.33)            #000000
2      oklch(44.34% 0.0911 95.33)   #635200
3      oklch(88.68% 0.1822 95.33)   #ffd700
```

`--steps` типово дорівнює 5, `--space` — `oklch`.

## Палітри

Палітра — це файл YAML з кольорами та тегами, яким вони служать, окремо для кожного варіанта. `relmu build` визначає
кожен тег, який знає словник, зсуває світлоту кожного тега, що нижчий за свій рівень контрасту, доки той не буде
досягнуто, і звітує про зроблене.

```yaml
version: 1
name: Ember
colors:
  ink: "#1b1b1f"
  paper: "#f7f3ea"
  ember: oklch(68% 0.16 45)
  ash: "#8a8178"
variants:
  dark:
    kind: dark
    soul: {normal: ember, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: "mix(ink, ash, 8)"}
      fg: {value: paper}
      accent: {value: ember, serves: [orange]}
      comment: {value: ash}
pairs:
  - {fg: fg, bg: bg-selection, tier: text}
```

- `colors`: будь-який колір CSS. `relmu fmt` переписує їх як `oklch()`.
- `variants`: кожен оголошує `kind: dark` або `light`, `soul` і свої кольори по порядку. Значення — це назва кольору,
  колір CSS або `mix(a, b, percent-of-b[, srgb|oklab|oklch])`, типово `oklab`. Колір служить власній назві та кожному
  тегу з `serves`; перший колір, що заявив тег, стає його власником.
- `soul`: назви відтінків, яким не служить жоден колір (red, orange, yellow, green, teal, cyan, blue, indigo, purple,
  magenta, pink і кожен двійник із `bright-`), генеруються зі світлотою та хроматичністю `normal` і `bright`.
- Тег, якому ніщо не служить, переходить по словнику: `info` питає `blue`, потім `cyan`, потім `accent`. Теги кола
  `h000`, `h015` … `h345` відповідають оголошеним кольором на цьому кроці, а за його відсутності — згенерованим.
- `pairs`: жорсткі пари; передній план має досягти рівня на цьому тлі.
- `tiers`, `floors`, `surfaces`: перевизначають рівень тега, пороги рівня або тла, які мусить пройти кожен тег із
  рівнем (типово `bg` і `bg-line`). Варіант може перевизначити `tiers` і `floors` лише для себе.

Схеми: `schema/palette-v1.json`, `schema/rule-pack-v1.json`, `schema/config-v1.json`.

### `relmu build`

```text
relmu build <palette.yaml|-> [--dry-run] [--vocabulary FILE] [--rules DIR] [--json] [--quiet]
```

```console
$ relmu build ember.yaml
# Ember palette report

## dark

| tag | colour | source | WCAG | APCA Lc | tier | ok |
|---|---|---|---|---|---|---|
| accent | `#ff9c6e` | accent = ember | 8.36 | 61 | text | yes |
| accent-strong | `#ff9c6e` | via accent | 8.36 | 61 | text | yes |
| ansi-black | `#1b1b1f` | via bg-element | 1.00 | 0 |  |  |
…
Lightness nudges:

- accent: L 68.0% → 78.5% for text
- comment: L 60.9% → 64.2% for ambient
…
$ relmu build ember.yaml --quiet
0
```

Звіт перелічує кожен тег із його співвідношенням WCAG і APCA |Lc| на `bg`, кожну пару, чотири найближчі пари відтінків
і кожен зсув світлоти. `--json` додає назву відтінку та крок кола для кожного кольору й мʼякий вердикт `distinct` для
кожної пари відтінків. `--quiet` виводить кількість збоїв.

Рівні (співвідношення WCAG / APCA |Lc|): `body` 7/75, `text` 4.5/60, `dim` 3/45, `legible` 3/30; ролі синтаксису
використовують `critical` 7/75, `structural` 5.5/65, `semantic` 4.5/60, `contextual` 3.5/50 і `ambient` 3/38, тож
коментарі тримаються нижче за ключові слова. Рівні, поверхні та перевірка відмінності — це пакети правил CEL: пакет
із тією самою назвою в `$XDG_CONFIG_HOME/relmu/rules/` замінює вбудований.

### `relmu fmt`

```text
relmu fmt <palette.yaml|->... [--dry-run]
```

```console
$ relmu fmt --dry-run ember.yaml
ember.yaml: would rewrite (3 colours)
$ relmu fmt - < ember.yaml
…
colors:
  ash: "oklch(60.85% 0.0173 67.49)"
  ember: "oklch(68% 0.16 45)"
  ink: "oklch(22.38% 0.0077 285.76)"
  paper: "oklch(96.48% 0.0127 86.83)"
…
```

`fmt` зберігає коментарі, сортує кольори палітри за назвою й ніколи не змінює порядок кольорів варіанта. Другий запуск
нічого не змінює.

### `relmu convert`

```text
relmu convert <theme-file|-> (--to <format|relmu> | --templates DIR) [--from FORMAT] [--option KEY=VALUE]… [--output DIR] [--json] [--quiet]
```

```console
$ relmu convert 'Ember Dark.colorscheme' --to relmu --quiet
version: 1
name: Ember
colors:
  bg: '#1b1b1f'
  bg-intense: '#1b1b1f'
  bg-faint: '#1b1b1f'
  fg: '#f7f3ea'
…
$ relmu convert 'Ember Dark.colorscheme' --to opencode > ember.json
# Ember palette report
…
```

`convert` зберігає кожен колір так, як його оголошує файл: нічого не підправляється. Формат вхідних даних береться із
суфікса файлу (`.colorscheme` — це `konsole`) або з `--from`, якого потребує читання stdin. Один вихідний файл іде в
stdout, кілька потребують `--output DIR`. Звіт про контраст іде в stderr (JSON із `--json`, нічого з `--quiet`) і ніколи
не змінює код завершення; лише експортер, що відмовляється від кольору, як `dircolors` нижче за `text`, завершується з
кодом 4. `--option KEY=VALUE` налаштовує формат `--to`, як `options` налаштовує ціль конфігурації хоста; формат без
опцій відхиляє будь-яку.

`--templates DIR` рендерить репозиторій шаблонів [Tinted Theming](https://github.com/tinted-theming/home) замість `--to`
(builder 0.11.2: `templates/config.yaml` і його файли `.mustache`), наприклад `tinted-terminal` або `tinted-vim`.
Кожен шаблон base16 і base24 рендериться один раз для кожного варіанта, кожен файл — за шляхом, який називає його
`filename` (або застарілі `output` і `extension`), у `--output`; шаблони Tinted8 пропускаються. Схема base16 заповнює
яскраві слоти base24 власними кольорами, а `base10`/`base11` (темніші тла) без власних значень беруть `bg`.

| Формат | Читає | Суфікс |
|---|---|---|
| `alacritty` | кольори Alacritty у TOML; `0x`-hex читається, ключові слова на кшталт `CellForeground` лишаються резервному варіанту | `.toml` |
| `base16` | схеми base16, base24 і Tinted8 (YAML) | `.yaml`, `.yml` |
| `css` | користувацькі властивості: блоки `[data-theme]`, інакше `:root` і його двійник `prefers-color-scheme`; `var()` розкриваються | `.css` |
| `dtcg` | один файл Design Tokens (2025.10): кожен токен `color`, аліаси розкриті, ім’я — його шлях без спільних груп | `.tokens.json`, `.tokens` |
| `foot` | `[colors-dark]`, `[colors-light]` і старіший `[colors]` (темний) у foot | `.ini` |
| `ghostty` | теми Ghostty; суфікса вони не мають, тож формат називають через `--from ghostty` | немає |
| `iterm2` | пресети iTerm2, один режим або по одному `(Dark)` і `(Light)`; лише sRGB | `.itermcolors` |
| `jetbrains` | схеми редактора; те, що схема пропускає, береться з вбудованих Default або Darcula | `.icls` |
| `kitty` | теми kitty, названі рядком `## name:` | `.conf` |
| `konsole` | кольорові схеми Konsole | `.colorscheme` |
| `opencode` | теми OpenCode, V1 (`defs`/`theme`) і V2 (`base` зі сходинками відтінків) | `.json` |
| `pywal` | `colors.json` від pywal | `.json` |
| `terminal-sexy` | JSON-експорти terminal.sexy | `.json` |
| `vscode` | кольорові теми VS Code: кольори workbench, `tokenColors`, `semanticTokenColors` | `-color-theme.json`, `.json` |
| `warp` | теми Warp; `details` задає вид | `.yaml`, `.yml` |
| `wezterm` | файли кольорових схем WezTerm, названі за `[metadata]` | `.toml` |
| `windows-terminal` | кожна схема JSON-фрагмента чи `settings.json` (коментарі дозволені) або один об’єкт схеми | `.json` |

Формати зі спільним суфіксом (`.json`, `.toml`, `.yaml`) розрізняються за ключами. Кожен слот обслуговує теги, які
випливають із його призначення (тло `bg`, ANSI-колір 1 `red`, токен `keyword` — `keyword`), тож імпортована тема
будується й експортується без ручних правок. Тема, що нічого не називає, отримує назву за своїм файлом.

## Конфігурація хоста

`$XDG_CONFIG_HOME/relmu/config.yaml` називає палітри за шляхом і цілі, що з них створюються; відсутній файл означає, що
їх немає. Ціль, яка просить `dark`, бере варіант, який запис палітри позначає як `dark`, а за його відсутності — перший
темний варіант; ціль без `variant` створює темний і світлий варіанти в одному файлі (OpenCode містить обидва).

`relmu build` для палітри зі списку записує кожну з її цілей, коли звіт пройдено: увесь файл `output` або лише рядки між
`markers` у ньому. Ціль, що створює кілька файлів (JetBrains без `variant`, по одному `.icls` на варіант), розглядає
`output` як каталог і записує кожен файл під його власним іменем усередині; `markers` потребують одного файлу. Доки тег
чи пара лишається нижче свого рівня, нічого не записується; `--dry-run` називає файли, які змінилися б. Формати:
`konsole`, `jetbrains` (`.icls`), `opencode`, `dircolors` (інверсія кольорів для кольорових тл,
відхиляється нижче `text`), `preview` (HTML), `base16` і `base24`
(YAML зі схемами Tinted Theming), а також `css`, `dtcg` і термінали `alacritty`, `foot`, `ghostty`, `kitty`, `warp`,
`wezterm` та `windows-terminal`, а також редактори `neovim`, `vim`, `helix`, `zed`, `sublime` і `vscode`.

Термінали записують тло, колір тексту, курсор, виділення та 16 кольорів ANSI; текст курсора, виділений текст і приглушені
кольори Alacritty та foot — лише коли палітра обслуговує `cursor-text`, `selected-text` або `faint-<ANSI tag>`.
`alacritty`, `wezterm` (`<slug>-<variant>.toml`), `kitty` (`.conf`) і `warp` (`.yaml`) записують по одному файлу на
варіант; `ghostty` так само, під назвою `<Name> <Variant>`, як її приймає `theme = light:…,dark:…`. `foot` записує
`<slug>.ini` із `[colors-dark]` і `[colors-light]` для `include=`; `windows-terminal` записує `<slug>.json` —
фрагмент з усіма варіантами під `schemes`.

Редактори відображають кожну роль синтаксису на власні групи: `neovim` записує `<slug>-<variant>.lua` для `colors/`
(класичні групи, кожне захоплення Tree-sitter і кожну групу `@lsp.type.*` словника та 16 кольорів терміналу), `vim`
записує `<slug>-<variant>.vim` (hex для GUI плюс найближчий індекс xterm-256 для `cterm`), `helix` записує
`<slug>-<variant>.toml` для `themes/`, `zed` записує `<slug>.json` — одну родину тем з усіма варіантами, `sublime`
записує `<slug>-<variant>.sublime-color-scheme`, а `vscode` записує `<slug>-<variant>-color-theme.json` з `tokenColors`
і `semanticTokenColors` (Cursor, Windsurf і VSCodium читають той самий файл). Ключові слова виділено жирним, коментарі
та константи — курсивом.

`css` записує `<slug>.css`, де кожен тег — це `--<prefix>-<tag>`: перший варіант у `:root`, перший варіант іншого виду в
`@media (prefers-color-scheme: …)`, кожен варіант у `[data-theme="<variant>"]` (перемикач на сторінці переважає над ОС),
кожен блок зі своїм `color-scheme`, значення в `oklch()` і резервний sRGB hex усередині
`@supports not (color: oklch(0% 0 0))`. Опція `prefix` (типово slug палітри; порожня дає `--<tag>`). `dtcg` записує
`<slug>-<variant>.tokens.json` на варіант (`colorSpace: oklch` із резервним `hex`) і, для кількох варіантів,
`<slug>.resolver.json`, чий модифікатор `theme` їх перемикає.

```yaml
version: 1
palettes:
  ember: {path: ~/palettes/ember.yaml, dark: dark}
targets:
  - {name: konsole, palette: ember, variant: dark, format: konsole, output: ~/.local/share/konsole/Ember.colorscheme}
  - {name: opencode, palette: ember, format: opencode, output: ~/.config/opencode/themes/ember.json}
  - {name: ls, palette: ember, variant: dark, format: dircolors, output: ~/.dircolors}
  - {name: web, palette: ember, format: css, output: ~/src/site/ember.css, options: {prefix: ui}}
rings:
  daynight: [ember/dark, ember/light]
```

## Оголошені цілі

Застосунок, для якого в relmu немає формату, не потребує коду на Go: файл цілі в `$XDG_CONFIG_HOME/relmu/targets/`
(або `--targets DIR` для `build` і `convert`) називає файли, які він створює, а його `name` відтоді працює як формат у
цілях конфігурації хоста та в `convert --to`. `template` кожного артефакту лежить поруч із файлом цілі; суфікс
`.mustache` вибирає Mustache, будь-який інший — Go `text/template`. Назва `file` теж є шаблоном, тож один артефакт може
записувати файл для кожного варіанта; `kind: dark` або `light` обмежує його цими варіантами. `extends` успадковує
артефакти іншої цілі, а артефакт із тим самим `file` замінює успадкований. Схема — `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

Із `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` у конфігурації
хоста `relmu build ember.yaml` записує:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Шаблони бачать `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` і `colors`, кожен тег
словника з його фільтрами без параметрів (`{{colors.bg.hex}}` у Mustache). Шаблони Go отримують ще `tag`, що вибирає
будь-який тег через його ланцюжок підстановки, і всі кольорові фільтри: `hex`, `hex_no_hash`, `hex_upper`, `rgb`,
`rgba ALPHA`, `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`. Шаблон ніколи не читає інший файл,
а змінна, що не розв’язується, спричиняє помилку рендерингу в обох рушіях. Назва `relmu` зарезервована для
`convert --to relmu`.

## Пакети

Пакет збирає цілі, їхні шаблони, пакети правил, іменовані набори та палітри в одному каталозі, щоб ними можна було
ділитися й версіонувати разом. relmu знаходить кожен каталог із `pack.yaml` у `$XDG_CONFIG_HOME/relmu/packs/`,
`$XDG_DATA_HOME/relmu/packs/` і `.relmu/packs/` проєкту — найближчого з поточного каталогу та його батьківських, що
містить `.relmu/`; назва пакета, що трапляється у двох місцях, є помилкою, яка називає обидва. Вміст лежить у фіксованих
підкаталогах:

- `targets/` (оголошені цілі та їхні шаблони) і `rules/` (пакети правил) додаються до `build` і `convert` поряд із
  `--targets` і `--rules`. Цілі з усіх каталогів утворюють одну множину, тож `extends` сягає цілі власної або іншого
  пакета; ціль чи пакет правил, оголошені двічі, є помилкою, яка називає обидва файли.
- `palettes/<name>.yaml` збирається як `relmu build pack:<pack>/<name>`, а `pack:<pack>/<name>` працює як `path`
  палітри в конфігурації хоста.
- `names/` лише рахується, доки relmu не читатиме іменовані набори.

`relmu packs --check` завантажує кожну ціль, пакет правил і палітру та завершується з кодом 2 на першій зламаній.
`RELMU_NO_PACKS=1` вимикає пакети. Схема — `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
schema: 1
name: kitty-extras
version: 1.0.0
licence: MIT
homepage: https://example.org/kitty-extras
```

```console
$ relmu packs
kitty-extras 1.0.0 (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```

## Коди завершення

| Код | Значення | Що робити |
|---|---|---|
| 0 | успіх | — |
| 1 | неочікувана помилка | повідомте про неї разом із командою, яку ви запускали |
| 2 | неправильне використання | запустіть команду з `--help` |
| 3 | не вдалося прочитати колір | повідомлення вказує позицію; запишіть колір як hex, назву CSS або функцію CSS |
| 4 | пара нижча за `--tier`, жодна світлота не досягає `--ratio`, `build` залишив тег чи пару нижче їхнього рівня, або експортер `convert` відмовився від кольору | оберіть інший колір, нижчий рівень або менше співвідношення; перегляньте рядки `NO` у звіті |
| 5 | `check-updates` не зміг зʼєднатися з kiota.ch після 3 спроб | перевірте мережу, збільшіть `--timeout` |

## relmu apply

```console
$ relmu apply --help
Збирає кожну палітру конфігурації хоста й записує всі її цілі.

apply збирає кожну палітру, яку конфігурація хоста ($XDG_CONFIG_HOME/relmu/config.yaml) перелічує з цілями, рендерить кожну ціль і потім записує їх усі. Нічого не записується, коли якась палітра має текст нижче свого рівня, коли дві цілі писали б той самий файл або ту саму ділянку маркерів, або коли файл, який relmu не писав, був би замінений без --force.

Після запису apply виконує хуки кожної цілі, чий файл змінився, у порядку конфігурації. Хук бачить кожен тег варіанта цілі як RELMU_<TAG>_HEX і RELMU_<TAG>_R, _G та _B (0–255), а також RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET і RELMU_OUTPUT. Завершується з кодом 8, коли хук не вдався або перевищив --hook-timeout; інші хуки все одно виконуються.

Слова, вжиті тут:
  tag          Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant      Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  tier         Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: яка палітра йде в який файл застосунку на цій машині.
  target       Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  hook         Команда, яку конфігурація хоста виконує після того, як relmu apply змінить файл цілі, наприклад та, що каже застосунку перезавантажити тему.
  rule pack    Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary   Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # оформи кожен застосунок, який перелічує конфігурація хоста
  relmu apply
  # сказати, які файли змінилися б і які хуки виконалися б, нічого не писати
  relmu apply --dry-run
  # замінює файли застосунків, які relmu не писав, без питання
  relmu apply --force
  # записує файли, але не виконує жодного хука
  relmu apply --no-hooks
  # дайте повільним хукам по хвилині
  relmu apply --hook-timeout 1m
  # з вашими пакетами правил, цілями й словником
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu apply [flags]

Прапорці:
  -n, --dry-run                рендерить цілі й каже, які файли змінилися б і які хуки виконалися б, нічого не записуючи
  -f, --force                  замінює файли цілей, яких relmu не записував, без запиту
  -h, --help                   показати цю довідку
      --hook-timeout duration  зупинити хук, що досі виконується після цього duration (типово 30s)
      --no-hooks               записує цілі, але не виконує жодного їхнього хука
      --rules каталог          каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог        каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary файл        файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-apply

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu build

```console
$ relmu build --help
Визначає кожен тег палітри, вимагає від кожного його рівня контрасту й звітує.

Для кожного варіанта build обчислює колір кожного тега (bg, fg, accent, red …): колір, що його обслуговує, інакше його запасний, інакше згенерований з тону. Далі перевіряє, що кожен текстовий тег лишається читабельним на кожному тлі, на якому лежить, коригуючи світлоту, де не вистачає.

Друкує підсумок із кожним тегом і текстом на тлі нижче їхнього рівня, повний звіт із --all або --format json, yaml чи markdown. Завершується з кодом 4, коли тег із рівнем або текст палітри на тлі лишається нижче свого рівня. Пакети правил у каталозі rules замінюють вбудовані з тією ж назвою. Використайте - щоб читати палітру зі stdin, example:<name> для прикладу палітри.

Якщо конфігурація хоста ($XDG_CONFIG_HOME/relmu/config.yaml) містить файл палітри, build записує кожну його ціль: цілий файл або ділянку між його маркерами; нічого не записується, доки щось залишається нижче свого рівня.

Слова, вжиті тут:
  tag                 Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  variant             Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  serves              У палітрі — теги, які колір заповнює понад той, під яким його записано: accent: {value: amber, serves: [yellow]} робить amber також yellow.
  fallback            Звідки бере колір тег, який жоден колір не обслуговує: info відступає до blue, потім cyan, потім accent.
  tone                Два кольори палітри, звичайний і яскравий, чию світлоту й насиченість копіює кожен згенерований відтінок.
  tier                Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  adjustment          Зміна, яку build робить із кольором, щоб текст лишався читабельним: світліше або темніше, доки не сягне свого рівня, або трохи насиченіше, щоб два відтінки розійшлися.
  text on background  Текстовий тег і тло, на якому він лежить, які разом мають сягнути рівня, як-от fg на bg-selection: виділений текст лишається читабельним.
  rule pack           Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: яка палітра йде в який файл застосунку на цій машині.
  target              Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  vocabulary          Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # чи кожен текст цієї палітри читабельний?
  relmu build ember.yaml
  # спробуйте приклад палітри, файл не потрібен
  relmu build example:beacon
  # лише один варіант, темний або світлий
  relmu build ember.yaml --variant dark
  # повний звіт: кожен тег, текст на тлі й коригування
  relmu build ember.yaml --all
  # сказати, які файли застосунків змінилися б, нічого не писати
  relmu build ember.yaml --dry-run
  # замінює файли застосунків, які relmu не писав, без питання
  relmu build ember.yaml --force
  # звіт як JSON, для скриптів
  relmu build ember.yaml --format json
  # читає палітру з конвеєра
  relmu build - < ember.yaml
  # з вашими пакетами правил, цілями й словником
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu build <palette.yaml> [flags]

Прапорці:
  -a, --all              друкує повний звіт: кожен тег, текст на тлі, схожий колір і коригування
  -n, --dry-run          сформувати цілі й повідомити, які файли змінилися б, без запису
      --variant variant  variant, який збудувати: назва, dark або light (типово всі варіанти)
  -f, --force            замінює файли цілей, яких relmu не записував, без запиту
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог  каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-build

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu check-updates

```console
$ relmu check-updates --help
Порівнює цю версію з останнім випуском (один запит HTTPS до kiota.ch).

Приклади:
  # чи є новіший relmu?
  relmu check-updates
  # лише відповідь, чекаючи до 30 секунд на повільній лінії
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

## relmu color

```console
$ relmu color --help
Показує колір у кожній колірній моделі, його гамут і контраст на чорному та білому.

Колір — це будь-який колір CSS: hex-код (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) або назва (gold). Під нотаціями йдуть гамути, що його містять, найближчі назви та те, наскільки він читабельний як текст на чорному й білому.

Кожен виведений запис можна прочитати назад як вхідні дані. Моделі: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Слова, вжиті тут:
  colour model  Спосіб записати колір числами: hex, rgb(), hsl(), oklch() і багато інших.
  gamut         Діапазон кольорів, які може показати екран або формат файлу.
  OKLCH         Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB          Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # hex-код у кожній нотації
  relmu color '#eab308'
  # назва CSS, лише її нотація OKLCH
  relmu color gold --to oklch
  # червоний широкого гамуту в HCT Material
  relmu color 'color(display-p3 1 0 0)' --to hct
  # усе як JSON, для скриптів
  relmu color 'oklch(70% 0.3 150)' --format json
  # одна нотація на рядок, через табуляцію
  relmu color teal --format tsv

Використання:
  relmu color <colour> [flags]

Псевдоніми:
  colour

Прапорці:
      --to модель  вивести лише цю модель кольору, напр. hct або display-p3
  -h, --help       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-color

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu contrast

```console
$ relmu contrast --help
Вимірює контраст WCAG 2 і APCA кольору на тлі.

Обидві кажуть, наскільки читабельний текст першого кольору на другому: WCAG 2 як відношення від 1:1 до 21:1, APCA як оцінку Lc. Далі contrast каже, для чого пара годиться, і для кожного застосування, для якого вона занадто тьмяна, — найближчий колір того ж відтінку, що підійшов би, з числами, яких він сягає, найближче тло натомість і найближчу читабельну пару.

Рівні — це пороги пакетів правил, від найсуворішого (відношення WCAG / Lc APCA): body 7/75, text 4.5/60, dim 3/45, legible 3/30, і рівні синтаксичних ролей critical, structural, semantic, contextual та ambient. З --tier contrast перевіряє лише цей рівень: пара нижче нього завершується з кодом 4 і показує кольори, що його сягають.

Слова, вжиті тут:
  contrast ratio  Міра контрасту WCAG 2: від 1:1 (той самий колір) до 21:1 (чорний на білому).
  APCA            Accessible Perceptual Contrast Algorithm, новіша міра контрасту, налаштована на те, як люди читають.
  tier            Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  floor           Два числа, з яких складається рівень: відношення WCAG і Lc APCA.
  rule pack       Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
relmu glossary <word> розповість більше.

Приклади:
  # наскільки читабельний коричневий текст на кремовому?
  relmu contrast '#7a5c21' '#fcf9f0'
  # код 4, якщо gold на black не годиться для основного тексту
  relmu contrast gold black --tier body
  # лише числа, через табуляцію, для скриптів
  relmu contrast white '#3b82f6' --format tsv

Використання:
  relmu contrast <foreground> <background> [flags]

Прапорці:
      --tier tier  код 4, якщо пара не сягає цього tier: body, text, dim, legible, critical, structural, semantic, contextual або ambient
  -h, --help       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-contrast

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu convert

```console
$ relmu convert --help
Перетворює тему застосунку в інший формат, колір за кольором.

Формат — це файл теми одного застосунку (konsole, kitty, vscode …); список нижче позначає ті, які relmu також читає. --to relmu перетворює будь-яку тему на палітру, яку можна редагувати, перевіряти й збирати.

Імпортує файл у форматі, який називає його суфікс (або --from), зберігає кожен колір як оголошено й експортує його через --to; --to relmu пише палітру relmu. Один вихідний файл іде в stdout; формату, що пише кілька, потрібен --output, інакше convert зупиняється з помилкою використання, називаючи їх, ще до запису. Кольори нижче їхнього рівня рахуються в stderr і ніколи не змінюють код виходу; експортер, що відмовляє колір, завершується з кодом 4. Використайте - з --from, щоб читати stdin.

Палітра relmu (палітра .yaml, example:<name>, pack:<pack>/<palette> або --from relmu) розв’язується так само, як у build, разом із коригуваннями, тож файли дорівнюють тому, що пише build.

--templates рендерить репозиторій шаблонів Tinted Theming замість --to: кожен шаблон base16 і base24, кожен файл за власним шляхом у --output.

Формати (← також читаються --from), із застосунками, які relmu use оформлює через них:
  aco ←
  alacritty ←         Alacritty
  base16 ←
  base24
  css ←
  dircolors           dircolors (ls colours)
  dtcg ←
  foot ←              foot
  ghostty ←           Ghostty
  gpl ←               GIMP, Inkscape
  gtk3
  gtk4
  helix               Helix
  hyprland
  jetbrains ←         JetBrains IDEs
  kde
  kitty ←             kitty
  konsole ←           Konsole
  neovim              Neovim
  opencode ←          OpenCode
  preview
  qt
  sublime             Sublime Text
  term-svg
  vim                 Vim
  vscode ←            VS Code
  wallpaper
  warp ←              Warp
  waybar
  wezterm ←           WezTerm
  windows-terminal ←
  zed                 Zed
  iterm2 ←            (лише читання)
  pywal ←             (лише читання)
  terminal-sexy ←     (лише читання)

Слова, вжиті тут:
  tier        Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  target      Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  base16      Стандарт тем із 16 пронумерованих кольорів (base00 … base0F), які читають сотні шаблонів застосунків; base24 додає ще вісім.
  palette     YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  rule pack   Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
  pack        Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  adjustment  Зміна, яку build робить із кольором, щоб текст лишався читабельним: світліше або темніше, доки не сягне свого рівня, або трохи насиченіше, щоб два відтінки розійшлися.
relmu glossary <word> розповість більше.

Приклади:
  # схема Konsole як тема OpenCode, у stdout
  relmu convert ember-dark.colorscheme --to opencode
  # будь-яка тема як палітра relmu для редагування й збирання
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # приклад палітри як теми kitty, одна на варіант
  relmu convert example:dusk --to kitty --output out/
  # з конвеєра, називаючи вхідний формат
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # Власні властивості CSS із вашим префіксом
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # у каталог, замінюючи файли з попереднього запуску
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # кожен шаблон base16 з копії Tinted Theming
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # з вашими цілями, пакетами правил і словником
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu convert <theme-file> [flags]

Прапорці:
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output directory      directory, куди писати вихідні файли, або `file` (шлях із суфіксом) для однофайлового формату; - або нічого — stdout
      --to формат             формат виводу або relmu для палітри
  -f, --force                 замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help                  показати цю довідку
      --option ключ=значення  параметр формату як ключ=значення, наприклад prefix=ember для css (можна повторювати)
      --rules каталог         каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог       каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --templates каталог     каталог шаблонів Tinted Theming для рендерингу замість --to (шаблони base16 і base24)
      --vocabulary файл       файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-convert

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu env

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

## relmu example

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

## relmu fix

```console
$ relmu fix --help
Робить так, щоб тема застосунку відповідала кожному рівню контрасту, у її власному форматі.

Для теми, яку ви не робили, як-от завантаженої для термінала, чий текст важко читати на її тлі.

Імпортує файл так само, як convert, переносить кожен колір нижче його рівня на найближчу світлоту, що проходить (насиченість і відтінок зберігаються), друкує кожен перенос у stderr і записує тему назад у її власному форматі або у --to. Один вихідний файл іде в stdout, кільком потрібен --output. --format json або yaml натомість друкує звіт: у stderr поряд із темою або в stdout, коли --output пише тему у файли. Завершується з кодом 4 і нічого не пише, коли тег або текст на його тлі не може сягнути свого рівня. Використайте - з --from, щоб читати stdin.

--dry-run нічого не пише й каже, які кольори пересунулися б і які теґи записаного файлу лишилися б нижче свого рівня; --check ще й виходить із кодом 4, коли щось пересунулося б, для CI.

Слова, вжиті тут:
  tier                Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  tag                 Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  text on background  Текстовий тег і тло, на якому він лежить, які разом мають сягнути рівня, як-от fg на bg-selection: виділений текст лишається читабельним.
  lightness           Наскільки світлим виглядає колір: від 0 % (чорний) до 100 % (білий).
  chroma              Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  hue                 До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  target              Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  rule pack           Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary          Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # зробити схему Konsole читабельною, той самий формат
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # виправте його й запишіть тему kitty
  relmu fix ember-dark.colorscheme --to kitty
  # з конвеєра, називаючи вхідний формат
  relmu fix --from konsole - < ember-dark.colorscheme
  # сказати, які кольори пересунулися б, нічого не писати
  relmu fix ember-dark.colorscheme --dry-run
  # завершитися помилкою, коли тему треба виправити, для CI
  relmu fix ember-dark.colorscheme --check
  # у каталог, замінюючи файли з попереднього запуску
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # з вашими цілями, пакетами правил і словником
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu fix <theme-file> [flags]

Прапорці:
      --check                 як --dry-run, але з кодом 4, коли якийсь колір пересунувся б
  -n, --dry-run               сказати, які кольори пересунулися б і які теґи лишилися б нижче свого рівня, нічого не пишучи
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output каталог        каталог, до якого записати вихідні файли; - або none — stdout
      --to формат             формат виводу (типово: формат вхідного файлу)
  -f, --force                 замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help                  показати цю довідку
      --option ключ=значення  параметр формату як ключ=значення, наприклад prefix=ember для css (можна повторювати)
      --rules каталог         каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог       каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary файл       файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-fix

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu fmt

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

## relmu generate

```console
$ relmu generate --help
Створює темну й світлу палітру з початкового кольору, набору кольорів або зображення.

Запускає динамічну схему кольорів Material на початковому кольорі (зображення дає колір, який обирає її оцінювач) і записує палітру relmu: поверхні, текст, акцент і помилку зі схеми, тони, з яких генерується кожен відсутній відтінок, а warning і success обрані так, щоб кольори стану лишалися розрізненними за симуляції сприйняття кольорів. Аргумент — колір, список кольорів або файл зображення; --from-color, --from-colors і --from-image кажуть це прямо. У терміналі generate показує кольори палітри для кожного варіанта; через конвеєр, з --format yaml або в --output (як <name>.yaml) записує палітру. Завершується з кодом 4 і нічого не пише, коли тег або текст на його тлі лишається нижче свого рівня. Зображення — PNG, JPEG, GIF, WebP або TIFF; - читає stdin.

--from-colors натомість зберігає кожен заданий колір точно: найтемніший і найсвітліший — це bg і fg (поміняні місцями у світлому варіанті), нейтральні близькі до bg обслуговують теги поверхонь, а решта — теги тексту, кожен хроматичний колір — своє найближче ім’я відтінку, а найбільш хроматичний стає акцентом і тоном, з якого генерується кожен відсутній відтінок. Список — це кольори CSS, розділені комами, пробілами або рядками; - читає його з stdin. --style і --chroma не діють.

Стилі: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Набори насиченості, від найменшої: industrial, subtle, muted, normal, vibrant.

Слова, вжиті тут:
  seed colour               Єдиний колір, з якого relmu generate будує цілу палітру.
  Material                  Система кольорів Material Design 3 від Google, яка виводить цілу схему з одного початкового кольору.
  tone                      Два кольори палітри, звичайний і яскравий, чию світлоту й насиченість копіює кожен згенерований відтінок.
  chroma                    Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  tag                       Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  serves                    У палітрі — теги, які колір заповнює понад той, під яким його записано: accent: {value: amber, serves: [yellow]} робить amber також yellow.
  hue                       До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  tier                      Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  text on background        Текстовий тег і тло, на якому він лежить, які разом мають сягнути рівня, як-от fg на bg-selection: виділений текст лишається читабельним.
  status colours            Теги з протилежними значеннями, як-от error, warning і success або додані й видалені рядки.
  variant                   Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  colour-vision deficiency  Бачить менше різниці кольорів, ніж більшість людей.
  rule pack                 Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary                Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # ціла палітра з одного кольору: побачити її, потім зберегти
  relmu generate '#eab308' > mine.yaml
  # з вашого шпалерного зображення
  relmu generate wallpaper.png
  # сказати прямо, що аргумент — це колір
  relmu generate --from-color '#eab308'
  # жвавіша схема з власною назвою
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # з вашого шпалерного зображення, приглушено, у каталог
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # зберігає точно ті кольори, які вже маєте
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # список кольорів з конвеєра
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # замінює попередню палітру, з вашими пакетами правил і словником
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu generate [<colour> | <colours> | <image>] [flags]

Прапорці:
      --from-color colour  початковий colour, будь-який колір CSS
      --from-colors list   list кольорів CSS, збережених як є; - читає stdin
      --from-image image   початкове image (PNG, JPEG, GIF, WebP або TIFF); - читає stdin
  -o, --output каталог     каталог, до якого записати вихідні файли; - або none — stdout
      --chroma preset      preset насиченості, який кожен згенерований відтінок бере з тонів (типово normal)
  -f, --force              замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help               показати цю довідку
      --name name          name палітри (типово: назва файлу зображення, інакше найближча назва кольору)
      --rules каталог      каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --style style        схема Material style (типово tonal-spot)
      --vocabulary файл    файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-generate

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu glossary

```console
$ relmu glossary --help
Пояснює слова про колір і relmu, які вживають довідка та звіти.

Без терміна — кожна стаття. Термін збігається з назвою або іншим написанням (lc знаходить APCA, cvd знаходить colour-vision deficiency); relmu help <term> робить те саме.

Приклади:
  # кожна стаття
  relmu glossary
  # що означають рівень і тон
  relmu glossary tier tone
  # те саме через help, з іншим написанням
  relmu help lc
  # кожна стаття як JSON, для інших інструментів
  relmu glossary --format json

Використання:
  relmu glossary [term]... [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-glossary

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu gradient

```console
$ relmu gradient --help
Друкує рівномірно розташовані точки між двома кольорами.

Обидва кінці включено. --space обирає шлях: oklch (типово) зберігає насиченість, обертаючись по колу відтінків, oklab іде прямо й може пройти близько сірого, srgb змішує сирі числа, як старі градієнти CSS.

Слова, вжиті тут:
  OKLCH  Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB   Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # п’ять точок від чорного до золота
  relmu gradient black gold --steps 5
  # прямий шлях, без обертання по колу відтінків
  relmu gradient red cyan --space oklab
  # лише кольори, один на рядок
  relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet

Використання:
  relmu gradient <from> <to> [flags]

Прапорці:
      --steps int      кількість точок, 2 або більше (типово 5)
  -h, --help           показати цю довідку
      --space простір  простір інтерполяції: srgb, oklab або oklch (типово oklch)

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-gradient

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu harmony

```console
$ relmu harmony --help
Будує колесо кольорів або гармонійну схему з одного кольору.

OKLCH — типове колесо з перцептивно рівномірними кроками відтінків. RYB спирається на колесо художника, де доповняльним до червоного є зелений. Munsell пропонується лише коли іменований набір munsell встановлено у вашому каталозі names або в пакеті; його записи мають бути впорядковані за колом відтінків. Якщо опустити --scheme, буде надруковано 24 кроки по 15 градусів; оберіть схему, щоб надрукувати її кольори.

Слова, вжиті тут:
  OKLCH      Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  named set  Список назв кольорів з їхніми кольорами (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  hue wheel  Коло відтінків 360°, розрізане на 24 кроки по 15°, з тегами h000, h015 … h345, для застосунків, що просять відтінок за кутом.
  pack       Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
relmu glossary <word> розповість більше.

Приклади:
  # 24 відтінки OKLCH навколо золота
  relmu harmony gold
  # тріадична схема художника
  relmu harmony red --wheel ryb --scheme triadic
  # 24 художні відтінки навколо червоного
  relmu harmony red --wheel ryb

Використання:
  relmu harmony <colour> [flags]

Прапорці:
      --scheme complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic  гармонійна scheme; опустіть, щоб надрукувати колесо з 24 кроками
      --wheel oklch|ryb|munsell                                                                    колір wheel: oklch (типово), ryb або munsell, коли його іменований набір встановлено (типово oklch)
  -h, --help                                                                                       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-harmony

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu inspect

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

## relmu mix

```console
$ relmu mix --help
Змішує два кольори як CSS color-mix().

--amount — частка другого кольору. --space обирає шлях між ними: oklab (типово) виглядає рівномірно для ока, oklch зберігає насиченість, обертаючись по колу відтінків, srgb змішує сирі числа червоного, зеленого й синього, як старий CSS, і приглушує середину.

Слова, вжиті тут:
  mix    Змішування двох кольорів: mix(a, b, 20) — це 20 % b у a.
  OKLCH  Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB   Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # 60 % білого в золото: пастельне золото
  relmu mix gold white --amount 60
  # червоний і синій, як змішував старий CSS
  relmu mix red blue --space srgb
  # зберігає насиченість через середину
  relmu mix red blue --space oklch

Використання:
  relmu mix <colour> <colour> [flags]

Прапорці:
      --amount відсоток  відсоток другого кольору, від 0 до 100 (типово 50)
      --space простір    простір інтерполяції: srgb, oklab або oklch (типово oklab)
  -h, --help             показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-mix

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu name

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

## relmu notices

```console
$ relmu notices --help
Друкує ліцензії та повідомлення про код і дані, які постачає relmu.

Приклади:
  # зберігає кожну ліцензію й атрибуцію у файл
  relmu notices > notices.txt

Використання:
  relmu notices [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-notices

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack

```console
$ relmu pack --help
Показує й перевіряє пакети, які знаходить relmu.

Пакет — це каталог додатків, які relmu знаходить сам, немов плагін: формати застосунків, правила, назви кольорів і палітри, якими хтось ділиться.

Пакет — це каталог із pack.yaml; його підкаталоги targets і rules додаються до build і convert, його підкаталог names додає іменовані набори (*.tsv) до relmu name, а палітра в його підкаталозі palettes збирається як pack:<pack>/<palette>. Пакети шукають у $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs і .relmu/packs найближчого каталогу вгору, що містить .relmu; назва, що трапляється двічі, є помилкою. RELMU_NO_PACKS=1 вимикає пакети.

Слова, вжиті тут:
  pack       Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  target     Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  rule pack  Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  named set  Список назв кольорів з їхніми кольорами (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
relmu glossary <word> розповість більше.

Приклади:
  # які пакети знаходить relmu і де
  relmu pack list
  # завантажує все, що вони містять, зупиняючись на першому зламаному файлі
  relmu pack check

Використання:
  relmu pack <команда> [прапорці]

Команди:
  check  Завантажує кожну ціль, пакет правил і палітру кожного пакета, зупиняючись на першому зламаному
  list   Показує пакети, які знаходить relmu, і звідки походить кожен

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-pack

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues

Запустіть relmu pack <команда> --help, щоб побачити прапорці команди.
```

## relmu pack check

```console
$ relmu pack check --help
Завантажує кожну ціль, пакет правил і палітру кожного пакета, зупиняючись на першому зламаному.

Приклади:
  # завантажує цілі, пакети правил, іменовані набори й палітри кожного пакета
  relmu pack check
  # записує кожен файл у міру читання
  relmu pack check --verbose

Використання:
  relmu pack check [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-pack-check

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack list

```console
$ relmu pack list --help
Показує пакети, які знаходить relmu, і звідки походить кожен.

Приклади:
  # кожен пакет із його ліцензією та вмістом
  relmu pack list
  # те саме як JSON, для скриптів
  relmu pack list --format json
  # лише назви пакетів
  relmu pack list --quiet

Використання:
  relmu pack list [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-pack-list

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu recolor

```console
$ relmu recolor --help
Перефарбовує зображення в палітру або записує відображення як Hald CLUT.

Кожен колір варіанта палітри є призначенням. Гаусів метод дає кожному пікселю середнє OKLab призначень, зважене на exp(−(ΔE/sigma)²), — м’яке змішування; nearest прив’язує його до найближчого призначення, для різких плоских кольорів. --keep-lightness зберігає світлоту кожного пікселя, тож затінення лишається. --hald записує те саме відображення як Hald CLUT PNG (рівень n: n² кроків на канал), який застосовують GIMP, darktable, ImageMagick і ffmpeg. Зображення — PNG, JPEG, GIF, WebP або TIFF; результат — PNG у stdout або в --output як <image>-<palette>-<variant>.png.

Слова, вжиті тут:
  palette     YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  variant     Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  Hald CLUT   Зображення, що кодує відображення кольорів.
  OKLCH       Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  ΔE          Наскільки різними виглядають два кольори.
  lightness   Наскільки світлим виглядає колір: від 0 % (чорний) до 100 % (білий).
  hue         До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  chroma      Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  rule pack   Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # перефарбовує шпалери в палітру
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # плоскі кольори: кожен піксель прив’язується до найближчого зі світлого варіанта
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # зберігає затінення, змінює лише кольори
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # м’якше змішування, що замінює попередній результат
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # те саме відображення як Hald CLUT для GIMP, darktable або ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # з вашими пакетами правил і словником
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Використання:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Прапорці:
      --hald level       записує Hald CLUT цього level (2…16) замість перефарбування зображення
  -o, --output каталог   каталог, до якого записати вихідні файли; - або none — stdout
  -p, --palette file     file палітри, чиї кольори бере зображення
  -f, --force            замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help             показати цю довідку
      --keep-lightness   зберігає світлоту кожного пікселя й відображає лише його відтінок і насиченість
      --method method    method: gaussian або nearest (типово gaussian)
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance   ширина гауса як distance в OKLab (типово 0.08)
      --variant variant  variant палітри (типово: перший)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-recolor

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu scale

```console
$ relmu scale --help
Будує шкалу світлоти 100…900 або кроки, що сягають потрібних відношень контрасту на тлі.

Шкала — це дев’ять відтінків одного кольору, 100 найсвітліший і 900 найтемніший, як їх називають системи дизайну на кшталт Tailwind; відтінок зберігається, а насиченість зменшується там, де екран не може показати відтінок. З --on relmu натомість знаходить відтінок, що сягає кожного відношення контрасту на тому тлі, для тексту, який має лишатися читабельним.

Слова, вжиті тут:
  lightness       Наскільки світлим виглядає колір: від 0 % (чорний) до 100 % (білий).
  hue             До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  chroma          Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  contrast ratio  Міра контрасту WCAG 2: від 1:1 (той самий колір) до 21:1 (чорний на білому).
relmu glossary <word> розповість більше.

Приклади:
  # дев’ять відтінків оранжевого
  relmu scale orange
  # сині, читабельні на білому при 3, 4.5 і 7 до 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # типові відношення на темному тлі
  relmu scale teal --on '#0c0e12'

Використання:
  relmu scale <colour> [flags]

Прапорці:
      --on тла                колір тла, з яким мають контрастувати кроки
      --ratio співвідношення  співвідношення WCAG, яке має досягти крок на --on (повторюване; типово 3, 4.5, 7)
  -h, --help                  показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-scale

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu spectrum

```console
$ relmu spectrum --help
Виводить видимий спектр: колір, частоту та енергію фотона для кожної довжини хвилі.

Екран не може показати чисте спектральне світло; кожен колір — це найнасиченіший колір sRGB відтінку цього світла.

Слова, вжиті тут:
  sRGB  Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # кожні 50 нм по видимому діапазону
  relmu spectrum --step 50
  # лише зелені, кожні 5 нм
  relmu spectrum --from 495 --to 570 --step 5
  # кожні 10 нм як JSON
  relmu spectrum --format json

Використання:
  relmu spectrum [flags]

Прапорці:
      --step nm  відстань між довжинами хвиль у nm (типово 10)
      --from nm  перша довжина хвилі в nm (типово 380)
  -h, --help     показати цю довідку
      --to nm    остання довжина хвилі в nm (типово 750)

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-spectrum

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```

## relmu use

```console
$ relmu use --help
Оформлює ваші застосунки палітрою й перемикає їх на неї.

use записує кожен варіант палітри як файли тем кожного застосунку там, де застосунок їх читає, і додає палітру та ці цілі до конфігурації хоста, тож пізніший relmu build перезапише їх. Кожна ціль, яку конфігурація хоста вже перелічує для палітри, теж перезаписується, тримаючи всі її застосунки на одній темі; --for обирає додані й переключені застосунки. Приклад палітри або палітру з пакета спершу копіюють у $XDG_CONFIG_HOME/relmu/palettes/, щоб ви її редагували; ваш власний файл лишається на місці.

Далі перемикає кожен застосунок на перший варіант або на --variant; застосунки, що йдуть за світлим чи темним налаштуванням системи, отримують обидва. Перемикання редагує власну конфігурацію застосунку, тож use питає один раз у терміналі; --yes перемикає без питання, --dry-run показує кожну зміну й не робить жодної. Без --for use пропонує застосунки, які знаходить на цій машині, у порядку таблиці (термінали, редактори, графіка, оболонки), позначаючи ті, що ще не мають каталогу конфігурації.

Слова, вжиті тут:
  palette      YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  variant      Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  pack         Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: яка палітра йде в який файл застосунку на цій машині.
  target       Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  rule pack    Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary   Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # оформи kitty і Zed вашою палітрою
  relmu use ember.yaml --for kitty,zed --yes
  # оформити кожен знайдений тут застосунок
  relmu use example:dusk --for all --yes
  # почніть із прикладу: скопійовано для редагування, потім використано
  relmu use example:dusk --for ghostty --yes
  # перемкнути на світлий варіант
  relmu use ember.yaml --for kitty --variant light --yes
  # показує, що змінилося б, нічого не змінюючи
  relmu use ember.yaml --for kitty,zed --dry-run
  # замінює файли тем, які relmu не писав
  relmu use ember.yaml --for kitty --yes --force
  # з вашими пакетами правил, цілями й словником
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu use <palette> [flags]

Прапорці:
  -n, --dry-run          сказати, що було б записано й переключено, нічого не змінюючи
      --for apps         apps, які додати й перемкнути, через кому, або all для кожного знайденого тут застосунку (типово: запитати серед знайдених)
  -f, --force            замінює файли тем, які relmu не писав, без питання
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог  каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --variant variant  variant, на який перемикаються застосунки (типово: перший)
      --vocabulary файл  файл словника замість убудованого
  -y, --yes              перемикає застосунки без питання

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-use

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
<!-- textlint-enable -->
