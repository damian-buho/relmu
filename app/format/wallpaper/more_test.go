// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package wallpaper

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

const minimalPalette = "version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"

func themeForMore(t *testing.T, mutate func(*vocabulary.Vocabulary)) *palette.Theme {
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
	p, err := palette.Parse([]byte(minimalPalette), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func TestMore(t *testing.T) {
	if (Exporter{}).Name() != "wallpaper" {
		t.Error("name")
	}
	noHues := themeForMore(t, func(v *vocabulary.Vocabulary) {
		no := false
		for i := range v.Hues {
			v.Hues[i].Generate = &no
		}
	})
	if _, err := (Exporter{}).Export(noHues); err == nil || !strings.Contains(err.Error(), "names no generated hue") {
		t.Errorf("no-hue error = %v", err)
	}
	noAccent := themeForMore(t, func(v *vocabulary.Vocabulary) { delete(v.Fallback, "accent") })
	if _, err := (Exporter{}).Export(noAccent); err == nil || !strings.Contains(err.Error(), "accent") {
		t.Errorf("picker error = %v", err)
	}
	d := &drawing{}
	black, white := color.MustParse("#000000"), color.MustParse("#ffffff")
	d.mix(black, white, 2)
	if d.err == nil {
		t.Error("invalid mix share did not set err")
	}
	d.mix(black, white, 0.5)
	if d.err == nil {
		t.Error("err cleared by later valid mix")
	}
}
