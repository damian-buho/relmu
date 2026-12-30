<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Пакети Go

Кольорова математика relmu — це бібліотека Go, яку можна використовувати без CLI. Модуль
`kiota.ch/damian-buho/relmu` містить лише наведені нижче пакети; вони не імпортують нічого, крім стандартної бібліотеки
Go, тож його додавання не вносить жодного іншого модуля до вашого `go.sum`. CLI та її рушій палітр — окремий модуль,
`kiota.ch/damian-buho/relmu/app`.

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
	"kiota.ch/damian-buho/relmu/names"
)

func main() {
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	cream := color.MustParse("#fcf9f0")
	fmt.Printf("WCAG %.2f, APCA Lc %.1f\n", contrast.WCAG(amber, cream), contrast.APCA(amber, cream))
	fmt.Println(gamut.MapCSS(color.MustParse("oklch(70% 0.3 150)")).Hex())
	css, _ := names.Find(names.Builtin(), "css")
	fmt.Println(css.Nearest(amber).Name)
}
```

```text
WCAG 2.41, APCA Lc 46.1
#00c248
goldenrod
```

| Пакет | Містить |
|---|---|
| `color` | `Color` (зберігається як OKLCH); усі колірні моделі, які друкує `relmu color`, кожна з розбором назад; розбір і форматування CSS; `Mix` у srgb, oklab, oklch |
| `gamut` | належність до sRGB, Display P3, A98, Rec.2020, ProPhoto та ACEScg, `Smallest`, `ClipChroma`, відображення гамута CSS Color 4 (`MapCSS`, `MapInto`) |
| `contrast` | співвідношення WCAG 2, APCA Lc, ΔE в OKLab і CIEDE2000, рівні, симуляція колірного зору (Machado 2009) |
| `scale` | рампи 100…900, кроки із цільовим контрастом, градієнти |
| `harmony` | 24-крокові кола OKLCH і RYB, сім гармонійних схем і необовʼязкові кола Munsell, надані користувачем |
| `spectral` | колірні функції CIE 1931 2°, спектральний локус, домінантна довжина хвилі та чистота, CCT і Duv (Ohno 2013), гамут Пойнтера, фотонні одиниці |
| `names` | набори іменованих кольорів (вбудовані та ваші власні `*.tsv`), найближча назва за CIEDE2000 |
| `recolor` | відображає кольори й зображення на палітру (зважено за Гауссом або найближчий в OKLab), CLUT Hald |

Кожен пакет має виконувані приклади на [pkg.go.dev](https://pkg.go.dev/kiota.ch/damian-buho/relmu).

relmu має версію 0.x: мінорний випуск ще може змінити ці API, а примітки до випуску пояснюють як. Починаючи з 1.0.0,
несумісна зміна виходить лише в мажорному випуску.

`spectral` містить вбудовані колірні функції CIE 1931 2°, © CIE,
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
([DOI 10.25039/CIE.DS.xvudnb9b](https://doi.org/10.25039/CIE.DS.xvudnb9b)), та таблицю гамута Пойнтера 1980 року
([doi:10.1002/col.5080050308](https://doi.org/10.1002/col.5080050308)).

APCA реалізовано за опублікованою формулою та константами (0.0.98G-4g), перевірено за виводом еталона `apca-w3`
0.1.9; код `apca-w3` не включено.
