// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// App is an application a format themes: how relmu finds it, where its theme files go and how a user switches to one.
type App struct {
	// Name is the id `relmu use --for` takes.
	Name string `json:"name"`
	// Title is the app’s own name.
	Title string `json:"title"`
	// Kind is what the app is, which orders apps in lists: terminal, editor, graphics or shell.
	Kind string `json:"kind"`
	// Format is the relmu format that writes its theme.
	Format string `json:"format"`
	// Binaries are the commands whose presence on PATH means the app is installed.
	Binaries []string `json:"binaries,omitempty"`
	// Config is the app’s own configuration directory: $XDG_CONFIG_HOME/…, $XDG_DATA_HOME/… or ~/…
	Config string `json:"config,omitempty"`
	// Themes is the directory its theme files go to, in the same notation.
	Themes string `json:"themes"`
	// Switch is the one step that switches the app to a theme: {name} is the theme’s name, {file} the file written, {base} its name without directory and suffix.
	Switch string `json:"switch"`
	// Auto marks an app that follows the system’s light or dark setting by itself, so every variant is wired.
	Auto bool `json:"auto,omitempty"`
}

// App kinds, in the order lists show them.
const (
	KindTerminal = "terminal"
	KindEditor   = "editor"
	KindGraphics = "graphics"
	KindShell    = "shell"
)

// kindOrder ranks the kinds.
var kindOrder = []string{KindTerminal, KindEditor, KindGraphics, KindShell}

// Apps is a format that themes known applications.
type Apps interface {
	Apps() []App
}

// AppsOf lists the applications every exporter of r themes, sorted by kind, then name.
func AppsOf(r *Registry) []App {
	var out []App
	for _, name := range r.ExporterNames() {
		e, _ := r.Exporter(name)
		if a, ok := e.(Apps); ok {
			out = append(out, a.Apps()...)
		}
	}
	slices.SortFunc(out, func(a, b App) int {
		return cmp.Or(cmp.Compare(slices.Index(kindOrder, a.Kind), slices.Index(kindOrder, b.Kind)), strings.Compare(a.Name, b.Name))
	})
	return out
}

// Named copies apps with Format set to name; a row leaving Name, Title or Binaries empty takes the name.
func Named(apps []App, name string) []App {
	out := slices.Clone(apps)
	for i := range out {
		out[i].Format = name
		out[i].Name = cmp.Or(out[i].Name, name)
		out[i].Title = cmp.Or(out[i].Title, out[i].Name)
		if len(out[i].Binaries) == 0 {
			out[i].Binaries = []string{out[i].Name}
		}
	}
	return out
}

// Expand resolves $XDG_CONFIG_HOME, $XDG_DATA_HOME and ~ in an App path, with the XDG defaults under $HOME.
func Expand(path string, getenv func(string) string) string {
	home := getenv("HOME")
	dirs := map[string]string{"$XDG_CONFIG_HOME": filepath.Join(home, ".config"), "$XDG_DATA_HOME": filepath.Join(home, ".local", "share")}
	for k, def := range dirs {
		if rest, ok := strings.CutPrefix(path, k); ok {
			base := getenv(strings.TrimPrefix(k, "$"))
			if base == "" {
				base = def
			}
			return filepath.Join(base, rest)
		}
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return path
}

// Found says whether the app is installed: one of its binaries on PATH, or its configuration directory present.
func (a App) Found(getenv func(string) string) bool {
	for _, dir := range filepath.SplitList(getenv("PATH")) {
		for _, b := range a.Binaries {
			if st, err := os.Stat(filepath.Join(dir, b)); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
				return true
			}
		}
	}
	if a.Config == "" {
		return false
	}
	st, err := os.Stat(Expand(a.Config, getenv))
	return err == nil && st.IsDir()
}

// Configured says whether the app is ready to theme: its configuration directory exists, or it declares none.
func (a App) Configured(getenv func(string) string) bool {
	if a.Config == "" {
		return true
	}
	st, err := os.Stat(Expand(a.Config, getenv))
	return err == nil && st.IsDir()
}

// SwitchStep is the switch line with the theme’s name and file filled in.
func (a App) SwitchStep(name, file string) string {
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	return strings.NewReplacer("{name}", name, "{file}", file, "{base}", base).Replace(a.Switch)
}
