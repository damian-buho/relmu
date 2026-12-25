// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package pack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const manifest = "version: 1\nname: %s\nlicence: MIT\n"

const needs = "needs name and licence"

// write puts body at root/rel, creating its directories.
func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func manifestFor(name string) string { return strings.Replace(manifest, "%s", name, 1) }

// Find skips missing roots and directories without pack.yaml, sorts by name and records where each came from.
func TestFind(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write(t, a, "zeta/pack.yaml", manifestFor("zeta"))
	write(t, a, "notapack/readme.txt", "x")
	write(t, b, "alpha/pack.yaml", manifestFor("alpha"))
	write(t, b, "alpha/targets/kitty.yaml", "x")
	write(t, b, "alpha/targets/kitty.mustache", "x")
	write(t, b, "alpha/palettes/one.yaml", "x")
	write(t, b, "alpha/palettes/two.yaml", "x")
	write(t, b, "alpha/names/inks.tsv", "x")
	write(t, b, "alpha/names/notes.yaml", "x")
	got, err := Find([]string{filepath.Join(a, "missing"), a, b}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "alpha" || got[1].Name != "zeta" {
		t.Fatalf("found %+v", got)
	}
	if got[0].Root != b || got[0].Dir != filepath.Join(b, "alpha") || got[0].Licence != "MIT" {
		t.Errorf("alpha = %+v", got[0])
	}
	want := map[string]int{Targets: 1, Rules: 0, Names: 1, Palettes: 2}
	if c := got[0].Count(); !reflect.DeepEqual(c, want) {
		t.Errorf("count = %v, want %v", c, want)
	}
}

// One name in two places, across roots or inside one, is an error naming both directories.
func TestFind_DuplicateName(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	write(t, a, "one/pack.yaml", manifestFor("same"))
	write(t, b, "two/pack.yaml", manifestFor("same"))
	if _, err := Find([]string{a, b}, nil); err == nil || !strings.Contains(err.Error(), filepath.Join(a, "one")) || !strings.Contains(err.Error(), filepath.Join(b, "two")) {
		t.Errorf("across roots: %v", err)
	}
	write(t, a, "three/pack.yaml", manifestFor("same"))
	if _, err := Find([]string{a}, nil); err == nil || !strings.Contains(err.Error(), "pack same is found in both") {
		t.Errorf("inside one root: %v", err)
	}
}

// The manifest is strict: version exactly 1, name and licence required, unknown keys refused.
func TestFind_BadManifest(t *testing.T) {
	for body, want := range map[string]string{
		strings.Replace(manifestFor("x"), "version: 1", "version: 0", 1): "version 0, expected 1",
		strings.Replace(manifestFor("x"), "version: 1", "version: 2", 1): "version 2, expected 1",
		"version: 1\nname: x\n":              needs,
		"version: 1\nlicence: MIT\n":         needs,
		"schema: 1\nname: x\nlicence: MIT\n": "field schema not found",
		manifestFor("x") + "license: MIT\n":  "field license not found",
	} {
		root := t.TempDir()
		write(t, root, "x/pack.yaml", body)
		if _, err := Find([]string{root}, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", body, err, want)
		}
	}
}

// Roots follow the XDG variables, falling back to HOME, then the project directory.
func TestRoots(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	got := Roots(env(map[string]string{"HOME": "/h"}), "/p")
	want := []string{"/h/.config/relmu/packs", "/h/.local/share/relmu/packs", "/p/.relmu/packs"}
	if !slices.Equal(got, want) {
		t.Errorf("fallback = %v", got)
	}
	got = Roots(env(map[string]string{"HOME": "/h", "XDG_CONFIG_HOME": "/c", "XDG_DATA_HOME": "/d"}), "/p")
	want = []string{"/c/relmu/packs", "/d/relmu/packs", "/p/.relmu/packs"}
	if !slices.Equal(got, want) {
		t.Errorf("xdg = %v", got)
	}
}

// The published schema lists exactly the fields Meta decodes.
func TestSchema_MatchesMeta(t *testing.T) {
	data, err := os.ReadFile("../../schema/pack-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var got, want []string
	for k := range doc.Properties {
		got = append(got, k)
	}
	for f := range reflect.TypeFor[Meta]().Fields() {
		want = append(want, strings.Split(f.Tag.Get("yaml"), ",")[0])
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("schema %v, Go %v", got, want)
	}
}

// Project walks up to the nearest .relmu directory; a .relmu file does not count, and none found is wd.
func TestProject(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".relmu/packs/x/pack.yaml", manifestFor("x"))
	write(t, root, "a/.relmu", "a file, not a project")
	deep := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(deep, 0o750); err != nil {
		t.Fatal(err)
	}
	if got := Project(deep); got != root {
		t.Errorf("deep = %q, want %q", got, root)
	}
	if got := Project(root); got != root {
		t.Errorf("root itself = %q", got)
	}
	lone := t.TempDir()
	if got := Project(lone); got != lone {
		t.Errorf("none = %q, want %q", got, lone)
	}
}

// PalettePath maps pack:<pack>/<palette> into the pack’s palettes directory and refuses anything leaving it.
func TestPalettePath(t *testing.T) {
	const notRef = "is not pack:"
	found := []Pack{{Meta: Meta{Name: "extras"}, Dir: "/p/extras"}}
	if f, ok, err := PalettePath(found, "deus.yaml"); ok || err != nil || f != "" {
		t.Errorf("plain path: %q %v %v", f, ok, err)
	}
	if f, ok, err := PalettePath(found, "pack:extras/ember"); !ok || err != nil || f != "/p/extras/palettes/ember.yaml" {
		t.Errorf("valid: %q %v %v", f, ok, err)
	}
	for ref, want := range map[string]string{
		"pack:extras":       notRef,
		"pack:/ember":       notRef,
		"pack:extras/":      notRef,
		"pack:extras/a/b":   notRef,
		"pack:extras/..":    notRef,
		`pack:extras/a\b`:   notRef,
		"pack:missing/deus": "names pack missing",
	} {
		if _, ok, err := PalettePath(found, ref); !ok || err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v %v, want %q", ref, ok, err, want)
		}
	}
}

func TestFind_UnreadableRoot(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	write(t, filepath.Dir(file), "file", "x")
	if _, err := Find([]string{file}, nil); err == nil {
		t.Error("a file as pack root loaded")
	}
}
