// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"flag"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
)

var update = flag.Bool("update", false, "rewrite testdata/konsole/ from the exporter")

// Deus renders Deus Dark and Light .colorscheme, equal to testdata/konsole/.
func TestKonsole_Deus(t *testing.T) {
	files, err := Exporter{}.Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("files = %d, want 2", len(files))
	}
	deustest.Golden(t, "konsole", files, *update)
}
