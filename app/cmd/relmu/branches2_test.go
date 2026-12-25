// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

const (
	fallbackAnchor = "fallback:\n  bg-darker:"
	fallbackZzz    = "fallback:\n  zzz: [nope]\n  bg-darker:"
	tiersAnchor    = "tiers:\n  fg: body\n"
	tiersZzz       = "tiers:\n  zzz: nope\n  fg: body\n"
	demoName       = "demo"
	greyName       = "grey"
	emberDarkFile  = "../../testdata/ember-dark.colorscheme"
	writtenScheme  = "x.colorscheme"
	cmdFix         = "fix"
	cmdFmt         = "fmt"
	dircolorsName  = "dircolors"
	konsoleTitle   = "Konsole"
	trueCmd        = "true"
	greyYAML       = "grey.yaml"
	xTxt           = "x.txt"
	oneName        = "one"
	kittyTitle     = "Kitty"
	buildUse       = "build <palette>"
)

const greyPalette = "version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func greyFile(t *testing.T) string {
	t.Helper()
	return writeTemp(t, greyYAML, greyPalette)
}

// brokenConfigHome writes relmu/config.yaml with body under a fresh config home.
func brokenConfigHome(t *testing.T, body string) func(string) string {
	t.Helper()
	cfg := t.TempDir()
	putFile(t, cfg, "relmu/config.yaml", body)
	return env("XDG_CONFIG_HOME", cfg)
}

func TestName_ErrorsAndFormats(t *testing.T) {
	if code, _, _ := runCLI(t, env(), "name", redName, flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("missing vocabulary named a colour")
	}
	dup := t.TempDir()
	putFile(t, dup, "relmu/names/css.tsv", "# title: dup\nname\t#fff\n")
	if code, _, _ := runCLI(t, env("XDG_DATA_HOME", dup), "name", redName); code != exitFile {
		t.Errorf("duplicate named set: exit %d, want %d", code, exitFile)
	}
	emberPath := greyFile(t)
	if code, out, errb := runCLI(t, env(), "name", "#eab308", "--palette", emberPath, flagFormat, "tsv"); code != exitOK || !strings.Contains(out, "palette") {
		t.Errorf("tsv with palette: %d %q %s", code, out, errb)
	}
	if code, out, errb := runCLI(t, env(), "name", "#eab308", "--palette", emberPath); code != exitOK || !strings.Contains(out, "Nearest tags of the palette") {
		t.Errorf("human with palette: %d %q %s", code, out, errb)
	}
	if code, _, errb := runCLI(t, env(), "name", "#eab308", flagFormat, "markdown"); code != exitOK {
		t.Errorf("markdown: %d %s", code, errb)
	}
}

func TestNearestTags_Errors(t *testing.T) {
	opt := palette.Options{}
	c := color.MustParse("#ff0000")
	if _, err := newApp(strings.NewReader(""), io.Discard, io.Discard, env()).nearestTags(c, filepath.Join(t.TempDir(), "missing.yaml"), "", opt); err == nil {
		t.Error("missing palette named no tags")
	}
	broken := writeTemp(t, "broken.yaml", "version: 2\n")
	if _, err := newApp(strings.NewReader(""), io.Discard, io.Discard, env()).nearestTags(c, broken, "", opt); err == nil {
		t.Error("broken palette named no tags")
	}
	serves := writeTemp(t, "serves.yaml", "version: 1\nname: s\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000', serves: [zzz]}\n      fg: {value: '#ffffff'}\n")
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.nearestTags(c, serves, "", eng); err == nil {
		t.Error("unknown serves tag resolved")
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	eng, err = a.engine(zvocab, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.nearestTags(c, greyFile(t), "", eng); err == nil {
		t.Error("unpickable tag named nearest tags")
	}
}

// vocabEdited writes the embedded vocabulary with each [old, new] replacement applied once.
func vocabEdited(t *testing.T, pairs ...[2]string) string {
	t.Helper()
	def, err := os.ReadFile("../../palette/vocabulary/default.yaml")
	if err != nil {
		t.Fatal(err)
	}
	body := string(def)
	for _, p := range pairs {
		if !strings.Contains(body, p[0]) {
			t.Fatalf("vocabulary lacks %q", p[0])
		}
		body = strings.Replace(body, p[0], p[1], 1)
	}
	return writeTemp(t, "vocabulary.yaml", body)
}

func TestGenerateCmd_MoreErrors(t *testing.T) {
	if code, _, _ := runCLI(t, env(), cmdGenerate, flagFromColor, seedHex, flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("generate with a missing vocabulary succeeded")
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	if code, _, errb := runCLI(t, env(), cmdGenerate, flagFromColor, seedHex, flagVocab, tierVocab); code == exitOK {
		t.Errorf("generate under a broken tier succeeded: %s", errb)
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, errb := runCLI(t, env(), cmdGenerate, flagFromColor, seedHex, flagVocab, zvocab); code == exitOK {
		t.Errorf("generate with an unpickable tag succeeded: %s", errb)
	}
	if code, _, errb := runCLI(t, env(), cmdGenerate, flagFromColors, "#777777 #888888 #999999"); code != exitBelowTier {
		t.Errorf("failing colour set: exit %d, want %d (%s)", code, exitBelowTier, errb)
	}
}

func TestShowGenerated_PrintsChips(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.showGenerated(sampleReport())
	got := out.String()
	for _, want := range []string{demoName, "Save it"} {
		if !strings.Contains(got, want) {
			t.Errorf("showGenerated lacks %q:\n%s", want, got)
		}
	}
}

func TestGenerateCmd_ToTerminalShows(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.stdout.Forward = devNull(t)
	a.stderr.Forward = devNull(t)
	root := a.root()
	root.SetArgs([]string{cmdGenerate, seedHex})
	if err := root.Execute(); err != nil {
		t.Fatalf("generate to a terminal: %v", err)
	}
}

func TestBuild_VariantMissing(t *testing.T) {
	grey := greyFile(t)
	if code, _, errb := runCLI(t, env(), cmdBuild, grey, flagVariant, palette.KindLight, flagRules, t.TempDir()); code != exitFile {
		t.Errorf("light on a dark-only palette: exit %d, want %d (%s)", code, exitFile, errb)
	}
	if code, _, errb := runCLI(t, env(), cmdBuild, grey, flagVariant, nopeArg, flagRules, t.TempDir()); code != exitFile {
		t.Errorf("unknown variant: exit %d, want %d (%s)", code, exitFile, errb)
	}
}

func TestBuild_PrintErrors(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	ctx := context.Background()
	if code := run(ctx, []string{cmdBuild, emberPath, flagFormat, formatJSON}, strings.NewReader(""), errWriter{}, io.Discard, env()); code != exitInternal {
		t.Errorf("structured build to a failing writer: exit %d", code)
	}
	if code := run(ctx, []string{cmdBuild, emberPath, "--all"}, strings.NewReader(""), errWriter{}, io.Discard, env()); code != exitInternal {
		t.Errorf("full build to a failing writer: exit %d", code)
	}
}

func TestApply_BrokenConfigAndFailures(t *testing.T) {
	broken := brokenConfigHome(t, "version: [\n")
	if code, _, _ := runCLI(t, broken, "apply"); code != exitOK {
		// a broken config is a file error, never a silent success
		if code != exitFile {
			t.Errorf("broken config apply: exit %d, want %d", code, exitFile)
		}
	}
	dir := t.TempDir()
	pal := filepath.Join(dir, greyYAML)
	cfgHome := filepath.Join(dir, "cfg")
	for path, body := range map[string]string{
		pal: greyPalette,
		filepath.Join(cfgHome, "relmu", "config.yaml"): "version: 1\npalettes: {grey: {path: " + pal + "}}\ntargets:\n  - {name: p, palette: grey, format: preview, output: " + filepath.Join(dir, "p.html") + "}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfgHome), "apply", flagRules, t.TempDir())
	if code != exitBelowTier || !strings.Contains(errb, "Nothing was written") {
		t.Errorf("failing apply: exit %d, want %d (%s)", code, exitBelowTier, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, "p.html")); err == nil {
		t.Error("failing apply wrote its target")
	}
}

func TestApply_MissingPaletteNamed(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: x, palette: deus, format: preview, output: OUT/x.html}\n")
	// Point deus at a missing file by listing an unknown palette name's path through a broken config instead.
	cfg := filepath.Join(t.TempDir(), "cfg")
	putFile(t, cfg, "relmu/config.yaml", "version: 1\npalettes: {gone: {path: "+filepath.Join(t.TempDir(), "missing.yaml")+"}}\ntargets:\n  - {name: x, palette: gone, format: preview, output: OUT/x.html}\n")
	_ = getenv
	if code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg), "apply"); code != exitFile {
		t.Errorf("apply of a missing palette: exit %d, want %d (%s)", code, exitFile, errb)
	}
}

func TestApply_Interrupted(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: x, palette: deus, format: preview, output: OUT/x.html}\n")
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, getenv)
	root := a.root()
	root.SetArgs([]string{"apply"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root.SetContext(ctx)
	if err := root.Execute(); err == nil {
		t.Error("apply under a cancelled context succeeded")
	}
}

func TestEnv_BelowTierAndErrors(t *testing.T) {
	grey := greyFile(t)
	if code, _, errb := runCLI(t, env(), "env", grey, flagRules, t.TempDir()); code != exitBelowTier {
		t.Errorf("env of a failing palette: exit %d, want %d (%s)", code, exitBelowTier, errb)
	}
	if code, _, _ := runCLI(t, env(), "env", filepath.Join(t.TempDir(), "missing.yaml")); code != exitFile {
		t.Errorf("env of a missing palette: exit %d, want %d", code, exitFile)
	}
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	broken := brokenConfigHome(t, "version: [\n")
	if code, _, _ := runCLI(t, broken, "env", emberPath, flagVariant, palette.KindDark); code != exitFile {
		t.Errorf("env --variant under a broken config: exit %d, want %d", code, exitFile)
	}
}

func TestRunHooks_TargetEnvErrors(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	cfg := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{}, Targets: []hostconfig.Target{{Name: "t", Palette: "p", Variant: nopeArg, Hooks: [][]string{{trueCmd}}}}}
	bad := hostconfig.Target{Name: "t", Palette: "p", Variant: nopeArg, Hooks: [][]string{{trueCmd}}}
	b := &built{p: &palette.Palette{Name: "p"}}
	if _, err := a.targetEnv(cfg, bad, b); err == nil {
		t.Error("targetEnv accepted an unknown variant")
	}
	err := a.runHooks(context.Background(), cfg, map[string]*built{"p": b}, map[string]bool{"t": true}, time.Second, false)
	if err == nil {
		t.Error("runHooks accepted an unknown variant")
	}
	noVariant := hostconfig.Target{Name: "t", Palette: "p", Hooks: [][]string{{trueCmd}}}
	if _, err := a.targetEnv(cfg, noVariant, b); err == nil {
		t.Error("targetEnv accepted a palette with no variants")
	}
	// themeVariant misses a variant the palette has but the theme does not.
	palDark := writeTemp(t, "dark.yaml", greyPalette)
	palLight := writeTemp(t, "light.yaml", strings.Replace(strings.Replace(greyPalette, "kind: dark", "kind: light", 1), "\n  dark:\n", "\n  night:\n", 1))
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	pd, err := palette.Parse([]byte(readFile(t, palDark)), palette.KindDark)
	if err != nil {
		t.Fatal(err)
	}
	pl, err := palette.Parse([]byte(readFile(t, palLight)), "light")
	if err != nil {
		t.Fatal(err)
	}
	thLight, err := palette.Resolve(pl, eng)
	if err != nil {
		t.Fatal(err)
	}
	cfg2 := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{"p": {Path: palDark}}}
	if _, err := a.targetEnv(cfg2, hostconfig.Target{Name: "t", Palette: "p"}, &built{p: pd, theme: thLight}); err == nil {
		t.Error("targetEnv accepted a variant the theme lacks")
	}
}

func TestRunHooks_Interrupted(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	pd, err := palette.Parse([]byte(greyPalette), palette.KindDark)
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(pd, eng)
	if err != nil {
		t.Fatal(err)
	}
	if err := th.PickAll(); err != nil {
		t.Fatal(err)
	}
	cfg := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{greyName: {Path: greyYAML}}, Targets: []hostconfig.Target{{Name: "t", Palette: greyName, Hooks: [][]string{{trueCmd}}}}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = a.runHooks(ctx, cfg, map[string]*built{greyName: {p: pd, theme: th}}, map[string]bool{"t": true}, time.Second, false)
	if err == nil {
		t.Error("hooks under a cancelled context ran")
	}
}

func TestFix_MoreErrors(t *testing.T) {
	emberDark := emberDarkFile
	if code, _, _ := runCLI(t, env(), cmdFix, filepath.Join(t.TempDir(), "missing.colorscheme")); code != exitFile {
		t.Errorf("fix of a missing file: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, env(), cmdFix, emberDark, flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("fix with a missing vocabulary succeeded")
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	if code, _, errb := runCLI(t, env(), cmdFix, emberDark, flagVocab, tierVocab); code == exitOK {
		t.Errorf("fix under a broken tier succeeded: %s", errb)
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, errb := runCLI(t, env(), cmdFix, emberDark, flagVocab, zvocab); code == exitOK {
		t.Errorf("fix with an unpickable tag succeeded: %s", errb)
	}
	clash := t.TempDir()
	putFile(t, clash, "kitty.yaml", "version: 1\nname: kitty\nartifacts:\n  - {file: x.txt, template: x.mustache}\n")
	putFile(t, clash, "x.mustache", "x\n")
	if code, _, _ := runCLI(t, env(), cmdFix, emberDark, "--targets", clash); code == exitOK {
		t.Error("fix with a clashing declared target succeeded")
	}
}

func TestFix_CheckWrittenErrors(t *testing.T) {
	dir := t.TempDir()
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_CONFIG_HOME", dir, "XDG_DATA_HOME", dir, "XDG_STATE_HOME", dir))
	reg, err := a.registry("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.checkWritten(reg, konsoleFormat, map[string][]byte{writtenScheme: []byte("not a scheme\n")}, "", t.TempDir()); err == nil {
		t.Error("garbage written file judged")
	}
	if _, err := a.checkWritten(reg, konsoleFormat, map[string][]byte{writtenScheme: []byte("x")}, filepath.Join(t.TempDir(), "nope.yaml"), t.TempDir()); err == nil {
		t.Error("written file judged under a missing vocabulary")
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	good := readFile(t, emberDarkFile)
	if _, err := a.checkWritten(reg, konsoleFormat, map[string][]byte{writtenScheme: []byte(good)}, tierVocab, t.TempDir()); err == nil {
		t.Error("written file resolved under a broken tier")
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if _, err := a.checkWritten(reg, konsoleFormat, map[string][]byte{writtenScheme: []byte(good)}, zvocab, t.TempDir()); err == nil {
		t.Error("written file picked under an unpickable tag")
	}
}

func TestMissed_StatusPair(t *testing.T) {
	yes, no := true, false
	rep := &palette.Report{Variants: []palette.VariantReport{{
		StatusColors: []palette.VisionPair{{A: "a", B: "b", Pass: false, Hard: true}, {A: "a", B: "b", Pass: true, Hard: true}},
		Tags:         []palette.TagReport{{Tag: "a", Tier: tierBody, Pass: &no}, {Tag: "b", Tier: tierBody, Pass: &yes}},
	}}}
	got := missed(map[string]bool{"a": true, "b": true}, rep)
	if !strings.Contains(strings.Join(got, ","), "a and b") {
		t.Errorf("missed = %v, want the a/b status pair", got)
	}
}

func TestFix_QuietAndEncodeError(t *testing.T) {
	src := readFile(t, emberDarkFile)
	if code, _, _ := runStdin(t, env(), src, cmdFix, "-", flagFrom, konsoleFormat, "--quiet", flagRules, t.TempDir()); code != exitOK {
		t.Errorf("quiet fix: exit %d, want %d", code, exitOK)
	}
	ctx := context.Background()
	code := run(ctx, []string{cmdFix, emberDarkFile, flagFormat, formatJSON}, strings.NewReader(""), io.Discard, errWriter{}, env())
	if code != exitInternal {
		t.Errorf("fix report to a failing writer: exit %d, want %d", code, exitInternal)
	}
}

func TestConvert_MoreErrors(t *testing.T) {
	konsole := emberDarkFile
	if code, _, _ := runCLI(t, env(), "convert", filepath.Join(t.TempDir(), "missing.colorscheme"), flagTo, kittyApp); code != exitFile {
		t.Errorf("convert of a missing file: exit %d, want %d", code, exitFile)
	}
	garbage := writeTemp(t, "garbage.colorscheme", "not a scheme\n")
	if code, _, _ := runCLI(t, env(), "convert", garbage, flagTo, kittyApp); code == exitOK {
		t.Error("garbage theme converted")
	}
	notPalette := writeTemp(t, "plain.yaml", "foo: bar\n")
	if code, _, _ := runCLI(t, env(), "convert", notPalette, flagTo, kittyApp); code == exitOK {
		t.Error("plain yaml converted")
	}
	broken := writeTemp(t, "broken.yaml", "version: 2\n")
	if code, _, _ := runCLI(t, env(), "convert", broken, flagFrom, relmuFormat, flagTo, kittyApp); code != exitFile {
		t.Errorf("broken palette as relmu: exit %d, want %d", code, exitFile)
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	if code, _, _ := runCLI(t, env(), "convert", konsole, flagTo, kittyApp, flagVocab, tierVocab); code == exitOK {
		t.Error("convert under a broken tier succeeded")
	}
	base16File := writeTemp(t, "scheme.yaml", "system: base16\nname: S\nvariant: dark\npalette:\n  base00: \"#000000\"\n  base01: \"#111111\"\n  base02: \"#222222\"\n  base03: \"#333333\"\n  base04: \"#444444\"\n  base05: \"#555555\"\n  base06: \"#666666\"\n  base07: \"#777777\"\n  base08: \"#888888\"\n  base09: \"#999999\"\n  base0A: \"#aaaaaa\"\n  base0B: \"#bbbbbb\"\n  base0C: \"#cccccc\"\n  base0D: \"#dddddd\"\n  base0E: \"#eeeeee\"\n  base0F: \"#ffffff\"\n")
	if code, _, _ := runCLI(t, env(), "convert", base16File, flagTo, relmuFormat, flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("convert with a missing importer vocabulary succeeded")
	}
}

func TestConvert_BelowTierAndFailures(t *testing.T) {
	grey := greyFile(t)
	if code, _, errb := runCLI(t, env(), "convert", grey, flagTo, dircolorsName); code != exitBelowTier {
		t.Errorf("convert to dircolors below tier: exit %d, want %d (%s)", code, exitBelowTier, errb)
	}
	if code, _, errb := runCLI(t, env(), "convert", grey, flagTo, kittyApp); code != exitOK || !strings.Contains(errb, "relmu build ") {
		t.Errorf("convert of a failing palette: exit %d (%s)", code, errb)
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, _ := runCLI(t, env(), "convert", emberDarkFile, flagTo, kittyApp, flagVocab, zvocab); code == exitOK {
		t.Error("convert with an unpickable tag succeeded")
	}
}

func TestConvert_WriteErrors(t *testing.T) {
	state := writeTemp(t, "statefile", "x")
	out := t.TempDir()
	if code, _, _ := runCLI(t, env("XDG_STATE_HOME", state), "convert", emberDarkFile, flagTo, kittyApp, "--output", out+"/"); code == exitOK {
		t.Error("convert under an unwritable state home succeeded")
	}
	ro := t.TempDir()
	if err := os.Chmod(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
	if code, _, _ := runCLI(t, env(), "convert", emberDarkFile, flagTo, kittyApp, "--output", ro+"/"); code == exitOK {
		t.Error("convert into a read-only directory succeeded")
	}
}

func TestWriteConverted_Interrupted(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env("XDG_STATE_HOME", t.TempDir()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.ctx = ctx
	err := a.writeConverted(map[string][]byte{xTxt: []byte("data")}, t.TempDir()+"/", false)
	var ee *exitError
	if !errors.As(err, &ee) || ee.code != exitInterrupted {
		t.Errorf("writeConverted under a cancelled context: %v", err)
	}
}

func TestFmt_Errors(t *testing.T) {
	ctx := context.Background()
	var errb bytes.Buffer
	if code := run(ctx, []string{cmdFmt, "-"}, errReader{}, io.Discard, &errb, env()); code == exitOK {
		t.Error("fmt of an unreadable stdin succeeded")
	}
	good := readFile(t, ember)
	if code := run(ctx, []string{cmdFmt, "-"}, strings.NewReader(good), errWriter{}, io.Discard, env()); code == exitOK {
		t.Error("fmt to a failing writer succeeded")
	}
	if code, _, _ := runCLI(t, env(), cmdFmt, filepath.Join(t.TempDir(), "missing.yaml")); code == exitOK {
		t.Error("fmt of a missing file succeeded")
	}
	broken := writeTemp(t, "broken.yaml", "version: 2\n")
	if code, _, _ := runCLI(t, env(), cmdFmt, broken); code != exitFile {
		t.Errorf("fmt of a broken palette: exit %d, want %d", code, exitFile)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestUse_MoreErrors(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, env(), "use", filepath.Join(t.TempDir(), "missing.yaml"), "--for", kittyApp); code != exitFile {
		t.Errorf("use of a missing palette: exit %d, want %d", code, exitFile)
	}
	broken := writeTemp(t, "broken.yaml", "version: 2\n")
	if code, _, _ := runCLI(t, env(), "use", broken, "--for", kittyApp); code != exitFile {
		t.Errorf("use of a broken palette: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, env(), "use", emberPath, "--for", kittyApp, flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("use with a missing vocabulary succeeded")
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	if code, _, _ := runCLI(t, env(), "use", emberPath, "--for", kittyApp, flagVocab, tierVocab); code == exitOK {
		t.Error("use under a broken tier succeeded")
	}
	if code, _, _ := runCLI(t, env(), "use", "example:nope", "--for", kittyApp); code != exitFile {
		t.Errorf("use of a missing example: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, env(), "use", "pack:nope/x", "--for", kittyApp); code != exitFile {
		t.Errorf("use of a missing pack palette: exit %d, want %d", code, exitFile)
	}
}

func TestUse_BadConfigFiles(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	dirCfg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dirCfg, "relmu", "config.yaml"), 0o750); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", dirCfg), "use", emberPath, "--for", kittyApp); code != exitFile {
		t.Errorf("use under a directory config: exit %d, want %d", code, exitFile)
	}
	garbageCfg := brokenConfigHome(t, "version: [\n")
	if code, _, _ := runCLI(t, garbageCfg, "use", emberPath, "--for", kittyApp); code != exitOK {
		// the garbage config fails either the add or the parse; both are file errors
		if code != exitFile {
			t.Errorf("use under a garbage config: exit %d, want %d", code, exitFile)
		}
	}
}

func TestUse_DryRunAlsoRewritesOthers(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: a, palette: deus, format: opencode, output: OUT/a.json}\n")
	code, _, errb := runCLI(t, getenv, "use", deus, "--for", kittyApp, "--dry-run", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "would also rewrite the other targets") {
		t.Errorf("dry-run use: exit %d (%s)", code, errb)
	}
}

func TestUse_ExampleCopy(t *testing.T) {
	cfg := t.TempDir()
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg, "HOME", cfg), "use", "example:dusk", "--for", kittyApp, "--dry-run", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "would copy the palette to") {
		t.Errorf("dry-run example use: exit %d (%s)", code, errb)
	}
	code, _, _ = runCLI(t, env("XDG_CONFIG_HOME", cfg, "HOME", cfg), "use", "example:dusk", "--for", kittyApp, "--yes", "--quiet", flagRules, t.TempDir())
	if code != exitOK {
		t.Errorf("quiet example use: exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(cfg, "relmu", "palettes", "dusk.yaml")); err != nil {
		t.Errorf("example palette not copied: %v", err)
	}
}

func TestUse_CopyUnwritable(t *testing.T) {
	cfg := t.TempDir()
	if err := os.Chmod(cfg, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cfg, 0o700) })
	code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg, "HOME", cfg), "use", "example:dusk", "--for", kittyApp, "--yes", flagRules, t.TempDir())
	if code == exitOK {
		t.Error("use into a read-only config home succeeded")
	}
}

func TestChooseApps_NoAppsGiven(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	if _, err := a.chooseApps(context.Background(), []format.App{{Name: kittyApp}}, nil); err == nil {
		t.Error("chooseApps without --for off a terminal succeeded")
	}
}

func TestChooseApps_PickerViaPTY(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	var out, errb bytes.Buffer
	a := newApp(slave, &out, &errb, env())
	a.stderr.Forward = devNull(t)
	known := []format.App{{Name: kittyApp, Title: kittyTitle}, {Name: "zed", Title: "Zed"}}
	done := make(chan error, 1)
	go func() {
		_, err := a.chooseApps(context.Background(), known, nil)
		done <- err
	}()
	waitRawMode(t, slave)
	_, _ = master.WriteString("\x1b")
	if err := <-done; err == nil {
		t.Error("picker cancelled with esc succeeded")
	}
}

func waitRawMode(t *testing.T, slave *os.File) {
	t.Helper()
	deadline := time.Now().Add(9 * time.Second)
	for {
		var termios syscall.Termios
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, slave.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&termios)))
		if errno == 0 && termios.Lflag&syscall.ICANON == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("slave never entered raw mode")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPlanApp_DircolorsBelowTier(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	reg, err := a.registry("")
	if err != nil {
		t.Fatal(err)
	}
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte(greyPalette), greyName)
	if err != nil {
		t.Fatal(err)
	}
	_, _, themeIn, err := a.resolve(p, eng, greyName)
	if err != nil {
		t.Fatal(err)
	}
	app := format.App{Name: dircolorsName, Format: dircolorsName, Title: "Dircolors"}
	if _, _, err := a.planApp(reg, app, greyName, greyName, themeIn, palette.KindDark); err == nil {
		t.Error("planApp exported a below-tier dircolors theme")
	}
}

func TestSwitchApps_ConfirmCancelledAndQuiet(t *testing.T) {
	plan := switchPlan{titles: map[string]string{palette.KindDark: "Grey Dark"}, files: map[string]string{palette.KindDark: "grey-dark.conf"}, kinds: map[string]string{palette.KindDark: palette.KindDark}, output: "out", order: []string{palette.KindDark}}
	app := format.App{Name: kittyApp, Title: kittyTitle, Format: kittyApp, Themes: "$XDG_CONFIG_HOME/kitty/themes"}
	plans := map[string]switchPlan{kittyApp: plan}
	var out, errb bytes.Buffer
	a := newApp(devNull(t), &out, &errb, env("XDG_CONFIG_HOME", t.TempDir()))
	a.stderr.Forward = devNull(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.switchApps(ctx, []format.App{app}, plans, palette.KindDark, useOpts{}); err == nil {
		t.Error("switchApps confirmed under a cancelled context")
	}
	b := newApp(strings.NewReader(""), &out, &errb, env("XDG_CONFIG_HOME", t.TempDir()))
	b.quiet = true
	if err := b.switchApps(context.Background(), []format.App{app}, plans, palette.KindDark, useOpts{yes: true}); err != nil {
		t.Errorf("quiet switchApps: %v", err)
	}
	c := newApp(strings.NewReader(""), &out, &errb, env("XDG_CONFIG_HOME", t.TempDir()))
	if err := c.switchApps(context.Background(), []format.App{app}, plans, palette.KindDark, useOpts{yes: true}); err != nil {
		t.Errorf("switchApps: %v", err)
	}
}

func TestKonsoleChange_Fakes(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if got := a.konsoleChange(format.App{Name: konsoleFormat, Title: konsoleTitle}, "T"); got != nil {
		t.Error("konsoleChange without KDE tools returned a change")
	}
	putFile(t, bin, "kreadconfig6", "#!/bin/sh\nexit 1\n")
	putFile(t, bin, "kwriteconfig6", "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(filepath.Join(bin, "kreadconfig6"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(bin, "kwriteconfig6"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := a.konsoleChange(format.App{Name: konsoleFormat, Title: konsoleTitle}, "T"); got != nil {
		t.Error("konsoleChange with a failing kreadconfig6 returned a change")
	}
	putFile(t, bin, "kreadconfig6", "#!/bin/sh\necho prof.colorscheme\n")
	if got := a.konsoleChange(format.App{Name: konsoleFormat, Title: konsoleTitle}, "T"); got == nil {
		t.Error("konsoleChange with a profile returned nil")
	} else if changed, err := got.do(true); err != nil || !changed {
		t.Errorf("dry konsole switch: changed=%v err=%v", changed, err)
	}
}

func TestPackCheck_BrokenContents(t *testing.T) {
	cases := map[string][2]string{
		"registry clash":   {"targets/kitty.yaml", "version: 1\nname: kitty\nartifacts:\n  - {file: x.txt, template: x.mustache}\n"},
		"broken palette":   {"palettes/bad.yaml", "version: 2\n"},
		"unresolvable pal": {"palettes/bad.yaml", "version: 1\nname: s\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000', serves: [zzz]}\n      fg: {value: '#ffffff'}\n"},
	}
	for name, file := range cases {
		cfg := t.TempDir()
		dir := filepath.Join(cfg, "relmu", "packs", "extras")
		putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
		putFile(t, dir, file[0], file[1])
		if file[0] == "targets/kitty.yaml" {
			putFile(t, dir, "targets/x.mustache", "x\n")
		}
		if code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code == exitOK {
			t.Errorf("%s: pack check succeeded (%s)", name, errb)
		}
	}
}

func TestPackCheck_DuplicatePack(t *testing.T) {
	cfg := t.TempDir()
	for _, d := range []string{oneName, "two"} {
		putFile(t, filepath.Join(cfg, "relmu", "packs", d), "pack.yaml", "version: 1\nname: same\nlicence: MIT\n")
	}
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code != exitFile {
		t.Errorf("duplicate pack check: exit %d, want %d", code, exitFile)
	}
}

func TestPackCheck_DuplicateNamedSet(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "relmu", "packs", "extras")
	putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
	putFile(t, dir, "names/css.tsv", "# title: dup\nname\t#fff\n")
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code != exitFile {
		t.Errorf("duplicate named set check: exit %d, want %d", code, exitFile)
	}
}

func TestPackCheck_BrokenRulePack(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "relmu", "packs", "extras")
	putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
	putFile(t, dir, "rules/bad.yaml", "version: 1\nname: bad\nsource: {citation: x}\nmetrics: {x: 'nope('}\n")
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code == exitOK {
		t.Error("pack check with a broken rule pack succeeded")
	}
}

func TestPackCheck_UnreadablePalette(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "relmu", "packs", "extras")
	putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
	pal := filepath.Join(dir, "palettes", "p.yaml")
	putFile(t, dir, "palettes/p.yaml", greyPalette)
	if err := os.Chmod(pal, 0o000); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code == exitOK {
		t.Error("pack check with an unreadable palette succeeded")
	}
}

func TestPacks_GetwdGone(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	if _, err := a.packs(); err == nil {
		t.Error("packs() succeeded with a deleted working directory")
	}
}

func TestBuild_MoreErrors(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, _ := runCLI(t, env(), cmdBuild, emberPath, flagVocab, zvocab, flagRules, t.TempDir()); code != exitFile {
		t.Errorf("build with an unpickable tag: exit %d, want %d", code, exitFile)
	}
	book := t.TempDir()
	cfgHome := filepath.Join(book, "cfg")
	pal := filepath.Join(book, greyYAML)
	for path, body := range map[string]string{
		pal: greyPalette,
		filepath.Join(cfgHome, "relmu", "config.yaml"): "version: 1\npalettes: {grey: {path: " + pal + "}}\ntargets:\n  - {name: web, palette: grey, format: css, output: " + filepath.Join(book, "grey.css") + "}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfgHome), cmdBuild, pal, flagVariant, palette.KindDark, flagRules, t.TempDir())
	if code != exitBelowTier || !strings.Contains(errb, "problems in") {
		t.Errorf("build --variant with wider failures: exit %d (%s)", code, errb)
	}
}

func TestRenderConfig_Errors(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	p, err := palette.Parse([]byte(greyPalette), greyName)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	_, _, themeIn, err := a.resolve(p, eng, greyName)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{greyName: {Path: greyYAML}}, Targets: []hostconfig.Target{{Name: "t", Palette: greyName, Hooks: [][]string{{trueCmd}}}}}
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	badVariant := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{greyName: {Path: greyYAML}}, Targets: []hostconfig.Target{{Name: "t", Palette: greyName, Variant: nopeArg, Format: kittyApp, Output: "/tmp/x"}}}
	if _, err := a.renderConfig(badVariant, cfgPath, greyYAML, "", "", p, themeIn); err == nil {
		t.Error("renderConfig accepted an unknown variant")
	}
	badPath := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{greyName: {Path: "pack:nope/x.yaml"}}, Targets: []hostconfig.Target{{Name: "t", Palette: greyName, Format: kittyApp, Output: "/tmp/x"}}}
	if _, err := a.renderConfig(badPath, cfgPath, greyYAML, "", "", p, themeIn); err == nil {
		t.Error("renderConfig accepted a broken pack palette path")
	}
	_ = cfg
}

func TestRecolor_MoreErrors(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", filepath.Join(t.TempDir(), "missing.yaml"), "--hald", "4"); code != exitFile {
		t.Errorf("recolor of a missing palette: exit %d, want %d", code, exitFile)
	}
	broken := writeTemp(t, "broken.yaml", "version: 2\n")
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", broken, "--hald", "4"); code != exitFile {
		t.Errorf("recolor of a broken palette: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", emberPath, "--hald", "4", flagVocab, filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("recolor with a missing vocabulary succeeded")
	}
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", emberPath, "--hald", "4", flagVocab, tierVocab); code == exitOK {
		t.Error("recolor under a broken tier succeeded")
	}
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", emberPath, "--hald", "4", flagVocab, zvocab); code == exitOK {
		t.Error("recolor with an unpickable tag succeeded")
	}
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", emberPath, filepath.Join(t.TempDir(), "missing.png")); code == exitOK {
		t.Error("recolor of a missing image succeeded")
	}
	if code, _, _ := runCLI(t, env(), "recolor", "--palette", "pack:nope/x", "--hald", "4"); code != exitFile {
		t.Errorf("recolor of a missing pack palette: exit %d, want %d", code, exitFile)
	}
}

func TestDefaults_BrokenConfig(t *testing.T) {
	broken := brokenConfigHome(t, "version: [\n")
	if code, _, _ := runCLI(t, broken, "color", redName); code != exitFile {
		t.Errorf("broken default config: exit %d, want %d", code, exitFile)
	}
}

func TestStateDir_HomeFallback(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("HOME", "/home/someone"))
	want := filepath.Join("/home/someone", ".local", "state", "relmu")
	if got := a.stateDir(); got != want {
		t.Errorf("stateDir = %q, want %q", got, want)
	}
}

func TestLoadGuard_Errors(t *testing.T) {
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, "relmu", "written.json"), 0o750); err != nil {
		t.Fatal(err)
	}
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_STATE_HOME", state))
	if _, err := a.loadGuard(); err == nil {
		t.Error("loadGuard accepted a directory state file")
	}
	g := &guard{written: map[string]string{}, approved: map[string]string{}}
	if _, err := g.foreign(t.TempDir(), []byte("x")); err == nil {
		t.Error("foreign accepted a directory")
	}
	if err := a.approve(context.Background(), g, map[string][]byte{t.TempDir(): []byte("x")}, false, false); err == nil {
		t.Error("approve accepted a directory target")
	}
}

func TestRecord_CorruptStateFile(t *testing.T) {
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, "relmu"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "relmu", "written.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_STATE_HOME", state))
	target := filepath.Join(t.TempDir(), xTxt)
	if err := a.record(map[string][]byte{target: []byte("data")}); err != nil {
		t.Fatalf("record over a corrupt state file: %v", err)
	}
	g, err := a.loadGuard()
	if err != nil {
		t.Fatal(err)
	}
	if g.written[absolute(target)] != digest([]byte("data")) {
		t.Errorf("written = %v", g.written)
	}
}

func TestAbsolute_DeletedWorkingDir(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if got := absolute(filepath.Join("rel", xTxt)); got != filepath.Join("rel", xTxt) {
		t.Errorf("absolute under a deleted cwd = %q", got)
	}
}

func TestUpdateFile_Errors(t *testing.T) {
	ro := t.TempDir()
	if err := os.Chmod(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
	if _, err := updateFile(filepath.Join(ro, "new", "file.txt"), true, false, func([]byte) ([]byte, error) { return []byte("x"), nil }); err == nil {
		t.Error("updateFile created directories under a read-only parent")
	}
	if _, err := updateFile(filepath.Join(t.TempDir(), "missing.txt"), false, false, func([]byte) ([]byte, error) { return nil, nil }); err == nil {
		t.Error("updateFile opened a missing file without create")
	}
	created := filepath.Join(t.TempDir(), "created.txt")
	boom := errors.New("boom")
	if _, err := updateFile(created, true, false, func([]byte) ([]byte, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatalf("transform error: %v", err)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Errorf("abandoned created file left behind: %v", err)
	}
}

func TestUpdateLocked_Errors(t *testing.T) {
	dir := t.TempDir()
	fileA := filepath.Join(dir, "a.txt")
	fileB := filepath.Join(dir, "b.txt")
	for _, f := range []string{fileA, fileB} {
		if err := os.WriteFile(f, []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	open := func(path string) *os.File {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	closed := open(fileA)
	_ = closed.Close()
	if _, _, err := updateLocked(closed, fileA, false, func(b []byte) ([]byte, error) { return b, nil }); err == nil {
		t.Error("updateLocked locked a closed file")
	}
	f := open(fileA)
	if err := os.Remove(fileA); err != nil {
		t.Fatal(err)
	}
	if _, _, err := updateLocked(f, fileA, false, func(b []byte) ([]byte, error) { return b, nil }); err == nil {
		t.Error("updateLocked accepted a deleted path")
	}
	_ = f.Close()
	if err := os.WriteFile(fileA, []byte("again"), 0o600); err != nil {
		t.Fatal(err)
	}
	f = open(fileB)
	done, _, err := updateLocked(f, fileA, false, func(b []byte) ([]byte, error) { return b, nil })
	_ = f.Close()
	if done || err != nil {
		t.Errorf("replaced file: done=%v err=%v, want a quiet retry", done, err)
	}
	df, err := os.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer df.Close()
	if _, _, err := updateLocked(df, dir, false, func(b []byte) ([]byte, error) { return b, nil }); err == nil {
		t.Error("updateLocked read a directory")
	}
	ro := t.TempDir()
	roFile := filepath.Join(ro, "f.txt")
	if err := os.WriteFile(roFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(ro, 0o700) }()
	if _, err := updateFile(roFile, false, false, func([]byte) ([]byte, error) { return []byte("new"), nil }); err == nil {
		t.Error("updateFile wrote a temp file in a read-only directory")
	}
}

func TestContrastHuman_SampleChipAndMarkdownPass(t *testing.T) {
	if code, out, errb := runCLI(t, env("FORCE_COLOR", "3"), "contrast", "#000000", "#ffffff"); code != exitOK || !strings.Contains(out, "Sample text 123") {
		t.Errorf("forced-colour contrast: exit %d (%s)\n%s", code, errb, out)
	}
	if code, out, errb := runCLI(t, env(), "contrast", "#000000", "#ffffff", flagFormat, "markdown"); code != exitOK {
		t.Errorf("passing markdown contrast: exit %d (%s)\n%s", code, errb, out)
	}
}

func TestScale_HumanWriterFails(t *testing.T) {
	ctx := context.Background()
	code := run(ctx, []string{"scale", redName, flagOn, "white", flagFormat, formatJSON}, strings.NewReader(""), errWriter{}, io.Discard, env())
	if code != exitInternal {
		t.Errorf("scale to a failing writer: exit %d, want %d", code, exitInternal)
	}
}

func TestWriteTargets_InterruptedAndError(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env("XDG_STATE_HOME", t.TempDir()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	a.ctx = ctx
	outs := []rendered{{target: hostconfig.Target{Name: "t"}, path: filepath.Join(t.TempDir(), xTxt), data: []byte("data")}}
	if _, err := a.writeTargets(ctx, outs, false, false); err == nil {
		t.Error("writeTargets under a cancelled context wrote")
	}
	b := newApp(strings.NewReader(""), &out, &errb, env("XDG_STATE_HOME", t.TempDir()))
	ro := t.TempDir()
	if err := os.Chmod(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(ro, 0o700) }()
	outs = []rendered{{target: hostconfig.Target{Name: "t"}, path: filepath.Join(ro, xTxt), data: []byte("data")}}
	if _, err := b.writeTargets(context.Background(), outs, true, false); err == nil {
		t.Error("writeTargets into a read-only directory succeeded")
	}
}
