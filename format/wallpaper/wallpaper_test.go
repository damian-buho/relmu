// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package wallpaper

import (
	"bytes"
	"encoding/xml"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/internal/importtest"
	"kiota.ch/damian-buho/relmu/internal/labtest"
)

const (
	optHeight = "height"
	optStyle  = "style"
	optWidth  = "width"
)

var update = flag.Bool("update", false, "rewrite testdata/wallpaper from the exporter")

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

// Deus draws one wallpaper per variant and style, byte for byte as the goldens, as well-formed XML.
func TestExport_DeusGoldens(t *testing.T) {
	for _, style := range Styles {
		files := export(t, map[string]string{optStyle: style, optWidth: "1920", optHeight: "1080"})
		if len(files) != 2 {
			t.Fatalf("%s: %d files", style, len(files))
		}
		for name, got := range files {
			golden := strings.TrimSuffix(name, ".svg") + "-" + style + ".svg"
			if *update {
				if err := os.WriteFile(filepath.Join("..", "..", "testdata", "wallpaper", golden), got, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if want := importtest.Fixture(t, "wallpaper", golden); !bytes.Equal(got, want) {
				t.Errorf("%s differs; rerun with -update and review it in a browser", golden)
			}
			dec := xml.NewDecoder(bytes.NewReader(got))
			for {
				if _, err := dec.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatalf("%s is not well-formed XML: %v", golden, err)
				}
			}
		}
	}
}

// Same palette, same picture; the default is a 3840×2160 ridges picture.
func TestExport_DeterministicDefault(t *testing.T) {
	a, b := export(t, nil), export(t, nil)
	for name := range a {
		if !bytes.Equal(a[name], b[name]) {
			t.Errorf("%s differs between runs", name)
		}
		if !bytes.Contains(a[name], []byte(`width="3840" height="2160"`)) || !bytes.Contains(a[name], []byte(`url(#sky)`)) {
			t.Errorf("%s: not the 3840×2160 ridges default", name)
		}
	}
	if a["deus-dark-wallpaper.svg"] == nil {
		t.Errorf("files %v", len(a))
	}
}

// Sides take 1…16384; anything else, an unknown style or option is refused by name.
func TestConfigure_Edges(t *testing.T) {
	for _, ok := range []map[string]string{{optWidth: "1"}, {optHeight: "16384"}, {optStyle: "bands"}} {
		if _, err := format.Configure(Exporter{}, ok); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	for opt, want := range map[string]map[string]string{
		`width "0"`:          {optWidth: "0"},
		`height "16385"`:     {optHeight: "16385"},
		`width "wide"`:       {optWidth: "wide"},
		`unknown style "x"`:  {optStyle: "x"},
		`unknown option "z"`: {"z": "1"},
	} {
		if _, err := format.Configure(Exporter{}, want); err == nil || !strings.Contains(err.Error(), opt) {
			t.Errorf("%v: %v, want %s", want, err, opt)
		}
	}
}
