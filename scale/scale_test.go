// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package scale

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

func TestRamp_EndsHueAndGamut(t *testing.T) {
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	r := Ramp(amber)
	if len(r) != 9 || r[0].Name != "100" || r[8].Name != "900" {
		t.Fatalf("ramp names %v", r)
	}
	if r[0].Color.L != RampTop || math.Abs(r[8].Color.L-RampBottom) > 1e-15 {
		t.Errorf("ends at L %v and %v", r[0].Color.L, r[8].Color.L)
	}
	for i, s := range r {
		if s.Color.H != amber.H || !gamut.InSRGB(s.Color, gamut.Eps) || s.Color.C > amber.C {
			t.Errorf("step %s: %v", s.Name, s.Color)
		}
		if i > 0 && s.Color.L >= r[i-1].Color.L {
			t.Errorf("step %s not darker than %s", s.Name, r[i-1].Name)
		}
	}
}

func TestToContrast_ReachesRatioEdge(t *testing.T) {
	bg := color.MustParse("#fcf9f0")
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	for _, ratio := range []float64{3, 4.5, 7, 12} {
		got, err := ToContrast(amber, bg, ratio)
		if err != nil {
			t.Fatal(err)
		}
		if r := contrast.WCAG(got, bg); r < ratio || got.L >= amber.L {
			t.Errorf("ratio %v: got %v at L %v", ratio, r, got.L)
		}
		step := gamut.ClipChroma(color.OKLCH(got.L+1.0/lightnessSteps, amber.C, amber.H))
		if contrast.WCAG(step, bg) >= ratio {
			t.Errorf("ratio %v: one step closer to the original also passes", ratio)
		}
	}
	dark := color.MustParse("#0d0d0d")
	if got, _ := ToContrast(amber, dark, 3); got != amber {
		t.Errorf("a passing colour moved to %v", got)
	}
	if _, err := ToContrast(amber, bg, 21.01); err == nil {
		t.Error("ratio past 21 reported reachable")
	}
}

func TestContrastRamp(t *testing.T) {
	got, err := ContrastRamp(color.MustParse("#3b82f6"), color.MustParse("#ffffff"), []float64{3, 4.5, 7})
	if err != nil || len(got) != 3 {
		t.Fatalf("%v %v", got, err)
	}
	if !(got[0].L > got[1].L && got[1].L > got[2].L) {
		t.Errorf("steps not darkening on white: %v", got)
	}
}

func TestGradient(t *testing.T) {
	g, err := Gradient(color.MustParse("#000"), color.MustParse("#fff"), 3, color.SpaceOKLab)
	if err != nil {
		t.Fatal(err)
	}
	if g[0].Hex() != "#000000" || g[2].Hex() != "#ffffff" || math.Abs(g[1].L-0.5) > 1e-12 {
		t.Errorf("gradient %v", g)
	}
	if _, err := Gradient(g[0], g[2], 1, color.SpaceOKLab); err == nil {
		t.Error("1-stop gradient accepted")
	}
	if _, err := Gradient(g[0], g[2], 2, color.SpaceOKLab); err != nil {
		t.Errorf("2-stop gradient refused: %v", err)
	}
}

func TestContrastRamp_PropagatesReachError(t *testing.T) {
	if _, err := ContrastRamp(color.MustParse("#3b82f6"), color.MustParse("#ffffff"), []float64{3, 21.01}); err == nil {
		t.Error("unreachable ratio accepted")
	}
}

func TestGradient_PropagatesMixError(t *testing.T) {
	if _, err := Gradient(color.MustParse("#000"), color.MustParse("#fff"), 2, color.Space("hsl")); err == nil {
		t.Error("unknown space accepted")
	}
}
