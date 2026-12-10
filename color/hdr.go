// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// sdrWhite is the luminance in cd/m² that relative Y 1 maps to for PQ spaces (ITU-R BT.2408).
const sdrWhite = 203

// SMPTE ST 2084 (PQ) constants.
const (
	pqM1 = 2610.0 / 16384
	pqM2 = 2523.0 / 4096 * 128
	pqC1 = 3424.0 / 4096
	pqC2 = 2413.0 / 4096 * 32
	pqC3 = 2392.0 / 4096 * 32
)

// pq encodes absolute luminance in cd/m² with exponent m2; negative light reads as none.
func pq(x, m2 float64) float64 {
	v := math.Pow(math.Max(x, 0)/10000, pqM1)
	return math.Pow((pqC1+pqC2*v)/(1+pqC3*v), m2)
}

func pqInv(x, m2 float64) float64 {
	v := math.Pow(math.Max(x, 0), 1/m2)
	return 10000 * math.Pow(math.Max(v-pqC1, 0)/(pqC2-pqC3*v), 1/pqM1)
}

// Jzazbz constants from Safdar et al. 2017.
const (
	jzB  = 1.15
	jzG  = 0.66
	jzD  = -0.56
	jzD0 = 1.6295499532821566e-11
	jzP  = 1.7 * 2523 / 32
)

var (
	jzLMS    = mat3{{0.41478972, 0.579999, 0.0146480}, {-0.2015100, 1.120649, 0.0531008}, {-0.0166008, 0.264800, 0.6684799}}
	jzIab    = mat3{{0.5, 0.5, 0}, {3.524000, -4.066708, 0.542708}, {0.199076, 1.096799, -1.295875}}
	jzLMSInv = jzLMS.inverse()
	jzIabInv = jzIab.inverse()
)

// Jzazbz returns Safdar’s Jz, az and bz, with relative Y 1 at 203 cd/m².
func (c Color) Jzazbz() (j, a, b float64) {
	x, y, z := c.XYZ()
	x, y, z = math.Max(x*sdrWhite, 0), math.Max(y*sdrWhite, 0), math.Max(z*sdrWhite, 0)
	l, m, s := jzLMS.apply(jzB*x-(jzB-1)*z, jzG*y-(jzG-1)*x, z)
	i, a, b := jzIab.apply(pq(l, jzP), pq(m, jzP), pq(s, jzP))
	return (1+jzD)*i/(1+jzD*i) - jzD0, a, b
}

// FromJzazbz builds an opaque colour from Jzazbz.
func FromJzazbz(j, a, b float64) Color {
	jj := j + jzD0
	i := jj / (1 + jzD - jzD*jj)
	l, m, s := jzIabInv.apply(i, a, b)
	xp, yp, z := jzLMSInv.apply(pqInv(l, jzP), pqInv(m, jzP), pqInv(s, jzP))
	x := (xp + (jzB-1)*z) / jzB
	y := (yp + (jzG-1)*x) / jzG
	return FromXYZ(x/sdrWhite, y/sdrWhite, z/sdrWhite)
}

// JzCzhz returns Jzazbz in polar form: Jz, chroma and hue in degrees.
func (c Color) JzCzhz() (j, ch, h float64) {
	j, a, b := c.Jzazbz()
	ch = math.Hypot(a, b)
	if ch <= 1e-7 {
		return j, ch, 0
	}
	return j, ch, math.Mod(math.Atan2(b, a)*180/math.Pi+360, 360)
}

var (
	ictcpLMS    = mat3{{1688.0 / 4096, 2146.0 / 4096, 262.0 / 4096}, {683.0 / 4096, 2951.0 / 4096, 462.0 / 4096}, {99.0 / 4096, 309.0 / 4096, 3688.0 / 4096}}
	ictcpITP    = mat3{{0.5, 0.5, 0}, {6610.0 / 4096, -13613.0 / 4096, 7003.0 / 4096}, {17933.0 / 4096, -17390.0 / 4096, -543.0 / 4096}}
	ictcpLMSInv = ictcpLMS.inverse()
	ictcpITPInv = ictcpITP.inverse()
)

// ICtCp returns ITU-R BT.2100 ICtCp (PQ) of linear Rec.2020 light, relative Y 1 at 203 cd/m².
func (c Color) ICtCp() (i, ct, cp float64) {
	r, g, b := Rec2020.linear(c)
	l, m, s := ictcpLMS.apply(r*sdrWhite, g*sdrWhite, b*sdrWhite)
	return ictcpITP.apply(pq(l, pqM2), pq(m, pqM2), pq(s, pqM2))
}

// FromICtCp builds an opaque colour from ICtCp.
func FromICtCp(i, ct, cp float64) Color {
	l, m, s := ictcpITPInv.apply(i, ct, cp)
	r, g, b := ictcpLMSInv.apply(pqInv(l, pqM2), pqInv(m, pqM2), pqInv(s, pqM2))
	return FromXYZ(Rec2020.toXYZ().apply(r/sdrWhite, g/sdrWhite, b/sdrWhite))
}
