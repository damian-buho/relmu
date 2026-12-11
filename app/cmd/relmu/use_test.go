// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useEnv is a scratch home with XDG under it and no binaries on PATH.
func useEnv(t *testing.T) (func(string) string, string) {
	t.Helper()
	home := t.TempDir()
	return env("HOME", home, "XDG_CONFIG_HOME", filepath.Join(home, ".config"), "XDG_DATA_HOME", filepath.Join(home, ".local", "share"), "PATH", t.TempDir(), "SHELL", "/bin/zsh", "RELMU_NO_PACKS", "1"), home
}

// read is a file’s content, empty when missing.
func read(t *testing.T, path string) string {
	t.Helper()
	data, _ := os.ReadFile(path)
	return string(data)
}

// An example palette is copied without its header, listed with every variant per app, and the apps switched; a rerun changes nothing.
func TestUse_ExampleWritesAndSwitches(t *testing.T) {
	getenv, home := useEnv(t)
	cfg := filepath.Join(home, ".config")
	code, _, errb := runCLI(t, getenv, "use", "example:dusk", "--for", "kitty,zed,dircolors,helix", "--yes", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errb)
	}
	copied := read(t, filepath.Join(cfg, "relmu", "palettes", "dusk.yaml"))
	conf := read(t, filepath.Join(cfg, "relmu", "config.yaml"))
	for _, c := range []struct{ got, want string }{
		{copied, "name: Dusk"},
		{conf, "dusk: {path: ~/.config/relmu/palettes/dusk.yaml}"},
		{conf, "{name: dusk-kitty, palette: dusk, variant: all, format: kitty, output: ~/.config/kitty/themes}"},
		{conf, "output: ~/.config/zed/themes/dusk.json}"},
		{read(t, filepath.Join(cfg, "kitty", "kitty.conf")), "# relmu use: kitty\ninclude " + filepath.Join(cfg, "kitty", "themes", "dusk-dark.conf") + "\n"},
		{read(t, filepath.Join(cfg, "zed", "settings.json")), `"theme": {"dark":"Dusk Dark","light":"Dusk Light","mode":"system"}`},
		{read(t, filepath.Join(home, ".zshrc")), `eval "$(dircolors '` + filepath.Join(cfg, "dircolors", "dusk.dircolors") + `')"`},
		{read(t, filepath.Join(cfg, "kitty", "themes", "dusk-light.conf")), "background"},
		{errb, "to switch Helix: set theme = \"dusk-dark\""},
	} {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("no %q in\n%s", c.want, c.got)
		}
	}
	if strings.Contains(copied, "SPDX") {
		t.Error("the copy keeps the licence header")
	}
	code, _, errb = runCLI(t, getenv, "use", "example:dusk", "--for", "kitty,zed", "--yes", "--variant", "light", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "zed: already switched") || !strings.Contains(read(t, filepath.Join(cfg, "kitty", "kitty.conf")), "dusk-light.conf\n") {
		t.Errorf("rerun: exit %d: %s", code, errb)
	}
	if n := strings.Count(read(t, filepath.Join(cfg, "kitty", "kitty.conf")), "include"); n != 1 {
		t.Errorf("kitty.conf holds %d includes, want 1", n)
	}
}

// A user’s palette is referenced where it is; --dry-run writes nothing; off a terminal without --yes nothing is switched.
func TestUse_UserFileDryRunAndConsent(t *testing.T) {
	getenv, home := useEnv(t)
	cfg := filepath.Join(home, ".config")
	pal, err := filepath.Abs("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, getenv, "use", pal, "--for", "kitty", "--dry-run", flagRules, t.TempDir())
	if _, err := os.Stat(cfg); code != exitOK || err == nil || !strings.Contains(errb, "kitty: would add include") {
		t.Errorf("dry run: exit %d, config dir %v: %s", code, err, errb)
	}
	code, _, errb = runCLI(t, getenv, "use", pal, "--for", "kitty", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "Not switched: run again with --yes") || read(t, filepath.Join(cfg, "kitty", "kitty.conf")) != "" {
		t.Errorf("no consent: exit %d: %s", code, errb)
	}
	if conf := read(t, filepath.Join(cfg, "relmu", "config.yaml")); !strings.Contains(conf, "ember: {path: "+pal+"}") {
		t.Errorf("config does not reference the file in place:\n%s", conf)
	}
}

// Usage errors: no --for off a terminal, an unknown app, an unknown variant, stdin.
func TestUse_UsageErrors(t *testing.T) {
	getenv, _ := useEnv(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"example:dusk"}, "Name the apps to theme with --for"},
		{[]string{"example:dusk", "--for", "kity"}, `relmu themes no app "kity". Apps:`},
		{[]string{"example:dusk", "--for", "kitty", "--variant", "dim"}, `no variant "dim"`},
		{[]string{"-", "--for", "kitty"}, "not stdin"},
	} {
		code, _, errb := runCLI(t, getenv, append([]string{"use"}, c.args...)...)
		if code != exitUsage || !strings.Contains(errb, c.want) {
			t.Errorf("%v: exit %d %q, want %q", c.args, code, errb, c.want)
		}
	}
}

// A palette below its tier writes nothing, not even the host config.
func TestUse_BelowTierWritesNothing(t *testing.T) {
	getenv, home := useEnv(t)
	pal := filepath.Join(t.TempDir(), "grey.yaml")
	if err := os.WriteFile(pal, []byte("version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, getenv, "use", pal, "--for", "kitty", "--yes", flagRules, t.TempDir())
	if _, err := os.Stat(filepath.Join(home, ".config")); code != exitBelowTier || err == nil || !strings.Contains(errb, "Nothing was written") {
		t.Errorf("exit %d, config dir %v: %s", code, err, errb)
	}
}

// markLine replaces the marked line, or appends marker and line after a blank line.
func TestMarkLine(t *testing.T) {
	for in, want := range map[string]string{
		"":                      "# m\nnew\n",
		"a = 1":                 "a = 1\n\n# m\nnew\n",
		"a\n# m\nold\nb\n":      "a\n# m\nnew\nb\n",
		"a\n# m\nold\n# m\nx\n": "a\n# m\nnew\n# m\nx\n",
	} {
		if got := string(markLine([]byte(in), "# m", "new")); got != want {
			t.Errorf("markLine(%q) = %q, want %q", in, got, want)
		}
	}
}

// build, bare relmu and relmu example name the first app found, terminals first, then the others.
func TestUseHint_NamesFoundApps(t *testing.T) {
	getenv, home := useEnv(t)
	bin := getenv("PATH")
	for _, name := range []string{"kitty", "dircolors", "zed"} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	want := "  relmu use example:dusk --for kitty\nAlso found: zed, dircolors.\n"
	if code, _, errb := runCLI(t, getenv, "build", "example:dusk", flagRules, t.TempDir()); code != exitOK || !strings.HasSuffix(errb, "Theme kitty with it:\n"+want) {
		t.Errorf("build: exit %d\n%s", code, errb)
	}
	if code, out, _ := runCLI(t, getenv); code != exitOK || !strings.HasSuffix(out, want) {
		t.Errorf("bare relmu: exit %d\n%s", code, out)
	}
	if code, out, _ := runCLI(t, getenv, "example"); code != exitOK || !strings.Contains(out, "relmu use example:dusk --for kitty") {
		t.Errorf("example: exit %d\n%s", code, out)
	}
	pal := filepath.Join(home, "my palette.yaml")
	data, err := os.ReadFile("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pal, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, errb := runCLI(t, getenv, "build", pal, flagRules, t.TempDir()); !strings.Contains(errb, "relmu use '"+pal+"' --for kitty") {
		t.Errorf("build of a path with a space does not quote it:\n%s", errb)
	}
}
