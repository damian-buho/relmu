// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package names

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"kiota.ch/damian-buho/relmu/color"
)

func TestBuiltin_EverySetIsPermissiveAndSourced(t *testing.T) {
	permissive := map[string]bool{"CC0-1.0": true, "MIT": true, "MIT-open-group": true, "ISC": true, "LicenseRef-Facts": true}
	want := map[string]int{"css": 149, "iscc-nbs": 267, "material": 256, "meodai": 32004, "open-color": 132, "radix": 744, "tailwind": 288, "x11": 782, "xkcd": 949}
	sets := Builtin()
	if len(sets) != len(want) {
		t.Fatalf("got %d sets, want %d", len(sets), len(want))
	}
	for _, s := range sets {
		if !permissive[s.Licence] || s.Source == "" || s.Title == "" {
			t.Errorf("%s: licence %q, source %q, title %q", s.ID, s.Licence, s.Source, s.Title)
		}
		if len(s.Entries) != want[s.ID] {
			t.Errorf("%s: %d entries, want %d", s.ID, len(s.Entries), want[s.ID])
		}
	}
}

func TestNearest_ExactEntryIsZero(t *testing.T) {
	xkcd, _ := Find(Builtin(), "xkcd")
	m := xkcd.Nearest(color.MustParse("#acc2d9"))
	if m.Name != "cloudy blue" || m.DeltaE > 1e-9 {
		t.Fatalf("got %q ΔE00 %g", m.Name, m.DeltaE)
	}
}

func TestNearest_TieKeepsPublishedOrder(t *testing.T) {
	x11, _ := Find(Builtin(), "x11")
	if m := x11.Nearest(color.MustParse("#f8f8ff")); m.Name != "ghost white" {
		t.Fatalf("got %q, want the first spelling", m.Name)
	}
}

// A fully transparent colour is transparent, not the black its channels hold; opaque and half black stay black.
// Named colours the opacity test repeats.
const (
	transparentName = "transparent"
	blackName       = "black"
)

func TestNearest_OpacityBreaksTheTie(t *testing.T) {
	css, _ := Find(Builtin(), "css")
	rows := map[string]string{
		transparentName:    transparentName,
		"rgb(255 0 0 / 0)": transparentName,
		blackName:          blackName,
		"rgb(0 0 0 / 50%)": blackName,
		"#00000001":        blackName,
	}
	for in, want := range rows {
		if m := css.Nearest(color.MustParse(in)); m.Name != want {
			t.Errorf("%s named %q, want %q", in, m.Name, want)
		}
	}
}

func TestNearest_OffEntryPicksSmallestDeltaE(t *testing.T) {
	s, err := Parse("t", strings.NewReader("near\t#808080\nfar\t#ffffff\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := s.Nearest(color.MustParse("#818181"))
	if m.Name != "near" || m.DeltaE <= 0 || m.DeltaE > 1 {
		t.Fatalf("got %q ΔE00 %g", m.Name, m.DeltaE)
	}
}

func TestParse_HeaderAndLabValues(t *testing.T) {
	src := "# SPDX-" + "License-Identifier: MIT\n# title: Print\n# source: here\n\nwarm grey\tlab(60% 2 6)\n"
	s, err := Parse("print", strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Print" || s.Source != "here" || s.Licence != "MIT" || s.Entries[0].Name != "warm grey" {
		t.Fatalf("got %+v", s)
	}
}

func TestParse_Refuses(t *testing.T) {
	for name, src := range map[string]string{
		"no tab":     "grey #808080\n",
		"bad colour": "grey\tnot-a-colour\n",
		"no entries": "# title: empty\n",
		"no name":    "\t#808080\n",
	} {
		if _, err := Parse("t", strings.NewReader(src)); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

func TestLoad_MissingDirHoldsNoSets(t *testing.T) {
	sets, err := Load(filepath.Join(t.TempDir(), "absent"))
	if err != nil || sets != nil {
		t.Fatalf("got %v, %v", sets, err)
	}
}

func TestLoad_ReadsTSVNamedAfterFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mine.tsv"), []byte("ink\t#112233\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	sets, err := Load(dir)
	if err != nil || len(sets) != 1 || sets[0].ID != "mine" || sets[0].Title != "mine" {
		t.Fatalf("got %v, %v", sets, err)
	}
}

// A broken set names the file it failed in, with the line.
func TestLoad_BrokenSetNamesTheFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "demo.tsv")
	if err := os.WriteFile(file, []byte("name\tcolor\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), file) || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("got %v, want %s line 1", err, file)
	}
}

func TestParse_ScannerError(t *testing.T) {
	_, err := Parse("t", strings.NewReader(strings.Repeat("x", 70_000)))
	if err == nil || !strings.Contains(err.Error(), "named set t") {
		t.Fatalf("got %v, want a scan error naming the set", err)
	}
}

func TestFind_Absent(t *testing.T) {
	if s, ok := Find(Builtin(), "no-such-set"); s != nil || ok {
		t.Fatalf("got %v, %v", s, ok)
	}
}

func TestLoadFS_RefusesBrokenSetAndMissingDir(t *testing.T) {
	broken := fstest.MapFS{"sets/x.tsv": &fstest.MapFile{Data: []byte("no tab")}}
	if _, err := loadFS(broken, "sets"); err == nil || !strings.Contains(err.Error(), "sets/x.tsv") {
		t.Errorf("broken set: got %v", err)
	}
	if _, err := loadFS(fstest.MapFS{}, "absent"); err == nil {
		t.Error("missing dir accepted")
	}
	if _, err := loadSet(fstest.MapFS{}, "sets/x.tsv"); err == nil {
		t.Error("missing file accepted")
	}
}

func TestLoad_NotADirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "plain.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(file); err == nil {
		t.Error("Load of a regular file succeeded")
	}
}

func TestLoadFS_MissingAndBadPattern(t *testing.T) {
	if _, err := loadFS(fstest.MapFS{}, "missing"); err == nil {
		t.Error("loadFS of a missing dir succeeded")
	}
	if _, err := loadFS(fstest.MapFS{}, "x["); err == nil {
		t.Error("loadFS of a bad pattern succeeded")
	}
}
