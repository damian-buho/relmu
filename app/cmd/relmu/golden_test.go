// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/cli/goldens.txtar from the CLI")

const goldenPath = "../../testdata/cli/goldens.txtar"

// goldenCase is one CLI run whose stdout, stderr and exit code are pinned.
type goldenCase struct {
	name string
	env  []string
	args []string
}

// profiles renders at truecolor, 256 colours, 16 colours and NO_COLOR, all forced past the TTY check.
var profiles = []struct {
	name string
	env  []string
}{
	{"truecolor", strings.Fields("TERM xterm-256color COLORTERM truecolor")},
	{"256", strings.Fields("TERM xterm-256color")},
	{"16", strings.Fields("TERM xterm")},
	{"nocolor", strings.Fields("TERM xterm-256color COLORTERM truecolor NO_COLOR 1")},
}

// arityRuns are one command line per row: none, too few and too many arguments for every command.
const arityRuns = `color
color red blue
contrast
contrast red
contrast red blue green
mix
mix red
mix red blue green
gradient
gradient red
gradient red blue green
scale
scale red blue
build
build a.yaml b.yaml
convert
convert a b
fmt
pack extra
pack list extra
check-updates extra
completion
completion elvish
`

func goldenCases() []goldenCase {
	var cases []goldenCase
	for _, p := range profiles {
		color := "always"
		if p.name == "nocolor" {
			color = "auto"
		}
		for _, line := range []string{"--help", "color red", "build ../../testdata/ember.yaml --rules /nonexistent"} {
			run := strings.Fields(line)
			cases = append(cases, goldenCase{p.name + " " + strings.Join(run[:min(2, len(run))], " "), p.env, append(slices.Clone(run), "--color", color)})
		}
	}
	for _, lang := range []string{"en", "es", "uk"} {
		for line := range strings.Lines(arityRuns) {
			args := strings.Fields(line)
			cases = append(cases, goldenCase{fmt.Sprintf("%s %s %d args", lang, args[0], len(args)-1), []string{"LANGUAGE", lang}, args})
		}
		for _, line := range []string{"colr", "color red --plian", "mix red blue --amount", "mix red blue --amount lots", "color red -q -v", "color nope", "pack lst"} {
			cases = append(cases, goldenCase{lang + " " + line, []string{"LANGUAGE", lang}, strings.Fields(line)})
		}
	}
	return cases
}

func render(t *testing.T, c goldenCase) string {
	t.Helper()
	kv := append(strings.Fields("XDG_CONFIG_HOME /nonexistent XDG_DATA_HOME /nonexistent XDG_CONFIG_DIRS /nonexistent RELMU_NO_PACKS 1"), c.env...)
	code, out, errb := runCLI(t, env(kv...), c.args...)
	return fmt.Sprintf("$ relmu %s\nexit %d\n--- stdout\n%s--- stderr\n%s", strings.Join(c.args, " "), code, out, errb)
}

// TestGoldens pins help, colour and build output per colour profile, and every arity, flag and usage error per language.
func TestGoldens(t *testing.T) {
	var b strings.Builder
	b.WriteString("Rewrite with: go test ./cmd/relmu -run TestGoldens -update-golden\n")
	for _, c := range goldenCases() {
		b.WriteString("-- " + c.name + " --\n" + render(t, c))
	}
	if *updateGolden {
		if err := os.WriteFile(goldenPath, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(b.String(), "\n-- ")
	exp := strings.Split(string(want), "\n-- ")
	for i := range max(len(got), len(exp)) {
		if i >= len(got) || i >= len(exp) || got[i] != exp[i] {
			g, e := "", ""
			if i < len(got) {
				g = got[i]
			}
			if i < len(exp) {
				e = exp[i]
			}
			t.Fatalf("golden %d differs; rerun with -update-golden if intended\n got: %q\nwant: %q", i, g, e)
		}
	}
}
