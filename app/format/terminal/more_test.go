// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

const (
	hexBlack      = "#000000"
	hexWhite      = "#ffffff"
	hexGrey111    = "#111111"
	hexGrey222    = "#222222"
	backgroundKey = "background"
)

func badTheme(t *testing.T) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	vocab.Order = append(vocab.Order, "zzz")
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

func TestFormats_More(t *testing.T) {
	for _, f := range Formats(nil) {
		if f.Name() == "" {
			t.Error("empty format name")
		}
		_ = f.Apps()
		_ = f.Extensions()
	}
	ghostty := byName(t, "ghostty")
	if !ghostty.Sniff([]byte("anything")) {
		t.Error("ghostty sniff nil fallback should be true")
	}
	for _, tc := range []struct {
		f    Format
		in   string
		want bool
	}{
		{byName(t, "alacritty"), "[colors.primary]\nbackground = '#000000'\n", true},
		{byName(t, "alacritty"), "[colors.normal]\nred = '#f00'\n", true},
		{byName(t, "alacritty"), "[other]\nx = 1\n", false},
		{byName(t, "alacritty"), "[colors.primary\n", false},
		{byName(t, "wezterm"), "[colors]\nansi = ['#000']\n", true},
		{byName(t, "wezterm"), "[colors]\nbackground = '#000'\n", true},
		{byName(t, "wezterm"), "[metadata]\nname = 'x'\n", true},
		{byName(t, "wezterm"), "[x]\ny = 1\n", false},
		{byName(t, "wezterm"), "[colors\n", false},
		{byName(t, "warp"), "terminal_colors:\n  normal:\n    black: '#000'\n", true},
		{byName(t, "warp"), "name: x\n", false},
		{byName(t, "warp"), "name: [\n", false},
		{byName(t, wtF), `{"schemes":[{"name":"x"}]}`, true},
		{byName(t, wtF), `{"name":"x","brightPurple":"#f0f"}`, true},
		{byName(t, wtF), `{"profiles":{}}`, false},
		{byName(t, wtF), `{`, false},
	} {
		if got := tc.f.Sniff([]byte(tc.in)); got != tc.want {
			t.Errorf("%s sniff %q = %v, want %v", tc.f.Name(), tc.in, got, tc.want)
		}
	}
}

func TestWriters_More(t *testing.T) {
	const fake = "terminal-test"
	table[fake] = [][]string{{"x", "zzz"}}
	defer delete(table, fake)
	if _, err := (Format{s: syntax{name: fake, write: func(doc) (map[string][]byte, error) { return nil, nil }}}).Export(badTheme(t)); err == nil {
		t.Error("export with failing tag succeeded")
	}
	kittyFiles, err := kitty.write(doc{Name: "N", Slug: "n", Author: "A", Description: "D", Variants: []variant{{
		Title: "N Dark", Stem: "n-dark", Kind: palette.KindDark, Entries: []entry{{backgroundKey, hexBlack}},
	}}})
	if err != nil || !strings.Contains(string(kittyFiles["n-dark.conf"]), "## author: A\n") || !strings.Contains(string(kittyFiles["n-dark.conf"]), "## blurb: D\n") {
		t.Errorf("kitty author/blurb: %v %q", err, kittyFiles)
	}
	wezFiles, err := wezterm.write(doc{Author: "A", Variants: []variant{{Title: "N Dark", Stem: "n-dark", Kind: palette.KindDark, Entries: []entry{{"colors.background", hexBlack}}}}})
	if err != nil || !strings.Contains(string(wezFiles["n-dark.toml"]), `author = "A"`) {
		t.Errorf("wezterm author: %v %q", err, wezFiles)
	}
	footFiles, err := foot.write(doc{Slug: "n", Variants: []variant{
		{Kind: palette.KindLight, Entries: []entry{{backgroundKey, hexWhite}, {"cursor.0", hexGrey111}, {"cursor.1", hexGrey222}}},
		{Kind: palette.KindDark, Entries: []entry{{backgroundKey, hexBlack}, {"cursor.0", "#eeeeee"}}},
	}})
	if err != nil || !strings.HasPrefix(string(footFiles["n.ini"]), "initial-color-theme=light\n") || !strings.Contains(string(footFiles["n.ini"]), "cursor=111111 222222\n") {
		t.Errorf("foot light: %v %q", err, footFiles)
	}
	if _, err := alacritty.write(doc{Variants: []variant{{Stem: "x"}, {Stem: "x"}}}); err == nil || !strings.Contains(err.Error(), "two variants write") {
		t.Errorf("duplicate perVariant: %v", err)
	}
	warpFiles, err := warp.write(doc{Variants: []variant{{Title: "N Light", Stem: "n-light", Kind: palette.KindLight, Entries: []entry{{"a.b", hexGrey111}, {"a.c", hexGrey222}, {"d", "#333333"}}}}})
	if err != nil || !strings.Contains(string(warpFiles["n-light.yaml"]), "details: lighter") {
		t.Errorf("warp tree: %v %q", err, warpFiles)
	}
}

func TestReaders_More(t *testing.T) {
	if _, _, err := readFoot([]byte("not a pair\n")); err == nil || !strings.Contains(err.Error(), "not key=value") {
		t.Errorf("readFoot malformed: %v", err)
	}
	if _, _, err := windowsTerminal.read([]byte("{")); err == nil {
		t.Error("windowsTerminal.read invalid JSON succeeded")
	}
	if _, err := wtSchemes([]byte("{")); err == nil {
		t.Error("wtSchemes invalid JSON succeeded")
	}
	if _, err := wtSchemes([]byte(`{"schemes":[{"name":"X","cursorShape":true}]}`)); err != nil {
		t.Errorf("wtSchemes bool value: %v", err)
	}
	out := map[string]string{}
	flatten("x", 42, out)
	flatten("", map[string]any{"a": []any{true, "s"}}, out)
	if out["x"] != "42" || out["a.0"] != "true" || out["a.1"] != "s" {
		t.Errorf("flatten = %v", out)
	}
}

func TestImport_MoreErrors(t *testing.T) {
	if _, err := byName(t, wtF).Import([]byte(`{"schemes":[
		{"name":"Deus Dark","background":"#101010","foreground":"#d0d0d0","brightPurple":"#ff00ff"},
		{"name":"Deus Dark","background":"#000000","foreground":"#fefefe","brightPurple":"#ff00ff"}
	]}`)); err == nil || !strings.Contains(err.Error(), "distinct") {
		t.Errorf("duplicate windows names: %v", err)
	}
	if _, err := byName(t, wtF).Import([]byte("{")); err == nil || !strings.HasPrefix(err.Error(), wtF+":") {
		t.Errorf("windows invalid JSON: %v", err)
	}
}

func TestFormats_MissingTableEntryPanics(t *testing.T) {
	saved := table["kitty"]
	delete(table, "kitty")
	defer func() { table["kitty"] = saved }()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "kitty") {
			t.Errorf("Formats without kitty: panic %v", r)
		}
	}()
	Formats(nil)
	t.Error("Formats without a table entry succeeded")
}
