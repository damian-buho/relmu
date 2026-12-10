// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// colour-science 0.4.6 Machado tables on eotf_sRGB(hex), linear light; 0.55 rows blend its 0.5 and 0.6 tables by hand.
func TestSimulate_MachadoGoldens(t *testing.T) {
	for _, r := range []struct {
		d    string
		sev  float64
		hex  string
		want [3]float64
	}{
		{"protan", 1.00, "#d32f2f", [3]float64{0.123297139, 0.099759072, 0.026007633}},
		{"protan", 1.00, "#388e3c", [3]float64{0.281486507, 0.221698631, 0.034367006}},
		{"protan", 1.00, "#1976d2", [3]float64{0.060137546, 0.207501808, 0.669236700}},
		{"protan", 0.55, "#d32f2f", [3]float64{0.291172046, 0.088640458, 0.023773628}},
		{"protan", 0.55, "#388e3c", [3]float64{0.205998775, 0.233465158, 0.040835086}},
		{"protan", 0.55, "#1976d2", [3]float64{0.041190423, 0.194842130, 0.658254014}},
		{"deutan", 1.00, "#d32f2f", [3]float64{0.257260151, 0.202913252, 0.021062449}},
		{"deutan", 1.00, "#388e3c", [3]float64{0.237028035, 0.195128756, 0.054927794}},
		{"deutan", 1.00, "#1976d2", [3]float64{0.012568355, 0.155112618, 0.632088407}},
		{"deutan", 0.55, "#d32f2f", [3]float64{0.354355897, 0.148938639, 0.021716252}},
		{"deutan", 0.55, "#388e3c", [3]float64{0.186717244, 0.217203647, 0.051808496}},
		{"deutan", 0.55, "#1976d2", [3]float64{0.015285291, 0.165720019, 0.637823998}},
		{"tritan", 1.00, "#d32f2f", [3]float64{0.810594368, -0.020422414, 0.031374602}},
		{"tritan", 1.00, "#388e3c", [3]float64{0.020812626, 0.255350493, 0.200932506}},
		{"tritan", 1.00, "#1976d2", [3]float64{-0.116918347, 0.262993549, 0.321154366}},
		{"tritan", 0.55, "#d32f2f", [3]float64{0.689492430, 0.016511569, 0.030829183}},
		{"tritan", 0.55, "#388e3c", [3]float64{0.036992923, 0.262732615, 0.108998600}},
		{"tritan", 0.55, "#1976d2", [3]float64{-0.024544276, 0.209493953, 0.510766888}},
	} {
		got, err := Simulate(color.MustParse(r.hex), r.d, r.sev)
		if err != nil {
			t.Fatal(err)
		}
		lr, lg, lb := got.LinearSRGB()
		for i, v := range []float64{lr, lg, lb} {
			if math.Abs(v-r.want[i]) > 1e-8 {
				t.Errorf("%s %.2f %s channel %d = %.9f, colour-science %.9f", r.d, r.sev, r.hex, i, v, r.want[i])
			}
		}
	}
}

// Severity 0 is the identity, greys stay grey at any severity, and the range ends are inclusive.
func TestSimulate_Edges(t *testing.T) {
	red, grey := color.MustParse("#d32f2f"), color.MustParse("#808080")
	for _, d := range Deficiencies {
		if got, _ := Simulate(red, d, 0); DeltaEOK(got, red) > 1e-9 {
			t.Errorf("%s at 0 moved red by %g", d, DeltaEOK(got, red))
		}
		if got, _ := Simulate(grey, d, 1); DeltaEOK(got, grey) > 1e-5 {
			t.Errorf("%s moved grey by %g", d, DeltaEOK(got, grey))
		}
	}
	for _, sev := range []float64{-0.001, 1.001} {
		if _, err := Simulate(red, "protan", sev); err == nil {
			t.Errorf("severity %g accepted", sev)
		}
	}
	if _, err := Simulate(red, "achromat", 1); err == nil {
		t.Error("unknown type accepted")
	}
}
