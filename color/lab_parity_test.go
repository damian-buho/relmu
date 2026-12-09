// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"math"
	"testing"
)

const labTol = 1e-12

// revTol bounds sRGB → OKLCH: relmu inverts the forward matrices exactly, palette-lab uses Ottosson’s rounded inverse.
const revTol, revHueTol = 1e-7, 1e-4

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// Rows printed by palette-lab 13f5252 lab/color.py on palette.yaml (Deus).
var labColors = []struct {
	name          string
	l, c, h       float64
	r, g, b       float64
	hex           string
	inGamut       bool
	clipC, lumina float64
}{
	{nGold, 0.8334, 0.0552, 92.18, 0.8353244362458122, 0.784360939961303, 0.6275849404036404, hexGold, true, 0.0552, 0.5800068172415287},
	{nAmber, 0.7164, 0.1158, 80.34, 0.7882709957515702, 0.6078506555035238, 0.2744944632059619, "#c99b46", true, 0.1158, 0.3630424382081753},
	{nBronze, 0.494, 0.0848, 81.17, 0.47841030260876766, 0.3607340070538849, 0.1293264720078088, "#7a5c21", true, 0.0848, 0.11898936330840759},
	{nBrown, 0.3206, 0.0483, 79.6, 0.2510361361756246, 0.18828004028000483, 0.0784332421008768, "#403014", true, 0.0483, 0.03255812117156022},
	{nBlack, 0.1591, 0.0, 0.0, 0.05100837668947918, 0.051008376689479155, 0.05100837668947917, hexDeusBlack, true, 0.0, 0.004027268070999999},
	{nWhite, 1.0, 0.0, 0.0, 0.9999999999999999, 0.9999999999999999, 0.9999999999999999, hexWhite, true, 0.0, 1.0},
	{"success", 0.7227, 0.192, 149.58, 0.13324955540138825, 0.7724868658206561, 0.3685922212821944, "#22c55e", true, 0.192, 0.41073016123406786},
	{"error", 0.5771000000000001, 0.2152, 27.33, 0.8628106793907002, 0.14885705234479998, 0.1488272268324318, "#dc2626", true, 0.2152, 0.16741454768555533},
	{"warning", 0.7951999999999999, 0.1617, 86.05, 0.9176084130996207, 0.7019045118600834, 0.030206869694359352, hexWarning, true, 0.1617, 0.4974208477232315},
}

var labFromRGB = []struct {
	hex     string
	l, c, h float64
}{
	{hexGold, 0.8333615092529401, 0.055228913525065836, 92.18338664284147},
	{"#c99b46", 0.7163869132291197, 0.1157921092042206, 80.34264209113299},
	{"#7a5c21", 0.4940363352044769, 0.08479088616871301, 81.17474316863805},
	{"#403014", 0.320553865983679, 0.04828709147102832, 79.59555902616228},
	{hexDeusBlack, 0.15906639817048587, 5.929040253113483e-09, 0.0},
	{hexWhite, 0.9999999934735462, 3.727399553519285e-08, 0.0},
	{"#22c55e", 0.7227459132772875, 0.1920073689997485, 149.5793296566903},
	{"#dc2626", 0.5770988158658138, 0.2151567338031568, 27.325048739544894},
	{hexWarning, 0.7952426342496927, 0.16166814405244165, 86.04678841282521},
}

var labMixes = []struct {
	a, b    string
	pct     float64
	l, c, h float64
	hex     string
}{
	{nBlack, nBrown, 25, 0.20144243328288453, 0.014727989935857473, 81.50145342668918, "#1a160f"},
	{nBlack, nBrown, 45, 0.234343299418095, 0.02487691741021205, 81.01771957705668, "#241d10"},
	{nBlack, nBrown, 18, 0.18971637457359203, 0.01086494740700499, 81.63622623265857, "#16130e"},
	{nBlack, nBronze, 45, 0.3197374261798194, 0.04530172426465414, 82.77885429738369, "#3e3116"},
	{nAmber, nWhite, 50, 0.8569903987320151, 0.061649141591129664, 82.73737091136145, "#e4cda2"},
	{nGold, nWhite, 60, 0.9337799137258179, 0.02197729690939227, 91.96075538179866, "#eee9d9"},
	{nGold, nWhite, 88, 0.980197065788299, 0.006557615300080013, 91.82359614516217, "#faf8f4"},
	{nGold, nWhite, 78, 0.9636529215986693, 0.012047301398361306, 91.87358891592127, "#f6f3ea"},
	{nGold, nWhite, 65, 0.9420898617082257, 0.019213496321401013, 91.93701936843972, "#f0ecde"},
	{nGold, nWhite, 82, 0.9702750908165912, 0.009848860014712668, 91.85368958203051, "#f7f5ee"},
	{nAmber, nWhite, 55, 0.8712490681629351, 0.05553879015150612, 82.80188894377956, "#e7d2ac"},
	{nBlack, nAmber, 40, 0.40463485837872076, 0.055743059856382546, 81.4554875384279, "#584624"},
	{nBlack, nBronze, 20, 0.23318729097469224, 0.02296366942626992, 83.812844023218, "#231d11"},
	{nBronze, nWhite, 25, 0.6258389520406175, 0.06675309780845898, 83.68330741253374, "#9b8558"},
}

func labBase(t *testing.T, name string) Color {
	t.Helper()
	for _, r := range labColors {
		if r.name == name {
			return OKLCH(r.l, r.c, r.h)
		}
	}
	t.Fatalf("no palette-lab colour %q", name)
	return Color{}
}

func TestColorRGB_LabParity(t *testing.T) {
	for _, r := range labColors {
		c := OKLCH(r.l, r.c, r.h)
		gr, gg, gb := c.SRGB()
		if !near(gr, r.r, labTol) || !near(gg, r.g, labTol) || !near(gb, r.b, labTol) {
			t.Errorf("%s: SRGB() = %v %v %v, palette-lab %v %v %v", r.name, gr, gg, gb, r.r, r.g, r.b)
		}
		if got := c.Hex(); got != r.hex {
			t.Errorf("%s: Hex() = %s, palette-lab %s", r.name, got, r.hex)
		}
	}
}

func TestFromRGB_LabParity(t *testing.T) {
	for _, r := range labFromRGB {
		c := MustParse(r.hex)
		if !near(c.L, r.l, revTol) || !near(c.C, r.c, revTol) || !near(c.H, r.h, revHueTol) {
			t.Errorf("%s: %v %v %v, palette-lab %v %v %v", r.hex, c.L, c.C, c.H, r.l, r.c, r.h)
		}
	}
}

func TestMixSRGB_LabParity(t *testing.T) {
	for _, r := range labMixes {
		got, err := Mix(labBase(t, r.a), labBase(t, r.b), r.pct/100, SpaceSRGB)
		if err != nil {
			t.Fatal(err)
		}
		if !near(got.L, r.l, revTol) || !near(got.C, r.c, revTol) || !near(got.H, r.h, revHueTol) || got.Hex() != r.hex {
			t.Errorf("mix(%s, %s, %v) = %v %v %v %s, palette-lab %v %v %v %s", r.a, r.b, r.pct, got.L, got.C, got.H, got.Hex(), r.l, r.c, r.h, r.hex)
		}
	}
}
