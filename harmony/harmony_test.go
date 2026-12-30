// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package harmony

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/scale"
)

func TestWheels_MunsellRequiresTwoColours(t *testing.T) {
	one := []color.Color{color.FromSRGB(1, 0, 0)}
	two := append(append([]color.Color{}, one...), color.FromSRGB(0, 1, 0))
	if got := Wheels(nil); len(got) != 2 || got[0] != OKLCH || got[1] != RYB {
		t.Fatalf("Wheels(nil) = %v", got)
	}
	if got := Wheels(one); len(got) != 2 {
		t.Fatalf("Wheels(one) = %v", got)
	}
	got := Wheels(two)
	if len(got) != 3 || got[2] != Munsell {
		t.Fatalf("Wheels(two) = %v", got)
	}
	if _, err := ParseWheel("munsell", one); err == nil {
		t.Error("Munsell parsed without two colours")
	}
	if w, err := ParseWheel("munsell", two); err != nil || w != Munsell {
		t.Errorf("ParseWheel(munsell) = %v, %v", w, err)
	}
}

func TestGenerate_OKLCHSchemes(t *testing.T) {
	base := color.OKLCH(0.6, 0.15, 350).WithAlpha(0.5)
	tests := []struct {
		scheme Scheme
		hues   []float64
	}{
		{Complementary, []float64{350, 170}},
		{SplitComplementary, []float64{350, 140, 200}},
		{Analogous, []float64{350, 20, 320}},
		{Triadic, []float64{350, 110, 230}},
		{Square, []float64{350, 80, 170, 260}},
		{Rectangle, []float64{350, 50, 170, 230}},
	}
	for _, tt := range tests {
		t.Run(string(tt.scheme), func(t *testing.T) {
			got, err := Generate(OKLCH, base, tt.scheme, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.hues) {
				t.Fatalf("got %d colours, want %d", len(got), len(tt.hues))
			}
			for i, want := range tt.hues {
				if math.Abs(got[i].Color.H-want) > 1e-9 || got[i].Color.L != base.L || got[i].Color.C != base.C {
					t.Errorf("step %d = %v, want hue %v at L/C %v/%v", i, got[i].Color, want, base.L, base.C)
				}
				if got[i].Color.Alpha() != base.Alpha() {
					t.Errorf("step %d alpha = %v, want %v", i, got[i].Color.Alpha(), base.Alpha())
				}
			}
			if got[0].Name != "base" || got[0].Color != base {
				t.Errorf("first step = %+v, want the input", got[0])
			}
		})
	}
}

func TestGenerate_RYBSchemes(t *testing.T) {
	red := color.FromSRGB(1, 0, 0)
	tests := []struct {
		scheme Scheme
		ryb    [][3]float64
	}{
		{Complementary, [][3]float64{{1, 0, 0}, {0, 1, 1}}},
		{SplitComplementary, [][3]float64{{1, 0, 0}, {0, 1, 0.5}, {0, 0.5, 1}}},
		{Analogous, [][3]float64{{1, 0, 0}, {1, 0.5, 0}, {1, 0, 0.5}}},
		{Triadic, [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}},
		{Square, [][3]float64{{1, 0, 0}, {0.5, 1, 0}, {0, 1, 1}, {0.5, 0, 1}}},
		{Rectangle, [][3]float64{{1, 0, 0}, {1, 1, 0}, {0, 1, 1}, {0, 0, 1}}},
	}
	for _, tt := range tests {
		t.Run(string(tt.scheme), func(t *testing.T) {
			got, err := Generate(RYB, red, tt.scheme, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.ryb) {
				t.Fatalf("got %d colours, want %d", len(got), len(tt.ryb))
			}
			for i, want := range tt.ryb {
				wantColor := color.FromRYB(want[0], want[1], want[2])
				assertSameColor(t, got[i].Color, wantColor)
			}
		})
	}
}

func TestGenerate_RYBPrimaryComplements(t *testing.T) {
	tests := []struct {
		name string
		in   color.Color
		want color.Color
	}{
		{"red-green", color.FromSRGB(1, 0, 0), color.FromSRGB(0, 1, 0)},
		{"yellow-purple", color.FromSRGB(1, 1, 0), color.FromRYB(1, 0, 1)},
		{"blue-orange", color.FromSRGB(0, 0, 1), color.FromRYB(1, 1, 0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Generate(RYB, tt.in, Complementary, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertSameColor(t, got[1].Color, tt.want)
		})
	}
}

func TestGenerate_MunsellSchemes(t *testing.T) {
	anchors := munsellAnchors()
	base := anchors[0]
	tests := []struct {
		scheme Scheme
		hues   []float64
	}{
		{Complementary, []float64{0, 180}},
		{SplitComplementary, []float64{0, 150, 210}},
		{Analogous, []float64{0, 30, 330}},
		{Triadic, []float64{0, 120, 240}},
		{Square, []float64{0, 90, 180, 270}},
		{Rectangle, []float64{0, 60, 180, 240}},
	}
	for _, tt := range tests {
		t.Run(string(tt.scheme), func(t *testing.T) {
			got, err := Generate(Munsell, base, tt.scheme, anchors)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.hues) {
				t.Fatalf("got %d colours, want %d", len(got), len(tt.hues))
			}
			for i, want := range tt.hues {
				if math.Abs(got[i].Color.H-want) > 1e-9 {
					t.Errorf("step %d hue = %v, want %v", i, got[i].Color.H, want)
				}
			}
		})
	}
}

func TestGenerate_MonochromaticEveryWheel(t *testing.T) {
	anchors := munsellAnchors()
	for _, tt := range []struct {
		wheel Wheel
		base  color.Color
		data  []color.Color
	}{
		{OKLCH, color.OKLCH(0.6, 0.15, 30), nil},
		{RYB, color.FromSRGB(1, 0, 0), nil},
		{Munsell, anchors[0], anchors},
	} {
		t.Run(string(tt.wheel), func(t *testing.T) {
			got, err := Generate(tt.wheel, tt.base, Monochromatic, tt.data)
			if err != nil {
				t.Fatal(err)
			}
			want := scale.Ramp(tt.base)
			if len(got) != len(want) {
				t.Fatalf("got %d colours, want %d", len(got), len(want))
			}
			for i := range got {
				if got[i].Name != want[i].Name || got[i].Color.L != want[i].Color.L || got[i].Color.C != want[i].Color.C || got[i].Color.H != want[i].Color.H {
					t.Errorf("step %d = %+v, want %+v", i, got[i], want[i])
				}
			}
		})
	}
}

func TestWheelColors_EveryWheel(t *testing.T) {
	anchors := munsellAnchors()
	for _, tt := range []struct {
		wheel Wheel
		base  color.Color
		data  []color.Color
	}{
		{OKLCH, color.OKLCH(0.6, 0.15, 350).WithAlpha(0.5), nil},
		{RYB, color.FromSRGB(1, 0, 0).WithAlpha(0.5), nil},
		{Munsell, anchors[0].WithAlpha(0.5), anchors},
	} {
		t.Run(string(tt.wheel), func(t *testing.T) {
			got, err := WheelColors(tt.wheel, tt.base, tt.data)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 24 || got[0].Name != "h000" || got[23].Name != "h345" {
				t.Fatalf("wheel has %d steps or wrong names", len(got))
			}
			if got[0].Color != tt.base {
				t.Errorf("first colour = %v, want input %v", got[0].Color, tt.base)
			}
			for i, step := range got {
				if step.Color.Alpha() != tt.base.Alpha() {
					t.Errorf("step %d alpha = %v, want %v", i, step.Color.Alpha(), tt.base.Alpha())
				}
			}
		})
	}
}

func TestGenerate_AchromaticStaysAchromatic(t *testing.T) {
	grey := color.OKLCH(0.5, 0, 0).WithAlpha(0.5)
	for _, wheel := range []Wheel{OKLCH, RYB} {
		for _, scheme := range Schemes {
			if scheme == Monochromatic {
				continue
			}
			got, err := Generate(wheel, grey, scheme, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i, step := range got {
				if step.Color != grey {
					t.Errorf("%s/%s step %d = %v, want grey", wheel, scheme, i, step.Color)
				}
			}
		}
	}
}

func TestGenerate_RejectsUnknownOrUnavailableInput(t *testing.T) {
	base := color.FromSRGB(1, 0, 0)
	if _, err := Generate(Munsell, base, Complementary, nil); err == nil {
		t.Error("Munsell generated without data")
	}
	if _, err := Generate(Wheel("rgb"), base, Complementary, nil); err == nil {
		t.Error("unknown wheel accepted")
	}
	if _, err := Generate(OKLCH, base, Scheme("bogus"), nil); err == nil {
		t.Error("unknown scheme accepted")
	}
	if _, err := ParseScheme("bogus"); err == nil {
		t.Error("unknown scheme parsed")
	}
}

func munsellAnchors() []color.Color {
	out := make([]color.Color, 6)
	for i := range out {
		out[i] = color.OKLCH(0.6, 0.15, float64(i*60))
	}
	return out
}

func assertSameColor(t *testing.T, got, want color.Color) {
	t.Helper()
	gr, gg, gb := got.SRGB()
	wr, wg, wb := want.SRGB()
	if math.Abs(gr-wr)+math.Abs(gg-wg)+math.Abs(gb-wb) > 1e-9 || got.Alpha() != want.Alpha() {
		t.Errorf("got %v (%v %v %v), want %v (%v %v %v)", got, gr, gg, gb, want, wr, wg, wb)
	}
}
