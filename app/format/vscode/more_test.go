// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMetadata_More(t *testing.T) {
	if (Exporter{}).Name() != "vscode" {
		t.Error("name")
	}
	if apps := (Exporter{}).Apps(); len(apps) != 1 || apps[0].Title != "VS Code" {
		t.Errorf("apps = %+v", apps)
	}
}

func TestImport_More(t *testing.T) {
	const base = `"colors":{"editor.background":"#000000","editor.foreground":"#ffffff"}`
	for _, tc := range []struct{ in, want string }{
		{`{` + base + `,"tokenColors":[{"settings":{"background":"nope"}}]}`, "global-bg"},
		{`{` + base + `,"tokenColors":[{"scope":"keyword","settings":{"foreground":"nope"}}]}`, "token-keyword"},
		{`{` + base + `,"semanticTokenColors":{"keyword":"nope"}}`, "semantic-keyword"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
	if _, err := (Importer{}).Import([]byte(`{` + base + `,"semanticTokenColors":{"keyword":{}}}`)); err != nil {
		t.Errorf("empty semantic foreground: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "missing")
	if _, err := (Importer{Dir: dir}).Import([]byte(`{"include":"base.json"}`)); err == nil || !strings.Contains(err.Error(), "include:") {
		t.Errorf("open root error = %v", err)
	}
}
