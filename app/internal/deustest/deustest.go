// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package deustest resolves the Deus fixture and compares exporter output with its goldens under testdata/.
package deustest

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

// Testdata is the module’s testdata directory, found from this file so any package’s test can use it.
func Testdata() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata")
}

// Theme resolves Deus against the embedded vocabulary and rule packs, as relmu build does.
func Theme(t testing.TB) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Load(filepath.Join(Testdata(), "deus.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	theme, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

// Golden compares every file with testdata/<dir>/<name>, or rewrites them when update is set, naming the first differing line.
func Golden(t testing.TB, dir string, files map[string][]byte, update bool) {
	t.Helper()
	if len(files) == 0 {
		t.Fatal("exporter wrote no files")
	}
	for name, got := range files {
		path := filepath.Join(Testdata(), dir, filepath.FromSlash(name))
		if update {
			if err := os.WriteFile(path, got, 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if string(got) == string(want) {
			continue
		}
		gl, wl := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
		for i := range max(len(gl), len(wl)) {
			if g, w := at(gl, i), at(wl, i); g != w {
				t.Errorf("%s line %d (rerun with -update and review the diff):\n got %s\nwant %s", name, i+1, g, w)
				break
			}
		}
	}
}

func at(ls []string, i int) string {
	if i < len(ls) {
		return ls[i]
	}
	return "<none>"
}
