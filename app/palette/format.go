// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/color"
)

// Format rewrites every colour literal to canonical `oklch()` and sorts the top-level colours; variant order stays.
func Format(data []byte, origin string) ([]byte, int, error) {
	if _, err := Parse(data, origin); err != nil {
		return nil, 0, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, 0, fmt.Errorf("palette %s: %w", origin, err)
	}
	root := doc.Content[0]
	changed := 0
	canon := func(n *yaml.Node, what string) error {
		c, err := color.Parse(n.Value)
		if err != nil {
			return fmt.Errorf("palette %s, %s: %w", origin, what, err)
		}
		if s := c.String(); s != n.Value {
			changed++
			n.Value = s
		}
		n.Style = yaml.DoubleQuotedStyle
		return nil
	}
	if colors := mapValue(root, "colors"); colors != nil {
		for i := 1; i < len(colors.Content); i += 2 {
			if err := canon(colors.Content[i], "colour "+colors.Content[i-1].Value); err != nil {
				return nil, 0, err
			}
		}
		sortMapping(colors)
	}
	if variants := mapValue(root, "variants"); variants != nil {
		for i := 1; i < len(variants.Content); i += 2 {
			cols := mapValue(variants.Content[i], "colors")
			if cols == nil {
				continue
			}
			for j := 1; j < len(cols.Content); j += 2 {
				val := mapValue(cols.Content[j], "value")
				if val != nil && isLiteral(val.Value) {
					if err := canon(val, "variant "+variants.Content[i-1].Value+", colour "+cols.Content[j-1].Value); err != nil {
						return nil, 0, err
					}
				}
			}
		}
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, 0, err
	}
	if err := enc.Close(); err != nil {
		return nil, 0, err
	}
	return out.Bytes(), changed, nil
}

// mapValue returns the value node of key in mapping m.
func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// sortMapping orders a mapping’s pairs by key, keeping each key’s comments with it.
func sortMapping(m *yaml.Node) {
	type kv struct{ k, v *yaml.Node }
	pairs := make([]kv, 0, len(m.Content)/2)
	for i := 0; i+1 < len(m.Content); i += 2 {
		pairs = append(pairs, kv{m.Content[i], m.Content[i+1]})
	}
	slices.SortStableFunc(pairs, func(a, b kv) int { return strings.Compare(a.k.Value, b.k.Value) })
	m.Content = m.Content[:0]
	for _, p := range pairs {
		m.Content = append(m.Content, p.k, p.v)
	}
}
