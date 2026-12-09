// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"

	"kiota.ch/damian-buho/relmu/color"
)

// DeltaE00 is the CIEDE2000 difference of two colours in CIELAB D50; about 1 is a just-noticeable difference.
func DeltaE00(a, b color.Color) float64 {
	l1, a1, b1 := a.Lab()
	l2, a2, b2 := b.Lab()
	return deltaE00([3]float64{l1, a1, b1}, [3]float64{l2, a2, b2})
}

// deltaE00 follows Sharma, Wu and Dalal (2005), equations 1–19, with kL = kC = kH = 1.
func deltaE00(p, q [3]float64) float64 {
	const pow25to7 = 6103515625.0
	rad := math.Pi / 180
	cBar := (math.Hypot(p[1], p[2]) + math.Hypot(q[1], q[2])) / 2
	g := 0.5 * (1 - math.Sqrt(math.Pow(cBar, 7)/(math.Pow(cBar, 7)+pow25to7)))
	prime := func(v [3]float64) (c, h float64) {
		ap := (1 + g) * v[1]
		c = math.Hypot(ap, v[2])
		if c == 0 {
			return 0, 0
		}
		return c, math.Mod(math.Atan2(v[2], ap)/rad+360, 360)
	}
	c1, h1 := prime(p)
	c2, h2 := prime(q)
	dL, dC := q[0]-p[0], c2-c1
	dh, hBar := 0.0, h1+h2
	if c1*c2 != 0 {
		dh = h2 - h1
		switch {
		case dh > 180:
			dh -= 360
		case dh < -180:
			dh += 360
		}
		switch {
		case math.Abs(h1-h2) <= 180:
			hBar = (h1 + h2) / 2
		case h1+h2 < 360:
			hBar = (h1 + h2 + 360) / 2
		default:
			hBar = (h1 + h2 - 360) / 2
		}
	}
	dH := 2 * math.Sqrt(c1*c2) * math.Sin(dh/2*rad)
	lBar, cpBar := (p[0]+q[0])/2, (c1+c2)/2
	t := 1 - 0.17*math.Cos((hBar-30)*rad) + 0.24*math.Cos(2*hBar*rad) + 0.32*math.Cos((3*hBar+6)*rad) - 0.20*math.Cos((4*hBar-63)*rad)
	hz := (hBar - 275) / 25
	dTheta := 30 * math.Exp(-hz*hz)
	rc := 2 * math.Sqrt(math.Pow(cpBar, 7)/(math.Pow(cpBar, 7)+pow25to7))
	dl2 := (lBar - 50) * (lBar - 50)
	sl := 1 + 0.015*dl2/math.Sqrt(20+dl2)
	sc := 1 + 0.045*cpBar
	sh := 1 + 0.015*cpBar*t
	rt := -math.Sin(2*dTheta*rad) * rc
	x, y, z := dL/sl, dC/sc, dH/sh
	return math.Sqrt(x*x + y*y + z*z + rt*y*z)
}
