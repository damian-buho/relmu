// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package wallpaper draws a palette as an SVG wallpaper, one per variant, the same picture for the same palette.
package wallpaper

import (
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
	"kiota.ch/damian-buho/relmu/template"
)

const formatName = "wallpaper"

// Styles lists the pictures, the default first.
var Styles = []string{"ridges", "bands"}

// hues are the vocabulary hue names, in wheel order.
var hues = []string{"red", "orange", "yellow", "green", "teal", "cyan", "blue", "indigo", "purple", "magenta", "pink"}

// maxSide bounds width and height, so an option typo cannot ask for a gigapixel file.
const maxSide = 16384

// Exporter writes `<slug>-<variant>-wallpaper.svg` per variant.
type Exporter struct {
	Width, Height int
	Style         string
}

// Name is the format name.
func (Exporter) Name() string { return formatName }

// Configure takes `width` and `height` (pixels, 1…16384) and `style` (one of Styles).
func (e Exporter) Configure(options map[string]string) (format.Exporter, error) {
	for _, k := range slices.Sorted(maps.Keys(options)) {
		v := strings.TrimSpace(options[k])
		switch k {
		case "width", "height":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > maxSide {
				return nil, fmt.Errorf("%s: %s %q, expected a whole number 1…%d", formatName, k, v, maxSide)
			}
			if k == "width" {
				e.Width = n
			} else {
				e.Height = n
			}
		case "style":
			if !slices.Contains(Styles, v) {
				return nil, fmt.Errorf("%s: unknown style %q (known: %s)", formatName, v, strings.Join(Styles, ", "))
			}
			e.Style = v
		default:
			return nil, fmt.Errorf("%s: unknown option %q (known: height, style, width)", formatName, k)
		}
	}
	return e, nil
}

// Export draws one wallpaper per variant.
func (e Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	w, h, style := e.Width, e.Height, e.Style
	if w == 0 {
		w = 3840
	}
	if h == 0 {
		h = 2160
	}
	if style == "" {
		style = Styles[0]
	}
	out := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		seed := fnv.New64a()
		_, _ = seed.Write([]byte(t.Name + "\x00" + v.Name))
		d := &drawing{w: float64(w), h: float64(h), p: p, seed: seed.Sum64()}
		switch style {
		case "bands":
			d.bands()
		default:
			d.ridges()
		}
		if p.Err != nil {
			return nil, p.Err
		}
		if d.err != nil {
			return nil, d.err
		}
		var b strings.Builder
		fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", w, h, w, h)
		fmt.Fprintf(&b, "<title>%s %s</title>\n", escape(t.Name), escape(v.Name))
		b.WriteString(d.body.String())
		b.WriteString("</svg>\n")
		out[template.Slug(t.Name)+"-"+template.Slug(v.Name)+"-wallpaper.svg"] = []byte(b.String())
	}
	return out, nil
}

type drawing struct {
	w, h float64
	p    *format.Picker
	seed uint64
	body strings.Builder
	err  error
}

// rand is a deterministic 0…1 from the seed and a counter (SplitMix64).
func (d *drawing) rand() float64 {
	d.seed += 0x9e3779b97f4a7c15
	z := d.seed
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return float64((z^(z>>31))>>11) / (1 << 53)
}

// mix is b’s share p over a in OKLab, keeping the first error.
func (d *drawing) mix(a, b color.Color, p float64) color.Color {
	c, err := color.Mix(a, b, p, color.SpaceOKLab)
	if err != nil && d.err == nil {
		d.err = err
	}
	return c
}

// ridges: a sky from bg, the accent as a low sun, six hills from far and faint to near and full.
func (d *drawing) ridges() {
	bg := d.p.Pick("bg")
	sky := d.mix(bg, d.p.Pick("blue"), 0.18)
	fmt.Fprintf(&d.body, "<defs><linearGradient id=\"sky\" x1=\"0\" y1=\"0\" x2=\"0\" y2=\"1\"><stop offset=\"0\" stop-color=\"%s\"/><stop offset=\"1\" stop-color=\"%s\"/></linearGradient></defs>\n", bg.Hex(), sky.Hex())
	fmt.Fprintf(&d.body, "<rect width=\"%s\" height=\"%s\" fill=\"url(#sky)\"/>\n", num(d.w), num(d.h))
	sx, sy, sr := d.w*(0.25+0.5*d.rand()), d.h*(0.3+0.15*d.rand()), d.h*0.09
	accent := d.p.Pick("accent")
	fmt.Fprintf(&d.body, "<circle cx=\"%s\" cy=\"%s\" r=\"%s\" fill=\"%s\" opacity=\"0.25\"/>\n", num(sx), num(sy), num(sr*1.6), accent.Hex())
	fmt.Fprintf(&d.body, "<circle cx=\"%s\" cy=\"%s\" r=\"%s\" fill=\"%s\"/>\n", num(sx), num(sy), num(sr), accent.Hex())
	start := int(d.rand() * float64(len(hues)))
	const layers, steps = 6, 240
	for i := range layers {
		hue := d.p.Pick(hues[(start+i*2)%len(hues)])
		fill := d.mix(bg, hue, 0.2+0.6*float64(i)/(layers-1))
		base := d.h * (0.5 + 0.08*float64(i))
		amp := d.h * (0.07 - 0.008*float64(i))
		f1, f2, p1, p2 := 1+3*d.rand(), 4+6*d.rand(), 2*math.Pi*d.rand(), 2*math.Pi*d.rand()
		var path strings.Builder
		fmt.Fprintf(&path, "M0 %s", num(d.h))
		for s := 0; s <= steps; s++ {
			x := d.w * float64(s) / steps
			u := 2 * math.Pi * float64(s) / steps
			y := base - amp*(math.Sin(f1*u+p1)*0.7+math.Sin(f2*u+p2)*0.3)
			fmt.Fprintf(&path, " L%s %s", num(x), num(y))
		}
		fmt.Fprintf(&path, " L%s %s Z", num(d.w), num(d.h))
		fmt.Fprintf(&d.body, "<path d=\"%s\" fill=\"%s\"/>\n", path.String(), fill.Hex())
	}
}

// bands: every hue as a vertical band, normal above and bright below, on a bg frame.
func (d *drawing) bands() {
	bg := d.p.Pick("bg")
	fmt.Fprintf(&d.body, "<rect width=\"%s\" height=\"%s\" fill=\"%s\"/>\n", num(d.w), num(d.h), bg.Hex())
	margin := d.h * 0.08
	bw := (d.w - 2*margin) / float64(len(hues))
	half := (d.h - 2*margin) / 2
	for i, name := range hues {
		x := margin + bw*float64(i)
		for j, tag := range []string{name, "bright-" + name} {
			fmt.Fprintf(&d.body, "<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" fill=\"%s\" shape-rendering=\"crispEdges\"/>\n",
				num(x), num(margin+half*float64(j)), num(bw), num(half), d.p.Pick(tag).Hex())
		}
	}
}

// num prints a coordinate with one decimal, locale-free, no trailing zero.
func num(f float64) string { return strconv.FormatFloat(math.Round(f*10)/10, 'f', -1, 64) }

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
