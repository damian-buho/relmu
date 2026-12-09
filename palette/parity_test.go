// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/rules"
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
	want, err := os.ReadFile(labDir + "report.md")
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
