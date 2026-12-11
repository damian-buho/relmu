// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format/editor"
	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

var update = flag.Bool("update", false, "rewrite testdata/vscode/deus-*-color-theme.json from the exporter")

// Deus under the embedded vocabulary, one theme per variant, valid JSON with every role in tokenColors.
func TestExport_Deus(t *testing.T) {
	deus := labtest.EmbeddedTheme(t)
	files, err := Exporter{}.Export(deus)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(deus.Variants) {
		t.Fatalf("%d files", len(files))
	}
	for name, got := range files {
		path := filepath.Join(labtest.Dir(), "..", "vscode", name)
		if *update {
			if err := os.WriteFile(path, got, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs (%v); rerun with -update and review the diff", name, err)
		}
		var th theme
		if err := json.Unmarshal(got, &th); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(th.TokenColors) != len(editor.TextMateRoles(deus.Roles())) || th.SemanticTokens["keyword"] == nil {
			t.Errorf("%s: %d token rules", name, len(th.TokenColors))
		}
	}
	if !strings.Contains(string(files["deus-dark-color-theme.json"]), `"keyword": {"foreground": "#e3b460", "bold": true}`) {
		t.Error("semantic keyword style")
	}
}

// Every exported theme imports and exports again byte for byte, under the same file name.
func TestExport_RoundTrip(t *testing.T) {
	files, err := Exporter{}.Export(labtest.EmbeddedTheme(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range files {
		p, err := Importer{}.Import(in)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if p.Name != "Deus" {
			t.Errorf("%s: name %q", name, p.Name)
		}
		out, err := Exporter{}.Export(importtest.Resolve(t, p))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(out) != 1 || !bytes.Equal(out[name], in) {
			t.Errorf("%s: round trip differs, got %d files", name, len(out))
		}
	}
}
