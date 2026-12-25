// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package termsvg

import (
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

func customTheme(t *testing.T, mutate func(*vocabulary.Vocabulary), colours string) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate(vocab)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n"+colours), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func TestExporter_More(t *testing.T) {
	if (Exporter{}).Name() != formatName {
		t.Error("name")
	}
	if _, err := (Exporter{Only: []string{"missing"}}).Export(deustest.Theme(t)); err == nil {
		t.Error("missing scene succeeded")
	}
	th := customTheme(t, func(v *vocabulary.Vocabulary) { v.Fallback["border"] = []string{"zzz-missing"} }, "      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n")
	if _, err := (Exporter{Only: []string{"colors"}}).Export(th); err == nil {
		t.Error("failing tag succeeded")
	}
}

func TestSGR_More(t *testing.T) {
	red := ink{kind: 1, index: 1}
	for _, tc := range []struct {
		start  pen
		params string
		want   pen
	}{
		{pen{italic: true}, "23", pen{}},
		{pen{underline: true}, "24", pen{}},
		{pen{fg: red}, "39", pen{}},
		{pen{bg: red}, "49", pen{}},
		{pen{}, "48;2;0;255;0", pen{bg: ink{kind: 2, c: color.FromSRGB(0, 1, 0)}}},
		{pen{}, "38;2;1;2;3", pen{fg: ink{kind: 2, c: color.FromSRGB(1.0/255, 2.0/255, 3.0/255)}}},
	} {
		if got := sgr(tc.start, tc.params); got != tc.want {
			t.Errorf("sgr(%q) = %+v, want %+v", tc.params, got, tc.want)
		}
	}
}

func TestResolve_More(t *testing.T) {
	th := customTheme(t, nil, "      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n      faint-fg: {value: '#444444'}\n")
	v := th.Variants[0]
	p := &format.Picker{V: v}
	c := color.MustParse("#ff0000")
	if got := resolve(v, p, ink{kind: 2, c: c}, "fg", false); got.Hex() != c.Hex() {
		t.Errorf("literal = %s", got.Hex())
	}
	if got := resolve(v, p, ink{kind: 2, c: c}, "fg", true); got.Hex() == c.Hex() {
		t.Errorf("dim literal unchanged")
	}
	if got := resolve(v, p, ink{}, "fg", true); got.Hex() == "#ffffff" {
		t.Errorf("dim faint-fg = %s", got.Hex())
	}
	if p.Err != nil {
		t.Fatal(p.Err)
	}
}

func TestWords_More(t *testing.T) {
	n := 0
	for range words([]rune("a b c")) {
		n++
		break
	}
	if n != 1 {
		t.Errorf("words yielded %d", n)
	}
}
