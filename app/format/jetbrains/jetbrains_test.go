// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import (
	"flag"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
)

var update = flag.Bool("update", false, "rewrite testdata/jetbrains/ from the exporter")

// Deus renders Deus Dark and Light .icls, equal to testdata/jetbrains/.
func TestJetBrains_Deus(t *testing.T) {
	files, err := Exporter{}.Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("files = %d, want 2", len(files))
	}
	deustest.Golden(t, "jetbrains", files, *update)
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
