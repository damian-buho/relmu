// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package iterm2

import (
	"strings"
	"testing"
)

func TestImport_ModeError(t *testing.T) {
	_, err := (Importer{}).Import(plist(entry("Background Color (Dark)", 1, 1, 1, "Generic")))
	if err == nil || !strings.Contains(err.Error(), `colour space "Generic"`) {
		t.Errorf("mode scheme error = %v", err)
	}
}
