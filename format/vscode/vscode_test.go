// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/internal/importtest"
	"kiota.ch/damian-buho/relmu/palette"
)

// ember is the fixture’s accent, keyword and selection colour.
const ember = "#ff9c6e"

// Workbench colours, the first rule per role (descendant selectors skipped), then semantic types for unclaimed roles.
func TestImport_Ember(t *testing.T) {
	data := importtest.Fixture(t, "vscode", "ember-color-theme.jsonc")
	if !(Importer{}).Sniff(data) {
		t.Error("Sniff refuses its own theme")
	}
	p, err := Importer{}.Import(data)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ember" || p.Variants[0].Key != palette.KindDark {
		t.Errorf("%q %s", p.Name, p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{
		"bg": "#1b1b1f", "fg": "#f7f3ea", "global-bg": "#000000", "editor-selectionBackground": ember, "red": "#ff6b6b", "bright-red": "#ff9a9a", "accent": ember,
		"comment": "#8a8178", "keyword": ember, "string": "#a6e3a1", "function": "#89b4fa", "type": "#94e2d5",
	})
}

func TestImport_Kinds(t *testing.T) {
	for typ, want := range map[string]string{"dark": palette.KindDark, "hc-dark": palette.KindDark, "light": palette.KindLight, "hc-light": palette.KindLight, "": palette.KindLight} {
		p, err := Importer{}.Import([]byte(`{"type": "` + typ + `", "colors": {"editor.background": "#fff", "editor.foreground": "#000"}}`))
		if err != nil {
			t.Fatal(err)
		}
		if p.Variants[0].Key != want {
			t.Errorf("type %q: %s, want %s", typ, p.Variants[0].Key, want)
		}
	}
}

// Comments and trailing commas go; the same characters inside strings stay.
func TestStripJSONC(t *testing.T) {
	in := `{"a": "// not a comment, /* nor this */", "b": [1, 2,], // gone
	"c": "x\"y", /* gone */ "d": {"e": 1,},}`
	want := `{"a": "// not a comment, /* nor this */", "b": [1, 2],` + " \n\t" + `"c": "x\"y",  "d": {"e": 1}}`
	if got := string(StripJSONC([]byte(in))); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestImport_Errors(t *testing.T) {
	if (Importer{}).Name() != "vscode" || (Importer{}).Extensions()[0] != "-color-theme.json" {
		t.Error("name or suffixes")
	}
	for _, tc := range []struct{ in, want string }{
		{`{"colors": {"editor.background": "nope"}}`, "colors.editor.background"},
		{`{"colors": {"editor.foreground": "#fff"}}`, "no colour for bg"},
		{`{"colors": 1}`, "vscode:"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
	if (Importer{}).Sniff([]byte(`{"theme": {}}`)) {
		t.Error("Sniff claims an OpenCode theme")
	}
}
