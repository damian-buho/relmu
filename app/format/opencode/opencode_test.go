// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

// palette-lab targets/opencode.py render: deus.json, byte for byte.
func TestOpenCode_LabParity(t *testing.T) {
	files, err := Exporter{}.Export(labtest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("files = %d, want 1", len(files))
	}
	labtest.Golden(t, files)
}
