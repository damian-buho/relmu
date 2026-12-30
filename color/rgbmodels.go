// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// clamped returns c’s sRGB channels clamped to 0…1.
func (c Color) clamped() (r, g, b float64) {
	r, g, b = c.SRGB()
	return clamp01(r), clamp01(g), clamp01(b)
}

// hueOf is the hexcone hue in degrees of sRGB channels, 0 for greys.
func hueOf(r, g, b float64) float64 {
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	if hi == lo {
		return 0
	}
	return rgbHue(r, g, b, hi, hi-lo)
}

// HSI returns hue in degrees, saturation and intensity 0…1 of the clamped sRGB colour, as culori defines HSI.
func (c Color) HSI() (h, s, i float64) {
	r, g, b := c.clamped()
	i = (r + g + b) / 3
	if i > 0 {
		s = 1 - math.Min(r, math.Min(g, b))/i
	}
	return hueOf(r, g, b), s, i
}

// FromHSI builds an opaque colour from HSI.
func FromHSI(h, s, i float64) Color {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	f := math.Abs(math.Mod(h/60, 2) - 1)
	hi := i * (1 + s*(3/(2-f)-1))
	mid := i * (1 + s*(3*(1-f)/(2-f)-1))
	lo := i * (1 - s)
	switch int(h / 60) {
	case 0:
		return FromSRGB(hi, mid, lo)
	case 1:
		return FromSRGB(mid, hi, lo)
	case 2:
		return FromSRGB(lo, hi, mid)
	case 3:
		return FromSRGB(lo, mid, hi)
	case 4:
		return FromSRGB(mid, lo, hi)
	}
	return FromSRGB(hi, lo, mid)
}

// HWB returns hue in degrees, whiteness and blackness 0…1 of the clamped sRGB colour (CSS `hwb()`).
func (c Color) HWB() (h, w, bl float64) {
	r, g, b := c.clamped()
	return hueOf(r, g, b), math.Min(r, math.Min(g, b)), 1 - math.Max(r, math.Max(g, b))
}

// FromHWB builds an opaque colour from CSS HWB; whiteness and blackness summing past 1 give their grey.
func FromHWB(h, w, bl float64) Color {
	if w+bl >= 1 {
		g := w / (w + bl)
		return FromSRGB(g, g, g)
	}
	return FromHSV(h, 1-w/(1-bl), 1-bl)
}

// HCG returns hue in degrees, chroma and greyness 0…1 of the clamped sRGB colour, as color-convert defines HCG.
func (c Color) HCG() (h, ch, gr float64) {
	r, g, b := c.clamped()
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	ch = hi - lo
	if ch < 1 {
		gr = lo / (1 - ch)
	}
	return hueOf(r, g, b), ch, gr
}

// FromHCG builds an opaque colour from HCG.
func FromHCG(h, ch, gr float64) Color {
	if ch <= 0 {
		return FromSRGB(gr, gr, gr)
	}
	hi := math.Mod(math.Mod(h, 360)+360, 360) / 60
	v := math.Mod(hi, 1)
	w := 1 - v
	pure := [6][3]float64{{1, v, 0}, {w, 1, 0}, {0, 1, v}, {0, w, 1}, {v, 0, 1}, {1, 0, w}}[int(hi)%6]
	mg := (1 - ch) * gr
	return FromSRGB(ch*pure[0]+mg, ch*pure[1]+mg, ch*pure[2]+mg)
}

// CMY returns cyan, magenta and yellow 0…1 of the clamped sRGB colour.
func (c Color) CMY() (cy, m, y float64) {
	r, g, b := c.clamped()
	return 1 - r, 1 - g, 1 - b
}

// CMYK returns the naive CMYK of the clamped sRGB colour, as CSS Color 5 `device-cmyk()` converts it.
func (c Color) CMYK() (cy, m, y, k float64) {
	r, g, b := c.clamped()
	k = 1 - math.Max(r, math.Max(g, b))
	if k >= 1 {
		return 0, 0, 0, 1
	}
	return (1 - r - k) / (1 - k), (1 - g - k) / (1 - k), (1 - b - k) / (1 - k), k
}

// FromCMYK builds an opaque colour from naive CMYK.
func FromCMYK(cy, m, y, k float64) Color {
	return FromSRGB((1-cy)*(1-k), (1-m)*(1-k), (1-y)*(1-k))
}

// RYB returns red, yellow and blue 0…1 of the clamped sRGB colour (Sugita and Takahashi 2017, doi:10.11371/tievciieej.5.2_110).
func (c Color) RYB() (r, y, b float64) {
	R, G, B := c.clamped()
	iw := math.Min(R, math.Min(G, B))
	rr, gg, bb := R-iw, G-iw, B-iw
	mg := math.Min(rr, gg)
	r, y, b = rr-mg, (gg+mg)/2, (bb+gg-mg)/2
	if hi := math.Max(r, math.Max(y, b)); hi > 0 {
		n := math.Max(rr, math.Max(gg, bb)) / hi
		r, y, b = r*n, y*n, b*n
	}
	ib := math.Min(1-R, math.Min(1-G, 1-B))
	return r + ib, y + ib, b + ib
}

// FromRYB builds an opaque colour from Sugita–Takahashi RYB.
func FromRYB(r, y, b float64) Color {
	ib := math.Min(r, math.Min(y, b))
	rr, yy, bb := r-ib, y-ib, b-ib
	my := math.Min(yy, bb)
	R, G, B := rr+yy-my, yy+2*my, 2*(bb-my)
	if hi := math.Max(R, math.Max(G, B)); hi > 0 {
		n := math.Max(rr, math.Max(yy, bb)) / hi
		R, G, B = R*n, G*n, B*n
	}
	iw := math.Min(1-r, math.Min(1-y, 1-b))
	return FromSRGB(R+iw, G+iw, B+iw)
}

// yiqMatrix is NTSC YIQ from gamma-encoded sRGB, as culori 4 publishes it.
var (
	yiqMatrix = mat3{{0.29889531, 0.58662247, 0.11448223}, {0.59597799, -0.2741761, -0.32180189}, {0.21147017, -0.52261711, 0.31114694}}
	yiqInv    = yiqMatrix.inverse()
)

// YIQ returns NTSC Y, I and Q of the clamped, gamma-encoded sRGB colour.
func (c Color) YIQ() (y, i, q float64) { return yiqMatrix.apply(c.clamped()) }

// FromYIQ builds an opaque colour from YIQ.
func FromYIQ(y, i, q float64) Color { return FromSRGB(yiqInv.apply(y, i, q)) }

// YUV returns analogue PAL Y, U and V (BT.470: Umax 0.436, Vmax 0.615) of the clamped, gamma-encoded sRGB colour.
func (c Color) YUV() (y, u, v float64) {
	r, g, b := c.clamped()
	y = 0.299*r + 0.587*g + 0.114*b
	return y, 0.436 * (b - y) / (1 - 0.114), 0.615 * (r - y) / (1 - 0.299)
}

// FromYUV builds an opaque colour from YUV.
func FromYUV(y, u, v float64) Color {
	b := u*(1-0.114)/0.436 + y
	r := v*(1-0.299)/0.615 + y
	return FromSRGB(r, (y-0.299*r-0.114*b)/0.587, b)
}

// Luma weights (Kr, Kb) of the YCbCr standards.
var (
	BT601  = [2]float64{0.299, 0.114}
	BT709  = [2]float64{0.2126, 0.0722}
	BT2020 = [2]float64{0.2627, 0.0593}
)

// ycbcrSource is the RGB space whose clamped, encoded channels a YCbCr standard reads.
func ycbcrSource(k [2]float64) *RGBSpace {
	if k == BT2020 {
		return Rec2020
	}
	return SRGBSpace
}

// YCbCr returns 8-bit studio-range Y (16…235), Cb and Cr (16…240), unrounded, for luma weights k.
func (c Color) YCbCr(k [2]float64) (y, cb, cr float64) {
	r, g, b := c.In(ycbcrSource(k))
	r, g, b = clamp01(r), clamp01(g), clamp01(b)
	yp := k[0]*r + (1-k[0]-k[1])*g + k[1]*b
	return 16 + 219*yp, 128 + 224*(b-yp)/(2*(1-k[1])), 128 + 224*(r-yp)/(2*(1-k[0]))
}

// FromYCbCr builds an opaque colour from studio-range YCbCr for luma weights k.
func FromYCbCr(k [2]float64, y, cb, cr float64) Color {
	yp := (y - 16) / 219
	b := (cb-128)/224*2*(1-k[1]) + yp
	r := (cr-128)/224*2*(1-k[0]) + yp
	return FromRGB(ycbcrSource(k), r, (yp-k[0]*r-k[1]*b)/(1-k[0]-k[1]), b)
}

// YCoCg returns Y, Co and Cg of the clamped, gamma-encoded sRGB colour.
func (c Color) YCoCg() (y, co, cg float64) {
	r, g, b := c.clamped()
	return r/4 + g/2 + b/4, r/2 - b/2, -r/4 + g/2 - b/4
}

// FromYCoCg builds an opaque colour from YCoCg.
func FromYCoCg(y, co, cg float64) Color { return FromSRGB(y+co-cg, y+cg, y-co-cg) }

// xtermLevels are the xterm 6×6×6 cube channel levels.
var xtermLevels = [6]int{0, 95, 135, 175, 215, 255}

// xterm16 is xterm’s default first 16 colours.
var xterm16 = [16][3]int{
	{0, 0, 0},
	{205, 0, 0},
	{0, 205, 0},
	{205, 205, 0},
	{0, 0, 238},
	{205, 0, 205},
	{0, 205, 205},
	{229, 229, 229},
	{127, 127, 127},
	{255, 0, 0},
	{0, 255, 0},
	{255, 255, 0},
	{92, 92, 255},
	{255, 0, 255},
	{0, 255, 255},
	{255, 255, 255},
}

// XTerm is the sRGB value of xterm colour i, 0…255, with xterm’s default first 16.
func XTerm(i int) Color {
	var r, g, b int
	switch {
	case i < 16:
		r, g, b = xterm16[i][0], xterm16[i][1], xterm16[i][2]
	case i < 232:
		r, g, b = xtermLevels[(i-16)/36], xtermLevels[(i-16)/6%6], xtermLevels[(i-16)%6]
	default:
		r = 8 + 10*(i-232)
		g, b = r, r
	}
	return FromSRGB(float64(r)/255, float64(g)/255, float64(b)/255)
}

// nearestXTerm is the xterm colour from lo to hi−1 nearest to c in OKLab.
func nearestXTerm(c Color, lo, hi int) int {
	l, a, b := c.OKLab()
	best, bestD := lo, math.Inf(1)
	for i := lo; i < hi; i++ {
		l2, a2, b2 := XTerm(i).OKLab()
		if d := (l-l2)*(l-l2) + (a-a2)*(a-a2) + (b-b2)*(b-b2); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// ANSI256 is the xterm colour 16…255 nearest to c in OKLab; 0…15 are left out, terminals theme them.
func ANSI256(c Color) int { return nearestXTerm(c, 16, 256) }

// ANSI16 is the colour 0…15 nearest to c in OKLab, against xterm’s defaults.
func ANSI16(c Color) int { return nearestXTerm(c, 0, 16) }
