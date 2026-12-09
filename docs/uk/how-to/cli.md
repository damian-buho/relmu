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

APCA Lc має знак: додатний для темного тексту на світлому тлі, від’ємний для світлого тексту на темному. Без `--tier`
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

## Коди завершення

| Код | Значення | Що робити |
|---|---|---|
| 0 | успіх | — |
| 1 | неочікувана помилка | повідомте про неї разом із командою, яку ви запускали |
| 2 | неправильне використання | запустіть команду з `--help` |
| 3 | не вдалося прочитати колір | повідомлення вказує позицію; запишіть колір як hex, назву CSS або функцію CSS |
| 4 | пара нижча за `--tier`, або жодна світлота не досягає `--ratio` | оберіть інший колір, нижчий рівень або менше співвідношення |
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
