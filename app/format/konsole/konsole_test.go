// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

// palette-lab targets/konsole.py render: Deus Dark and Light, byte for byte.
func TestKonsole_LabParity(t *testing.T) {
	files, err := Exporter{}.Export(labtest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("files = %d, want 2", len(files))
	}
	labtest.Golden(t, files)
}
