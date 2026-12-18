// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package base16 reads Tinted Theming schemes: base16 and base24 (styling 0.4.2 and 0.1.3, builder 0.11.2, legacy
// flat files too) and Tinted8 (styling 0.2.0).
package base16

import (
	_ "embed"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
)

// systemBase16 is the base16 system name, also the format name.
const systemBase16 = "base16"

//go:embed table.json
var tableJSON []byte

// table maps every scheme slot to the tags it serves, in claim order; Export lists the tags a roleless slot exports, best first.
var table = format.MustTable[struct {
	Base16         [][]string
	Brights        [][]string
	Base24         [][]string
	Export         map[string][]string
	Tinted8Anchors map[string][][]string
	Tinted8Palette [][]string
	Tinted8UI      [][]string
}](tableJSON)

// Importer reads base16, base24 and Tinted8 YAML schemes.
type Importer struct {
	Log   *slog.Logger
	Vocab *vocabulary.Vocabulary
}

// WithVocabulary maps Tinted8 syntax scopes through v.
func (im Importer) WithVocabulary(v *vocabulary.Vocabulary) format.Importer {
	im.Vocab = v
	return im
}

// Name is the format name.
func (Importer) Name() string { return systemBase16 }

// Extensions are the YAML suffixes; a relmu palette is never imported, so they are free.
func (Importer) Extensions() []string { return []string{".yaml", ".yml"} }

// document is the union of the three scheme shapes; Scheme is the legacy name field or Tinted8’s scheme block.
type document struct {
	System      string               `yaml:"system"`
	Name        string               `yaml:"name"`
	Slug        string               `yaml:"slug"`
	Author      string               `yaml:"author"`
	Description string               `yaml:"description"`
	Variant     string               `yaml:"variant"`
	Palette     map[string]string    `yaml:"palette"`
	Scheme      yaml.Node            `yaml:"scheme"`
	Syntax      yaml.Node            `yaml:"syntax"`
	UI          yaml.Node            `yaml:"ui"`
	Legacy      map[string]yaml.Node `yaml:",inline"`
}

// tinted8 is Tinted8’s scheme block.
type tinted8 struct {
	System      string            `yaml:"system"`
	Supports    map[string]string `yaml:"supports"`
	Author      string            `yaml:"author"`
	ThemeAuthor string            `yaml:"theme-author"`
	Description string            `yaml:"description"`
	Family      string            `yaml:"family"`
	Style       string            `yaml:"style"`
	Name        string            `yaml:"name"`
	Slug        string            `yaml:"slug"`
}

// Sniff claims YAML with a `palette`, a Tinted8 `scheme` block or a legacy top-level `base00`.
func (Importer) Sniff(data []byte) bool {
	var doc document
	if yaml.Unmarshal(data, &doc) != nil {
		return false
	}
	_, legacy := doc.Legacy["base00"]
	return doc.Palette != nil || doc.Scheme.Kind == yaml.MappingNode || legacy
}

// Import reads the scheme; its system comes from `system`, `scheme.system`, else from which base slots it holds.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	var doc document
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("base16: %w", err)
	}
	if doc.Scheme.Kind == yaml.MappingNode {
		return im.tinted8(&doc, log)
	}
	name := doc.Name
	if doc.Scheme.Kind == yaml.ScalarNode && name == "" {
		name = doc.Scheme.Value
	}
	values := doc.Palette
	if values == nil {
		values = map[string]string{}
		for k, n := range doc.Legacy {
			if strings.HasPrefix(k, "base") && n.Kind == yaml.ScalarNode {
				values[k] = n.Value
			}
		}
	}
	system := doc.System
	if system == "" {
		system = systemBase16
		if _, ok := values["base10"]; ok {
			system = "base24"
		}
	}
	rows := slices.Clone(table.Base16)
	switch system {
	case systemBase16:
		for _, b := range table.Brights {
			i := slices.IndexFunc(rows, func(r []string) bool { return r[0] == b[0] })
			rows[i] = append(slices.Clone(rows[i]), b[1:]...)
		}
	case "base24":
		rows = append(rows, table.Base24...)
	default:
		return nil, fmt.Errorf("base16: system %q is not base16, base24 or tinted8", system)
	}
	var s format.Scheme
	for _, r := range rows {
		raw, ok := values[r[0]]
		if !ok {
			return nil, fmt.Errorf("base16: %s scheme %q has no %s", system, name, r[0])
		}
		c, err := format.ParseHex(raw)
		if err != nil {
			return nil, fmt.Errorf("base16: %s: %w", r[0], err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: r[0], Color: c, Serves: r[1:]})
	}
	s.Kind = kind(doc.Variant)
	log.Debug("base16 scheme read", "system", system, "name", name, "variant", doc.Variant, "slots", len(s.Slots))
	return newPalette(name, doc.Description, doc.Author, s)
}

// tinted8 reads a Tinted8 scheme: the ui and syntax colours it sets first, then its palette.
func (im Importer) tinted8(doc *document, log *slog.Logger) (*palette.Palette, error) {
	var head tinted8
	if err := doc.Scheme.Decode(&head); err != nil {
		return nil, fmt.Errorf("tinted8: scheme: %w", err)
	}
	name := head.Name
	if name == "" {
		name = strings.TrimSpace(head.Family + " " + head.Style)
	}
	if name == "" {
		name = head.Slug
	}
	k := kind(doc.Variant)
	if k == "" {
		return nil, fmt.Errorf("tinted8: scheme %q: variant is %q, not dark or light", name, doc.Variant)
	}
	var s format.Scheme
	s.Kind = k
	add := func(slot, raw string, serves []string) error {
		c, err := format.ParseHex(raw)
		if err != nil {
			return fmt.Errorf("tinted8: %s: %w", slot, err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: slot, Color: c, Serves: serves})
		return nil
	}
	ui, err := flatten(&doc.UI)
	if err != nil {
		return nil, fmt.Errorf("tinted8: ui: %w", err)
	}
	for _, r := range table.Tinted8UI {
		if raw, ok := ui[r[0]]; ok {
			if err := add("ui-"+strings.NewReplacer(".", "-").Replace(r[0]), raw, r[1:]); err != nil {
				return nil, err
			}
		}
	}
	syntax, err := flatten(&doc.Syntax)
	if err != nil {
		return nil, fmt.Errorf("tinted8: syntax: %w", err)
	}
	roles, _, err := format.Roles(im.Vocab)
	if err != nil {
		return nil, err
	}
	for _, scope := range slices.Sorted(maps.Keys(syntax)) {
		role, ok := roleOf(roles, scope)
		if !ok {
			log.Debug("tinted8 scope has no role", "scope", scope)
			continue
		}
		if err := add("syntax-"+strings.NewReplacer(".", "-").Replace(scope), syntax[scope], []string{role}); err != nil {
			return nil, err
		}
	}
	rows := append(slices.Clone(table.Tinted8Anchors[k]), table.Tinted8Palette...)
	for _, r := range rows {
		raw, ok := doc.Palette[r[0]]
		if !ok {
			continue
		}
		if err := add(r[0], raw, r[1:]); err != nil {
			return nil, err
		}
	}
	for _, need := range []string{"black", "white", "red"} {
		if _, ok := doc.Palette[need]; !ok {
			return nil, fmt.Errorf("tinted8: scheme %q has no palette.%s", name, need)
		}
	}
	log.Debug("tinted8 scheme read", "name", name, "variant", k, "slots", len(s.Slots), "ui", len(ui), "syntax", len(syntax))
	return newPalette(name, head.Description, head.Author, s)
}

func newPalette(name, description, author string, s format.Scheme) (*palette.Palette, error) {
	p, err := format.NewPalette(name, s)
	if err != nil {
		return nil, fmt.Errorf("base16: %w", err)
	}
	p.Description, p.Author = description, author
	return p, nil
}

// kind is the variant when it says dark or light, else empty (taken from bg).
func kind(variant string) string {
	if variant == palette.KindDark || variant == palette.KindLight {
		return variant
	}
	return ""
}

// roleOf finds the role of a scope, or of its longest listed prefix: `punctuation.brackets.angle` reads as `punctuation`.
func roleOf(roles map[string]string, scope string) (string, bool) {
	for {
		if role, ok := roles[scope]; ok {
			return role, true
		}
		i := strings.LastIndex(scope, ".")
		if i < 0 {
			return "", false
		}
		scope = scope[:i]
	}
}

// flatten reads nested or dotted mappings into dotted keys with scalar values.
func flatten(n *yaml.Node) (map[string]string, error) {
	out := map[string]string{}
	var walk func(prefix string, n *yaml.Node) error
	walk = func(prefix string, n *yaml.Node) error {
		switch n.Kind {
		case 0:
			return nil
		case yaml.ScalarNode:
			out[prefix] = n.Value
			return nil
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				key := n.Content[i].Value
				if prefix != "" {
					key = prefix + "." + key
				}
				if err := walk(key, n.Content[i+1]); err != nil {
					return err
				}
			}
			return nil
		}
		return fmt.Errorf("line %d: %s is neither a colour nor a mapping", n.Line, prefix)
	}
	return out, walk("", n)
}
