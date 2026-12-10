// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

const ember = "../../testdata/ember.yaml"

// An image comes back the same size as a PNG on stdout; --hald writes an n³×n³ CLUT named after palette and variant.
func TestRecolor_ImageAndHald(t *testing.T) {
	code, out, errb := runCLI(t, env(), "recolor", "--palette", ember, "--method", "nearest", "../../testdata/wallpaper.png", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("%d %q", code, errb)
	}
	img, err := png.Decode(bytes.NewReader([]byte(out)))
	if err != nil || img.Bounds().Dx() != 64 || img.Bounds().Dy() != 48 {
		t.Fatalf("%v %v", img, err)
	}
	dir := t.TempDir()
	if code, _, errb := runCLI(t, env(), "recolor", "-p", ember, "--variant", "light", "--hald", "2", "--output", dir, flagRules, t.TempDir()); code != exitOK {
		t.Fatalf("%d %q", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, "ember-light-hald2.png"))
	if err != nil {
		t.Fatal(err)
	}
	if lut, err := png.Decode(bytes.NewReader(data)); err != nil || lut.Bounds().Dx() != 8 || lut.Bounds().Dy() != 8 {
		t.Errorf("%v %v", lut, err)
	}
}

func TestRecolor_Errors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{"recolor", "../../testdata/wallpaper.png"}, exitUsage},
		{[]string{"recolor", "-p", ember}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "8", "../../testdata/wallpaper.png"}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "1"}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "17"}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "2", "--method", "blur"}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "2", "--sigma", "-1"}, exitUsage},
		{[]string{"recolor", "-p", ember, "--hald", "2", "--variant", "dim"}, exitUsage},
		{[]string{"recolor", "-p", ember, ember}, exitFile},
	} {
		if code, _, errb := runCLI(t, env(), append(tc.args, flagRules, t.TempDir())...); code != tc.code {
			t.Errorf("%v: %d, want %d (%q)", tc.args, code, tc.code, errb)
		}
	}
}
