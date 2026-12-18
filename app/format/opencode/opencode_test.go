// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"flag"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
)

var update = flag.Bool("update", false, "rewrite testdata/opencode/ from the exporter")

// Deus renders deus.json, equal to testdata/opencode/.
func TestOpenCode_Deus(t *testing.T) {
	files, err := Exporter{}.Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("files = %d, want 1", len(files))
	}
	deustest.Golden(t, "opencode", files, *update)
}

// The file name is the slugged palette name, so a space never reaches the path.
func TestOpenCode_FileNameIsSlugged(t *testing.T) {
	th := deustest.Theme(t)
	th.Name = "Golden Rod"
	files, err := Exporter{}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["golden-rod.json"]; !ok || len(files) != 1 {
		t.Errorf("got %d files, want golden-rod.json", len(files))
	}
}
