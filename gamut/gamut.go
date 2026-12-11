// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package gamut tests RGB gamut membership and brings colours into sRGB by chroma clipping or CSS Color 4 gamut mapping.
package gamut

import (
	"math"
	"sort"

	"kiota.ch/damian-buho/relmu/color"
)

// Eps is the sRGB channel tolerance InSRGB allows, as palette-lab’s in_gamut.
const Eps = 1e-4

// JND is the OKLab ΔE CSS Color 4 gamut mapping treats as just noticeable.
const JND = 0.02

// mapEps is the chroma precision of the CSS Color 4 binary search.
const mapEps = 1e-4

// InSRGB reports whether every encoded sRGB channel lies within 0…1 widened by eps.
func InSRGB(c color.Color, eps float64) bool { return In(c, color.SRGBSpace, eps) }

// ClipChroma lowers chroma by 30-step bisection until the colour fits sRGB, keeping lightness and hue.
func ClipChroma(c color.Color) color.Color {
	if InSRGB(c, Eps) {
		return c
	}
	lo, hi := 0.0, c.C
	for range 30 {
		mid := (lo + hi) / 2
		if InSRGB(withC(c, mid), Eps) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return withC(c, lo)
}

// MapCSS is the CSS Color 4 §13.2 gamut mapping into sRGB: chroma reduction with a JND-bounded clip.
func MapCSS(c color.Color) color.Color { return MapInto(c, color.SRGBSpace) }

// ForModel is the colour model m shows for c: mapped into sRGB by MapCSS when m is defined on sRGB and c lies outside, else c.
func ForModel(m color.Model, c color.Color) (shown color.Color, mapped bool) {
	if !m.SRGB || InSRGB(c, Eps) {
		return c, false
	}
	return MapCSS(c), true
}

// MapInto is the CSS Color 4 §13.2 gamut mapping into any RGB space.
func MapInto(c color.Color, s *color.RGBSpace) color.Color {
	if c.L >= 1 {
		return color.OKLCH(1, 0, 0).WithAlpha(c.Alpha())
	}
	if c.L <= 0 {
		return color.OKLCH(0, 0, 0).WithAlpha(c.Alpha())
	}
	if In(c, s, 0) {
		return c
	}
	clipped := clipTo(c, s)
	if DeltaEOK(clipped, c) < JND {
		return clipped
	}
	lo, hi, loIn := 0.0, c.C, true
	for hi-lo > mapEps {
		cur := withC(c, (lo+hi)/2)
		if loIn && In(cur, s, 0) {
			lo = cur.C
			continue
		}
		clipped = clipTo(cur, s)
		e := DeltaEOK(clipped, cur)
		if e >= JND {
			hi = cur.C
			continue
		}
		if JND-e < mapEps {
			return clipped
		}
		loIn, lo = false, cur.C
	}
	return clipped
}

// DeltaEOK is the Euclidean OKLab distance; about 0.02 is just noticeable.
func DeltaEOK(a, b color.Color) float64 {
	al, aa, ab := a.OKLab()
	bl, ba, bb := b.OKLab()
	return math.Sqrt((al-bl)*(al-bl) + (aa-ba)*(aa-ba) + (ab-bb)*(ab-bb))
}

// Mapping is one colour that left sRGB, what it became and how far it moved.
type Mapping struct {
	Name     string
	From, To color.Color
	DeltaE   float64
}

// Report maps every named colour outside sRGB with mapper and lists the moves, sorted by name.
func Report(colors map[string]color.Color, mapper func(color.Color) color.Color) []Mapping {
	var out []Mapping
	for name, c := range colors {
		if InSRGB(c, Eps) {
			continue
		}
		to := mapper(c)
		out = append(out, Mapping{Name: name, From: c, To: to, DeltaE: DeltaEOK(c, to)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func withC(c color.Color, ch float64) color.Color {
	return color.OKLCH(c.L, ch, c.H).WithAlpha(c.Alpha())
}

func clipTo(c color.Color, s *color.RGBSpace) color.Color {
	r, g, b := c.In(s)
	f := func(x float64) float64 { return math.Min(math.Max(x, 0), 1) }
	return color.FromRGB(s, f(r), f(g), f(b)).WithAlpha(c.Alpha())
}
