// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package generate makes a tagged palette from a seed colour or an image through Material’s dynamic colour schemes.
package generate

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/Nadim147c/material/v3"
	mcolor "github.com/Nadim147c/material/v3/color"
	"github.com/Nadim147c/material/v3/dynamic"
	"github.com/Nadim147c/material/v3/quantizer"
	"github.com/Nadim147c/material/v3/score"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/names"
	"kiota.ch/damian-buho/relmu/gamut"
)

// DefaultStyle is the Material scheme variant Android uses by default.
const DefaultStyle = "tonal-spot"

// sampleSide bounds the pixels an image seed reads to sampleSide² on a regular grid, as Material does.
const sampleSide = 128

// seedColours is how many clusters the quantizer keeps before scoring, as Material does.
const seedColours = 128

// Options shape a generated palette.
type Options struct {
	Name, Description string
	// Style is a Material scheme variant: tonal-spot, vibrant, expressive, neutral, fidelity, content, monochrome, rainbow, fruit-salad.
	Style string
	// Chroma is a preset scaling the tones’ chroma, so every generated hue: subtle, muted, normal, vibrant, industrial.
	Chroma string
	// Names are FromColors’ colour names, by index; an empty one, or one equal to a tag, falls back to `<hue|grey>-<L%>`.
	Names []string
	// Engine is the vocabulary and rule packs whose tiers and status gates the status colours must pass.
	Engine palette.Options
}

// statusHues are the success hues tried, green to teal: teal keeps a blue share red-green deficiencies still see.
var statusHues = []float64{145, 160, 175, 190}

// warningHue is the OKLCH hue of the generated warning colour.
const warningHue = 85

// lightnessGrid is how finely the status search steps lightness.
const lightnessGrid = 40

// role maps one Material scheme role to the relmu tags it serves.
type role struct {
	tag  string
	pick func(c *material.Colors) mcolor.ARGB
}

var roles = []role{
	{"bg", func(c *material.Colors) mcolor.ARGB { return c.Surface }},
	{"bg-panel", func(c *material.Colors) mcolor.ARGB { return c.SurfaceContainerLow }},
	{"bg-element", func(c *material.Colors) mcolor.ARGB { return c.SurfaceContainer }},
	{"bg-line", func(c *material.Colors) mcolor.ARGB { return c.SurfaceContainerHigh }},
	{"bg-selection", func(c *material.Colors) mcolor.ARGB { return c.SurfaceContainerHighest }},
	{"fg", func(c *material.Colors) mcolor.ARGB { return c.OnSurface }},
	{"fg-muted", func(c *material.Colors) mcolor.ARGB { return c.OnSurfaceVariant }},
	{"fg-faint", func(c *material.Colors) mcolor.ARGB { return c.Outline }},
	{"border", func(c *material.Colors) mcolor.ARGB { return c.OutlineVariant }},
	{"accent", func(c *material.Colors) mcolor.ARGB { return c.Primary }},
	{"error", func(c *material.Colors) mcolor.ARGB { return c.Error }},
}

// DefaultChroma keeps the scheme’s own chroma.
const DefaultChroma = "normal"

// chromaPresets scale the tones’ chroma; the solver still holds every tier, since it moves lightness only.
var chromaPresets = []struct {
	name   string
	factor float64
}{{"industrial", 0.15}, {"subtle", 0.4}, {"muted", 0.7}, {DefaultChroma, 1}, {"vibrant", 1.4}}

// ChromaPresets lists the presets Options.Chroma takes, least chroma first.
func ChromaPresets() []string {
	out := make([]string, 0, len(chromaPresets))
	for _, c := range chromaPresets {
		out = append(out, c.name)
	}
	return out
}

func chromaFactor(name string) (float64, error) {
	if name == "" {
		name = DefaultChroma
	}
	for _, c := range chromaPresets {
		if c.name == name {
			return c.factor, nil
		}
	}
	return 0, fmt.Errorf("chroma %q is not one of %s", name, strings.Join(ChromaPresets(), ", "))
}

// Styles lists the Material scheme variants Options.Style takes.
func Styles() []string {
	var out []string
	for _, v := range dynamic.VariantValues() {
		out = append(out, kebab(v.String()))
	}
	return out
}

// kebab turns Material’s variant names (tonal_spot, fruit_salad) into tonal-spot, fruit-salad.
func kebab(s string) string { return strings.ReplaceAll(s, "_", "-") }

func style(name string) (dynamic.Variant, error) {
	if name == "" {
		name = DefaultStyle
	}
	for _, v := range dynamic.VariantValues() {
		if kebab(v.String()) == name {
			return v, nil
		}
	}
	return 0, fmt.Errorf("style %q is not one of %s", name, strings.Join(Styles(), ", "))
}

// Seed is the colour Material’s scorer picks from an image, and where in the image its pixels sit.
type Seed struct {
	Color color.Color
	// Region is the 3×3 cell holding the mean position of the seed’s pixels: top-left … center … bottom-right.
	Region string
}

// regions names the 3×3 cells of an image, row by row.
var regions = [3][3]string{{"top-left", "top", "top-right"}, {"left", "center", "right"}, {"bottom-left", "bottom", "bottom-right"}}

// FromImage seeds from an image: Wu clusters over a sampled grid, each pixel counted towards its nearest cluster in
// OKLab, then Material’s scorer; the region is where the winning cluster’s pixels sit on average.
func FromImage(img image.Image) (Seed, error) {
	b := img.Bounds()
	if b.Empty() {
		return Seed{}, errors.New("the image has no pixels")
	}
	stepX, stepY := max(1, b.Dx()/sampleSide), max(1, b.Dy()/sampleSide)
	var pixels []mcolor.ARGB
	var at []image.Point
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			if p := mcolor.ARGBFromInterface(img.At(x, y)); p.Alpha() == 0xff {
				pixels, at = append(pixels, p), append(at, image.Pt(x-b.Min.X, y-b.Min.Y))
			}
		}
	}
	if len(pixels) == 0 {
		return Seed{}, errors.New("the image has no opaque pixels")
	}
	centres := quantizer.QuantizeWu(pixels, seedColours)
	labs := make([][3]float64, len(centres))
	for i, c := range centres {
		labs[i] = oklab(fromARGB(c))
	}
	population := map[mcolor.ARGB]int{}
	owner := make([]mcolor.ARGB, len(pixels))
	for i, p := range pixels {
		owner[i] = centres[nearest(labs, oklab(fromARGB(p)))]
		population[owner[i]]++
	}
	win := score.Score(population, score.WithFilter())[0]
	var sx, sy, n int
	for i, o := range owner {
		if o == win {
			sx, sy, n = sx+at[i].X, sy+at[i].Y, n+1
		}
	}
	seed := Seed{Color: fromARGB(win)}
	if n > 0 {
		seed.Region = regions[min(2, 3*sy/n/b.Dy())][min(2, 3*sx/n/b.Dx())]
	}
	return seed, nil
}

// nearest is the index of the centre closest to x in OKLab.
func nearest(centres [][3]float64, x [3]float64) int {
	best, dist := 0, math.Inf(1)
	for i, c := range centres {
		if d := (c[0]-x[0])*(c[0]-x[0]) + (c[1]-x[1])*(c[1]-x[1]) + (c[2]-x[2])*(c[2]-x[2]); d < dist {
			best, dist = i, d
		}
	}
	return best
}

func oklab(c color.Color) [3]float64 {
	l, a, b := c.OKLab()
	return [3]float64{l, a, b}
}

// FromColor builds a dark and a light variant from one seed colour; the tones keep the seed’s character.
func FromColor(seed color.Color, opt Options) (*palette.Palette, error) {
	v, err := style(opt.Style)
	if err != nil {
		return nil, err
	}
	factor, err := chromaFactor(opt.Chroma)
	if err != nil {
		return nil, err
	}
	toneOf := func(c mcolor.ARGB) string {
		if factor == 1 {
			return fromARGB(c).Hex()
		}
		x := fromARGB(c)
		return gamut.ClipChroma(color.OKLCH(x.L, x.C*factor, x.H)).String()
	}
	name := opt.Name
	if name == "" {
		name = DefaultName(seed)
	}
	p := &palette.Palette{Version: 1, Name: name, Description: opt.Description}
	p.Colors = append(p.Colors, palette.Entry[string]{Key: "seed", Value: seed.Hex()})
	src := mcolor.ARGBFromRGB(seed.RGB255())
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		mc, err := material.Generate(material.FromARGB([]mcolor.ARGB{src}), material.WithDark(kind == palette.KindDark), material.WithVariant(v))
		if err != nil {
			return nil, fmt.Errorf("%s variant: %w", kind, err)
		}
		normal, bright := mc.Primary, mc.PrimaryFixed
		if kind == palette.KindLight {
			bright = mc.OnPrimaryFixedVariant
		}
		p.Colors = append(p.Colors,
			palette.Entry[string]{Key: "tone-" + kind, Value: toneOf(normal)},
			palette.Entry[string]{Key: "tone-bright-" + kind, Value: toneOf(bright)})
		spec := palette.VariantSpec{Kind: kind, Tone: palette.Tone{Normal: "tone-" + kind, Bright: "tone-bright-" + kind}}
		for _, r := range roles {
			spec.Colors = append(spec.Colors, palette.Entry[palette.ColorSpec]{Key: r.tag, Value: palette.ColorSpec{Value: fromARGB(r.pick(mc)).Hex()}})
		}
		p.Variants = append(p.Variants, palette.Entry[palette.VariantSpec]{Key: kind, Value: spec})
	}
	slices.SortStableFunc(p.Colors[1:], func(a, b palette.Entry[string]) int { return strings.Compare(a.Key, b.Key) })
	if err := statusApart(p, opt.Engine); err != nil {
		return nil, err
	}
	return p, nil
}

// statusApart serves warning and success (diff-added) per variant at the lightness and hue nearest the tone that meet
// their tiers and keep every status pair apart under the rule packs’ status gates; error serves diff-removed.
func statusApart(p *palette.Palette, engine palette.Options) error {
	th, err := palette.Resolve(p, engine)
	if err != nil {
		return err
	}
	gates := engine.Rules.Gates(rules.AppliesStatus)
	apart := func(a, b color.Color) bool {
		for _, g := range gates {
			if ok, _, err := g.Eval(a, b, nil); err != nil || (!ok && g.Level != rules.Soft) {
				return false
			}
		}
		return true
	}
	for i, v := range th.Variants {
		bg, _ := v.Background()
		errc, err := v.Pick("error")
		if err != nil {
			return err
		}
		tone, _ := p.Colors.Get(p.Variants[i].Value.Tone.Normal)
		sc := color.MustParse(tone)
		legible := func(tag string, c color.Color) bool {
			ok, err := v.Meets(c, bg, v.Tier(tag))
			return v.Tier(tag) == "" || (err == nil && ok)
		}
		type cand struct {
			c    color.Color
			cost float64
		}
		var warns, succs []cand
		for k := 1; k < lightnessGrid; k++ {
			l := float64(k) / lightnessGrid
			if w := gamut.ClipChroma(color.OKLCH(l, sc.C, warningHue)); legible("warning", w) && apart(errc, w) {
				warns = append(warns, cand{w, math.Abs(l - sc.L)})
			}
			for j, h := range statusHues {
				if g := gamut.ClipChroma(color.OKLCH(l, sc.C, h)); legible("success", g) && apart(errc, g) {
					succs = append(succs, cand{g, math.Abs(l-sc.L) + float64(j)/lightnessGrid})
				}
			}
		}
		byCost := func(a, b cand) int { return cmp.Compare(a.cost, b.cost) }
		slices.SortStableFunc(warns, byCost)
		slices.SortStableFunc(succs, byCost)
		best, cost := [2]color.Color{}, math.Inf(1)
		for _, w := range warns {
			for _, g := range succs {
				if w.cost+g.cost >= cost {
					break
				}
				if apart(w.c, g.c) {
					best, cost = [2]color.Color{w.c, g.c}, w.cost+g.cost
					break
				}
			}
		}
		if math.IsInf(cost, 1) {
			continue
		}
		spec := &p.Variants[i].Value
		for k, e := range spec.Colors {
			if e.Key == "error" {
				spec.Colors[k].Value.Serves = []string{"diff-removed"}
			}
		}
		spec.Colors = append(spec.Colors,
			palette.Entry[palette.ColorSpec]{Key: "warning", Value: palette.ColorSpec{Value: best[0].String()}},
			palette.Entry[palette.ColorSpec]{Key: "success", Value: palette.ColorSpec{Value: best[1].String(), Serves: []string{"diff-added"}}})
	}
	return nil
}

func fromARGB(c mcolor.ARGB) color.Color {
	return color.MustParse(fmt.Sprintf("#%02x%02x%02x", c.Red(), c.Green(), c.Blue()))
}

// DefaultName is a palette name for a colour: its nearest xkcd colour name in title case, else its hex digits.
func DefaultName(c color.Color) string {
	set, ok := names.Find(names.Builtin(), "xkcd")
	if !ok {
		return "Palette " + strings.TrimPrefix(c.Hex(), "#")
	}
	words := strings.Fields(set.Nearest(c).Name)
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
