// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"cmp"
	"math"
	"slices"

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

// NearestBg returns bg at the closest lightness reaching tier t under fg, chroma clipped into sRGB, and false when none does.
func NearestBg(fg, bg color.Color, t Tier) (color.Color, bool) {
	if t.Passes(fg, bg) {
		return bg, true
	}
	var best color.Color
	found := false
	for i := 1; i < LightnessSteps; i++ {
		c := gamut.ClipChroma(color.OKLCH(float64(i)/LightnessSteps, bg.C, bg.H))
		if t.Passes(fg, c) && (!found || math.Abs(c.L-bg.L) < math.Abs(best.L-bg.L)) {
			best, found = c, true
		}
	}
	return best, found
}

// NearestPair returns the pair closest to fg on bg that reaches tier t, by the least total CIEDE2000 move of both:
// each keeps its hue and chroma at a lightness step, the input lightness included.
func NearestPair(fg, bg color.Color, t Tier) (f, b color.Color, ok bool) {
	if t.Passes(fg, bg) {
		return fg, bg, true
	}
	type cand struct {
		c    color.Color
		dist float64
	}
	cands := func(c color.Color) []cand {
		steps := lightnessSteps(c)
		out := make([]cand, len(steps))
		for i, s := range steps {
			out[i] = cand{s, DeltaE00(c, s)}
		}
		slices.SortFunc(out, func(x, y cand) int { return cmp.Compare(x.dist, y.dist) })
		return out
	}
	fgs, bgs := cands(fg), cands(bg)
	best := math.Inf(1)
	for _, x := range fgs {
		if x.dist >= best {
			break
		}
		for _, y := range bgs {
			if x.dist+y.dist >= best {
				break
			}
			if t.Passes(x.c, y.c) {
				best, f, b, ok = x.dist+y.dist, x.c, y.c, true
				break
			}
		}
	}
	return f, b, ok
}

// lightnessSteps returns c itself, then c at each scanned lightness with its chroma clipped into sRGB.
func lightnessSteps(c color.Color) []color.Color {
	out := make([]color.Color, 0, LightnessSteps+1)
	out = append(out, c)
	for i := 1; i < LightnessSteps; i++ {
		out = append(out, gamut.ClipChroma(color.OKLCH(float64(i)/LightnessSteps, c.C, c.H)))
	}
	return out
}
