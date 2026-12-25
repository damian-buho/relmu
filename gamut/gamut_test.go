// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package gamut

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// Rows printed by palette-lab 13f5252 lab/color.py clip().
func TestClipChroma_LabParity(t *testing.T) {
	rows := []struct {
		l, c, h, want float64
		hex           string
	}{
		{0.7, 0.3, 150, 0.1927826500497759, "#00be58"},
		{0.6, 0.35, 30, 0.24064844129607077, "#ee1300"},
		{0.9, 0.2, 250, 0.050508476048707965, "#c5e1ff"},
		{0.5, 0.4, 300, 0.266907187923789, "#8000e0"},
		{0.95, 0.15, 100, 0.10742832119576631, "#fff19b"},
		{0.3, 0.2, 270, 0.19663713909685612, "#16008e"},
	}
	for _, r := range rows {
		got := ClipChroma(color.OKLCH(r.l, r.c, r.h))
		if math.Abs(got.C-r.want) > 1e-12 || got.Hex() != r.hex || got.L != r.l || got.H != r.h {
			t.Errorf("ClipChroma(%v %v %v) = %v %s, palette-lab %v %s", r.l, r.c, r.h, got.C, got.Hex(), r.want, r.hex)
		}
	}
}

// Rows printed by colorjs.io 0.6.1 toGamut({space: "srgb", method: "css"}), as OKLCH and sRGB.
func TestMapCSS_ColorjsParity(t *testing.T) {
	rows := []struct {
		in      string
		l, c, h float64
		r, g, b float64
	}{
		{"oklch(70% 0.3 150)", 0.709115179371923, 0.21033618311265162, 147.07312700561664, 0, 0.7606290651816945, 0.2810352237858818},
		{"oklch(60% 0.35 30)", 0.6137129506655944, 0.2518388882421155, 29.23388027962801, 0.9701752231692354, 0, 0},
		{"oklch(90% 0.2 250)", 0.8949812656868917, 0.05763982216673305, 239.04392885748376, 0.730136717830962, 0.8883307548938199, 1},
		{"oklch(50% 0.4 300)", 0.5134528046339868, 0.2756853378247684, 298.9504137014928, 0.5142517657149823, 0, 0.9169196175738749},
		{"oklch(95% 0.15 100)", 0.9439654370419447, 0.1499579814794421, 103.0020632595324, 1, 0.9436901967602859, 0.4364960614542666},
		{"oklch(30% 0.2 270)", 0.3024760509834931, 0.1983135405867254, 269.9546576878464, 0.08653199513637977, 0, 0.5616112808506334},
		{"oklch(83.34% 0.0552 92.18)", 0.8334, 0.0552, 92.18, 0.8353244376853504, 0.7843609389291971, 0.6275849413733048},
		{"oklch(100% 0.1 0)", 1, 0, 0, 1, 1, 1},
		{"oklch(0% 0.1 0)", 0, 0, 0, 0, 0, 0},
	}
	for _, row := range rows {
		got := MapCSS(color.MustParse(row.in))
		r, g, b := got.SRGB()
		if math.Abs(got.L-row.l) > 1e-4 || math.Abs(got.C-row.c) > 1e-4 || math.Abs(r-row.r) > 1e-4 || math.Abs(g-row.g) > 1e-4 || math.Abs(b-row.b) > 1e-4 {
			t.Errorf("MapCSS(%s) = %v (%v %v %v), colorjs L %v C %v rgb %v %v %v", row.in, got, r, g, b, row.l, row.c, row.r, row.g, row.b)
		}
		if row.c > 0.01 && math.Abs(got.H-row.h) > 1e-2 {
			t.Errorf("MapCSS(%s) hue %v, colorjs %v", row.in, got.H, row.h)
		}
	}
}

func TestInSRGB_EpsEdge(t *testing.T) {
	inside := color.FromSRGB(1+Eps, 0.5, 0.5)
	outside := color.FromSRGB(1+Eps+1e-6, 0.5, 0.5)
	if !InSRGB(inside, Eps*1.0001) {
		t.Error("channel at 1+eps rejected")
	}
	if InSRGB(outside, Eps) {
		t.Error("channel past 1+eps accepted")
	}
	if !InSRGB(color.MustParse("#ffffff"), Eps) || !InSRGB(color.MustParse("#000000"), Eps) {
		t.Error("sRGB corners rejected")
	}
}

func TestMapCSS_JNDEdge(t *testing.T) {
	for _, in := range []string{"oklch(70% 0.3 150)", "oklch(60% 0.35 30)", "oklch(50% 0.4 300)"} {
		c := color.MustParse(in)
		got := MapCSS(c)
		if !InSRGB(got, 1e-9) {
			t.Errorf("MapCSS(%s) = %v still outside sRGB", in, got)
		}
		if e := DeltaEOK(got, color.OKLCH(got.L, got.C, got.H)); e >= JND {
			t.Errorf("MapCSS(%s) moved %v ≥ JND from its own chroma step", in, e)
		}
	}
}

func TestReport_ListsOnlyMovedSorted(t *testing.T) {
	got := Report(map[string]color.Color{
		"zest": color.MustParse("oklch(70% 0.3 150)"),
		"gold": color.MustParse("oklch(83.34% 0.0552 92.18)"),
		"acid": color.MustParse("oklch(60% 0.35 30)"),
	}, MapCSS)
	if len(got) != 2 || got[0].Name != "acid" || got[1].Name != "zest" {
		t.Fatalf("Report = %+v, want acid then zest", got)
	}
	for _, m := range got {
		if m.DeltaE <= 0 || m.DeltaE != DeltaEOK(m.From, m.To) {
			t.Errorf("%s: ΔE %v", m.Name, m.DeltaE)
		}
	}
}

// Rows printed by colorjs.io 0.6.1 toGamut({space, method: "css"}): OKLCH, then the space’s encoded channels.
// Inputs of the MapInto goldens: each leaves sRGB and at least one wider space.
const (
	wideGreen    = "oklch(70% 0.4 150)"
	wideRed      = "oklch(60% 0.35 30)"
	wideYellow   = "oklch(90% 0.3 100)"
	rec2020Green = "color(rec2020 0 1 0)"
	wideViolet   = "oklch(40% 0.4 280)"
)

func TestMapInto_ColorjsParity(t *testing.T) {
	for _, row := range []struct {
		space   *color.RGBSpace
		in      string
		l, c, h float64
		r, g, b float64
	}{
		{color.DisplayP3, wideGreen, 0.707735, 0.287756, 147.879629, -0.000000, 0.782484, 0.194446},
		{color.DisplayP3, wideRed, 0.612431, 0.282796, 28.958133, 0.927029, 0.000000, -0.000000},
		{color.DisplayP3, wideYellow, 0.901675, 0.216176, 98.774361, 0.994295, 0.875058, 0.000000},
		{color.DisplayP3, rec2020Green, 0.837571, 0.315905, 150.739659, 0.000000, 0.974072, 0.374448},
		{color.DisplayP3, wideViolet, 0.414658, 0.256687, 278.572178, 0.225763, 0.000000, 0.784772},
		{color.Rec2020, wideGreen, 0.701220, 0.383898, 151.743731, 0.172258, 0.804893, 0.000000},
		{color.Rec2020, wideRed, 0.601307, 0.298901, 26.219050, 0.828321, 0.186102, -0.000000},
		{color.Rec2020, wideYellow, 0.901259, 0.221527, 98.867872, 0.954035, 0.881886, -0.000000},
		{color.Rec2020, rec2020Green, 0.829777, 0.468333, 152.595055, 0.000000, 1.000000, 0.000000},
		{color.Rec2020, wideViolet, 0.412704, 0.275318, 277.899126, 0.305253, -0.000000, 0.822783},
		{color.A98RGB, wideGreen, 0.702687, 0.340389, 151.569047, -0.000000, 0.817052, -0.000000},
		{color.A98RGB, wideRed, 0.612350, 0.251280, 29.233880, 0.829618, 0.000000, 0.000000},
		{color.A98RGB, wideYellow, 0.901821, 0.198278, 98.706891, 0.969846, 0.868418, 0.000000},
		{color.A98RGB, rec2020Green, 0.815535, 0.389222, 152.165116, 0.000000, 1.000000, 0.144273},
		{color.A98RGB, wideViolet, 0.413545, 0.253940, 277.989545, 0.216438, 0.000000, 0.791675},
	} {
		s := row.space
		got := MapInto(color.MustParse(row.in), s)
		r, g, b := got.In(s)
		if math.Abs(got.L-row.l) > 1e-4 || math.Abs(got.C-row.c) > 1e-4 || math.Abs(got.H-row.h) > 1e-2 ||
			math.Abs(r-row.r) > 1e-4 || math.Abs(g-row.g) > 1e-4 || math.Abs(b-row.b) > 1e-4 {
			t.Errorf("MapInto(%s, %s) = %v (%v %v %v), colorjs %v %v %v (%v %v %v)", row.in, s.Name, got, r, g, b, row.l, row.c, row.h, row.r, row.g, row.b)
		}
		if !In(got, s, Eps) {
			t.Errorf("MapInto(%s, %s) left the space", row.in, s.Name)
		}
	}
}

// ForModel maps only for a model defined on sRGB, and only once the colour leaves sRGB.
func TestForModel_EdgeOfSRGB(t *testing.T) {
	hsl, lab := color.Models[0], color.Model{}
	for _, m := range color.Models {
		if m.Name == "hsl" {
			hsl = m
		}
	}
	inside, outside := color.FromSRGB(1, 0.5, 0), color.FromSRGB(1+10*Eps, 0.5, 0)
	for _, tc := range []struct {
		m      color.Model
		c      color.Color
		mapped bool
	}{{hsl, inside, false}, {hsl, outside, true}, {lab, outside, false}} {
		got, mapped := ForModel(tc.m, tc.c)
		if mapped != tc.mapped || (mapped && got != MapCSS(tc.c)) || (!mapped && got != tc.c) {
			t.Errorf("%s %v: got %v mapped %v", tc.m.Name, tc.c, got, mapped)
		}
	}
}

func TestClipChroma_AlreadyInSRGB(t *testing.T) {
	c := color.MustParse("#ff0000")
	if got := ClipChroma(c); got != c {
		t.Errorf("ClipChroma(%v) = %v, want unchanged", c, got)
	}
}

// Every grid colour maps into every space, whether the mapper clips it or searches in chroma.
func TestMapInto_GridLandsInTheSpace(t *testing.T) {
	for _, space := range Spaces {
		for l := 0.05; l < 1; l += 0.05 {
			for c := 0.0; c <= 0.45; c += 0.03 {
				for h := 0.0; h < 360; h += 15 {
					in := color.OKLCH(l, c, h)
					got := MapInto(in, space)
					if !In(got, space, 1e-3) {
						t.Fatalf("MapInto(%v, %s) = %v, outside the space", in, space.Name, got)
					}
				}
			}
		}
	}
}
