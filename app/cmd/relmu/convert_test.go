// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
)

// konsoleFormat is the Konsole format name.
const konsoleFormat = "konsole"

const deusDark = "../../testdata/konsole/Deus Dark.colorscheme"

// Konsole → Konsole is byte for byte; stderr only counts the colours below their tier.
func TestConvert_KonsoleRoundTrip(t *testing.T) {
	want, err := os.ReadFile(deusDark)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errb := runCLI(t, env(), "convert", deusDark, flagTo, konsoleFormat, flagRules, t.TempDir())
	if code != exitOK || out != string(want) || errb != "converting "+deusDark+"…\n9 colours stay below their tier in this theme, on tags the file does not write.\n" {
		t.Errorf("%d %q", code, errb[:min(len(errb), 200)])
	}
}

// --to relmu prints a palette that parses back with every imported colour.
func TestConvert_ToRelmu(t *testing.T) {
	code, out, errb := runCLI(t, env(), "convert", deusDark, flagTo, "relmu", flagRules, t.TempDir(), "--quiet")
	p, err := palette.Parse([]byte(out), "stdout")
	if code != exitOK || err != nil || errb != "" {
		t.Fatalf("%d %v %q", code, err, errb)
	}
	if v, _ := p.Colors.Get("red"); p.Name != "Deus" || v != "#f8998e" || p.Variants[0].Key != palette.KindDark {
		t.Errorf("%+v", p)
	}
}

// --output writes the exporter’s file name into the directory, creating it.
func TestConvert_OutputDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	code, out, errb := runCLI(t, env(), "convert", deusDark, flagTo, konsoleFormat, "--output", dir, flagRules, t.TempDir(), "--quiet")
	if code != exitOK || out != "" || errb != "" {
		t.Fatalf("%d %q %q", code, out, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "Deus Dark.colorscheme")); err != nil {
		t.Error(err)
	}
}

// --output naming a file for a one-file format writes exactly that file; an existing directory still holds the exporter’s name.
func TestConvert_OutputFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "out.json")
	code, out, errb := runCLI(t, env(), "convert", deusDark, flagTo, "opencode", "--output", file, flagRules, t.TempDir(), "--quiet")
	data, err := os.ReadFile(file)
	if code != exitOK || out != "" || errb != "" || err != nil || !strings.Contains(string(data), "\"theme\"") {
		t.Fatalf("%d %q %q %v", code, out, errb, err)
	}
	dir := t.TempDir()
	if code, _, errb := runCLI(t, env(), "convert", deusDark, flagTo, "opencode", "--output", dir, flagRules, t.TempDir(), "--quiet"); code != exitOK || errb != "" {
		t.Fatalf("directory: %d %q", code, errb)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("directory holds %d entries, want the exporter’s one file", len(entries))
	}
}

// A scheme below every tier still converts: convert is faithful and exits 0.
func TestConvert_BelowTierExitsZero(t *testing.T) {
	grey := "[General]\nDescription=Grey\n[Background]\nColor=119,119,119\n[Foreground]\nColor=255,255,255\n[Color1]\nColor=120,0,0\n[Color1Intense]\nColor=130,0,0\n"
	code, out, errb := runStdin(t, env(), grey, "convert", "-", "--from", konsoleFormat, flagTo, konsoleFormat, flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(out, "Color=119,119,119") || !strings.Contains(errb, "58 colours stay below their tier in this theme; relmu fix <file> shows which.") {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

func TestConvert_BadInput(t *testing.T) {
	unknown := filepath.Join(t.TempDir(), "x.unknown")
	if err := os.WriteFile(unknown, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-", konsoleFormat}, "needs --from"},
		{[]string{unknown, konsoleFormat}, "No format claims " + unknown},
		{[]string{deusDark, konsoleFormat, "--from", "nope"}, `relmu reads no format "nope"`},
		{[]string{deusDark, "nope"}, `relmu writes no format "nope"`},
		{[]string{deusDark, konsoleFormat, "--option", "prefix=x"}, "format konsole takes no options, got prefix"},
	} {
		code, _, errb := runStdin(t, env(), "", append([]string{cmdConvert, tc.args[0], flagTo}, append(tc.args[1:], flagRules, t.TempDir())...)...)
		if code != exitUsage || !strings.Contains(errb, tc.want) {
			t.Errorf("%v: %d %q, want %q", tc.args, code, errb, tc.want)
		}
	}
}

// Every .json format is told apart by its content; an unnamed theme is named after its file.
func TestConvert_JSONSniffing(t *testing.T) {
	dir := t.TempDir()
	for file, doc := range map[string]string{
		"wal.json":  `{"special": {"background": "#000000", "foreground": "#ffffff"}, "colors": {"color0": "#000000", "color1": "#ff0000"}}`,
		"sexy.json": `{"name": "Sexy", "color": ["#000000","#ff0000","#00ff00","#ffff00","#0000ff","#ff00ff","#00ffff","#ffffff","#000000","#ff0000","#00ff00","#ffff00","#0000ff","#ff00ff","#00ffff","#ffffff"], "foreground": "#ffffff", "background": "#000000"}`,
		"oc.json":   `{"theme": {"background": "#000000", "text": "#ffffff", "error": "#ff0000"}}`,
		"code.json": `{"name": "Code", "colors": {"editor.background": "#000000", "editor.foreground": "#ffffff"}}`,
	} {
		path := filepath.Join(dir, file)
		if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		code, out, errb := runCLI(t, env(), "convert", path, flagTo, "relmu", flagRules, t.TempDir(), "--quiet")
		p, err := palette.Parse([]byte(out), file)
		if code != exitOK || err != nil {
			t.Errorf("%s: %d %v %s", file, code, err, errb)
			continue
		}
		want := map[string]string{"wal.json": "wal", "sexy.json": "Sexy", "oc.json": "oc", "code.json": "Code"}[file]
		if p.Name != want {
			t.Errorf("%s: name %q, want %q", file, p.Name, want)
		}
	}
}

// --templates renders a Tinted Theming repository into --output, keeping each file’s relative path.
func TestConvert_Templates(t *testing.T) {
	repo := t.TempDir()
	for name, data := range map[string]string{
		"templates/config.yaml": "a:\n  filename: themes/a/{{ scheme-system }}-{{ scheme-slug }}.txt\n  supported-systems: [base16, base24]\n",
		"templates/a.mustache":  "{{scheme-name}} {{base00-hex}} {{base11-hex}}\n",
	} {
		if err := os.MkdirAll(filepath.Join(repo, filepath.Dir(name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	code, out, errb := runCLI(t, env(), "convert", deusDark, "--templates", repo, "--output", dir, flagRules, t.TempDir(), "--quiet")
	if code != exitOK || out != "" || errb != "" {
		t.Fatalf("%d %q %q", code, out, errb)
	}
	for file, want := range map[string]string{"base16-deus.txt": "Deus 0d0d0d \n", "base24-deus.txt": "Deus 0d0d0d 0d0d0d\n"} {
		if got, err := os.ReadFile(filepath.Join(dir, "themes", "a", file)); err != nil || string(got) != want {
			t.Errorf("%s: %q %v, want %q", file, got, err, want)
		}
	}
	for _, args := range [][]string{{flagTo, "base16", "--templates", repo}, {}} {
		code, _, errb := runCLI(t, env(), append([]string{cmdConvert, deusDark, flagRules, t.TempDir()}, args...)...)
		if code != exitUsage || !strings.Contains(errb, "exactly one of --to and --templates") {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
	code, _, errb = runCLI(t, env(), "convert", deusDark, "--templates", t.TempDir(), "--output", dir, flagRules, t.TempDir())
	if code != exitFile || !strings.Contains(errb, "templates/config.yaml") {
		t.Errorf("empty repository: %d %q", code, errb)
	}
}

// --to names a declared target from --targets; one clashing with a built-in format is a broken file (exit 6).
func TestConvert_DeclaredTarget(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("bg.yaml", "version: 1\nname: bg\nartifacts:\n  - {file: bg.txt, template: bg.mustache}\n")
	write("bg.mustache", "{{name}} {{kind}} {{colors.bg.hex}}\n")
	code, out, errb := runCLI(t, env(), "convert", deusDark, flagTo, "bg", "--targets", dir, flagRules, t.TempDir(), "--quiet")
	if code != exitOK || out != "Deus dark #0d0d0d\n" || errb != "" {
		t.Errorf("%d %q %q", code, out, errb)
	}
	write("reserved.yaml", "version: 1\nname: relmu\nartifacts:\n  - {file: r, template: bg.mustache}\n")
	code, _, errb = runCLI(t, env(), "convert", deusDark, flagTo, "bg", "--targets", dir, flagRules, t.TempDir())
	if code != exitFile || !strings.Contains(errb, "target name relmu is reserved") {
		t.Errorf("reserved: %d %q", code, errb)
	}
	if err := os.Remove(filepath.Join(dir, "reserved.yaml")); err != nil {
		t.Fatal(err)
	}
	write("fixed.yaml", "version: 1\nname: fixed\nartifacts:\n  - {file: fixed.txt, template: bg.mustache}\n")
	code, _, errb = runCLI(t, env(), "convert", "example:dusk", flagTo, "fixed", "--targets", dir, flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "both write fixed.txt") || strings.Contains(errb, "issues") {
		t.Errorf("fixed file: %d %q", code, errb)
	}
	if err := os.Remove(filepath.Join(dir, "fixed.yaml")); err != nil {
		t.Fatal(err)
	}
	write("outside.yaml", "version: 1\nname: outside\nartifacts:\n  - {file: '../x', template: bg.mustache}\n")
	code, _, errb = runCLI(t, env(), "convert", "example:dusk", flagTo, "outside", "--targets", dir, flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "not a relative path inside the output") || strings.Contains(errb, "issues") {
		t.Errorf("outside file: %d %q", code, errb)
	}
	if err := os.Remove(filepath.Join(dir, "outside.yaml")); err != nil {
		t.Fatal(err)
	}
	write("clash.yaml", "version: 1\nname: konsole\nartifacts:\n  - {file: k, template: bg.mustache}\n")
	code, _, errb = runCLI(t, env(), "convert", deusDark, flagTo, "bg", "--targets", dir, flagRules, t.TempDir())
	if code != exitFile || !strings.Contains(errb, filepath.Join(dir, "clash.yaml")+": target name konsole is reserved") {
		t.Errorf("clash: %d %q", code, errb)
	}
}

// --option configures an exporter, so a template repository refuses it.
func TestConvert_OptionNotForTemplates(t *testing.T) {
	code, _, errb := runCLI(t, env(), "convert", deusDark, "--templates", t.TempDir(), "--option", "prefix=x", "--output", t.TempDir(), flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "--option applies to --to, not --templates") {
		t.Errorf("%d %q", code, errb)
	}
}

// Several output files without --output is a usage error naming them, with nothing written to stdout.
func TestConvert_SeveralFilesNeedOutput(t *testing.T) {
	code, out, errb := runCLI(t, env(), "convert", duskRef, flagTo, "kitty", flagRules, t.TempDir())
	if code != exitUsage || out != "" || !strings.Contains(errb, "kitty writes 2 files (dusk-dark.conf, dusk-light.conf); name a directory with --output.") {
		t.Errorf("--to: %d %q %q", code, out, errb)
	}
	code, out, errb = runCLI(t, env(), "convert", deusDark, "--templates", t.TempDir(), flagRules, t.TempDir())
	if code != exitUsage || out != "" || !strings.Contains(errb, "--templates writes one file per template") {
		t.Errorf("--templates: %d %q %q", code, out, errb)
	}
}

// CSS → CSS through convert is byte for byte; --option prefix renames the properties.
func TestConvert_CSSRoundTrip(t *testing.T) {
	const deusCSS = "../../testdata/css/deus.css"
	want, err := os.ReadFile(deusCSS)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errb := runCLI(t, env(), "convert", deusCSS, flagTo, "css", flagRules, t.TempDir(), "--quiet")
	if code != exitOK || out != string(want) {
		t.Errorf("%d %q", code, errb)
	}
	code, out, _ = runCLI(t, env(), "convert", deusCSS, flagTo, "css", "--option", "prefix=ui", flagRules, t.TempDir(), "--quiet")
	if code != exitOK || !strings.Contains(out, "\n  --ui-bg: ") {
		t.Errorf("prefix: %d", code)
	}
}

// --vocabulary reaches the importer: an untagged swatch file names its colours by that vocabulary’s hues.
func TestConvert_VocabularyReachesImporter(t *testing.T) {
	dir := t.TempDir()
	gpl := filepath.Join(dir, "set.gpl")
	vocab := filepath.Join(dir, "vocabulary.yaml")
	def, err := os.ReadFile("../../palette/vocabulary/default.yaml")
	if err != nil {
		t.Fatal(err)
	}
	own := strings.Replace(string(def), "  - {name: orange, centre: 55}\n", "  - {name: vermilion, centre: 40}\n  - {name: orange, centre: 55}\n", 1)
	for path, data := range map[string]string{gpl: "GIMP Palette\nName: Set\n16 16 16\n240 240 240\n255 90 30\n", vocab: own} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{{nil, "  red-"}, {[]string{flagVocab, vocab}, "  vermilion-"}} {
		code, out, errb := runCLI(t, env(), append([]string{"convert", gpl, flagTo, relmuFormat, flagRules, t.TempDir(), "--quiet"}, c.args...)...)
		if code != exitOK || !strings.Contains(out, c.want) {
			t.Errorf("%v: %d, want %q in\n%s%s", c.args, code, c.want, out, errb)
		}
	}
}

// A relmu palette converts by example: reference or --from relmu on stdin, adjusted as build adjusts it.
func TestConvert_FromRelmu(t *testing.T) {
	dusk, ok, err := examples.Ref(duskRef)
	if !ok || err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{cmdConvert, duskRef},
		{cmdConvert, "--from", relmuFormat, "-"},
	} {
		dir := t.TempDir()
		code, _, errb := runStdin(t, env(), string(dusk), append(args, flagTo, "kitty", "--output", dir, flagRules, t.TempDir())...)
		if code != exitOK || strings.Contains(errb, "below") || !strings.Contains(errb, "wrote "+filepath.Join(dir, "dusk-dark.conf")+"\n") {
			t.Fatalf("%v: %d, not adjusted: %q", args, code, errb)
		}
		if _, err := os.Stat(filepath.Join(dir, "dusk-light.conf")); err != nil {
			t.Error(err)
		}
	}
}

// fix refuses a relmu palette and names build instead.
func TestFix_RelmuPaletteIsUsage(t *testing.T) {
	code, _, errb := runCLI(t, env(), "fix", duskRef)
	if code != exitUsage || !strings.Contains(errb, "relmu build") {
		t.Errorf("%d %q", code, errb)
	}
}

// An exporter refusal prints its reason by default and stays silent under --quiet, keeping exit 4.
func TestConvert_BelowTierReason(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		var out, errb bytes.Buffer
		a := newApp(nil, &out, &errb, env())
		a.quiet = quiet
		err := a.belowTierReason(fmt.Errorf("dircolors: 2 styles stay below the text tier; nothing was written: %w", format.ErrBelowTier))
		if !errors.Is(err, format.ErrBelowTier) {
			t.Errorf("exit code lost: %v", err)
		}
		if quiet != (errb.Len() == 0) {
			t.Errorf("quiet %v: stderr %q", quiet, errb.String())
		}
		if !quiet && !strings.Contains(errb.String(), "error: dircolors: 2 styles stay below the text tier") {
			t.Errorf("reason not printed: %q", errb.String())
		}
	}
}

// A file name that would write outside --output is a usage error, not a bug.
func TestWriteConverted_NameOutsideOutputIsUsage(t *testing.T) {
	a := newApp(nil, &bytes.Buffer{}, &bytes.Buffer{}, env())
	err := a.writeConverted(map[string][]byte{"../../evil.yaml": []byte("x")}, t.TempDir(), false)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != exitUsage || !strings.Contains(err.Error(), "leaves") {
		t.Errorf("err = %v", err)
	}
}

// Binary output refuses a terminal, naming --output and a redirect; text and pipes still get it.
func TestWriteConverted_BinaryRefusesTerminal(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(nil, &out, &errb, env())
	a.terminal = func(any) bool { return true }
	err := a.writeConverted(map[string][]byte{"x.aco": {0, 1, 0, 0}}, "", false)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != exitUsage || out.Len() != 0 {
		t.Fatalf("binary: err %v, wrote %d bytes", err, out.Len())
	}
	if !strings.Contains(err.Error(), "--output") || !strings.Contains(err.Error(), "redirect") {
		t.Errorf("fix not named: %v", err)
	}
	if err := a.writeConverted(map[string][]byte{"x.txt": []byte("hi\n")}, "", false); err != nil || out.String() != "hi\n" {
		t.Fatalf("text: %v %q", err, out.String())
	}
	a.terminal = func(any) bool { return false }
	out.Reset()
	if err := a.writeConverted(map[string][]byte{"x.aco": {0, 1, 0, 0}}, "", false); err != nil || out.Len() != 4 {
		t.Fatalf("pipe: %v %q", err, out.Bytes())
	}
}

// --to relmu names its file after the slugged palette name.
func TestConvert_RelmuFileNameIsSlugged(t *testing.T) {
	dusk, ok, err := examples.Ref(duskRef)
	if !ok || err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "in.yaml")
	body := strings.Replace(string(dusk), "name: Dusk", "name: Golden Rod", 1)
	if err := os.WriteFile(in, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	code, _, errb := runCLI(t, env(), cmdConvert, in, flagTo, relmuFormat, "--output", out, flagRules, t.TempDir(), "--quiet")
	if code != exitOK {
		t.Fatalf("%d %q", code, errb)
	}
	if _, err := os.Stat(filepath.Join(out, "golden-rod.yaml")); err != nil {
		t.Error(err)
	}
}
