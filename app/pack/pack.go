// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package pack finds packs: directories with a pack.yaml bundling targets, templates, rule packs, named sets and palettes.
package pack

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/names"
)

// Manifest is the file every pack is found by.
const Manifest = "pack.yaml"

// Content directories inside a pack; templates live beside the targets that name them.
const (
	Targets  = "targets"
	Rules    = "rules"
	Names    = "names"
	Palettes = "palettes"
)

// Kinds lists the content directories in the order `relmu packs` shows them.
var Kinds = []string{Targets, Rules, Names, Palettes}

// Meta is pack.yaml, schema v1.
type Meta struct {
	Schema      int    `yaml:"schema" json:"schema"`
	Name        string `yaml:"name" json:"name"`
	Version     string `yaml:"version" json:"version"`
	Licence     string `yaml:"licence" json:"licence"`
	Homepage    string `yaml:"homepage,omitempty" json:"homepage,omitempty"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// Pack is one found pack: its manifest, its directory and the search root it came from.
type Pack struct {
	Meta
	Dir  string `json:"dir"`
	Root string `json:"root"`
}

// Sub is a content directory of the pack.
func (p Pack) Sub(kind string) string { return filepath.Join(p.Dir, kind) }

// Count is how many files each content directory holds: `*.yaml`, named sets `*.tsv`.
func (p Pack) Count() map[string]int {
	out := map[string]int{}
	for _, k := range Kinds {
		ext := ".yaml"
		if k == Names {
			ext = names.Ext
		}
		files, _ := filepath.Glob(filepath.Join(p.Sub(k), "*"+ext))
		out[k] = len(files)
	}
	return out
}

// Roots are the search roots in order: config home, data home, then `.relmu/packs` of the project holding wd.
func Roots(getenv func(string) string, wd string) []string {
	return []string{
		filepath.Join(ConfigHome(getenv), "relmu", "packs"),
		filepath.Join(DataHome(getenv), "relmu", "packs"),
		filepath.Join(Project(wd), ".relmu", "packs"),
	}
}

// ConfigHome is $XDG_CONFIG_HOME, defaulting to ~/.config.
func ConfigHome(getenv func(string) string) string { return xdg(getenv, "XDG_CONFIG_HOME", ".config") }

// DataHome is $XDG_DATA_HOME, defaulting to ~/.local/share.
func DataHome(getenv func(string) string) string {
	return xdg(getenv, "XDG_DATA_HOME", filepath.Join(".local", "share"))
}

func xdg(getenv func(string) string, env, fallback string) string {
	if v := getenv(env); v != "" {
		return v
	}
	return filepath.Join(getenv("HOME"), fallback)
}

// Project is the nearest of wd and its ancestors holding a `.relmu` directory, else wd.
func Project(wd string) string {
	for dir := filepath.Clean(wd); ; dir = filepath.Dir(dir) {
		if st, err := os.Stat(filepath.Join(dir, ".relmu")); err == nil && st.IsDir() {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return wd
		}
	}
}

// Scheme prefixes a palette reference into a pack: `pack:<pack>/<palette>`.
const Scheme = "pack:"

// PalettePath is the file `pack:<pack>/<palette>` names in found; ok is false for a ref without the scheme.
func PalettePath(found []Pack, ref string) (file string, ok bool, err error) {
	rest, ok := strings.CutPrefix(ref, Scheme)
	if !ok {
		return "", false, nil
	}
	name, pal, cut := strings.Cut(rest, "/")
	if !cut || name == "" || pal == "" || strings.ContainsAny(pal, `/\`) || pal == "." || pal == ".." {
		return "", true, fmt.Errorf("palette reference %q is not %s<pack>/<palette>", ref, Scheme)
	}
	i := slices.IndexFunc(found, func(p Pack) bool { return p.Name == name })
	if i < 0 {
		return "", true, fmt.Errorf("palette reference %q names pack %s, which no pack root holds", ref, name)
	}
	return filepath.Join(found[i].Sub(Palettes), pal+".yaml"), true, nil
}

// Find reads every `<root>/<dir>/pack.yaml`, sorted by name; a missing root has none, a name found twice is an error naming both.
func Find(roots []string, log *slog.Logger) ([]Pack, error) {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	var out []Pack
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if errors.Is(err, fs.ErrNotExist) {
			log.Debug("no pack root", "root", root)
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			dir := filepath.Join(root, e.Name())
			m, err := parse(filepath.Join(dir, Manifest))
			if errors.Is(err, fs.ErrNotExist) {
				log.Debug("not a pack", "dir", dir)
				continue
			}
			if err != nil {
				return nil, err
			}
			if i := slices.IndexFunc(out, func(p Pack) bool { return p.Name == m.Name }); i >= 0 {
				return nil, fmt.Errorf("pack %s is found in both %s and %s", m.Name, out[i].Dir, dir)
			}
			out = append(out, Pack{Meta: m, Dir: dir, Root: root})
			log.Debug("pack found", "pack", m.Name, "version", m.Version, "dir", dir)
		}
	}
	slices.SortFunc(out, func(a, b Pack) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// parse decodes one manifest strictly and checks its required fields.
func parse(file string) (Meta, error) {
	data, err := os.ReadFile(filepath.Clean(file))
	if err != nil {
		return Meta{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Meta
	if err := dec.Decode(&m); err != nil {
		return Meta{}, fmt.Errorf("%s: %w", file, err)
	}
	switch {
	case m.Schema != 1:
		return Meta{}, fmt.Errorf("%s: schema %d, expected 1", file, m.Schema)
	case m.Name == "" || m.Version == "" || m.Licence == "":
		return Meta{}, fmt.Errorf("%s needs name, version and licence", file)
	}
	return m, nil
}
