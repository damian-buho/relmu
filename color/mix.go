// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"fmt"
	"math"
)

// Space is a colour space Mix interpolates in.
type Space string

// Spaces Mix accepts, as CSS `color-mix(in …)` names them.
const (
	SpaceSRGB  Space = "srgb"
	SpaceOKLab Space = "oklab"
	SpaceOKLCH Space = "oklch"
)

// ParseSpace reads a Mix space name.
func ParseSpace(s string) (Space, error) {
	switch sp := Space(s); sp {
	case SpaceSRGB, SpaceOKLab, SpaceOKLCH:
		return sp, nil
	}
	return "", fmt.Errorf("unknown mix space %q, expected srgb, oklab or oklch", s)
}

// Mix is CSS `color-mix(in space, a, b p)`: p is b’s share 0…1, alpha premultiplied, oklch takes the shorter hue arc.
func Mix(a, b Color, p float64, space Space) (Color, error) {
	if p < 0 || p > 1 || math.IsNaN(p) {
		return Color{}, fmt.Errorf("mix share %v is outside 0…1", p)
	}
	aa, ba := a.Alpha(), b.Alpha()
	alpha := aa*(1-p) + ba*p
	lerp := func(x, y float64) float64 {
		if alpha == 0 {
			return x*(1-p) + y*p
		}
		return (x*aa*(1-p) + y*ba*p) / alpha
	}
	var out Color
	switch space {
	case SpaceSRGB:
		ar, ag, ab := a.SRGB()
		br, bg, bb := b.SRGB()
		out = FromSRGB(lerp(ar, br), lerp(ag, bg), lerp(ab, bb))
	case SpaceOKLab:
		al, aA, aB := a.OKLab()
		bl, bA, bB := b.OKLab()
		out = FromOKLab(lerp(al, bl), lerp(aA, bA), lerp(aB, bB))
	case SpaceOKLCH:
		out = OKLCH(lerp(a.L, b.L), lerp(a.C, b.C), mixHue(a, b, p))
	default:
		return Color{}, fmt.Errorf("unknown mix space %q, expected srgb, oklab or oklch", space)
	}
	return out.WithAlpha(alpha), nil
}

// mixHue interpolates along the shorter arc; an achromatic side has no hue and takes the other’s.
func mixHue(a, b Color, p float64) float64 {
	ha, hb := a.H, b.H
	switch {
	case a.C <= Achromatic && b.C <= Achromatic:
		return 0
	case a.C <= Achromatic:
		ha = hb
	case b.C <= Achromatic:
		hb = ha
	}
	d := math.Mod(hb-ha+540, 360) - 180
	return math.Mod(ha+d*p+360, 360)
}
