// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package css

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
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

func TestNames_More(t *testing.T) {
	if (Exporter{}).Name() != formatName || (Exporter{}).Gamut() == nil {
		t.Error("exporter metadata")
	}
	if (Importer{}).Name() != formatName || len((Importer{}).Extensions()) != 1 {
		t.Error("importer metadata")
	}
}

func TestExport_MoreErrors(t *testing.T) {
	th := deustest.Theme(t)
	th.Variants[0].Name = `bad"name`
	if _, err := (Exporter{}).Export(th); err == nil || !strings.Contains(err.Error(), "quote or backslash") {
		t.Errorf("quote name: %v", err)
	}
	if _, err := (Exporter{}).Export(badTheme(t)); err == nil || !strings.Contains(err.Error(), "zzz") {
		t.Errorf("failing tag: %v", err)
	}
}

func TestImport_MoreBranches(t *testing.T) {
	for _, sheet := range []string{
		`[data-theme="paper"] { --app-bg: #fafafa; --app-fg: #202020; }
[data-theme="dark"] { --app-bg: #000000; --app-fg: #ffffff; }`,
		`[data-theme="dark"] { --app-bg: var(--missing, #101010); --app-fg: #eeeeee; }`,
		`:root { --aa-bg: #000000; --aa-fg: #ffffff; --bb-bg: #111111; --bb-fg: #eeeeee; }`,
		":root { --app-bg: #000000; --app-fg: #ffffff; }\n/* trailing",
		`:root { --app-bg: #000000; --app-fg: #ffffff; }
trailing`,
		`; :root { --app-bg: #000000; --app-fg: #ffffff; }`,
		`:root { --app-note: "a\"b"; --app-bg: #000000; --app-fg: #ffffff; }`,
	} {
		if _, err := (Importer{}).Import([]byte(sheet)); err != nil {
			t.Errorf("%q: %v", sheet, err)
		}
	}
	if _, err := (Importer{}).Import([]byte(`[data-theme="dark"] { --app-bg: #000000; --app-fg: #ffffff; }
[data-theme="dark"] { --app-bg: #111111; --app-fg: #eeeeee; }`)); err == nil || !strings.Contains(err.Error(), "need distinct names") {
		t.Errorf("duplicate theme names: %v", err)
	}
	long := strings.Repeat("a", 50) + " {"
	if _, err := (Importer{}).Import([]byte(long)); err == nil || !strings.Contains(err.Error(), "…") {
		t.Errorf("long trunc: %v", err)
	}
}

func TestImport_NestedUnclosedAtRule(t *testing.T) {
	sheet := "@supports (display: grid) { :root { --app-bg: #000000; @media (min-width: 1px) { --app-fg: #ffffff; }"
	if _, err := (Importer{}).Import([]byte(sheet)); err == nil {
		t.Errorf("unclosed nested at-rule imported")
	}
}

func TestImport_BraceInStringInsideAtRule(t *testing.T) {
	sheet := "@media (min-width: 1px) { --app-note: \"}\"; }"
	if _, err := (Importer{}).Import([]byte(sheet)); err == nil {
		t.Error("brace in string inside at-rule imported")
	}
}
