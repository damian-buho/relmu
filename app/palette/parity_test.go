// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

const labDir = "../testdata/palette-lab/"

func labTheme(t *testing.T) *Theme {
	t.Helper()
	vocab, err := vocabulary.Load(labDir + "vocabulary.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Load(labDir + "deus.yaml")
	if err != nil {
		t.Fatal(err)
	}
	theme, err := Resolve(p, Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

// palette-lab 13f5252 dist/report.md, picking tags in the order its five targets asked for them.
func TestBuild_LabParity(t *testing.T) {
	theme := labTheme(t)
	data, err := os.ReadFile(labDir + "pick-order.json")
	if err != nil {
		t.Fatal(err)
	}
	var order map[string][]string
	if err := json.Unmarshal(data, &order); err != nil {
		t.Fatal(err)
	}
	for _, v := range theme.Variants {
		if err := v.PickAll(order[v.Name]); err != nil {
			t.Fatal(err)
		}
	}
	r, err := theme.Report()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(labDir + "dist/report.md")
	if err != nil {
		t.Fatal(err)
	}
	// The port spells srgb on every mix; palette-lab’s source column shows the bare form.
	got := strings.ReplaceAll(r.Markdown(), ", srgb)", ")")
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := range max(len(gl), len(wl)) {
			g, w := line(gl, i), line(wl, i)
			if g != w {
				t.Errorf("line %d:\n got %s\nwant %s", i+1, g, w)
			}
		}
	}
	if r.Failures != 0 {
		t.Errorf("failures = %d, palette-lab reports 0", r.Failures)
	}
}

func line(ls []string, i int) string {
	if i < len(ls) {
		return ls[i]
	}
	return "<none>"
}

// Meets holds text on white at WCAG 4.5 / APCA Lc 60: #767676 passes (4.54, Lc 71), #777777 fails (4.48, Lc 71).
func TestVariant_MeetsTextFloor(t *testing.T) {
	v := labTheme(t).Variants[0]
	white := color.MustParse("#ffffff")
	for hex, want := range map[string]bool{"#767676": true, "#777777": false} {
		got, err := v.Meets(color.MustParse(hex), white, "text")
		if err != nil || got != want {
			t.Errorf("Meets(%s on white, text) = %v, %v; want %v", hex, got, err, want)
		}
	}
	if _, err := v.Meets(white, white, "nope"); err == nil || !strings.Contains(err.Error(), `unknown tier "nope"`) {
		t.Errorf("unknown tier error = %v", err)
	}
}

// For every pair, a fresh theme picking the background first gives the colours of one picking the foreground first (diff-added-bg is a mix of diff-added).
func TestPick_PairOrderNeverChangesAColour(t *testing.T) {
	for _, p := range labTheme(t).Pairs {
		fgFirst, bgFirst := labTheme(t), labTheme(t)
		for i := range fgFirst.Variants {
			fv, bv := fgFirst.Variants[i], bgFirst.Variants[i]
			if err := fv.PickAll([]string{p.FG, p.BG}); err != nil {
				t.Fatalf("%s %s→%s: %v", fv.Name, p.FG, p.BG, err)
			}
			if err := bv.PickAll([]string{p.BG, p.FG}); err != nil {
				t.Fatalf("%s %s→%s: %v", bv.Name, p.BG, p.FG, err)
			}
			for _, tag := range []string{p.FG, p.BG} {
				a, _ := fv.Pick(tag)
				b, _ := bv.Pick(tag)
				if a.Hex() != b.Hex() {
					t.Errorf("%s %s: fg first %s, bg first %s", fv.Name, tag, a.Hex(), b.Hex())
				}
			}
		}
	}
}
