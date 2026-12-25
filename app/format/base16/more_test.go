// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package base16

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

const (
	templatesConfig = "templates/config.yaml"
	templatesA      = "templates/a.mustache"
)

func TestExporter_NameAndDuplicate(t *testing.T) {
	if got := (Exporter{System: systemBase16}).Name(); got != systemBase16 {
		t.Errorf("Name = %q", got)
	}
	th := resolve(t, "base16-catppuccin-mocha.yaml")
	th.Variants = []*palette.Variant{th.Variants[0], th.Variants[0]}
	if _, err := (Exporter{System: systemBase16}).Export(th); err == nil || !strings.Contains(err.Error(), "two variants write") {
		t.Errorf("duplicate variants: %v", err)
	}
	if got := first(th.Variants[0], []string{"zzz-a", "zzz-b"}); got != "zzz-b" {
		t.Errorf("first fallback = %q", got)
	}
}

func TestTemplates_MoreErrors(t *testing.T) {
	if got := (Templates{}).Name(); got != "tinted" {
		t.Errorf("Name = %q", got)
	}
	pe := &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}
	if got := (Templates{Root: "root"}).named("a/b", pe); !strings.Contains(got.Error(), "root/a/b: permission denied") {
		t.Errorf("named PathError = %v", got)
	}
	if got := (Templates{Root: "root"}).named("a", errors.New("boom")); !strings.Contains(got.Error(), "root/a: boom") {
		t.Errorf("named plain = %v", got)
	}
	th := resolve(t, "base16-catppuccin-mocha.yaml")
	for config, mustache := range map[string]string{
		"a:\n  filename: x\n":      "{{",
		"a:\n  filename: \"{{\"\n": "x",
	} {
		repo := fstest.MapFS{
			templatesConfig: {Data: []byte(config)},
			templatesA:      {Data: []byte(mustache)},
		}
		if _, err := (Templates{Repo: repo}).Export(th); err == nil {
			t.Errorf("config %q mustache %q: no error", config, mustache)
		}
	}
}

func TestImport_MoreBranches(t *testing.T) {
	_ = (Importer{}).WithVocabulary(nil)
	if (Importer{}).Sniff([]byte("a: [")) {
		t.Error("invalid YAML sniffed true")
	}
	for doc, want := range map[string]bool{
		"palette: {base00: '#000'}\n": true,
		"scheme: {name: x}\n":         true,
		"base00: '#000'\n":            true,
		"name: plain\n":               false,
	} {
		if got := (Importer{}).Sniff([]byte(doc)); got != want {
			t.Errorf("Sniff(%q) = %v, want %v", doc, got, want)
		}
	}
	good := importtest.Fixture(t, "base16", "base16-catppuccin-mocha.yaml")
	bad := strings.Replace(string(good), "#1e1e2e", "zzz", 1)
	if _, err := (Importer{}).Import([]byte(bad)); err == nil || !strings.Contains(err.Error(), "base00") {
		t.Errorf("invalid slot hex: %v", err)
	}
	base24 := strings.Replace(string(importtest.Fixture(t, "base16", "base24-catppuccin-mocha.yaml")), "system: \"base24\"\n", "", 1)
	if _, err := (Importer{}).Import([]byte(base24)); err != nil {
		t.Errorf("base24 without system: %v", err)
	}
	for _, tc := range []struct{ in, want string }{
		{"scheme: {supports: [1]}\n", "tinted8: scheme:"},
		{"scheme: {name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\nui: {global: [1]}\n", "tinted8: ui:"},
		{"scheme: {name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\nui: {global: {normal: {background: zz}}}\nsyntax: {keyword: zz}\n", "ui-global-normal-background"},
		{"scheme: {name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\nsyntax: {keyword: zz}\n", "syntax-keyword"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error %v, want %q", tc.in, err, tc.want)
		}
	}
	slugDoc := "scheme: {slug: my-slug}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\n"
	p, err := (Importer{}).Import([]byte(slugDoc))
	if err != nil || p.Name != "my-slug" {
		t.Errorf("slug fallback: %+v, %v", p, err)
	}
}

// themeWithoutHues resolves a two-colour palette under a vocabulary with hues (and their bright twins) struck from
// the hue list, the tag order and every fallback chain, so no picker can reach them.
func themeWithoutHues(t *testing.T, names ...string) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	drop := map[string]bool{}
	for _, n := range names {
		drop[n] = true
	}
	vocab.Hues = slices.DeleteFunc(slices.Clone(vocab.Hues), func(h vocabulary.Hue) bool { return drop[h.Name] })
	vocab.Order = slices.DeleteFunc(slices.Clone(vocab.Order), func(s string) bool { return drop[s] || drop[strings.TrimPrefix(s, "bright-")] })
	for s := range drop {
		delete(vocab.Fallback, s)
		delete(vocab.Tiers, s)
	}
	for k, vs := range vocab.Fallback {
		vocab.Fallback[k] = slices.DeleteFunc(vs, func(s string) bool { return drop[s] })
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func TestSchemes_MissingHues(t *testing.T) {
	th := themeWithoutHues(t, "brown", "orange", "red")
	if _, err := Schemes(th, systemBase16); err == nil {
		t.Error("schemes without brown, orange or red succeeded")
	}
	if _, err := (Exporter{System: systemBase16}).Export(th); err == nil {
		t.Error("export without brown, orange or red succeeded")
	}
	repo := fstest.MapFS{
		templatesConfig: {Data: []byte("a:\n  filename: x\n")},
		templatesA:      {Data: []byte("x")},
	}
	if _, err := (Templates{Repo: repo}).Export(th); err == nil {
		t.Error("templates without brown, orange or red succeeded")
	}
}

func TestImport_Tinted8BadSyntaxColour(t *testing.T) {
	doc := "scheme: {system: tinted8, name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\nsyntax: {keyword: zz}\n"
	if _, err := (Importer{}).Import([]byte(doc)); err == nil || !strings.Contains(err.Error(), "syntax-keyword") {
		t.Errorf("bad syntax colour: %v", err)
	}
}
