// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
)

// emberWith is the Ember dark Konsole scheme with one line replaced.
func emberWith(t *testing.T, old, repl string) string {
	t.Helper()
	src := readFile(t, "../../testdata/ember-dark.colorscheme")
	if !strings.Contains(src, old) {
		t.Fatalf("fixture lacks %q", old)
	}
	return strings.Replace(src, old, repl, 1)
}

// fix moves a red too dark for its tier, lists only the colours the file holds and writes the same format back.
func TestFix_MovesAndWritesSameFormat(t *testing.T) {
	dim := emberWith(t, "[Color1]\nColor=255,154,143", "[Color1]\nColor=90,30,30")
	code, out, errb := runStdin(t, env(), dim, "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(out, "[Color1]\nColor=235,161,156") || strings.Contains(out, "Color=90,30,30") {
		t.Fatalf("%d %q", code, out)
	}
	if want := "\ndark: red: L 32.8% → 78.0% for text\nColours moved to meet their tier: 1.\n"; !strings.HasSuffix(errb, want) {
		t.Errorf("stderr %q, want suffix %q", errb, want)
	}
}

// A scheme already passing comes back byte for byte, with no move.
func TestFix_PassingSchemeUnchanged(t *testing.T) {
	src := readFile(t, "../../testdata/ember-dark.colorscheme")
	code, out, errb := runStdin(t, env(), src, "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir())
	if code != exitOK || out != src || !strings.HasSuffix(errb, "Colours moved to meet their tier: 0.\n") {
		t.Errorf("%d %q", code, errb)
	}
}

// On the darkest grey background text can reach, fix passes; one step lighter, it exits 4 and writes nothing.
func TestFix_UnreachableTierWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		bg   string
		code int
	}{{"Color=27,27,31", exitOK}, {"Color=100,100,100", exitBelowTier}} {
		code, out, errb := runStdin(t, env(), emberWith(t, "Color=27,27,31", tc.bg), "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir())
		if code != tc.code || (code != exitOK) != (out == "") {
			t.Errorf("%s: %d %q %q", tc.bg, code, out, errb)
		}
	}
}

// --dry-run writes nothing; --check also exits 4 when a colour would move, and 0 for a passing scheme.
func TestFix_DryRunAndCheck(t *testing.T) {
	dim := emberWith(t, "[Color1]\nColor=255,154,143", "[Color1]\nColor=90,30,30")
	code, out, errb := runStdin(t, env(), dim, "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir(), "--dry-run")
	if code != exitOK || out != "" || !strings.HasSuffix(errb, "Colours that would move to meet their tier: 1.\n") {
		t.Fatalf("dry run: %d %q %q", code, out, errb)
	}
	code, out, errb = runStdin(t, env(), dim, "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir(), "--check")
	if code != exitBelowTier || out != "" || !strings.Contains(errb, "run relmu fix without --check") {
		t.Fatalf("check: %d %q %q", code, out, errb)
	}
	src := readFile(t, "../../testdata/ember-dark.colorscheme")
	code, out, errb = runStdin(t, env(), src, "fix", "-", flagFrom, konsoleFormat, flagRules, t.TempDir(), "--check")
	if code != exitOK || out != "" || !strings.HasSuffix(errb, "Colours that would move to meet their tier: 0.\n") {
		t.Fatalf("check passing: %d %q %q", code, out, errb)
	}
}

// A written file is judged on the tags it holds: a held colour below its tier fails, a fallback the format never writes does not.
func TestFix_JudgesTheWrittenFile(t *testing.T) {
	dir := t.TempDir()
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_CONFIG_HOME", dir, "XDG_DATA_HOME", dir, "XDG_STATE_HOME", dir, "XDG_CACHE_HOME", dir))
	reg, err := a.registry("")
	if err != nil {
		t.Fatal(err)
	}
	good := readFile(t, "../../testdata/ember-dark.colorscheme")
	w, err := a.checkWritten(reg, konsoleFormat, map[string][]byte{"good.colorscheme": []byte(good)}, "", t.TempDir())
	if err != nil || w == nil || w.failures != 0 || !w.held["red"] || w.held["keyword"] {
		t.Fatalf("good: %+v %v", w, err)
	}
	bad := "[General]\nDescription=Grey\n[Background]\nColor=119,119,119\n[Foreground]\nColor=128,128,128\n[Color1]\nColor=120,0,0\n[Color1Intense]\nColor=130,0,0\n"
	w, err = a.checkWritten(reg, konsoleFormat, map[string][]byte{"bad.colorscheme": []byte(bad)}, "", t.TempDir())
	if err != nil || w == nil || w.failures == 0 || len(w.names) == 0 {
		t.Fatalf("bad: %+v %v", w, err)
	}
}

// When the written file still misses a tier on a tag it holds, fix names it and writes nothing.
func TestFix_WrittenFileStillBelowTier(t *testing.T) {
	dir := t.TempDir()
	code, out, errb := runCLI(t, env(), "fix", "../../testdata/ember-dark.colorscheme", flagTo, "base16", "--output", dir, flagRules, t.TempDir())
	if code != exitBelowTier || out != "" || !strings.Contains(errb, "stay below their tier in the written file") || !strings.Contains(errb, "keyword") {
		t.Errorf("%d %q %q", code, out, errb)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("wrote %v, %v", entries, err)
	}
}

// A format relmu cannot read back is not judged: the moves are listed and the file written.
func TestFix_UnreadableFormatStillWrites(t *testing.T) {
	src := readFile(t, "../../testdata/ember-dark.colorscheme")
	code, out, errb := runStdin(t, env(), src, "fix", "-", flagFrom, konsoleFormat, flagTo, "dircolors", flagRules, t.TempDir())
	if code != exitOK || out == "" || !strings.HasSuffix(errb, "Colours moved to meet their tier: 10.\n") {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

// --format json reports the same moves the human output lists, none for a scheme the file cannot improve.
func TestFix_JSONReportMatchesTheFile(t *testing.T) {
	src := readFile(t, "../../testdata/ember-dark.colorscheme")
	code, out, errb := runStdin(t, env(), src, "fix", "-", flagFrom, konsoleFormat, "--format", "json", flagRules, t.TempDir())
	if code != exitOK || out != src {
		t.Fatalf("%d %q", code, out)
	}
	_, body, ok := strings.Cut(errb, "{")
	if !ok {
		t.Fatalf("no report in %q", errb)
	}
	var report palette.Report
	if err := json.Unmarshal([]byte("{"+body), &report); err != nil {
		t.Fatal(err)
	}
	for _, v := range report.Variants {
		if len(v.Adjustments) != 0 {
			t.Errorf("adjustments the file does not hold: %v", v.Adjustments)
		}
	}
	code, out, errb = runStdin(t, env(), src, "fix", "-", flagFrom, konsoleFormat, "--format", "json", "--output", t.TempDir(), flagRules, t.TempDir())
	var piped palette.Report
	if code != exitOK || json.Unmarshal([]byte(out), &piped) != nil || strings.Contains(errb, "{") {
		t.Errorf("with --output: %d %q %q", code, out, errb)
	}
}

func TestFix_UsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"fix", "-", flagFrom, konsoleFormat, flagTo, "relmu"},
		{"fix", "-", flagFrom, "iterm2"},
	} {
		if code, _, errb := runStdin(t, env(), "x", append(args, flagRules, t.TempDir())...); code != exitUsage {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
}
