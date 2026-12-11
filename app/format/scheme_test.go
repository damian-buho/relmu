// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
)

// Words several format tests share.
const (
	dark      = "Dark"
	deusLight = "Deus Light"
	keyword   = "keyword"
)

func slot(name, hex string, serves ...string) Slot {
	return Slot{Name: name, Color: color.MustParse(hex), Serves: serves}
}

// Kind flips where the bg crosses OKLab L 0.5; the soul is the red slot, else the most chromatic one.
func TestNewPalette_KindAndSoul(t *testing.T) {
	for _, tc := range []struct {
		bg, kind, soul string
		slots          []Slot
	}{
		{"#636363", palette.KindDark, "c1", []Slot{slot("c1", "#ff0000", "red"), slot("c2", "#00ff00")}},
		{"#646464", palette.KindLight, "c2", []Slot{slot("c1", "#808070"), slot("c2", "#0000ff")}},
		{"#000000", palette.KindDark, "fg", nil},
	} {
		p, err := NewPalette("t", Scheme{Slots: append([]Slot{slot("bg", tc.bg), slot("fg", "#ffffff")}, tc.slots...)})
		if err != nil {
			t.Fatal(err)
		}
		v := p.Variants[0]
		if v.Key != tc.kind || v.Value.Soul.Normal != tc.soul || v.Value.Soul.Bright != tc.soul {
			t.Errorf("bg %s: %s soul %+v, want %s %s", tc.bg, v.Key, v.Value.Soul, tc.kind, tc.soul)
		}
	}
}

// Two schemes prefix their palette colours by kind; a missing bg or a repeated kind is an error.
func TestNewPalette_Schemes(t *testing.T) {
	base := []Slot{slot("bg", "#000000"), slot("fg", "#ffffff")}
	p, err := NewPalette("t", Scheme{Kind: palette.KindDark, Slots: base}, Scheme{Kind: palette.KindLight, Slots: base})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Colors.Get("light-bg"); !ok || len(p.Variants) != 2 || p.Variants[1].Value.Colors[0].Value.Value != "light-bg" {
		t.Errorf("%+v", p)
	}
	for _, tc := range []struct {
		schemes []Scheme
		want    string
	}{
		{[]Scheme{{Slots: base[1:]}}, "no colour for bg"},
		{[]Scheme{{Kind: palette.KindDark, Slots: base}, {Kind: palette.KindDark, Slots: base}}, `got "dark" twice`},
		{[]Scheme{{Slots: append(base, base[0])}}, "colour bg is named twice"},
	} {
		if _, err := NewPalette("t", tc.schemes...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("error %v, want %q", err, tc.want)
		}
	}
}

// Roles maps TextMate scopes and LSP types of the embedded vocabulary; the first role listing one keeps it.
func TestRoles(t *testing.T) {
	tm, lsp, err := Roles(nil)
	if err != nil {
		t.Fatal(err)
	}
	for scope, want := range map[string]string{keyword: keyword, "storage.type": keyword, "comment": "comment", "string.regexp": "regexp"} {
		if tm[scope] != want {
			t.Errorf("textmate %s = %q, want %q", scope, tm[scope], want)
		}
	}
	if lsp["function"] != "function" || lsp["class"] != "type" {
		t.Errorf("lsp function %q class %q", lsp["function"], lsp["class"])
	}
	own := &vocabulary.Vocabulary{Roles: []vocabulary.Role{{Name: "macro", TextMate: []string{keyword}}}}
	if tm, _, err := Roles(own); err != nil || tm[keyword] != "macro" || len(tm) != 1 {
		t.Errorf("a given vocabulary maps %v (%v), want only keyword → macro", tm, err)
	}
}

// Bare hex reads as hex; CSS names and functions pass through; a bad # stays an error.
func TestParseHex(t *testing.T) {
	for in, want := range map[string]string{"ff8800": "#ff8800", "fff": "#ffffff", "#123456": "#123456", "red": "#ff0000", "rgb(0 0 255)": "#0000ff"} {
		c, err := ParseHex(in)
		if err != nil || c.Hex() != want {
			t.Errorf("%s: %s %v, want %s", in, c.Hex(), err, want)
		}
	}
	for _, in := range []string{"#zzzzzz", "zz", ""} {
		if _, err := ParseHex(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// Only a trailing word equal to the kind goes; a bare kind or a glued one stays.
func TestBaseName(t *testing.T) {
	for _, tc := range [][3]string{
		{"Deus Dark", palette.KindDark, "Deus"},
		{deusLight, palette.KindDark, deusLight},
		{dark, palette.KindDark, dark},
		{"DeusDark", palette.KindDark, "DeusDark"},
		{deusLight, palette.KindLight, "Deus"},
	} {
		if got := BaseName(tc[0], tc[1]); got != tc[2] {
			t.Errorf("%q %s: %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}
