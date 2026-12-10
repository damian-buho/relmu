// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// LightnessSteps is how finely Nearest scans the OKLCH lightness axis, as the palette solver does.
const LightnessSteps = 400

// Nearest returns fg at the closest lightness reaching tier t on bg, chroma clipped into sRGB, and false when none does.
func Nearest(fg, bg color.Color, t Tier) (color.Color, bool) {
	if t.Passes(fg, bg) {
		return fg, true
	}
	var best color.Color
	found := false
	for i := 1; i < LightnessSteps; i++ {
		c := gamut.ClipChroma(color.OKLCH(float64(i)/LightnessSteps, fg.C, fg.H))
		if t.Passes(c, bg) && (!found || math.Abs(c.L-fg.L) < math.Abs(best.L-fg.L)) {
			best, found = c, true
		}
	}
	return best, found
}
