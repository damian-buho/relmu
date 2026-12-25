// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// dupPacksHome writes two packs named alike under one config home.
func dupPacksHome(t *testing.T) func(string) string {
	t.Helper()
	cfg := t.TempDir()
	for _, d := range []string{oneName, "two"} {
		putFile(t, filepath.Join(cfg, "relmu", "packs", d), "pack.yaml", "version: 1\nname: same\nlicence: MIT\n")
	}
	return env("XDG_CONFIG_HOME", cfg, "XDG_DATA_HOME", t.TempDir())
}

func clashTargetsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	putFile(t, dir, "kitty.yaml", "version: 1\nname: kitty\nartifacts:\n  - {file: x.txt, template: x.mustache}\n")
	putFile(t, dir, "x.mustache", "x\n")
	return dir
}

func TestBuild_MarkdownWriterFails(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	code := run(context.Background(), []string{cmdBuild, emberPath, "--format", "markdown"}, strings.NewReader(""), errWriter{}, io.Discard, env())
	if code != exitInternal {
		t.Errorf("markdown build to a failing writer: exit %d, want %d", code, exitInternal)
	}
}

func TestDupPacks_Errors(t *testing.T) {
	getenv := dupPacksHome(t)
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, getenv, cmdBuild, emberPath); code != exitFile {
		t.Errorf("build under duplicate packs: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, getenv, "convert", "../../testdata/ember-dark.colorscheme", flagTo, "kitty"); code != exitFile {
		t.Errorf("convert under duplicate packs: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, getenv, "convert", "pack:same/ember", flagTo, "kitty"); code != exitFile {
		t.Errorf("convert of a pack palette under duplicate packs: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, getenv, "name", "red"); code != exitFile {
		t.Errorf("name under duplicate packs: exit %d, want %d", code, exitFile)
	}
	if code, _, _ := runCLI(t, getenv, "inspect", "pack:same/ember"); code != exitFile {
		t.Errorf("inspect of a pack palette under duplicate packs: exit %d, want %d", code, exitFile)
	}
}

func TestBuild_BrokenConfigTargets(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	broken := brokenConfigHome(t, "version: [\n")
	if code, _, _ := runCLI(t, broken, cmdBuild, emberPath); code == exitOK {
		t.Error("build under a broken config succeeded")
	}
	clash := clashTargetsDir(t)
	dir := t.TempDir()
	cfgHome := filepath.Join(dir, "cfg")
	pal := filepath.Join(dir, "grey.yaml")
	for path, body := range map[string]string{
		pal: greyPalette,
		filepath.Join(cfgHome, "relmu", "config.yaml"): "version: 1\npalettes: {grey: {path: " + pal + "}}\ntargets:\n  - {name: web, palette: grey, format: css, output: " + filepath.Join(dir, "grey.css") + "}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfgHome), cmdBuild, pal, "--targets", clash); code == exitOK {
		t.Error("build with clashing targets succeeded")
	}
	_ = emberPath
}

func TestBuild_DircolorsTargetErrors(t *testing.T) {
	dir := t.TempDir()
	cfgHome := filepath.Join(dir, "cfg")
	pal := filepath.Join(dir, "grey.yaml")
	for path, body := range map[string]string{
		pal: greyPalette,
		filepath.Join(cfgHome, "relmu", "config.yaml"): "version: 1\npalettes: {grey: {path: " + pal + "}}\ntargets:\n  - {name: d, palette: grey, format: dircolors, output: " + filepath.Join(dir, "d.txt") + "}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfgHome), cmdBuild, pal); code != exitBelowTier {
		t.Errorf("build with a below-tier dircolors target: exit %d, want %d (%s)", code, exitBelowTier, errb)
	}
	t.Setenv("PATH", t.TempDir())
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfgHome), cmdBuild, pal); code == exitOK {
		t.Error("build with dircolors missing succeeded")
	}
}

func TestUse_MoreErrors2(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	clash := clashTargetsDir(t)
	if code, _, _ := runCLI(t, env(), "use", emberPath, "--for", kittyApp, "--targets", clash); code == exitOK {
		t.Error("use with clashing targets succeeded")
	}
	if code, _, _ := runCLI(t, env(), "use", greyFile(t), "--for", "dircolors"); code == exitOK {
		t.Error("use --for dircolors on a failing palette succeeded")
	}
	if code, _, _ := runCLI(t, env(), "use", "pack:nope/x", "--for", kittyApp); code != exitFile {
		t.Errorf("use of an unknown pack palette: exit %d, want %d", code, exitFile)
	}
}

func TestUse_RenderConfigFails(t *testing.T) {
	getenv, _ := hostConfig(t, "  - {name: a, palette: deus, variant: nope, format: kitty, output: OUT/a.conf}\n")
	if code, _, _ := runCLI(t, getenv, "use", deus, "--for", kittyApp, "--yes", flagRules, t.TempDir()); code == exitOK {
		t.Error("use rendered a target with an unknown variant")
	}
}

func TestUse_ConfigDirReadonly(t *testing.T) {
	cfg := t.TempDir()
	putFile(t, cfg, "relmu/config.yaml", "version: 1\n")
	if err := os.Chmod(filepath.Join(cfg, "relmu"), 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(cfg, "relmu"), 0o700) })
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "use", emberPath, "--for", kittyApp, "--yes"); code == exitOK {
		t.Error("use wrote the host config into a read-only directory")
	}
}

func TestUse_WriteTargetsReadonly(t *testing.T) {
	cfg := t.TempDir()
	themes := filepath.Join(cfg, "kitty", "themes")
	if err := os.MkdirAll(themes, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(themes, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(themes, 0o700) })
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg, "HOME", cfg), "use", emberPath, "--for", kittyApp, "--yes"); code == exitOK {
		t.Error("use wrote a kitty theme into a read-only directory")
	}
}

func TestUse_EscapedPickerCancels(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	var out, errb bytes.Buffer
	a := newApp(slave, &out, &errb, env("XDG_CONFIG_HOME", t.TempDir()))
	a.stderr.Forward = devNull(t)
	done := make(chan error, 1)
	go func() { done <- a.use(context.Background(), "example:dusk", useOpts{}) }()
	waitRawMode(t, slave)
	_, _ = master.WriteString("\x1b")
	if err := <-done; err != nil {
		t.Errorf("cancelled use: %v, want a quiet stop", err)
	}
}

func TestChooseApps_FoundListed(t *testing.T) {
	bin := t.TempDir()
	stub := filepath.Join(bin, kittyApp)
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env("PATH", bin))
	known := []format.App{{Name: kittyApp, Title: kittyTitle, Binaries: []string{kittyApp}}}
	_, err := a.chooseApps(context.Background(), known, nil)
	if err == nil || !strings.Contains(err.Error(), "Found here") {
		t.Errorf("chooseApps off a terminal: %v", err)
	}
}

func TestUse_PackPalette(t *testing.T) {
	data := t.TempDir()
	dir := filepath.Join(data, "relmu", "packs", "extras")
	putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
	putFile(t, dir, "palettes/ember.yaml", readFile(t, ember))
	cfg := t.TempDir()
	code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg, "XDG_DATA_HOME", data, "HOME", cfg), "use", "pack:extras/ember", "--for", kittyApp, "--yes", "--dry-run", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("use of a pack palette: exit %d (%s)", code, errb)
	}
}

type failingSubExporter struct{}

func (failingSubExporter) Name() string { return "failing-sub" }
func (failingSubExporter) Export(t *palette.Theme) (map[string][]byte, error) {
	if len(t.Variants) == 1 {
		return nil, errors.New("single variant refused")
	}
	return map[string][]byte{xTxt: []byte("x")}, nil
}

func TestPlanApp_Errors(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	reg, err := a.registry("")
	if err != nil {
		t.Fatal(err)
	}
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte(readFile(t, ember)), "ember")
	if err != nil {
		t.Fatal(err)
	}
	_, _, themeIn, err := a.resolve(p, eng, "ember")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.planApp(reg, format.App{Name: "x", Format: "nope-format"}, "ember", "Ember", themeIn, darkName); err == nil {
		t.Error("planApp accepted an unknown format")
	}
	broken := func(*color.RGBSpace) (*palette.Theme, error) { return nil, errors.New("no theme") }
	if _, _, err := a.planApp(reg, format.App{Name: kittyApp, Format: "kitty"}, "ember", "Ember", broken, darkName); err == nil {
		t.Error("planApp accepted a broken theme lookup")
	}
	stubReg, err := format.NewRegistry([]format.Exporter{failingSubExporter{}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.planApp(stubReg, format.App{Name: "x", Format: "failing-sub"}, "ember", "Ember", themeIn, darkName); err == nil {
		t.Error("planApp accepted a failing per-variant export")
	}
}

func TestSwitchApps_DoFails(t *testing.T) {
	cfgHome := t.TempDir()
	confDir := filepath.Join(cfgHome, "kitty")
	if err := os.MkdirAll(confDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(confDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(confDir, 0o700) })
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env("XDG_CONFIG_HOME", cfgHome))
	plan := switchPlan{titles: map[string]string{darkName: "Ember Dark"}, files: map[string]string{darkName: "ember-dark.conf"}, kinds: map[string]string{darkName: palette.KindDark}, output: "out", order: []string{darkName}}
	app := format.App{Name: kittyApp, Title: kittyTitle, Format: "kitty"}
	if err := a.switchApps(context.Background(), []format.App{app}, map[string]switchPlan{kittyApp: plan}, darkName, useOpts{yes: true}); err == nil {
		t.Error("switchApps wrote into a read-only config directory")
	}
}

func TestSwitcher_DircolorsNoRC(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env("SHELL", "/bin/fish", "HOME", t.TempDir()))
	app := format.App{Name: "dircolors", Title: "Dircolors"}
	plan := switchPlan{titles: map[string]string{darkName: "T"}, files: map[string]string{darkName: "f"}, kinds: map[string]string{darkName: palette.KindDark}, order: []string{darkName}}
	if got := a.switcher(app, plan, darkName); got != nil {
		t.Errorf("dircolors switcher without an rc file: %+v", got)
	}
}

func TestUseHint_BrokenRegistry(t *testing.T) {
	clash := clashTargetsDir(t)
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_CONFIG_HOME", filepath.Dir(clash)))
	// Point the declared-targets dir at the clash by planting it under the config home.
	cfgHome := t.TempDir()
	putFile(t, filepath.Join(cfgHome, "relmu", "targets"), "kitty.yaml", "version: 1\nname: kitty\nartifacts:\n  - {file: x.txt, template: x.mustache}\n")
	putFile(t, filepath.Join(cfgHome, "relmu", "targets"), "x.mustache", "x\n")
	b := newApp(strings.NewReader(""), io.Discard, io.Discard, env("XDG_CONFIG_HOME", cfgHome))
	if got := b.useHint("example:dusk", "Put one to work in %s:"); got != nil {
		t.Errorf("useHint under a clashing target: %v", got)
	}
	_ = a
}

func TestGenerateCmd_TierVocabFromColors(t *testing.T) {
	tierVocab := vocabEdited(t, [2]string{tiersAnchor, tiersZzz})
	list := "#000000 #ffffff oklch(85% 0.15 86) oklch(65% 0.15 150)"
	if code, _, errb := runCLI(t, env(), cmdGenerate, flagFromColors, list, flagVocab, tierVocab); code == exitOK {
		t.Errorf("generate --from-colors under a broken tier succeeded: %s", errb)
	}
}

func TestGenerateCmd_TransparentImage(t *testing.T) {
	file := filepath.Join(t.TempDir(), "clear.png")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if code, _, _ := runCLI(t, env(), cmdGenerate, "--from-image", file); code != exitFile {
		t.Errorf("generate from a transparent image: exit %d, want %d", code, exitFile)
	}
}

func TestGenerateCmd_FromColorsStdin(t *testing.T) {
	code, out, errb := runStdin(t, env(), "#1b1b1f\n#f7f3ea\n#8a8178 oklch(68% 0.16 45)\n", cmdGenerate, flagFromColors, "-", "--name", "Ember", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(out, "name: Ember") {
		t.Errorf("from-colors stdin: exit %d (%s)", code, errb)
	}
}

func TestInspect_MoreErrors(t *testing.T) {
	emberPath := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	zvocab := vocabEdited(t, [2]string{fallbackAnchor, fallbackZzz})
	if code, _, _ := runCLI(t, env(), "inspect", emberPath, flagVocab, zvocab); code != exitFile {
		t.Errorf("inspect with an unpickable tag: exit %d, want %d", code, exitFile)
	}
	dup := t.TempDir()
	putFile(t, dup, "relmu/names/css.tsv", "# title: dup\nname\t#fff\n")
	if code, _, _ := runCLI(t, env("XDG_DATA_HOME", dup), "inspect", emberPath); code != exitFile {
		t.Errorf("inspect with a duplicate named set: exit %d, want %d", code, exitFile)
	}
}

func TestWidestGamut_WideAndZero(t *testing.T) {
	a := newApp(strings.NewReader(""), io.Discard, io.Discard, env())
	eng, err := a.engine("", "")
	if err != nil {
		t.Fatal(err)
	}
	body := "version: 1\nname: wide\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: 'oklch(65% 0.38 140)'}\n      fg: {value: '#ffffff'}\n"
	p, err := palette.Parse([]byte(body), "wide")
	if err != nil {
		t.Fatal(err)
	}
	eng.Faithful = true
	th, err := palette.Resolve(p, eng)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := th.Variants[0].Pick("bg"); err != nil {
		t.Fatal(err)
	}
	if got := widestGamut(th.Variants[0]); got == color.SRGBSpace.Name {
		t.Errorf("widestGamut of an out-of-every-gamut colour = %q, want the widest wording", got)
	}
	if got := widestGamut(&palette.Variant{}); got != color.SRGBSpace.Name {
		t.Errorf("widestGamut of an untouched variant = %q, want %q", got, color.SRGBSpace.Name)
	}
}

func TestPackCheck_GlobAndValidPalette(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "relmu", "packs", "[bad")
	putFile(t, dir, "pack.yaml", "version: 1\nname: badglob\nlicence: MIT\n")
	if code, _, _ := runCLI(t, env("XDG_CONFIG_HOME", cfg), "pack", "check"); code == exitOK {
		t.Error("pack check with a glob-breaking pack dir succeeded")
	}
	cfg2 := t.TempDir()
	dir2 := filepath.Join(cfg2, "relmu", "packs", "extras")
	putFile(t, dir2, "pack.yaml", "version: 1\nname: extras\nlicence: MIT\n")
	putFile(t, dir2, "palettes/grey.yaml", greyPalette)
	if code, out, errb := runCLI(t, env("XDG_CONFIG_HOME", cfg2), "pack", "check"); code != exitOK || !strings.Contains(out, "extras") {
		t.Errorf("pack check with a valid palette: exit %d (%s)\n%s", code, errb, out)
	}
}

func TestName_NearestTagsPackPath(t *testing.T) {
	if code, _, _ := runCLI(t, env(), "name", "red", "--palette", "pack:nope/x"); code != exitFile {
		t.Errorf("name against a missing pack palette: exit %d, want %d", code, exitFile)
	}
}

func TestContrastFixesMarkdown_Empty(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.contrastFixesMarkdown(color.MustParse("#000000"), color.MustParse("#ffffff"), nil)
	if out.Len() != 0 {
		t.Errorf("markdown fixes for a passing pair wrote %q", out.String())
	}
}

func TestGuard_PromptThenArity(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	var out, errb bytes.Buffer
	a := newApp(slave, &out, &errb, env())
	a.stderr.Forward = devNull(t)
	root := &cobra.Command{Use: relmuFormat, SilenceUsage: true, SilenceErrors: true}
	sub := &cobra.Command{Use: buildUse, Args: func(*cobra.Command, []string) error { return errors.New("always invalid") }, RunE: func(*cobra.Command, []string) error { return nil }}
	root.AddCommand(sub)
	a.guard(sub)
	root.SetArgs([]string{cmdBuild})
	done := make(chan error, 1)
	go func() { done <- root.Execute() }()
	waitRawMode(t, slave)
	_, _ = master.WriteString("ember\r")
	if err := <-done; err == nil {
		t.Error("guard ran a command whose check never passes")
	}
}

func TestPaletteNamed_DeletedCwd(t *testing.T) {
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
	cfg := &hostconfig.Config{Palettes: map[string]hostconfig.PaletteRef{"x": {Path: "x.yaml"}}}
	if name, ok := cfg.PaletteNamed("x.yaml"); ok || name != "" {
		t.Errorf("PaletteNamed under a deleted cwd = %q, %v", name, ok)
	}
}
