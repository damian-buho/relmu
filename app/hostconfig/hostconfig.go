// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package hostconfig reads the per-machine relmu config: palettes by path, targets, hooks and rings.
package hostconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/palette"
)

// PaletteRef locates a palette and names its default dark and light variants.
type PaletteRef struct {
	Path  string `yaml:"path" json:"path"`
	Dark  string `yaml:"dark,omitempty" json:"dark,omitempty"`
	Light string `yaml:"light,omitempty" json:"light,omitempty"`
}

// Markers bound the region of a user file a target owns.
type Markers struct {
	Start string `yaml:"start" json:"start"`
	End   string `yaml:"end" json:"end"`
}

// Target is one rendered file: palette, variant (a name, dark or light), format and where it goes.
type Target struct {
	Name    string            `yaml:"name" json:"name"`
	Palette string            `yaml:"palette" json:"palette"`
	Variant string            `yaml:"variant,omitempty" json:"variant,omitempty"`
	Format  string            `yaml:"format" json:"format"`
	Output  string            `yaml:"output" json:"output"`
	Markers *Markers          `yaml:"markers,omitempty" json:"markers,omitempty"`
	Hooks   [][]string        `yaml:"hooks,omitempty" json:"hooks,omitempty"`
	Options map[string]string `yaml:"options,omitempty" json:"options,omitempty"`
}

// Config is the host config file, schema v1.
type Config struct {
	Version  int                   `yaml:"version" json:"version"`
	Palettes map[string]PaletteRef `yaml:"palettes,omitempty" json:"palettes,omitempty"`
	Targets  []Target              `yaml:"targets,omitempty" json:"targets,omitempty"`
	Rings    map[string][]string   `yaml:"rings,omitempty" json:"rings,omitempty"`
	Defaults map[string]string     `yaml:"defaults,omitempty" json:"defaults,omitempty"`
}

// DefaultPath is `$XDG_CONFIG_HOME/relmu/config.yaml`, falling back to `$HOME/.config`.
func DefaultPath(getenv func(string) string) string {
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(getenv("HOME"), ".config")
	}
	return filepath.Join(base, "relmu", "config.yaml")
}

// Load reads a host config; a missing file is an empty config, never an error.
func Load(path string, getenv func(string) string) (*Config, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{Version: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(data, path, getenv)
}

// Parse decodes a host config strictly, expands `~/` in paths and checks every reference.
func Parse(data []byte, origin string, getenv func(string) string) (*Config, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var c Config
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("host config %s: %w", origin, err)
	}
	if c.Version != 1 {
		return nil, fmt.Errorf("host config %s: version %d, expected 1", origin, c.Version)
	}
	home := getenv("HOME")
	expand := func(p string) string {
		if rest, ok := strings.CutPrefix(p, "~/"); ok {
			return filepath.Join(home, rest)
		}
		return p
	}
	for n, p := range c.Palettes {
		p.Path = expand(p.Path)
		c.Palettes[n] = p
	}
	names := map[string]bool{}
	for i := range c.Targets {
		t := &c.Targets[i]
		t.Output = expand(t.Output)
		switch {
		case t.Name == "" || t.Format == "" || t.Output == "":
			return nil, fmt.Errorf("host config %s: target %d needs name, format and output", origin, i+1)
		case names[t.Name]:
			return nil, fmt.Errorf("host config %s: target name %s is used twice", origin, t.Name)
		case c.Palettes[t.Palette].Path == "":
			return nil, fmt.Errorf("host config %s: target %s names palette %q, which palettes does not list", origin, t.Name, t.Palette)
		case t.Markers != nil && (t.Markers.Start == "" || t.Markers.End == "" || t.Markers.Start == t.Markers.End):
			return nil, fmt.Errorf("host config %s: target %s needs two different markers", origin, t.Name)
		}
		names[t.Name] = true
		for _, h := range t.Hooks {
			if len(h) == 0 || h[0] == "" {
				return nil, fmt.Errorf("host config %s: target %s has an empty hook", origin, t.Name)
			}
		}
	}
	for ring, members := range c.Rings {
		for _, m := range members {
			pal, _, ok := strings.Cut(m, "/")
			if !ok || c.Palettes[pal].Path == "" {
				return nil, fmt.Errorf("host config %s: ring %s member %q is not <palette>/<variant> of a listed palette", origin, ring, m)
			}
		}
	}
	return &c, nil
}

// ForPalette returns the targets of one palette, in file order.
func (c *Config) ForPalette(name string) []Target {
	var out []Target
	for _, t := range c.Targets {
		if t.Palette == name {
			out = append(out, t)
		}
	}
	return out
}

// PaletteNamed is the name of the palettes entry whose path is path, compared as absolute paths.
func (c *Config) PaletteNamed(path string) (string, bool) {
	want, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	for _, n := range slices.Sorted(maps.Keys(c.Palettes)) {
		if got, err := filepath.Abs(c.Palettes[n].Path); err == nil && got == want {
			return n, true
		}
	}
	return "", false
}

// Variants are what target t renders of p: its named variant, or without one the dark and the light variant the palette has.
func (c *Config) Variants(t Target, p *palette.Palette) ([]string, error) {
	if t.Variant != "" {
		v, err := c.VariantName(t.Palette, t.Variant, p)
		return []string{v}, err
	}
	var out []string
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		v, err := c.VariantName(t.Palette, kind, p)
		if err != nil && slices.ContainsFunc(p.Variants, func(e palette.Entry[palette.VariantSpec]) bool { return e.Value.Kind == kind }) {
			return nil, err
		}
		if err == nil {
			out = append(out, v)
		}
	}
	return out, nil
}

// VariantName picks a variant of p: for dark or light the one the palette entry marks first; else the named variant; else the first of that kind.
func (c *Config) VariantName(paletteName, want string, p *palette.Palette) (string, error) {
	kind := want == palette.KindDark || want == palette.KindLight
	if kind {
		ref := c.Palettes[paletteName]
		if marked := map[string]string{palette.KindDark: ref.Dark, palette.KindLight: ref.Light}[want]; marked != "" {
			v, ok := p.Variants.Get(marked)
			if !ok || v.Kind != want {
				return "", fmt.Errorf("palette %s: host config marks %q as its %s variant, but it is no %s variant of the palette", paletteName, marked, want, want)
			}
			return marked, nil
		}
	}
	if _, ok := p.Variants.Get(want); ok {
		return want, nil
	}
	if !kind {
		names := make([]string, 0, len(p.Variants))
		for _, v := range p.Variants {
			names = append(names, v.Key)
		}
		return "", fmt.Errorf("palette %s has no variant %q (it has %s, or ask for dark or light)", paletteName, want, strings.Join(names, ", "))
	}
	i := slices.IndexFunc(p.Variants, func(e palette.Entry[palette.VariantSpec]) bool { return e.Value.Kind == want })
	if i < 0 {
		return "", fmt.Errorf("palette %s has no %s variant", paletteName, want)
	}
	return p.Variants[i].Key, nil
}
