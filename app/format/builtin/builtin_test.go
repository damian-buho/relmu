// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package builtin

import (
	"os"
	"path/filepath"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/deustest"
)

// base16F is the base16 format name.
const base16F = "base16"

// Formats sharing a suffix each take their own files: the longest suffix first, then Sniff.
func TestImporterFor_SharedSuffixes(t *testing.T) {
	r, err := Registry(nil)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"base16/base16-catppuccin-mocha.yaml":  base16F,
		"base16/base24-catppuccin-mocha.yaml":  base16F,
		"base16/tinted8-catppuccin-mocha.yaml": base16F,
		"terminal/warp/deus-dark.yaml":         "warp",
		"terminal/alacritty/deus-dark.toml":    "alacritty",
		"terminal/wezterm/deus-dark.toml":      "wezterm",
		"terminal/windows-terminal/deus.json":  "windows-terminal",
		"opencode/nord-v1.json":                "opencode",
		"terminal/kitty/deus-dark.conf":        "kitty",
		"terminal/foot/deus.ini":               "foot",
		"konsole/Deus Dark.colorscheme":        "konsole",
	} {
		data, err := os.ReadFile(filepath.Join(deustest.Testdata(), file))
		if err != nil {
			t.Fatal(err)
		}
		im, err := r.ImporterFor(file, data)
		if err != nil || im.Name() != want {
			t.Errorf("%s: importer %v (%v), want %s", file, im, err, want)
		}
	}
}

// Every app has a unique name, a registered format, a themes directory and a switch step.
func TestAppsOf_EveryAppComplete(t *testing.T) {
	r, err := Registry(nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, a := range format.AppsOf(r) {
		if seen[a.Name] {
			t.Errorf("app %s twice", a.Name)
		}
		seen[a.Name] = true
		if _, err := r.Exporter(a.Format); err != nil {
			t.Errorf("app %s: %v", a.Name, err)
		}
		if a.Title == "" || a.Kind == "" || a.Themes == "" || a.Switch == "" || len(a.Binaries) == 0 {
			t.Errorf("app %s incomplete: %+v", a.Name, a)
		}
	}
	for _, want := range []string{"konsole", "kitty", "ghostty", "foot", "zed", "opencode", "dircolors", "gimp", "helix", "neovim"} {
		if !seen[want] {
			t.Errorf("no app %s", want)
		}
	}
}
