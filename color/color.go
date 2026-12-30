// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package color holds colours as OKLCH and converts them to OKLab, sRGB, HSL and CSS notations.
package color

import "math"

// Achromatic is the OKLCH chroma below which a colour has no hue.
const Achromatic = 1e-4

// Color is an OKLCH colour: L 0…1, C from 0, H in degrees; the zero value is opaque black.
type Color struct {
	L, C, H      float64
	transparency float64
}

// OKLCH builds an opaque colour from OKLCH lightness, chroma and hue.
func OKLCH(l, c, h float64) Color { return Color{L: l, C: c, H: h} }

// Alpha is the colour’s opacity, 0…1.
func (c Color) Alpha() float64 { return 1 - c.transparency }

// WithAlpha returns the colour with opacity a, clamped to 0…1.
func (c Color) WithAlpha(a float64) Color {
	c.transparency = 1 - clamp01(a)
	return c
}

// Over returns c drawn on top of back: sRGB channels alpha-blended, the result as opaque as the blend.
func (c Color) Over(back Color) Color {
	ca, ba := c.Alpha(), back.Alpha()
	switch {
	case ca == 1 || ba == 0:
		return c
	case ca == 0:
		return back
	}
	cr, cg, cb := c.SRGB()
	br, bg, bb := back.SRGB()
	a := ca + ba*(1-ca)
	blend := func(x, y float64) float64 { return (x*ca + y*ba*(1-ca)) / a }
	return FromSRGB(blend(cr, br), blend(cg, bg), blend(cb, bb)).WithAlpha(a)
}

// OKLab returns the colour’s OKLab coordinates.
func (c Color) OKLab() (l, a, b float64) {
	s, co := math.Sincos(c.H * math.Pi / 180)
	return c.L, c.C * co, c.C * s
}

// FromOKLab builds an opaque colour from OKLab; a hue under Achromatic chroma is 0.
func FromOKLab(l, a, b float64) Color {
	ch := math.Hypot(a, b)
	if ch <= Achromatic {
		return Color{L: l, C: ch}
	}
	return Color{L: l, C: ch, H: math.Mod(math.Atan2(b, a)*180/math.Pi+360, 360)}
}

type mat3 [3][3]float64

// labToLMS and lmsToLinear are Ottosson’s published OKLab → linear sRGB matrices, as palette-lab uses them.
var (
	labToLMS    = mat3{{1, 0.3963377774, 0.2158037573}, {1, -0.1055613458, -0.0638541728}, {1, -0.0894841775, -1.2914855480}}
	lmsToLinear = mat3{{4.0767416621, -3.3077115913, 0.2309699292}, {-1.2684380046, 2.6097574011, -0.3413193965}, {-0.0041960863, -0.7034186147, 1.7076147010}}
	lmsToLab    = labToLMS.inverse()
	linearToLMS = lmsToLinear.inverse()
)

// LinearSRGB returns linear-light sRGB channels, unclamped.
func (c Color) LinearSRGB() (r, g, b float64) {
	l, m, s := labToLMS.apply(c.OKLab())
	return lmsToLinear.apply(cube(l), cube(m), cube(s))
}

// FromLinearSRGB builds an opaque colour from linear-light sRGB channels, by the exact inverse of LinearSRGB.
func FromLinearSRGB(r, g, b float64) Color {
	l, m, s := linearToLMS.apply(r, g, b)
	return FromOKLab(lmsToLab.apply(math.Cbrt(l), math.Cbrt(m), math.Cbrt(s)))
}

func (m mat3) apply(x, y, z float64) (float64, float64, float64) {
	return m[0][0]*x + m[0][1]*y + m[0][2]*z, m[1][0]*x + m[1][1]*y + m[1][2]*z, m[2][0]*x + m[2][1]*y + m[2][2]*z
}

func (m mat3) inverse() mat3 {
	c := func(r0, c0, r1, c1 int) float64 { return m[r0][c0]*m[r1][c1] - m[r0][c1]*m[r1][c0] }
	det := m[0][0]*c(1, 1, 2, 2) - m[0][1]*c(1, 0, 2, 2) + m[0][2]*c(1, 0, 2, 1)
	return mat3{
		{c(1, 1, 2, 2) / det, -c(0, 1, 2, 2) / det, c(0, 1, 1, 2) / det},
		{-c(1, 0, 2, 2) / det, c(0, 0, 2, 2) / det, -c(0, 0, 1, 2) / det},
		{c(1, 0, 2, 1) / det, -c(0, 0, 2, 1) / det, c(0, 0, 1, 1) / det},
	}
}

// SRGB returns gamma-encoded sRGB channels 0…1, unclamped, so out-of-gamut colours show.
func (c Color) SRGB() (r, g, b float64) {
	lr, lg, lb := c.LinearSRGB()
	return Encode(lr), Encode(lg), Encode(lb)
}

// FromSRGB builds an opaque colour from gamma-encoded sRGB channels 0…1.
func FromSRGB(r, g, b float64) Color {
	return FromLinearSRGB(Decode(r), Decode(g), Decode(b))
}

// RGB255 returns the sRGB channels clamped and rounded to 0…255.
func (c Color) RGB255() (r, g, b uint8) {
	cr, cg, cb := c.SRGB()
	return byte255(cr), byte255(cg), byte255(cb)
}

// Encode applies the sRGB transfer function, odd-extended below zero.
func Encode(x float64) float64 {
	if math.Abs(x) <= 0.0031308 {
		return 12.92 * x
	}
	return math.Copysign(1.055*math.Pow(math.Abs(x), 1/2.4)-0.055, x)
}

// Decode inverts Encode.
func Decode(x float64) float64 {
	if math.Abs(x) <= 0.04045 {
		return x / 12.92
	}
	return math.Copysign(math.Pow((math.Abs(x)+0.055)/1.055, 2.4), x)
}

func cube(x float64) float64 { return x * x * x }

func clamp01(x float64) float64 { return math.Min(math.Max(x, 0), 1) }

// byte255 rounds halves up, as CSS does, even when float error leaves them a hair under.
func byte255(x float64) uint8 { return uint8(math.Floor(clamp01(x)*255 + 0.5 + 1e-9)) }

const xybBias = 0.00379307325527544933

var (
	xybLMS      = mat3{{0.3, 0.622, 0.078}, {0.23, 0.692, 0.078}, {0.24342268924547819, 0.20476744424496821, 0.5518098665095536}}
	xybLMSInv   = xybLMS.inverse()
	xybBiasCbrt = math.Cbrt(xybBias)
)

func xybForward(v float64) float64 { return math.Cbrt(v+xybBias) - xybBiasCbrt }

func xybInverse(v float64) float64 { return cube(v+xybBiasCbrt) - xybBias }

// XYB returns JPEG XL’s X, Y and B coordinates from unclamped linear sRGB.
func (c Color) XYB() (x, y, b float64) {
	r, g, bl := c.LinearSRGB()
	l, m, s := xybLMS.apply(r, g, bl)
	l, m, s = xybForward(l), xybForward(m), xybForward(s)
	return (l - m) / 2, (l + m) / 2, s - (l+m)/2
}

// FromXYB builds an opaque colour from JPEG XL’s X, Y and B coordinates.
func FromXYB(x, y, b float64) Color {
	l, m, s := xybInverse(x+y), xybInverse(y-x), xybInverse(b+y)
	r, g, bl := xybLMSInv.apply(l, m, s)
	return FromLinearSRGB(r, g, bl)
}
