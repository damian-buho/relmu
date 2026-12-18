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
кольорі.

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
Build every palette of the host config and write all its targets.

apply builds each palette the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists with targets, renders every target, then writes them all. Nothing is written when any palette has text below its tier, when two targets would write the same file or the same marker region, or when a file relmu did not write would be replaced without --force.

After writing, apply runs the hooks of each target whose file changed, in config order. A hook sees every tag of the target’s variant as RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), plus RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET and RELMU_OUTPUT. Exits 8 when a hook fails or runs past --hook-timeout; the other hooks still run.

Words used here:
  tag          A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier         The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  hook         A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # theme every app the host config lists
  relmu apply
  # say which files would change and which hooks would run, write nothing
  relmu apply --dry-run
  # replace app files relmu did not write, without asking
  relmu apply --force
  # write the files but run no hook
  relmu apply --no-hooks
  # give slow hooks a minute each
  relmu apply --hook-timeout 1m
  # with your own rule packs, targets and vocabulary
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu apply [flags]

Прапорці:
  -n, --dry-run                render the targets and say which files would change and which hooks would run, without writing
  -f, --force                  замінює файли цілей, яких relmu не записував, без запиту
  -h, --help                   показати цю довідку
      --hook-timeout duration  stop a hook still running after this duration (типово 30s)
      --no-hooks               write the targets but run none of their hooks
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

For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the tone. It then checks that every text tag stays readable on each background it sits on, adjusting lightness where it falls short.

Prints a summary with every tag and text on background below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette’s text on background stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.

Якщо конфігурація хоста ($XDG_CONFIG_HOME/relmu/config.yaml) містить файл палітри, build записує кожну його ціль: цілий файл або ділянку між його маркерами; нічого не записується, доки щось залишається нижче свого рівня.

Words used here:
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant             One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  serves              In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  fallback            Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent.
  tone                Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  adjustment          A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # is every text of this palette readable?
  relmu build ember.yaml
  # try an example palette, no file needed
  relmu build example:beacon
  # the full report: every tag, text on background and adjustment
  relmu build ember.yaml --all
  # say which app files would change, write nothing
  relmu build ember.yaml --dry-run
  # replace app files relmu did not write, without asking
  relmu build ember.yaml --force
  # the report as JSON, for scripts
  relmu build ember.yaml --format json
  # read the palette from a pipe
  relmu build - < ember.yaml
  # with your own rule packs, targets and vocabulary
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu build <palette.yaml> [flags]

Прапорці:
  -a, --all              print the full report: every tag, text on background, look-alike colour and adjustment
  -n, --dry-run          сформувати цілі й повідомити, які файли змінилися б, без запису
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
  # is a newer relmu out?
  relmu check-updates
  # only the answer, waiting up to 30 seconds on a slow line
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

A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.

Кожен виведений запис можна прочитати назад як вхідні дані. Моделі: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, cam16-ucs, hct, jzazbz, jzczhz, ictcp, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Words used here:
  colour model  A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more.
  gamut         The range of colours a screen or file format can show.
  OKLCH         A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB          The standard colour space of screens and the web.
relmu glossary <word> says more.

Приклади:
  # a hex code in every notation
  relmu color '#eab308'
  # a CSS name, only its OKLCH notation
  relmu color gold --to oklch
  # a wide-gamut red in Material’s HCT
  relmu color 'color(display-p3 1 0 0)' --to hct
  # everything as JSON, for scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # one notation per line, tab-separated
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

Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. contrast then says what the pair suits and, for every use it is too faint for, the closest colour of the same hue that would do with the numbers it reaches, the closest background instead, and the closest readable pair.

Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, contrast checks that one tier: a pair below it exits 4 and shows the colours that reach it.

Words used here:
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
  APCA            Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read.
  tier            The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  floor           The two numbers that make a tier: a WCAG ratio and an APCA Lc.
  rule pack       A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
relmu glossary <word> says more.

Приклади:
  # how readable is brown text on cream?
  relmu contrast '#7a5c21' '#fcf9f0'
  # exit 4 unless gold on black suits body text
  relmu contrast gold black --tier body
  # the numbers alone, tab-separated, for scripts
  relmu contrast white '#3b82f6' --format tsv

Використання:
  relmu contrast <foreground> <background> [flags]

Прапорці:
      --tier tier  exit 4 unless the pair reaches this tier: body, text, dim, legible, critical, structural, semantic, contextual or ambient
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

A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.

Imports the file in the format its suffix names (or --from), keeps every colour as declared and exports it with --to; --to relmu writes a relmu palette. One output file goes to stdout; a format writing several needs --output, else convert stops with a usage error naming them before it writes anything. Colours below their tier are counted on stderr and never change the exit code; an exporter that refuses a colour exits 4. Use - with --from to read stdin.

A relmu palette (a .yaml palette, example:<name>, pack:<pack>/<palette> or --from relmu) is resolved as build does, adjustments included, so the files equal what build writes.

--templates рендерить репозиторій шаблонів Tinted Theming замість --to: кожен шаблон base16 і base24, кожен файл за власним шляхом у --output.

Formats (← also read by --from), with the apps relmu use themes through them:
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

Words used here:
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  target      An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  base16      A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight.
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  adjustment  A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
relmu glossary <word> says more.

Приклади:
  # a Konsole scheme as an OpenCode theme, on stdout
  relmu convert ember-dark.colorscheme --to opencode
  # any theme as a relmu palette to edit and build
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # an example palette as kitty themes, one per variant
  relmu convert example:dusk --to kitty --output out/
  # from a pipe, naming the input format
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # CSS custom properties with your own prefix
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # into a directory, replacing files from an earlier run
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # every base16 template of a Tinted Theming checkout
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # with your own targets, rule packs and vocabulary
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu convert <theme-file> [flags]

Прапорці:
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output directory      directory to write the output files into, or the `file` (a path with a suffix) for a one-file format; - or none is stdout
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
Print every tag of a palette variant as shell variables.

Each tag becomes RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), the tag upper-cased with every other character as _. --shell picks sh (export NAME=value) or fish (set -gx NAME value); --format json or yaml prints them as one object. Like build, env prints nothing and exits 4 when text stays below its tier. Use - to read the palette from stdin, example:<name> for an example palette.

Words used here:
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # load the first variant into this shell
  eval "$(relmu env ember.yaml)"
  # the light variant for fish, saved to source later
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # every variable as JSON
  relmu env example:beacon --format json
  # with your own rule packs and vocabulary
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu env <palette.yaml> [flags]

Прапорці:
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --shell shell      the shell syntax: sh or fish (типово sh)
      --variant variant  the variant to print: a name, dark or light (default the palette’s first)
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
List the example palettes relmu ships, or print one to start your own from.

Every palette command takes example:<name> wherever it takes a palette file, so the examples work with no file at hand. Dusk explains every key of the palette format in a comment; Beacon shows a high-contrast variant with raised floors.

Words used here:
  palette  A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  floor    The two numbers that make a tier: a WCAG ratio and an APCA Lc.
relmu glossary <word> says more.

Приклади:
  # list the examples with their descriptions
  relmu example
  # copy one to edit as your own palette
  relmu example dusk > my-palette.yaml
  # check an example without saving it
  relmu build example:beacon
  # names only, one per line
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

For a theme you did not make, such as one downloaded for your terminal, whose text is hard to read on its background.

Imports the file as convert does, moves each colour below its tier to the nearest lightness that passes (chroma and hue stay), prints every move to stderr and writes the theme back in its own format, or in --to. One output file goes to stdout, several need --output. --format json or yaml prints the report instead: on stderr beside the theme, or on stdout when --output writes the theme to files. Exits 4 and writes nothing when a tag or a text on its background cannot reach its tier. Use - with --from to read stdin.

Words used here:
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  lightness           How light a colour looks, from 0 % (black) to 100 % (white).
  chroma              How colourful a colour is: 0 is grey, higher is more vivid.
  hue                 Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # make a Konsole scheme readable, same format
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # fix it and write a kitty theme
  relmu fix ember-dark.colorscheme --to kitty
  # from a pipe, naming the input format
  relmu fix --from konsole - < ember-dark.colorscheme
  # into a directory, replacing files from an earlier run
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # with your own targets, rule packs and vocabulary
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu fix <theme-file> [flags]

Прапорці:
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

## relmu generate

```console
$ relmu generate --help
Make a dark and light palette from a seed colour, a set of colours or an image.

Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the tones every missing hue is generated from, and warning and success picked so the status colours stay apart under colour-vision simulation. The argument is a colour, a list of colours or an image file; --from-color, --from-colors and --from-image say which outright. On a terminal generate shows the palette’s colours per variant; piped, with --format yaml or into --output (as <name>.yaml) it writes the palette. Exits 4 and writes nothing when a tag or a text on its background stays below its tier. Images are PNG, JPEG, GIF, WebP or TIFF; - reads stdin.

--from-colors keeps every given colour exactly instead: the darkest and lightest are bg and fg (swapped in the light variant), neutrals close to bg serve the surface tags and the others the text tags, each chromatic colour its nearest hue name, and the most chromatic one is the accent and the tone every missing hue is generated from. The list is CSS colours split by commas, spaces or newlines; - reads it from stdin. --style and --chroma do not apply.

Styles: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Chroma presets, least chroma first: industrial, subtle, muted, normal, vibrant.

Words used here:
  seed colour               The one colour relmu generate builds a whole palette from.
  Material                  Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour.
  tone                      Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  chroma                    How colourful a colour is: 0 is grey, higher is more vivid.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  serves                    In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tier                      The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  text on background        A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  status colours            Tags that carry opposite meanings, such as error, warning and success, or added and removed lines.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # a whole palette from one colour: see it, then save it
  relmu generate '#eab308' > mine.yaml
  # from your wallpaper
  relmu generate wallpaper.png
  # say outright that the argument is a colour
  relmu generate --from-color '#eab308'
  # a livelier scheme with its own name
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # from your wallpaper, toned down, into a directory
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # keep exactly the colours you already have
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # the colour list from a pipe
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # replace an earlier palette, with your own rule packs and vocabulary
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu generate [<colour> | <colours> | <image>] [flags]

Прапорці:
      --from-color colour  seed colour, any CSS colour
      --from-colors list   list of CSS colours kept as given; - reads stdin
      --from-image image   seed image (PNG, JPEG, GIF, WebP or TIFF); - reads stdin
  -o, --output каталог     каталог, до якого записати вихідні файли; - або none — stdout
      --chroma preset      chroma preset every generated hue takes from the tones (типово normal)
  -f, --force              замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help               показати цю довідку
      --name name          palette name (default: the image file name, else the nearest colour name)
      --rules каталог      каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --style style        Material scheme style (типово tonal-spot)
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
Explain the colour and relmu words the help and reports use.

With no term, every entry. A term matches its name or another spelling (lc finds APCA, cvd finds colour-vision deficiency); relmu help <term> does the same.

Приклади:
  # every entry
  relmu glossary
  # what tier and tone mean
  relmu glossary tier tone
  # the same through help, by another spelling
  relmu help lc
  # every entry as JSON, for other tools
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
Print evenly spaced stops between two colours.

Both ends are included. --space picks the path: oklch (default) keeps the colourfulness by turning round the hue circle, oklab goes straight and may pass near grey, srgb blends the raw numbers as old CSS gradients did.

Words used here:
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Приклади:
  # five stops from black to gold
  relmu gradient black gold --steps 5
  # a straight path, no turn round the hue circle
  relmu gradient red cyan --space oklab
  # only the colours, one per line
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

## relmu inspect

```console
$ relmu inspect --help
Описує кожен колір палітри та підсумовує кожен варіант.

Each declared colour gets its passport, the facts relmu color prints (in full with --format json). Each variant then shows the widest gamut its tags need, its two closest hue names and whether its status tags (error, warning, success) stay apart under colour-vision simulation.

Words used here:
  gamut                     The range of colours a screen or file format can show.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # every colour’s passport and a summary per variant
  relmu inspect ember.yaml
  # an example palette, no file needed
  relmu inspect example:meadow
  # the full passports as JSON
  relmu inspect ember.yaml --format json
  # with your own rule packs and vocabulary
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
Mix two colours like CSS color-mix().

--amount is the share of the second colour. --space picks the path between them: oklab (default) looks even to the eye, oklch keeps the colourfulness by turning round the hue circle, srgb mixes the raw red, green and blue numbers as old CSS did and dulls the middle.

Words used here:
  mix    Blending two colours: mix(a, b, 20) is 20 % of b in a.
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Приклади:
  # 60 % white into gold: a pastel gold
  relmu mix gold white --amount 60
  # red and blue the way old CSS mixed them
  relmu mix red blue --space srgb
  # keep the colourfulness through the middle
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

Each name says how close it is, from the same to the eye (ΔE00 under 1, CIEDE2000) to far off; --format json gives the numbers. Named sets are the built-in ones (CSS, X11, xkcd, ISCC–NBS, Tailwind …), *.tsv files in $XDG_DATA_HOME/relmu/names and every pack’s names directory. With --palette, the nearest tag of each variant: which role of your palette the colour is closest to.

Words used here:
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  hue wheel   The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  named set   A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          How different two colours look.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # hue name, wheel step and the nearest name of every set
  relmu name '#eab308'
  # only the xkcd and CSS names
  relmu name gold --set xkcd --set css
  # the nearest tag of a palette, dark variant only
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # against an example palette
  relmu name '#3b82f6' --palette example:dusk
  # with your own vocabulary of tags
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
Print the licences and notices of the code and data relmu ships.

Приклади:
  # save every licence and attribution to a file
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

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

Пакет — це каталог із pack.yaml; його підкаталоги targets і rules додаються до build і convert, його підкаталог names додає іменовані набори (*.tsv) до relmu name, а палітра в його підкаталозі palettes збирається як pack:<pack>/<palette>. Пакети шукають у $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs і .relmu/packs найближчого каталогу вгору, що містить .relmu; назва, що трапляється двічі, є помилкою. RELMU_NO_PACKS=1 вимикає пакети.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Приклади:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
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
  # load every pack’s targets, rule packs, named sets and palettes
  relmu pack check
  # log each file as it is read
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
  # every pack with its version, licence and contents
  relmu pack list
  # the same as JSON, for scripts
  relmu pack list --format json
  # pack names only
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
Recolour an image to a palette, or write the mapping as a Hald CLUT.

Every colour of the palette variant is a destination. The gaussian method gives each pixel the OKLab mean of the destinations weighted by exp(−(ΔE/sigma)²), a soft blend; nearest snaps it to the closest destination, for hard flat colours. --keep-lightness keeps each pixel’s lightness, so shading survives. --hald writes the same mapping as a Hald CLUT PNG (level n: n² steps per channel) that GIMP, darktable, ImageMagick and ffmpeg apply. Images are PNG, JPEG, GIF, WebP or TIFF; the result is a PNG on stdout, or in --output as <image>-<palette>-<variant>.png.

Words used here:
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  Hald CLUT   An image that encodes a colour mapping.
  OKLCH       A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  ΔE          How different two colours look.
  lightness   How light a colour looks, from 0 % (black) to 100 % (white).
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma      How colourful a colour is: 0 is grey, higher is more vivid.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # recolour a wallpaper to a palette
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # flat colours: each pixel snaps to the nearest one of the light variant
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # keep the shading, change only the colours
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # a softer blend, replacing an earlier result
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # the same mapping as a Hald CLUT for GIMP, darktable or ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # with your own rule packs and vocabulary
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Використання:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Прапорці:
      --hald level       write a Hald CLUT of this level (2…16) instead of recolouring an image
  -o, --output каталог   каталог, до якого записати вихідні файли; - або none — stdout
  -p, --palette file     palette file whose colours the image takes
  -f, --force            замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help             показати цю довідку
      --keep-lightness   keep each pixel’s lightness and map only its hue and chroma
      --method method    method: gaussian or nearest (типово gaussian)
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance   gaussian width as an OKLab distance (типово 0.08)
      --variant variant  palette variant (default: the first)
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
Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background.

The ramp is nine shades of one colour, 100 the lightest and 900 the darkest, as design systems such as Tailwind name them; the hue stays, and chroma shrinks where a screen cannot show the shade. With --on, relmu finds instead the shade that reaches each contrast ratio on that background, for text that must stay readable.

Words used here:
  lightness       How light a colour looks, from 0 % (black) to 100 % (white).
  hue             Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma          How colourful a colour is: 0 is grey, higher is more vivid.
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
relmu glossary <word> says more.

Приклади:
  # nine shades of orange
  relmu scale orange
  # the blues readable on white at 3, 4.5 and 7 to 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # the default ratios on a dark background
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

Words used here:
  sRGB  The standard colour space of screens and the web.
relmu glossary <word> says more.

Приклади:
  # every 50 nm across the visible range
  relmu spectrum --step 50
  # only the greens, every 5 nm
  relmu spectrum --from 495 --to 570 --step 5
  # every 10 nm as JSON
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
Theme your apps with a palette and switch them to it.

use writes every variant of the palette as each app’s theme files, in the place the app reads them, and adds the palette and those targets to the host config, so a later relmu build rewrites them. Every target the host config already lists for the palette is rewritten too, keeping all its apps on the same theme; --for picks the apps added and switched. An example or pack palette is first copied to $XDG_CONFIG_HOME/relmu/palettes/ for you to edit; your own file stays where it is.

Then it switches each app to the first variant, or to --variant; apps that follow the system’s light or dark setting get both. Switching edits the app’s own config, so use asks once on a terminal; --yes switches without asking, --dry-run shows every change and makes none. Without --for, use offers the apps it finds on this machine.

Words used here:
  palette      A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  pack         A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Приклади:
  # theme kitty and Zed with your palette
  relmu use ember.yaml --for kitty,zed --yes
  # start from an example: copied to edit, then used
  relmu use example:dusk --for ghostty --yes
  # switch to the light variant
  relmu use ember.yaml --for kitty --variant light --yes
  # show what would change, change nothing
  relmu use ember.yaml --for kitty,zed --dry-run
  # replace theme files relmu did not write
  relmu use ember.yaml --for kitty --yes --force
  # with your own rule packs, targets and vocabulary
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Використання:
  relmu use <palette> [flags]

Прапорці:
  -n, --dry-run          say what would be written and switched, change nothing
      --for apps         the apps to add and switch, comma-separated (default: ask among the apps found)
  -f, --force            replace theme files relmu did not write, without asking
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог  каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --variant variant  the variant apps switch to (default: the first)
      --vocabulary файл  файл словника замість убудованого
  -y, --yes              switch the apps without asking

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-use

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
<!-- textlint-enable -->
