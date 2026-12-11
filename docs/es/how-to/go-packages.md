<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Paquetes de Go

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

| Paquete | Contiene |
|---|---|
| `color` | `Color` (OKLCH), OKLab, sRGB, HSL/HSV, hex; lectura y formato CSS; `Mix` en srgb, oklab, oklch |
| `gamut` | pertenencia a sRGB, `ClipChroma`, `MapCSS` (CSS Color 4), un informe de los colores que se movieron |
| `contrast` | ratio WCAG 2, APCA Lc, ΔE de OKLab, niveles |
| `scale` | rampas 100…900, pasos con contraste objetivo, degradados |

Los cuatro importan solo la biblioteca estándar de Go.

APCA está implementado a partir de su fórmula y constantes publicadas (0.0.98G-4g), comprobado con la salida de la
referencia `apca-w3` 0.1.9; no se incluye código de `apca-w3`.
