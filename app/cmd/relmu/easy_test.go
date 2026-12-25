// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// Repeated CLI literals the easy tests use.
const (
	cmdContrast   = "contrast"
	flagFormat    = "--format"
	flagSpace     = "--space"
	blackName     = "black"
	darkName      = "dark"
	hexWhite      = "#ffffff"
	hexBlack      = "#000000"
	hexShortWhite = "#fff"
	hexShortBlack = "#000"
	hexEEE        = "#eeeeee"
	hexDDD        = "#dddddd"
	nopeArg       = "nope"
	cmdSpectrum   = "spectrum"
	cmdMix        = "mix"
	inkName       = "ink"
	otherName     = "other"
	redName       = "red"
	redHex        = "#ff0000"
	cmdGradient   = "gradient"
)

func TestSpectrum_FormatsAndErrors(t *testing.T) {
	rangeArgs := []string{cmdSpectrum, flagFrom, "500", flagTo, "510", "--step", "5"}
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"human", rangeArgs, []string{"500 nm", "505 nm", "510 nm", "THz", "eV"}},
		{"tsv", append(append([]string{}, rangeArgs...), flagFormat, "tsv"), []string{"500 nm\t", "505 nm\t"}},
		{"json", append(append([]string{}, rangeArgs...), flagFormat, "json"), []string{`"nm": 500`, `"thz":`, `"ev":`, `"inSRGB"`}},
		{"yaml", append(append([]string{}, rangeArgs...), flagFormat, "yaml"), []string{"nm: 500", "thz:", "ev:", "inSRGB:"}},
	}
	for _, tc := range tests {
		code, out, errb := runCLI(t, env(), tc.args...)
		if code != exitOK {
			t.Errorf("%s: exit %d %s", tc.name, code, errb)
			continue
		}
		for _, w := range tc.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: output lacks %q:\n%s", tc.name, w, out)
			}
		}
	}
	code, out, _ := runCLI(t, env(), cmdSpectrum, flagFrom, "500", flagTo, "510", "--step", "5", "-q")
	if code != exitOK || len(strings.Fields(out)) == 0 || strings.Count(out, "\n") != 3 || strings.Contains(out, "nm") {
		t.Errorf("quiet: %d %q", code, out)
	}
	for _, args := range [][]string{
		{cmdSpectrum, flagFrom, "100"},
		{cmdSpectrum, flagFrom, "700", flagTo, "600"},
		{cmdSpectrum, "--step", "0"},
	} {
		if code, _, errb := runCLI(t, env(), args...); code != exitUsage || errb == "" {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
}

func TestOutput_PageAndSwatches(t *testing.T) {
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	truePath, err := exec.LookPath("true")
	if err != nil {
		t.Fatal(err)
	}
	falsePath, err := exec.LookPath("false")
	if err != nil {
		t.Fatal(err)
	}
	for _, pager := range []string{truePath, falsePath} {
		var errb bytes.Buffer
		a := newApp(strings.NewReader(""), &bytes.Buffer{}, &errb, env("PAGER", pager))
		a.stdin, a.stdout.Forward = devNull, devNull
		if err := a.page("hello\n"); err != nil {
			t.Errorf("pager %s: %v", pager, err)
		}
	}
	fakeBin := t.TempDir()
	script := filepath.Join(fakeBin, "less")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin)
	var errb bytes.Buffer
	a := newApp(strings.NewReader(""), &bytes.Buffer{}, &errb, env("PAGER", ""))
	a.stdin, a.stdout.Forward = devNull, devNull
	if err := a.page("hello\n"); err != nil {
		t.Errorf("default pager: %v", err)
	}
	if err := a.paged(func() { fmt.Fprint(a.stdout, "paged text") }); err != nil {
		t.Errorf("paged: %v", err)
	}
	if got := a.hexSwatch("not-a-colour"); got != "" {
		t.Errorf("invalid hex swatch = %q", got)
	}
	coloured, _, _ := reportApp(true)
	if coloured.hexSwatch(hexWhite) == "" {
		t.Error("valid hex swatch empty")
	}
	for _, f := range []string{formatJSON, formatYAML} {
		coloured.format = f
		if err := coloured.encode(io.Discard, make(chan int)); err == nil {
			t.Errorf("%s: encoding a channel succeeded", f)
		}
	}
}

func TestMain_ErrorPaths(t *testing.T) {
	var errb bytes.Buffer
	a := newApp(strings.NewReader(""), &bytes.Buffer{}, &errb, env())
	a.stderr.Forward = &errb
	root := a.root()
	if code := a.exitCode(t.Context(), root, nil, &os.LinkError{Op: "rename", Old: "a", New: "b", Err: syscall.EXDEV}); code != exitFile || !strings.Contains(errb.String(), "Can’t replace b") {
		t.Errorf("link error: %d %q", code, errb.String())
	}
	for _, tc := range []struct {
		pe   *fs.PathError
		want string
	}{
		{&fs.PathError{Op: "write", Path: "/x", Err: fs.ErrNotExist}, "Can’t write /x: no such file.\nCheck the path, then run the command again."},
		{&fs.PathError{Op: "weird", Path: "/x", Err: errors.New("odd")}, "Can’t open /x: odd."},
	} {
		if got := fileMessage(tc.pe); got != tc.want {
			t.Errorf("fileMessage(%+v) = %q, want %q", tc.pe, got, tc.want)
		}
	}
	block := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(block, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var crashb bytes.Buffer
	c := newApp(strings.NewReader(""), &bytes.Buffer{}, &crashb, env("XDG_STATE_HOME", block))
	if code := c.crash(c.root(), nil, "boom"); code != exitInternal || !strings.Contains(crashb.String(), "panic: boom") || strings.Contains(crashb.String(), "Details:") {
		t.Errorf("unwritable crash: %d %q", code, crashb.String())
	}
}

func TestCommands_Branches(t *testing.T) {
	if code, _, errb := runCLI(t, env(), "color", gold, flagTo, nopeArg); code != exitUsage || !strings.Contains(errb, nopeArg) {
		t.Errorf("bad --to: %d %q", code, errb)
	}
	for _, f := range []string{formatJSON, formatYAML} {
		code, out, errb := runCLI(t, env(), "color", gold, flagTo, "oklch", flagFormat, f)
		if code != exitOK || !strings.Contains(out, "oklch") {
			t.Errorf("color --to %s: %d %q %q", f, code, out, errb)
		}
	}
	for _, args := range [][]string{
		{cmdContrast, nopeArg, hexShortWhite},
		{cmdContrast, hexShortBlack, nopeArg},
	} {
		if code, _, _ := runCLI(t, env(), args...); code != exitBadColour {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	code, out, errb := runCLI(t, env(), cmdContrast, hexShortBlack, hexShortWhite)
	if code != exitOK || !strings.Contains(out, "Readable for every use") {
		t.Errorf("passing human: %d %q %s", code, out, errb)
	}
	code, out, errb = runCLI(t, env(), cmdContrast, hexShortBlack, hexShortWhite, "--tier", "body", flagFormat, "markdown")
	if code != exitOK || !strings.Contains(out, "Readable as") {
		t.Errorf("passing markdown tier: %d %q %s", code, out, errb)
	}
	code, out, errb = runCLI(t, env(), cmdContrast, "#777", "#888", flagFormat, "markdown")
	if code != exitOK || !strings.Contains(out, "Too faint for any use") {
		t.Errorf("none pass markdown: %d %q %s", code, out, errb)
	}
	for _, f := range []string{formatHuman, formatMarkdown} {
		code, out, errb = runCLI(t, env(), cmdContrast, "#eee", "#ccc", "--tier", "body", flagFormat, f)
		if code != exitBelowTier || !strings.Contains(out, "as the background") || !strings.Contains(out, "closest readable pair") {
			t.Errorf("fixes %s: %d %q %s", f, code, out, errb)
		}
	}
	empty, emptyOut, _ := reportApp(false)
	empty.contrastFixes(color.MustParse(hexShortBlack), color.MustParse(hexShortWhite), nil)
	if emptyOut.Len() != 0 {
		t.Errorf("empty fixes wrote %q", emptyOut.String())
	}
	cfg := t.TempDir()
	putFile(t, cfg, "relmu/rules/bad.yaml", "not a pack\n")
	code, _, errb = runCLI(t, env("XDG_CONFIG_HOME", cfg, "RELMU_NO_PACKS", "1"), cmdContrast, hexShortBlack, hexShortWhite)
	if code != exitFile || errb == "" {
		t.Errorf("broken rules: %d %q", code, errb)
	}
	for want, args := range map[string][]string{
		"space":    {cmdMix, redName, blueHue, flagSpace, nopeArg},
		"0 to 100": {cmdMix, redName, blueHue, "--amount", "200"},
	} {
		if code, _, errb := runCLI(t, env(), args...); code != exitUsage || !strings.Contains(errb, want) {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
	for _, args := range [][]string{
		{cmdMix, nopeArg, blueHue},
		{cmdMix, redName, nopeArg},
	} {
		if code, _, _ := runCLI(t, env(), args...); code != exitBadColour {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	if code, _, errb := runCLI(t, env(), cmdMix, redName, blueHue, "--amount", "NaN"); code != exitInternal || !strings.Contains(errb, "outside") {
		t.Errorf("mix NaN: %d %q", code, errb)
	}
	code, out, errb = runCLI(t, env(), cmdMix, redName, blueHue, flagFormat, formatJSON)
	if code != exitOK || !strings.Contains(out, `"name": "mix"`) || !strings.Contains(out, `"inSRGB"`) {
		t.Errorf("mix json: %d %q %s", code, out, errb)
	}
	for want, args := range map[string][]string{
		"needs --on": {cmdScale, redName, "--ratio", "3"},
		"1 or more":  {cmdScale, redName, "--on", whiteName, "--ratio", "0.5"},
		"space":      {cmdGradient, blackName, gold, flagSpace, nopeArg},
		"2 or more":  {cmdGradient, blackName, gold, "--steps", "1"},
	} {
		if code, _, errb := runCLI(t, env(), args...); code != exitUsage || !strings.Contains(errb, want) {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
	for _, args := range [][]string{
		{cmdScale, nopeArg},
		{cmdScale, redName, "--on", nopeArg},
		{cmdGradient, nopeArg, gold},
		{cmdGradient, blackName, nopeArg},
	} {
		if code, _, _ := runCLI(t, env(), args...); code != exitBadColour {
			t.Errorf("%v: exit %d", args, code)
		}
	}
	code, out, errb = runCLI(t, env(), cmdScale, whiteName, "--on", blackName)
	if code != exitOK || out == "" {
		t.Errorf("default scale: %d %q %s", code, out, errb)
	}
	code, _, errb = runCLI(t, env(), cmdScale, whiteName, "--on", whiteName, "--ratio", "30")
	if code != exitBelowTier || !strings.Contains(errb, "no shade") {
		t.Errorf("unreachable scale: %d %q", code, errb)
	}
	for _, args := range [][]string{
		{cmdContrast, hexShortBlack, hexShortWhite, flagFormat, formatJSON},
		{cmdScale, redName, flagFormat, formatJSON},
	} {
		if code := run(t.Context(), args, strings.NewReader(""), errWriter{}, io.Discard, env()); code != exitInternal {
			t.Errorf("%v with failing writer: exit %d", args, code)
		}
	}
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
