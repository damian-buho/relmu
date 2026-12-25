// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package hostconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
)

const (
	homeVar      = "HOME"
	highContrast = "dark-high-contrast"
	deus         = "deus"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaultPath(t *testing.T) {
	if got := DefaultPath(env(map[string]string{"XDG_CONFIG_HOME": "/x", homeVar: "/h"})); got != "/x/relmu/config.yaml" {
		t.Errorf("XDG: %s", got)
	}
	if got := DefaultPath(env(map[string]string{homeVar: "/h"})); got != "/h/.config/relmu/config.yaml" {
		t.Errorf("HOME: %s", got)
	}
}

func TestLoad_MissingIsEmpty(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "none.yaml"), env(nil))
	if err != nil || len(c.Targets) != 0 || c.Version != 1 {
		t.Errorf("config %+v, err %v", c, err)
	}
}

const good = `version: 1
palettes:
  deus: { path: ~/palettes/deus.yaml, dark: dark-high-contrast }
targets:
  - { name: konsole, palette: deus, variant: dark, format: konsole, output: ~/.local/share/konsole/Deus.colorscheme, hooks: [[konsole-reload]] }
  - { name: shell, palette: deus, variant: light, format: env, output: ~/.bashrc, markers: { start: "# relmu start", end: "# relmu end" } }
rings:
  daynight: [deus/dark, deus/light]
`

func TestParse_Good(t *testing.T) {
	c, err := Parse([]byte(good), "t", env(map[string]string{homeVar: "/h"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Palettes[deus].Path != "/h/palettes/deus.yaml" || c.Targets[0].Output != "/h/.local/share/konsole/Deus.colorscheme" {
		t.Errorf("paths not expanded: %+v", c)
	}
	if got := c.ForPalette(deus); len(got) != 2 || got[1].Markers.Start != "# relmu start" {
		t.Errorf("targets = %+v", got)
	}
}

func TestParse_Errors(t *testing.T) {
	cases := map[string]string{
		"version: 2\n": "version 2",
		"version: 1\ntargets: [{name: a, palette: p, variant: dark, format: f}]\n":                                                                                            "needs name, format and output",
		"version: 1\ntargets: [{name: a, palette: p, variant: dark, format: f, output: o}]\n":                                                                                 "names palette \"p\"",
		"version: 1\npalettes: {p: {path: x}}\ntargets: [{name: a, palette: p, variant: d, format: f, output: o}, {name: a, palette: p, variant: d, format: f, output: o}]\n": "used twice",
		"version: 1\npalettes: {p: {path: x}}\ntargets: [{name: a, palette: p, variant: d, format: f, output: o, markers: {start: m, end: m}}]\n":                             "two different markers",
		"version: 1\npalettes: {p: {path: x}}\ntargets: [{name: a, palette: p, variant: d, format: f, output: o, hooks: [[]]}]\n":                                             "empty hook",
		"version: 1\nrings: {r: [nope]}\n": "not <palette>/<variant>",
		"version: 1\nextra: 1\n":           "field extra not found",
	}
	for in, want := range cases {
		if _, err := Parse([]byte(in), "t", env(nil)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", in, err, want)
		}
	}
}

// A target asking for dark takes the variant the host config marks; unmarked, the first dark one.
func TestVariantName(t *testing.T) {
	p, err := palette.Parse([]byte(`version: 1
name: deus
colors: {s: "#808080"}
variants:
  dark: { kind: dark, tone: {normal: s, bright: s}, colors: {} }
  light: { kind: light, tone: {normal: s, bright: s}, colors: {} }
  dark-high-contrast: { kind: dark, tone: {normal: s, bright: s}, colors: {} }
`), "t")
	if err != nil {
		t.Fatal(err)
	}
	marked := &Config{Palettes: map[string]PaletteRef{deus: {Path: "x", Dark: highContrast}}}
	plain := &Config{Palettes: map[string]PaletteRef{deus: {Path: "x"}}}
	wrong := &Config{Palettes: map[string]PaletteRef{deus: {Path: "x", Dark: palette.KindLight}}}
	cases := []struct {
		c        *Config
		want     string
		got, err string
	}{
		{marked, palette.KindDark, highContrast, ""},
		{plain, palette.KindDark, palette.KindDark, ""},
		{marked, palette.KindLight, palette.KindLight, ""},
		{marked, highContrast, highContrast, ""},
		{plain, "dim", "", "no variant \"dim\""},
		{wrong, palette.KindDark, "", "no dark variant of the palette"},
	}
	for _, c := range cases {
		got, err := c.c.VariantName(deus, c.want, p)
		switch {
		case c.err == "" && (err != nil || got != c.got):
			t.Errorf("%s: %q %v, want %q", c.want, got, err, c.got)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: %v, want %q", c.want, err, c.err)
		}
	}
}

// A target without a variant renders the marked or first dark variant, then the light one; a dark-only palette gives one.
func TestVariants(t *testing.T) {
	p, err := palette.Parse([]byte(`version: 1
name: deus
colors: {s: "#808080"}
variants:
  dark: { kind: dark, tone: {normal: s, bright: s}, colors: {} }
  light: { kind: light, tone: {normal: s, bright: s}, colors: {} }
  dark-high-contrast: { kind: dark, tone: {normal: s, bright: s}, colors: {} }
`), "t")
	if err != nil {
		t.Fatal(err)
	}
	darkOnly, err := palette.Parse([]byte(`version: 1
name: deus
colors: {s: "#808080"}
variants:
  night: { kind: dark, tone: {normal: s, bright: s}, colors: {} }
`), "t")
	if err != nil {
		t.Fatal(err)
	}
	marked := &Config{Palettes: map[string]PaletteRef{deus: {Path: "x", Dark: highContrast}}}
	wrong := &Config{Palettes: map[string]PaletteRef{deus: {Path: "x", Dark: palette.KindLight}}}
	cases := []struct {
		c       *Config
		p       *palette.Palette
		variant string
		want    string
		err     string
	}{
		{marked, p, "", highContrast + ",light", ""},
		{marked, p, palette.KindDark, highContrast, ""},
		{marked, p, palette.KindLight, "light", ""},
		{&Config{Palettes: map[string]PaletteRef{deus: {Path: "x"}}}, darkOnly, "", "night", ""},
		{wrong, p, "", "", "no dark variant of the palette"},
		{marked, p, "dim", "", `no variant "dim"`},
		{marked, p, AllVariants, "dark,light," + highContrast, ""},
		{marked, darkOnly, AllVariants, "night", ""},
	}
	for _, c := range cases {
		got, err := c.c.Variants(Target{Palette: deus, Variant: c.variant}, c.p)
		switch {
		case c.err == "" && (err != nil || strings.Join(got, ",") != c.want):
			t.Errorf("%q: %v %v, want %s", c.variant, got, err, c.want)
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%q: %v, want %q", c.variant, err, c.err)
		}
	}
}

func TestPaletteNamed(t *testing.T) {
	dir := t.TempDir()
	c := &Config{Palettes: map[string]PaletteRef{"a": {Path: dir + "/a.yaml"}, "b": {Path: dir + "/sub/../b.yaml"}}}
	for path, want := range map[string]string{dir + "/a.yaml": "a", dir + "/b.yaml": "b", dir + "/c.yaml": ""} {
		if got, ok := c.PaletteNamed(path); got != want || ok != (want != "") {
			t.Errorf("PaletteNamed(%s) = %q, %v; want %q", path, got, ok, want)
		}
	}
}

// The published schema lists exactly the fields Config, PaletteRef and Target decode.
func TestSchema_MatchesConfig(t *testing.T) {
	data, err := os.ReadFile("../../schema/config-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Defs       map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for what, c := range map[string]struct {
		props map[string]json.RawMessage
		typ   reflect.Type
	}{
		"config":  {doc.Properties, reflect.TypeFor[Config]()},
		"palette": {doc.Defs["palette"].Properties, reflect.TypeFor[PaletteRef]()},
		"target":  {doc.Defs["target"].Properties, reflect.TypeFor[Target]()},
	} {
		var got []string
		for k := range c.props {
			got = append(got, k)
		}
		slices.Sort(got)
		var want []string
		for f := range c.typ.Fields() {
			want = append(want, strings.Split(f.Tag.Get("yaml"), ",")[0])
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: schema %v, Go %v", what, got, want)
		}
	}
}

func TestLoad_File(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err := Load(path, env(map[string]string{homeVar: "/h"})); err != nil || len(c.Targets) != 2 {
		t.Errorf("%+v %v", c, err)
	}
	if _, err := Load(dir, env(nil)); err == nil {
		t.Error("a directory loaded as a config")
	}
}

// Add keeps comments and other entries, replaces a same-named palette or target and parses back.
func TestAdd(t *testing.T) {
	old := "# mine\nversion: 1\npalettes:\n  a: {path: /a.yaml} # keep\ntargets:\n  - {name: x, palette: a, format: kitty, output: /x}\n  - {name: y, palette: a, format: kitty, output: /y}\n"
	out, err := Add([]byte(old), "b", PaletteRef{Path: "/b.yaml"}, []Target{
		{Name: "x", Palette: "b", Format: "zed", Output: "/z", Variant: AllVariants},
		{Name: "w", Palette: "b", Format: "foot", Output: "/w"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# mine", "# keep", "a: {path: /a.yaml}", "b: {path: /b.yaml}", "{name: x, palette: b, variant: all, format: zed, output: /z}", "{name: y,", "{name: w,"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	c, err := Parse(out, "t", env(nil))
	if err != nil || len(c.Targets) != 3 || c.Targets[0].Format != "zed" {
		t.Errorf("parsed %+v, %v from\n%s", c, err, out)
	}
	for _, empty := range []string{"", "# only a comment\n"} {
		out, err := Add([]byte(empty), "b", PaletteRef{Path: "/b.yaml"}, []Target{{Name: "w", Palette: "b", Format: "foot", Output: "/w"}})
		if err != nil {
			t.Fatal(err)
		}
		if c, err := Parse(out, "t", env(nil)); err != nil || len(c.Targets) != 1 {
			t.Errorf("from %q: %+v, %v\n%s", empty, c, err, out)
		}
	}
	if _, err := Add([]byte("- a\n"), "b", PaletteRef{}, nil); err == nil {
		t.Error("Add took a list")
	}
	if _, err := Add([]byte("a: [\n"), "b", PaletteRef{}, nil); err == nil {
		t.Error("Add took broken YAML")
	}
	replaced, err := Add(out, "a", PaletteRef{Path: "/a2.yaml"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := Parse(replaced, "t", env(nil)); err != nil || c.Palettes["a"].Path != "/a2.yaml" {
		t.Errorf("palette not replaced: %+v, %v\n%s", c, err, replaced)
	}
	if _, err := Add([]byte("version: 1\npalettes: {a: {path: /a}}\ntargets: [oops]\n"), "b", PaletteRef{Path: "/b"}, []Target{{Name: "w", Palette: "b", Format: "f", Output: "/w"}}); err != nil {
		t.Errorf("Add over non-mapping target: %v", err)
	}
}
