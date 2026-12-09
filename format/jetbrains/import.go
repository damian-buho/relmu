// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
)

// parentsXML holds IntelliJ’s bundled Default and Darcula schemes, the parents a user scheme overrides.
//
//go:embed parents/DefaultColorSchemesManager.xml
var parentsXML []byte

// scheme is one `.icls` scheme or a bundled one.
type scheme struct {
	Name       string   `xml:"name,attr"`
	Parent     string   `xml:"parent_scheme,attr"`
	Colors     []option `xml:"colors>option"`
	Attributes []option `xml:"attributes>option"`
}

// option is a colour (`value`) or an attribute (`value` options, or `baseAttributes` naming another attribute).
type option struct {
	Name  string   `xml:"name,attr"`
	Value string   `xml:"value,attr"`
	Base  string   `xml:"baseAttributes,attr"`
	Inner []option `xml:"value>option"`
}

var parents = sync.OnceValues(func() (map[string]*scheme, error) {
	var doc struct {
		Schemes []*scheme `xml:"scheme"`
	}
	if err := xml.Unmarshal(parentsXML, &doc); err != nil {
		return nil, err
	}
	out := map[string]*scheme{}
	for _, s := range doc.Schemes {
		out[s.Name] = s
	}
	return out, nil
})

// Importer reads a JetBrains `.icls`, filling what it leaves out from its parent scheme (Default or Darcula).
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return "jetbrains" }

// Extensions is the scheme suffix.
func (Importer) Extensions() []string { return []string{".icls"} }

// Import reads the options the exporter writes; the scheme’s own values claim tags before inherited ones, attributes before colours, then table order. The kind follows the nearest bundled parent.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	var own scheme
	if err := xml.Unmarshal(data, &own); err != nil {
		return nil, fmt.Errorf("jetbrains: %w", err)
	}
	ps, err := parents()
	if err != nil {
		return nil, fmt.Errorf("jetbrains: bundled parents: %w", err)
	}
	chain := []*scheme{&own}
	for p := strings.TrimPrefix(own.Parent, "_@user_"); p != ""; {
		ps, ok := ps[p]
		if !ok {
			log.Info("parent scheme not bundled, its values stay unknown", "parent", p)
			break
		}
		chain = append(chain, ps)
		p = ps.Parent
	}
	var s format.Scheme
	for _, ps := range slices.Backward(chain[1:]) {
		for k, name := range table.Parents {
			if ps.Name == name {
				s.Kind = k
			}
		}
	}
	r := resolver{chain: chain}
	type candidate struct {
		depth          int
		name, raw, tag string
	}
	var cands []candidate
	for _, a := range table.Attributes {
		fields, depth := r.attribute(a[0], nil)
		cands = append(cands, candidate{depth, a[0] + "-fg", fields["FOREGROUND"], a[1]}, candidate{depth, a[0] + "-bg", fields["BACKGROUND"], a[2]})
	}
	for _, e := range table.Effects {
		fields, depth := r.attribute(e[0], nil)
		cands = append(cands, candidate{depth, e[0] + "-effect", fields["EFFECT_COLOR"], e[1]})
	}
	for _, c := range table.Colors {
		raw, depth := r.color(c[0])
		cands = append(cands, candidate{depth, c[0], raw, c[1]})
	}
	slices.SortStableFunc(cands, func(a, b candidate) int { return a.depth - b.depth })
	for _, c := range cands {
		if c.raw == "" || c.tag == "" {
			continue
		}
		col, err := parseHex(c.raw)
		if err != nil {
			return nil, fmt.Errorf("jetbrains: %s: %w", c.name, err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: c.name, Color: col, Serves: []string{c.tag}})
	}
	p, err := format.NewPalette(own.Name, s)
	if err != nil {
		return nil, fmt.Errorf("jetbrains: %w", err)
	}
	p.Name = format.BaseName(own.Name, p.Variants[0].Key)
	log.Debug("jetbrains scheme read", "name", own.Name, "parent", own.Parent, "chain", len(chain), "kind", p.Variants[0].Key, "slots", len(s.Slots))
	return p, nil
}

// resolver looks options up in the scheme, then its parents.
type resolver struct {
	chain []*scheme
}

// color is the first value of name in the chain and the depth it came from (0 is the scheme itself).
func (r resolver) color(name string) (string, int) {
	for depth, s := range r.chain {
		for _, o := range s.Colors {
			if o.Name == name {
				return o.Value, depth
			}
		}
	}
	return "", len(r.chain)
}

// attribute is the first definition of name in the chain and its depth, following baseAttributes; seen stops a loop.
func (r resolver) attribute(name string, seen []string) (map[string]string, int) {
	for depth, s := range r.chain {
		for _, o := range s.Attributes {
			if o.Name != name {
				continue
			}
			if len(o.Inner) == 0 && o.Base != "" && !slices.Contains(seen, o.Base) {
				fields, _ := r.attribute(o.Base, append(seen, name))
				return fields, depth
			}
			out := map[string]string{}
			for _, in := range o.Inner {
				out[in.Name] = in.Value
			}
			return out, depth
		}
	}
	return nil, len(r.chain)
}

// parseHex reads IntelliJ’s colour hex, which drops leading zeros (`0` is black, `ff` blue).
func parseHex(s string) (color.Color, error) {
	if len(s) > 6 {
		return color.Color{}, fmt.Errorf("%q is not a 6-digit RGB hex", s)
	}
	return color.Parse("#" + strings.Repeat("0", 6-len(s)) + s)
}
