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
	pairs := [][2]string{{"#7a5c21", "#fcf9f0"}, {"#d5c8a0", "#0d0d0d"}, {"#777", "#fff"}, {"gold", "white"}, {"navy", "#223344"}}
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
	fg, bg := color.MustParse("#7a5c21"), color.MustParse("#fcf9f0")
	if got, ok := Nearest(fg, bg, Tiers[1]); !ok || got != fg {
		t.Errorf("Nearest moved a passing colour: %s", got)
	}
}

// Mid-grey on #888 cannot reach body or text at any lightness.
func TestNearest_Unreachable(t *testing.T) {
	fg, bg := color.MustParse("#777"), color.MustParse("#888")
	for _, tier := range Tiers[:2] {
		if got, ok := Nearest(fg, bg, tier); ok {
			t.Errorf("%s: reached with %s", tier.Name, got)
		}
	}
}
