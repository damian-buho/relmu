// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package iterm2

import (
	"fmt"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// entry is one colour dictionary with 0…1 components and an optional colour space.
func entry(key string, r, g, b float64, space string) string {
	sp := ""
	if space != "" {
		sp = "<key>Color Space</key><string>" + space + "</string>"
	}
	return fmt.Sprintf("<key>%s</key><dict><key>Alpha Component</key><real>1</real><key>Blue Component</key><real>%g</real>%s<key>Green Component</key><real>%g</real><key>Red Component</key><real>%g</real></dict>\n", key, b, sp, g, r)
}

func plist(entries ...string) []byte {
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
` + strings.Join(entries, "") + "</dict></plist>\n")
}

// A single-mode preset: kind from bg, ANSI slots to hue tags, Calibrated read as sRGB.
func TestImport_Single(t *testing.T) {
	p, err := Importer{}.Import(plist(entry("Background Color", 1, 1, 1, "sRGB"), entry("Foreground Color", 0, 0, 0, "Calibrated"),
		entry("Ansi 1 Color", 0.8, 0, 0, ""), entry("Ansi 9 Color", 1, 0, 0, "sRGB"), entry("Badge Color", 0, 0, 1, "sRGB")))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "" || p.Variants[0].Key != palette.KindLight {
		t.Errorf("%q %s", p.Name, p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindLight, map[string]string{
		"bg": "#ffffff", "fg": "#000000", "red": "#cc0000", "bright-red": "#ff0000", "badge": "#0000ff", "error": "#cc0000",
	})
}

// P3 components read in Display P3: its white is sRGB white, its red lies outside sRGB.
func TestComponent_P3(t *testing.T) {
	read := func(r, g, b string) color.Color {
		c, err := component(map[string]string{"Color Space": "P3", "Red Component": r, "Green Component": g, "Blue Component": b})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if got := read("1", "1", "1").Hex(); got != "#ffffff" {
		t.Errorf("P3 white is %s", got)
	}
	red := read("1", "0", "0")
	if gamut.InSRGB(red, 1e-4) || !gamut.In(red, color.DisplayP3, 1e-9) {
		t.Errorf("P3 red %v should leave sRGB and stay in Display P3", red)
	}
}

// “ (Dark)” and “ (Light)” keys make two variants.
func TestImport_Modes(t *testing.T) {
	p, err := Importer{}.Import(plist(
		entry("Background Color (Dark)", 0, 0, 0, "sRGB"), entry("Foreground Color (Dark)", 1, 1, 1, "sRGB"),
		entry("Background Color (Light)", 1, 1, 1, "sRGB"), entry("Foreground Color (Light)", 0.2, 0.2, 0.2, "sRGB"),
	))
	if err != nil {
		t.Fatal(err)
	}
	th := importtest.Resolve(t, p)
	importtest.Expect(t, th, palette.KindDark, map[string]string{"bg": "#000000"})
	importtest.Expect(t, th, palette.KindLight, map[string]string{"fg": "#333333"})
}

func TestImport_Errors(t *testing.T) {
	if (Importer{}).Name() != "iterm2" || (Importer{}).Extensions()[0] != ".itermcolors" {
		t.Error("name or suffix")
	}
	for _, tc := range []struct {
		in   []byte
		want string
	}{
		{plist(entry("Background Color", 1, 1, 1, "Generic")), `colour space "Generic"`},
		{plist(entry("Background Color", 1.01, 1, 1, "sRGB")), `Red Component is "1.01"`},
		{plist(entry("Background Color", -0.01, 1, 1, "sRGB")), `Red Component is "-0.01"`},
		{plist(), "no colour dictionaries"},
		{[]byte("<plist><dict>"), "EOF"},
		{plist(entry("Foreground Color", 1, 1, 1, "")), "no colour for bg"},
	} {
		if _, err := (Importer{}).Import(tc.in); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("error %v, want %q", err, tc.want)
		}
	}
}
