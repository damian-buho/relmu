// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// HSL returns hue in degrees and saturation and lightness 0…1 of the clamped sRGB colour.
func (c Color) HSL() (h, s, l float64) {
	r, g, b := c.SRGB()
	r, g, b = clamp01(r), clamp01(g), clamp01(b)
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (hi + lo) / 2
	if d := hi - lo; d > 0 {
		s = d / (1 - math.Abs(2*l-1))
		h = rgbHue(r, g, b, hi, d)
	}
	return h, s, l
}

// HSV returns hue in degrees and saturation and value 0…1 of the clamped sRGB colour.
func (c Color) HSV() (h, s, v float64) {
	r, g, b := c.SRGB()
	r, g, b = clamp01(r), clamp01(g), clamp01(b)
	v = math.Max(r, math.Max(g, b))
	if d := v - math.Min(r, math.Min(g, b)); d > 0 {
		s = d / v
		h = rgbHue(r, g, b, v, d)
	}
	return h, s, v
}

// FromHSL builds an opaque colour from CSS HSL: hue in degrees, saturation and lightness 0…1.
func FromHSL(h, s, l float64) Color {
	f := func(n float64) float64 {
		k := math.Mod(n+h/30, 12)
		if k < 0 {
			k += 12
		}
		return l - s*math.Min(l, 1-l)*math.Max(-1, math.Min(k-3, math.Min(9-k, 1)))
	}
	return FromSRGB(f(0), f(8), f(4))
}

// FromHSV builds an opaque colour from HSV: hue in degrees, saturation and value 0…1.
func FromHSV(h, s, v float64) Color {
	l := v * (1 - s/2)
	sl := 0.0
	if l > 0 && l < 1 {
		sl = (v - l) / math.Min(l, 1-l)
	}
	return FromHSL(h, sl, l)
}

func rgbHue(r, g, b, hi, d float64) float64 {
	var h float64
	switch hi {
	case r:
		h = math.Mod((g-b)/d+6, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60
}
