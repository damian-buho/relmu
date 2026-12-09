// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
)

// Importer reads a Konsole `.colorscheme` into a one-variant palette, the inverse of Exporter.
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return "konsole" }

// Extensions is the Konsole scheme suffix.
func (Importer) Extensions() []string { return []string{".colorscheme"} }

// slots maps every Konsole colour section to the tag it serves, in the order the palette declares them.
func slots() [][2]string {
	out := [][2]string{
		{"Background", "bg"},
		{"BackgroundIntense", "bg-intense"},
		{"BackgroundFaint", "bg-faint"},
		{"Foreground", "fg"},
		{"ForegroundIntense", "fg-heading"},
		{"ForegroundFaint", "fg-muted"},
	}
	for i := range ansi {
		out = append(out, [2]string{fmt.Sprintf("Color%d", i), ansi[i]})
	}
	for i := range ansi {
		out = append(out, [2]string{fmt.Sprintf("Color%dIntense", i), bright[i]})
	}
	for i := range ansi {
		out = append(out, [2]string{fmt.Sprintf("Color%dFaint", i), "faint-" + ansi[i]})
	}
	return out
}

// Import parses the scheme; bg, fg, red and bright-red are required, the soul being red and bright-red; a Description ending in the kind (“Deus Dark”) names the palette without it.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	sections, err := parseINI(data)
	if err != nil {
		return nil, err
	}
	name := sections["General"]["Description"]
	if name == "" {
		name = "Konsole"
	}
	p := &palette.Palette{Version: 1, Name: name}
	var colors palette.Ordered[palette.ColorSpec]
	var bg color.Color
	for _, s := range slots() {
		raw, ok := sections[s[0]]["Color"]
		if !ok {
			log.Debug("slot absent, left to fallback", "section", s[0], "tag", s[1])
			continue
		}
		c, err := parseColor(raw)
		if err != nil {
			return nil, fmt.Errorf("konsole: [%s] Color=%s: %w", s[0], raw, err)
		}
		if s[1] == "bg" {
			bg = c
		}
		p.Colors = append(p.Colors, palette.Entry[string]{Key: s[1], Value: c.Hex()})
		colors = append(colors, palette.Entry[palette.ColorSpec]{Key: s[1], Value: palette.ColorSpec{Value: s[1]}})
	}
	for _, tag := range []string{"bg", "fg", ansi[1], bright[1]} {
		if _, ok := p.Colors.Get(tag); !ok {
			return nil, fmt.Errorf("konsole: scheme %q has no colour for %s", name, tag)
		}
	}
	kind := palette.KindDark
	if bg.L >= 0.5 {
		kind = palette.KindLight
	}
	if base, ok := strings.CutSuffix(name, " "+format.Title(kind)); ok && base != "" {
		name, p.Name = base, base
	}
	log.Debug("konsole scheme read", "name", name, "kind", kind, "colours", len(p.Colors), "bgL", bg.L)
	p.Variants = palette.Ordered[palette.VariantSpec]{{Key: kind, Value: palette.VariantSpec{
		Kind: kind, Soul: palette.Soul{Normal: ansi[1], Bright: bright[1]}, Colors: colors,
	}}}
	return p, nil
}

// parseColor reads Konsole’s `r,g,b` (a fourth alpha field is ignored) or any CSS colour.
func parseColor(s string) (color.Color, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 3 && len(parts) != 4 {
		return color.Parse(s)
	}
	var rgb [3]float64
	for i := range rgb {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || n < 0 || n > 255 {
			return color.Color{}, fmt.Errorf("channel %d is %q, not 0…255", i+1, parts[i])
		}
		rgb[i] = float64(n) / 255
	}
	return color.FromSRGB(rgb[0], rgb[1], rgb[2]), nil
}

// parseINI reads KConfig sections into key/value maps; a key outside any section or a line without = is an error.
func parseINI(data []byte) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	var cur map[string]string
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";"):
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			name := line[1 : len(line)-1]
			if out[name] == nil {
				out[name] = map[string]string{}
			}
			cur = out[name]
		default:
			k, v, ok := strings.Cut(line, "=")
			if !ok || cur == nil {
				return nil, fmt.Errorf("konsole: line %d: %q is not key=value inside a [section]", n, line)
			}
			cur[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, sc.Err()
}
