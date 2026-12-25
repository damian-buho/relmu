// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package swatch

import (
	"errors"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMetadata_More(t *testing.T) {
	for _, f := range Formats(nil) {
		if f.Extensions()[0] != f.ext {
			t.Errorf("%s extensions = %v", f.Name(), f.Extensions())
		}
		f.Apps()
	}
	if apps := byName(t, "aco").Apps(); len(apps) != 0 {
		t.Errorf("aco Apps = %+v", apps)
	}
}

func TestExportErrors_More(t *testing.T) {
	th := deustest.Theme(t)
	copyTheme := *th
	v2 := *th.Variants[0]
	v2.Name = strings.ToUpper(th.Variants[0].Name)
	copyTheme.Variants = []*palette.Variant{th.Variants[0], &v2}
	if _, err := byName(t, "gpl").Export(&copyTheme); err == nil || !strings.Contains(err.Error(), "two variants write") {
		t.Errorf("duplicate variants error = %v", err)
	}

	f := Format{syntax: syntax{name: "gpl", ext: ".gpl", write: func(string, []entry) ([]byte, error) {
		return nil, errors.New("write failed")
	}}, Log: nil}
	if _, err := f.Export(th); err == nil || !strings.Contains(err.Error(), "write failed") {
		t.Errorf("write error = %v", err)
	}

	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	vocab.Order = append(vocab.Order, "zzz")
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	bad, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := byName(t, "gpl").Export(bad); err == nil || !strings.Contains(err.Error(), "nothing serves tag zzz") {
		t.Errorf("picker error = %v", err)
	}
}

func TestImportErrors_More(t *testing.T) {
	gpl := byName(t, "gpl")
	if _, err := gpl.Import([]byte("GIMP Palette\n0 0 0 bg\n255 255 255 fg\n0 0 0 bg\n")); err == nil {
		t.Error("duplicate bg accepted")
	}
	if _, err := gpl.Import([]byte("GIMP Palette\n0 0 0\n0 0 0\n")); err == nil || !strings.Contains(err.Error(), "at least 2") {
		t.Errorf("single colour error = %v", err)
	}
}

func TestACO_More(t *testing.T) {
	if _, err := writeACO("", make([]entry, 65536)); err == nil {
		t.Error("65536 swatches written")
	}
	if _, err := writeACO("", []entry{{name: strings.Repeat("a", 65536)}}); err == nil {
		t.Error("long name written")
	}
	data := acoFile([5]uint16{acoRGB, 0, 0, 0, 0})
	if _, _, err := readACO(append(data, 0, 0, 0)); err == nil || !strings.Contains(err.Error(), "section 2 header") {
		t.Errorf("trailing header error = %v", err)
	}
}

func TestReadACO_BadColourSpace(t *testing.T) {
	// Version 1, one swatch whose colour-space word (9) acoColor does not read.
	data := []byte{0, 1, 0, 1, 0, 9, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if _, err := (Format{syntax: syntax{name: "aco", ext: ".aco", read: readACO}}).Import(data); err == nil || !strings.Contains(err.Error(), "swatch 1") {
		t.Errorf("bad colour space: %v", err)
	}
}
