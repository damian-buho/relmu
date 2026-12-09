// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package base16

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
	"kiota.ch/damian-buho/relmu/template"
)

// systemBase24 is the base24 system name, also its exporter’s name.
const systemBase24 = "base24"

// Exporter writes one base16 or base24 scheme file per variant (Tinted Theming builder 0.11.2 shape).
type Exporter struct {
	// System is base16 or base24.
	System string
}

// Name is the system.
func (e Exporter) Name() string { return e.System }

// Export renders `<system>-<slug>.yaml` per variant.
func (e Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	schemes, err := Schemes(t, e.System)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, s := range schemes {
		var b strings.Builder
		fmt.Fprintf(&b, "system: %s\nname: %s\n", strconv.Quote(s.System), strconv.Quote(s.Name))
		if s.Author != "" {
			fmt.Fprintf(&b, "author: %s\n", strconv.Quote(s.Author))
		}
		if s.Description != "" {
			fmt.Fprintf(&b, "description: %s\n", strconv.Quote(s.Description))
		}
		fmt.Fprintf(&b, "variant: %s\npalette:\n", strconv.Quote(s.Variant))
		for _, sl := range s.Slots {
			fmt.Fprintf(&b, "  %s: %s\n", sl.Name, strconv.Quote(sl.Color.Hex()))
		}
		name := s.System + "-" + s.Slug() + ".yaml"
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("%s: two variants write %s", e.System, name)
		}
		out[name] = []byte(b.String())
	}
	return out, nil
}

// Scheme is one variant as a base16 or base24 scheme: its metadata and slots in file order.
type Scheme struct {
	System, Name, Author, Description, Variant string
	Slots                                      []format.Slot
}

// Rows is the system’s slot table: the base16 rows, plus base10…base17 for base24.
func Rows(system string) ([][]string, error) {
	switch system {
	case systemBase16:
		return table.Base16, nil
	case systemBase24:
		return append(slices.Clone(table.Base16), table.Base24...), nil
	}
	return nil, fmt.Errorf("system %q is not base16 or base24", system)
}

// Schemes picks every slot of every variant from its own name (an imported scheme), its roles and the export table’s
// tags, in that order. A theme of several variants names each after it.
func Schemes(t *palette.Theme, system string) ([]Scheme, error) {
	rows, err := Rows(system)
	if err != nil {
		return nil, err
	}
	var out []Scheme
	for _, v := range t.Variants {
		s := Scheme{System: system, Name: t.Name, Author: t.Author, Description: t.Description, Variant: v.Kind}
		if len(t.Variants) > 1 {
			s.Name = format.BaseName(t.Name, v.Kind) + " " + format.Title(v.Name)
		}
		p := &format.Picker{V: v}
		for _, r := range rows {
			tag := first(v, append(slices.Clone(r), table.Export[r[0]]...))
			s.Slots = append(s.Slots, format.Slot{Name: r[0], Color: p.Pick(tag), Serves: []string{tag}})
		}
		if p.Err != nil {
			return nil, fmt.Errorf("%s: %w", system, p.Err)
		}
		out = append(out, s)
	}
	return out, nil
}

// first is the first tag that resolves, else the last, whose pick then reports why.
func first(v *palette.Variant, tags []string) string {
	for _, tag := range tags {
		if _, err := v.Pick(tag); err == nil {
			return tag
		}
	}
	return tags[len(tags)-1]
}

// Slug is the Tinted Theming slugify of the name: ASCII by NFD minus combining marks, lowercase, spaces to dashes,
// then only letters, digits and dashes.
func (s Scheme) Slug() string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s.Name) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-'):
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// Context is the builder 0.11.2 template variables: scheme-* metadata and, per slot, -hex, -hex-bgr, -hex-r/g/b,
// -rgb-r/g/b, -rgb16-r/g/b and -dec-r/g/b.
func (s Scheme) Context() map[string]any {
	slug := s.Slug()
	ctx := map[string]any{
		"scheme-name":                         s.Name,
		"scheme-author":                       s.Author,
		"scheme-description":                  s.Description,
		"scheme-slug":                         slug,
		"scheme-slug-underscored":             strings.ReplaceAll(slug, "-", "_"),
		"scheme-system":                       s.System,
		"scheme-variant":                      s.Variant,
		"scheme-is-" + s.Variant + "-variant": true,
	}
	for _, sl := range s.Slots {
		channels(ctx, sl.Name, sl.Color)
	}
	return ctx
}

// channels sets one slot’s variables.
func channels(ctx map[string]any, name string, c color.Color) {
	r, g, b := c.RGB255()
	hex := fmt.Sprintf("%02x%02x%02x", r, g, b)
	ctx[name+"-hex"] = hex
	ctx[name+"-hex-bgr"] = hex[4:6] + hex[2:4] + hex[0:2]
	for i, ch := range []struct {
		suffix string
		v      uint8
	}{{"r", r}, {"g", g}, {"b", b}} {
		ctx[name+"-hex-"+ch.suffix] = hex[2*i : 2*i+2]
		ctx[name+"-rgb-"+ch.suffix] = strconv.Itoa(int(ch.v))
		ctx[name+"-rgb16-"+ch.suffix] = strconv.Itoa(int(ch.v) * 257)
		ctx[name+"-dec-"+ch.suffix] = template.Dec(ch.v)
	}
}
