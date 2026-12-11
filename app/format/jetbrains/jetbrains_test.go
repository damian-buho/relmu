// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import (
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

// palette-lab targets/jetbrains.py render: Deus Dark and Light .icls, byte for byte.
func TestJetBrains_LabParity(t *testing.T) {
	files, err := Exporter{}.Export(labtest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("files = %d, want 2", len(files))
	}
	labtest.Golden(t, files)
}

// Python xml.sax.saxutils.quoteattr outputs for each quoting branch.
func TestQuoteAttr_PythonParity(t *testing.T) {
	for in, want := range map[string]string{
		`Deus Dark`: `"Deus Dark"`,
		`a "b"`:     `'a "b"'`,
		`a "b" 'c'`: `"a &quot;b&quot; 'c'"`,
		"<&>\n\t":   `"&lt;&amp;&gt;&#10;&#9;"`,
		`it's`:      `"it's"`,
	} {
		if got := quoteAttr(in); got != want {
			t.Errorf("quoteAttr(%q) = %s, want %s", in, got, want)
		}
	}
}
