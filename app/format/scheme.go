// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"cmp"
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// Slot is one colour a theme file names: its name there, the colour and the tags it serves beside that name.
type Slot struct {
	Name   string
	Color  color.Color
	Serves []string
}

// Scheme is one variant an importer read; an empty Kind, allowed for a lone scheme, is taken from the lightness of the colour serving bg.
type Scheme struct {
	// Name keys the variant (`dark-high-contrast`); empty means its kind.
	Name  string
	Kind  string
	Slots []Slot
}

// NewPalette builds a palette of one variant per scheme, keyed by name, else kind; each needs a bg and an fg, and its soul is the
// colour serving red (bright-red), else the most chromatic one.
func NewPalette(name string, schemes ...Scheme) (*palette.Palette, error) {
	p := &palette.Palette{Version: 1, Name: name}
	for _, s := range schemes {
		key, prefix := cmp.Or(s.Name, s.Kind), ""
		if len(schemes) > 1 {
			if _, dup := p.Variants.Get(key); dup || key == "" {
				return nil, fmt.Errorf("%s: %d schemes need distinct names or kinds, got %q twice or empty", name, len(schemes), key)
			}
			prefix = key + "-"
		}
		var colors palette.Ordered[palette.ColorSpec]
		serving, colorOf := map[string]string{}, map[string]color.Color{}
		var chromatic Slot
		for _, sl := range s.Slots {
			key := prefix + sl.Name
			if _, dup := p.Colors.Get(key); dup {
				return nil, fmt.Errorf("%s: colour %s is named twice", name, sl.Name)
			}
			p.Colors = append(p.Colors, palette.Entry[string]{Key: key, Value: Spell(sl.Color)})
			colorOf[key] = sl.Color
			colors = append(colors, palette.Entry[palette.ColorSpec]{Key: sl.Name, Value: palette.ColorSpec{Value: key, Serves: sl.Serves}})
			for _, tag := range append([]string{sl.Name}, sl.Serves...) {
				if _, ok := serving[tag]; !ok {
					serving[tag] = key
				}
			}
			if sl.Color.C > chromatic.Color.C {
				chromatic = Slot{Name: key, Color: sl.Color}
			}
		}
		for _, tag := range []string{"bg", "fg"} {
			if _, ok := serving[tag]; !ok {
				return nil, fmt.Errorf("%s: no colour for %s", name, tag)
			}
		}
		kind := s.Kind
		if kind == "" {
			kind = palette.KindDark
			if colorOf[serving["bg"]].L >= 0.5 {
				kind = palette.KindLight
			}
		}
		normal, ok := serving["red"]
		if !ok {
			normal = chromatic.Name
		}
		if normal == "" {
			normal = serving["fg"]
		}
		bright, ok := serving["bright-red"]
		if !ok {
			bright = normal
		}
		p.Variants = append(p.Variants, palette.Entry[palette.VariantSpec]{Key: cmp.Or(key, kind), Value: palette.VariantSpec{
			Kind: kind, Soul: palette.Soul{Normal: normal, Bright: bright}, Colors: colors,
		}})
	}
	return p, nil
}

// Vocabularied is an importer mapping roles or hues through a vocabulary, the embedded one unless given one.
type Vocabularied interface {
	WithVocabulary(v *vocabulary.Vocabulary) Importer
}

// Located is an importer reading files a theme names (VS Code `include`), relative to the theme file’s directory.
type Located interface {
	WithDir(dir string) Importer
}

// Roles maps every TextMate scope and LSP semantic token type v’s syntax roles list (nil: the embedded vocabulary) to its role; the first wins.
func Roles(v *vocabulary.Vocabulary) (textmate, lsp map[string]string, err error) {
	if v == nil {
		if v, err = vocabulary.Default(); err != nil {
			return nil, nil, err
		}
	}
	textmate, lsp = map[string]string{}, map[string]string{}
	for _, r := range v.Roles {
		for _, pair := range []struct {
			names []string
			out   map[string]string
		}{{r.TextMate, textmate}, {r.LSP, lsp}} {
			for _, n := range pair.names {
				if _, ok := pair.out[n]; !ok {
					pair.out[n] = r.Name
				}
			}
		}
	}
	return textmate, lsp, nil
}

// ParseHex reads a colour, taking bare hex digits (base16 legacy `ff8800`) as hex too.
func ParseHex(s string) (color.Color, error) {
	if c, err := color.Parse(s); err == nil || strings.HasPrefix(s, "#") {
		return c, err
	}
	return color.Parse("#" + s)
}

// BaseName drops a trailing kind word the exporters append (“Deus Dark” of a dark variant is “Deus”); a bare kind stays.
func BaseName(name, kind string) string {
	if base, ok := strings.CutSuffix(name, " "+template.Title(kind)); ok && base != "" {
		return base
	}
	return name
}

// Spell is the colour as hex when hex holds it exactly (8-bit sources), else canonical oklch(), so nothing is clipped or rounded to 8 bits.
func Spell(c color.Color) string {
	if h, err := color.Parse(c.Hex()); err == nil && gamut.DeltaEOK(h, c) < 1e-6 {
		return c.Hex()
	}
	return c.String()
}
