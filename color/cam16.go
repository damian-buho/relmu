// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// CAM16 follows Li et al. 2017, “Comprehensive color solutions: CAM16, CAT16, and CAM16-UCS”.

var (
	m16    = mat3{{0.401288, 0.650173, -0.051461}, {-0.250268, 1.204414, 0.045854}, {-0.002079, 0.048952, 0.953127}}
	m16Inv = m16.inverse()
)

// viewing holds the CAM16 values derived from a viewing condition.
type viewing struct {
	n, aw, nbb, ncb, c, nc, fl, z float64
	d                             [3]float64
}

// newViewing derives CAM16 viewing values: white XYZ (Y 100), adapting luminance la, background Y yb, surround F, c, Nc.
func newViewing(white [3]float64, la, yb, f, c, nc float64) viewing {
	r, g, b := m16.apply(white[0], white[1], white[2])
	d := math.Min(math.Max(f*(1-1/3.6*math.Exp((-la-42)/92)), 0), 1)
	k := 1 / (5*la + 1)
	k4 := k * k * k * k
	v := viewing{c: c, nc: nc, n: yb / white[1]}
	v.fl = k4*la + 0.1*(1-k4)*(1-k4)*math.Cbrt(5*la)
	v.z = 1.48 + math.Sqrt(v.n)
	v.nbb = 0.725 / math.Pow(v.n, 0.2)
	v.ncb = v.nbb
	v.d = [3]float64{d*white[1]/r + 1 - d, d*white[1]/g + 1 - d, d*white[1]/b + 1 - d}
	ra, ga, ba := v.adapt(r*v.d[0]), v.adapt(g*v.d[1]), v.adapt(b*v.d[2])
	v.aw = (2*ra + ga + 0.05*ba) * v.nbb
	return v
}

func (v viewing) adapt(x float64) float64 {
	f := math.Pow(v.fl*math.Abs(x)/100, 0.42)
	return math.Copysign(400*f/(f+27.13), x)
}

func (v viewing) unadapt(x float64) float64 {
	base := math.Max(0, 27.13*math.Abs(x)/(400-math.Abs(x)))
	return math.Copysign(100/v.fl*math.Pow(base, 1/0.42), x)
}

// jch returns CAM16 lightness J, chroma C and hue h in degrees of XYZ with Y 0…100.
func (v viewing) jch(x, y, z float64) (j, c, h float64) {
	r, g, b := m16.apply(x, y, z)
	ra, ga, ba := v.adapt(r*v.d[0]), v.adapt(g*v.d[1]), v.adapt(b*v.d[2])
	a := ra - 12*ga/11 + ba/11
	bb := (ra + ga - 2*ba) / 9
	h = math.Mod(math.Atan2(bb, a)*180/math.Pi+360, 360)
	et := 0.25 * (math.Cos(h*math.Pi/180+2) + 3.8)
	j = 100 * math.Pow(math.Max((2*ra+ga+0.05*ba)*v.nbb/v.aw, 0), v.c*v.z)
	t := 50000.0 / 13 * v.nc * v.ncb * et * math.Hypot(a, bb) / (ra + ga + 21.0/20*ba + 0.305)
	c = math.Pow(t, 0.9) * math.Sqrt(j/100) * math.Pow(1.64-math.Pow(0.29, v.n), 0.73)
	return j, c, h
}

// xyz inverts jch, giving XYZ with Y 0…100.
func (v viewing) xyz(j, c, h float64) (x, y, z float64) {
	alpha := 0.0
	if j > 0 {
		alpha = c / math.Sqrt(j/100)
	}
	t := math.Pow(alpha/math.Pow(1.64-math.Pow(0.29, v.n), 0.73), 1/0.9)
	hs, hc := math.Sincos(h * math.Pi / 180)
	et := 0.25 * (math.Cos(h*math.Pi/180+2) + 3.8)
	p1 := et * 50000 / 13 * v.nc * v.ncb
	p2 := v.aw * math.Pow(j/100, 1/v.c/v.z) / v.nbb
	g := 23 * (p2 + 0.305) * t / (23*p1 + 11*t*hc + 108*t*hs)
	a, b := g*hc, g*hs
	ra := (460*p2 + 451*a + 288*b) / 1403
	ga := (460*p2 - 891*a - 261*b) / 1403
	ba := (460*p2 - 220*a - 6300*b) / 1403
	return m16Inv.apply(v.unadapt(ra)/v.d[0], v.unadapt(ga)/v.d[1], v.unadapt(ba)/v.d[2])
}

// ucsView is CIE’s sRGB reference condition: D65, 64 lx ambient (La = 64/π × 0.2), Yb 20, average surround.
var ucsView = newViewing([3]float64{whiteD65[0] * 100, 100, whiteD65[2] * 100}, 64/math.Pi*0.2, 20, 1, 0.69, 1)

// CAM16UCS returns CAM16-UCS J′, a′ and b′ under the sRGB reference viewing condition.
func (c Color) CAM16UCS() (j, a, b float64) {
	x, y, z := c.XYZ()
	jj, cc, h := ucsView.jch(x*100, y*100, z*100)
	m := math.Log1p(0.0228*cc*math.Pow(ucsView.fl, 0.25)) / 0.0228
	a, b = polar(m, h)
	return 1.7 * jj / (1 + 0.007*jj), a, b
}

// FromCAM16UCS builds an opaque colour from CAM16-UCS J′, a′ and b′.
func FromCAM16UCS(j, a, b float64) Color {
	jj := j / (1.7 - 0.007*j)
	m := math.Expm1(0.0228*math.Hypot(a, b)) / 0.0228
	h := math.Mod(math.Atan2(b, a)*180/math.Pi+360, 360)
	x, y, z := ucsView.xyz(jj, m/math.Pow(ucsView.fl, 0.25), h)
	return FromXYZ(x/100, y/100, z/100)
}

// materialSRGBToXYZ is Material Color Utilities’ sRGB matrix, which HCT is defined on.
var materialSRGBToXYZ = mat3{
	{0.41233895, 0.35762064, 0.18051042},
	{0.2126, 0.7152, 0.0722},
	{0.01932141, 0.11916382, 0.95034478},
}

// hctView is Material’s default: D65, La = 200/π × Y(L* 50)/100, background L* 50, surround 2.
var hctView = func() viewing {
	yb := labYFromL(50) * 100
	return newViewing([3]float64{95.047, 100, 108.883}, 200/math.Pi*yb/100, yb, 1, 0.69, 1)
}()

func labYFromL(l float64) float64 {
	if l > labKappa*labEpsilon {
		return cube((l + 16) / 116)
	}
	return l / labKappa
}

// HCT returns Material’s hue and chroma (CAM16) and tone (CIELAB L*).
func (c Color) HCT() (h, ch, t float64) {
	x, y, z := materialSRGBToXYZ.apply(c.LinearSRGB())
	_, ch, h = hctView.jch(x*100, y*100, z*100)
	t, _, _ = c.LabD65()
	return h, ch, t
}

// FromHCT builds an opaque colour from HCT, solving CAM16 lightness by bisection until L* equals the tone.
func FromHCT(h, ch, t float64) Color {
	want := labYFromL(t) * 100
	if ch <= 0 || t <= 0 || t >= 100 {
		return FromLabD65(math.Min(math.Max(t, 0), 100), 0, 0)
	}
	lo, hi := 0.0, 300.0
	for range 100 {
		mid := (lo + hi) / 2
		if _, y, _ := hctView.xyz(mid, ch, h); y < want {
			lo = mid
		} else {
			hi = mid
		}
	}
	x, y, z := hctView.xyz((lo+hi)/2, ch, h)
	r, g, b := materialSRGBToXYZ.inverse().apply(x/100, y/100, z/100)
	return FromLinearSRGB(r, g, b)
}
