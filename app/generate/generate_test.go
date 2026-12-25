// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package generate

import (
	"bytes"
	"image"
	stdcolor "image/color"
	"image/png"
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

// engine is the embedded vocabulary and rule packs.
func engine(t *testing.T) palette.Options {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	return palette.Options{Vocabulary: vocab, Rules: rs}
}

// resolve builds the palette with the embedded vocabulary and rule packs and returns its report.
func resolve(t *testing.T, p *palette.Palette) *palette.Report {
	t.Helper()
	var buf bytes.Buffer
	if err := yaml.NewEncoder(&buf).Encode(p); err != nil {
		t.Fatal(err)
	}
	back, err := palette.Parse(buf.Bytes(), "generated")
	if err != nil {
		t.Fatalf("generated palette does not parse back: %v\n%s", err, buf.String())
	}
	th, err := palette.Resolve(back, engine(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := th.PickAll(); err != nil {
		t.Fatal(err)
	}
	r, err := th.Report()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Every style on one seed, and seeds from black and white to the sRGB primaries on the default style, build with no
// tag or pair below its tier and every status pair apart.
func TestFromColor_PassesTheGate(t *testing.T) {
	type run struct{ seed, style string }
	var runs []run
	for _, st := range Styles() {
		runs = append(runs, run{"#eab308", st})
	}
	for _, seed := range []string{"#808080", "#0000ff", "#ff0000", "#00ff00", "#000000", "#ffffff"} {
		runs = append(runs, run{seed, DefaultStyle})
	}
	for _, r := range runs {
		p, err := FromColor(color.MustParse(r.seed), Options{Style: r.style, Engine: engine(t)})
		if err != nil {
			t.Fatal(err)
		}
		if rep := resolve(t, p); rep.Failures != 0 {
			t.Errorf("%s %s: %d failures", r.seed, r.style, rep.Failures)
		}
	}
}

func TestFromColor_Shape(t *testing.T) {
	p, err := FromColor(color.MustParse("#eab308"), Options{Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Golden Rod" || len(p.Variants) != 2 || p.Variants[0].Key != palette.KindDark || p.Variants[1].Key != palette.KindLight {
		t.Errorf("%+v", p)
	}
	if v, _ := p.Colors.Get("seed"); v != "#eab308" {
		t.Errorf("seed %q", v)
	}
	dark := p.Variants[0].Value
	bg, _ := dark.Colors.Get("bg")
	fg, _ := dark.Colors.Get("fg")
	if color.MustParse(bg.Value).L >= color.MustParse(fg.Value).L {
		t.Errorf("dark bg %s not darker than fg %s", bg.Value, fg.Value)
	}
	if _, err := FromColor(color.MustParse("#eab308"), Options{Style: "loud", Engine: engine(t)}); err == nil || !strings.Contains(err.Error(), "tonal-spot") {
		t.Errorf("unknown style: %v", err)
	}
}

// An image three quarters blue seeds a blue palette; a fully transparent image has no seed.
func TestSeed(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 200))
	for y := range 200 {
		for x := range 300 {
			c := stdcolor.RGBA{0x1e, 0x40, 0xc8, 0xff}
			if x < 75 {
				c = stdcolor.RGBA{0xd0, 0x30, 0x20, 0xff}
			}
			img.Set(x, y, c)
		}
	}
	seed, err := FromImage(img)
	if err != nil {
		t.Fatal(err)
	}
	s := seed.Color
	if s.H < 240 || s.H > 290 {
		t.Errorf("seed %s hue %.1f, want blue", s.Hex(), s.H)
	}
	if again, _ := FromImage(img); again != seed {
		t.Errorf("seed not deterministic: %v then %v", seed, again)
	}
	f, err := os.Open("../testdata/wallpaper.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	wall, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := FromImage(wall); err != nil || s.Color.Hex() != "#d96a2b" || s.Region != "center" {
		t.Errorf("wallpaper seed %s %s %v, want its ember #d96a2b at center, never a blend of its black and white", s.Color.Hex(), s.Region, err)
	}
	if _, err := FromImage(image.NewRGBA(image.Rect(0, 0, 4, 4))); err == nil {
		t.Error("transparent image gave a seed")
	}
	if _, err := FromImage(image.NewRGBA(image.Rect(0, 0, 0, 0))); err == nil {
		t.Error("empty image gave a seed")
	}
}

// A seed patch in each cell of a grey image is named by that cell, even when the image does not start at 0,0.
func TestFromImage_Region(t *testing.T) {
	for row, names := range regions {
		for col, want := range names {
			img := image.NewRGBA(image.Rect(10, 20, 10+90, 20+60))
			for y := 20; y < 80; y++ {
				for x := 10; x < 100; x++ {
					c := stdcolor.RGBA{0x80, 0x80, 0x80, 0xff}
					if (x-10)/30 == col && (y-20)/20 == row {
						c = stdcolor.RGBA{0xd9, 0x6a, 0x2b, 0xff}
					}
					img.Set(x, y, c)
				}
			}
			s, err := FromImage(img)
			if err != nil || s.Region != want || s.Color.Hex() != "#d96a2b" {
				t.Errorf("patch at %d,%d: %s %s %v, want %s", row, col, s.Color.Hex(), s.Region, err, want)
			}
		}
	}
}

// An image with no colourful pixel falls back to Material’s Google Blue, which sits nowhere in it.
func TestFromImage_GreyFallsBack(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			img.Set(x, y, stdcolor.RGBA{0x80, 0x80, 0x80, 0xff})
		}
	}
	if s, err := FromImage(img); err != nil || s.Color.Hex() != "#4285f4" || s.Region != "" {
		t.Errorf("%s %q %v", s.Color.Hex(), s.Region, err)
	}
}

// Every chroma preset still passes the gate, and more chroma per preset gives generated hues more chroma.
func TestFromColor_ChromaPresets(t *testing.T) {
	prev := -1.0
	for _, preset := range ChromaPresets() {
		p, err := FromColor(color.MustParse("#eab308"), Options{Chroma: preset, Engine: engine(t)})
		if err != nil {
			t.Fatal(err)
		}
		r := resolve(t, p)
		if r.Failures != 0 {
			t.Errorf("%s: %d failures", preset, r.Failures)
		}
		var c float64
		for _, tag := range r.Variants[0].Tags {
			if tag.Tag == "blue" {
				c = color.MustParse(tag.OKLCH).C
			}
		}
		if c <= prev {
			t.Errorf("%s: blue chroma %.4f not above the previous preset’s %.4f", preset, c, prev)
		}
		prev = c
	}
	if _, err := FromColor(color.MustParse("#eab308"), Options{Chroma: "loud", Engine: engine(t)}); err == nil || !strings.Contains(err.Error(), "vibrant") {
		t.Errorf("unknown preset: %v", err)
	}
}

func TestFromColor_StatusSearchFails(t *testing.T) {
	opt := engine(t)
	rs, err := rules.Compile(map[string]*rules.Pack{})
	if err != nil {
		t.Fatal(err)
	}
	opt.Rules = rs
	if _, err := FromColor(color.MustParse("#eab308"), Options{Engine: opt}); err == nil || !strings.Contains(err.Error(), "tier") {
		t.Errorf("status search without floors: %v", err)
	}
}
