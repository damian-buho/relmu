// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package swatch reads and writes design swatch files: GIMP and Inkscape palettes (`.gpl`) and Adobe Color Swatch (`.aco`).
package swatch

import (
	"fmt"
	"io"
	"log/slog"
	"slices"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/generate"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

// entry is one named swatch.
type entry struct {
	name string
	c    color.Color
}

// syntax is one swatch file format: its name, suffix, writer and reader.
type syntax struct {
	name, ext string
	write     func(title string, es []entry) ([]byte, error)
	read      func(data []byte) (title string, es []entry, err error)
}

// Format exports and imports one swatch syntax.
type Format struct {
	syntax
	Log   *slog.Logger
	Vocab *vocabulary.Vocabulary
}

// WithVocabulary tags an untagged swatch file by v’s hue names.
func (f Format) WithVocabulary(v *vocabulary.Vocabulary) format.Importer {
	f.Vocab = v
	return f
}

// Formats are the swatch formats, each logging to log.
func Formats(log *slog.Logger) []Format {
	return []Format{{syntax: gpl, Log: log}, {syntax: aco, Log: log}}
}

// Name is the format name.
func (f Format) Name() string { return f.name }

// Extensions is the format’s file suffix.
func (f Format) Extensions() []string { return []string{f.ext} }

// Export writes one swatch file per variant, one swatch per tag in vocabulary order, each sRGB at 8 bits.
func (f Format) Export(t *palette.Theme) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		var es []entry
		for _, tag := range t.Tags() {
			es = append(es, entry{tag, p.Pick(tag)})
		}
		if p.Err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, p.Err)
		}
		name := template.Slug(t.Name) + "-" + template.Slug(v.Name) + f.ext
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("%s: two variants write %s", f.name, name)
		}
		data, err := f.write(t.Name+" "+template.Title(v.Name), es)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}
		out[name] = data
	}
	return out, nil
}

// Import reads a swatch file: swatches named bg and fg make a palette by their names; any other set of colours is
// tagged by lightness and hue as `relmu generate --from-colors` does, and its names are dropped.
func (f Format) Import(data []byte) (*palette.Palette, error) {
	log := f.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	title, es, err := f.read(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.name, err)
	}
	tagged := slices.ContainsFunc(es, func(e entry) bool { return e.name == "bg" }) && slices.ContainsFunc(es, func(e entry) bool { return e.name == "fg" })
	log.Debug("swatches read", "format", f.name, "title", title, "swatches", len(es), "tagged", tagged)
	if tagged {
		var s format.Scheme
		for _, e := range es {
			s.Slots = append(s.Slots, format.Slot{Name: e.name, Color: e.c})
		}
		p, err := format.NewPalette(title, s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}
		v := p.Variants[0].Value
		p.Name = format.BaseName(title, v.Kind)
		return p, nil
	}
	vocab, err := f.Vocab, error(nil)
	if vocab == nil {
		vocab, err = vocabulary.Default()
	}
	if err != nil {
		return nil, err
	}
	cs, names := make([]color.Color, len(es)), make([]string, len(es))
	for i, e := range es {
		cs[i], names[i] = e.c, e.name
	}
	p, err := generate.FromColors(cs, generate.Options{Name: title, Names: names, Engine: palette.Options{Vocabulary: vocab, Log: log}})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.name, err)
	}
	if title == "" {
		p.Name = ""
	}
	return p, nil
}
