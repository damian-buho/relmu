// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package konsole writes Konsole `.colorscheme` files, one per variant, for ~/.local/share/konsole/.
package konsole

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

// faint is how far SGR 2 moves each colour towards the background.
const faint = 0.33

var (
	ansi   = []string{"ansi-black", "red", "green", "yellow", "blue", "magenta", "cyan", "ansi-white"}
	bright = []string{"ansi-bright-black", "bright-red", "bright-green", "bright-yellow", "bright-blue", "bright-magenta", "bright-cyan", "ansi-bright-white"}
)

// Exporter is the Konsole colour scheme format.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "konsole" }

// Export renders one scheme per variant.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		bg := p.Pick("bg")
		type section struct {
			key                  string
			normal, intense, dim color.Color
		}
		sections := []section{
			{"Background", bg, pickOr(p, "bg-intense", bg), pickOr(p, "bg-faint", bg)},
			{"Foreground", p.Pick("fg"), p.Pick("fg-heading"), p.Pick("fg-muted")},
		}
		for i := range ansi {
			n, b := p.Pick(ansi[i]), p.Pick(bright[i])
			f, err := color.Mix(n, bg, faint, color.SpaceSRGB)
			if err != nil {
				return nil, err
			}
			sections = append(sections, section{fmt.Sprintf("Color%d", i), n, b, pickOr(p, "faint-"+ansi[i], f)})
		}
		if p.Err != nil {
			return nil, p.Err
		}
		var b strings.Builder
		for _, s := range sections {
			for _, part := range []struct {
				suffix string
				c      color.Color
			}{{"", s.normal}, {"Intense", s.intense}, {"Faint", s.dim}} {
				r, g, bl := part.c.RGB255()
				fmt.Fprintf(&b, "[%s%s]\nColor=%d,%d,%d\n\n", s.key, part.suffix, r, g, bl)
			}
		}
		name := t.Name + " " + template.Title(v.Name)
		fmt.Fprintf(&b, "[General]\nBlur=false\nDescription=%s\nOpacity=1\nWallpaper=\n", name)
		files[name+".colorscheme"] = []byte(b.String())
	}
	return files, nil
}

// pickOr is the tag’s colour when a variant colour serves it, else the derived one.
func pickOr(p *format.Picker, tag string, derived color.Color) color.Color {
	if p.V.Serves(tag) {
		return p.Pick(tag)
	}
	return derived
}
