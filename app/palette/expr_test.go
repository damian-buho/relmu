// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// hue(a, b) keeps a’s lightness, chroma and alpha at b’s hue; a grey b leaves a’s hue.
func TestEvaluate_Hue(t *testing.T) {
	a := color.MustParse("oklch(50% 0.05 10)").WithAlpha(0.5)
	lookup := func(n string) (color.Color, error) {
		return map[string]color.Color{"a": a, "b": color.MustParse("oklch(70% 0.10 200)"), "grey": color.MustParse("grey")}[n], nil
	}
	red := func(n string) (float64, bool) {
		if n == "red" {
			return 27, true
		}
		return 0, false
	}
	for expr, want := range map[string]float64{
		"hue(a, b)":    200,
		"hue(a, red)":  27,
		"hue(a, grey)": 10,
	} {
		got, err := evaluate(expr, lookup, red)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if math.Abs(got.L-a.L) > 1e-12 || math.Abs(got.C-a.C) > 1e-12 || math.Abs(got.H-want) > 1e-12 || math.Abs(got.Alpha()-a.Alpha()) > 1e-12 {
			t.Errorf("%s = L %v C %v H %v alpha %v, want L %v C %v H %v alpha %v", expr, got.L, got.C, got.H, got.Alpha(), a.L, a.C, want, a.Alpha())
		}
	}
}
