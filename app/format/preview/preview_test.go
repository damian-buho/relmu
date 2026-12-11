// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package preview

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
	"kiota.ch/damian-buho/relmu/contrast"
)

// palette-lab targets/preview.py render: preview.html, byte for byte, up to the simulated sections it never had.
func TestPreview_LabParity(t *testing.T) {
	files, err := Exporter{}.Export(labtest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("files = %d, want 1", len(files))
	}
	if !strings.Contains(string(files["preview.html"]), SimulatedMarker) {
		t.Fatal("no simulated sections")
	}
	files["preview.html"] = WithoutSimulations(files["preview.html"])
	labtest.Golden(t, files)
}

// Each variant is shown once per deficiency, its error colour as that deficiency sees it.
func TestPreview_SimulatedSections(t *testing.T) {
	theme := labtest.Theme(t)
	files, err := Exporter{}.Export(theme)
	if err != nil {
		t.Fatal(err)
	}
	html := string(files["preview.html"])
	at := strings.Index(html, SimulatedMarker)
	if at < 0 {
		t.Fatal("no simulated sections")
	}
	sim := html[at:]
	for _, v := range theme.Variants {
		red, err := v.Pick("error")
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range contrast.Deficiencies {
			seen, _ := contrast.Simulate(red, d, 1)
			title := theme.Name + " " + v.Name + ", simulated " + d + " (Machado 2009)"
			i := strings.Index(sim, title)
			if i < 0 {
				t.Fatalf("no section %q", title)
			}
			next := strings.Index(sim[i:], "</section>")
			if !strings.Contains(sim[i:i+next], `color:`+seen.Hex()+`">error`) {
				t.Errorf("%s: error not shown as %s", title, seen.Hex())
			}
		}
	}
}
