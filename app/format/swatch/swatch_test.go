// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package swatch

import (
	"bytes"
	"encoding/binary"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/internal/labtest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
)

var update = flag.Bool("update", false, "rewrite testdata/swatch from the exporters")

// golden is testdata/swatch/<format>, found from this file.
func golden(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "swatch", name)
}

func byName(t *testing.T, name string) Format {
	t.Helper()
	for _, f := range Formats(nil) {
		if f.Name() == name {
			return f
		}
	}
	t.Fatalf("no format %s", name)
	return Format{}
}

// Deus under the embedded vocabulary, every format, file for file.
func TestExport_Deus(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	for _, f := range Formats(nil) {
		files, err := f.Export(theme)
		if err != nil {
			t.Fatalf("%s: %v", f.Name(), err)
		}
		dir := golden(f.Name())
		if *update {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		for name, got := range files {
			want, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s/%s differs (%v); rerun with -update and review the diff", f.Name(), name, err)
			}
		}
	}
}

// Every exported file imports by its tag names and exports again byte for byte.
func TestImport_RoundTrip(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	for _, f := range Formats(nil) {
		files, err := f.Export(theme)
		if err != nil {
			t.Fatal(err)
		}
		for name, in := range files {
			p, err := f.Import(in)
			if err != nil {
				t.Fatalf("%s/%s: %v", f.Name(), name, err)
			}
			if p.Name == "" {
				p.Name = "Deus"
			}
			if p.Name != "Deus" {
				t.Errorf("%s/%s: name %q", f.Name(), name, p.Name)
			}
			out, err := f.Export(importtest.Resolve(t, p))
			if err != nil {
				t.Fatalf("%s/%s: %v", f.Name(), name, err)
			}
			if len(out) != 1 || !bytes.Equal(out[name], in) {
				t.Errorf("%s/%s: round trip differs, got %d files", f.Name(), name, len(out))
			}
		}
	}
}

// A GIMP palette of untagged colours, CRLF and a BOM included, is tagged by lightness and hue.
func TestImport_UntaggedGPL(t *testing.T) {
	in := "\ufeffGIMP Palette\r\nName: Gruv\r\nColumns: 3\r\n# comment\r\n 40  40  40\tDark 0\r\n235 219 178\tlight1\r\n204  36  29\r\n69 133 136\tAccent\r\n"
	p, err := byName(t, "gpl").Import([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	v, _ := p.Variants.Get(palette.KindDark)
	bg, _ := v.Colors.Get("bg")
	red, _ := v.Colors.Get("red")
	if p.Name != "Gruv" || bg.Value != "dark-0" || red.Value != "red-55" {
		t.Errorf("%q %+v %+v", p.Name, bg, red)
	}
	var keys []string
	for _, e := range p.Colors {
		keys = append(keys, e.Key)
	}
	if got := strings.Join(keys[:4], " "); got != "dark-0 light1 red-55 cyan-58" {
		t.Errorf("colour names %s: swatch names kept, a tag name (Accent) replaced", got)
	}
}

func TestImport_GPLErrors(t *testing.T) {
	for _, in := range []string{
		"JASC-PAL\n",
		"GIMP Palette\n",
		"GIMP Palette\n1 2\n",
		"GIMP Palette\n0 0 256 x\n",
		"GIMP Palette\n0 0 -1 x\n",
	} {
		if _, err := byName(t, "gpl").Import([]byte(in)); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// acoFile writes one version 1 section of raw swatches.
func acoFile(swatches ...[5]uint16) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, [2]uint16{1, uint16(len(swatches))})
	for _, s := range swatches {
		_ = binary.Write(&b, binary.BigEndian, s)
	}
	return b.Bytes()
}

// RGB at both ends of 16 bits, HSB and Lab read as Photoshop writes them; a version 1 file has no names, so it is tagged.
func TestImport_ACOSpaces(t *testing.T) {
	_, es, err := readACO(acoFile(
		[5]uint16{acoRGB, 0, 0, 0, 0},
		[5]uint16{acoRGB, 65535, 65535, 65535, 0},
		[5]uint16{acoHSB, 0, 65535, 65535, 0},
		[5]uint16{acoLab, 5000, uint16(0xffff - 2000 + 1), 3000, 0},
	))
	if err != nil {
		t.Fatal(err)
	}
	want := []color.Color{color.MustParse("#000"), color.MustParse("#fff"), color.MustParse("#f00"), color.FromLab(50, -20, 30)}
	for i, w := range want {
		if es[i].c.Hex() != w.Hex() || es[i].name != "" {
			t.Errorf("swatch %d: %s %q, want %s", i, es[i].c.Hex(), es[i].name, w.Hex())
		}
	}
	if _, err := byName(t, "aco").Import(acoFile([5]uint16{acoRGB}, [5]uint16{acoRGB, 65535, 65535, 65535, 0})); err != nil {
		t.Error(err)
	}
}

func TestImport_ACOErrors(t *testing.T) {
	for name, in := range map[string][]byte{
		"cmyk":          acoFile([5]uint16{2, 0, 0, 0, 0}),
		"version 3":     {0, 3, 0, 0},
		"truncated":     acoFile([5]uint16{acoRGB})[:7],
		"empty":         acoFile(),
		"name past end": append(append(acoFile(), 0, 2, 0, 1), append(make([]byte, 10), 0, 0, 0, 9, 0, 'x')...),
	} {
		if _, err := byName(t, "aco").Import(in); err == nil {
			t.Errorf("%s accepted", name)
		} else if strings.Contains(err.Error(), "panic") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// WithVocabulary names an untagged file’s colours by the given vocabulary’s hues.
func TestImport_WithVocabulary(t *testing.T) {
	data, err := os.ReadFile("../../palette/vocabulary/default.yaml")
	if err != nil {
		t.Fatal(err)
	}
	vocab, err := vocabulary.Parse([]byte(strings.Replace(string(data), "  - {name: orange, centre: 55}\n", "  - {name: vermilion, centre: 40}\n  - {name: orange, centre: 55}\n", 1)), "own")
	if err != nil {
		t.Fatal(err)
	}
	var im format.Vocabularied = byName(t, "gpl")
	p, err := im.WithVocabulary(vocab).Import([]byte("GIMP Palette\n16 16 16\n240 240 240\n255 90 30\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(p.Colors, func(e palette.Entry[string]) bool { return strings.HasPrefix(e.Key, "vermilion-") }) {
		t.Errorf("colours %v", p.Colors)
	}
}
