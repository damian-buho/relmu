// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package recolor

import (
	"image"
	stdcolor "image/color"
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

var two = []color.Color{color.MustParse("#d96a2b"), color.MustParse("#2040c0")}

func TestNew_Errors(t *testing.T) {
	for name, err := range map[string]error{
		"no colours":     func() error { _, err := New(nil, Gaussian, 0, false); return err }(),
		"unknown method": func() error { _, err := New(two, "blur", 0, false); return err }(),
		"negative sigma": func() error { _, err := New(two, Gaussian, -0.01, false); return err }(),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if m, err := New(two, Gaussian, 0, false); err != nil || m.Sigma != DefaultSigma {
		t.Errorf("zero sigma: %v %v", m, err)
	}
}

// Nearest returns a palette colour exactly; a colour just past the midpoint goes to the other side.
func TestMap_Nearest(t *testing.T) {
	m, err := New(two, Nearest, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range two {
		if got := m.Map(c).Hex(); got != c.Hex() {
			t.Errorf("%s maps to %s", c.Hex(), got)
		}
	}
	la, aa, ba := two[0].OKLab()
	lb, ab, bb := two[1].OKLab()
	at := func(f float64) color.Color {
		return color.FromOKLab(la+(lb-la)*f, aa+(ab-aa)*f, ba+(bb-ba)*f)
	}
	if got := m.Map(at(0.499)).Hex(); got != two[0].Hex() {
		t.Errorf("0.499 of the way maps to %s", got)
	}
	if got := m.Map(at(0.501)).Hex(); got != two[1].Hex() {
		t.Errorf("0.501 of the way maps to %s", got)
	}
}

// Gaussian over one colour is that colour; with a sigma so small every weight underflows, it falls back to the nearest.
func TestMap_Gaussian(t *testing.T) {
	one, err := New(two[:1], Gaussian, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := one.Map(color.MustParse("#00ff00")).Hex(); got != two[0].Hex() {
		t.Errorf("single colour maps to %s", got)
	}
	tiny, err := New(two, Gaussian, 1e-9, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := tiny.Map(color.MustParse("#ff0000")).Hex(); got != two[0].Hex() {
		t.Errorf("underflow maps red to %s, want the nearest %s", got, two[0].Hex())
	}
	wide, err := New(two, Gaussian, 10, false)
	if err != nil {
		t.Fatal(err)
	}
	mid, _ := color.Mix(two[0], two[1], 0.5, color.SpaceOKLab)
	if got := wide.Map(color.MustParse("#808080")); math.Abs(got.L-mid.L) > 0.01 {
		t.Errorf("a very wide sigma gives %s, near the plain mean %s", got.Hex(), mid.Hex())
	}
}

func TestMap_KeepLightness(t *testing.T) {
	m, err := New(two, Gaussian, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"#101010", "#808080", "#f0f0f0", "#ffcc00"} {
		in := color.MustParse(s)
		if got := m.Map(in); math.Abs(got.L-in.L) > 1e-9 {
			t.Errorf("%s: L %.4f, kept %.4f", s, got.L, in.L)
		}
	}
}

// The recoloured image starts at 0,0 and keeps each pixel’s alpha.
func TestImage_KeepsAlphaAndBounds(t *testing.T) {
	m, err := New(two, Nearest, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	src := image.NewNRGBA(image.Rect(5, 5, 7, 6))
	src.SetNRGBA(5, 5, stdcolor.NRGBA{R: 0xff, A: 0x80})
	src.SetNRGBA(6, 5, stdcolor.NRGBA{B: 0xff, A: 0xff})
	out := m.Image(src)
	if out.Bounds() != image.Rect(0, 0, 2, 1) {
		t.Fatalf("bounds %v", out.Bounds())
	}
	if p := out.NRGBAAt(0, 0); p.A != 0x80 || p != (stdcolor.NRGBA{R: 0xd9, G: 0x6a, B: 0x2b, A: 0x80}) {
		t.Errorf("red pixel %v", p)
	}
	if p := out.NRGBAAt(1, 0); p != (stdcolor.NRGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff}) {
		t.Errorf("blue pixel %v", p)
	}
}

func TestCheckLevel(t *testing.T) {
	for level, ok := range map[int]bool{MinLevel - 1: false, MinLevel: true, MaxLevel: true, MaxLevel + 1: false} {
		if err := CheckLevel(level); (err == nil) != ok {
			t.Errorf("level %d: %v", level, err)
		}
	}
}

// A nearest mapper over every level-2 step is the identity CLUT: red fastest, then green, then blue.
func TestHald_IdentityLayout(t *testing.T) {
	var steps []color.Color
	for b := range 4 {
		for g := range 4 {
			for r := range 4 {
				steps = append(steps, rgb255(uint8(r*85), uint8(g*85), uint8(b*85)))
			}
		}
	}
	m, err := New(steps, Nearest, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	img, err := m.Hald(2)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != image.Rect(0, 0, 8, 8) {
		t.Fatalf("bounds %v", img.Bounds())
	}
	for i := range 64 {
		want := stdcolor.NRGBA{R: uint8(i % 4 * 85), G: uint8(i / 4 % 4 * 85), B: uint8(i / 16 * 85), A: 0xff}
		if got := img.NRGBAAt(i%8, i/8); got != want {
			t.Errorf("entry %d = %v, want %v", i, got, want)
		}
	}
	if _, err := m.Hald(1); err == nil {
		t.Error("level 1 rendered")
	}
}
