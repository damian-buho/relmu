// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package desktop

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

var update = flag.Bool("update", false, "rewrite testdata/desktop from the targets")

// golden is testdata/desktop, found from this file.
func golden() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "desktop")
}

// rendered exports Deus under the embedded vocabulary through every desktop target, files keyed by name.
func rendered(t *testing.T) map[string][]byte {
	t.Helper()
	theme := labtest.EmbeddedTheme(t)
	all := map[string][]byte{}
	for _, e := range Exporters(nil) {
		files, err := e.Export(theme)
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		for name, data := range files {
			if _, dup := all[name]; dup {
				t.Fatalf("%s: %s written twice", e.Name(), name)
			}
			all[name] = data
		}
	}
	return all
}

func TestExporters_Names(t *testing.T) {
	var names []string
	for _, e := range Exporters(nil) {
		names = append(names, e.Name())
	}
	if want := []string{"gtk3", "gtk4", "hyprland", "kde", "qt", "waybar"}; !slices.Equal(names, want) {
		t.Errorf("%q, want %q", names, want)
	}
}

// Deus, every target, file for file.
func TestExport_Deus(t *testing.T) {
	files := rendered(t)
	if *update {
		if err := os.MkdirAll(golden(), 0o750); err != nil {
			t.Fatal(err)
		}
		for name, data := range files {
			if err := os.WriteFile(filepath.Join(golden(), name), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for name, got := range files {
		want, err := os.ReadFile(filepath.Join(golden(), name))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s differs (%v); rerun with -update and review the diff", name, err)
		}
	}
}

// Every qt6ct row holds the 21 QPalette roles, WindowText to PlaceholderText, as #aarrggbb.
func TestQt_TwentyOneRoles(t *testing.T) {
	for _, line := range strings.Split(string(rendered(t)["deus-dark.conf"]), "\n")[1:4] {
		_, row, _ := strings.Cut(line, "=")
		roles := strings.Split(row, ", ")
		if len(roles) != 21 || slices.ContainsFunc(roles, func(r string) bool { return len(r) != 9 || r[:3] != "#ff" }) {
			t.Errorf("%d roles: %q", len(roles), line)
		}
	}
}
