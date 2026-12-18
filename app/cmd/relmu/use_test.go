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

// Shared test values: the apps flag, the tutorial palette, a tier name used as an unknown variant.
const (
	flagFor  = "--for"
	duskRef  = "example:dusk"
	dimTier  = "dim"
	kittyApp = "kitty"
	zedApp   = "zed"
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
	code, _, errb := runCLI(t, getenv, "use", duskRef, flagFor, "kitty,zed,dircolors,helix", "--yes", flagRules, t.TempDir())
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
		{read(t, filepath.Join(cfg, zedApp, "settings.json")), `"theme": {"dark":"Dusk Dark","light":"Dusk Light","mode":"system"}`},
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
	code, _, errb = runCLI(t, getenv, "use", duskRef, flagFor, "kitty,zed", "--yes", flagVariant, "light", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "zed: already switched") || !strings.Contains(read(t, filepath.Join(cfg, "kitty", "kitty.conf")), "dusk-light.conf\n") {
		t.Errorf("rerun: exit %d: %s", code, errb)
	}
	if n := strings.Count(read(t, filepath.Join(cfg, "kitty", "kitty.conf")), "include"); n != 1 {
		t.Errorf("kitty.conf holds %d includes, want 1", n)
	}
}

// A user’s palette is referenced where it is; --dry-run writes nothing; off a terminal without --yes nothing is switched and it exits 2.
func TestUse_UserFileDryRunAndConsent(t *testing.T) {
	getenv, home := useEnv(t)
	cfg := filepath.Join(home, ".config")
	pal, err := filepath.Abs("../../testdata/ember.yaml")
	if err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, getenv, "use", pal, flagFor, kittyApp, "--dry-run", flagRules, t.TempDir())
	if _, err := os.Stat(cfg); code != exitOK || err == nil || !strings.Contains(errb, "kitty: would add include") {
		t.Errorf("dry run: exit %d, config dir %v: %s", code, err, errb)
	}
	code, _, errb = runCLI(t, getenv, "use", pal, flagFor, kittyApp, flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "Not switched: run again with --yes") || !strings.Contains(errb, "switching apps needs --yes off a terminal") || read(t, filepath.Join(cfg, "kitty", "kitty.conf")) != "" {
		t.Errorf("no consent: exit %d: %s", code, errb)
	}
	if conf := read(t, filepath.Join(cfg, "relmu", "config.yaml")); !strings.Contains(conf, "ember: {path: "+pal+"}") {
		t.Errorf("config does not reference the file in place:\n%s", conf)
	}
}

// A rerun with --for for another app rewrites the palette’s other targets and says so.
func TestUse_ForSaysItRewritesOtherTargets(t *testing.T) {
	getenv, home := useEnv(t)
	cfg := filepath.Join(home, ".config")
	if code, _, errb := runCLI(t, getenv, "use", duskRef, flagFor, kittyApp, "--yes", flagRules, t.TempDir()); code != exitOK {
		t.Fatalf("first: %d %s", code, errb)
	}
	if err := os.Remove(filepath.Join(cfg, "kitty", "themes", "dusk-dark.conf")); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, getenv, "use", duskRef, flagFor, zedApp, "--yes", flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "also rewrote the other targets of dusk: dusk-kitty") {
		t.Errorf("second: %d %q", code, errb)
	}
}

// Usage errors: no --for off a terminal, an unknown app, an unknown variant, stdin.
func TestUse_UsageErrors(t *testing.T) {
	getenv, _ := useEnv(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{duskRef}, "Name the apps to theme with --for"},
		{[]string{duskRef, flagFor, "kity"}, `relmu themes no app "kity". Apps:`},
		{[]string{duskRef, flagFor, kittyApp, flagVariant, dimTier}, `no variant "dim"`},
		{[]string{"-", flagFor, kittyApp}, "not stdin"},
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
	if err := os.WriteFile(pal, []byte("version: 1\nname: grey\ncolors: {s: '#808080'}\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCLI(t, getenv, "use", pal, flagFor, "kitty", "--yes", flagRules, t.TempDir())
	if _, err := os.Stat(filepath.Join(home, ".config")); code != exitBelowTier || err == nil || !strings.Contains(errb, "Nothing was written") {
		t.Errorf("exit %d, config dir %v: %s", code, err, errb)
	}
}

// --for all themes every app found here and creates nothing for the others; none found is a usage error.
func TestUse_ForAll(t *testing.T) {
	getenv, home := useEnv(t)
	for _, name := range []string{kittyApp, zedApp} {
		if err := os.WriteFile(filepath.Join(getenv("PATH"), name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	code, _, errb := runCLI(t, getenv, "use", duskRef, flagFor, "all", "--yes", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errb)
	}
	for _, dir := range []string{kittyApp, zedApp} {
		if _, err := os.Stat(filepath.Join(home, ".config", dir)); err != nil {
			t.Errorf("%s not themed: %v", dir, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "helix")); !os.IsNotExist(err) {
		t.Errorf("helix not found, yet written: %v", err)
	}
	empty, _ := useEnv(t)
	code, _, errb = runCLI(t, empty, "use", duskRef, flagFor, "all", "--yes", flagRules, t.TempDir())
	if code != exitUsage || !strings.Contains(errb, "found none") {
		t.Errorf("none found: %d %s", code, errb)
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
	for _, name := range []string{kittyApp, "dircolors", zedApp} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	want := "  relmu use example:dusk --for kitty\nAlso found: zed (no config yet), dircolors.\n"
	if code, _, errb := runCLI(t, getenv, "build", duskRef, flagRules, t.TempDir()); code != exitOK || !strings.HasSuffix(errb, "Theme kitty (no config yet) with it:\n"+want) {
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

// ghostty takes both variants, opencode the theme file name, Konsole its scheme through KDE’s tools.
func TestUse_SwitchesGhosttyOpencodeKonsole(t *testing.T) {
	getenv, home := useEnv(t)
	tools := t.TempDir()
	argv := filepath.Join(t.TempDir(), "argv")
	writeTool(t, tools, "kreadconfig6", "echo Main.profile")
	writeTool(t, tools, "kwriteconfig6", `echo "$@" > `+shellQuote(argv))
	t.Setenv("PATH", tools)
	code, _, errb := runCLI(t, getenv, "use", duskRef, flagFor, "ghostty,opencode,konsole", "--yes", flagRules, t.TempDir())
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errb)
	}
	cfg := filepath.Join(home, ".config")
	for _, c := range []struct{ got, want string }{
		{read(t, filepath.Join(cfg, "ghostty", "config")), "theme = light:Dusk Light,dark:Dusk Dark\n"},
		{read(t, filepath.Join(cfg, "opencode", "opencode.json")), `"theme": "dusk"`},
		{read(t, argv), "--group Appearance --key ColorScheme Dusk"},
	} {
		if !strings.Contains(c.got, c.want) {
			t.Errorf("no %q in\n%s\n%s", c.want, c.got, errb)
		}
	}
}

// writeTool is an executable shell script named name in dir.
func writeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil { // #nosec G306 -- a test tool must run
		t.Fatal(err)
	}
}

// shellRC is ZDOTDIR’s or home’s .zshrc for zsh, .bashrc for bash, empty for any other shell.
func TestShellRC(t *testing.T) {
	for _, c := range []struct{ shell, zdot, want string }{
		{"/bin/zsh", "/z", "/z/.zshrc"},
		{"/usr/bin/zsh", "", "/h/.zshrc"},
		{"/bin/bash", "/z", "/h/.bashrc"},
		{"/usr/bin/fish", "", ""},
	} {
		if got := shellRC(env("HOME", "/h", "SHELL", c.shell, "ZDOTDIR", c.zdot)); got != c.want {
			t.Errorf("shellRC(%s, %q) = %q, want %q", c.shell, c.zdot, got, c.want)
		}
	}
}
