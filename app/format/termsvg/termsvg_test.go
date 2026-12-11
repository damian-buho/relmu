// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package termsvg

import (
	"bytes"
	"encoding/xml"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/internal/labtest"
	"kiota.ch/damian-buho/relmu/color"
)

var update = flag.Bool("update", false, "rewrite testdata/term-svg and docs/images from the exporter")

func export(t *testing.T, options map[string]string) map[string][]byte {
	t.Helper()
	e, err := format.Configure(Exporter{}, options)
	if err != nil {
		t.Fatal(err)
	}
	files, err := e.Export(labtest.EmbeddedTheme(t))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Deus renders one window per variant, byte for byte as the committed goldens.
func TestExport_DeusGoldens(t *testing.T) {
	files := export(t, nil)
	if len(files) != 2 || files["deus-dark.svg"] == nil || files["deus-light.svg"] == nil {
		t.Fatalf("files %d", len(files))
	}
	for name, got := range files {
		docs := filepath.Join("..", "..", "..", "docs", "images", name)
		if *update {
			for _, p := range []string{filepath.Join("..", "..", "testdata", "term-svg", name), docs} {
				if err := os.WriteFile(p, got, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if inDocs, err := os.ReadFile(docs); err != nil || !bytes.Equal(got, inDocs) {
			t.Errorf("docs/images/%s is stale (%v); rerun with -update", name, err)
		}
		if want := importtest.Fixture(t, "term-svg", name); !bytes.Equal(got, want) {
			t.Errorf("%s differs; rerun with -update and review it in a browser", name)
		}
		dec := xml.NewDecoder(bytes.NewReader(got))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s is not well-formed XML: %v", name, err)
			}
		}
	}
}

func TestExport_Deterministic(t *testing.T) {
	a, b := export(t, nil), export(t, nil)
	for name := range a {
		if !bytes.Equal(a[name], b[name]) {
			t.Errorf("%s differs between runs", name)
		}
	}
}

func TestConfigure_Scenes(t *testing.T) {
	files := export(t, map[string]string{"scenes": "git-log, colors"})
	s := string(files["deus-dark.svg"])
	if !strings.Contains(s, "<desc id=\"desc\">git-log, colors,") || strings.Contains(s, "release.tar.gz") {
		t.Errorf("scenes option ignored: %.300s", s)
	}
	for _, bad := range []map[string]string{{"scenes": "vim"}, {"scene": "ls"}} {
		if _, err := format.Configure(Exporter{}, bad); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestSGR_Edges(t *testing.T) {
	rows := []struct {
		params string
		want   pen
	}{
		{"", pen{}},
		{"0", pen{}},
		{"01;34", pen{bold: true, fg: ink{kind: 1, index: 4}}},
		{"40;31;01", pen{bold: true, fg: ink{kind: 1, index: 1}, bg: ink{kind: 1, index: 0}}},
		{"37", pen{fg: ink{kind: 1, index: 7}}},
		{"90", pen{fg: ink{kind: 1, index: 8}}},
		{"97", pen{fg: ink{kind: 1, index: 15}}},
		{"107", pen{bg: ink{kind: 1, index: 15}}},
		{"38;5;15", pen{fg: ink{kind: 1, index: 15}}},
		{"38;5;16", pen{fg: ink{kind: 2, c: color.XTerm(16)}}},
		{"48;5;255", pen{bg: ink{kind: 2, c: color.XTerm(255)}}},
		{"38;2;255;0;0", pen{fg: ink{kind: 2, c: color.FromSRGB(1, 0, 0)}}},
		{"1;2;22", pen{}},
		{"7;27", pen{}},
	}
	for _, r := range rows {
		if got := sgr(pen{}, r.params); got != r.want {
			t.Errorf("sgr(%q) = %+v, want %+v", r.params, got, r.want)
		}
	}
}

func TestParse_TabsAndEscapes(t *testing.T) {
	lines := parse("a\tb\x1b[K\x1b[31mc\x1b[m\r\n\td")
	if len(lines) != 2 {
		t.Fatalf("lines %d", len(lines))
	}
	if r := lines[0]; len(r) != 2 || string(r[0].text) != "a       b" || r[1].col != 9 || r[1].pen.fg.index != 1 {
		t.Errorf("line 0 = %+v", r)
	}
	if r := lines[1]; len(r) != 1 || string(r[0].text) != "        d" {
		t.Errorf("line 1 = %+v", r)
	}
}
