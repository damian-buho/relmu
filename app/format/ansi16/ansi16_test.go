// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package ansi16

import (
	"fmt"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// sixteen is #000000, #110000, … #ff0000 joined by sep, each formatted by f.
func sixteen(f, sep string) string {
	var out []string
	for i := range 16 {
		out = append(out, fmt.Sprintf(f, i, fmt.Sprintf("#%02x0000", i*17)))
	}
	return strings.Join(out, sep)
}

func TestPywal(t *testing.T) {
	doc := `{"wallpaper": "/w.png", "alpha": "100", "special": {"background": "#fafafa", "foreground": "#101010", "cursor": "#ff00ff"}, "colors": {` + sixteen(`"color%d": %q`, ", ") + `}}`
	if !(Pywal{}).Sniff([]byte(doc)) || (TerminalSexy{}).Sniff([]byte(doc)) {
		t.Error("sniffing")
	}
	p, err := Pywal{}.Import([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "" || p.Variants[0].Key != palette.KindLight {
		t.Errorf("%q %s", p.Name, p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindLight, map[string]string{
		"bg": "#fafafa", "cursor": "#ff00ff", "ansi-black": "#000000", "red": "#110000", "ansi-bright-white": "#ff0000",
	})
}

func TestTerminalSexy(t *testing.T) {
	doc := `{"name": "Ashes (dark)", "author": "a", "color": [` + sixteen(`%[2]q`, ", ") + `], "foreground": "#c7ccd1", "background": "#1c2023"}`
	if !(TerminalSexy{}).Sniff([]byte(doc)) || (Pywal{}).Sniff([]byte(doc)) {
		t.Error("sniffing")
	}
	p, err := TerminalSexy{}.Import([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Ashes (dark)" || p.Variants[0].Key != palette.KindDark {
		t.Errorf("%q %s", p.Name, p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{"fg": "#c7ccd1", "bright-red": "#990000"})
}

func TestErrors(t *testing.T) {
	if (Pywal{}).Name() != "pywal" || (TerminalSexy{}).Name() != "terminal-sexy" || (Pywal{}).Extensions()[0] != ".json" || (TerminalSexy{}).Extensions()[0] != ".json" {
		t.Error("names or suffixes")
	}
	if _, err := (TerminalSexy{}).Import([]byte(`{"color": ["#000"], "background": "#000", "foreground": "#fff"}`)); err == nil || !strings.Contains(err.Error(), "1 colours, want 16") {
		t.Errorf("short list: %v", err)
	}
	if _, err := (Pywal{}).Import([]byte(`{"special": {"background": "nope"}}`)); err == nil || !strings.Contains(err.Error(), "pywal: background") {
		t.Errorf("bad colour: %v", err)
	}
	if _, err := (Pywal{}).Import([]byte(`{"special": {"foreground": "#fff"}}`)); err == nil || !strings.Contains(err.Error(), "no colour for bg") {
		t.Errorf("no bg: %v", err)
	}
}
