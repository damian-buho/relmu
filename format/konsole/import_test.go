// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/internal/labtest"
	"kiota.ch/damian-buho/relmu/palette"
	"kiota.ch/damian-buho/relmu/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/rules"
)

var description = regexp.MustCompile(`(?m)^Description=.*$`)

// roundTrip imports a scheme, resolves it faithfully and exports it again.
func roundTrip(t *testing.T, in []byte) (*palette.Palette, []byte) {
	t.Helper()
	p, err := Importer{}.Import(in)
	if err != nil {
		t.Fatal(err)
	}
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs, Faithful: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := Exporter{}.Export(th)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("files = %d, want 1", len(files))
	}
	for _, data := range files {
		return p, data
	}
	return nil, nil
}

// Every slot survives import → export byte for byte, the Description line aside (it carries the variant name).
func TestImport_RoundTrip(t *testing.T) {
	for _, name := range []string{"Deus Dark", "Deus Light"} {
		in, err := os.ReadFile(filepath.Join(labtest.Dir(), "dist", name+".colorscheme"))
		if err != nil {
			t.Fatal(err)
		}
		p, out := roundTrip(t, in)
		if p.Name != name {
			t.Errorf("name = %q, want %q", p.Name, name)
		}
		if got, want := description.ReplaceAll(out, nil), description.ReplaceAll(in, nil); !bytes.Equal(got, want) {
			t.Errorf("%s: round trip differs:\n%s", name, out)
		}
	}
}

// Hand-set Intense and Faint slots are served tags, so export keeps them instead of deriving.
func TestImport_HandSetSlots(t *testing.T) {
	in, err := os.ReadFile(filepath.Join(labtest.Dir(), "dist", "Deus Dark.colorscheme"))
	if err != nil {
		t.Fatal(err)
	}
	in = setSlot(in, "BackgroundIntense", "40,44,52")
	in = setSlot(in, "Color1Faint", "1,2,3")
	p, out := roundTrip(t, in)
	if !bytes.Contains(out, []byte("[BackgroundIntense]\nColor=40,44,52\n")) || !bytes.Contains(out, []byte("[Color1Faint]\nColor=1,2,3\n")) {
		t.Errorf("hand-set slots lost:\n%s", out)
	}
	if v, _ := p.Colors.Get("bg-intense"); v != "#282c34" {
		t.Errorf("bg-intense = %q", v)
	}
}

func setSlot(data []byte, section, value string) []byte {
	re := regexp.MustCompile(`(?m)^\[` + section + `\]\nColor=.*$`)
	return re.ReplaceAll(data, []byte("["+section+"]\nColor="+value))
}

// OKLab L crosses 0.5 between grey 99 and grey 100: the darker background makes a dark variant.
func TestImport_KindEdge(t *testing.T) {
	for grey, want := range map[string]string{"99,99,99": palette.KindDark, "100,100,100": palette.KindLight} {
		p, err := Importer{}.Import([]byte("[Background]\nColor=" + grey + "\n[Foreground]\nColor=0,0,0\n[Color1]\nColor=200,0,0\n[Color1Intense]\nColor=255,0,0\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Variants[0].Value.Kind; got != want {
			t.Errorf("bg %s: kind %s, want %s", grey, got, want)
		}
	}
}

func TestImport_Errors(t *testing.T) {
	const ok = "[Background]\nColor=0,0,0\n[Foreground]\nColor=255,255,255\n[Color1Intense]\nColor=255,0,0\n"
	for _, tc := range []struct{ in, want string }{
		{ok + "[Color1]\nColor=256,0,0\n", `channel 1 is "256"`},
		{ok + "[Color1]\nColor=-1,0,0\n", `channel 1 is "-1"`},
		{ok, "no colour for red"},
		{"Color=1,2,3\n", "line 1"},
		{ok + "[Color1]\nColor\n", "line 8"},
	} {
		_, err := Importer{}.Import([]byte(tc.in))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: error %v, want %q", tc.in, err, tc.want)
		}
	}
	if _, err := (Importer{}).Import([]byte(ok + "[Color1]\nColor=255,0,0\n")); err != nil {
		t.Errorf("channel 255: %v", err)
	}
}
