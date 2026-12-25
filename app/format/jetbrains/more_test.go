// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMore(t *testing.T) {
	if (Exporter{}).Name() != "jetbrains" {
		t.Error("name")
	}
	if apps := (Exporter{}).Apps(); len(apps) != 1 || apps[0].Title != "JetBrains IDEs" {
		t.Errorf("apps = %+v", apps)
	}
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "cursor")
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
	if _, err := (Exporter{}).Export(th); err == nil || !strings.Contains(err.Error(), "cursor") {
		t.Errorf("picker error = %v", err)
	}
}

func TestImport_Garbage(t *testing.T) {
	if _, err := (Importer{}).Import([]byte("<scheme><option")); err == nil {
		t.Error("garbage imported")
	}
}
