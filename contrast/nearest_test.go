// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// The pick passes its tier and the next lightness step toward the input fails it.
func TestNearest_EdgeStep(t *testing.T) {
	pairs := [][2]string{{hexBrown, hexCream}, {hexGold, hexGrey}, {hexMidGrey, hexShortWhite}, {nGold, nWhite}, {nNavy, hexSlate}}
	for _, p := range pairs {
		fg, bg := color.MustParse(p[0]), color.MustParse(p[1])
		for _, tier := range Tiers {
			got, ok := Nearest(fg, bg, tier)
			if !ok {
				continue
			}
			if !tier.Passes(got, bg) {
				t.Errorf("%s on %s %s: %s does not pass", p[0], p[1], tier.Name, got)
			}
			if got == fg {
				continue
			}
			if got.C != gamut.ClipChroma(color.OKLCH(got.L, fg.C, fg.H)).C || got.H != fg.H {
				t.Errorf("%s on %s %s: %s left the hue or clipped chroma", p[0], p[1], tier.Name, got)
			}
			step := 1.0 / LightnessSteps
			if got.L > fg.L {
				step = -step
			}
			closer := gamut.ClipChroma(color.OKLCH(got.L+step, fg.C, fg.H))
			if math.Abs(closer.L-fg.L) < math.Abs(got.L-fg.L) && tier.Passes(closer, bg) {
				t.Errorf("%s on %s %s: %s passes and is closer than %s", p[0], p[1], tier.Name, closer, got)
			}
		}
	}
}

func TestNearest_PassingKept(t *testing.T) {
	fg, bg := color.MustParse(hexBrown), color.MustParse(hexCream)
	if got, ok := Nearest(fg, bg, Tiers[1]); !ok || got != fg {
		t.Errorf("Nearest moved a passing colour: %s", got)
	}
}

// Mid-grey on #888 cannot reach body or text at any lightness.
func TestNearest_Unreachable(t *testing.T) {
	fg, bg := color.MustParse(hexMidGrey), color.MustParse("#888")
	for _, tier := range Tiers[:2] {
		if got, ok := Nearest(fg, bg, tier); ok {
			t.Errorf("%s: reached with %s", tier.Name, got)
		}
	}
}

// With the text fixed, the background moves to the closest lightness reaching the tier.
func TestNearestBg_EdgeStep(t *testing.T) {
	pairs := [][2]string{{hexBrown, hexCream}, {hexGold, hexGrey}, {hexMidGrey, hexShortWhite}, {nGold, nWhite}, {nNavy, hexSlate}}
	for _, p := range pairs {
		fg, bg := color.MustParse(p[0]), color.MustParse(p[1])
		for _, tier := range Tiers {
			got, ok := NearestBg(fg, bg, tier)
			if !ok {
				continue
			}
			if !tier.Passes(fg, got) {
				t.Errorf("%s on %s %s: %s does not pass", p[0], p[1], tier.Name, got)
			}
			if got == bg {
				continue
			}
			if got.C != gamut.ClipChroma(color.OKLCH(got.L, bg.C, bg.H)).C || got.H != bg.H {
				t.Errorf("%s on %s %s: %s left the hue or clipped chroma", p[0], p[1], tier.Name, got)
			}
			step := 1.0 / LightnessSteps
			if got.L > bg.L {
				step = -step
			}
			closer := gamut.ClipChroma(color.OKLCH(got.L+step, bg.C, bg.H))
			if math.Abs(closer.L-bg.L) < math.Abs(got.L-bg.L) && tier.Passes(fg, closer) {
				t.Errorf("%s on %s %s: %s passes and is closer than %s", p[0], p[1], tier.Name, closer, got)
			}
		}
	}
}

// The closest pair reaches the tier and costs no more CIEDE2000 than moving one side alone; it reaches body for
// mid-grey on grey, which neither side alone reaches.
func TestNearestPair_Closest(t *testing.T) {
	pairs := [][2]string{{hexBrown, hexCream}, {hexGold, hexGrey}, {hexMidGrey, hexShortWhite}, {nGold, nWhite}, {nNavy, hexSlate}}
	for _, p := range pairs {
		fg, bg := color.MustParse(p[0]), color.MustParse(p[1])
		for _, tier := range Tiers {
			f, b, ok := NearestPair(fg, bg, tier)
			if !ok {
				continue
			}
			if !tier.Passes(f, b) {
				t.Errorf("%s on %s %s: %s on %s does not pass", p[0], p[1], tier.Name, f, b)
			}
			cost := DeltaE00(fg, f) + DeltaE00(bg, b)
			if c, ok := Nearest(fg, bg, tier); ok && DeltaE00(fg, c) < cost-1e-9 {
				t.Errorf("%s on %s %s: pair costs %v, %s alone %v", p[0], p[1], tier.Name, cost, c, DeltaE00(fg, c))
			}
			if c, ok := NearestBg(fg, bg, tier); ok && DeltaE00(bg, c) < cost-1e-9 {
				t.Errorf("%s on %s %s: pair costs %v, background %s alone %v", p[0], p[1], tier.Name, cost, c, DeltaE00(bg, c))
			}
		}
	}
	fg, bg := color.MustParse(hexMidGrey), color.MustParse("#888")
	if _, ok := Nearest(fg, bg, Tiers[0]); ok {
		t.Errorf("the foreground alone reached %s", Tiers[0].Name)
	}
	if _, ok := NearestBg(fg, bg, Tiers[0]); ok {
		t.Errorf("the background alone reached %s", Tiers[0].Name)
	}
	if _, _, ok := NearestPair(fg, bg, Tiers[0]); !ok {
		t.Errorf("the pair did not reach %s", Tiers[0].Name)
	}
}
