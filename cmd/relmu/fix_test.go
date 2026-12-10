// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"strings"
	"testing"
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
	code, out, errb := runStdin(t, env(), dim, "fix", "-", "--from", konsoleFormat, flagRules, t.TempDir())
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
	code, out, errb := runStdin(t, env(), src, "fix", "-", "--from", konsoleFormat, flagRules, t.TempDir())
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
		code, out, errb := runStdin(t, env(), emberWith(t, "Color=27,27,31", tc.bg), "fix", "-", "--from", konsoleFormat, flagRules, t.TempDir())
		if code != tc.code || (code != exitOK) != (out == "") {
			t.Errorf("%s: %d %q %q", tc.bg, code, out, errb)
		}
	}
}

func TestFix_UsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"fix", "-", "--from", konsoleFormat, flagTo, "relmu"},
		{"fix", "-", "--from", "iterm2"},
	} {
		if code, _, errb := runStdin(t, env(), "x", append(args, flagRules, t.TempDir())...); code != exitUsage {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
}
