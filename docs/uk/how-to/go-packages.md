<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Пакети Go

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
