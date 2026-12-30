<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Команди кольору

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
