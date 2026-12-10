// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package format holds the importer and exporter contracts, their registry and the marker-region writer.
package format

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/palette"
)

// ErrBelowTier marks an export refused because a colour pair misses its tier.
var ErrBelowTier = errors.New("below tier")

// Exporter renders a resolved theme into files, keyed by file name.
type Exporter interface {
	Name() string
	Export(t *palette.Theme) (map[string][]byte, error)
}

// Configurable is an exporter taking per-target options (host-config `options`, `convert --option`).
type Configurable interface {
	Configure(options map[string]string) (Exporter, error)
}

// Configure applies options to e; an exporter taking none refuses any, so a typo never passes silently.
func Configure(e Exporter, options map[string]string) (Exporter, error) {
	if c, ok := e.(Configurable); ok {
		return c.Configure(options)
	}
	if len(options) > 0 {
		return nil, fmt.Errorf("format %s takes no options, got %s", e.Name(), strings.Join(slices.Sorted(keys(options)), ", "))
	}
	return e, nil
}

// Gamuted is an exporter whose files show a gamut wider than sRGB.
type Gamuted interface {
	Gamut() *color.RGBSpace
}

// GamutOf is the gamut an exporter’s files show: the declared one, else sRGB.
func GamutOf(e Exporter) *color.RGBSpace {
	if g, ok := e.(Gamuted); ok && g.Gamut() != nil {
		return g.Gamut()
	}
	return color.SRGBSpace
}

// Importer reads one app’s theme file into a palette; Extensions are the file suffixes it claims, dot included.
type Importer interface {
	Name() string
	Extensions() []string
	Import(data []byte) (*palette.Palette, error)
}

// Registry finds importers and exporters by format name.
type Registry struct {
	exporters map[string]Exporter
	importers map[string]Importer
}

// NewRegistry registers every exporter and importer; a name used twice is an error.
func NewRegistry(exporters []Exporter, importers []Importer) (*Registry, error) {
	r := &Registry{exporters: map[string]Exporter{}, importers: map[string]Importer{}}
	for _, e := range exporters {
		if _, dup := r.exporters[e.Name()]; dup {
			return nil, fmt.Errorf("exporter %s is registered twice", e.Name())
		}
		r.exporters[e.Name()] = e
	}
	for _, i := range importers {
		if _, dup := r.importers[i.Name()]; dup {
			return nil, fmt.Errorf("importer %s is registered twice", i.Name())
		}
		r.importers[i.Name()] = i
	}
	return r, nil
}

// Exporter returns the exporter of a format, or an error listing the known ones.
func (r *Registry) Exporter(name string) (Exporter, error) {
	if e, ok := r.exporters[name]; ok {
		return e, nil
	}
	return nil, fmt.Errorf("no exporter for format %q (known: %s)", name, strings.Join(r.ExporterNames(), ", "))
}

// Importer returns the importer of a format, or an error listing the known ones.
func (r *Registry) Importer(name string) (Importer, error) {
	if i, ok := r.importers[name]; ok {
		return i, nil
	}
	return nil, fmt.Errorf("no importer for format %q (known: %s)", name, strings.Join(slices.Sorted(keys(r.importers)), ", "))
}

// Sniffer is an importer that tells its files from others sharing a suffix.
type Sniffer interface {
	Sniff(data []byte) bool
}

// ImporterFor returns the importer claiming the file’s suffix, case-insensitively: the longest suffix first, and
// among importers sharing it, the first by name that does not sniff or whose Sniff accepts data.
func (r *Registry) ImporterFor(path string, data []byte) (Importer, error) {
	lower := strings.ToLower(path)
	type claim struct {
		ext int
		im  Importer
	}
	var claims []claim
	for _, name := range slices.Sorted(keys(r.importers)) {
		for _, ext := range r.importers[name].Extensions() {
			if strings.HasSuffix(lower, strings.ToLower(ext)) {
				claims = append(claims, claim{len(ext), r.importers[name]})
			}
		}
	}
	slices.SortStableFunc(claims, func(a, b claim) int { return b.ext - a.ext })
	for _, c := range claims {
		if s, ok := c.im.(Sniffer); !ok || s.Sniff(data) {
			return c.im, nil
		}
	}
	return nil, fmt.Errorf("no importer claims %q; name the format with --from (known: %s)", path, strings.Join(slices.Sorted(keys(r.importers)), ", "))
}

// ImporterNames lists the importers by name, sorted.
func (r *Registry) ImporterNames() []string { return slices.Sorted(keys(r.importers)) }

// ExporterNames lists the exporters by name, sorted.
func (r *Registry) ExporterNames() []string { return slices.Sorted(keys(r.exporters)) }

func keys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// MustTable decodes an exporter’s embedded JSON table strictly; a malformed embed is a build defect.
func MustTable[T any](data []byte) T {
	var t T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		panic(fmt.Sprintf("embedded format table: %v", err))
	}
	return t
}

// Picker answers tags of one variant and keeps the first error, so a template reads straight.
type Picker struct {
	V   *palette.Variant
	Err error
	// See, when set, transforms every picked colour (a colour-vision simulation).
	See func(color.Color) color.Color
}

// Pick is the tag’s colour; after an error it returns the zero colour.
func (p *Picker) Pick(tag string) color.Color {
	if p.Err != nil {
		return color.Color{}
	}
	c, err := p.V.Pick(tag)
	if err != nil {
		p.Err = fmt.Errorf("variant %s: %w", p.V.Name, err)
	}
	if p.See != nil {
		return p.See(c)
	}
	return c
}

// Hex is the tag’s colour as lowercase #rrggbb.
func (p *Picker) Hex(tag string) string { return p.Pick(tag).Hex() }

// Title capitalises each word of a variant name, as Python’s str.title does for ASCII names.
func Title(s string) string {
	out, start := []rune(s), true
	for i, r := range out {
		if start {
			out[i] = unicode.ToUpper(r)
		} else {
			out[i] = unicode.ToLower(r)
		}
		start = !unicode.IsLetter(r)
	}
	return string(out)
}

// WriteRegion replaces the lines between the start and end marker lines of existing with content; without markers it appends them.
func WriteRegion(existing []byte, start, end string, content []byte) ([]byte, error) {
	lines := bytes.SplitAfter(existing, []byte("\n"))
	find := func(marker string, from int) []int {
		var at []int
		for i := from; i < len(lines); i++ {
			if strings.TrimSpace(string(lines[i])) == marker {
				at = append(at, i)
			}
		}
		return at
	}
	region := append([]byte(start+"\n"), content...)
	if len(content) > 0 && !bytes.HasSuffix(content, []byte("\n")) {
		region = append(region, '\n')
	}
	region = append(region, end+"\n"...)
	s, e := find(start, 0), find(end, 0)
	switch {
	case len(s) == 0 && len(e) == 0:
		out := slices.Clone(existing)
		if len(out) > 0 && !bytes.HasSuffix(out, []byte("\n")) {
			out = append(out, '\n')
		}
		return append(out, region...), nil
	case len(s) != 1 || len(e) != 1:
		return nil, fmt.Errorf("markers %q and %q must each appear once, found %d and %d", start, end, len(s), len(e))
	case e[0] < s[0]:
		return nil, fmt.Errorf("end marker %q comes before start marker %q", end, start)
	}
	out := bytes.Join(lines[:s[0]], nil)
	out = append(out, region...)
	return append(out, bytes.Join(lines[e[0]+1:], nil)...), nil
}
