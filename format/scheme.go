// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/palette"
)

// Slot is one colour a theme file names: its name there, the colour and the tags it serves beside that name.
type Slot struct {
	Name   string
	Color  color.Color
	Serves []string
}

// Scheme is one variant an importer read; an empty Kind, allowed for a lone scheme, is taken from the lightness of the colour serving bg.
type Scheme struct {
	Kind  string
	Slots []Slot
}

// NewPalette builds a palette of one variant per scheme, keyed by kind; each needs a bg and an fg, and its soul is the
// colour serving red (bright-red), else the most chromatic one.
func NewPalette(name string, schemes ...Scheme) (*palette.Palette, error) {
	p := &palette.Palette{Version: 1, Name: name}
	for _, s := range schemes {
		prefix := ""
		if len(schemes) > 1 {
			if _, dup := p.Variants.Get(s.Kind); dup || s.Kind == "" {
				return nil, fmt.Errorf("%s: %d schemes need distinct kinds, got %q twice or empty", name, len(schemes), s.Kind)
			}
			prefix = s.Kind + "-"
		}
		var colors palette.Ordered[palette.ColorSpec]
		serving, colorOf := map[string]string{}, map[string]color.Color{}
		var chromatic Slot
		for _, sl := range s.Slots {
			key := prefix + sl.Name
			if _, dup := p.Colors.Get(key); dup {
				return nil, fmt.Errorf("%s: colour %s is named twice", name, sl.Name)
			}
			p.Colors = append(p.Colors, palette.Entry[string]{Key: key, Value: sl.Color.Hex()})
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
		p.Variants = append(p.Variants, palette.Entry[palette.VariantSpec]{Key: kind, Value: palette.VariantSpec{
			Kind: kind, Soul: palette.Soul{Normal: normal, Bright: bright}, Colors: colors,
		}})
	}
	return p, nil
}
