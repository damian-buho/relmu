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
	Version     int    `yaml:"version" json:"version"`
	Name        string `yaml:"name" json:"name"`
	Release     string `yaml:"release" json:"release"`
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

// Count is how many `*.yaml` files each content directory holds.
func (p Pack) Count() map[string]int {
	out := map[string]int{}
	for _, k := range Kinds {
		files, _ := filepath.Glob(filepath.Join(p.Sub(k), "*.yaml"))
		out[k] = len(files)
	}
	return out
}

// Roots are the search roots in order: config home, data home, then the project’s `.relmu/packs` under dir.
func Roots(getenv func(string) string, dir string) []string {
	home := getenv("HOME")
	base := func(env, fallback string) string {
		if v := getenv(env); v != "" {
			return v
		}
		return filepath.Join(home, fallback)
	}
	return []string{
		filepath.Join(base("XDG_CONFIG_HOME", ".config"), "relmu", "packs"),
		filepath.Join(base("XDG_DATA_HOME", filepath.Join(".local", "share")), "relmu", "packs"),
		filepath.Join(dir, ".relmu", "packs"),
	}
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
			log.Debug("pack found", "pack", m.Name, "release", m.Release, "dir", dir)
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
	case m.Version != 1:
		return Meta{}, fmt.Errorf("%s: version %d, expected 1", file, m.Version)
	case m.Name == "" || m.Release == "" || m.Licence == "":
		return Meta{}, fmt.Errorf("%s needs name, release and licence", file)
	}
	return m, nil
}
