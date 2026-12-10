// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import "math"

// RGBSpace is an RGB colour space: CIE 1931 xy primaries and white, and its transfer function.
type RGBSpace struct {
	Name           string
	R, G, B, White [2]float64
	// Encode turns linear light into the space’s channel value; nil means a linear space.
	Encode func(float64) float64
	// Decode inverts Encode.
	Decode func(float64) float64
}

// whiteD65xy is the CIE 1931 chromaticity of D65 as CSS Color 4 rounds it.
var whiteD65xy = [2]float64{0.3127, 0.3290}

// whiteD65 is the D65 reference white, Y 1.
var whiteD65 = xyToXYZ(whiteD65xy)

// bradford is the Bradford cone response matrix.
var bradford = mat3{{0.8951, 0.2664, -0.1614}, {-0.7502, 1.7135, 0.0367}, {0.0389, -0.0685, 1.0296}}

// gamma is a pure power transfer, odd-extended below zero.
func gamma(g float64) (encode, decode func(float64) float64) {
	return func(x float64) float64 { return math.Copysign(math.Pow(math.Abs(x), 1/g), x) },
		func(x float64) float64 { return math.Copysign(math.Pow(math.Abs(x), g), x) }
}

var (
	a98Encode, a98Decode       = gamma(563.0 / 256)
	rec2020Encode, rec2020Dec  = gamma(2.4)
	dciEncode, dciDecode       = gamma(2.6)
	srgbPrimaries              = [3][2]float64{{0.64, 0.33}, {0.30, 0.60}, {0.15, 0.06}}
	p3Primaries                = [3][2]float64{{0.680, 0.320}, {0.265, 0.690}, {0.150, 0.060}}
	prophotoEncode, prophotoDe = func(x float64) float64 {
		if math.Abs(x) >= 1.0/512 {
			return math.Copysign(math.Pow(math.Abs(x), 1/1.8), x)
		}
		return 16 * x
	}, func(x float64) float64 {
		if math.Abs(x) >= 16.0/512 {
			return math.Copysign(math.Pow(math.Abs(x), 1.8), x)
		}
		return x / 16
	}
)

// RGB spaces: CSS Color 4’s predefined ones (rec2020 with colorjs.io 0.6.1’s 2.4 gamma), plus DCI-P3 and ACEScg.
var (
	SRGBSpace       = &RGBSpace{Name: "srgb", R: srgbPrimaries[0], G: srgbPrimaries[1], B: srgbPrimaries[2], White: whiteD65xy, Encode: Encode, Decode: Decode}
	SRGBLinearSpace = &RGBSpace{Name: "srgb-linear", R: srgbPrimaries[0], G: srgbPrimaries[1], B: srgbPrimaries[2], White: whiteD65xy}
	DisplayP3       = &RGBSpace{Name: "display-p3", R: p3Primaries[0], G: p3Primaries[1], B: p3Primaries[2], White: whiteD65xy, Encode: Encode, Decode: Decode}
	DCIP3           = &RGBSpace{Name: "dci-p3", R: p3Primaries[0], G: p3Primaries[1], B: p3Primaries[2], White: [2]float64{0.314, 0.351}, Encode: dciEncode, Decode: dciDecode}
	A98RGB          = &RGBSpace{Name: "a98-rgb", R: [2]float64{0.64, 0.33}, G: [2]float64{0.21, 0.71}, B: [2]float64{0.15, 0.06}, White: whiteD65xy, Encode: a98Encode, Decode: a98Decode}
	ProPhotoRGB     = &RGBSpace{Name: "prophoto-rgb", R: [2]float64{0.734699, 0.265301}, G: [2]float64{0.159597, 0.840403}, B: [2]float64{0.036598, 0.000105}, White: [2]float64{0.3457, 0.3585}, Encode: prophotoEncode, Decode: prophotoDe}
	Rec2020         = &RGBSpace{Name: "rec2020", R: [2]float64{0.708, 0.292}, G: [2]float64{0.170, 0.797}, B: [2]float64{0.131, 0.046}, White: whiteD65xy, Encode: rec2020Encode, Decode: rec2020Dec}
	ACEScg          = &RGBSpace{Name: "acescg", R: [2]float64{0.713, 0.293}, G: [2]float64{0.165, 0.830}, B: [2]float64{0.128, 0.044}, White: [2]float64{0.32168, 0.33767}}
)

// toXYZ is the matrix from the space’s linear channels to CIE XYZ D65, Bradford-adapted when its white differs.
func (s *RGBSpace) toXYZ() mat3 {
	m := mat3{}
	for col, p := range [3][2]float64{s.R, s.G, s.B} {
		v := xyToXYZ(p)
		for row := range 3 {
			m[row][col] = v[row]
		}
	}
	w := xyToXYZ(s.White)
	sr, sg, sb := m.inverse().apply(w[0], w[1], w[2])
	for row := range 3 {
		m[row][0], m[row][1], m[row][2] = m[row][0]*sr, m[row][1]*sg, m[row][2]*sb
	}
	if s.White == whiteD65xy {
		return m
	}
	return adapt(w, whiteD65).mul(m)
}

// linear returns the space’s linear channels of c, unclamped.
func (s *RGBSpace) linear(c Color) (r, g, b float64) {
	return s.toXYZ().inverse().apply(c.XYZ())
}

// In returns c’s channels in space s, encoded by its transfer function and unclamped.
func (c Color) In(s *RGBSpace) (r, g, b float64) {
	if s == SRGBSpace {
		return c.SRGB()
	}
	r, g, b = s.linear(c)
	if s.Encode == nil {
		return r, g, b
	}
	return s.Encode(r), s.Encode(g), s.Encode(b)
}

// FromRGB builds an opaque colour from encoded channels in space s.
func FromRGB(s *RGBSpace, r, g, b float64) Color {
	if s == SRGBSpace {
		return FromSRGB(r, g, b)
	}
	if s.Decode != nil {
		r, g, b = s.Decode(r), s.Decode(g), s.Decode(b)
	}
	return FromXYZ(s.toXYZ().apply(r, g, b))
}

// XYZ returns CIE XYZ under D65, Y 0…1, unclamped.
func (c Color) XYZ() (x, y, z float64) { return srgbToXYZ.apply(c.LinearSRGB()) }

// FromXYZ builds an opaque colour from CIE XYZ D65, Y 0…1.
func FromXYZ(x, y, z float64) Color { return FromLinearSRGB(xyzToSRGB.apply(x, y, z)) }

// XYZD50 returns CIE XYZ adapted to D50 by CSS Color 4’s Bradford matrix, Y 0…1.
func (c Color) XYZD50() (x, y, z float64) { return bradfordD65toD50.apply(c.XYZ()) }

// FromXYZD50 builds an opaque colour from CIE XYZ D50, Y 0…1.
func FromXYZD50(x, y, z float64) Color { return FromXYZ(bradfordD50toD65.apply(x, y, z)) }

var (
	xyzToSRGB        = srgbToXYZ.inverse()
	bradfordD50toD65 = bradfordD65toD50.inverse()
)

// adapt is the Bradford transform from white src to white dst.
func adapt(src, dst [3]float64) mat3 {
	s0, s1, s2 := bradford.apply(src[0], src[1], src[2])
	d0, d1, d2 := bradford.apply(dst[0], dst[1], dst[2])
	return bradford.inverse().mul(mat3{{d0 / s0, 0, 0}, {0, d1 / s1, 0}, {0, 0, d2 / s2}}).mul(bradford)
}

func xyToXYZ(p [2]float64) [3]float64 { return [3]float64{p[0] / p[1], 1, (1 - p[0] - p[1]) / p[1]} }

func (m mat3) mul(n mat3) mat3 {
	var out mat3
	for i := range 3 {
		for j := range 3 {
			out[i][j] = m[i][0]*n[0][j] + m[i][1]*n[1][j] + m[i][2]*n[2][j]
		}
	}
	return out
}
