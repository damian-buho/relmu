// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"bytes"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// accent is the tag V1 primary and V2 hue.accent serve.
const accent = "accent"

// The mode tests repeat two layer keys and one colour.
const (
	background = "background"
	raisedKey  = "raised"
	whiteHex   = "#ffffff"
)

func importFile(t *testing.T, data []byte) *palette.Palette {
	t.Helper()
	p, err := Importer{}.Import(data)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Deus’s deus.json survives import → export byte for byte, both modes.
func TestImport_V1RoundTrip(t *testing.T) {
	in := importtest.Fixture(t, "opencode", "deus.json")
	th := importtest.Resolve(t, importFile(t, in))
	th.Name = "deus"
	files, err := Exporter{}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	if out := files["deus.json"]; !bytes.Equal(out, in) {
		t.Errorf("round trip differs:\n%s", out)
	}
}

// V1 defs resolve; a plain string serves both modes; keys beyond the table keep their own name.
func TestImport_V1Defs(t *testing.T) {
	th := importtest.Resolve(t, importFile(t, importtest.Fixture(t, "opencode", "nord-v1.json")))
	importtest.Expect(t, th, palette.KindDark, map[string]string{accent: "#88c0d0", "fg": "#d8dee9", "bg": "#2e3440", "error": "#bf616a"})
	importtest.Expect(t, th, palette.KindLight, map[string]string{accent: "#5e81ac", "fg": "#2e3440", "bg": "#eceff4", "diffLineNumber": "#3b4252"})
}

// V2: references through tokens, hue aliases and step 400, mode over base.
func TestImport_V2(t *testing.T) {
	p := importFile(t, importtest.Fixture(t, "opencode", "dracula-v2.json"))
	if len(p.Variants) != 2 {
		t.Fatalf("variants %d", len(p.Variants))
	}
	th := importtest.Resolve(t, p)
	importtest.Expect(t, th, palette.KindDark, map[string]string{
		"bg": "#282a36", "fg": "#f8f8f2", "red": "#ff5555", accent: "#8be9fd", "keyword": "#ff79c6", "comment": "#6272a4", "number": "#bd93f9",
	})
}

// @dialog overrides and the categorical hues land in the palette, not on the floor.
func TestImport_V2DialogAndCategorical(t *testing.T) {
	in := `{
		"base": {
			"background": {"base": "#101010"},
			"text": {"base": "#eeeeee"},
			"@dialog": {"background": {"base": "#303030"}, "text": {"base": "#dddddd"}},
			"categorical": ["red", "accent"]
		},
		"dark": {"hue": {"red": {"400": "#ff0000"}, "accent": "$hue.red"}}
	}`
	th := importtest.Resolve(t, importFile(t, []byte(in)))
	importtest.Expect(t, th, palette.KindDark, map[string]string{
		"dialog-background-base": "#303030",
		"dialog-text-base":       "#dddddd",
		"categorical-1":          "#ff0000",
		"categorical-2":          "#ff0000",
	})
}

// A mode scalar replaces the base subtree; a mode object merges into it.
func TestResolver_ModeValueHidesBase(t *testing.T) {
	r := &resolver{layers: []map[string]any{
		{background: "#000000"},
		{background: map[string]any{raisedKey: map[string]any{"base": whiteHex}}},
	}}
	if v, ok := r.get("background.raised.base"); ok {
		t.Errorf("background.raised.base = %v, want hidden by the mode’s scalar", v)
	}
	r = &resolver{layers: []map[string]any{
		{background: map[string]any{raisedKey: map[string]any{"high": "#111111"}}},
		{background: map[string]any{raisedKey: map[string]any{"base": whiteHex}}},
	}}
	for path, want := range map[string]string{"background.raised.base": whiteHex, "background.raised.high": "#111111"} {
		if v, ok := r.get(path); !ok || v != want {
			t.Errorf("%s = %v, %v; want %s", path, v, ok, want)
		}
	}
}

func TestImport_Errors(t *testing.T) {
	if (Importer{}).Name() != (Exporter{}).Name() || (Importer{}).Extensions()[0] != ".json" {
		t.Error("name or suffix")
	}
	for doc, want := range map[string]bool{`{"theme": {}}`: true, `{"base": {}}`: true, `{"colors": {}}`: false, `[1]`: false} {
		if (Importer{}).Sniff([]byte(doc)) != want {
			t.Errorf("Sniff(%s) != %v", doc, want)
		}
	}
	for _, tc := range []struct{ in, want string }{
		{`{}`, "neither a V1"},
		{`{"theme": {"text": {"dark": 1}}}`, "theme.text.dark is 1"},
		{`{"defs": {"a": "b", "b": "a"}, "theme": {"text": "a"}}`, "names refer to each other: a → b → a"},
		{`{"base": {}}`, "needs a \"dark\" or \"light\""},
		{`{"base": {"text": {"base": "$text.muted", "muted": "$text.base"}}, "dark": {}}`, "tokens refer to each other"},
		{`{"base": {"text": {"base": "$hue.red"}}, "dark": {"hue": {"red": {"100": "#000"}}}}`, "names a whole hue"},
		{`{"base": {"text": {"base": "$hue.red.400"}}, "dark": {"hue": {"red": {"100": "#000"}}}}`, "has no step 400"},
		{`{"base": {"background": {"base": "transparent"}, "text": {"base": "#fff"}}, "dark": {}}`, "no colour for bg"},
		{`{"base": {"background": {"base": "#000"}, "text": {"base": "#fff"}, "categorical": "red"}, "dark": {}}`, "categorical is string, not a list"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
}
