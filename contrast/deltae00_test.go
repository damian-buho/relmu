// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// Pairs from Sharma, Wu and Dalal (2005), table 1, including the hue-wrap and achromatic edge rows.
func TestDeltaE00_SharmaTable(t *testing.T) {
	rows := []struct {
		row  int
		p, q [3]float64
		want float64
	}{
		{1, [3]float64{50, 2.6772, -79.7751}, [3]float64{50, 0, -82.7485}, 2.0425},
		{2, [3]float64{50, 3.1571, -77.2803}, [3]float64{50, 0, -82.7485}, 2.8615},
		{7, [3]float64{50, 0, 0}, [3]float64{50, -1, 2}, 2.3669},
		{9, [3]float64{50, 2.49, -0.001}, [3]float64{50, -2.49, 0.0009}, 7.1792},
		{11, [3]float64{50, 2.49, -0.001}, [3]float64{50, -2.49, 0.0011}, 7.2195},
		{13, [3]float64{50, -0.001, 2.49}, [3]float64{50, 0.0009, -2.49}, 4.8045},
		{17, [3]float64{50, 2.5, 0}, [3]float64{73, 25, -18}, 27.1492},
		{18, [3]float64{50, 2.5, 0}, [3]float64{61, -5, 29}, 22.8977},
		{25, [3]float64{60.2574, -34.0099, 36.2677}, [3]float64{60.4626, -34.1751, 39.4387}, 1.2644},
		{34, [3]float64{2.0776, 0.0795, -1.1350}, [3]float64{0.9033, -0.0636, -0.5514}, 0.9082},
	}
	for _, r := range rows {
		for _, sw := range []bool{false, true} {
			p, q := r.p, r.q
			if sw {
				p, q = q, p
			}
			if got := deltaE00(p, q); math.Abs(got-r.want) > 1e-4 {
				t.Errorf("row %d swapped=%v: ΔE00 = %.6f, Sharma %.4f", r.row, sw, got, r.want)
			}
		}
	}
}

// ΔE2000 printed by colorjs.io 0.6.1 deltaE2000, used as a black box.
func TestDeltaE00_ColorJS(t *testing.T) {
	rows := []struct {
		a, b string
		want float64
	}{
		{"#eab308", "#d9cca4", 18.362325498048715},
		{"red", "#ff3300", 3.3513421009890796},
		{"gold", "gold", 0},
	}
	for _, r := range rows {
		if got := DeltaE00(color.MustParse(r.a), color.MustParse(r.b)); math.Abs(got-r.want) > 1e-6 {
			t.Errorf("DeltaE00(%s, %s) = %v, colorjs %v", r.a, r.b, got, r.want)
		}
	}
}
