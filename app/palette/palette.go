// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package palette loads tagged palettes, resolves every tag per variant and holds each tiered tag to its contrast gates.
package palette

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// Kinds a variant declares.
const (
	KindDark  = "dark"
	KindLight = "light"
)

// Ordered is a YAML mapping that keeps its key order.
type Ordered[V any] []Entry[V]

// Entry is one key and value of an Ordered mapping.
type Entry[V any] struct {
	Key   string
	Value V
}

// UnmarshalYAML decodes a mapping in document order, rejecting duplicate keys and unknown fields.
func (o *Ordered[V]) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: expected a mapping", n.Line)
	}
	if err := o.strictValues(n); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i].Value
		if seen[k] {
			return fmt.Errorf("line %d: duplicate key %q", n.Content[i].Line, k)
		}
		seen[k] = true
		var v V
		if err := n.Content[i+1].Decode(&v); err != nil {
			return err
		}
		*o = append(*o, Entry[V]{k, v})
	}
	return nil
}

// MarshalYAML encodes the mapping in its key order.
func (o Ordered[V]) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.MappingNode}
	for _, e := range o {
		var v yaml.Node
		if err := v.Encode(e.Value); err != nil {
			return nil, fmt.Errorf("key %q: %w", e.Key, err)
		}
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: e.Key}, &v)
	}
	return n, nil
}

// Get returns the value of key.
func (o Ordered[V]) Get(key string) (V, bool) {
	for _, e := range o {
		if e.Key == key {
			return e.Value, true
		}
	}
	var zero V
	return zero, false
}

// Palette is a palette file, schema v1.
type Palette struct {
	Version     int                  `yaml:"version" json:"version"`
	Name        string               `yaml:"name" json:"name"`
	Description string               `yaml:"description,omitempty" json:"description,omitempty"`
	Author      string               `yaml:"author,omitempty" json:"author,omitempty"`
	Colors      Ordered[string]      `yaml:"colors" json:"colors"`
	Variants    Ordered[VariantSpec] `yaml:"variants" json:"variants"`
	Pairs       []Pair               `yaml:"pairs,omitempty" json:"pairs,omitempty"`
	Tiers       map[string]string    `yaml:"tiers,omitempty" json:"tiers,omitempty"`
	Floors      map[string]FloorSpec `yaml:"floors,omitempty" json:"floors,omitempty"`
	Surfaces    []string             `yaml:"surfaces,omitempty" json:"surfaces,omitempty"`
	// Warnings are what Parse accepted but will refuse in a later release, such as the old key soul.
	Warnings []string `yaml:"-" json:"-"`
}

// VariantNames lists every variant key in file order.
func (p *Palette) VariantNames() []string {
	names := make([]string, 0, len(p.Variants))
	for _, v := range p.Variants {
		names = append(names, v.Key)
	}
	return names
}

// VariantNamed picks a variant: the one named want, or the first whose kind is want (dark or light).
func (p *Palette) VariantNamed(want string) (string, bool) {
	if _, ok := p.Variants.Get(want); ok {
		return want, true
	}
	if want != KindDark && want != KindLight {
		return "", false
	}
	for _, v := range p.Variants {
		if v.Value.Kind == want {
			return v.Key, true
		}
	}
	return "", false
}

// VariantSpec is one named variant: its kind, its tone and the colours it declares in order.
type VariantSpec struct {
	Kind string `yaml:"kind" json:"kind"`
	Tone Tone   `yaml:"tone" json:"tone"`
	// Soul is the old name of Tone, read until the next minor release.
	Soul   *Tone              `yaml:"soul,omitempty" json:"-"`
	Colors Ordered[ColorSpec] `yaml:"colors" json:"colors"`
	// Tiers and Floors override the palette’s for this variant only.
	Tiers  map[string]string    `yaml:"tiers,omitempty" json:"tiers,omitempty"`
	Floors map[string]FloorSpec `yaml:"floors,omitempty" json:"floors,omitempty"`
}

// Tone names the palette colours that lend lightness and chroma to generated hues.
type Tone struct {
	Normal string `yaml:"normal" json:"normal"`
	Bright string `yaml:"bright" json:"bright"`
}

// ColorSpec is a variant colour: a value expression and the tags it serves beside its own name.
type ColorSpec struct {
	Value  string   `yaml:"value" json:"value"`
	Serves []string `yaml:"serves,omitempty" json:"serves,omitempty"`
}

// MarshalYAML writes a variant colour in flow style, `{value: ink, serves: [orange]}`, as palettes are hand-written.
func (c ColorSpec) MarshalYAML() (any, error) {
	type plain ColorSpec
	var n yaml.Node
	if err := n.Encode(plain(c)); err != nil {
		return nil, err
	}
	n.Style = yaml.FlowStyle
	return &n, nil
}

// Pair is a hard contrast pair: fg must reach tier on bg.
type Pair struct {
	FG   string `yaml:"fg" json:"fg"`
	BG   string `yaml:"bg" json:"bg"`
	Tier string `yaml:"tier" json:"tier"`
}

// FloorSpec overrides a tier’s floors.
type FloorSpec struct {
	WCAG float64 `yaml:"wcag" json:"wcag"`
	APCA float64 `yaml:"apca" json:"apca"`
}

// Load reads and checks a palette file.
func Load(path string) (*Palette, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return Parse(data, path)
}

// Parse decodes a palette strictly and checks its shape; colour values are checked when resolved.
func Parse(data []byte, origin string) (*Palette, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Palette
	if err := dec.Decode(&p); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("palette %s: empty, expected a palette", origin)
		}
		return nil, fmt.Errorf("palette %s: %w", origin, err)
	}
	if p.Version != 1 {
		return nil, fmt.Errorf("palette %s: version %d, expected 1", origin, p.Version)
	}
	if p.Name == "" || len(p.Variants) == 0 {
		return nil, fmt.Errorf("palette %s: name and at least one variant are required", origin)
	}
	for i, v := range p.Variants {
		if v.Value.Kind != KindDark && v.Value.Kind != KindLight {
			return nil, fmt.Errorf("palette %s: variant %s has kind %q, expected dark or light", origin, v.Key, v.Value.Kind)
		}
		if v.Value.Soul != nil {
			if v.Value.Tone != (Tone{}) {
				return nil, fmt.Errorf("palette %s: variant %s has both tone and soul, the old name of tone; keep tone", origin, v.Key)
			}
			p.Variants[i].Value.Tone, p.Variants[i].Value.Soul = *v.Value.Soul, nil
			p.Warnings = append(p.Warnings, fmt.Sprintf("palette %s: variant %s: soul is now called tone; rename the key, as soul stops working in a later release", origin, v.Key))
		}
		if tone := p.Variants[i].Value.Tone; tone.Normal == "" || tone.Bright == "" {
			return nil, fmt.Errorf("palette %s: variant %s: tone needs normal and bright, got %q and %q", origin, v.Key, tone.Normal, tone.Bright)
		}
	}
	return &p, nil
}
