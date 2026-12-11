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
	"slices"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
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

// Import parses the scheme; bg, fg, red and bright-red are required, the soul being red and bright-red, accent the most chromatic ANSI colour; a Description ending in the kind (“Deus Dark”) names the palette without it.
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
	var s format.Scheme
	for _, sl := range slots() {
		raw, ok := sections[sl[0]]["Color"]
		if !ok {
			log.Debug("slot absent, left to fallback", "section", sl[0], "tag", sl[1])
			continue
		}
		c, err := parseColor(raw)
		if err != nil {
			return nil, fmt.Errorf("konsole: [%s] Color=%s: %w", sl[0], raw, err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: sl[1], Color: c})
	}
	for _, tag := range []string{ansi[1], bright[1]} {
		if !slices.ContainsFunc(s.Slots, func(sl format.Slot) bool { return sl.Name == tag }) {
			return nil, fmt.Errorf("konsole: scheme %q has no colour for %s", name, tag)
		}
	}
	accentFromANSI(s.Slots, log)
	p, err := format.NewPalette(name, s)
	if err != nil {
		return nil, fmt.Errorf("konsole: %w", err)
	}
	kind := p.Variants[0].Key
	p.Name = format.BaseName(name, kind)
	log.Debug("konsole scheme read", "name", p.Name, "kind", kind, "colours", len(p.Colors))
	return p, nil
}

// accentFromANSI makes the most chromatic of the eight normal ANSI colours serve accent, the first on a tie; Konsole has no accent slot.
func accentFromANSI(slots []format.Slot, log *slog.Logger) {
	best := -1
	for i, sl := range slots {
		if slices.Contains(ansi[:], sl.Name) && (best < 0 || sl.Color.C > slots[best].Color.C) {
			best = i
		}
	}
	if best >= 0 {
		slots[best].Serves = append(slots[best].Serves, "accent")
		log.Debug("accent from the most chromatic ANSI colour", "tag", slots[best].Name, "chroma", slots[best].Color.C)
	}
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
