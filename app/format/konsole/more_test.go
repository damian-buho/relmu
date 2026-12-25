// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMore(t *testing.T) {
	if (Exporter{}).Name() != "konsole" {
		t.Error("name")
	}
	if apps := (Exporter{}).Apps(); len(apps) != 1 || apps[0].Title != "Konsole" {
		t.Errorf("apps = %+v", apps)
	}
	if _, err := (Importer{}).Import([]byte("[Color1]\nColor=200,0,0\n[Color1Intense]\nColor=255,0,0\n")); err == nil || !strings.Contains(err.Error(), "no colour for bg") {
		t.Errorf("newPalette error = %v", err)
	}
	if c, err := parseColor("#ff0000"); err != nil || c.Hex() != "#ff0000" {
		t.Errorf("parseColor css = %s, %v", c.Hex(), err)
	}
	if _, err := parseColor("nope"); err == nil {
		t.Error("bad CSS colour accepted")
	}
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "fg-heading")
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
	if _, err := (Exporter{}).Export(th); err == nil || !strings.Contains(err.Error(), "fg-heading") {
		t.Errorf("picker error = %v", err)
	}
}
