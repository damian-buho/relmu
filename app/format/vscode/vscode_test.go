// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
)

// ember is the fixture’s accent and keyword colour; the selection is ember at 25 % alpha.
const ember = "#ff9c6e"

// selection is the translucent selection background.
const selection = ember + "40"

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
		"bg": "#1b1b1f", "fg": "#f7f3ea", "global-bg": "#000000", "editor-selectionBackground": selection, "red": "#ff6b6b", "bright-red": "#ff9a9a", "accent": ember,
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

// include is followed from the theme’s directory: own colours and token rules win, the included file fills the rest.
func TestImport_Include(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("themes/base.json", `{"type": "dark", "colors": {"editor.background": "#101010", "editor.foreground": "#aaaaaa"},
		"tokenColors": [{"scope": "keyword", "settings": {"foreground": "#ff0000"}}, {"scope": "string", "settings": {"foreground": "#00ff00"}}]}`)
	write("themes/mid.json", `{"include": "./base.json", "colors": {"editor.foreground": "#bbbbbb"}}`)
	own := `{"name": "Own", "include": "./themes/mid.json", "colors": {"editor.foreground": "#cccccc"},
		"tokenColors": [{"scope": "keyword", "settings": {"foreground": "#0000ff"}}]}`
	p, err := Importer{}.WithDir(dir).Import([]byte(own))
	if err != nil {
		t.Fatal(err)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{"bg": "#101010", "fg": "#cccccc", "keyword": "#0000ff", "string": "#00ff00"})
	if p, err := (Importer{}).Import([]byte(own)); err == nil {
		t.Errorf("without Dir the include is followed: %+v", p)
	}
	write("loop-a.json", `{"include": "loop-b.json"}`)
	write("loop-b.json", `{"include": "loop-a.json"}`)
	for in, want := range map[string]string{
		`{"include": "../outside.json"}`: "leaves the theme’s directory",
		`{"include": "missing.json"}`:    "missing.json",
		`{"include": "loop-a.json"}`:     "chain deeper than 8",
	} {
		if _, err := (Importer{Dir: dir}).Import([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", in, err, want)
		}
	}
}

// WithVocabulary maps token scopes through the given vocabulary’s roles.
func TestImport_WithVocabulary(t *testing.T) {
	own := &vocabulary.Vocabulary{Roles: []vocabulary.Role{{Name: "macro", TextMate: []string{"storage.type"}}}}
	in := `{"type": "dark", "colors": {"editor.background": "#101010", "editor.foreground": "#eeeeee"}, "tokenColors": [{"scope": "storage.type", "settings": {"foreground": "#ff0000"}}]}`
	p, err := Importer{}.WithVocabulary(own).Import([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	v, _ := p.Variants.Get(palette.KindDark)
	if _, ok := v.Colors.Get("token-macro"); !ok {
		t.Errorf("storage.type did not map to the given vocabulary’s macro role: %+v", v.Colors)
	}
}
