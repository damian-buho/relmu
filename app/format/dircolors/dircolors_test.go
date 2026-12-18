// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dircolors

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"log/slog"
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
		"40;37;01":        "01;37",
		"01;40;37;01":     "01;37",
		"00":              "00",
		"01;05;37;41":     "01;07;31",
		"38;5;208;48;5;0": "38;5;208;48;5;0",
	} {
		if got := strings.Join(Rewrite(strings.Split(in, ";")), ";"); got != want {
			t.Errorf("Rewrite(%s) = %s, want %s", in, got, want)
		}
	}
}

// No style of the database comes out with an SGR code twice, bold included.
func TestRewrite_DatabaseHasNoDuplicateCodes(t *testing.T) {
	data, err := fixture()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(data)) {
		parts := strings.Fields(line)
		if len(parts) != 2 || strings.HasPrefix(strings.TrimSpace(line), "#") || !strings.ContainsAny(parts[1], "0123456789") {
			continue
		}
		next := Rewrite(strings.Split(parts[1], ";"))
		seen := map[string]bool{}
		for _, c := range next {
			if seen[c] {
				t.Errorf("%s rewrites to %s, with %q twice", strings.TrimSpace(line), strings.Join(next, ";"), c)
			}
			seen[c] = true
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
		fg, bg := Cell(strings.Split(in, ";"))
		if got := fg + " on " + bg; got != want {
			t.Errorf("Cell(%s) = %s, want %s", in, got, want)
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

// Many failing styles group under one header: maxListed lines, then the count left to --verbose.
func TestExport_ManyBelowTextGroups(t *testing.T) {
	var db strings.Builder
	total := maxListed + 4
	for i := range total {
		fmt.Fprintf(&db, "KEY%d 30\n", i)
	}
	_, err := Exporter{Database: func() ([]byte, error) { return []byte(db.String()), nil }}.Export(deustest.Theme(t))
	if err == nil || !errors.Is(err, format.ErrBelowTier) {
		t.Fatalf("error = %v, want ErrBelowTier", err)
	}
	for _, want := range []string{
		fmt.Sprintf("%d styles stay below the text tier; nothing was written:", total),
		"dark KEY0 30: ansi-black on bg",
		"… and 4 more; --verbose lists every one",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q misses %q", err, want)
		}
	}
	if n := strings.Count(err.Error(), "ansi-black on bg"); n != maxListed {
		t.Errorf("listed %d styles, want %d", n, maxListed)
	}
}

// A below-tier style logs nothing at the default level; its detail waits for --verbose.
func TestExport_LogsNothingByDefault(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelWarn}))
	db := func() ([]byte, error) { return []byte("FAINT 30\n"), nil }
	if _, err := (Exporter{Database: db, Log: log}).Export(deustest.Theme(t)); err == nil {
		t.Fatal("want an error")
	}
	if buf.Len() != 0 {
		t.Errorf("logged %q at the default level", buf.String())
	}
}

// The file name is the slugged palette name; the header keeps the display name.
func TestExport_FileNameIsSlugged(t *testing.T) {
	db := func() ([]byte, error) { return []byte("DIR " + boldBlue + "\n"), nil }
	th := deustest.Theme(t)
	th.Name = "Golden Rod"
	files, err := Exporter{Database: db}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	data, ok := files["golden-rod.dircolors"]
	if !ok || len(files) != 1 {
		t.Fatalf("got %d files, want golden-rod.dircolors", len(files))
	}
	if !strings.Contains(string(data), "# Golden Rod:") {
		t.Errorf("display name lost: %q", data)
	}
}
