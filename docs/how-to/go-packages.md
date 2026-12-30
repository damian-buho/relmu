<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Go packages

relmu’s colour maths is a Go library you can use without the CLI. The module `kiota.ch/damian-buho/relmu` holds only
the packages below; they import nothing but the Go standard library, so adding it adds no other module to your
`go.sum`. The CLI and its palette engine are a separate module, `kiota.ch/damian-buho/relmu/app`.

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

| Package | Holds |
|---|---|
| `color` | `Color` (stored as OKLCH); every colour model `relmu color` prints, each parsed back; CSS parse and format; `Mix` in srgb, oklab, oklch |
| `gamut` | membership in sRGB, Display P3, A98, Rec.2020, ProPhoto and ACEScg, `Smallest`, `ClipChroma`, CSS Color 4 gamut mapping (`MapCSS`, `MapInto`) |
| `contrast` | WCAG 2 ratio, APCA Lc, OKLab ΔE and CIEDE2000, tiers, colour-vision simulation (Machado 2009) |
| `scale` | 100…900 ramps, contrast-targeted steps, gradients |
| `harmony` | 24-step OKLCH and RYB wheels, seven harmonic schemes, and optional user-supplied Munsell wheels |
| `spectral` | CIE 1931 2° colour-matching functions, spectral locus, dominant wavelength and purity, CCT and Duv (Ohno 2013), Pointer’s gamut, photon units |
| `names` | named colour sets (built-in and your own `*.tsv`), nearest name by CIEDE2000 |
| `recolor` | maps colours and images onto a palette (Gaussian-weighted or nearest in OKLab), Hald CLUTs |

Every package has runnable examples on [pkg.go.dev](https://pkg.go.dev/kiota.ch/damian-buho/relmu).

relmu is 0.x: a minor release may still change these APIs, and its release notes say how. From 1.0.0 on, a breaking
change ships only in a major release.

`spectral` embeds the CIE 1931 2° colour-matching functions, © CIE,
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
([DOI 10.25039/CIE.DS.xvudnb9b](https://doi.org/10.25039/CIE.DS.xvudnb9b)), and Pointer’s 1980 gamut table
([doi:10.1002/col.5080050308](https://doi.org/10.1002/col.5080050308)).

APCA is implemented from its published formula and constants (0.0.98G-4g), checked against the output of the
`apca-w3` 0.1.9 reference; no `apca-w3` code is included.
