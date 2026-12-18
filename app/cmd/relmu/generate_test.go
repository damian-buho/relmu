// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
)

// seedHex is the seed colour the generate tests share.
const seedHex = "#eab308"

// A seed colour prints a palette that parses back and builds.
func TestGenerate_FromColor(t *testing.T) {
	code, out, errb := runCLI(t, env(), cmdGenerate, flagFromColor, seedHex, flagRules, t.TempDir())
	p, err := palette.Parse([]byte(out), "stdout")
	if code != exitOK || err != nil || p.Name != "Golden Rod" || strings.Contains(errb, "seed") {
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
	code, _, errb := runCLI(t, env(), cmdGenerate, "--from-image", wallpaperPNG, "--output", dir, flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "picked #d96a2b from the center of ../../testdata/wallpaper.png\n") {
		t.Fatalf("%d %q", code, errb)
	}
	if p, err := palette.Load(filepath.Join(dir, "wallpaper.yaml")); err != nil || p.Name != "wallpaper" || p.Description != "Generated from ../../testdata/wallpaper.png, seed #d96a2b at its center." {
		t.Errorf("%v %v", p, err)
	}
}

// A positional argument is sniffed as an image, a list or a colour; with a --from flag too, or with nothing, it is a usage error.
func TestGenerate_SniffsTheArgument(t *testing.T) {
	for _, c := range []struct {
		arg, want string
	}{
		{seedHex, "name: Golden Rod"},
		{"#1b1b1f #f7f3ea #e07a3f", "name: Dusty Orange"},
		{wallpaperPNG, "name: wallpaper"},
	} {
		code, out, errb := runCLI(t, env(), cmdGenerate, c.arg, flagRules, t.TempDir())
		if code != exitOK || !strings.Contains(out, c.want) {
			t.Errorf("%s: %d %q %q", c.arg, code, out, errb)
		}
	}
	if code, _, errb := runCLI(t, env(), cmdGenerate, "missing.png"); code != exitFile {
		t.Errorf("missing image: %d %q", code, errb)
	}
	for _, args := range [][]string{{}, {seedHex, flagFromColor, seedHex}} {
		if code, _, errb := runCLI(t, env(), append([]string{cmdGenerate}, args...)...); code != exitUsage || !strings.Contains(errb, "relmu generate") && !strings.Contains(errb, "not both") {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
}

// A colour list prints a palette keeping every colour as given.
func TestGenerate_FromColors(t *testing.T) {
	code, out, errb := runCLI(t, env(), cmdGenerate, flagFromColors, "#1b1b1f, #f7f3ea #8a8178 oklch(68% 0.16 45)", "--name", "Ember", flagRules, t.TempDir())
	p, err := palette.Parse([]byte(out), "stdout")
	if code != exitOK || err != nil || p.Name != "Ember" || strings.Contains(errb, "seed") {
		t.Fatalf("%d %v %q", code, err, errb)
	}
	if v, ok := p.Colors.Get("orange-68"); !ok || v != "oklch(68% 0.16 45)" {
		t.Errorf("orange %q", v)
	}
}

// blackWhite is the smallest colour set generate takes.
const blackWhite = "#000 #fff"

func TestGenerate_Errors(t *testing.T) {
	notImage := filepath.Join(t.TempDir(), "x.png")
	if err := os.WriteFile(notImage, []byte("not a png"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{cmdGenerate}, exitUsage},
		{[]string{cmdGenerate, flagFromColor, "#ff0000", "--from-image", notImage}, exitUsage},
		{[]string{cmdGenerate, flagFromColor, seedHex, "--style", "loud"}, exitUsage},
		{[]string{cmdGenerate, flagFromColor, "not-a-colour"}, exitBadColour},
		{[]string{cmdGenerate, flagFromColor, seedHex, "--chroma", "loud"}, exitUsage},
		{[]string{cmdGenerate, "--from-image", notImage}, exitFile},
		{[]string{cmdGenerate, flagFromColor, "#ff0000", flagFromColors, blackWhite}, exitUsage},
		{[]string{cmdGenerate, flagFromColors, blackWhite, "--style", "vibrant"}, exitUsage},
		{[]string{cmdGenerate, flagFromColors, blackWhite, "--chroma", "muted"}, exitUsage},
		{[]string{cmdGenerate, flagFromColors, "#000"}, exitUsage},
		{[]string{cmdGenerate, flagFromColors, "#000 nope"}, exitBadColour},
	} {
		if code, _, errb := runCLI(t, env(), append(tc.args, flagRules, t.TempDir())...); code != tc.code {
			t.Errorf("%v: %d, want %d (%q)", tc.args, code, tc.code, errb)
		}
	}
}

// A palette name is slugged for the file; the palette inside keeps the name.
func TestGenerate_FileNameIsSlugged(t *testing.T) {
	for name, file := range map[string]string{"My Palette": "my-palette.yaml", "a/b": "ab.yaml", "../../evil": "evil.yaml"} {
		dir := t.TempDir()
		code, _, errb := runCLI(t, env(), cmdGenerate, flagFromColor, seedHex, "--name", name, "--output", dir, flagRules, t.TempDir())
		if code != exitOK {
			t.Errorf("%s: %d %q", name, code, errb)
			continue
		}
		p, err := palette.Load(filepath.Join(dir, file))
		if err != nil || p.Name != name {
			t.Errorf("%s: %v %v", name, p, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "a")); err == nil {
			t.Errorf("%s wrote a nested directory", name)
		}
	}
}
