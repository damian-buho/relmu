// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"math"
	"testing"
)

// roundTripInputs are sRGB colours at the cube’s corners, a hue wrap and inside it.
var roundTripInputs = []string{
	"#000000", "#ffffff", "#808080", "#ff0000", "#00ff00", "#0000ff", "#ffff00", "#00ffff", "#ff00ff",
	"#eab308", "#3a7bd5", "#c71585", "#ff0080", "#fe0001", "#010101", "#fefefe",
}

// roundTripTolerance is the OKLab ΔE a printed notation may lose, sized by the printed precision.
const roundTripTolerance = 2e-3

func TestModels_EveryNotationParsesBack(t *testing.T) {
	for _, m := range Models {
		if m.Family == FamilyTerminal || m.Name == "ryb" { // Sugita–Takahashi RYB is not reversible
			continue
		}
		for _, in := range roundTripInputs {
			c := MustParse(in)
			s := m.String(c)
			back, err := Parse(s)
			if err != nil {
				t.Errorf("%s: Parse(%q) = %v", m.Name, s, err)
				continue
			}
			if d := deltaEOK(c, back); d > roundTripTolerance {
				t.Errorf("%s: %s → %q → %s, ΔE %.5f", m.Name, in, s, back.Hex(), d)
			}
		}
	}
}

func TestModels_AlphaParsesBack(t *testing.T) {
	c := MustParse("#eab30880")
	for _, m := range Models {
		if m.From == nil {
			continue
		}
		back, err := Parse(m.String(c))
		if err != nil || math.Abs(back.Alpha()-c.Alpha()) > 1e-3 {
			t.Errorf("%s: %q → alpha %v, %v", m.Name, m.String(c), back.Alpha(), err)
		}
	}
}

func TestModels_NamesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, m := range Models {
		if seen[m.Name] || seen[m.prefix()] {
			t.Errorf("model %q or prefix %q twice", m.Name, m.prefix())
		}
		seen[m.Name], seen[m.prefix()] = true, true
	}
}

func TestParse_ColorXYZIsD65(t *testing.T) {
	a, b := MustParse("color(xyz 0.5 0.4 0.3)"), MustParse("color(xyz-d65 0.5 0.4 0.3)")
	if deltaEOK(a, b) != 0 {
		t.Errorf("color(xyz) = %s, color(xyz-d65) = %s", a, b)
	}
}

func TestRGBSpaces_SRGBMatrixFromPrimaries(t *testing.T) {
	m := SRGBLinearSpace.ToXYZ()
	for i := range 3 {
		for j := range 3 {
			if d := math.Abs(m[i][j] - srgbToXYZ[i][j]); d > 1e-15 {
				t.Errorf("[%d][%d] = %v, CSS %v", i, j, m[i][j], srgbToXYZ[i][j])
			}
		}
	}
}

func TestCMYK_Edges(t *testing.T) {
	rows := []struct {
		in   string
		want [4]float64
	}{
		{"#000000", [4]float64{0, 0, 0, 1}},
		{"#ffffff", [4]float64{0, 0, 0, 0}},
		{"#ff0000", [4]float64{0, 1, 1, 0}},
		{"#010101", [4]float64{0, 0, 0, 254.0 / 255}},
	}
	for _, r := range rows {
		c, m, y, k := MustParse(r.in).CMYK()
		for i, v := range [4]float64{c, m, y, k} {
			if math.Abs(v-r.want[i]) > 1e-9 {
				t.Errorf("CMYK(%s) = %v %v %v %v, want %v", r.in, c, m, y, k, r.want)
				break
			}
		}
	}
}

// TestRYB_SugitaTable1 pins the RGB cube corners to Table 1 of Sugita and Takahashi 2017.
func TestRYB_SugitaTable1(t *testing.T) {
	rows := map[string][3]float64{
		"#ff0000": {1, 0, 0}, "#00ff00": {0, 1, 1}, "#0000ff": {0, 0, 1}, "#ffff00": {0, 1, 0},
		"#00ffff": {0, 0.5, 1}, "#ff00ff": {1, 0, 0.5}, "#000000": {1, 1, 1}, "#ffffff": {0, 0, 0},
	}
	for in, want := range rows {
		r, y, b := MustParse(in).RYB()
		if math.Abs(r-want[0])+math.Abs(y-want[1])+math.Abs(b-want[2]) > 1e-9 {
			t.Errorf("RYB(%s) = %v %v %v, want %v", in, r, y, b, want)
		}
	}
}

// TestRYB_SugitaTable2 pins the RYB cube corners to Table 2 of Sugita and Takahashi 2017.
func TestRYB_SugitaTable2(t *testing.T) {
	rows := []struct{ ryb, rgb [3]float64 }{
		{[3]float64{1, 0, 0}, [3]float64{1, 0, 0}}, {[3]float64{0, 1, 0}, [3]float64{1, 1, 0}},
		{[3]float64{0, 0, 1}, [3]float64{0, 0, 1}}, {[3]float64{1, 1, 0}, [3]float64{1, 0.5, 0}},
		{[3]float64{0, 1, 1}, [3]float64{0, 1, 0}}, {[3]float64{1, 0, 1}, [3]float64{0.5, 0, 1}},
		{[3]float64{0, 0, 0}, [3]float64{1, 1, 1}}, {[3]float64{1, 1, 1}, [3]float64{0, 0, 0}},
	}
	for _, r := range rows {
		gr, gg, gb := FromRYB(r.ryb[0], r.ryb[1], r.ryb[2]).SRGB()
		if math.Abs(gr-r.rgb[0])+math.Abs(gg-r.rgb[1])+math.Abs(gb-r.rgb[2]) > 1e-9 {
			t.Errorf("FromRYB(%v) = %v %v %v, want %v", r.ryb, gr, gg, gb, r.rgb)
		}
	}
}

// TestYUV_BT470Primaries pins red, green and blue against BT.470’s Umax 0.436 and Vmax 0.615.
func TestYUV_BT470Primaries(t *testing.T) {
	rows := map[string][3]float64{
		"#ff0000": {0.299, -0.436 * 0.299 / 0.886, 0.615},
		"#00ff00": {0.587, -0.436 * 0.587 / 0.886, -0.615 * 0.587 / 0.701},
		"#0000ff": {0.114, 0.436, -0.615 * 0.114 / 0.701},
	}
	for in, want := range rows {
		y, u, v := MustParse(in).YUV()
		if math.Abs(y-want[0])+math.Abs(u-want[1])+math.Abs(v-want[2]) > 1e-9 {
			t.Errorf("YUV(%s) = %v %v %v, want %v", in, y, u, v, want)
		}
	}
}

func TestANSI_Edges(t *testing.T) {
	rows := []struct {
		in        string
		a16, a256 int
	}{
		{"#000000", 0, 16}, {"#ffffff", 15, 231}, {"#ff0000", 9, 196}, {"#cd0000", 1, 160}, {"#080808", 0, 232}, {"#eeeeee", 7, 255},
	}
	for _, r := range rows {
		c := MustParse(r.in)
		if got := ANSI16(c); got != r.a16 {
			t.Errorf("ANSI16(%s) = %d, want %d", r.in, got, r.a16)
		}
		if got := ANSI256(c); got != r.a256 {
			t.Errorf("ANSI256(%s) = %d, want %d", r.in, got, r.a256)
		}
	}
}

func deltaEOK(a, b Color) float64 {
	l1, a1, b1 := a.OKLab()
	l2, a2, b2 := b.OKLab()
	return math.Sqrt((l1-l2)*(l1-l2) + (a1-a2)*(a1-a2) + (b1-b2)*(b1-b2))
}
