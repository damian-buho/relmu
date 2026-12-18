// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package vocabulary holds the tags a palette can serve: hue names, the hue wheel, fallbacks, tiers and syntax roles.
package vocabulary

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/color"
)

//go:embed default.yaml
var defaultYAML []byte

// Hue is a named hue centre; Below makes it a dark variant of a sibling at the same centre (brown under orange).
type Hue struct {
	Name     string  `yaml:"name" json:"name"`
	Centre   float64 `yaml:"centre" json:"centre"`
	Below    float64 `yaml:"below,omitempty" json:"below,omitempty"`
	Generate *bool   `yaml:"generate,omitempty" json:"generate,omitempty"`
}

// Generated reports whether the hue generator fills this name when nothing serves it.
func (h Hue) Generated() bool { return h.Generate == nil || *h.Generate }

// Pair is a soft contrast pair: fg must reach tier on bg, best effort.
type Pair struct {
	FG   string `yaml:"fg" json:"fg"`
	BG   string `yaml:"bg" json:"bg"`
	Tier string `yaml:"tier" json:"tier"`
}

// Role is a syntax role: a tag with a tier, a fallback chain and its names in editor grammars.
type Role struct {
	Name       string   `yaml:"name" json:"name"`
	Tier       string   `yaml:"tier" json:"tier"`
	Fallback   []string `yaml:"fallback" json:"fallback"`
	TextMate   []string `yaml:"textmate,omitempty" json:"textmate,omitempty"`
	TreeSitter []string `yaml:"treesitter,omitempty" json:"treesitter,omitempty"`
	LSP        []string `yaml:"lsp,omitempty" json:"lsp,omitempty"`
}

// Vocabulary is the tag model every palette is resolved against.
type Vocabulary struct {
	Version    int                 `yaml:"version" json:"version"`
	Wheel      float64             `yaml:"wheel" json:"wheel"`
	Achromatic float64             `yaml:"achromatic" json:"achromatic"`
	Hues       []Hue               `yaml:"hues" json:"hues"`
	Fallback   map[string][]string `yaml:"fallback" json:"fallback"`
	Tiers      map[string]string   `yaml:"tiers" json:"tiers"`
	Pairs      []Pair              `yaml:"pairs" json:"pairs"`
	Roles      []Role              `yaml:"roles,omitempty" json:"roles,omitempty"`
	Status     [][]string          `yaml:"status,omitempty" json:"status,omitempty"`
	// Order is every tag in declaration order: fallback keys, tier keys, hue names and their bright twins, pair tags, roles.
	Order []string `yaml:"-" json:"-"`
}

// Default returns the embedded vocabulary.
func Default() (*Vocabulary, error) { return Parse(defaultYAML, "embedded:default.yaml") }

// Load reads a vocabulary file.
func Load(path string) (*Vocabulary, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return Parse(data, path)
}

// Parse decodes a vocabulary strictly and folds roles into fallbacks and tiers.
func Parse(data []byte, origin string) (*Vocabulary, error) {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return nil, fmt.Errorf("vocabulary %s: %w", origin, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var v Vocabulary
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("vocabulary %s: %w", origin, err)
	}
	if v.Version != 1 {
		return nil, fmt.Errorf("vocabulary %s: version %d, expected 1", origin, v.Version)
	}
	if v.Fallback == nil {
		v.Fallback = map[string][]string{}
	}
	if v.Tiers == nil {
		v.Tiers = map[string]string{}
	}
	for _, r := range v.Roles {
		if _, dup := v.Fallback[r.Name]; dup {
			return nil, fmt.Errorf("vocabulary %s: role %s also has a fallback entry", origin, r.Name)
		}
		if _, dup := v.Tiers[r.Name]; dup {
			return nil, fmt.Errorf("vocabulary %s: role %s also has a tiers entry", origin, r.Name)
		}
		v.Fallback[r.Name] = r.Fallback
		v.Tiers[r.Name] = r.Tier
	}
	for _, g := range v.Status {
		if len(g) < 2 {
			return nil, fmt.Errorf("vocabulary %s: status group %v needs at least two tags", origin, g)
		}
	}
	v.Order = order(&node, &v)
	return &v, nil
}

// order lists every tag once, in the order the file declares it.
func order(node *yaml.Node, v *Vocabulary) []string {
	seen := map[string]bool{}
	var out []string
	add := func(t string) {
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	keys := func(name string) {
		if len(node.Content) == 0 {
			return
		}
		root := node.Content[0]
		for i := 0; i+1 < len(root.Content); i += 2 {
			if root.Content[i].Value == name {
				m := root.Content[i+1]
				for j := 0; j+1 < len(m.Content); j += 2 {
					add(m.Content[j].Value)
				}
			}
		}
	}
	keys("fallback")
	keys("tiers")
	for _, h := range v.Hues {
		if h.Generated() {
			add(h.Name)
			add("bright-" + h.Name)
		}
	}
	for _, p := range v.Pairs {
		add(p.FG)
		add(p.BG)
	}
	for _, r := range v.Roles {
		add(r.Name)
	}
	return out
}

// HueName is the name whose centre is nearest c’s hue, or "" when c is achromatic; a Below name wins its tie when c is darker.
func (v *Vocabulary) HueName(c color.Color) string {
	if c.C < v.Achromatic {
		return ""
	}
	best, bestD, bestBelow := "", math.Inf(1), false
	for _, h := range v.Hues {
		if h.Below > 0 && c.L >= h.Below {
			continue
		}
		d := hueDistance(c.H, h.Centre)
		if d < bestD || (d == bestD && h.Below > 0 && !bestBelow) {
			best, bestD, bestBelow = h.Name, d, h.Below > 0
		}
	}
	return best
}

// WheelStep is c’s nearest wheel tag (`h000`…), or "" when c is achromatic or the vocabulary has no wheel.
func (v *Vocabulary) WheelStep(c color.Color) string {
	if v.Wheel <= 0 || c.C < v.Achromatic {
		return ""
	}
	return WheelTag(math.Mod(math.Round(c.H/v.Wheel)*v.Wheel, 360))
}

// WheelTag names a wheel step by its hue in whole degrees.
func WheelTag(h float64) string { return fmt.Sprintf("h%03d", int(math.Round(h))) }

// HueCentre returns the hue of a hue name (a bright twin too) or a wheel tag.
func (v *Vocabulary) HueCentre(name string) (float64, bool) {
	if h, ok := v.WheelHue(name); ok {
		return h, true
	}
	name = strings.TrimPrefix(name, "bright-")
	for _, h := range v.Hues {
		if h.Name == name {
			return h.Centre, true
		}
	}
	return 0, false
}

// WheelHue parses a wheel tag back to its hue; ok is false for any other tag or a hue off the wheel.
func (v *Vocabulary) WheelHue(tag string) (float64, bool) {
	var h int
	if v.Wheel <= 0 || len(tag) != 4 || tag[0] != 'h' {
		return 0, false
	}
	if _, err := fmt.Sscanf(tag[1:], "%03d", &h); err != nil || h >= 360 || math.Mod(float64(h), v.Wheel) != 0 {
		return 0, false
	}
	return float64(h), true
}

func hueDistance(a, b float64) float64 {
	d := math.Abs(math.Mod(a-b, 360))
	return math.Min(d, 360-d)
}
