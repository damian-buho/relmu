// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package base16

import (
	"bytes"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// txtar reads a txtar archive into a file system; the leading comment is dropped.
func txtar(data []byte) fstest.MapFS {
	files := fstest.MapFS{}
	var name string
	for line := range bytes.Lines(data) {
		if m := regexp.MustCompile(`^-- (.+) --\n$`).FindSubmatch(line); m != nil {
			name = string(m[1])
			files[name] = &fstest.MapFile{}
			continue
		}
		if name != "" {
			files[name].Data = append(files[name].Data, line...)
		}
	}
	return files
}

func resolve(t *testing.T, fixture string) *palette.Theme {
	t.Helper()
	p, err := Importer{}.Import(importtest.Fixture(t, "base16", fixture))
	if err != nil {
		t.Fatal(err)
	}
	return importtest.Resolve(t, p)
}

// Every base16 and base24 tinted-terminal template renders Catppuccin Mocha byte for byte as the Tinted builder did.
func TestTemplates_TintedTerminalParity(t *testing.T) {
	repo := txtar(importtest.Fixture(t, "tinted-terminal", "catppuccin-mocha.txtar"))
	for _, system := range []string{systemBase16, systemBase24} {
		got, err := Templates{Repo: repo}.Export(resolve(t, system+"-catppuccin-mocha.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		ours := func(name string) bool {
			return strings.Contains(name, "/"+system+"-") || strings.HasPrefix(name, "themes/st/st-"+system+"-")
		}
		want := map[string]bool{}
		for name := range repo {
			if ours(name) {
				want[name] = true
			}
		}
		maps.DeleteFunc(got, func(name string, _ []byte) bool { return !ours(name) })
		if len(want) < 20 || !slices.Equal(slices.Sorted(maps.Keys(want)), slices.Sorted(maps.Keys(got))) {
			t.Fatalf("%s: rendered %v, builder wrote %v", system, slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
		}
		for name := range want {
			if !bytes.Equal(got[name], repo[name].Data) {
				t.Errorf("%s differs:\n%s", name, got[name])
			}
		}
	}
}

// strip drops the YAML line comments a scheme names its colours with.
func strip(data []byte) []byte {
	return regexp.MustCompile(` # [^\n]*`).ReplaceAll(data, nil)
}

// A scheme survives import → export, comments aside.
func TestExport_RoundTrip(t *testing.T) {
	for _, system := range []string{systemBase16, systemBase24} {
		name := system + "-catppuccin-mocha.yaml"
		files, err := Exporter{System: system}.Export(resolve(t, name))
		if err != nil {
			t.Fatal(err)
		}
		if want := strip(importtest.Fixture(t, "base16", name)); !bytes.Equal(files[name], want) {
			t.Errorf("%s round trip:\n%s", name, files[name])
		}
	}
}

// A relmu palette exports both variants, named after each; roleless slots take the export table’s tag.
func TestExport_Deus(t *testing.T) {
	th := deustest.Theme(t)
	files, err := Exporter{System: systemBase24}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, []string{"base24-deus-dark.yaml", "base24-deus-light.yaml"}) {
		t.Fatalf("files %v", got)
	}
	dark := th.Variants[0]
	for slot, tag := range map[string]string{"base00": "bg", "base05": "fg", "base0F": "brown", "base10": "bg-darker", "base11": "bg-darkest", "base12": "bright-red"} {
		c, err := dark.Pick(tag)
		if err != nil {
			t.Fatal(err)
		}
		if line := "  " + slot + ": \"" + c.Hex() + "\"\n"; !bytes.Contains(files["base24-deus-dark.yaml"], []byte(line)) {
			t.Errorf("%s is not %s:\n%s", slot, tag, files["base24-deus-dark.yaml"])
		}
	}
	if !bytes.HasPrefix(files["base24-deus-dark.yaml"], []byte("system: \"base24\"\nname: \"Deus Dark\"\ndescription: \"Black and gold, white and amber.\"\nvariant: \"dark\"\n")) {
		t.Errorf("head:\n%s", files["base24-deus-dark.yaml"])
	}
	if _, err := (Exporter{System: "tinted8"}).Export(th); err == nil {
		t.Error("tinted8 export accepted")
	}
}

// Slugify examples from the builder spec, plus digits, dashes and non-Latin letters.
func TestScheme_Slug(t *testing.T) {
	for name, want := range map[string]string{
		"Tomorrow Night": "tomorrow-night", "Rosé Pine": "rose-pine", "Default (Dark)": "default-dark",
		"Gruvbox dark, hard": "gruvbox-dark-hard", "Base2Tone-Lake": "base2tone-lake", "Ночь": "",
	} {
		if got := (Scheme{Name: name}).Slug(); got != want {
			t.Errorf("Slug(%q) = %q, want %q", name, got, want)
		}
	}
}

// The builder variables of one slot, on black, white and a mixed colour.
func TestScheme_Context(t *testing.T) {
	ctx := resolveContext(t)
	for k, want := range map[string]string{
		"base00-hex": "1e1e2e", "base00-hex-bgr": "2e1e1e", "base00-hex-b": "2e", "base00-rgb-r": "30",
		"base00-rgb16-b": "11822", "base00-dec-r": "0.11764706", "base00-dec-b": "0.18039216",
		"scheme-slug-underscored": "catppuccin_mocha", "scheme-system": "base16", "scheme-variant": "dark",
	} {
		if ctx[k] != want {
			t.Errorf("%s = %v, want %s", k, ctx[k], want)
		}
	}
	if ctx["scheme-is-dark-variant"] != true || ctx["scheme-is-light-variant"] != nil {
		t.Error("variant flags")
	}
	edge := map[string]any{}
	channels(edge, "x", color.MustParse("#000000"))
	channels(edge, "y", color.MustParse("#ffffff"))
	for k, want := range map[string]string{"x-dec-r": "0.00000000", "x-rgb16-g": "0", "y-dec-g": "1.00000000", "y-rgb16-b": "65535", "y-hex-bgr": "ffffff"} {
		if edge[k] != want {
			t.Errorf("%s = %v, want %s", k, edge[k], want)
		}
	}
}

func resolveContext(t *testing.T) map[string]any {
	t.Helper()
	s, err := Schemes(resolve(t, "base16-catppuccin-mocha.yaml"), systemBase16)
	if err != nil {
		t.Fatal(err)
	}
	return s[0].Context()
}

// Bad repositories fail naming the template: escaping paths, collisions, unknown keys, missing files.
func TestTemplates_Errors(t *testing.T) {
	th := resolve(t, "base16-catppuccin-mocha.yaml")
	tpl := &fstest.MapFile{Data: []byte("{{base00-hex}}\n")}
	for config, want := range map[string]string{
		"a:\n  filename: ../x\n":                                     "outside the output directory",
		"a:\n  filename: /etc/x\n":                                   "outside the output directory",
		"a:\n  filename: x\nb:\n  filename: x\n":                     "templates a and b both write x",
		"a:\n  filename: x\n  colour: red\n":                         "field colour not found",
		"c:\n  filename: x\n":                                        "templates/c.mustache",
		"a:\n  filename: x\n  supported-systems: [tinted8]\nc: {}\n": "templates/c.mustache",
	} {
		repo := fstest.MapFS{"templates/config.yaml": {Data: []byte(config)}, "templates/a.mustache": tpl, "templates/b.mustache": tpl}
		if _, err := (Templates{Repo: repo}).Export(th); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", config, err, want)
		}
	}
	if _, err := (Templates{Repo: fstest.MapFS{}, Root: "emptytpl"}).Export(th); err == nil || !strings.Contains(err.Error(), "emptytpl/templates/config.yaml: does not exist") {
		t.Errorf("missing repository: %v", err)
	}
	repo := fstest.MapFS{"templates/config.yaml": {Data: []byte("a:\n  extension: .conf\n  output: out\n")}, "templates/a.mustache": tpl}
	files, err := Templates{Repo: repo}.Export(th)
	if err != nil || string(files["out/base16-catppuccin-mocha.conf"]) != "1e1e2e\n" {
		t.Errorf("legacy path: %v %v", files, err)
	}
}

// base24’s darker backgrounds serve bg-darker and bg-darkest, so another base24 export keeps them; a base16 palette derives them darker than bg.
func TestBase24_DarkerBackgrounds(t *testing.T) {
	mocha := resolve(t, "base24-catppuccin-mocha.yaml").Variants[0]
	darker, err := mocha.Pick("bg-darker")
	if err != nil {
		t.Fatal(err)
	}
	darkest, err := mocha.Pick("bg-darkest")
	if err != nil {
		t.Fatal(err)
	}
	if want := importtest.Fixture(t, "base16", "base24-catppuccin-mocha.yaml"); !bytes.Contains(want, []byte("base10: \""+darker.Hex())) || !bytes.Contains(want, []byte("base11: \""+darkest.Hex())) {
		t.Errorf("bg-darker %s, bg-darkest %s are not base10 and base11", darker.Hex(), darkest.Hex())
	}
	th := resolve(t, "base16-catppuccin-mocha.yaml")
	files, err := Exporter{System: systemBase24}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	darker, err = th.Variants[0].Pick("bg-darker")
	if err != nil {
		t.Fatal(err)
	}
	darkest, err = th.Variants[0].Pick("bg-darkest")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if !bytes.Contains(data, []byte("base10: \""+darker.Hex())) || !bytes.Contains(data, []byte("base11: \""+darkest.Hex())) {
			t.Errorf("%s: base10 and base11 are not bg-darker %s and bg-darkest %s:\n%s", name, darker.Hex(), darkest.Hex(), data)
		}
	}
}
