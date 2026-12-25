// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"errors"
	"math"
	"testing"
)

func TestCSSReference_Red(t *testing.T) {
	if got := MustParse("oklch(62.8% 0.2577 29.23)").Hex(); got != hexRed {
		t.Fatalf("oklch(62.8%% 0.2577 29.23) = %s, CSS Color 4 says #ff0000", got)
	}
}

// Values printed by colorjs.io 0.6.1 Color.mix(a, b, p, {space}) in OKLCH; its matrices differ from Ottosson’s by ~1e-9.
func TestMix_ColorjsParity(t *testing.T) {
	rows := []struct {
		a, b    string
		p       float64
		space   Space
		l, c, h float64
	}{
		{hexRed, hexBlue, 0.5, SpaceSRGB, 0.41972778162907187, 0.19290789461392419, 328.36341517499017},
		{hexRed, hexBlue, 0.5, SpaceOKLab, 0.5399845410479274, 0.13369542660646652, 316.0188844089911},
		{hexRed, hexBlue, 0.5, SpaceOKLCH, 0.5399845410479274, 0.28544884621992284, 326.6429514479988},
		{hexRed, hexGreen, 0.25, SpaceOKLCH, 0.6875764273219326, 0.26696928398969455, 57.549246470081854},
		{hexGold, hexWhite, 0.6, SpaceOKLab, 0.9333446059071234, 0.0220915529454999, 92.18338828496599},
		{hexGrey, hexRed, 0.5, SpaceOKLCH, 0.6139130847717891, 0.1288416519026804, 29.23388027962784},
	}
	for _, r := range rows {
		got, err := Mix(MustParse(r.a), MustParse(r.b), r.p, r.space)
		if err != nil {
			t.Fatal(err)
		}
		if !near(got.L, r.l, 1e-6) || !near(got.C, r.c, 1e-6) || !near(got.H, r.h, 1e-4) {
			t.Errorf("mix in %s %s %s %v = %v %v %v, colorjs %v %v %v", r.space, r.a, r.b, r.p, got.L, got.C, got.H, r.l, r.c, r.h)
		}
	}
}

func TestMix_ShareEdges(t *testing.T) {
	a, b := MustParse("#123456"), MustParse("#abcdef")
	for _, p := range []float64{0, 1} {
		if _, err := Mix(a, b, p, SpaceOKLab); err != nil {
			t.Errorf("share %v refused: %v", p, err)
		}
	}
	for _, p := range []float64{-1e-9, 1 + 1e-9} {
		if _, err := Mix(a, b, p, SpaceOKLab); err == nil {
			t.Errorf("share %v accepted", p)
		}
	}
	if _, err := Mix(a, b, 0.5, Space("hsl")); err == nil {
		t.Error("unknown space accepted")
	}
}

func TestMix_PremultipliedAlpha(t *testing.T) {
	got, err := Mix(MustParse(hexRed), MustParse("transparent"), 0.5, SpaceSRGB)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hex() != hexRedHalf {
		t.Fatalf("red half into transparent = %s, want #ff000080", got.Hex())
	}
}

// Over blends by alpha: half black on white is grey, transparent shows the back colour, opaque hides it.
func TestOver_CompositesAlpha(t *testing.T) {
	white, black := MustParse("white"), MustParse("black")
	if got := black.WithAlpha(0.5).Over(white); got.Hex() != "#808080" || got.Alpha() != 1 {
		t.Errorf("half black on white = %s alpha %v", got.Hex(), got.Alpha())
	}
	if got := black.WithAlpha(0).Over(white); got != white {
		t.Errorf("transparent on white = %s", got)
	}
	if got := MustParse(hexRed).Over(black.WithAlpha(0.5)); got.Hex() != hexRed || got.Alpha() != 1 {
		t.Errorf("opaque red = %s alpha %v", got.Hex(), got.Alpha())
	}
	if got := MustParse(hexRed).WithAlpha(0.5).Over(MustParse("transparent")); got.Hex() != hexRedHalf {
		t.Errorf("half red on nothing = %s", got.Hex())
	}
}

func TestParse_Forms(t *testing.T) {
	rows := map[string]string{
		"#f00":                          hexRed,
		"#F00a":                         "#ff0000aa",
		hexWarning:                      hexWarning,
		hexWarnA:                        hexWarnA,
		"RebeccaPurple":                 "#663399",
		"rgb(234 179 8)":                hexWarning,
		"rgb(234, 179, 8)":              hexWarning,
		"rgba(234, 179, 8, 0.5)":        hexWarnA,
		"rgb(100% 0% 0% / 50%)":         hexRedHalf,
		"rgb(300 0 0)":                  hexRed,
		"rgb(-50 0 0)":                  hexBlack,
		"rgb(110% -10% 0%)":             hexRed,
		"hsl(120 100% 50%)":             hexGreen,
		"hsl(0.5turn, 100%, 50%)":       hexCyan,
		"hsl(none 0% 40%)":              "#666666",
		"hsl(0 150% 50%)":               hexRed,
		"hsl(0 50% -10%)":               hexBlack,
		"oklch(100% 0 0)":               hexWhite,
		"oklch(0.628 0.2577 29.23)":     hexRed,
		"oklch(62.8% 64.425% 29.23deg)": hexRed,
		"oklab(62.8% 0.2249 0.1258)":    hexRed,
		"  #000  ":                      hexBlack,
	}
	for in, want := range rows {
		c, err := Parse(in)
		if err != nil {
			t.Errorf("Parse(%q): %v", in, err)
			continue
		}
		if got := c.Hex(); got != want {
			t.Errorf("Parse(%q).Hex() = %s, want %s", in, got, want)
		}
	}
	// The extended range belongs to color(), not the legacy functions.
	if r, _, _ := MustParse("color(srgb 1.5 0 0)").SRGB(); r <= 1 {
		t.Errorf("color(srgb 1.5 0 0) clamps red to %v", r)
	}
}

func TestParse_ErrorsNamePosition(t *testing.T) {
	rows := []struct {
		in  string
		pos int
	}{
		{"", 1},
		{"#12g", 4},
		{"#12345", 2},
		{"goldish", 1},
		{"rgb(1 2 x)", 9},
		{"rgb(1 2 3", 10},
		{"munsell(1 2 3)", 1},
		{"color(cmyk 1 2 3)", 7},
		{"color(display-p3 1 2)", 17},
		{"luv(50 1% 2)", 8},
		{"device-cmyk(0 0 0)", 13},
		{"rgb(1 2)", 5},
		{"hsl(10% 50% 50%)", 5},
		{"hsl(0 x 50%)", 7},
		{"oklch(1 0 0 / 1 / 1)", 17},
		{"oklch(1 0 0 / 1 2)", 17},
		{"oklch(x 0 0)", 7},
		{"oklch(0.5 x 0)", 11},
		{"oklab(x 0 0)", 7},
	}
	for _, r := range rows {
		_, err := Parse(r.in)
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Errorf("Parse(%q) error %v, want *ParseError", r.in, err)
			continue
		}
		if pe.Pos != r.pos || pe.Input != r.in {
			t.Errorf("Parse(%q) at %d (%s), want position %d", r.in, pe.Pos, pe.Msg, r.pos)
		}
	}
}

func TestString_CanonicalRoundTrip(t *testing.T) {
	c := MustParse(hexWarning)
	s := c.String()
	if s != "oklch(79.52% 0.1617 86.05)" {
		t.Fatalf("String() = %s", s)
	}
	if again := MustParse(s).String(); again != s {
		t.Fatalf("not idempotent: %s → %s", s, again)
	}
	if got := OKLCH(0.5, 0, 0).WithAlpha(0.25).String(); got != "oklch(50% 0 0 / 0.25)" {
		t.Fatalf("translucent String() = %s", got)
	}
}

func TestFormats(t *testing.T) {
	c := MustParse(hexWarning)
	for got, want := range map[string]string{
		c.RGBString():   "rgb(234 179 8)",
		c.HSLString():   "hsl(45.4 93.39% 47.45%)",
		c.OKLabString(): "oklab(79.52% 0.0111 0.1613)",
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestHSV_RoundTrip(t *testing.T) {
	for name, rgb := range Named {
		c := FromSRGB(float64(rgb[0])/255, float64(rgb[1])/255, float64(rgb[2])/255)
		if got := FromHSV(c.HSV()).Hex(); got != c.Hex() {
			t.Errorf("%s: HSV round trip %s → %s", name, c.Hex(), got)
		}
		if got := FromHSL(c.HSL()).Hex(); got != c.Hex() {
			t.Errorf("%s: HSL round trip %s → %s", name, c.Hex(), got)
		}
	}
}

func TestFromOKLab_AchromaticEdge(t *testing.T) {
	if c := FromOKLab(0.5, Achromatic, 0); c.H != 0 || c.C != Achromatic {
		t.Errorf("at Achromatic: %+v", c)
	}
	if c := FromOKLab(0.5, 0, Achromatic*1.01); c.H != 90 {
		t.Errorf("just above Achromatic: hue %v, want 90", c.H)
	}
}

func TestZeroValueIsOpaqueBlack(t *testing.T) {
	if got := (Color{}).Hex(); got != "#000000" {
		t.Fatalf("zero Color = %s", got)
	}
}

func TestSRGB_RoundTripEveryByte(t *testing.T) {
	for v := range 256 {
		x := float64(v) / 255
		r, g, b := FromSRGB(x, 1-x, x/2).SRGB()
		if !near(r, x, 1e-12) || !near(g, 1-x, 1e-12) || !near(b, x/2, 1e-12) {
			t.Errorf("byte %d: %v %v %v", v, r, g, b)
		}
	}
	if got := MustParse("hsl(120 100% 25%)").Hex(); got != "#008000" {
		t.Errorf("hsl(120 100%% 25%%) = %s, CSS rounds 127.5 to #008000", got)
	}
}

func TestParseError_Error(t *testing.T) {
	_, err := Parse("#12g")
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("got %v, want *ParseError", err)
	}
	if got := pe.Error(); got != `invalid colour "#12g" at position 4: 'g' is not a hex digit` {
		t.Errorf("Error() = %q", got)
	}
}

func TestMustParse_PanicsOnInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustParse accepted an invalid colour")
		}
	}()
	MustParse("not-a-colour")
}

func TestParseSpace(t *testing.T) {
	for _, sp := range []Space{SpaceSRGB, SpaceOKLab, SpaceOKLCH} {
		if got, err := ParseSpace(string(sp)); err != nil || got != sp {
			t.Errorf("ParseSpace(%q) = %q, %v", sp, got, err)
		}
	}
	if _, err := ParseSpace("hsl"); err == nil {
		t.Error("ParseSpace accepted hsl")
	}
}

func TestMix_TransparentAndAchromaticHue(t *testing.T) {
	transparent := MustParse("transparent")
	for _, sp := range []Space{SpaceSRGB, SpaceOKLab, SpaceOKLCH} {
		got, err := Mix(transparent, transparent, 0.5, sp)
		if err != nil || got.Alpha() != 0 {
			t.Errorf("transparent mix in %s = %v, %v", sp, got, err)
		}
	}
	grey, red := MustParse("oklch(50% 0 0)"), MustParse("oklch(62.8% 0.2577 29.23)")
	for _, tc := range []struct {
		a, b Color
		want float64
	}{
		{grey, grey, 0},
		{grey, red, red.H},
		{red, grey, red.H},
	} {
		got, err := Mix(tc.a, tc.b, 0.5, SpaceOKLCH)
		if err != nil || math.Abs(got.H-tc.want) > 1e-9 {
			t.Errorf("Mix(%v, %v) hue = %v, want %v (%v)", tc.a, tc.b, got.H, tc.want, err)
		}
	}
}

func TestFromXYY_ZeroYIsBlack(t *testing.T) {
	if got := FromXYY(0.3, 0, 0.5); got != (Color{}) {
		t.Errorf("FromXYY(0.3, 0, 0.5) = %v, want black", got)
	}
}

func TestFromHSL_NegativeHueWraps(t *testing.T) {
	if got, want := FromHSL(-30, 1, 0.5).Hex(), FromHSL(330, 1, 0.5).Hex(); got != want {
		t.Errorf("FromHSL(-30) = %s, want %s", got, want)
	}
}
