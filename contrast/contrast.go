// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package contrast measures WCAG 2 contrast ratio, APCA lightness contrast and OKLab ΔE, and checks named tiers.
package contrast

import (
	"math"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// Luminance is the WCAG 2 relative luminance of the colour clamped to sRGB.
func Luminance(c color.Color) float64 {
	r, g, b := clampedSRGB(c)
	return 0.2126*color.Decode(r) + 0.7152*color.Decode(g) + 0.0722*color.Decode(b)
}

// WCAG is the WCAG 2 contrast ratio, 1…21, symmetric in its arguments: a translucent colour is composited over the other.
func WCAG(a, b color.Color) float64 {
	la, lb := Luminance(over(a, b)), Luminance(over(b, a))
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// over returns c, or c drawn on back when it is translucent.
func over(c, back color.Color) color.Color {
	if c.Alpha() >= 1 {
		return c
	}
	return c.Over(back)
}

// APCA constants as published for the 0.0.98G-4g model.
const (
	apcaBlackThreshold = 0.022
	apcaBlackClamp     = 1.414
	apcaDeltaYMin      = 0.0005
	apcaScale          = 1.14
	apcaNormBG         = 0.56
	apcaNormText       = 0.57
	apcaRevBG          = 0.65
	apcaRevText        = 0.62
	apcaOffset         = 0.027
	apcaLowClip        = 0.1
)

// ScreenY is APCA’s estimated screen luminance of the colour clamped to sRGB.
func ScreenY(c color.Color) float64 {
	r, g, b := clampedSRGB(c)
	return 0.2126729*math.Pow(r, 2.4) + 0.7151522*math.Pow(g, 2.4) + 0.0721750*math.Pow(b, 2.4)
}

// APCA is the signed lightness contrast Lc of text on bg: positive for dark text on light, negative for light on dark; a translucent text colour is composited over bg.
func APCA(text, bg color.Color) float64 {
	return APCAY(ScreenY(text.Over(bg)), ScreenY(bg))
}

// APCAY is APCA on two ScreenY values.
func APCAY(text, bg float64) float64 {
	soft := func(y float64) float64 {
		if y < apcaBlackThreshold {
			return y + math.Pow(apcaBlackThreshold-y, apcaBlackClamp)
		}
		return y
	}
	text, bg = soft(text), soft(bg)
	if math.Abs(bg-text) < apcaDeltaYMin {
		return 0
	}
	if bg > text {
		s := (math.Pow(bg, apcaNormBG) - math.Pow(text, apcaNormText)) * apcaScale
		if s < apcaLowClip {
			return 0
		}
		return (s - apcaOffset) * 100
	}
	s := (math.Pow(bg, apcaRevBG) - math.Pow(text, apcaRevText)) * apcaScale
	if s > -apcaLowClip {
		return 0
	}
	return (s + apcaOffset) * 100
}

// Abs is |Lc|, the magnitude tiers compare against.
func Abs(lc float64) float64 { return math.Abs(lc) }

// DeltaEOK is the Euclidean OKLab distance; about 0.02 is just noticeable.
func DeltaEOK(a, b color.Color) float64 { return gamut.DeltaEOK(a, b) }

func clampedSRGB(c color.Color) (r, g, b float64) {
	r, g, b = c.SRGB()
	f := func(x float64) float64 { return math.Min(math.Max(x, 0), 1) }
	return f(r), f(g), f(b)
}
