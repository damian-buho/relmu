// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"strconv"
	"strings"
)

// Family groups colour models for display.
type Family string

// Model families, in display order.
const (
	FamilyRGB         Family = "rgb"
	FamilyCylindrical Family = "cylindrical"
	FamilySubtractive Family = "subtractive"
	FamilyCIE         Family = "cie"
	FamilyPerceptual  Family = "perceptual"
	FamilyVideo       Family = "video"
	FamilyTerminal    Family = "terminal"
)

// Component is one coordinate of a model as printed and parsed.
type Component struct {
	// Prec is the number of decimals printed.
	Prec int
	// Percent is the value 100% stands for; 0 when the component takes no percentage.
	Percent float64
	// PrintPercent prints the component as a percentage of Percent.
	PrintPercent bool
	// Hue reads degrees or a CSS angle.
	Hue bool
}

// Model is a colour model relmu prints and, when From is set, parses back from its own notation.
type Model struct {
	// Name is the CLI and JSON key: the CSS function or color() space where CSS has one.
	Name   string
	Family Family
	// Prefix opens the notation, `<name>(` unless set, `color(<space> ` for CSS predefined spaces.
	Prefix     string
	Components []Component
	To         func(Color) []float64
	From       func([]float64) Color
	// Format replaces the component notation, as hex and the ANSI indexes do.
	Format func(Color) string
	// SRGB marks a model defined on sRGB, which clamps each channel of an out-of-gamut colour; show it gamut-mapped.
	SRGB bool
}

// String is c in the model’s notation, with `/ alpha` when translucent.
func (m Model) String(c Color) string {
	if m.Format != nil {
		return m.Format(c)
	}
	v := m.To(c)
	parts := make([]string, len(v))
	for i, comp := range m.Components {
		if comp.PrintPercent {
			parts[i] = Fixed(v[i]/comp.Percent*100, comp.Prec) + "%"
			continue
		}
		parts[i] = Fixed(v[i], comp.Prec)
	}
	return m.prefix() + strings.Join(parts, " ") + c.alphaSuffix() + ")"
}

func (m Model) prefix() string {
	if m.Prefix != "" {
		return m.Prefix
	}
	return m.Name + "("
}

var (
	unit     = Component{Prec: 4, Percent: 1}
	unit6    = Component{Prec: 6, Percent: 1}
	unitPct  = Component{Prec: 2, Percent: 1, PrintPercent: true}
	unitPct9 = Component{Prec: 9, Percent: 1, PrintPercent: true}
	hue      = Component{Prec: 2, Hue: true}
	hue9     = Component{Prec: 9, Hue: true}
	lab100   = Component{Prec: 2, Percent: 100}
	lab125   = Component{Prec: 2, Percent: 125}
	free4    = Component{Prec: 4}
	free2    = Component{Prec: 2}
	free6    = Component{Prec: 6}
)

func three(f func(Color) (float64, float64, float64)) func(Color) []float64 {
	return func(c Color) []float64 {
		a, b, d := f(c)
		return []float64{a, b, d}
	}
}

func from3(f func(float64, float64, float64) Color) func([]float64) Color {
	return func(v []float64) Color { return f(v[0], v[1], v[2]) }
}

func rgbModel(s *RGBSpace, css bool) Model {
	m := Model{
		Name: s.Name, Family: FamilyRGB, Components: []Component{unit, unit, unit},
		To:   three(func(c Color) (float64, float64, float64) { return c.In(s) }),
		From: from3(func(r, g, b float64) Color { return FromRGB(s, r, g, b) }),
	}
	if css {
		m.Prefix = "color(" + s.Name + " "
	}
	return m
}

func ycbcrModel(name string, k [2]float64, srgb bool) Model {
	return Model{
		Name: name, SRGB: srgb, Family: FamilyVideo, Components: []Component{free2, free2, free2},
		To:   three(func(c Color) (float64, float64, float64) { return c.YCbCr(k) }),
		From: from3(func(y, cb, cr float64) Color { return FromYCbCr(k, y, cb, cr) }),
	}
}

func hsluvModel(name string, safe bool) Model {
	return Model{
		Name: name, Family: FamilyCIE, Components: []Component{hue, lab100, lab100},
		To:   three(func(c Color) (float64, float64, float64) { return c.hsluv(safe) }),
		From: from3(func(h, s, l float64) Color { return fromHSLuv(h, s, l, safe) }),
	}
}

func index(f func(Color) int) func(Color) string {
	return func(c Color) string { return strconv.Itoa(f(c)) }
}

// Models lists every model relmu prints, grouped by family in display order.
var Models = []Model{
	{Name: "hex", SRGB: true, Family: FamilyRGB, Format: Color.Hex},
	{Name: "rgb", SRGB: true, Family: FamilyRGB, Format: Color.RGBString},
	rgbModel(SRGBSpace, true),
	rgbModel(SRGBLinearSpace, true),
	rgbModel(DisplayP3, true),
	rgbModel(DCIP3, false),
	rgbModel(A98RGB, true),
	rgbModel(ProPhotoRGB, true),
	rgbModel(Rec2020, true),
	rgbModel(ACEScg, false),

	{Name: "hsl", SRGB: true, Family: FamilyCylindrical, Format: Color.HSLString},
	{Name: "hsv", SRGB: true, Family: FamilyCylindrical, Components: []Component{hue, unitPct, unitPct}, To: three(Color.HSV), From: from3(FromHSV)},
	{Name: "hsi", SRGB: true, Family: FamilyCylindrical, Components: []Component{hue, unitPct, unitPct}, To: three(Color.HSI), From: from3(FromHSI)},
	{Name: "hwb", SRGB: true, Family: FamilyCylindrical, Components: []Component{hue, unitPct, unitPct}, To: three(Color.HWB), From: from3(FromHWB)},
	{Name: "hcg", SRGB: true, Family: FamilyCylindrical, Components: []Component{hue, unitPct, unitPct}, To: three(Color.HCG), From: from3(FromHCG)},

	{Name: "cmy", SRGB: true, Family: FamilySubtractive, Components: []Component{unit, unit, unit}, To: three(Color.CMY), From: from3(func(c, m, y float64) Color { return FromSRGB(1-c, 1-m, 1-y) })},
	{
		Name: "cmyk", SRGB: true, Family: FamilySubtractive, Prefix: "device-cmyk(", Components: []Component{unit, unit, unit, unit},
		To:   func(c Color) []float64 { cy, m, y, k := c.CMYK(); return []float64{cy, m, y, k} },
		From: func(v []float64) Color { return FromCMYK(v[0], v[1], v[2], v[3]) },
	},
	{Name: "ryb", SRGB: true, Family: FamilySubtractive, Components: []Component{unit, unit, unit}, To: three(Color.RYB), From: from3(FromRYB)},

	{Name: "xyz-d65", Family: FamilyCIE, Prefix: "color(xyz-d65 ", Components: []Component{unit6, unit6, unit6}, To: three(Color.XYZ), From: from3(FromXYZ)},
	{Name: "xyz-d50", Family: FamilyCIE, Prefix: "color(xyz-d50 ", Components: []Component{unit6, unit6, unit6}, To: three(Color.XYZD50), From: from3(FromXYZD50)},
	{Name: "xyy", Family: FamilyCIE, Components: []Component{free4, free4, unit}, To: three(Color.XYY), From: from3(FromXYY)},
	{Name: "lab", Family: FamilyCIE, Components: []Component{{Prec: 2, Percent: 100, PrintPercent: true}, lab125, lab125}, To: three(Color.Lab), From: from3(FromLab)},
	{
		Name: "lch", Family: FamilyCIE, Components: []Component{{Prec: 2, Percent: 100, PrintPercent: true}, {Prec: 2, Percent: 150}, hue}, To: three(Color.LCh),
		From: from3(func(l, c, h float64) Color { a, b := polar(c, h); return FromLab(l, a, b) }),
	},
	{Name: "lab-d65", Family: FamilyCIE, Components: []Component{lab100, free2, free2}, To: three(Color.LabD65), From: from3(FromLabD65)},
	{
		Name: "lch-d65", Family: FamilyCIE, Components: []Component{lab100, free2, hue}, To: three(Color.LChD65),
		From: from3(func(l, c, h float64) Color { a, b := polar(c, h); return FromLabD65(l, a, b) }),
	},
	{Name: "luv", Family: FamilyCIE, Components: []Component{lab100, free2, free2}, To: three(Color.Luv), From: from3(FromLuv)},
	{
		Name: "lchuv", Family: FamilyCIE, Components: []Component{lab100, free2, hue}, To: three(Color.LChuv),
		From: from3(func(l, c, h float64) Color { u, v := polar(c, h); return FromLuv(l, u, v) }),
	},
	hsluvModel("hsluv", false),
	hsluvModel("hpluv", true),
	{Name: "hunter-lab", Family: FamilyCIE, Components: []Component{lab100, free2, free2}, To: three(Color.HunterLab), From: from3(FromHunterLab)},

	{Name: "oklab", Family: FamilyPerceptual, Format: Color.OKLabString},
	{Name: "oklch", Family: FamilyPerceptual, Format: Color.String},
	{Name: "okhsl", SRGB: true, Family: FamilyPerceptual, Components: []Component{hue, unitPct, unitPct}, To: three(Color.Okhsl), From: from3(FromOkhsl)},
	{Name: "okhsv", SRGB: true, Family: FamilyPerceptual, Components: []Component{hue, unitPct, unitPct}, To: three(Color.Okhsv), From: from3(FromOkhsv)},
	{Name: "okhwb", SRGB: true, Family: FamilyPerceptual, Components: []Component{hue9, unitPct9, unitPct9}, To: three(Color.Okhwb), From: from3(FromOkhwb)},
	{Name: "cam16-ucs", Family: FamilyPerceptual, Components: []Component{lab100, free2, free2}, To: three(Color.CAM16UCS), From: from3(FromCAM16UCS)},
	{Name: "dlab", Family: FamilyPerceptual, Components: []Component{lab100, free2, free2}, To: three(Color.Din99o), From: from3(FromDin99o)},
	{Name: "dlch", Family: FamilyPerceptual, Components: []Component{lab100, free2, hue}, To: three(Color.Din99oLCh), From: from3(fromDin99oLCh)},
	{Name: "hct", Family: FamilyPerceptual, Components: []Component{hue, free2, lab100}, To: three(Color.HCT), From: from3(FromHCT)},
	{Name: "jzazbz", Family: FamilyPerceptual, Components: []Component{free6, free6, free6}, To: three(Color.Jzazbz), From: from3(FromJzazbz)},
	{
		Name: "jzczhz", Family: FamilyPerceptual, Components: []Component{free6, free6, hue}, To: three(Color.JzCzhz),
		From: from3(func(j, c, h float64) Color { a, b := polar(c, h); return FromJzazbz(j, a, b) }),
	},
	{Name: "ictcp", Family: FamilyPerceptual, Components: []Component{free6, free6, free6}, To: three(Color.ICtCp), From: from3(FromICtCp)},
	{Name: "xyb", Family: FamilyPerceptual, Components: []Component{free6, free6, free6}, To: three(Color.XYB), From: from3(FromXYB)},

	{Name: "yiq", SRGB: true, Family: FamilyVideo, Components: []Component{free4, free4, free4}, To: three(Color.YIQ), From: from3(FromYIQ)},
	{Name: "yuv", SRGB: true, Family: FamilyVideo, Components: []Component{free4, free4, free4}, To: three(Color.YUV), From: from3(FromYUV)},
	ycbcrModel("ycbcr-601", BT601, true),
	ycbcrModel("ycbcr-709", BT709, true),
	ycbcrModel("ycbcr-2020", BT2020, false),
	{Name: "ycocg", SRGB: true, Family: FamilyVideo, Components: []Component{free4, free4, free4}, To: three(Color.YCoCg), From: from3(FromYCoCg)},

	{Name: "ansi256", SRGB: true, Family: FamilyTerminal, Format: index(ANSI256)},
	{Name: "ansi16", SRGB: true, Family: FamilyTerminal, Format: index(ANSI16)},
}

// ModelByName finds a model by its Name.
func ModelByName(name string) (Model, bool) {
	for _, m := range Models {
		if m.Name == name {
			return m, true
		}
	}
	return Model{}, false
}

// readable finds the model that parses a notation opening with prefix, `xyz` reading as `xyz-d65`.
func readable(prefix string) (Model, bool) {
	if prefix == "color(xyz " {
		prefix = "color(xyz-d65 "
	}
	for _, m := range Models {
		if m.From != nil && m.prefix() == prefix {
			return m, true
		}
	}
	return Model{}, false
}
