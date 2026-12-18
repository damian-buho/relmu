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

// lightness, chroma (saturation) and alpha take that part of b and keep the rest of a.
func TestEvaluate_Components(t *testing.T) {
	a := color.MustParse("oklch(50% 0.05 10)").WithAlpha(0.5)
	b := color.MustParse("oklch(70% 0.10 200)").WithAlpha(0.25)
	lookup := func(n string) (color.Color, error) {
		return map[string]color.Color{"a": a, "b": b}[n], nil
	}
	for expr, want := range map[string]color.Color{
		"lightness(a, b)":  color.OKLCH(b.L, a.C, a.H).WithAlpha(a.Alpha()),
		"chroma(a, b)":     color.OKLCH(a.L, b.C, a.H).WithAlpha(a.Alpha()),
		"saturation(a, b)": color.OKLCH(a.L, b.C, a.H).WithAlpha(a.Alpha()),
		"alpha(a, b)":      a.WithAlpha(b.Alpha()),
	} {
		got, err := evaluate(expr, lookup, nil)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if math.Abs(got.L-want.L) > 1e-12 || math.Abs(got.C-want.C) > 1e-12 || math.Abs(got.H-want.H) > 1e-12 || math.Abs(got.Alpha()-want.Alpha()) > 1e-12 {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}

// darken(a, points) lowers a’s lightness by points, keeps chroma, hue and alpha, and never goes below 0.
func TestEvaluate_Darken(t *testing.T) {
	a := color.MustParse("oklch(50% 0.05 10)").WithAlpha(0.5)
	lookup := func(n string) (color.Color, error) { return map[string]color.Color{"a": a}[n], nil }
	for expr, want := range map[string]float64{
		"darken(a, 10)":  0.40,
		"darken(a, 10%)": 0.40,
		"darken(a, 0)":   0.50,
		"darken(a, 80)":  0,
		"darken(a, 0.5)": 0.495,
	} {
		got, err := evaluate(expr, lookup, nil)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if math.Abs(got.L-want) > 1e-12 || math.Abs(got.C-a.C) > 1e-12 || math.Abs(got.H-a.H) > 1e-12 || math.Abs(got.Alpha()-a.Alpha()) > 1e-12 {
			t.Errorf("%s = L %v C %v H %v alpha %v, want L %v", expr, got.L, got.C, got.H, got.Alpha(), want)
		}
	}
	if _, err := evaluate("darken(a, red)", lookup, nil); err == nil {
		t.Error("darken accepted a colour for points")
	}
}

// Expressions nest: an argument can be another expression, and a CSS literal keeps its own commas.
func TestEvaluate_Nested(t *testing.T) {
	a := color.MustParse("oklch(50% 0.05 10)")
	b := color.MustParse("oklch(70% 0.10 200)")
	lookup := func(n string) (color.Color, error) {
		if c, ok := map[string]color.Color{"a": a, "b": b}[n]; ok {
			return c, nil
		}
		return color.Parse(n)
	}
	red := func(n string) (float64, bool) {
		if n == "red" {
			return 27, true
		}
		return 0, false
	}
	mix := func(x, y color.Color) color.Color {
		c, err := color.Mix(x, y, 0.5, color.SpaceOKLab)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	for expr, want := range map[string]color.Color{
		"lightness(hue(a, red), b)":  color.OKLCH(b.L, a.C, 27),
		"mix(hue(a, red), b, 50)":    mix(color.OKLCH(a.L, a.C, 27), b),
		"mix(rgb(255, 0, 0), b, 50)": mix(color.MustParse("rgb(255, 0, 0)"), b),
	} {
		got, err := evaluate(expr, lookup, red)
		if err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		if math.Abs(got.L-want.L) > 1e-12 || math.Abs(got.C-want.C) > 1e-12 || math.Abs(got.H-want.H) > 1e-12 || math.Abs(got.Alpha()-want.Alpha()) > 1e-12 {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}
