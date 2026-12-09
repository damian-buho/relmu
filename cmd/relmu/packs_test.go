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
	putFile(t, dir, "pack.yaml", "version: 1\nname: extras\nrelease: 0.1.0\nlicence: MIT\n")
	putFile(t, dir, "targets/bg.yaml", "version: 1\nname: bg\nartifacts:\n  - {file: bg.txt, template: bg.mustache}\n")
	putFile(t, dir, "targets/bg.mustache", "{{name}} {{colors.bg.hex}}\n")
	putFile(t, dir, "rules/mine.yaml", "version: 1\nname: mine\nsource: {citation: x}\nmetrics: {wcag: 'wcag(fg, bg)'}\n")
	return env("XDG_CONFIG_HOME", t.TempDir(), "XDG_DATA_HOME", data), dir
}

// relmu packs lists each pack with its release, licence, contents and directory, as text, names or JSON.
func TestPacks_List(t *testing.T) {
	t.Chdir(t.TempDir())
	getenv, dir := packEnv(t)
	code, out, errb := runCLI(t, getenv, "packs")
	want := "extras 0.1.0 (MIT)  targets 1, rules 1, names 0, palettes 0\n  " + dir + "\n"
	if code != exitOK || out != want || errb != "" {
		t.Errorf("text: %d %q %q", code, out, errb)
	}
	if code, out, _ = runCLI(t, getenv, "packs", "--quiet"); code != exitOK || out != "extras\n" {
		t.Errorf("quiet: %d %q", code, out)
	}
	code, out, _ = runCLI(t, getenv, "packs", "--json")
	var got []struct {
		Name     string         `json:"name"`
		Dir      string         `json:"dir"`
		Contents map[string]int `json:"contents"`
	}
	if err := json.Unmarshal([]byte(out), &got); code != exitOK || err != nil || len(got) != 1 || got[0].Dir != dir || got[0].Contents["rules"] != 1 {
		t.Errorf("json: %d %v %q", code, err, out)
	}
	code, out, errb = runCLI(t, env("XDG_CONFIG_HOME", t.TempDir(), "XDG_DATA_HOME", t.TempDir()), "packs")
	if code != exitOK || out != "" || errb != "No packs found.\n" {
		t.Errorf("none: %d %q %q", code, out, errb)
	}
}

// A pack’s targets work as --to formats; RELMU_NO_PACKS hides them.
func TestPacks_TargetsJoinConvert(t *testing.T) {
	deus := inTempDir(t)
	getenv, _ := packEnv(t)
	code, out, errb := runCLI(t, getenv, "convert", deus, "--to", "bg", "--quiet")
	if code != exitOK || out != "Deus #0d0d0d\n" {
		t.Errorf("pack target: %d %q %q", code, out, errb)
	}
	off := func(k string) string {
		if k == "RELMU_NO_PACKS" {
			return "1"
		}
		return getenv(k)
	}
	if code, _, errb = runCLI(t, off, "convert", deus, "--to", "bg"); code != exitUsage || !strings.Contains(errb, "bg") {
		t.Errorf("packs off: %d %q", code, errb)
	}
	if code, out, _ = runCLI(t, off, "packs", "--quiet"); code != exitOK || out != "" {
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
	code, _, errb := runCLI(t, getenv, "convert", deus, "--to", "bg", "--targets", user)
	if code != exitUsage || !strings.Contains(errb, "target bg is declared in both "+user) || !strings.Contains(errb, filepath.Join(dir, "targets")) {
		t.Errorf("targets: %d %q", code, errb)
	}
	user = t.TempDir()
	putFile(t, user, "mine.yaml", "version: 1\nname: mine\nsource: {citation: y}\nmetrics: {wcag: 'wcag(fg, bg)'}\n")
	code, _, errb = runCLI(t, getenv, "convert", deus, "--to", "konsole", "--rules", user)
	if code != exitUsage || !strings.Contains(errb, "rule pack mine is declared in both") || !strings.Contains(errb, filepath.Join(dir, "rules")) {
		t.Errorf("rules: %d %q", code, errb)
	}
}

// The project’s .relmu/packs is searched, and the same pack name there and in the data home is an error.
func TestPacks_ProjectRoot(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)
	getenv, dir := packEnv(t)
	putFile(t, project, ".relmu/packs/local/pack.yaml", "version: 1\nname: extras\nrelease: 0.2.0\nlicence: MIT\n")
	code, _, errb := runCLI(t, getenv, "packs")
	if code != exitUsage || !strings.Contains(errb, dir) || !strings.Contains(errb, filepath.Join(project, ".relmu", "packs", "local")) {
		t.Errorf("clash: %d %q", code, errb)
	}
}
