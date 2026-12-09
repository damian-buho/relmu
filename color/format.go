// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"fmt"
	"math"
	"strconv"
)

// String is the canonical CSS form, `oklch(L% C H)` with fixed precision and `/ alpha` when translucent.
func (c Color) String() string {
	return fmt.Sprintf("oklch(%s%% %s %s%s)", fixed(c.L*100, 2), fixed(c.C, 4), fixed(c.H, 2), c.alphaSuffix())
}

// Hex is `#rrggbb`, or `#rrggbbaa` when translucent, after clamping to sRGB.
func (c Color) Hex() string {
	r, g, b := c.RGB255()
	if c.transparency == 0 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, byte255(c.Alpha()))
}

// RGBString is the CSS `rgb(r g b)` form with 0…255 integers, after clamping to sRGB.
func (c Color) RGBString() string {
	r, g, b := c.RGB255()
	return fmt.Sprintf("rgb(%d %d %d%s)", r, g, b, c.alphaSuffix())
}

// HSLString is the CSS `hsl(h s% l%)` form of the clamped sRGB colour.
func (c Color) HSLString() string {
	h, s, l := c.HSL()
	return fmt.Sprintf("hsl(%s %s%% %s%%%s)", fixed(h, 2), fixed(s*100, 2), fixed(l*100, 2), c.alphaSuffix())
}

// OKLabString is the CSS `oklab(L% a b)` form.
func (c Color) OKLabString() string {
	l, a, b := c.OKLab()
	return fmt.Sprintf("oklab(%s%% %s %s%s)", fixed(l*100, 2), fixed(a, 4), fixed(b, 4), c.alphaSuffix())
}

func (c Color) alphaSuffix() string {
	if c.transparency == 0 {
		return ""
	}
	return " / " + fixed(c.Alpha(), 3)
}

// fixed prints x with prec decimals, `.` separator, trailing zeros and a negative zero dropped.
func fixed(x float64, prec int) string {
	p := math.Pow(10, float64(prec))
	x = math.Round(x*p) / p
	if x == 0 {
		x = 0
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
}
