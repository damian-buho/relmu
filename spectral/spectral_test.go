// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

func TestCMF_TableEdges(t *testing.T) {
	if _, y, _, ok := CMF(550); !ok || y != 0.9949501 {
		t.Errorf("ȳ(550) = %v, CIE 0.9949501", y)
	}
	if x, _, _, ok := CMF(550.5); !ok || math.Abs(x-(0.4334499+0.4487953)/2) > 1e-12 {
		t.Errorf("x̄(550.5) = %v, not halfway", x)
	}
	for nm, want := range map[float64]bool{359.999: false, 360: true, 830: true, 830.001: false, math.NaN(): false} {
		if _, _, _, ok := CMF(nm); ok != want {
			t.Errorf("CMF(%v) ok = %v", nm, ok)
		}
	}
}

// 550 nm = 545.08 THz = 2.254 eV; hc/(λe) with the exact SI constants is 2.254258153330914.
func TestPhoton_550nm(t *testing.T) {
	if f := Frequency(550); math.Abs(f/1e12-545.0771963636364) > 1e-9 {
		t.Errorf("Frequency(550) = %v THz", f/1e12)
	}
	if e := PhotonEnergy(550); math.Abs(e-2.254258153330914) > 1e-12 {
		t.Errorf("PhotonEnergy(550) = %v eV", e)
	}
	if nm := WavelengthOfEnergy(PhotonEnergy(550)); math.Abs(nm-550) > 1e-9 {
		t.Errorf("energy round trip = %v nm", nm)
	}
	if nm := WavelengthAt(Frequency(380)); math.Abs(nm-380) > 1e-9 {
		t.Errorf("frequency round trip = %v nm", nm)
	}
}

// Rows printed by colour-science 0.4.6 uv_to_CCT_Ohno2013(xy_to_UCS_uv(xy)), CIE 1931 2° CMFs.
func TestCCT_ColourScienceParity(t *testing.T) {
	rows := []struct{ x, y, k, duv float64 }{
		{0.3127, 0.3290, 6504.347955024435, 0.003207202491977812},
		{0.44757, 0.40745, 2855.6840633069, 4.519893001694945e-06},
		{0.34567, 0.35850, 5001.8320548067, 0.003205227620139084},
		{0.28, 0.29, 9972.380487478918, 0.0013014028437487433},
		{0.38, 0.40, 4167.154953681488, 0.010655597412662976},
		{0.45, 0.38, 2591.5570723845717, -0.010945926416498275},
	}
	for _, r := range rows {
		k, duv, ok := CCT(color.FromXYY(r.x, r.y, 0.5))
		if !ok || math.Abs(k-r.k) > 0.5 || math.Abs(duv-r.duv) > 1e-5 {
			t.Errorf("CCT(%v, %v) = %v K Duv %v (%v), colour-science %v K Duv %v", r.x, r.y, k, duv, ok, r.k, r.duv)
		}
	}
	if k, _, _ := CCT(color.FromXYY(0.3127, 0.3290, 0.5)); math.Round(k) != 6504 {
		t.Errorf("D65 = %v K, want 6504", k)
	}
}

// offPlanck is the colour at kelvin moved duv along the Planckian locus normal in CIE 1960 uv.
func offPlanck(kelvin, duv float64) color.Color {
	u, v := planckUV(kelvin)
	ua, va := planckUV(kelvin * 0.9999)
	ub, vb := planckUV(kelvin * 1.0001)
	n := math.Hypot(ub-ua, vb-va)
	nu, nv := -(vb-va)/n, (ub-ua)/n
	if nv < 0 {
		nu, nv = -nu, -nv
	}
	u, v = u+duv*nu, v+duv*nv
	d := 2*u - 8*v + 4
	return color.FromXYY(3*u/d, 2*v/d, 0.5)
}

func TestCCT_DuvEdge(t *testing.T) {
	for _, tc := range []struct {
		duv  float64
		want bool
	}{{0.0499, true}, {0.0501, false}, {-0.0499, true}, {-0.0501, false}} {
		k, duv, ok := CCT(offPlanck(6500, tc.duv))
		if ok != tc.want {
			t.Errorf("Duv %v: got %v K Duv %v ok %v", tc.duv, k, duv, ok)
		}
		if ok && (math.Abs(duv-tc.duv) > 1e-4 || math.Abs(k-6500) > 5) {
			t.Errorf("Duv %v: measured %v K Duv %v", tc.duv, k, duv)
		}
	}
}

// WhiteCCT answers only within ANSI C78.377’s Duv, on both sides of the locus.
func TestWhiteCCT_DuvEdge(t *testing.T) {
	for _, tc := range []struct {
		duv  float64
		want bool
	}{{0.0059, true}, {0.0061, false}, {-0.0059, true}, {-0.0061, false}} {
		if k, duv, ok := WhiteCCT(offPlanck(6500, tc.duv)); ok != tc.want {
			t.Errorf("Duv %v: got %v K Duv %v ok %v", tc.duv, k, duv, ok)
		}
	}
}

func TestCCT_RangeEdge(t *testing.T) {
	for _, tc := range []struct {
		k    float64
		want bool
	}{{1005, true}, {995, false}, {19900, true}, {20100, false}} {
		if k, _, ok := CCT(offPlanck(tc.k, 0)); ok != tc.want {
			t.Errorf("%v K: got %v ok %v", tc.k, k, ok)
		}
	}
}

// Rows printed by colour-science 0.4.6 dominant_wavelength and excitation_purity against D65 xy (0.3127, 0.3290);
// it rounds wavelength to the nearest table nanometre and closes the locus at 360 and 830 nm.
func TestDominant_ColourScienceParity(t *testing.T) {
	rows := []struct {
		x, y, nm, purity float64
		comp             bool
	}{
		{0.2, 0.6, 524, 0.5413162992485749, false},
		{0.6, 0.35, 604, 0.8613751089918865, false},
		{0.15, 0.1, 471, 0.8546201945374062, false},
		{0.35, 0.2, 533, 0.5630181291114636, true},
		{0.3, 0.5, 548, 0.45148361543709853, false},
	}
	for _, r := range rows {
		d, ok := Dominant(color.FromXYY(r.x, r.y, 0.3))
		if !ok || math.Abs(d.NM-r.nm) > 1 || d.Complementary != r.comp || math.Abs(d.Purity-r.purity) > 0.01 {
			t.Errorf("Dominant(%v, %v) = %+v %v, colour-science %v nm purity %v complementary %v", r.x, r.y, d, ok, r.nm, r.purity, r.comp)
		}
	}
}

// Monochromatic light is its own dominant wavelength at purity 1; between table rows the locus is a chord, not a curve.
func TestDominant_Monochromatic(t *testing.T) {
	for nm, tol := range map[float64]float64{450: 1e-6, 550: 1e-6, 610: 1e-6, 550.5: 0.01} {
		x, y, _ := Chromaticity(nm)
		d, ok := Dominant(color.FromXYY(x, y, 0.2))
		if !ok || d.Complementary || math.Abs(d.NM-nm) > tol || math.Abs(d.Purity-1) > 1e-9 {
			t.Errorf("%v nm: %+v %v", nm, d, ok)
		}
	}
	if _, ok := Dominant(color.FromXYY(0.3127, 0.3290, 0.5)); ok {
		t.Error("the white has a dominant wavelength")
	}
}

// A hair inside the locus at 550 nm is real; a hair outside is not.
func TestIsReal_LocusEdge(t *testing.T) {
	x, y, _ := Chromaticity(550)
	w := color.SRGBSpace.White
	at := func(f float64) color.Color { return color.FromXYY(w[0]+(x-w[0])*f, w[1]+(y-w[1])*f, 0.3) }
	if !IsReal(at(0.9999)) || IsReal(at(1.0001)) {
		t.Errorf("550 nm edge: inside %v, outside %v", IsReal(at(0.9999)), IsReal(at(1.0001)))
	}
	if !IsReal(color.MustParse("black")) || !IsReal(color.MustParse("#ff0000")) || IsReal(color.MustParse("oklch(50% 1.5 250)")) {
		t.Error("black and sRGB red are real, oklch(50% 1.5 250) is not")
	}
}

// One table point (L 50, h 120) holds on either side of its maximum chroma.
func TestInPointer_Edge(t *testing.T) {
	top := PointerChroma(50, 120)
	if top != pointer[(50-pointerMinL)/pointerStepL][120/pointerStepH] {
		t.Fatalf("PointerChroma off the grid point: %v", top)
	}
	in := color.FromLChUnder(50, top-0.01, 120, IlluminantC)
	out := color.FromLChUnder(50, top+0.01, 120, IlluminantC)
	if !InPointer(in) || InPointer(out) {
		t.Errorf("C %v: inside %v, outside %v", top, InPointer(in), InPointer(out))
	}
	if PointerChroma(50, 355) != (pointer[7][35]+pointer[7][0])/2 {
		t.Error("hue does not wrap from 350 to 0")
	}
	if PointerChroma(100, 0) != PointerChroma(90, 0) || PointerChroma(0, 0) != PointerChroma(15, 0) {
		t.Error("lightness is not clamped to 15…90")
	}
}

func TestDisplay_VisibleEdge(t *testing.T) {
	for nm, want := range map[float64]bool{379.9: false, 380: true, 750: true, 750.1: false} {
		c, ok := Display(nm)
		if ok != want {
			t.Errorf("Display(%v) ok = %v", nm, ok)
		}
		if ok && (c.C < 0.1 || !inSRGB(c)) {
			t.Errorf("Display(%v) = %v, not a vivid sRGB colour", nm, c)
		}
	}
	g, _ := Display(530)
	if g.H < 120 || g.H > 160 {
		t.Errorf("530 nm hue %v, not green", g.H)
	}
}

func inSRGB(c color.Color) bool {
	r, g, b := c.SRGB()
	return min(r, g, b) >= -1e-4 && max(r, g, b) <= 1+1e-4
}

func TestChromaticity_OutOfRange(t *testing.T) {
	if _, _, ok := Chromaticity(359); ok {
		t.Error("Chromaticity(359) ok")
	}
	if _, y, ok := Chromaticity(550); !ok || y <= 0 {
		t.Errorf("Chromaticity(550) ok %v y %v", ok, y)
	}
}

func TestCCT_Black(t *testing.T) {
	if _, _, ok := CCT(color.MustParse("black")); ok {
		t.Error("black has a CCT")
	}
}

func TestParseCMF_PanicsOnBrokenTable(t *testing.T) {
	rows := []string{
		"360,0.1,0.2",
		"360,x,0.2,0.3",
		"361,0.1,0.2,0.3",
		"360,0.1,0.2,0.3",
	}
	for _, src := range rows {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("parseCMF(%q) did not panic", src)
				}
			}()
			parseCMF(src)
		}()
	}
}

func TestParsePointer_PanicsOnBrokenTable(t *testing.T) {
	rows := []string{
		"50,10",
		"50,x,10",
		"50,10,10",
	}
	for _, src := range rows {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("parsePointer(%q) did not panic", src)
				}
			}()
			parsePointer(src)
		}()
	}
}

// A ray parallel to a locus segment skips that segment instead of dividing by zero.
func TestCrossing_ParallelSegment(t *testing.T) {
	e := [2]float64{locus[1][0] - locus[0][0], locus[1][1] - locus[0][1]}
	if _, ok := crossing([2]float64{0.3, 0.3}, e, true); !ok {
		t.Error("ray across the locus found no crossing")
	}
}
