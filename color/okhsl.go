// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// Okhsl and Okhsv follow Björn Ottosson’s “Okhsv and Okhsl” (2021), on relmu’s own OKLab matrices.

const (
	toeK1 = 0.206
	toeK2 = 0.03
	toeK3 = (1 + toeK1) / (1 + toeK2)
)

func toe(x float64) float64 {
	return 0.5 * (toeK3*x - toeK1 + math.Sqrt((toeK3*x-toeK1)*(toeK3*x-toeK1)+4*toeK2*toeK3*x))
}

func toeInv(x float64) float64 { return (x*x + toeK1*x) / (toeK3 * (x + toeK2)) }

// okLinear is linear sRGB of an OKLab triple.
func okLinear(l, a, b float64) [3]float64 {
	r, g, bl := FromOKLab(l, a, b).LinearSRGB()
	return [3]float64{r, g, bl}
}

// okEdges are the lms-to-linear sRGB rows paired with the first test that picks each channel as the one clipping first.
var okEdges = [3]struct {
	test   [2]float64
	k      [5]float64
	weight [3]float64
}{
	{[2]float64{-1.88170328, -0.80936493}, [5]float64{1.19086277, 1.76576728, 0.59662641, 0.75515197, 0.56771245}, lmsToLinear[0]},
	{[2]float64{1.81444104, -1.19445276}, [5]float64{0.73956515, -0.45954404, 0.08285427, 0.12541070, 0.14503204}, lmsToLinear[1]},
	{[2]float64{}, [5]float64{1.35733652, -0.00915799, -1.15130210, -0.50559606, 0.00692167}, lmsToLinear[2]},
}

// lmsDir is the lms′ derivative of OKLab’s (a, b) direction.
func lmsDir(a, b float64) [3]float64 {
	return [3]float64{labToLMS[0][1]*a + labToLMS[0][2]*b, labToLMS[1][1]*a + labToLMS[1][2]*b, labToLMS[2][1]*a + labToLMS[2][2]*b}
}

// maxSaturation is the largest S = C/L inside sRGB for the unit hue (a, b), three Halley steps past the fit, as blue hues need.
func maxSaturation(a, b float64) float64 {
	e := okEdges[2]
	for _, cand := range okEdges[:2] {
		if cand.test[0]*a+cand.test[1]*b > 1 {
			e = cand
			break
		}
	}
	s := e.k[0] + e.k[1]*a + e.k[2]*b + e.k[3]*a*a + e.k[4]*a*b
	k := lmsDir(a, b)
	for range 3 {
		var f, f1, f2 float64
		for i := range 3 {
			x := 1 + s*k[i]
			f += e.weight[i] * x * x * x
			f1 += e.weight[i] * 3 * k[i] * x * x
			f2 += e.weight[i] * 6 * k[i] * k[i] * x
		}
		s -= f * f1 / (f1*f1 - 0.5*f*f2)
	}
	return s
}

// cusp is the lightness and chroma of the most chromatic sRGB colour of the unit hue (a, b).
func cusp(a, b float64) (l, c float64) {
	s := maxSaturation(a, b)
	rgb := okLinear(1, s*a, s*b)
	l = math.Cbrt(1 / math.Max(rgb[0], math.Max(rgb[1], rgb[2])))
	return l, l * s
}

// gamutIntersection is where the line from (l0, 0) to (l1, c1) leaves sRGB, as a fraction t of that line.
func gamutIntersection(a, b, l1, c1, l0, cl, cc float64) float64 {
	if (l1-l0)*cc-(cl-l0)*c1 <= 0 {
		return cc * l0 / (c1*cl + cc*(l0-l1))
	}
	t := cc * (l0 - 1) / (c1*(cl-1) + cc*(l0-l1))
	k := lmsDir(a, b)
	dl, dc := l1-l0, c1
	l, c := l0*(1-t)+t*l1, t*c1
	var x, dt [3]float64
	for i := range 3 {
		x[i] = l + c*k[i]
		dt[i] = dl + dc*k[i]
	}
	best := math.MaxFloat64
	for ch := range 3 {
		w := lmsToLinear[ch]
		var f, f1, f2 float64
		for i := range 3 {
			f += w[i] * x[i] * x[i] * x[i]
			f1 += w[i] * 3 * dt[i] * x[i] * x[i]
			f2 += w[i] * 6 * dt[i] * dt[i] * x[i]
		}
		f--
		if u := f1 / (f1*f1 - 0.5*f*f2); u >= 0 {
			best = math.Min(best, -f*u)
		}
	}
	return t + best
}

// stMid is Ottosson’s polynomial fit of the S and T a smooth mid-chroma follows.
func stMid(a, b float64) (s, t float64) {
	s = 0.11516993 + 1/(7.44778970+4.15901240*b+a*(-2.19557347+1.75198401*b+a*(-2.13704948-10.02301043*b+a*(-4.24894561+5.38770819*b+4.69891013*a))))
	t = 0.11239642 + 1/(1.61320320-0.68124379*b+a*(0.40370612+0.90148123*b+a*(-0.27087943+0.61223990*b+a*(0.00299215-0.45399568*b-0.14661872*a))))
	return s, t
}

// chromas are Okhsl’s C0, Cmid and Cmax at lightness l of the unit hue (a, b).
func chromas(l, a, b float64) (c0, cMid, cMax float64) {
	cl, cc := cusp(a, b)
	cMax = gamutIntersection(a, b, l, 1, l, cl, cc)
	k := cMax / math.Min(l*cc/cl, (1-l)*cc/(1-cl))
	sm, tm := stMid(a, b)
	ca, cb := l*sm, (1-l)*tm
	cMid = 0.9 * k * math.Sqrt(math.Sqrt(1/(1/(ca*ca*ca*ca)+1/(cb*cb*cb*cb))))
	ca, cb = l*0.4, (1-l)*0.8
	c0 = math.Sqrt(1 / (1/(ca*ca) + 1/(cb*cb)))
	return c0, cMid, cMax
}

const okMid = 0.8

// unitHue is the OKLab direction of hue h in degrees.
func unitHue(h float64) (a, b float64) {
	s, c := math.Sincos(h * math.Pi / 180)
	return c, s
}

// Okhsl returns hue in degrees and saturation and lightness 0…1, from the clamped sRGB colour.
func (c Color) Okhsl() (h, s, l float64) {
	ok := c.clampSRGB()
	l = toe(ok.L)
	if ok.C <= Achromatic || ok.L <= 1e-9 || ok.L >= 1-1e-9 {
		return ok.H, 0, l
	}
	a, b := unitHue(ok.H)
	c0, cMid, cMax := chromas(ok.L, a, b)
	if ok.C < cMid {
		k1 := okMid * c0
		k2 := 1 - k1/cMid
		return ok.H, ok.C / (k1 + k2*ok.C) * okMid, l
	}
	k1 := (1 - okMid) * cMid * cMid / (okMid * okMid) / c0
	k2 := 1 - k1/(cMax-cMid)
	t := (ok.C - cMid) / (k1 + k2*(ok.C-cMid))
	return ok.H, okMid + (1-okMid)*t, l
}

// FromOkhsl builds an opaque colour from Okhsl: hue in degrees, saturation and lightness 0…1.
func FromOkhsl(h, s, l float64) Color {
	L := toeInv(l)
	if l <= 0 || l >= 1 || s <= 0 {
		return OKLCH(L, 0, 0)
	}
	a, b := unitHue(h)
	c0, cMid, cMax := chromas(L, a, b)
	var ch float64
	if s < okMid {
		t := s / okMid
		k1 := okMid * c0
		ch = t * k1 / (1 - (1-k1/cMid)*t)
	} else {
		t := (s - okMid) / (1 - okMid)
		k1 := (1 - okMid) * cMid * cMid / (okMid * okMid) / c0
		ch = cMid + t*k1/(1-(1-k1/(cMax-cMid))*t)
	}
	return OKLCH(L, ch, math.Mod(math.Mod(h, 360)+360, 360))
}

// Okhsv returns hue in degrees and saturation and value 0…1, from the clamped sRGB colour.
func (c Color) Okhsv() (h, s, v float64) {
	ok := c.clampSRGB()
	if ok.L <= 1e-9 {
		return ok.H, 0, 0
	}
	a, b := unitHue(ok.H)
	cl, cc := cusp(a, b)
	sMax, tMax := cc/cl, cc/(1-cl)
	const s0 = 0.5
	k := 1 - s0/sMax
	t := tMax / (ok.C + ok.L*tMax)
	lv, cv := t*ok.L, t*ok.C
	lvt := toeInv(lv)
	cvt := cv * lvt / lv
	rgb := okLinear(lvt, a*cvt, b*cvt)
	scale := math.Cbrt(1 / math.Max(math.Max(rgb[0], rgb[1]), math.Max(rgb[2], 0)))
	return ok.H, (s0 + tMax) * cv / (tMax*s0 + tMax*k*cv), toe(ok.L/scale) / lv
}

// FromOkhsv builds an opaque colour from Okhsv: hue in degrees, saturation and value 0…1.
func FromOkhsv(h, s, v float64) Color {
	if v <= 0 {
		return Color{}
	}
	a, b := unitHue(h)
	cl, cc := cusp(a, b)
	sMax, tMax := cc/cl, cc/(1-cl)
	const s0 = 0.5
	k := 1 - s0/sMax
	lv := 1 - s*s0/(s0+tMax-tMax*k*s)
	cv := s * tMax * s0 / (s0 + tMax - tMax*k*s)
	l, ch := v*lv, v*cv
	lvt := toeInv(lv)
	cvt := cv * lvt / lv
	ln := toeInv(l)
	ch = ch * ln / l
	rgb := okLinear(lvt, a*cvt, b*cvt)
	scale := math.Cbrt(1 / math.Max(math.Max(rgb[0], rgb[1]), math.Max(rgb[2], 0)))
	hue := 0.0
	if s > 0 {
		hue = math.Mod(math.Mod(h, 360)+360, 360)
	}
	return OKLCH(ln*scale, ch*scale, hue)
}

// Okhwb returns hue in degrees and whiteness and blackness 0…1, from the clamped sRGB colour.
func (c Color) Okhwb() (h, w, bl float64) {
	h, s, v := c.Okhsv()
	return h, (1 - s) * v, 1 - v
}

// FromOkhwb builds an opaque colour from Okhwb: hue in degrees, whiteness and blackness 0…1.
func FromOkhwb(h, w, bl float64) Color {
	v := 1 - bl
	s := 0.0
	if v != 0 {
		s = 1 - w/v
	}
	return FromOkhsv(h, s, v)
}

// clampSRGB is c clamped into the sRGB cube, as models defined on sRGB read it.
func (c Color) clampSRGB() Color {
	r, g, b := c.SRGB()
	return FromSRGB(clamp01(r), clamp01(g), clamp01(b))
}
