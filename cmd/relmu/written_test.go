// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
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
	build := []string{"build", deus, "--vocabulary", "../../testdata/palette-lab/vocabulary.yaml", "--rules", t.TempDir(), "--no-input"}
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
	if code, _, errb = runCLI(t, getenv, build...); code != exitOK || !strings.Contains(errb, "unchanged") {
		t.Fatalf("relmu’s own file: %d %s", code, errb)
	}
}

// A foreign file already holding the new content is adopted without asking.
func TestBuild_IdenticalForeignTargetAdopted(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: opencode, palette: deus, format: opencode, output: OUT/opencode.json}\n")
	getenv = withState(t, getenv)
	target := filepath.Join(out, "opencode.json")
	if err := os.WriteFile(target, []byte(readFile(t, "../../testdata/palette-lab/dist/deus.json")), 0o600); err != nil {
		t.Fatal(err)
	}
	build := []string{"build", deus, "--vocabulary", "../../testdata/palette-lab/vocabulary.yaml", "--rules", t.TempDir(), "--no-input"}
	if code, _, errb := runCLI(t, getenv, build...); code != exitOK || !strings.Contains(errb, "unchanged") {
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
	convert := []string{"convert", deusDark, "--to", konsoleFormat, "--rules", t.TempDir(), "--output", dir, "--quiet", "--no-input"}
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
