<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Користування relmu

relmu перетворює, змішує, масштабує та перевіряє контраст кольорів у командному рядку й у вигляді пакетів Go. Ця
сторінка відповідає relmu 0.1.0 на Linux (amd64, arm64, riscv64).

## Кольори, які читає relmu

Кожна команда приймає будь-який колір CSS: hex (`#eab308`, `#f00`, `#eab30880`), назву CSS (`gold`, `rebeccapurple`,
`transparent`), `rgb()`, `hsl()`, `oklch()` або `oklab()`, з `/ alpha` або без нього. Беріть у лапки колір, що містить
`#`, пробіли чи дужки, щоб оболонка передала його цілим: `relmu color 'oklch(70% 0.3 150)'`.

relmu записує колір як `oklch(L% C H)`, округлений до двох знаків для L і H та до чотирьох для C.

## Команди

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

### Конфігурація хоста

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

### Оголошені цілі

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

### Пакети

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

## Пакети Go

```sh
go get kiota.ch/damian-buho/relmu@latest
```

```go
package main

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

func main() {
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	cream := color.MustParse("#fcf9f0")
	fmt.Println(contrast.WCAG(amber, cream), contrast.APCA(amber, cream))
	fmt.Println(gamut.MapCSS(color.MustParse("oklch(70% 0.3 150)")).Hex())
}
```

| Пакет | Містить |
|---|---|
| `color` | `Color` (OKLCH), OKLab, sRGB, HSL/HSV, hex; розбір і форматування CSS; `Mix` у srgb, oklab, oklch |
| `gamut` | належність до sRGB, `ClipChroma`, `MapCSS` (CSS Color 4), звіт про кольори, що змістилися |
| `contrast` | співвідношення WCAG 2, APCA Lc, ΔE в OKLab, рівні |
| `scale` | рампи 100…900, кроки із цільовим контрастом, градієнти |

Усі чотири імпортують лише стандартну бібліотеку Go.

APCA реалізовано за опублікованою формулою та константами (0.0.98G-4g), перевірено за виводом еталона `apca-w3`
0.1.9; код `apca-w3` не включено.
