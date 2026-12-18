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
	code, out, errb := runCLI(t, env(), cmdRecolor, "--palette", ember, "--method", "nearest", wallpaperPNG, flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("%d %q", code, errb)
	}
	img, err := png.Decode(bytes.NewReader([]byte(out)))
	if err != nil || img.Bounds().Dx() != 64 || img.Bounds().Dy() != 48 {
		t.Fatalf("%v %v", img, err)
	}
	dir := t.TempDir()
	if code, _, errb := runCLI(t, env(), cmdRecolor, "-p", ember, flagVariant, "light", flagHald, "2", "--output", dir, flagRules, t.TempDir()); code != exitOK {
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

// WebP (lossless) and TIFF copies of the PNG fixture recolour to the same PNG, byte for byte.
func TestRecolor_WebPAndTIFF(t *testing.T) {
	args := func(img string) []string {
		return []string{cmdRecolor, "--palette", ember, "--method", "nearest", img, flagRules, t.TempDir()}
	}
	_, want, _ := runCLI(t, env(), args(wallpaperPNG)...)
	for _, img := range []string{"../../testdata/wallpaper.webp", "../../testdata/wallpaper.tiff"} {
		code, out, errb := runCLI(t, env(), args(img)...)
		if code != exitOK || out != want {
			t.Errorf("%s: exit %d, same PNG %v (%q)", img, code, out == want, errb)
		}
	}
}

func TestRecolor_Errors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{[]string{cmdRecolor, wallpaperPNG}, exitUsage},
		{[]string{cmdRecolor, "-p", ember}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "8", wallpaperPNG}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "1"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "17"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "2", "--method", "blur"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "2", flagSigma, "-1"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "2", flagSigma, "0"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "2", flagSigma, "NaN"}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, flagHald, "2", flagVariant, dimTier}, exitUsage},
		{[]string{cmdRecolor, "-p", ember, ember}, exitFile},
	} {
		if code, _, errb := runCLI(t, env(), append(tc.args, flagRules, t.TempDir())...); code != tc.code {
			t.Errorf("%v: %d, want %d (%q)", tc.args, code, tc.code, errb)
		}
	}
}
