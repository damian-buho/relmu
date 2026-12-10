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

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/palette"
	"kiota.ch/damian-buho/relmu/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/rules"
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
	if p.Name != "Seed eab308" || len(p.Variants) != 2 || p.Variants[0].Key != palette.KindDark || p.Variants[1].Key != palette.KindLight {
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
	s, err := Seed(img)
	if err != nil {
		t.Fatal(err)
	}
	if s.H < 240 || s.H > 290 {
		t.Errorf("seed %s hue %.1f, want blue", s.Hex(), s.H)
	}
	again, _ := Seed(img)
	if again != s {
		t.Errorf("seed not deterministic: %s then %s", s.Hex(), again.Hex())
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
	if s, err := Seed(wall); err != nil || s.Hex() != "#d96a2b" {
		t.Errorf("wallpaper seed %s %v, want its ember #d96a2b, never a blend of its black and white", s.Hex(), err)
	}
	if _, err := Seed(image.NewRGBA(image.Rect(0, 0, 4, 4))); err == nil {
		t.Error("transparent image gave a seed")
	}
	if _, err := Seed(image.NewRGBA(image.Rect(0, 0, 0, 0))); err == nil {
		t.Error("empty image gave a seed")
	}
}
