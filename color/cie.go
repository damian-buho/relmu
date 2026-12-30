// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// XYY returns CIE xyY of XYZ D65; black takes the white point’s chromaticity.
func (c Color) XYY() (x, y, lum float64) {
	bx, by, bz := c.XYZ()
	if s := bx + by + bz; s != 0 {
		return bx / s, by / s, by
	}
	return whiteD65xy[0], whiteD65xy[1], 0
}

// FromXYY builds an opaque colour from CIE xyY D65.
func FromXYY(x, y, lum float64) Color {
	if y == 0 {
		return FromXYZ(0, 0, 0)
	}
	return FromXYZ(x*lum/y, lum, (1-x-y)*lum/y)
}

func xyzToLab(x, y, z float64, w [3]float64) (l, a, b float64) {
	f := func(t float64) float64 {
		if t > labEpsilon {
			return math.Cbrt(t)
		}
		return (labKappa*t + 16) / 116
	}
	fx, fy, fz := f(x/w[0]), f(y/w[1]), f(z/w[2])
	return 116*fy - 16, 500 * (fx - fy), 200 * (fy - fz)
}

func labToXYZ(l, a, b float64, w [3]float64) (x, y, z float64) {
	fy := (l + 16) / 116
	fx, fz := fy+a/500, fy-b/200
	inv := func(f float64) float64 {
		if f3 := f * f * f; f3 > labEpsilon {
			return f3
		}
		return (116*f - 16) / labKappa
	}
	yr := (l + 16) / 116
	yr = yr * yr * yr
	if l <= labKappa*labEpsilon {
		yr = l / labKappa
	}
	return inv(fx) * w[0], yr * w[1], inv(fz) * w[2]
}

// FromLab builds an opaque colour from CIELAB D50 (CSS `lab()`).
func FromLab(l, a, b float64) Color { return FromXYZD50(labToXYZ(l, a, b, whiteD50)) }

// LabD65 returns CIELAB under D65: L 0…100.
func (c Color) LabD65() (l, a, b float64) {
	x, y, z := c.XYZ()
	return xyzToLab(x, y, z, whiteD65)
}

// FromLabD65 builds an opaque colour from CIELAB D65.
func FromLabD65(l, a, b float64) Color { return FromXYZ(labToXYZ(l, a, b, whiteD65)) }

// LChD65 returns CIE LCh(ab) under D65.
func (c Color) LChD65() (l, ch, h float64) { return lchFromLab(c.LabD65()) }

// LChUnder returns CIE LCh(ab) relative to the white of xy chromaticity w, Bradford-adapted from D65.
func (c Color) LChUnder(w [2]float64) (l, ch, h float64) {
	wx := xyToXYZ(w)
	x, y, z := adapt(whiteD65, wx).apply(c.XYZ())
	return lchFromLab(xyzToLab(x, y, z, wx))
}

// FromLChUnder inverts LChUnder.
func FromLChUnder(l, ch, h float64, w [2]float64) Color {
	wx := xyToXYZ(w)
	a, b := polar(ch, h)
	return FromXYZ(adapt(wx, whiteD65).apply(labToXYZ(l, a, b, wx)))
}

func polar(ch, h float64) (a, b float64) {
	s, co := math.Sincos(h * math.Pi / 180)
	return ch * co, ch * s
}

// uvPrime is the CIE 1976 u′v′ chromaticity of XYZ, the white’s for black.
func uvPrime(x, y, z float64) (u, v float64) {
	d := x + 15*y + 3*z
	if d == 0 {
		return uvPrime(whiteD65[0], whiteD65[1], whiteD65[2])
	}
	return 4 * x / d, 9 * y / d
}

// Luv returns CIELUV under D65: L 0…100, u and v unbounded.
func (c Color) Luv() (l, u, v float64) {
	x, y, z := c.XYZ()
	l = labKappa * y
	if y > labEpsilon {
		l = 116*math.Cbrt(y) - 16
	}
	up, vp := uvPrime(x, y, z)
	un, vn := uvPrime(whiteD65[0], whiteD65[1], whiteD65[2])
	return l, 13 * l * (up - un), 13 * l * (vp - vn)
}

// FromLuv builds an opaque colour from CIELUV D65.
func FromLuv(l, u, v float64) Color {
	if l <= 0 {
		return FromXYZ(0, 0, 0)
	}
	un, vn := uvPrime(whiteD65[0], whiteD65[1], whiteD65[2])
	up, vp := u/(13*l)+un, v/(13*l)+vn
	y := l / labKappa
	if l > labKappa*labEpsilon {
		y = cube((l + 16) / 116)
	}
	x := y * 9 * up / (4 * vp)
	return FromXYZ(x, y, y*(12-3*up-20*vp)/(4*vp))
}

// LChuv returns CIE LCh(uv) under D65.
func (c Color) LChuv() (l, ch, h float64) { return lchFromLab(c.Luv()) }

// hsluvLines are the six sRGB gamut edges in the uv plane at lightness l, as HSLuv defines them.
func hsluvLines(l float64) [6][2]float64 {
	sub1 := cube(l+16) / 1560896
	sub2 := sub1
	if sub1 <= labEpsilon {
		sub2 = l / labKappa
	}
	var out [6][2]float64
	for c := range 3 {
		m1, m2, m3 := xyzToSRGB[c][0], xyzToSRGB[c][1], xyzToSRGB[c][2]
		for t := range 2 {
			top1 := (284517*m1 - 94839*m3) * sub2
			top2 := (838422*m3+769860*m2+731718*m1)*l*sub2 - 769860*float64(t)*l
			bottom := (632260*m3-126452*m2)*sub2 + 126452*float64(t)
			out[c*2+t] = [2]float64{top1 / bottom, top2 / bottom}
		}
	}
	return out
}

// maxChroma is the largest LCh(uv) chroma inside sRGB at lightness l and hue h; safe ignores the hue.
func maxChroma(l, h float64, safe bool) float64 {
	best := math.Inf(1)
	s, co := math.Sincos(h * math.Pi / 180)
	for _, ln := range hsluvLines(l) {
		d := ln[1] / (s - ln[0]*co)
		if safe {
			d = math.Abs(ln[1]) / math.Hypot(ln[0], 1)
		}
		if d >= 0 && d < best {
			best = d
		}
	}
	return best
}

// hsluv returns HSLuv (safe false) or HPLuv (safe true): hue in degrees, saturation and lightness 0…100.
func (c Color) hsluv(safe bool) (h, s, l float64) {
	l, ch, h := c.LChuv()
	if l > 99.9999999 || l < 1e-8 {
		return h, 0, math.Min(math.Max(l, 0), 100)
	}
	return h, ch / maxChroma(l, h, safe) * 100, l
}

func fromHSLuv(h, s, l float64, safe bool) Color {
	if l > 99.9999999 || l < 1e-8 {
		return FromLuv(math.Min(math.Max(l, 0), 100), 0, 0)
	}
	u, v := polar(maxChroma(l, h, safe)*s/100, h)
	return FromLuv(l, u, v)
}

// HunterLab returns Hunter Lab under D65 with XYZ scaled to 100.
func (c Color) HunterLab() (l, a, b float64) {
	x, y, z := c.XYZ()
	ka, kb := hunterK()
	yr := y / whiteD65[1]
	if yr <= 0 {
		return 0, 0, 0
	}
	sq := math.Sqrt(yr)
	return 100 * sq, ka * (x/whiteD65[0] - yr) / sq, kb * (yr - z/whiteD65[2]) / sq
}

// FromHunterLab builds an opaque colour from Hunter Lab D65.
func FromHunterLab(l, a, b float64) Color {
	ka, kb := hunterK()
	sq := l / 100
	yr := sq * sq
	return FromXYZ((a/ka*sq+yr)*whiteD65[0], yr*whiteD65[1], (yr-b/kb*sq)*whiteD65[2])
}

// hunterK are Hunter’s Ka and Kb approximated from the white point (Hunter Associates Laboratory).
func hunterK() (ka, kb float64) {
	return 175.0 / 198.04 * (whiteD65[0] + whiteD65[1]) * 100, 70.0 / 218.11 * (whiteD65[1] + whiteD65[2]) * 100
}

const din99Theta = 26 * math.Pi / 180

var din99Factor = 100 / math.Log(139.0/100.0)

// Din99o returns DIN99o Lab D65: L 0…100, a and b unbounded.
func (c Color) Din99o() (l, a, b float64) {
	l, ch, h := c.Din99oLCh()
	if ch == 0 {
		return l, 0, 0
	}
	a, b = polar(ch, h)
	return l, a, b
}

// FromDin99o builds an opaque colour from DIN99o Lab D65.
func FromDin99o(l, a, b float64) Color {
	ch := math.Hypot(a, b)
	h := 0.0
	if ch != 0 {
		h = math.Mod(math.Atan2(b, a)*180/math.Pi+360, 360)
	}
	return fromDin99oLCh(l, ch, h)
}

// Din99oLCh returns DIN99o in polar form: L 0…100, chroma and hue in degrees.
func (c Color) Din99oLCh() (l, ch, h float64) {
	labL, a, b := c.LabD65()
	cosT, sinT := math.Cos(din99Theta), math.Sin(din99Theta)
	e := a*cosT + b*sinT
	f := 0.83 * (b*cosT - a*sinT)
	g := math.Hypot(e, f)
	l = din99Factor * math.Log(1+0.0039*labL)
	ch = math.Log(1+0.075*g) / 0.0435
	if ch <= 1e-7 {
		return l, 0, 0
	}
	h = math.Mod(math.Atan2(f, e)*180/math.Pi+26+360, 360)
	return l, ch, h
}

func fromDin99oLCh(l, ch, h float64) Color {
	labL := (math.Exp(l/din99Factor) - 1) / 0.0039
	g := (math.Exp(0.0435*ch) - 1) / 0.075
	hr := (h - 26) * math.Pi / 180
	e, f := g*math.Cos(hr), g*math.Sin(hr)
	cosT, sinT := math.Cos(din99Theta), math.Sin(din99Theta)
	a := e*cosT - (f/0.83)*sinT
	b := e*sinT + (f/0.83)*cosT
	return FromLabD65(labL, a, b)
}
