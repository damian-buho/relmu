// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dircolors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMetadata_More(t *testing.T) {
	e := Exporter{}
	if e.Name() != "dircolors" {
		t.Errorf("Name = %q", e.Name())
	}
	if apps := e.Apps(); len(apps) != 1 || apps[0].Name != "dircolors" {
		t.Errorf("Apps = %+v", apps)
	}
}

func TestPrintDatabase_More(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "dircolors")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'DIR 01;34\\n'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	out, err := PrintDatabase()
	if err != nil || string(out) != "DIR 01;34\n" {
		t.Fatalf("PrintDatabase = %q, %v", out, err)
	}
	files, err := (Exporter{}).Export(deustest.Theme(t))
	if err != nil || len(files) != 1 {
		t.Fatalf("default Export = %v, %v", files, err)
	}
	empty := t.TempDir()
	t.Setenv("PATH", empty)
	if _, err := PrintDatabase(); err == nil {
		t.Error("missing dircolors succeeded")
	}
}

func TestCell_More(t *testing.T) {
	if fg, bg := Cell([]string{"41"}); fg != "fg" || bg != "red" {
		t.Errorf("Cell(41) = %s on %s", fg, bg)
	}
}

func TestExport_CheckError(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "ansi-black")
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	_, err = (Exporter{Database: func() ([]byte, error) { return []byte("FAINT 30\n"), nil }}).Export(th)
	if err == nil || !strings.Contains(err.Error(), "nothing serves tag ansi-black") {
		t.Fatalf("error = %v", err)
	}
}
