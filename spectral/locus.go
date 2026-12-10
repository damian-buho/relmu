// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

import (
	"math"

	"kiota.ch/damian-buho/relmu/color"
)

// LocusMinNM and LocusMaxNM are the spectral locus ends the purple line joins, as CIE 015 draws it.
const (
	LocusMinNM = 380
	LocusMaxNM = 780
)

// locus is the xy chromaticity of every whole nanometre from LocusMinNM to LocusMaxNM.
var locus = func() [][2]float64 {
	out := make([][2]float64, 0, LocusMaxNM-LocusMinNM+1)
	for nm := LocusMinNM; nm <= LocusMaxNM; nm++ {
		x, y, _ := Chromaticity(float64(nm))
		out = append(out, [2]float64{x, y})
	}
	return out
}()

// Chromaticity is the CIE 1931 xy of monochromatic light of wavelength nm, false outside MinNM…MaxNM.
func Chromaticity(nm float64) (x, y float64, ok bool) {
	X, Y, Z, ok := CMF(nm)
	if !ok || X+Y+Z == 0 {
		return 0, 0, false
	}
	return X / (X + Y + Z), Y / (X + Y + Z), true
}

// IsReal reports whether c is a colour light can make: black, or xy inside the spectral locus closed by the purple
// line.
func IsReal(c color.Color) bool {
	x, y, lum := c.XYY()
	if lum <= 0 {
		return lum == 0
	}
	in := false
	for i, j := 0, len(locus)-1; i < len(locus); j, i = i, i+1 {
		a, b := locus[i], locus[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// Dominance is where the ray from the white through a colour leaves the locus.
type Dominance struct {
	// NM is the dominant wavelength, or the complementary one when Complementary.
	NM float64
	// Complementary is true when the ray meets the purple line: no wavelength matches, its opposite does.
	Complementary bool
	// Purity is the excitation purity, white 0 and the boundary 1; above 1 lies outside the locus.
	Purity float64
}

// hit is one crossing of the white ray with a boundary segment.
type hit struct {
	t, nm  float64
	purple bool
}

// Dominant returns c’s dominant or complementary wavelength and excitation purity against the D65 white, false for
// colours at the white or black.
func Dominant(c color.Color) (Dominance, bool) {
	x, y, lum := c.XYY()
	w := color.SRGBSpace.White
	d := [2]float64{x - w[0], y - w[1]}
	if lum <= 0 || math.Hypot(d[0], d[1]) < 1e-9 {
		return Dominance{}, false
	}
	fwd, ok := crossing(w, d, true)
	if !ok {
		return Dominance{}, false
	}
	if !fwd.purple {
		return Dominance{NM: fwd.nm, Purity: 1 / fwd.t}, true
	}
	back, ok := crossing(w, [2]float64{-d[0], -d[1]}, false)
	if !ok {
		return Dominance{}, false
	}
	return Dominance{NM: back.nm, Complementary: true, Purity: 1 / fwd.t}, true
}

// crossing finds the nearest boundary crossing of the ray w + t·d, t > 0; the locus wins a tie with the purple line.
func crossing(w, d [2]float64, purple bool) (hit, bool) {
	best, found := hit{}, false
	consider := func(a, b [2]float64, nm0 float64, isPurple bool) {
		e := [2]float64{b[0] - a[0], b[1] - a[1]}
		den := d[0]*e[1] - d[1]*e[0]
		if den == 0 {
			return
		}
		aw := [2]float64{a[0] - w[0], a[1] - w[1]}
		t := (aw[0]*e[1] - aw[1]*e[0]) / den
		u := (aw[0]*d[1] - aw[1]*d[0]) / den
		const tol = 1e-12
		if t <= 0 || u < -tol || u > 1+tol {
			return
		}
		u = math.Min(math.Max(u, 0), 1)
		if !found || t < best.t*(1-1e-9) {
			best, found = hit{t: t, nm: nm0 + u, purple: isPurple}, true
		}
	}
	for i := 0; i+1 < len(locus); i++ {
		consider(locus[i], locus[i+1], float64(LocusMinNM+i), false)
	}
	if purple {
		consider(locus[len(locus)-1], locus[0], math.NaN(), true)
	}
	return best, found
}
