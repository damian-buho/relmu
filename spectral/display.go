// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

import (
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// VisibleMinNM and VisibleMaxNM bound the wavelengths Display renders.
const (
	VisibleMinNM = 380
	VisibleMaxNM = 750
)

// displaySteps is how finely Display scans lightness for the sRGB cusp.
const displaySteps = 400

// maxChroma exceeds every sRGB colour’s OKLCH chroma, so clipping from it finds the edge.
const maxChroma = 0.5

// Display is monochromatic light of wavelength nm as sRGB can show it: the most chromatic sRGB colour at the light’s
// OKLab hue (scaling light keeps that hue). False outside VisibleMinNM…VisibleMaxNM.
func Display(nm float64) (color.Color, bool) {
	if !(nm >= VisibleMinNM && nm <= VisibleMaxNM) {
		return color.Color{}, false
	}
	x, y, z, _ := CMF(nm)
	h := color.FromXYZ(x, y, z).H
	best := color.OKLCH(0, 0, h)
	for i := 1; i < displaySteps; i++ {
		c := gamut.ClipChroma(color.OKLCH(float64(i)/displaySteps, maxChroma, h))
		if c.C > best.C {
			best = c
		}
	}
	return best, true
}
