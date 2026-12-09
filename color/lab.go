// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

var (
	// srgbToXYZ is linear sRGB to CIE XYZ D65, as CSS Color 4 publishes it.
	srgbToXYZ = mat3{
		{0.41239079926595934, 0.357584339383878, 0.1804807884018343},
		{0.21263900587151027, 0.715168678767756, 0.07219231536073371},
		{0.01933081871559182, 0.11919477979462598, 0.9505321522496607},
	}
	// bradfordD65toD50 is the CSS Color 4 Bradford chromatic adaptation.
	bradfordD65toD50 = mat3{
		{1.0479297925449969, 0.022946870601609652, -0.05019226628920524},
		{0.02962780877005599, 0.9904344267538799, -0.017073799063418826},
		{-0.009243040646204504, 0.015055191490298152, 0.7518742814281371},
	}
	// whiteD50 is the D50 reference white from its CIE 1931 chromaticity.
	whiteD50 = [3]float64{0.3457 / 0.3585, 1, (1 - 0.3457 - 0.3585) / 0.3585}
)

const (
	labEpsilon = 216.0 / 24389
	labKappa   = 24389.0 / 27
)

// Lab returns CIELAB D50: L 0…100, a and b unbounded, from the unclamped linear sRGB.
func (c Color) Lab() (l, a, b float64) {
	x, y, z := bradfordD65toD50.apply(srgbToXYZ.apply(c.LinearSRGB()))
	f := func(t float64) float64 {
		if t > labEpsilon {
			return math.Cbrt(t)
		}
		return (labKappa*t + 16) / 116
	}
	fx, fy, fz := f(x/whiteD50[0]), f(y/whiteD50[1]), f(z/whiteD50[2])
	return 116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)
}

// LCh returns CIE LCh D50: L 0…100, chroma, hue in degrees (0 under Achromatic×100 chroma).
func (c Color) LCh() (l, ch, h float64) { return lchFromLab(c.Lab()) }

func lchFromLab(l, a, b float64) (_, ch, h float64) {
	ch = math.Hypot(a, b)
	if ch <= Achromatic*100 {
		return l, ch, 0
	}
	return l, ch, math.Mod(math.Atan2(b, a)*180/math.Pi+360, 360)
}
