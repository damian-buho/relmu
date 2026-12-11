// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dircolors

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/deustest"
)

var update = flag.Bool("update", false, "rewrite testdata/dircolors/deus.dircolors from the exporter")

// boldBlue is the default directory style.
const boldBlue = "01;34"

func fixture() ([]byte, error) {
	return os.ReadFile(filepath.Join(deustest.Testdata(), "dircolors", "uutils-0.10.0.txt"))
}

// Deus renders on uutils dircolors 0.10.0’s database, equal to testdata/dircolors/deus.dircolors.
func TestDircolors_Deus(t *testing.T) {
	files, err := Exporter{Database: fixture}.Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	deustest.Golden(t, "dircolors", files, *update)
}

// Each database style turns into the variant’s readable form.
func TestRewrite_Styles(t *testing.T) {
	for in, want := range map[string]string{
		boldBlue:          boldBlue,
		"40;33;01":        "01;07;33",
		"37;41":           "07;31",
		"30;42":           "07;32",
		"34;42":           "07;32",
		"40;31;01":        "01;07;31",
		"40;30":           "30",
		"40;37;01":        "01;37;01",
		"00":              "00",
		"01;05;37;41":     "01;07;31",
		"38;5;208;48;5;0": "38;5;208;48;5;0",
	} {
		if got := strings.Join(rewrite(strings.Split(in, ";")), ";"); got != want {
			t.Errorf("rewrite(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestCell(t *testing.T) {
	for in, want := range map[string]string{
		boldBlue:   "bright-blue on bg",
		"34":       "blue on bg",
		"01;30":    "ansi-bright-black on bg",
		"37":       "ansi-white on bg",
		"07;31":    "bg on red",
		"01;07;33": "bg on bright-yellow",
		"30;47":    "ansi-black on ansi-white",
	} {
		fg, bg := cell(strings.Split(in, ";"))
		if got := fg + " on " + bg; got != want {
			t.Errorf("cell(%s) = %s, want %s", in, got, want)
		}
	}
}

// A style below text in a variant fails the export and names variant, key and pair.
func TestExport_BelowTextFails(t *testing.T) {
	db := func() ([]byte, error) { return []byte("DIR " + boldBlue + "\nFAINT 30\n"), nil }
	_, err := Exporter{Database: db}.Export(deustest.Theme(t))
	if err == nil || !strings.Contains(err.Error(), "dark FAINT 30: ansi-black on bg") {
		t.Fatalf("error = %v, want dark FAINT 30 below text", err)
	}
	if !errors.Is(err, format.ErrBelowTier) {
		t.Errorf("error %v is not ErrBelowTier", err)
	}
	if strings.Contains(err.Error(), "DIR") {
		t.Errorf("DIR passes text, yet is reported: %v", err)
	}
}

func TestExport_DatabaseError(t *testing.T) {
	db := func() ([]byte, error) { return nil, os.ErrNotExist }
	if _, err := (Exporter{Database: db}).Export(deustest.Theme(t)); err == nil {
		t.Error("database error swallowed")
	}
}
