// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"os"
	"path/filepath"
	"testing"
)

// homeVar is the home directory variable.
const homeVar = "HOME"

// env is a getenv over a fixed map.
func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// Expand uses XDG variables when set, their defaults under HOME when empty, and leaves other paths alone.
func TestExpand(t *testing.T) {
	set := env(map[string]string{homeVar: "/h", "XDG_CONFIG_HOME": "/c", "XDG_DATA_HOME": "/d"})
	unset := env(map[string]string{homeVar: "/h"})
	for _, c := range []struct {
		get        func(string) string
		path, want string
	}{
		{set, "$XDG_CONFIG_HOME/kitty", "/c/kitty"},
		{set, "$XDG_DATA_HOME/konsole", "/d/konsole"},
		{unset, "$XDG_CONFIG_HOME/kitty", "/h/.config/kitty"},
		{unset, "$XDG_DATA_HOME/konsole", "/h/.local/share/konsole"},
		{unset, "~/.vim", "/h/.vim"},
		{unset, "~", "~"},
		{unset, "/etc/x", "/etc/x"},
	} {
		if got := Expand(c.path, c.get); got != c.want {
			t.Errorf("Expand(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

// An app is found by an executable binary on PATH or by its config directory, never by a plain file.
func TestApp_Found(t *testing.T) {
	dir := t.TempDir()
	bin, home := filepath.Join(dir, "bin"), filepath.Join(dir, "home")
	for _, d := range []string{bin, filepath.Join(home, ".config", "app-dir")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "app-exe"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "app-plain"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".config", "app-file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	get := env(map[string]string{homeVar: home, "PATH": bin})
	for _, c := range []struct {
		app  App
		want bool
	}{
		{App{Binaries: []string{"app-exe"}}, true},
		{App{Binaries: []string{"app-plain"}}, false},
		{App{Binaries: []string{"missing"}, Config: "$XDG_CONFIG_HOME/app-dir"}, true},
		{App{Config: "$XDG_CONFIG_HOME/app-file"}, false},
		{App{Binaries: []string{"missing"}}, false},
	} {
		if got := c.app.Found(get); got != c.want {
			t.Errorf("%+v found = %v, want %v", c.app, got, c.want)
		}
	}
}

// SwitchStep fills name, file and the file’s base name.
func TestApp_SwitchStep(t *testing.T) {
	a := App{Switch: "{name} {file} {base}"}
	if got, want := a.SwitchStep("Dusk Dark", "/t/dusk-dark.conf"), "Dusk Dark /t/dusk-dark.conf dusk-dark"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
