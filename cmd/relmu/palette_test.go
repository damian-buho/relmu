// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const deus = "../../testdata/palette-lab/deus.yaml"

func TestBuild_Deus(t *testing.T) {
	rules := t.TempDir()
	code, out, errb := runCLI(t, env(), "build", deus, "--rules", rules)
	if code != exitOK || !strings.HasPrefix(out, "# Deus palette report\n\n## dark\n") || !strings.Contains(out, "\n## light\n") {
		t.Fatalf("%d %q %s", code, out[:min(len(out), 200)], errb)
	}
	for _, row := range []string{"| keyword |", "| comment |", "| bright-pink |", "Lightness nudges:"} {
		if !strings.Contains(out, row) {
			t.Errorf("report lacks %q", row)
		}
	}
	code, out, _ = runCLI(t, env(), "build", deus, "--rules", rules, "--json")
	var r struct {
		Name     string `json:"name"`
		Failures int    `json:"failures"`
		Variants []struct {
			Name string `json:"name"`
			Tags []struct {
				Tag  string `json:"tag"`
				Tier string `json:"tier"`
			} `json:"tags"`
		} `json:"variants"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != exitOK || r.Name != "Deus" || len(r.Variants) != 2 {
		t.Fatalf("%d %v %+v", code, err, r)
	}
}

// palette-lab’s vocabulary through the CLI reproduces its report, up to nudge order and the spelled-out mix space.
func TestBuild_LabVocabulary(t *testing.T) {
	code, out, _ := runCLI(t, env(), "build", deus, "--vocabulary", "../../testdata/palette-lab/vocabulary.yaml", "--rules", t.TempDir())
	want, err := os.ReadFile("../../testdata/palette-lab/dist/report.md")
	if err != nil {
		t.Fatal(err)
	}
	got := strings.ReplaceAll(out, ", srgb)", ")")
	if code != exitOK || len(got) != len(want) || sortedLines(got) != sortedLines(string(want)) {
		t.Errorf("%d: report differs from palette-lab beyond line order", code)
	}
}

func sortedLines(s string) string {
	ls := strings.Split(s, "\n")
	slices.Sort(ls)
	return strings.Join(ls, "\n")
}

func TestBuild_BelowTier(t *testing.T) {
	pal := "version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"
	code, out, errb := runStdin(t, env(), pal, "build", "-", "--rules", t.TempDir(), "--quiet")
	if code != exitBelowTier || strings.TrimSpace(out) == "0" || !strings.Contains(errb, "stdin: ") || !strings.Contains(errb, "below their tier") {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

func TestBuild_BadInput(t *testing.T) {
	cases := []struct {
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"version: 2\n", nil, exitUsage, "version 2"},
		{"", []string{"--vocabulary", "/nonexistent/v.yaml"}, exitUsage, "no such file"},
		{"version: 1\nname: x\ncolors: {s: 'oklch(1 2'}\nvariants: {d: {kind: dark, soul: {normal: s, bright: s}, colors: {}}}\n", nil, exitBadColour, "as a colour"},
	}
	for _, c := range cases {
		stdin := c.stdin
		if stdin == "" {
			data, _ := os.ReadFile(deus)
			stdin = string(data)
		}
		code, _, errb := runStdin(t, env(), stdin, append([]string{"build", "-", "--rules", t.TempDir()}, c.args...)...)
		if code != c.code || !strings.Contains(errb, c.want) {
			t.Errorf("%v: %d %q, want %d %q", c.args, code, errb, c.code, c.want)
		}
	}
}

const loose = "version: 1\nname: t\ncolors:\n  white: '#ffffff'\n  amber: '#eab308'\nvariants:\n  dark: {kind: dark, soul: {normal: amber, bright: amber}, colors: {bg: {value: white}}}\n"

func TestFmt_InPlaceDryRunStdin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.yaml")
	if err := os.WriteFile(path, []byte(loose), 0o640); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runCLI(t, env(), "fmt", "--dry-run", path)
	if data, _ := os.ReadFile(path); code != exitOK || !strings.Contains(out, "would rewrite (2 colours)") || string(data) != loose {
		t.Fatalf("dry run: %d %q, file changed %v", code, out, string(data) != loose)
	}
	code, out, _ = runCLI(t, env(), "fmt", path)
	data, _ := os.ReadFile(path)
	if code != exitOK || !strings.Contains(out, "rewritten (2 colours)") || !strings.Contains(string(data), `amber: "oklch(79.52% 0.1617 86.05)"`) {
		t.Fatalf("in place: %d %q\n%s", code, out, data)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o640 {
		t.Errorf("mode %v, want 0640", st.Mode().Perm())
	}
	if code, out, _ = runCLI(t, env(), "fmt", path); code != exitOK || !strings.Contains(out, "already canonical") {
		t.Errorf("second run: %d %q", code, out)
	}
	code, out, _ = runStdin(t, env(), loose, "fmt", "-")
	if code != exitOK || out != string(data) {
		t.Errorf("stdin: %d\n%s", code, out)
	}
	if ents, _ := os.ReadDir(filepath.Dir(path)); len(ents) != 1 {
		t.Errorf("temporary files left: %v", ents)
	}
}

// Concurrent fmt runs on one file all succeed and leave it canonical.
func TestFmt_Concurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.yaml")
	if err := os.WriteFile(path, []byte(loose), 0o600); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() { codes[i], _, _ = runCLI(t, env(), "fmt", "--quiet", path) })
	}
	wg.Wait()
	for i, c := range codes {
		if c != exitOK {
			t.Errorf("run %d exited %d", i, c)
		}
	}
	if code, out, _ := runCLI(t, env(), "fmt", path); code != exitOK || !strings.Contains(out, "already canonical") {
		t.Errorf("after: %d %q", code, out)
	}
}

// The Ember examples in docs/how-to/cli.md are this output.
func TestDocs_EmberExamples(t *testing.T) {
	code, out, _ := runCLI(t, env(), "build", "../../testdata/ember.yaml", "--rules", t.TempDir())
	for _, want := range []string{
		"| accent | `#ff9c6e` | accent = ember | 8.36 | 61 | text | yes |\n| accent-strong | `#ff9c6e` | via accent | 8.36 | 61 | text | yes |\n| ansi-black | `#1b1b1f` | via bg-element | 1.00 | 0 |  |  |\n",
		"Lightness nudges:\n\n- accent: L 68.0% → 78.5% for text\n- comment: L 60.9% → 64.2% for ambient\n",
	} {
		if code != exitOK || !strings.Contains(out, want) {
			t.Errorf("%d: build lacks %q", code, want)
		}
	}
	data, err := os.ReadFile("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ember.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := runCLI(t, env(), "fmt", "--dry-run", path); out != path+": would rewrite (3 colours)\n" {
		t.Errorf("fmt dry run: %q", out)
	}
	if _, out, _ := runStdin(t, env(), string(data), "fmt", "-"); !strings.Contains(out, "  ash: \"oklch(60.85% 0.0173 67.49)\"\n  ember: \"oklch(68% 0.16 45)\"\n") {
		t.Errorf("fmt stdin: %q", out)
	}
}
