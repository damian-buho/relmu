// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package passport

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/names"
)

func fit(t *testing.T, p Passport, space string) Fit {
	t.Helper()
	for _, f := range p.Gamut.Spaces {
		if f.Space == space {
			return f
		}
	}
	t.Fatalf("no fit for %s", space)
	return Fit{}
}

// sRGB red fits every space; Display P3 red leaves sRGB with a mapping and a distance, and stays in its own space.
func TestFor_Gamut(t *testing.T) {
	red := For(color.MustParse("#ff0000"), Options{})
	if red.Gamut.Smallest != "srgb" || !fit(t, red, "srgb").Inside {
		t.Errorf("sRGB red: %+v", red.Gamut)
	}
	p3 := For(color.MustParse("color(display-p3 1 0 0)"), Options{})
	f := fit(t, p3, "srgb")
	if f.Inside || f.Mapped == "" || f.DeltaE <= 0 || !fit(t, p3, "display-p3").Inside || p3.Gamut.Smallest == "srgb" {
		t.Errorf("P3 red: %+v", p3.Gamut)
	}
	if p3.Perception.Shown != f.Hex {
		t.Errorf("perception on %s, want the sRGB mapping %s", p3.Perception.Shown, f.Hex)
	}
}

// Green has a dominant wavelength, magenta only a complementary one, grey none; white’s CCT is D65’s.
func TestFor_Physical(t *testing.T) {
	green := For(color.MustParse("#00ff00"), Options{}).Physical
	if !green.Real || green.Wavelength == nil || green.Wavelength.Complementary || green.Wavelength.NM < 540 || green.Wavelength.NM > 560 {
		t.Errorf("green: %+v %+v", green, green.Wavelength)
	}
	if w := green.Wavelength; math.Abs(w.THz-299792.458/w.NM) > 0.01 {
		t.Errorf("green frequency %v THz at %v nm", w.THz, w.NM)
	}
	magenta := For(color.MustParse("#ff00ff"), Options{}).Physical
	if magenta.Wavelength == nil || !magenta.Wavelength.Complementary {
		t.Errorf("magenta: %+v", magenta.Wavelength)
	}
	grey := For(color.MustParse("#808080"), Options{}).Physical
	if grey.Wavelength != nil {
		t.Errorf("grey has wavelength %+v", grey.Wavelength)
	}
	white := For(color.MustParse("#ffffff"), Options{}).Physical
	if white.CCT == nil || math.Abs(white.CCT.Kelvin-6504) > 2 {
		t.Errorf("white CCT %+v", white.CCT)
	}
}

// Contrast on black and white, every simulation and each set’s nearest name come along.
func TestFor_PerceptionAndNames(t *testing.T) {
	v, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	xkcd, _ := names.Find(names.Builtin(), "xkcd")
	p := For(color.MustParse("#acc2d9"), Options{Sets: []*names.Set{xkcd}, Vocabulary: v})
	if p.Perception.OnWhite.WCAG <= 1 || p.Perception.OnBlack.WCAG <= 1 || len(p.Perception.Vision) != 3 {
		t.Errorf("perception %+v", p.Perception)
	}
	if p.Names.Hue != "blue" || p.Names.Wheel != "h255" || len(p.Names.Nearest) != 1 || p.Names.Nearest[0].Name != "cloudy blue" {
		t.Errorf("names %+v", p.Names)
	}
	if len(p.Notations) != len(color.Models) || p.Notations[0].Model != color.Models[0].Name {
		t.Errorf("notations %d", len(p.Notations))
	}
}
