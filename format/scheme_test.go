// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/palette"
)

func slot(name, hex string, serves ...string) Slot {
	return Slot{Name: name, Color: color.MustParse(hex), Serves: serves}
}

// Kind flips where the bg crosses OKLab L 0.5; the soul is the red slot, else the most chromatic one.
func TestNewPalette_KindAndSoul(t *testing.T) {
	for _, tc := range []struct {
		bg, kind, soul string
		slots          []Slot
	}{
		{"#636363", palette.KindDark, "c1", []Slot{slot("c1", "#ff0000", "red"), slot("c2", "#00ff00")}},
		{"#646464", palette.KindLight, "c2", []Slot{slot("c1", "#808070"), slot("c2", "#0000ff")}},
		{"#000000", palette.KindDark, "fg", nil},
	} {
		p, err := NewPalette("t", Scheme{Slots: append([]Slot{slot("bg", tc.bg), slot("fg", "#ffffff")}, tc.slots...)})
		if err != nil {
			t.Fatal(err)
		}
		v := p.Variants[0]
		if v.Key != tc.kind || v.Value.Soul.Normal != tc.soul || v.Value.Soul.Bright != tc.soul {
			t.Errorf("bg %s: %s soul %+v, want %s %s", tc.bg, v.Key, v.Value.Soul, tc.kind, tc.soul)
		}
	}
}

// Two schemes prefix their palette colours by kind; a missing bg or a repeated kind is an error.
func TestNewPalette_Schemes(t *testing.T) {
	base := []Slot{slot("bg", "#000000"), slot("fg", "#ffffff")}
	p, err := NewPalette("t", Scheme{Kind: palette.KindDark, Slots: base}, Scheme{Kind: palette.KindLight, Slots: base})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Colors.Get("light-bg"); !ok || len(p.Variants) != 2 || p.Variants[1].Value.Colors[0].Value.Value != "light-bg" {
		t.Errorf("%+v", p)
	}
	for _, tc := range []struct {
		schemes []Scheme
		want    string
	}{
		{[]Scheme{{Slots: base[1:]}}, "no colour for bg"},
		{[]Scheme{{Kind: palette.KindDark, Slots: base}, {Kind: palette.KindDark, Slots: base}}, `got "dark" twice`},
		{[]Scheme{{Slots: append(base, base[0])}}, "colour bg is named twice"},
	} {
		if _, err := NewPalette("t", tc.schemes...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("error %v, want %q", err, tc.want)
		}
	}
}
