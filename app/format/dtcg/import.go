// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dtcg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// maxAliasDepth bounds alias chains, so a cycle is an error, not a hang.
const maxAliasDepth = 16

// Importer reads one tokens file: every color token, named by its path joined with dashes, less the groups all share.
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return formatName }

// Extensions are the DTCG suffixes.
func (Importer) Extensions() []string { return []string{".tokens.json", ".tokens"} }

// token is one color token: its path and raw `$value`.
type token struct {
	path  []string
	value any
}

// Import reads every color token; name and kind come from relmu’s `$extensions`, else kind from bg.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	root, err := decode(dec)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", formatName, err)
	}
	doc, ok := root.(object)
	if !ok {
		return nil, fmt.Errorf("%s: the document is not an object", formatName)
	}
	var tokens []token
	walk(doc, nil, "", &tokens, log)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("%s: no color token", formatName)
	}
	byPath := map[string]any{}
	for _, t := range tokens {
		byPath[strings.Join(t.path, ".")] = t.value
	}
	shared := sharedGroups(tokens)
	var s format.Scheme
	for _, t := range tokens {
		c, err := resolve(t.value, byPath, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", formatName, strings.Join(t.path, "."), err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: strings.Join(t.path[shared:], "-"), Color: c})
	}
	meta, _ := get(doc, "$extensions").(object)
	relmu, _ := get(meta, extension).(object)
	name, _ := get(relmu, "name").(string)
	author, _ := get(relmu, "author").(string)
	description, _ := get(doc, "$description").(string)
	if k, _ := get(relmu, "kind").(string); k == palette.KindDark || k == palette.KindLight {
		s.Kind = k
	}
	log.Debug("dtcg read", "name", name, "kind", s.Kind, "tokens", len(tokens), "shared groups", shared)
	p, err := format.NewPalette(name, s)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", formatName, err)
	}
	p.Author, p.Description = author, description
	return p, nil
}

// walk collects the color tokens of a group in order; a group’s `$type` passes to its children.
func walk(group object, path []string, typ string, out *[]token, log *slog.Logger) {
	if t, ok := get(group, "$type").(string); ok {
		typ = t
	}
	for _, m := range group {
		child, ok := m.value.(object)
		if strings.HasPrefix(m.key, "$") || !ok {
			continue
		}
		p := append(append([]string(nil), path...), m.key)
		v, isToken := lookup(child, "$value")
		if !isToken {
			walk(child, p, typ, out, log)
			continue
		}
		t := typ
		if own, ok := get(child, "$type").(string); ok {
			t = own
		}
		if t != "color" {
			log.Debug("dtcg token skipped", "token", strings.Join(p, "."), "type", t)
			continue
		}
		*out = append(*out, token{p, v})
	}
}

// sharedGroups counts the leading groups every token shares, keeping at least each token’s own name.
func sharedGroups(tokens []token) int {
	n := len(tokens[0].path) - 1
	for _, t := range tokens[1:] {
		n = min(n, len(t.path)-1)
		for i := range n {
			if t.path[i] != tokens[0].path[i] {
				n = i
				break
			}
		}
	}
	return n
}

// resolve reads a colour value: an alias `{group.token}`, a CSS colour string (pre-2025 drafts) or a colour object.
func resolve(v any, byPath map[string]any, depth int) (color.Color, error) {
	switch v := v.(type) {
	case string:
		if ref, ok := strings.CutPrefix(v, "{"); ok && strings.HasSuffix(ref, "}") {
			ref = strings.TrimSuffix(ref, "}")
			if depth >= maxAliasDepth {
				return color.Color{}, fmt.Errorf("alias chain deeper than %d at {%s}", maxAliasDepth, ref)
			}
			target, ok := byPath[ref]
			if !ok {
				return color.Color{}, fmt.Errorf("alias {%s} names no color token", ref)
			}
			return resolve(target, byPath, depth+1)
		}
		return color.Parse(v)
	case object:
		return colorValue(v)
	}
	return color.Color{}, fmt.Errorf("$value %v is neither a colour object nor a string", v)
}

// colorValue reads `{colorSpace, components, alpha, hex}`; a space relmu cannot read yet falls back to hex.
func colorValue(v object) (color.Color, error) {
	space, _ := get(v, "colorSpace").(string)
	raw, _ := get(v, "components").([]any)
	hex, _ := get(v, "hex").(string)
	comps := make([]float64, len(raw))
	for i, c := range raw {
		switch c := c.(type) {
		case json.Number:
			f, err := c.Float64()
			if err != nil {
				return color.Color{}, err
			}
			comps[i] = f
		case string:
			if c != "none" {
				return color.Color{}, fmt.Errorf("component %q is neither a number nor none", c)
			}
		default:
			return color.Color{}, fmt.Errorf("component %v is neither a number nor none", c)
		}
	}
	var c color.Color
	var err error
	switch {
	case len(comps) != 3:
		err = fmt.Errorf("colorSpace %q needs 3 components, got %d", space, len(comps))
	case space == "oklch":
		c = color.OKLCH(comps[0], comps[1], comps[2])
	case space == "oklab":
		c = color.FromOKLab(comps[0], comps[1], comps[2])
	case space == "srgb":
		c = color.FromSRGB(comps[0], comps[1], comps[2])
	case space == "srgb-linear":
		c = color.FromLinearSRGB(comps[0], comps[1], comps[2])
	case space == "hsl":
		c, err = color.Parse(fmt.Sprintf("hsl(%s %s%% %s%%)", color.Fixed(comps[0], 6), color.Fixed(comps[1], 6), color.Fixed(comps[2], 6)))
	default:
		err = fmt.Errorf("colorSpace %q is not read yet", space)
	}
	if err != nil {
		if hex == "" {
			return color.Color{}, err
		}
		if c, err = color.Parse(hex); err != nil {
			return color.Color{}, fmt.Errorf("hex: %w", err)
		}
	}
	if a, ok := get(v, "alpha").(json.Number); ok {
		f, err := a.Float64()
		if err != nil {
			return color.Color{}, err
		}
		c = c.WithAlpha(f)
	}
	return c, nil
}

// get is a member’s value, nil when absent.
func get(o object, key string) any {
	v, _ := lookup(o, key)
	return v
}

// lookup is a member’s value and whether it is present.
func lookup(o object, key string) (any, bool) {
	for _, m := range o {
		if m.key == key {
			return m.value, true
		}
	}
	return nil, false
}

// decode reads one JSON value, objects as ordered members, numbers as json.Number.
func decode(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		var o object
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := decode(dec)
			if err != nil {
				return nil, err
			}
			o = append(o, member{k.(string), v})
		}
		_, err := dec.Token()
		return o, err
	case json.Delim('['):
		a := []any{}
		for dec.More() {
			v, err := decode(dec)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		_, err := dec.Token()
		return a, err
	}
	if d, ok := tok.(json.Delim); ok {
		return nil, errors.New("unexpected " + d.String())
	}
	return tok, nil
}
