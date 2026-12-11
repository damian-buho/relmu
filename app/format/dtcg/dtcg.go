// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package dtcg writes and reads Design Tokens Community Group files (format and resolver modules 2025.10).
package dtcg

import (
	"bytes"
	"encoding/json"
	"fmt"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

const (
	// formatName is the format name.
	formatName = "dtcg"
	// specVersion is the DTCG version written and the resolver `version`.
	specVersion = "2025.10"
	// resolverSchema is the resolver module’s published JSON Schema.
	resolverSchema = "https://www.designtokens.org/schemas/2025.10/resolver.json"
	// extension is the `$extensions` key holding what DTCG has no field for.
	extension = "ch.kiota.relmu"
	// modifier is the resolver modifier whose contexts are the variants.
	modifier = "theme"
)

// Exporter writes `<slug>-<variant>.tokens.json` per variant and, for several, `<slug>.resolver.json` switching them.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return formatName }

// Gamut is Display P3: the files carry oklch(), which browsers and design tools show past sRGB.
func (Exporter) Gamut() *color.RGBSpace { return color.DisplayP3 }

// member is one key of an object that keeps its order.
type member struct {
	key   string
	value any
}

// object is a JSON object written in member order.
type object []member

// MarshalJSON writes the members in order.
func (o object) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := marshal(m.key, "")
		if err != nil {
			return nil, err
		}
		v, err := marshal(m.value, "")
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Export renders every tag the theme resolves, in the theme’s tag order.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	slug := template.Slug(t.Name)
	out := map[string][]byte{}
	contexts := object{}
	for _, v := range t.Variants {
		doc := object{}
		if t.Description != "" {
			doc = append(doc, member{"$description", t.Description})
		}
		meta := object{{"name", t.Name}}
		if t.Author != "" {
			meta = append(meta, member{"author", t.Author})
		}
		meta = append(meta, member{"variant", v.Name}, member{"kind", v.Kind})
		doc = append(doc, member{"$extensions", object{{extension, meta}}})
		p := &format.Picker{V: v}
		for _, tag := range t.Tags() {
			doc = append(doc, member{tag, object{{"$type", "color"}, {"$value", value(p.Pick(tag))}}})
		}
		if p.Err != nil {
			return nil, fmt.Errorf("%s: %w", formatName, p.Err)
		}
		name := slug + "-" + template.Slug(v.Name) + ".tokens.json"
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("%s: two variants write %s", formatName, name)
		}
		data, err := indent(doc)
		if err != nil {
			return nil, err
		}
		out[name] = data
		contexts = append(contexts, member{v.Name, []object{{{"$ref", name}}}})
	}
	if len(t.Variants) > 1 {
		doc := object{{"$schema", resolverSchema}, {"version", specVersion}, {"name", t.Name}}
		if t.Description != "" {
			doc = append(doc, member{"description", t.Description})
		}
		doc = append(
			doc,
			member{"modifiers", object{{modifier, object{{"contexts", contexts}, {"default", t.Variants[0].Name}}}}},
			member{"resolutionOrder", []object{{{"$ref", "#/modifiers/" + modifier}}}},
		)
		data, err := indent(doc)
		if err != nil {
			return nil, err
		}
		out[slug+".resolver.json"] = data
	}
	return out, nil
}

// value is the colour token value: oklch components at the CSS form’s precision, a 6-digit sRGB hex, alpha when translucent.
func value(c color.Color) object {
	c = color.MustParse(c.String())
	r, g, b := gamut.MapCSS(c).RGB255()
	v := object{
		{"colorSpace", "oklch"},
		{"components", []json.Number{num(c.L, 4), num(c.C, 4), num(c.H, 2)}},
	}
	if a := c.Alpha(); a < 1 {
		v = append(v, member{"alpha", num(a, 3)})
	}
	return append(v, member{"hex", fmt.Sprintf("#%02x%02x%02x", r, g, b)})
}

// num is x at prec decimals as a JSON number.
func num(x float64, prec int) json.Number { return json.Number(color.Fixed(x, prec)) }

// indent is the document with two-space indentation and a final newline.
func indent(doc object) ([]byte, error) {
	data, err := marshal(doc, "  ")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", formatName, err)
	}
	return append(data, '\n'), nil
}

// marshal is v as JSON with <, > and & kept literal, indented when ind is set, without a trailing newline.
func marshal(v any, ind string) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", ind)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}
