<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Палітри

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
