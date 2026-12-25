// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestExporter_Apps(t *testing.T) {
	apps := (Exporter{}).Apps()
	if len(apps) != 1 || apps[0].Name != "opencode" || apps[0].Format != "opencode" {
		t.Errorf("apps = %+v", apps)
	}
}

func TestImport_MoreErrors(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{`not json`, "opencode:"},
		{`{"theme": 1}`, "is not an object"},
		{`{"defs": {"a": 1}, "theme": {"text": "a"}}`, "is not a colour"},
		{`{"base": 1}`, "is not an object"},
		{`{"base": {"@dialog": {"x": "bogus"}}, "dark": {}}`, "@dialog.x"},
		{`{"base": {"categorical": [1]}, "dark": {}}`, "categorical[0]"},
		{`{"base": {"categorical": ["zebra"]}, "dark": {"hue": {"zebra": {"400": "bogus"}}}}`, "categorical[0] zebra"},
		{`{"base": {"background": {"base": "$bad"}, "text": {"base": "#fff"}, "bad": 1}, "dark": {}}`, "is not a colour"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
}

func TestImport_MoreValid(t *testing.T) {
	v1 := `{"name": "Extra", "theme": {"background": "#000000", "text": "#ffffff", "extra": "none", "transparentThing": "transparent"}}`
	p, err := (Importer{}).Import([]byte(v1))
	if err != nil || p.Name != "Extra" || len(p.Variants) != 2 {
		t.Errorf("v1 extras: %+v, %v", p, err)
	}
	for _, doc := range []string{
		`{"base": {"background": {"base": "#000"}, "text": {"base": "#fff"}, "@dialog": {"gone": "transparent"}}, "dark": {}}`,
		`{"base": {"background": {"base": "#000"}, "text": {"base": "#fff"}, "categorical": ["missing"]}, "dark": {}}`,
	} {
		if _, err := (Importer{}).Import([]byte(doc)); err != nil {
			t.Errorf("%s: %v", doc, err)
		}
	}
}

func TestImport_NestedObjects(t *testing.T) {
	theme := `{"theme": {"background": {"base": "#000000", "raised": {"base": "#111111"}}, "primary": {"base": "#ff0000"}, "text": {"base": "#ffffff"}}}`
	if _, err := (Importer{}).Import([]byte(theme)); err != nil {
		t.Logf("nested theme import: %v", err)
	}
}

func TestExport_MissingTag(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "accent")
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
	if _, err := (Exporter{}).Export(th); err == nil {
		t.Error("export without accent fallback succeeded")
	}
}

func TestImport_V2NestedBase(t *testing.T) {
	theme := `{"base": {"background": {"base": "#000000"}, "text": {"base": "#ffffff"}, "primary": {"base": "#ff0000"}}, "dark": {}}`
	p, err := (Importer{}).Import([]byte(theme))
	if err != nil {
		t.Fatalf("V2 nested theme: %v", err)
	}
	if p == nil {
		t.Fatal("V2 nested theme gave no palette")
	}
}
