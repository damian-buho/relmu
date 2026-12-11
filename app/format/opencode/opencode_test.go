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
