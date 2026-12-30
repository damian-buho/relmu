// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withState adds one XDG_STATE_HOME to getenv, so relmu remembers its writes across runs.
func withState(t *testing.T, getenv func(string) string) func(string) string {
	t.Helper()
	state := t.TempDir()
	return func(k string) string {
		if k == "XDG_STATE_HOME" {
			return state
		}
		return getenv(k)
	}
}

// A whole-file target relmu did not write stays untouched without --force, exit 7; --force replaces and adopts it.
func TestBuild_ForeignTargetNeedsForce(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: opencode, palette: deus, format: opencode, output: OUT/opencode.json}\n")
	getenv = withState(t, getenv)
	target := filepath.Join(out, "opencode.json")
	if err := os.WriteFile(target, []byte("{\"mine\": true}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	build := []string{cmdBuild, deus, flagVocab, vocabFile, flagRules, t.TempDir(), flagNoInput}
	code, _, errb := runCLI(t, getenv, append(build, "--dry-run")...)
	if code != exitOK || !strings.Contains(errb, "would replace "+target+", which relmu did not write (needs --force)") {
		t.Fatalf("dry run: %d %s", code, errb)
	}
	code, _, errb = runCLI(t, getenv, build...)
	if code != exitForeign || !strings.Contains(errb, "  "+target+"\n") || !strings.Contains(errb, "--force") {
		t.Fatalf("no --force: %d %s", code, errb)
	}
	if got := readFile(t, target); got != "{\"mine\": true}\n" {
		t.Fatalf("foreign file changed without --force: %q", got)
	}
	if code, _, errb = runCLI(t, getenv, append(build, "--force")...); code != exitOK || !strings.Contains(errb, "wrote "+target) {
		t.Fatalf("--force: %d %s", code, errb)
	}
	if code, _, errb = runCLI(t, getenv, build...); code != exitOK || !strings.Contains(errb, "already up to date") {
		t.Fatalf("relmu’s own file: %d %s", code, errb)
	}
}

// A foreign file already holding the new content is adopted without asking.
func TestBuild_IdenticalForeignTargetAdopted(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: opencode, palette: deus, format: opencode, output: OUT/opencode.json}\n")
	getenv = withState(t, getenv)
	target := filepath.Join(out, "opencode.json")
	if err := os.WriteFile(target, []byte(readFile(t, "../../testdata/opencode/deus.json")), 0o600); err != nil {
		t.Fatal(err)
	}
	build := []string{cmdBuild, deus, flagVocab, vocabFile, flagRules, t.TempDir(), flagNoInput}
	if code, _, errb := runCLI(t, getenv, build...); code != exitOK || !strings.Contains(errb, "already up to date") {
		t.Fatalf("%d %s", code, errb)
	}
	if data := readFile(t, filepath.Join(getenv("XDG_STATE_HOME"), "relmu", writtenFile)); !strings.Contains(data, target) {
		t.Fatalf("state file does not record %s:\n%s", target, data)
	}
}

// convert --output refuses to replace a file relmu did not write, unless --force.
func TestConvert_ForeignOutputNeedsForce(t *testing.T) {
	getenv := withState(t, env())
	dir := t.TempDir()
	target := filepath.Join(dir, "Deus Dark.colorscheme")
	if err := os.WriteFile(target, []byte("[General]\nDescription=mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	convert := []string{cmdConvert, deusDark, flagTo, konsoleFormat, flagRules, t.TempDir(), "--output", dir, "--quiet", flagNoInput}
	if code, _, errb := runCLI(t, getenv, convert...); code != exitForeign || !strings.Contains(errb, target) {
		t.Fatalf("no --force: %d %s", code, errb)
	}
	if code, _, errb := runCLI(t, getenv, append(convert, "-f")...); code != exitOK || readFile(t, target) != readFile(t, deusDark) {
		t.Fatalf("-f: %d %s", code, errb)
	}
}

// The guard refuses a file that changed after the run approved it, and allows empty, own and identical content.
func TestGuard_Allows(t *testing.T) {
	g := &guard{written: map[string]string{absolute("own"): digest([]byte("v1"))}, approved: map[string]string{absolute("theirs"): digest([]byte("x"))}}
	for _, c := range []struct {
		path      string
		old, next string
		want      bool
	}{
		{"new", "", "v2", true},
		{"own", "v1", "v2", true},
		{"own", "edited", "v2", false},
		{"same", "v2", "v2", true},
		{"theirs", "x", "v2", true},
		{"theirs", "x2", "v2", false},
	} {
		if got := g.allows(c.path, []byte(c.old), []byte(c.next)); got != c.want {
			t.Errorf("%s %q → %q: %v, want %v", c.path, c.old, c.next, got, c.want)
		}
	}
}

// Flags and fixtures the CLI tests repeat.
const (
	cmdBuild       = "build"
	cmdConvert     = "convert"
	flagTo         = "--to"
	flagRules      = "--rules"
	flagVocab      = "--vocabulary"
	flagNoInput    = "--no-input"
	vocabFile      = "../../palette/vocabulary/default.yaml"
	cmdGenerate    = "generate"
	cmdRecolor     = "recolor"
	flagFrom       = "--from"
	flagFromColor  = "--from-color"
	flagFromColors = "--from-colors"
	flagHald       = "--hald"
	flagVariant    = "--variant"
	flagRatio      = "--ratio"
	flagOn         = "--on"
	flagSigma      = "--sigma"
	accentTag      = "accent"
	cmdScale       = "scale"
	whiteName      = "white"
	tomatoName     = "tomato"
	wallpaperPNG   = "../../testdata/wallpaper.png"
)

// confirm takes only y or yes, in any case; anything else, Esc or an empty line is a no.
func TestConfirm_OnlyYesIsYes(t *testing.T) {
	for in, want := range map[string]bool{"yes\r": true, "Y\r": true, "no\r": false, "yess\r": false, "\r": false, "\x1b": false} {
		a := newApp(strings.NewReader(in), &bytes.Buffer{}, &bytes.Buffer{}, env())
		got, err := a.confirm(t.Context(), "Replace them? (yes/no)")
		if err != nil || got != want {
			t.Errorf("%q: %v %v, want %v", in, got, err, want)
		}
	}
}

// A file changed after the run approved it is refused with exit 7, naming the file.
func TestGuard_ReplaceRefusesChangedFile(t *testing.T) {
	g := &guard{written: map[string]string{}, approved: map[string]string{absolute("f"): digest([]byte("seen"))}}
	if _, err := g.replace("f", []byte("edited"), []byte("new")); exitCodeOf(err) != exitForeign || !strings.Contains(err.Error(), "f changed while relmu ran") {
		t.Fatalf("%v", err)
	}
	if out, err := g.replace("f", []byte("seen"), []byte("new")); err != nil || string(out) != "new" {
		t.Fatalf("%q %v", out, err)
	}
}

// A broken state file is a file error naming it and the fix.
func TestBuild_BrokenStateFile(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: opencode, palette: deus, format: opencode, output: OUT/opencode.json}\n")
	getenv = withState(t, getenv)
	putFile(t, filepath.Join(getenv("XDG_STATE_HOME"), "relmu"), writtenFile, "{not json")
	code, _, errb := runCLI(t, getenv, "build", deus, flagVocab, vocabFile, flagRules, t.TempDir(), flagNoInput)
	if code != exitFile || !strings.Contains(errb, writtenFile) || !strings.Contains(errb, "delete it") {
		t.Fatalf("%d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(out, "opencode.json")); err == nil {
		t.Fatal("target written despite the broken state file")
	}
}

// exitCodeOf is the exit code an error carries, 0 for none.
func exitCodeOf(err error) int {
	if ee, ok := errors.AsType[*exitError](err); ok {
		return ee.code
	}
	return 0
}

// On a terminal, approve lists the foreign files and replaces them only after a yes.
func TestApprove_AsksOnTerminal(t *testing.T) {
	target := filepath.Join(t.TempDir(), "theme.conf")
	putFile(t, filepath.Dir(target), "theme.conf", "mine\n")
	for in, want := range map[string]int{"yes\r": exitOK, "no\r": exitForeign} {
		var errb bytes.Buffer
		a := newApp(strings.NewReader(in), &bytes.Buffer{}, &errb, env())
		a.terminal = func(any) bool { return true }
		err := a.approve(t.Context(), &guard{written: map[string]string{}, approved: map[string]string{}}, map[string][]byte{target: []byte("new\n")}, false, false)
		if exitCodeOf(err) != want || !strings.Contains(errb.String(), "  "+target+"\n") {
			t.Errorf("%q: %v, want exit %d; stderr %q", in, err, want, errb.String())
		}
	}
}

// On a terminal, a missing argument is asked for; an empty answer is a usage error.
func TestPrompt_ReadsArgument(t *testing.T) {
	for in, want := range map[string]string{"red\r": "red", "\r": ""} {
		a := newApp(strings.NewReader(in), &bytes.Buffer{}, &bytes.Buffer{}, env())
		got, err := a.prompt(t.Context(), "colour")
		if got != want || (want == "") != (exitCodeOf(err) == exitUsage) {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
}
