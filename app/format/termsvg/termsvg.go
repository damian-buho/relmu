// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package termsvg draws a palette as a terminal window in SVG, replaying recorded ls and git sessions.
package termsvg

import (
	"embed"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

const formatName = "term-svg"

//go:embed scenes/*.ansi
var sceneFiles embed.FS

// Scenes lists the recorded sessions in drawing order.
var Scenes = []string{"ls", "git-status", "git-diff", "git-log", "colors"}

// ansiTags are the palette tags of SGR colours 0…15.
var ansiTags = [16]string{
	"ansi-black", "red", "green", "yellow", "blue", "magenta", "cyan", "ansi-white",
	"ansi-bright-black", "bright-red", "bright-green", "bright-yellow", "bright-blue", "bright-magenta", "bright-cyan", "ansi-bright-white",
}

// faint is how far SGR 2 moves a colour towards the background, as the Konsole exporter derives it.
const faint = 0.33

// Geometry in SVG user units: font size, cell, padding and title bar.
const (
	fontSize = 14.0
	cellW    = 8.4
	lineH    = 19.0
	pad      = 16.0
	barH     = 30.0
)

// Exporter writes `<slug>-<variant>.svg` per variant: a terminal window replaying the chosen scenes.
type Exporter struct {
	// Only lists the scenes to draw; nil draws every scene.
	Only []string
}

// Name is the format name.
func (Exporter) Name() string { return formatName }

// Configure takes the option `scenes`, a comma-separated list of Scenes.
func (e Exporter) Configure(options map[string]string) (format.Exporter, error) {
	for k, v := range options {
		if k != "scenes" {
			return nil, fmt.Errorf("%s: unknown option %q (known: scenes)", formatName, k)
		}
		e.Only = nil
		for s := range strings.SplitSeq(v, ",") {
			s = strings.TrimSpace(s)
			if !slices.Contains(Scenes, s) {
				return nil, fmt.Errorf("%s: unknown scene %q (known: %s)", formatName, s, strings.Join(Scenes, ", "))
			}
			e.Only = append(e.Only, s)
		}
	}
	return e, nil
}

// Export draws one SVG per variant.
func (e Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	scenes := e.Only
	if scenes == nil {
		scenes = Scenes
	}
	var session strings.Builder
	for _, s := range scenes {
		b, err := sceneFiles.ReadFile("scenes/" + s + ".ansi")
		if err != nil {
			return nil, err
		}
		session.Write(b)
	}
	lines := parse(session.String())
	out := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		svg := draw(t.Name, v, p, lines, scenes)
		if p.Err != nil {
			return nil, p.Err
		}
		out[template.Slug(t.Name)+"-"+template.Slug(v.Name)+".svg"] = svg
	}
	return out, nil
}

// ink is a colour as SGR names it: the default (kind 0), a palette index (1) or a literal colour (2).
type ink struct {
	kind  int
	index int
	c     color.Color
}

// pen is the SGR state a cell is drawn with.
type pen struct {
	fg, bg                                ink
	bold, dim, italic, underline, reverse bool
}

// run is text of one pen on one line, starting at column col.
type run struct {
	col  int
	text []rune
	pen  pen
}

// parse replays SGR escapes into runs per line; other escapes are dropped and tabs stop every 8 columns.
func parse(s string) [][]run {
	var lines [][]run
	var line []run
	var cur pen
	col := 0
	put := func(r rune) {
		if n := len(line); n > 0 && line[n-1].pen == cur && line[n-1].col+len(line[n-1].text) == col {
			line[n-1].text = append(line[n-1].text, r)
		} else {
			line = append(line, run{col: col, text: []rune{r}, pen: cur})
		}
		col++
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '\x1b' && i+1 < len(rs) && rs[i+1] == '[':
			j := i + 2
			for j < len(rs) && (rs[j] < 0x40 || rs[j] > 0x7e) {
				j++
			}
			if j < len(rs) && rs[j] == 'm' {
				cur = sgr(cur, string(rs[i+2:j]))
			}
			i = j
		case r == '\n':
			lines, line, col = append(lines, line), nil, 0
		case r == '\t':
			put(' ')
			for col%8 != 0 {
				put(' ')
			}
		case r == '\r':
		default:
			put(r)
		}
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}
	return lines
}

// sgr applies one Select Graphic Rendition parameter list to p.
func sgr(p pen, params string) pen {
	if params == "" {
		return pen{}
	}
	var n []int
	for f := range strings.SplitSeq(params, ";") {
		v, _ := strconv.Atoi(f)
		n = append(n, v)
	}
	for i := 0; i < len(n); i++ {
		switch v := n[i]; {
		case v == 0:
			p = pen{}
		case v == 1:
			p.bold = true
		case v == 2:
			p.dim = true
		case v == 3:
			p.italic = true
		case v == 4:
			p.underline = true
		case v == 7:
			p.reverse = true
		case v == 22:
			p.bold, p.dim = false, false
		case v == 23:
			p.italic = false
		case v == 24:
			p.underline = false
		case v == 27:
			p.reverse = false
		case v >= 30 && v <= 37:
			p.fg = ink{kind: 1, index: v - 30}
		case v >= 90 && v <= 97:
			p.fg = ink{kind: 1, index: v - 90 + 8}
		case v == 39:
			p.fg = ink{}
		case v >= 40 && v <= 47:
			p.bg = ink{kind: 1, index: v - 40}
		case v >= 100 && v <= 107:
			p.bg = ink{kind: 1, index: v - 100 + 8}
		case v == 49:
			p.bg = ink{}
		case (v == 38 || v == 48) && i+2 < len(n) && n[i+1] == 5:
			k := ink{kind: 1, index: n[i+2]}
			if k.index >= 16 {
				k = ink{kind: 2, c: color.XTerm(min(k.index, 255))}
			}
			if v == 38 {
				p.fg = k
			} else {
				p.bg = k
			}
			i += 2
		case (v == 38 || v == 48) && i+4 < len(n) && n[i+1] == 2:
			k := ink{kind: 2, c: color.FromSRGB(float64(n[i+2])/255, float64(n[i+3])/255, float64(n[i+4])/255)}
			if v == 38 {
				p.fg = k
			} else {
				p.bg = k
			}
			i += 4
		}
	}
	return p
}

// resolve is the colour of k, def standing for the default; dim moves it towards bg unless the palette serves `faint-<tag>`.
func resolve(v *palette.Variant, p *format.Picker, k ink, def string, dim bool) color.Color {
	tag := def
	switch k.kind {
	case 1:
		tag = ansiTags[k.index]
	case 2:
		if dim {
			m, _ := color.Mix(k.c, p.Pick("bg"), faint, color.SpaceSRGB)
			return m
		}
		return k.c
	}
	if !dim {
		return p.Pick(tag)
	}
	if v.Serves("faint-" + tag) {
		return p.Pick("faint-" + tag)
	}
	m, _ := color.Mix(p.Pick(tag), p.Pick("bg"), faint, color.SpaceSRGB)
	return m
}

var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace

func num(x float64) string { return color.Fixed(x, 2) }

// draw renders the window: chrome, background runs, then text runs.
func draw(name string, v *palette.Variant, p *format.Picker, lines [][]run, scenes []string) []byte {
	cols := 0
	for _, l := range lines {
		if n := len(l); n > 0 {
			cols = max(cols, l[n-1].col+len(l[n-1].text))
		}
	}
	w := 2*pad + float64(cols)*cellW
	h := barH + 2*pad + float64(len(lines))*lineH
	title := name + " · " + v.Name
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" role="img" aria-labelledby="title desc">`+"\n", num(w), num(h), num(w), num(h))
	fmt.Fprintf(&b, "<title id=\"title\">%s terminal</title>\n", escape(title))
	fmt.Fprintf(&b, "<desc id=\"desc\">%s, rendered in the %s palette (%s variant) by relmu.</desc>\n", escape(strings.Join(scenes, ", ")), escape(name), escape(v.Name))
	fmt.Fprintf(&b, "<rect width=\"%s\" height=\"%s\" rx=\"8\" fill=\"%s\" stroke=\"%s\"/>\n", num(w), num(h), p.Hex("bg"), p.Hex("border"))
	fmt.Fprintf(&b, "<path d=\"M0 8a8 8 0 0 1 8-8h%sa8 8 0 0 1 8 8v%sh-%sz\" fill=\"%s\"/>\n", num(w-16), num(barH-8), num(w), p.Hex("bg-panel"))
	for i, tag := range []string{"error", "warning", "success"} {
		fmt.Fprintf(&b, "<circle cx=\"%s\" cy=\"%s\" r=\"6\" fill=\"%s\"/>\n", num(pad+float64(i)*20), num(barH/2), p.Hex(tag))
	}
	fmt.Fprintf(&b, "<text x=\"%s\" y=\"%s\" text-anchor=\"middle\" font-family=\"system-ui, sans-serif\" font-size=\"13\" fill=\"%s\">%s</text>\n", num(w/2), num(barH/2+4.5), p.Hex("fg-muted"), escape(title))
	fmt.Fprintf(&b, "<g font-family=\"ui-monospace, SFMono-Regular, Menlo, Consolas, 'DejaVu Sans Mono', monospace\" font-size=\"%s\">\n", num(fontSize))
	for i, l := range lines {
		y := barH + pad + float64(i)*lineH
		for _, r := range l {
			fg, bg := resolve(v, p, r.pen.fg, "fg", r.pen.dim), color.Color{}
			hasBG := r.pen.bg.kind != 0 || r.pen.reverse
			if hasBG {
				bg = resolve(v, p, r.pen.bg, "bg", false)
			}
			if r.pen.reverse {
				fg, bg = bg, fg
			}
			x := pad + float64(r.col)*cellW
			if hasBG {
				fmt.Fprintf(&b, "<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" fill=\"%s\"/>\n", num(x), num(y), num(float64(len(r.text))*cellW), num(lineH), bg.Hex())
			}
			attrs := ""
			if r.pen.bold {
				attrs += ` font-weight="bold"`
			}
			if r.pen.italic {
				attrs += ` font-style="italic"`
			}
			if r.pen.underline {
				attrs += ` text-decoration="underline"`
			}
			for at, word := range words(r.text) {
				fmt.Fprintf(&b, "<text x=\"%s\" y=\"%s\" fill=\"%s\" textLength=\"%s\"%s>%s</text>\n", num(x+float64(at)*cellW), num(y+lineH*0.75), fg.Hex(), num(float64(len(word))*cellW), attrs, escape(string(word)))
			}
		}
	}
	b.WriteString("</g>\n</svg>\n")
	return []byte(b.String())
}

// words yields each space-free stretch of text with its column offset, so no renderer collapses spaces.
func words(text []rune) func(func(int, []rune) bool) {
	return func(yield func(int, []rune) bool) {
		for i := 0; i < len(text); {
			if text[i] == ' ' {
				i++
				continue
			}
			j := i
			for j < len(text) && text[j] != ' ' {
				j++
			}
			if !yield(i, text[i:j]) {
				return
			}
			i = j
		}
	}
}
