// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// putFile writes body at root/rel, creating its directories.
func putFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// inTempDir moves the test into a fresh directory, returning deusDark as an absolute path first.
func inTempDir(t *testing.T) string {
	t.Helper()
	deus, err := filepath.Abs(deusDark)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	return deus
}

// packEnv is a data home holding pack "extras" with one declared target "bg" and one rule pack "mine".
func packEnv(t *testing.T) (func(string) string, string) {
	t.Helper()
	data := t.TempDir()
	dir := filepath.Join(data, "relmu", "packs", "extras")
	putFile(t, dir, "pack.yaml", "schema: 1\nname: extras\nversion: 0.1.0\nlicence: MIT\n")
	putFile(t, dir, "targets/bg.yaml", "version: 1\nname: bg\nartifacts:\n  - {file: bg.txt, template: bg.mustache}\n")
	putFile(t, dir, "targets/bg.mustache", "{{name}} {{colors.bg.hex}}\n")
	putFile(t, dir, "rules/mine.yaml", "version: 1\nname: mine\nsource: {citation: x}\nmetrics: {wcag: 'wcag(fg, bg)'}\n")
	return env("XDG_CONFIG_HOME", t.TempDir(), "XDG_DATA_HOME", data), dir
}

// relmu pack list lists each pack with its version, licence, contents and directory, as text, names or JSON.
func TestPacks_List(t *testing.T) {
	t.Chdir(t.TempDir())
	getenv, dir := packEnv(t)
	code, out, errb := runCLI(t, getenv, "pack", "list")
	want := "extras 0.1.0 (MIT)  targets 1, rules 1, names 0, palettes 0\n  " + dir + "\n"
	if code != exitOK || out != want || errb != "" {
		t.Errorf("text: %d %q %q", code, out, errb)
	}
	if code, out, _ = runCLI(t, getenv, "pack", "list", "--quiet"); code != exitOK || out != "extras\n" {
		t.Errorf("quiet: %d %q", code, out)
	}
	code, out, _ = runCLI(t, getenv, "pack", "list", "--format", "json")
	var got []struct {
		Name     string         `json:"name"`
		Dir      string         `json:"dir"`
		Contents map[string]int `json:"contents"`
	}
	if err := json.Unmarshal([]byte(out), &got); code != exitOK || err != nil || len(got) != 1 || got[0].Dir != dir || got[0].Contents["rules"] != 1 {
		t.Errorf("json: %d %v %q", code, err, out)
	}
	code, out, errb = runCLI(t, env("XDG_CONFIG_HOME", t.TempDir(), "XDG_DATA_HOME", t.TempDir()), "pack", "list")
	if code != exitOK || !strings.HasPrefix(out, "No packs found. relmu searches:\n") || !strings.Contains(out, "pack.yaml") || errb != "" {
		t.Errorf("none: %d %q %q", code, out, errb)
	}
}

// A pack’s targets work as --to formats; RELMU_NO_PACKS hides them.
func TestPacks_TargetsJoinConvert(t *testing.T) {
	deus := inTempDir(t)
	getenv, _ := packEnv(t)
	code, out, errb := runCLI(t, getenv, "convert", deus, flagTo, "bg", "--quiet")
	if code != exitOK || out != "Deus #0d0d0d\n" {
		t.Errorf("pack target: %d %q %q", code, out, errb)
	}
	off := func(k string) string {
		if k == "RELMU_NO_PACKS" {
			return "1"
		}
		return getenv(k)
	}
	if code, _, errb = runCLI(t, off, "convert", deus, flagTo, "bg"); code != exitUsage || !strings.Contains(errb, "bg") {
		t.Errorf("packs off: %d %q", code, errb)
	}
	if code, out, _ = runCLI(t, off, "pack", "list", "--quiet"); code != exitOK || out != "" {
		t.Errorf("packs off list: %d %q", code, out)
	}
}

// A target or rule pack named both in the user directory and in a pack is a usage error naming both directories.
func TestPacks_ClashWithUserDirs(t *testing.T) {
	deus := inTempDir(t)
	getenv, dir := packEnv(t)
	user := t.TempDir()
	putFile(t, user, "bg.yaml", "version: 1\nname: bg\nartifacts:\n  - {file: x, template: x.mustache}\n")
	putFile(t, user, "x.mustache", "x\n")
	code, _, errb := runCLI(t, getenv, "convert", deus, flagTo, "bg", "--targets", user)
	if code != exitFile || !strings.Contains(errb, "target bg is declared in both "+user) || !strings.Contains(errb, filepath.Join(dir, "targets")) {
		t.Errorf("targets: %d %q", code, errb)
	}
	user = t.TempDir()
	putFile(t, user, "mine.yaml", "version: 1\nname: mine\nsource: {citation: y}\nmetrics: {wcag: 'wcag(fg, bg)'}\n")
	code, _, errb = runCLI(t, getenv, "convert", deus, flagTo, "konsole", flagRules, user)
	if code != exitFile || !strings.Contains(errb, "rule pack mine is declared in both") || !strings.Contains(errb, filepath.Join(dir, "rules")) {
		t.Errorf("rules: %d %q", code, errb)
	}
}

// The project’s .relmu/packs is searched, and the same pack name there and in the data home is an error.
func TestPacks_ProjectRoot(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	getenv, dir := packEnv(t)
	putFile(t, project, ".relmu/packs/local/pack.yaml", "schema: 1\nname: extras\nversion: 0.2.0\nlicence: MIT\n")
	code, _, errb := runCLI(t, getenv, "pack", "list")
	if code != exitFile || !strings.Contains(errb, dir) || !strings.Contains(errb, filepath.Join(project, ".relmu", "packs", "local")) {
		t.Errorf("clash: %d %q", code, errb)
	}
}

// A pack palette builds as pack:<pack>/<palette>, also from the host config, and a pack target extends a user target.
func TestPacks_PaletteAndCrossExtends(t *testing.T) {
	ember := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	inTempDir(t)
	getenv, dir := packEnv(t)
	cfg, out := getenv("XDG_CONFIG_HOME"), t.TempDir()
	putFile(t, dir, "palettes/ember.yaml", readFile(t, ember))
	putFile(t, dir, "targets/fuzzel-dark.yaml", "version: 1\nname: fuzzel-dark\nextends: fuzzel\n")
	putFile(t, cfg, "relmu/targets/fuzzel.yaml", "version: 1\nname: fuzzel\nartifacts:\n  - {file: fuzzel.conf, template: fuzzel.conf.tmpl}\n")
	putFile(t, cfg, "relmu/targets/fuzzel.conf.tmpl", "background {{.colors.bg.hex}}\n")
	putFile(t, cfg, "relmu/config.yaml", "version: 1\npalettes: {ember: {path: 'pack:extras/ember'}}\ntargets:\n"+
		"  - {name: k, palette: ember, variant: dark, format: fuzzel-dark, output: "+out+"/ember.conf}\n")
	code, _, errb := runCLI(t, getenv, "build", "pack:extras/ember", "--quiet")
	if code != exitOK || errb != "" {
		t.Fatalf("%d %s", code, errb)
	}
	if got := readFile(t, filepath.Join(out, "ember.conf")); got != "background #1b1b1f\n" {
		t.Errorf("ember.conf = %q", got)
	}
	for ref, want := range map[string]string{
		"pack:nope/ember":   "names pack nope, which no pack root holds",
		"pack:extras/../x":  "is not pack:<pack>/<palette>",
		"pack:extras/":      "is not pack:<pack>/<palette>",
		"pack:extras/ghost": "ghost.yaml",
	} {
		if code, _, errb = runCLI(t, getenv, "build", ref); code != exitFile || !strings.Contains(errb, want) {
			t.Errorf("%s: %d %q", ref, code, errb)
		}
	}
}

// relmu pack check loads every target, rule pack and palette, failing on the first broken one.
func TestPacks_Check(t *testing.T) {
	inTempDir(t)
	getenv, dir := packEnv(t)
	if code, out, errb := runCLI(t, getenv, "pack", "check", "--quiet"); code != exitOK || out != "extras\n" {
		t.Errorf("clean: %d %q %q", code, out, errb)
	}
	putFile(t, dir, "palettes/broken.yaml", "version: 1\nname: broken\nnope: 1\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check"); code != exitFile || !strings.Contains(errb, "broken.yaml") {
		t.Errorf("broken palette: %d %q", code, errb)
	}
	if code, _, _ := runCLI(t, getenv, "pack", "list"); code != exitOK {
		t.Errorf("without --check: %d", code)
	}
}

// relmu pack check loads named sets: a broken one fails, and an id found twice names both places.
func TestPacks_CheckNamedSets(t *testing.T) {
	inTempDir(t)
	getenv, dir := packEnv(t)
	putFile(t, dir, "names/inks.tsv", "ink\t#112233\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check", "--quiet"); code != exitOK {
		t.Errorf("clean: %d %q", code, errb)
	}
	putFile(t, dir, "names/xkcd.tsv", "ink\t#112233\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check"); code != exitFile || !strings.Contains(errb, "built in and "+filepath.Join(dir, "names", "xkcd.tsv")) {
		t.Errorf("clash: %d %q", code, errb)
	}
	putFile(t, getenv("XDG_DATA_HOME"), "relmu/names/inks.tsv", "ink\t#112233\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check"); code != exitFile || !strings.Contains(errb, "named set inks is in") {
		t.Errorf("user and pack: %d %q", code, errb)
	}
	putFile(t, dir, "names/xkcd.tsv", "ink #112233\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check"); code != exitFile || !strings.Contains(errb, "line 1") {
		t.Errorf("broken: %d %q", code, errb)
	}
	putFile(t, dir, "names/xkcd.tsv", "name\tcolor\n")
	if code, _, errb := runCLI(t, getenv, "pack", "check"); code != exitFile || !strings.Contains(errb, filepath.Join(dir, "names", "xkcd.tsv")) {
		t.Errorf("bad colour: %d %q", code, errb)
	}
}

// The project root is the nearest ancestor holding .relmu, so packs are found from a subdirectory.
func TestPacks_ProjectAncestor(t *testing.T) {
	project := t.TempDir()
	putFile(t, project, ".relmu/packs/local/pack.yaml", "schema: 1\nname: local\nversion: 0.1.0\nlicence: MIT\n")
	sub := filepath.Join(project, "a", "b")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	code, out, _ := runCLI(t, env("XDG_CONFIG_HOME", t.TempDir(), "XDG_DATA_HOME", t.TempDir()), "pack", "list", "--quiet")
	if code != exitOK || out != "local\n" {
		t.Errorf("%d %q", code, out)
	}
}

// repoRoot is the module root; call it before the test changes directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// relmu pack alone prints its concise help; an unknown verb is a usage error suggesting the nearest.
func TestPack_ParentHelpAndUnknown(t *testing.T) {
	if code, out, _ := runCLI(t, env(), "pack"); code != exitOK || !strings.Contains(out, "relmu pack list") || !strings.Contains(out, "relmu pack <command>") {
		t.Errorf("no args: %d %q", code, out)
	}
	if code, _, errb := runCLI(t, env(), "pack", "nope"); code != exitUsage || strings.Contains(errb, "Did you mean") {
		t.Errorf("unknown: %d %q", code, errb)
	}
}
