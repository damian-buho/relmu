<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Go packages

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

| Package | Holds |
|---|---|
| `color` | `Color` (OKLCH), OKLab, sRGB, HSL/HSV, hex; CSS parse and format; `Mix` in srgb, oklab, oklch |
| `gamut` | membership in sRGB, Display P3, A98, Rec.2020, ProPhoto and ACEScg, `Smallest`, `ClipChroma`, `MapCSS` (CSS Color 4), a report of the colours that moved |
| `contrast` | WCAG 2 ratio, APCA Lc, OKLab ΔE, tiers |
| `scale` | 100…900 ramps, contrast-targeted steps, gradients |
| `passport` | everything about one colour: notations, gamut fit, wavelength, temperature, perception, names |
| `names` | named colour sets (built-in and your own `*.tsv`), nearest name by CIEDE2000 |
| `spectral` | CIE 1931 2° colour-matching functions, spectral locus, dominant wavelength and purity, CCT and Duv (Ohno 2013), Pointer’s gamut, photon units |

All but `passport` (which reads the vocabulary, YAML) import only the Go standard library. `spectral` embeds the CIE 1931 2° colour-matching functions, © CIE,
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) ([DOI 10.25039/CIE.DS.xvudnb9b](https://doi.org/10.25039/CIE.DS.xvudnb9b)),
and Pointer’s 1980 gamut table ([doi:10.1002/col.5080050308](https://doi.org/10.1002/col.5080050308)).

APCA is implemented from its published formula and constants (0.0.98G-4g), checked against the output of
the `apca-w3` 0.1.9 reference; no `apca-w3` code is included.
