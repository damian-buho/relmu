// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"os"
	"path/filepath"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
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

type appsStub struct {
	name string
	apps []App
}

func (a appsStub) Name() string                                   { return a.name }
func (appsStub) Export(*palette.Theme) (map[string][]byte, error) { return nil, nil }
func (a appsStub) Apps() []App                                    { return a.apps }

func TestAppsOf_SortsByKindThenName(t *testing.T) {
	r, err := NewRegistry([]Exporter{
		stub("css"),
		appsStub{name: "z-apps", apps: []App{{Name: "zed", Kind: KindEditor}, {Name: "b", Kind: KindTerminal}}},
		appsStub{name: "a-apps", apps: []App{{Name: "a", Kind: KindTerminal}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := AppsOf(r)
	want := []string{"a", "b", "zed"}
	if len(got) != len(want) {
		t.Fatalf("AppsOf = %+v", got)
	}
	for i, name := range want {
		if got[i].Name != name {
			t.Errorf("AppsOf[%d] = %s, want %s", i, got[i].Name, name)
		}
	}
}

func TestNamed_FillsMissingFields(t *testing.T) {
	in := []App{
		{Name: konsoleName, Title: "Konsole", Binaries: []string{konsoleName}},
		{},
	}
	got := Named(in, kittyName)
	if in[1].Format != "" || in[1].Name != "" || in[1].Binaries != nil {
		t.Errorf("Named mutated input: %+v", in)
	}
	if got[0].Format != kittyName || got[0].Name != konsoleName || got[0].Title != "Konsole" || got[0].Binaries[0] != konsoleName {
		t.Errorf("explicit fields changed: %+v", got[0])
	}
	if got[1].Format != kittyName || got[1].Name != kittyName || got[1].Title != kittyName || len(got[1].Binaries) != 1 || got[1].Binaries[0] != kittyName {
		t.Errorf("missing fields not filled: %+v", got[1])
	}
}

func TestApp_Configured(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".config", "conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".config", "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		config string
		want   bool
	}{
		{"", true},
		{"$XDG_CONFIG_HOME/conf", true},
		{"$XDG_CONFIG_HOME/file", false},
		{"$XDG_CONFIG_HOME/missing", false},
	} {
		home := env(map[string]string{homeVar: dir})
		if got := (App{Config: tc.config}).Configured(home); got != tc.want {
			t.Errorf("Configured(%q) = %v, want %v", tc.config, got, tc.want)
		}
	}
	home := env(map[string]string{homeVar: dir})
	if !(App{Config: "~/.config/conf"}).Configured(home) {
		t.Error("existing config dir not configured")
	}
}

// SwitchStep fills name, file and the file’s base name.
func TestApp_SwitchStep(t *testing.T) {
	a := App{Switch: "{name} {file} {base}"}
	if got, want := a.SwitchStep("Dusk Dark", "/t/dusk-dark.conf"), "Dusk Dark /t/dusk-dark.conf dusk-dark"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
