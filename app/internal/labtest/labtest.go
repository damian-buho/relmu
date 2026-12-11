// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package labtest loads the palette-lab Deus fixture and compares exporter output with palette-lab 13f5252’s dist/.
package labtest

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

// Dir is testdata/palette-lab, found from this file so any package’s test can use it.
func Dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "palette-lab")
}

// Theme resolves Deus against palette-lab’s vocabulary and the embedded rule packs.
func Theme(t testing.TB) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Load(filepath.Join(Dir(), "vocabulary.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Load(filepath.Join(Dir(), "deus.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	theme, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

// EmbeddedTheme resolves Deus against the embedded vocabulary and rule packs, as relmu build does.
func EmbeddedTheme(t testing.TB) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Load(filepath.Join(Dir(), "deus.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	theme, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

// Golden fails on every file that differs from dist/ after the old, new replacements, naming the first differing line.
func Golden(t testing.TB, files map[string][]byte, oldnew ...string) {
	t.Helper()
	if len(files) == 0 {
		t.Fatal("exporter wrote no files")
	}
	for name, got := range files {
		want, err := os.ReadFile(filepath.Clean(filepath.Join(Dir(), "dist", name)))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		want = []byte(strings.NewReplacer(oldnew...).Replace(string(want)))
		if string(got) == string(want) {
			continue
		}
		gl, wl := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
		for i := range max(len(gl), len(wl)) {
			g, w := at(gl, i), at(wl, i)
			if g != w {
				t.Errorf("%s line %d:\n got %s\nwant %s", name, i+1, g, w)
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
