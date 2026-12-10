// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"math"
	"testing"
)

// hexDeusBlack is Deus’s black, oklch(15.91% 0 0).
const hexDeusBlack = "#0d0d0d"

// CIELAB D50 and LCh printed by colorjs.io 0.6.1 `to("lab")` and `to("lch")`, used as a black box.
func TestLab_ColorJS(t *testing.T) {
	rows := []struct {
		in      string
		lab     [3]float64
		lch     [3]float64
		hueless bool
	}{
		{"red", [3]float64{54.29054140467191, 80.80492817043522, 69.89096476862429}, [3]float64{54.29054140467191, 106.83718160321469, 40.85765650501162}, false},
		{"#eab308", [3]float64{76.45883637072475, 11.746711350886951, 77.37035717060382}, [3]float64{76.45883637072475, 78.25699582956058, 81.36702922650477}, false},
		{"oklch(83.34% 0.0552 92.18)", [3]float64{80.93254337945632, 0.08018595907394177, 21.808559400132243}, [3]float64{80.93254337945632, 21.808706813956874, 89.78933517599285}, false},
		{"white", [3]float64{100, 0, 0}, [3]float64{100, 0, 0}, true},
		{"black", [3]float64{0, 0, 0}, [3]float64{0, 0, 0}, true},
		{hexDeusBlack, [3]float64{3.6355119764483845, 0, 0}, [3]float64{3.6355119764483845, 0, 0}, true},
	}
	for _, r := range rows {
		c := MustParse(r.in)
		l, a, b := c.Lab()
		for i, got := range []float64{l, a, b} {
			if math.Abs(got-r.lab[i]) > 1e-6 {
				t.Errorf("%s Lab[%d] = %v, colorjs %v", r.in, i, got, r.lab[i])
			}
		}
		l, ch, h := c.LCh()
		if math.Abs(l-r.lch[0]) > 1e-6 || math.Abs(ch-r.lch[1]) > 1e-6 {
			t.Errorf("%s LCh = %v %v, colorjs %v", r.in, l, ch, r.lch)
		}
		if !r.hueless && math.Abs(h-r.lch[2]) > 1e-6 {
			t.Errorf("%s LCh hue = %v, colorjs %v", r.in, h, r.lch[2])
		}
		if r.hueless && h != 0 {
			t.Errorf("%s achromatic hue = %v, want 0", r.in, h)
		}
	}
}

// LCh hue is 0 at or under Achromatic×100 chroma and kept just above it.
func TestLCh_AchromaticEdge(t *testing.T) {
	edge := Achromatic * 100
	for _, tc := range []struct {
		ch   float64
		zero bool
	}{{edge, true}, {edge * (1 + 1e-9), false}} {
		a, b := tc.ch*math.Cos(math.Pi/6), tc.ch*math.Sin(math.Pi/6)
		if _, _, h := lchFromLab(50, a, b); (h == 0) != tc.zero {
			t.Errorf("chroma %v: hue %v, want zero=%v", tc.ch, h, tc.zero)
		}
	}
}

// Under D65 LChUnder is LChD65; FromLChUnder inverts it under another white.
func TestLChUnder_D65AndRoundTrip(t *testing.T) {
	c := MustParse("#7a5c21")
	l, ch, h := c.LChUnder(whiteD65xy)
	wl, wch, wh := c.LChD65()
	if math.Abs(l-wl) > 1e-9 || math.Abs(ch-wch) > 1e-9 || math.Abs(h-wh) > 1e-9 {
		t.Errorf("LChUnder(D65) = %v %v %v, LChD65 %v %v %v", l, ch, h, wl, wch, wh)
	}
	illC := [2]float64{0.31006, 0.31616}
	l, ch, h = c.LChUnder(illC)
	if back := FromLChUnder(l, ch, h, illC); back.Hex() != c.Hex() || math.Abs(back.L-c.L) > 1e-12 {
		t.Errorf("round trip under C: %s", back)
	}
}
