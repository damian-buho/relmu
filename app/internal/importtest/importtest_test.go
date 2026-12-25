// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package importtest

import (
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
)

// Fixture finds the module’s testdata; Resolve keeps a declared colour; Expect accepts it.
func TestHelpers(t *testing.T) {
	if len(Fixture(t, "base16", "base16-catppuccin-mocha.yaml")) == 0 {
		t.Fatal("empty fixture")
	}
	p, err := palette.Parse([]byte("version: 1\nname: t\ncolors: {r: '#ff0000'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: r, bright: r}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "t")
	if err != nil {
		t.Fatal(err)
	}
	Expect(t, Resolve(t, p), palette.KindDark, map[string]string{"bg": "#000000", "fg": "#ffffff"})
}

// Expect walks past variants that are not the named one.
func TestExpect_SkipsEarlierVariants(t *testing.T) {
	src := "version: 1\nname: t\ncolors: {r: '#ff0000'}\nvariants:\n" +
		"  light:\n    kind: light\n    tone: {normal: r, bright: r}\n    colors:\n      bg: {value: '#ffffff'}\n      fg: {value: '#000000'}\n" +
		"  dark:\n    kind: dark\n    tone: {normal: r, bright: r}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"
	p, err := palette.Parse([]byte(src), "t")
	if err != nil {
		t.Fatal(err)
	}
	Expect(t, Resolve(t, p), palette.KindDark, map[string]string{"bg": "#000000"})
}
