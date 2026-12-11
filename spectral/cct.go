// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

import (
	"math"

	"kiota.ch/damian-buho/relmu/color"
)

// CCT bounds and the Duv beyond which a colour has no meaningful correlated colour temperature (Ohno 2013).
const (
	MinCCT = 1000.0
	MaxCCT = 20000.0
	MaxDuv = 0.05
)

// WhiteDuv is the Duv within which a colour reads as white light (ANSI C78.377), so its temperature means something.
const WhiteDuv = 0.006

// secondRadiation is Planck’s second radiation constant c2 = hc/k in m·K (ITS-90 value CIE 015 uses).
const secondRadiation = 1.4388e-2

// cascadeRounds refines the 1 % temperature grid tenfold this often around the nearest point.
const cascadeRounds = 2

// planckUV is the CIE 1960 uv of a blackbody at kelvin, integrated over the CMFs every nanometre.
func planckUV(kelvin float64) (u, v float64) {
	var X, Y, Z float64
	for i, row := range cmf {
		l := float64(MinNM+i) * 1e-9
		m := 1 / (l * l * l * l * l * math.Expm1(secondRadiation/(l*kelvin)))
		X, Y, Z = X+m*row[0], Y+m*row[1], Z+m*row[2]
	}
	return uv(X, Y, Z)
}

func uv(x, y, z float64) (u, v float64) {
	d := x + 15*y + 3*z
	return 4 * x / d, 6 * y / d
}

// CCT returns the correlated colour temperature in K and the signed distance Duv from the Planckian locus in CIE 1960
// uv (Ohno 2013, cascade then triangular or parabolic solution); false outside MinCCT…MaxCCT or beyond MaxDuv.
func CCT(c color.Color) (kelvin, duv float64, ok bool) {
	x, y, z := c.XYZ()
	if y <= 0 {
		return 0, 0, false
	}
	u, v := uv(x, y, z)
	dist := func(t float64) float64 {
		pu, pv := planckUV(t)
		return math.Hypot(u-pu, v-pv)
	}
	ts := make([]float64, 0, 310)
	for t := MinCCT * 0.99; t <= MaxCCT*1.01; t *= 1.01 {
		ts = append(ts, t)
	}
	var i int
	for round := 0; ; round++ {
		ds := make([]float64, len(ts))
		i = 0
		for k, t := range ts {
			if ds[k] = dist(t); ds[k] < ds[i] {
				i = k
			}
		}
		if i == 0 || i == len(ts)-1 {
			return 0, 0, false
		}
		if round == cascadeRounds {
			break
		}
		lo, hi := ts[i-1], ts[i+1]
		ts = ts[:0]
		for k := range 11 {
			ts = append(ts, lo+(hi-lo)*float64(k)/10)
		}
	}
	t0, t1, t2 := ts[i-1], ts[i], ts[i+1]
	d0, d1, d2 := dist(t0), dist(t1), dist(t2)
	u0, v0 := planckUV(t0)
	u2, v2 := planckUV(t2)
	l := math.Hypot(u2-u0, v2-v0)
	xl := (d0*d0 - d2*d2 + l*l) / (2 * l)
	kelvin = t0 + (t2-t0)*xl/l
	sign := 1.0
	if v-(v0+(v2-v0)*xl/l) < 0 {
		sign = -1
	}
	duv = sign * math.Sqrt(math.Max(d0*d0-xl*xl, 0))
	if math.Abs(duv) >= 0.002 {
		den := (t2 - t1) * (t0 - t2) * (t1 - t0)
		a := (t0*(d2-d1) + t1*(d0-d2) + t2*(d1-d0)) / den
		b := -(t0*t0*(d2-d1) + t1*t1*(d0-d2) + t2*t2*(d1-d0)) / den
		cc := -(d0*(t2-t1)*t1*t2 + d1*(t0-t2)*t0*t2 + d2*(t1-t0)*t0*t1) / den
		kelvin = -b / (2 * a)
		duv = sign * (a*kelvin*kelvin + b*kelvin + cc)
	}
	if kelvin < MinCCT || kelvin > MaxCCT || math.Abs(duv) > MaxDuv {
		return kelvin, duv, false
	}
	return kelvin, duv, true
}

// WhiteCCT is CCT for a colour that reads as white light: false beyond WhiteDuv, however near the locus CCT allows.
func WhiteCCT(c color.Color) (kelvin, duv float64, ok bool) {
	kelvin, duv, ok = CCT(c)
	return kelvin, duv, ok && math.Abs(duv) <= WhiteDuv
}
