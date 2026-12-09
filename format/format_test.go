// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/palette"
)

// dotJSON is the suffix the sniffers share; tJSON a file carrying it.
const (
	dotJSON = ".json"
	tJSON   = "t" + dotJSON
)

type stub string

func (s stub) Name() string                                   { return string(s) }
func (stub) Export(*palette.Theme) (map[string][]byte, error) { return nil, nil }
func (stub) Import([]byte) (*palette.Palette, error)          { return nil, nil }
func (s stub) Extensions() []string                           { return []string{"." + string(s)} }

func TestRegistry(t *testing.T) {
	r, err := NewRegistry([]Exporter{stub("konsole"), stub("css")}, []Importer{stub("konsole")})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(r.ExporterNames(), ","); got != "css,konsole" {
		t.Errorf("names = %s", got)
	}
	if e, err := r.Exporter("css"); err != nil || e.Name() != "css" {
		t.Errorf("Exporter(css) = %v, %v", e, err)
	}
	if _, err := r.Exporter("vim"); err == nil || !strings.Contains(err.Error(), "known: css, konsole") {
		t.Errorf("unknown exporter error = %v", err)
	}
	if _, err := r.Importer("vim"); err == nil || !strings.Contains(err.Error(), "known: konsole") {
		t.Errorf("unknown importer error = %v", err)
	}
	if i, err := r.ImporterFor("a/Dark.KONSOLE", nil); err != nil || i.Name() != "konsole" {
		t.Errorf("ImporterFor(.KONSOLE) = %v, %v", i, err)
	}
	if _, err := r.ImporterFor("a/dark.konsolex", nil); err == nil || !strings.Contains(err.Error(), "--from") {
		t.Errorf("ImporterFor(.konsolex) error = %v", err)
	}
	if _, err := NewRegistry([]Exporter{stub("css"), stub("css")}, nil); err == nil {
		t.Error("duplicate exporter accepted")
	}
	if _, err := NewRegistry(nil, []Importer{stub("css"), stub("css")}); err == nil {
		t.Error("duplicate importer accepted")
	}
}

// configurable refuses the option `bad` and takes any other.
type configurable struct{ stub }

func (c configurable) Configure(o map[string]string) (Exporter, error) {
	if _, ok := o["bad"]; ok {
		return nil, errors.New("bad option")
	}
	return c, nil
}

// An exporter without options refuses any; a configurable one decides itself.
func TestConfigure(t *testing.T) {
	if e, err := Configure(stub("konsole"), nil); err != nil || e.Name() != "konsole" {
		t.Errorf("no options = %v, %v", e, err)
	}
	if _, err := Configure(stub("konsole"), map[string]string{"prefix": "x", "a": ""}); err == nil || !strings.Contains(err.Error(), "takes no options, got a, prefix") {
		t.Errorf("options on konsole = %v", err)
	}
	if _, err := Configure(configurable{stub("css")}, map[string]string{"prefix": ""}); err != nil {
		t.Errorf("css prefix = %v", err)
	}
	if _, err := Configure(configurable{stub("css")}, map[string]string{"bad": ""}); err == nil {
		t.Error("css bad option accepted")
	}
}

func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"dark": dark, "dark-high-contrast": "Dark-High-Contrast", "LIGHT": "Light", "": "", "2nd": "2Nd"} {
		if got := Title(in); got != want {
			t.Errorf("Title(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteRegion(t *testing.T) {
	const s, e = "# relmu start", "# relmu end"
	cases := []struct{ name, in, content, want, err string }{
		{"empty file", "", "a\n", s + "\na\n" + e + "\n", ""},
		{"append", "x\n", "a\n", "x\n" + s + "\na\n" + e + "\n", ""},
		{"append without final newline", "x", "a", "x\n" + s + "\na\n" + e + "\n", ""},
		{"empty content", "x\n" + s + "\nold\n" + e + "\n", "", "x\n" + s + "\n" + e + "\n", ""},
		{"replace keeps both sides", "x\n" + s + "\nold\n" + e + "\ny\n", "a\n", "x\n" + s + "\na\n" + e + "\ny\n", ""},
		{"indented markers", "  " + s + "\nold\n  " + e + "\n", "a\n", s + "\na\n" + e + "\n", ""},
		{"end missing", s + "\n", "a\n", "", "found 1 and 0"},
		{"start twice", s + "\n" + s + "\n" + e + "\n", "a\n", "", "found 2 and 1"},
		{"reversed", e + "\n" + s + "\n", "a\n", "", "comes before"},
	}
	for _, c := range cases {
		got, err := WriteRegion([]byte(c.in), s, e, []byte(c.content))
		switch {
		case c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: error = %v, want %q", c.name, err, c.err)
		case c.err == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case string(got) != c.want:
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
	once, _ := WriteRegion([]byte("x\n"), s, e, []byte("a\n"))
	twice, _ := WriteRegion(once, s, e, []byte("a\n"))
	if string(once) != string(twice) {
		t.Errorf("second write changed the file:\n%q\n%q", once, twice)
	}
}

func TestMustTable(t *testing.T) {
	if got := MustTable[struct{ Keys []string }]([]byte(`{"keys": ["a"]}`)); len(got.Keys) != 1 {
		t.Errorf("keys = %v", got.Keys)
	}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "unknown field") {
			t.Errorf("unknown field: recover() = %v", r)
		}
	}()
	MustTable[struct{ Keys []string }]([]byte(`{"kees": []}`))
}

// sniffer claims .json files whose content starts with its mark, or the longer suffix .x.json.
type sniffer struct {
	name, mark string
	exts       []string
}

func (s sniffer) Name() string                          { return s.name }
func (sniffer) Import([]byte) (*palette.Palette, error) { return nil, nil }
func (s sniffer) Extensions() []string                  { return s.exts }
func (s sniffer) Sniff(data []byte) bool                { return strings.HasPrefix(string(data), s.mark) }

// The longest suffix wins; importers sharing a suffix are asked in name order whether the content is theirs.
func TestRegistry_ImporterForSniffs(t *testing.T) {
	r, err := NewRegistry(nil, []Importer{
		sniffer{"a", "A", []string{dotJSON}}, sniffer{"b", "B", []string{dotJSON}}, sniffer{"long", "never", []string{".x.json", dotJSON}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, data, want string }{
		{tJSON, "B…", "b"}, {tJSON, "A…", "a"}, {"t.x.json", "A…", "a"}, {tJSON, "C…", ""},
	} {
		im, err := r.ImporterFor(tc.path, []byte(tc.data))
		got := ""
		if err == nil {
			got = im.Name()
		}
		if got != tc.want {
			t.Errorf("%s %q: %q (%v), want %q", tc.path, tc.data, got, err, tc.want)
		}
	}
}
