// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

const deus = "../../testdata/deus.yaml"

func TestBuild_Deus(t *testing.T) {
	rules := t.TempDir()
	code, out, errb := runCLI(t, env(), "build", deus, flagRules, rules)
	if code != exitOK || !strings.HasPrefix(out, "Deus\nChecked 82 colours in each of 2 themes (dark, light) for readability.\nAll readable. 1 note, listed below.\nAdjusted 51 colours so text stays readable.\n\nNotes\n  note  light  12 texts on ansi-black  a little hard to read: the faintest has 3.13:1 and Lc 21, aims for 3:1 and Lc 30, just legible\n") || !strings.Contains(errb, "relmu build "+deus+" --all") {
		t.Fatalf("summary: %d %q %q", code, out, errb)
	}
	code, out, errb = runCLI(t, env(), "build", deus, flagRules, rules, "--all")
	if code != exitOK || !strings.HasPrefix(out, "Deus\n\nBase colours\n") || !strings.Contains(out, "\ndark theme\nneeds: ") || !strings.Contains(out, "\n\nBackgrounds and lines\n") || !strings.Contains(out, "\nlight theme\n") {
		t.Fatalf("%d %q %s", code, out[:min(len(out), 200)], errb)
	}
	for _, row := range []string{"\n  keyword ", "\n  comment ", "\n  bright-pink ", "\nColours relmu adjusted so text stays readable\n", "\nCan you read text on these backgrounds?\n", "\nCan people with colour blindness tell error, warning and success apart?\n"} {
		if !strings.Contains(out, row) {
			t.Errorf("report lacks %q", row)
		}
	}
	code, out, _ = runCLI(t, env(), "build", deus, flagRules, rules, "--format", "json")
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

// --variant builds one variant only: the report shows it, and targets render it or are skipped.
func TestBuild_Variant(t *testing.T) {
	rules := t.TempDir()
	var r struct {
		Failures int `json:"failures"`
		Variants []struct {
			Name string `json:"name"`
		} `json:"variants"`
	}
	code, out, errb := runCLI(t, env(), "build", deus, flagRules, rules, flagVariant, "light", "--format", "json")
	if err := json.Unmarshal([]byte(out), &r); code != exitOK || err != nil || len(r.Variants) != 1 || r.Variants[0].Name != "light" {
		t.Fatalf("light: %d %v %+v %s", code, err, r, errb)
	}
	code, out, _ = runCLI(t, env(), "build", deus, flagRules, rules, flagVariant, palette.KindDark, "--format", "json")
	if err := json.Unmarshal([]byte(out), &r); code != exitOK || err != nil || len(r.Variants) != 1 || r.Variants[0].Name != palette.KindDark {
		t.Fatalf("dark: %d %v %+v", code, err, r)
	}
	code, _, errb = runCLI(t, env(), "build", deus, flagRules, rules, flagVariant, "nope")
	if code != exitFile || !strings.Contains(errb, `no variant "nope"`) {
		t.Errorf("nope: %d %s", code, errb)
	}
}

// --variant renders only that variant: a target asking for another one writes nothing.
func TestBuild_VariantNarrowsTargets(t *testing.T) {
	getenv, out := hostConfig(t, `  - {name: both, palette: deus, variant: all, format: jetbrains, output: OUT/icls}
  - {name: light, palette: deus, variant: light, format: opencode, output: OUT/opencode.json}
`)
	code, _, errb := runCLI(t, getenv, "build", deus, flagVocab, vocabFile, flagRules, t.TempDir(), flagVariant, palette.KindDark)
	if code != exitOK {
		t.Fatalf("%d %s", code, errb)
	}
	if got, want := readFile(t, filepath.Join(out, "icls")), readFile(t, "../../testdata/jetbrains/Deus Dark.icls"); got != want {
		t.Errorf("single-variant target differs from its golden")
	}
	if _, err := os.Stat(filepath.Join(out, "opencode.json")); !os.IsNotExist(err) {
		t.Errorf("light-only target written: %v", err)
	}
}

// A target collision is found before the report prints.
func TestBuild_SaysCollisionBeforeTheReport(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: a, palette: deus, format: opencode, output: OUT/x.json}\n  - {name: b, palette: deus, format: opencode, output: OUT/x.json}\n")
	code, out, errb := runCLI(t, getenv, "build", deus, flagRules, t.TempDir())
	if code != exitFile || !strings.Contains(errb, "targets a and b both write") || strings.Contains(out, "Checked") {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

// A long list keeps n items and counts the rest; exactly n is not capped.
func TestCapped_Edges(t *testing.T) {
	for _, c := range []struct {
		items []string
		n     int
		sep   string
		want  string
	}{
		{nil, 3, ", ", ""},
		{[]string{"a", "b", "c"}, 3, ", ", "a, b, c"},
		{[]string{"a", "b", "c", "d"}, 3, ", ", "a, b, c, and 1 more"},
		{[]string{"a", "b", "c"}, 2, "\n", "a\nb\nand 1 more"},
	} {
		if got := capped(c.items, c.n, c.sep); got != c.want {
			t.Errorf("capped(%q, %d, %q) = %q, want %q", c.items, c.n, c.sep, got, c.want)
		}
	}
}

func TestBuild_BelowTier(t *testing.T) {
	pal := "version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"
	code, out, errb := runStdin(t, env(), pal, "build", "-", flagRules, t.TempDir(), "--quiet")
	if code != exitBelowTier || strings.TrimSpace(out) == "0" || !strings.Contains(errb, "stdin: 57 problems; run without --quiet to see them.") {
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
		{"version: 2\n", nil, exitFile, "version 2"},
		{"background #000000\nforeground #ffffff\n", nil, exitFile, "stdin is not a relmu palette; convert it with relmu convert --to relmu."},
		{"", []string{flagVocab, "/nonexistent/v.yaml"}, exitFile, "Can’t open /nonexistent/v.yaml: no such file."},
		{"version: 1\nname: x\ncolors: {s: 'oklch(1 2'}\nvariants: {d: {kind: dark, tone: {normal: s, bright: s}, colors: {}}}\n", nil, exitBadColour, "as a colour"},
	}
	for _, c := range cases {
		stdin := c.stdin
		if stdin == "" {
			data, _ := os.ReadFile(deus)
			stdin = string(data)
		}
		code, _, errb := runStdin(t, env(), stdin, append([]string{cmdBuild, "-", flagRules, t.TempDir()}, c.args...)...)
		if code != c.code || !strings.Contains(errb, c.want) {
			t.Errorf("%v: %d %q, want %d %q", c.args, code, errb, c.code, c.want)
		}
	}
}

const loose = "version: 1\nname: t\ncolors:\n  white: '#ffffff'\n  amber: '#eab308'\nvariants:\n  dark: {kind: dark, tone: {normal: amber, bright: amber}, colors: {bg: {value: white}}}\n"

func TestFmt_InPlaceDryRunStdin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.yaml")
	if err := os.WriteFile(path, []byte(loose), 0o640); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runStdin(t, env(), "background #000000\n", "fmt", "-"); code != exitFile || !strings.Contains(errb, "stdin is not a relmu palette") {
		t.Errorf("fmt foreign: %d %q", code, errb)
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

// fmt keeps going after a bad file: the files after it are still formatted, and the error stays.
func TestFmt_ContinuesAfterABadFile(t *testing.T) {
	dir := t.TempDir()
	first, second, bad := filepath.Join(dir, "a.yaml"), filepath.Join(dir, "c.yaml"), filepath.Join(dir, "b.yaml")
	for _, path := range []string{first, second} {
		if err := os.WriteFile(path, []byte(loose), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(bad, []byte("version: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, env(), "fmt", first, bad, second)
	if code != exitFile || !strings.Contains(errb, "version 2") {
		t.Errorf("%d %q", code, errb)
	}
	for _, path := range []string{first, second} {
		if readFile(t, path) == loose {
			t.Errorf("%s left unformatted", path)
		}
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

// The Ember examples in docs/usage.d/40-palettes.md are this output.
func TestDocs_EmberExamples(t *testing.T) {
	code, out, _ := runCLI(t, env(), "build", "../../testdata/ember.yaml", flagRules, t.TempDir(), "--all")
	for _, want := range []string{
		"  accent         #e67339 → #ff9c6e      8.36:1  Lc 61  text ✓        your \"ember\"\n  accent-strong            #ff9c6e      8.36:1  Lc 61  text ✓        same as \"accent\"\n",
		"Colours relmu adjusted so text stays readable\n  accent          #e67339 → #ff9c6e  made lighter, to read as text\n  comment         #8a8178 → #948b82  made lighter, to read as background detail\n",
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

// hostConfig writes config.yaml listing deus with the given targets and returns the env that finds it.
func hostConfig(t *testing.T, targets string) (func(string) string, string) {
	t.Helper()
	cfg, out := t.TempDir(), t.TempDir()
	abs, err := filepath.Abs(deus)
	if err != nil {
		t.Fatal(err)
	}
	doc := "version: 1\npalettes: {deus: {path: " + abs + "}}\ntargets:\n" + strings.ReplaceAll(targets, "OUT", out)
	if err := os.MkdirAll(filepath.Join(cfg, "relmu"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "relmu", "config.yaml"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return env("XDG_CONFIG_HOME", cfg), out
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// build writes each target of the palette, whole or between its markers, byte-identical to the exporter goldens.
func TestBuild_WritesTargets(t *testing.T) {
	getenv, out := hostConfig(t, `  - {name: konsole, palette: deus, variant: light, format: konsole, output: OUT/konsole/Deus Light.colorscheme}
  - {name: opencode, palette: deus, format: opencode, output: OUT/opencode.json}
  - {name: region, palette: deus, format: opencode, output: OUT/region.txt, markers: {start: "# relmu start", end: "# relmu end"}}
`)
	region := filepath.Join(out, "region.txt")
	if err := os.WriteFile(region, []byte("before\n# relmu start\nold\n# relmu end\nafter\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	vocab := vocabFile
	code, _, errb := runCLI(t, getenv, "build", deus, flagVocab, vocab, flagRules, t.TempDir(), "--dry-run")
	if _, err := os.Stat(filepath.Join(out, "opencode.json")); code != exitOK || err == nil || !strings.Contains(errb, "opencode: would write") {
		t.Fatalf("dry run: %d %v %s", code, err, errb)
	}
	code, _, errb = runCLI(t, getenv, "build", deus, flagVocab, vocab, flagRules, t.TempDir())
	if code != exitOK || strings.Count(errb, ": wrote ") != 3 {
		t.Fatalf("%d %s", code, errb)
	}
	if got, want := readFile(t, filepath.Join(out, "konsole", "Deus Light.colorscheme")), readFile(t, "../../testdata/konsole/Deus Light.colorscheme"); got != want {
		t.Error("konsole target differs from its golden")
	}
	json := readFile(t, "../../testdata/opencode/deus.json")
	if got := readFile(t, filepath.Join(out, "opencode.json")); got != json {
		t.Error("opencode target differs from its golden")
	}
	if got, want := readFile(t, region), "before\n# relmu start\n"+json+"# relmu end\nafter\n"; got != want {
		t.Errorf("region target:\n%s", got)
	}
	code, _, errb = runCLI(t, getenv, "build", deus, flagVocab, vocab, flagRules, t.TempDir())
	if code != exitOK || strings.Count(errb, " already up to date") != 3 {
		t.Errorf("second build: %d %s", code, errb)
	}
	code, _, errb = runCLI(t, getenv, "build", deus, flagVocab, vocab, flagRules, t.TempDir(), "--dry-run")
	if code != exitOK || strings.Count(errb, " would stay as it is") != 3 {
		t.Errorf("dry run on written targets: %d %s", code, errb)
	}
}

// A target rendering several files writes each under output as a directory, byte-identical to the exporter goldens.
func TestBuild_MultiFileTargetIsDirectory(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: both, palette: deus, format: jetbrains, output: OUT/icls}\n")
	code, _, errb := runCLI(t, getenv, "build", deus, flagVocab, vocabFile, flagRules, t.TempDir())
	if code != exitOK || strings.Count(errb, ": wrote ") != 2 {
		t.Fatalf("%d %s", code, errb)
	}
	entries, err := os.ReadDir(filepath.Join(out, "icls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if got, want := readFile(t, filepath.Join(out, "icls", e.Name())), readFile(t, "../../testdata/jetbrains/"+e.Name()); got != want {
			t.Errorf("%s differs from its golden", e.Name())
		}
	}
	if len(entries) != 2 {
		t.Errorf("%d files", len(entries))
	}
}

func TestBuild_TargetErrors(t *testing.T) {
	cases := map[string]string{
		"  - {name: both, palette: deus, format: jetbrains, output: OUT/x, markers: {start: a, end: b}}\n": "renders 2 files, so output is a directory",
		"  - {name: nope, palette: deus, format: emacs, output: OUT/x}\n":                                  `no exporter for format "emacs"`,
		"  - {name: opt, palette: deus, format: konsole, output: OUT/x, options: {prefix: x}}\n":           "format konsole takes no options, got prefix",
	}
	for targets, want := range cases {
		getenv, out := hostConfig(t, targets)
		code, _, errb := runCLI(t, getenv, "build", deus, flagRules, t.TempDir())
		entries, _ := os.ReadDir(out)
		if code != exitFile || !strings.Contains(errb, want) || len(entries) != 0 {
			t.Errorf("%s: %d %q, %d files left", want, code, errb, len(entries))
		}
	}
}

// A palette below its tier writes no target, even one whose own export passes.
func TestBuild_BelowTierWritesNothing(t *testing.T) {
	dir := t.TempDir()
	pal := filepath.Join(dir, "grey.yaml")
	if err := os.WriteFile(pal, []byte("version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "relmu", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o750); err != nil {
		t.Fatal(err)
	}
	doc := "version: 1\npalettes: {grey: {path: " + pal + "}}\ntargets:\n  - {name: p, palette: grey, format: preview, output: " + dir + "/p.html}\n"
	if err := os.WriteFile(cfg, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", dir), "build", pal, flagRules, t.TempDir())
	if _, err := os.Stat(filepath.Join(dir, "p.html")); code != exitBelowTier || err == nil {
		t.Errorf("%d %v %s", code, err, errb)
	}
}

// A target declared in $XDG_CONFIG_HOME/relmu/targets is a format host-config targets name; pins the docs example.
func TestBuild_DeclaredTarget(t *testing.T) {
	cfg, out := t.TempDir(), t.TempDir()
	ember, err := filepath.Abs("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cfg, "relmu", "targets")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"../config.yaml":  "version: 1\npalettes: {ember: {path: " + ember + "}}\ntargets:\n  - {name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: " + out + "/ember.ini}\n",
		"fuzzel.yaml":     "version: 1\nname: fuzzel\nartifacts:\n  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}\n",
		"fuzzel.ini.tmpl": "[colors]\nbackground={{.colors.bg.hex_no_hash}}ff\ntext={{tag \"fg\" | hex_no_hash}}ff\nselection={{tag \"accent\" | darken 0.2 | hex_no_hash}}ff\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg), "build", ember, flagRules, t.TempDir(), "--quiet")
	if code != exitOK || errb != "" {
		t.Fatalf("%d %s", code, errb)
	}
	if got, want := readFile(t, filepath.Join(out, "ember.ini")), "[colors]\nbackground=1b1b1fff\ntext=f7f3eaff\nselection=bb5e30ff\n"; got != want {
		t.Errorf("ember.ini = %q, want %q", got, want)
	}
}

// A declared target rendering a file outside its output is a usage error, not a bug.
func TestBuild_TargetFileOutsideOutput(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: escape, palette: deus, variant: dark, format: escape, output: OUT/x}\n")
	dir := filepath.Join(getenv("XDG_CONFIG_HOME"), "relmu", "targets")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"e.yaml": "version: 1\nname: escape\nartifacts:\n  - {file: '../x', template: e.tmpl}\n",
		"e.tmpl": "x",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, getenv, "build", deus, flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "not a relative path inside the output") || strings.Contains(errb, "issues") {
		t.Errorf("%d %q", code, errb)
	}
}

// A target rendering no file for its variants is a usage error, not a silent no-op.
func TestBuild_TargetRendersNoFile(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: none, palette: deus, variant: dark, format: light-only, output: OUT/x}\n")
	dir := filepath.Join(getenv("XDG_CONFIG_HOME"), "relmu", "targets")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"l.yaml": "version: 1\nname: light-only\nartifacts:\n  - {file: l.txt, template: l.tmpl, kind: light}\n",
		"l.tmpl": "x",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, getenv, "build", deus, flagRules, t.TempDir())
	entries, _ := os.ReadDir(out)
	if code != exitFile || !strings.Contains(errb, "renders no file for variants") || len(entries) != 0 {
		t.Errorf("%d %q, %d files", code, errb, len(entries))
	}
}

// Two status tags one colour apart fail the colour-vision gate: build exits 4 and the summary names the pair.
func TestBuild_VisionPairBelow(t *testing.T) {
	ember := readFile(t, filepath.Join(repoRoot(t), "testdata", "ember.yaml"))
	pal := strings.Replace(ember, "      comment: {value: ash}\n", "      comment: {value: ash}\n      error: {value: 'oklch(75% 0.15 30)'}\n      warning: {value: 'oklch(75% 0.15 30)'}\n", 1)
	code, out, _ := runStdin(t, env(), pal, "build", "-", flagRules, t.TempDir(), "--format", "tsv")
	if code != exitBelowTier || !strings.Contains(out, "status\tsrgb\tdark\terror\twarning\tdeutan\t0.0000\t0.00\tfalse\n") {
		t.Errorf("%d %q", code, out)
	}
	if code, _, errb := runStdin(t, env(), ember, "build", "-", flagRules, t.TempDir(), "--quiet"); code != exitOK {
		t.Errorf("ember: %d %s", code, errb)
	}
}

// Each target resolves in its own gamut: css keeps a Display P3 colour, kitty gets it mapped into sRGB.
func TestBuild_TargetGamut(t *testing.T) {
	dir, cfg := t.TempDir(), t.TempDir()
	pal := filepath.Join(dir, "wide.yaml")
	src := strings.Replace(readFile(t, "../../testdata/ember.yaml"), "ember: oklch(68% 0.16 45)", "ember: color(display-p3 1 0.4 0)", 1)
	doc := "version: 1\npalettes: {wide: {path: " + pal + "}}\ntargets:\n" +
		"  - {name: web, palette: wide, format: css, output: " + filepath.Join(dir, "wide.css") + "}\n" +
		"  - {name: term, palette: wide, variant: dark, format: kitty, output: " + filepath.Join(dir, "wide.conf") + "}\n"
	for path, data := range map[string]string{pal: src, filepath.Join(cfg, "relmu", "config.yaml"): doc} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg), "build", pal, "--all", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("%d %s", code, errb)
	}
	if !strings.Contains(out, "Colours moved into srgb, the colours this app can show\n  accent  oklch(71% 0.2411 42.31) → #ff6400") {
		t.Errorf("report lacks the sRGB mapping:\n%s", out)
	}
	if !strings.Contains(out, "\nEmber in display-p3\n") {
		t.Errorf("report lacks the Display P3 theme css shows:\n%s", out)
	}
	wide := color.MustParse("color(display-p3 1 0.4 0)")
	beyond := false
	for _, line := range strings.Split(readFile(t, filepath.Join(dir, "wide.css")), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "--ember-accent: "); ok {
			c := color.MustParse(strings.TrimSuffix(v, ";"))
			if !gamut.In(c, color.DisplayP3, gamut.Eps) {
				t.Errorf("css accent %s leaves Display P3", c)
			}
			beyond = beyond || !gamut.In(c, color.SRGBSpace, gamut.Eps)
		}
	}
	if !beyond {
		t.Error("css accent never leaves sRGB, so the P3 theme was not used")
	}
	_, js, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "build", pal, "--format", "json", "--dry-run", flagRules, t.TempDir())
	var r palette.Report
	if err := json.Unmarshal([]byte(js), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Wider) != 1 || r.Wider[0].Gamut != color.DisplayP3.Name {
		t.Errorf("wider reports %+v, want one display-p3 report", r.Wider)
	}
	// error borrows accent’s chroma at the red hue, a hair outside P3; every declared colour stays inside.
	if m := r.Wider[0].Variants[0].Mapped; len(m) != 1 || m[0].Tag != "error" || m[0].DeltaE > 0.01 {
		t.Errorf("wider maps %+v, want only error at ΔE ≤ 0.01", m)
	}
	// error borrows accent’s chroma at the red hue, so it maps beside accent itself.
	if m := r.Variants[0].Mapped; len(m) != 2 || m[0].Tag != accentTag || m[0].ToHex != gamut.MapCSS(wide).Hex() || m[1].Tag != "error" {
		t.Errorf("sRGB mappings %+v, want accent %s then error", m, gamut.MapCSS(wide).Hex())
	}
	accent := r.Variants[0].Tags[0]
	if conf := readFile(t, filepath.Join(dir, "wide.conf")); accent.Tag != accentTag || !strings.Contains(conf, "cursor "+accent.Hex) {
		t.Errorf("kitty cursor is not the sRGB theme’s %s %s:\n%s", accent.Tag, accent.Hex, conf)
	}
}

// Each tag’s source is an object naming its kind and inputs, never prose.
func TestBuild_SourceIsStructured(t *testing.T) {
	code, out, _ := runCLI(t, env(), "build", "example:dusk", "--format", "json", flagRules, t.TempDir())
	var r palette.Report
	if err := json.Unmarshal([]byte(out), &r); err != nil || code != exitOK {
		t.Fatalf("%d %v", code, err)
	}
	want := map[string]string{
		accentTag:       `{"kind":"declared","color":"accent","value":"haze"}`,
		"accent-strong": `{"kind":"fallback","tag":"accent"}`,
		blueHue:         `{"kind":"served-by","color":"accent","value":"haze"}`,
		"bright-blue":   `{"kind":"generated","tone":"frost","hue":250}`,
		"diff-added-bg": `{"kind":"mix","mix":{"a":"bg","b":"diff-added","percent":9,"space":"srgb"}}`,
	}
	for _, tr := range r.Variants[0].Tags {
		if w, ok := want[tr.Tag]; ok {
			if got, _ := json.Marshal(tr.Source); string(got) != w {
				t.Errorf("%s source %s, want %s", tr.Tag, got, w)
			}
		}
	}
}

// A colour name one adjacent swap from a vocabulary tag builds with a warning; --quiet drops it.
func TestBuild_TypoWarns(t *testing.T) {
	data, err := os.ReadFile("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	typo := strings.Replace(string(data), "      comment: {value: ash}\n", "      comment: {value: ash}\n      bg-panle: {value: ash}\n", 1)
	code, _, errb := runStdin(t, env(), typo, "build", "-", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "warning:") || !strings.Contains(errb, "bg-panle") || !strings.Contains(errb, "bg-panel") {
		t.Errorf("%d %q", code, errb)
	}
	if _, _, errb := runStdin(t, env(), typo, "build", "-", flagRules, t.TempDir(), "--quiet"); strings.Contains(errb, "warning:") {
		t.Errorf("--quiet still warns: %q", errb)
	}
}

// A palette still saying soul builds, with a bold warning: once per variant; --quiet drops it.
func TestBuild_SoulWarns(t *testing.T) {
	data, err := os.ReadFile("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	old := strings.ReplaceAll(string(data), "tone:", "soul:")
	code, _, errb := runStdin(t, env(), old, "build", "-", flagRules, t.TempDir())
	if code != exitOK || strings.Count(errb, "warning: palette stdin: variant ") != 2 || !strings.Contains(errb, "soul is now called tone") {
		t.Errorf("%d %q", code, errb)
	}
	if _, _, errb := runStdin(t, env(), old, "build", "-", flagRules, t.TempDir(), "--quiet"); strings.Contains(errb, "warning:") {
		t.Errorf("--quiet still warns: %q", errb)
	}
}
