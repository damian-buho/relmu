// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/palette"
)

// A seed colour prints a palette that parses back and builds.
func TestGenerate_FromColor(t *testing.T) {
	code, out, errb := runCLI(t, env(), "generate", "--from-color", "#eab308", flagRules, t.TempDir())
	p, err := palette.Parse([]byte(out), "stdout")
	if code != exitOK || err != nil || p.Name != "Seed eab308" || !strings.HasSuffix(errb, "seed #eab308 from #eab308\n") {
		t.Fatalf("%d %v %q", code, err, errb)
	}
	file := filepath.Join(t.TempDir(), "seed.yaml")
	if err := os.WriteFile(file, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCLI(t, env(), "build", file, flagRules, t.TempDir(), "--quiet"); code != exitOK {
		t.Errorf("build of the generated palette: %d %q", code, errb)
	}
}

// An image seeds from its scored colour, names the palette after the file and writes <name>.yaml under --output.
func TestGenerate_FromImage(t *testing.T) {
	dir := t.TempDir()
	code, _, errb := runCLI(t, env(), "generate", "--from-image", "../../testdata/wallpaper.png", "--output", dir, flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "seed #d96a2b from ../../testdata/wallpaper.png, center") {
		t.Fatalf("%d %q", code, errb)
	}
	if p, err := palette.Load(filepath.Join(dir, "wallpaper.yaml")); err != nil || p.Name != "wallpaper" || p.Description != "Generated from ../../testdata/wallpaper.png, seed #d96a2b at its center." {
		t.Errorf("%v %v", p, err)
	}
}

func TestGenerate_Errors(t *testing.T) {
	notImage := filepath.Join(t.TempDir(), "x.png")
	if err := os.WriteFile(notImage, []byte("not a png"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"generate"}, exitUsage},
		{[]string{"generate", "--from-color", "red", "--from-image", notImage}, exitUsage},
		{[]string{"generate", "--from-color", "#eab308", "--style", "loud"}, exitUsage},
		{[]string{"generate", "--from-color", "not-a-colour"}, exitBadColour},
		{[]string{"generate", "--from-color", "#eab308", "--chroma", "loud"}, exitUsage},
		{[]string{"generate", "--from-image", notImage}, exitFile},
	} {
		if code, _, errb := runCLI(t, env(), append(tc.args, flagRules, t.TempDir())...); code != tc.code {
			t.Errorf("%v: %d, want %d (%q)", tc.args, code, tc.code, errb)
		}
	}
}
