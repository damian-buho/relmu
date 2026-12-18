// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package base16

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// mochaBase is Catppuccin Mocha’s base, its bg; brightRed is the tag every scheme test checks.
const (
	mochaBase = "#1e1e2e"
	brightRed = "bright-red"
	mochaRed  = "#f38ba8"
)

func load(t *testing.T, name string) *palette.Palette {
	t.Helper()
	p, err := Importer{}.Import(importtest.Fixture(t, "base16", name))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// base16: base08 serves red and bright-red; the slot meanings follow styling 0.4.2.
func TestImport_Base16(t *testing.T) {
	p := load(t, "base16-catppuccin-mocha.yaml")
	if p.Name != "Catppuccin Mocha" || p.Variants[0].Key != palette.KindDark {
		t.Fatalf("%s %s", p.Name, p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{
		"bg": mochaBase, "bg-selection": "#313244", "comment": "#45475a", "fg": "#cdd6f4", "red": mochaRed,
		brightRed: mochaRed, "keyword": "#cba6f7", "string": "#a6e3a1", "base0F": "#f2cdcd", "error": mochaRed,
	})
}

// A light scheme reads as light, from `variant`.
func TestImport_Base16Light(t *testing.T) {
	if k := load(t, "base16-catppuccin-latte.yaml").Variants[0].Key; k != palette.KindLight {
		t.Errorf("kind %s", k)
	}
}

// base24: the bright slots own the bright tags.
func TestImport_Base24(t *testing.T) {
	importtest.Expect(t, importtest.Resolve(t, load(t, "base24-catppuccin-mocha.yaml")), palette.KindDark, map[string]string{
		"red": mochaRed, brightRed: "#eba0ac", "bright-blue": "#74c7ec", "base11": "#11111b",
	})
}

// Tinted8: anchors by variant, palette suffixes to bright tags, syntax scopes to roles.
func TestImport_Tinted8(t *testing.T) {
	p := load(t, "tinted8-catppuccin-mocha.yaml")
	if p.Name != "Catppuccin Mocha" {
		t.Errorf("name %q", p.Name)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{
		"bg": mochaBase, "fg": "#cdd6f4", "ansi-black": mochaBase, "orange": "#fab387", "type": "#f9e2af", "operator": "#94e2d5",
		"syntax-punctuation-brackets": "#eba0ac", "syntax-punctuation-brackets-angle": "#89dceb",
	})
}

// A light Tinted8 scheme takes black as its text; ui colours claim before the palette; nested and dotted keys agree.
func TestImport_Tinted8Light(t *testing.T) {
	const doc = "scheme: {system: tinted8, supports: {styling-spec: 0.2.0}, author: a, family: F, style: S}\nvariant: light\n" +
		"palette: {black: '#111111', white: '#eeeeee', red: '#cc0000'}\nui: {global: {normal: {background: '#ffffff'}}}\nsyntax: {keyword: '#0000cc', string.quoted: '#00cc00'}\n"
	p, err := Importer{}.Import([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "F S" {
		t.Errorf("name %q", p.Name)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindLight, map[string]string{
		"bg": "#ffffff", "fg": "#111111", "ansi-white": "#eeeeee", "keyword": "#0000cc",
	})
}

// Legacy flat files: bare hex, `scheme` as the name, base24 when base10 is there.
func TestImport_Legacy(t *testing.T) {
	var b strings.Builder
	b.WriteString("scheme: Old\nauthor: a\n")
	for _, r := range table.Base16 {
		b.WriteString(r[0] + ": \"808080\"\n")
	}
	b.WriteString("base00: \"000000\"\nbase08: \"ff0000\"\n")
	_, err := Importer{}.Import([]byte(b.String()))
	if err == nil || !strings.Contains(err.Error(), "already defined") {
		t.Fatalf("duplicate keys: %v", err)
	}
	doc := strings.Replace(strings.Replace(b.String(), "base00: \"808080\"\n", "", 1), "base08: \"808080\"\n", "", 1)
	p, err := Importer{}.Import([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{"bg": "#000000", brightRed: "#ff0000"})
	if p.Name != "Old" {
		t.Errorf("name %q", p.Name)
	}
}

func TestImport_Errors(t *testing.T) {
	if (Importer{}).Name() != systemBase16 || len((Importer{}).Extensions()) != 2 {
		t.Error("name or suffixes")
	}
	for _, tc := range []struct{ in, want string }{
		{"system: base16\nname: x\npalette: {base00: '#000000'}\n", "has no base01"},
		{"system: base32\nname: x\npalette: {}\n", `system "base32"`},
		{"scheme: {system: tinted8, name: x}\nvariant: dim\npalette: {}\n", `variant is "dim"`},
		{"scheme: {system: tinted8, name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff'}\n", "no palette.red"},
		{"scheme: {system: tinted8, name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: zz}\n", "red:"},
		{"scheme: {system: tinted8, name: x}\nvariant: dark\npalette: {black: '#000', white: '#fff', red: '#f00'}\nsyntax: {keyword: [1]}\n", "neither a colour"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error %v, want %q", tc.in, err, tc.want)
		}
	}
}
