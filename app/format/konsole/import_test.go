// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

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

// Every slot and the Description survive import → export byte for byte.
func TestImport_RoundTrip(t *testing.T) {
	for _, name := range []string{"Deus Dark", "Deus Light"} {
		in, err := os.ReadFile(filepath.Join(deustest.Testdata(), "konsole", name+".colorscheme"))
		if err != nil {
			t.Fatal(err)
		}
		p, out := roundTrip(t, in)
		if p.Name != "Deus" {
			t.Errorf("name = %q, want Deus", p.Name)
		}
		if !bytes.Equal(out, in) {
			t.Errorf("%s: round trip differs:\n%s", name, out)
		}
	}
}

// Hand-set Intense and Faint slots are served tags, so export keeps them instead of deriving.
func TestImport_HandSetSlots(t *testing.T) {
	in, err := os.ReadFile(filepath.Join(deustest.Testdata(), "konsole", "Deus Dark.colorscheme"))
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
	if (Importer{}).Name() != (Exporter{}).Name() || (Importer{}).Extensions()[0] != ".colorscheme" {
		t.Error("name or suffix")
	}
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

// Only a trailing word equal to the kind is dropped; a Description that is nothing but the kind stays.
func TestImport_NameSuffix(t *testing.T) {
	const body = "[Background]\nColor=0,0,0\n[Foreground]\nColor=255,255,255\n[Color1]\nColor=200,0,0\n[Color1Intense]\nColor=255,0,0\n"
	for desc, want := range map[string]string{"Nord Dark": "Nord", "Nord Light": "Nord Light", "Dark": "Dark", "NordDark": "NordDark", "": ""} {
		p, err := Importer{}.Import([]byte("[General]\nDescription=" + desc + "\n" + body))
		if err != nil {
			t.Fatal(err)
		}
		if p.Name != want {
			t.Errorf("%q: name %q, want %q", desc, p.Name, want)
		}
	}
}

// The most chromatic normal ANSI colour serves accent, the first in ANSI order on a tie; bright colours never do.
func TestImport_AccentFromMostChromaticANSI(t *testing.T) {
	scheme := func(red, blue, brightGreen string) []byte {
		return []byte("[General]\nDescription=Ink\n[Background]\nColor=0,0,0\n[Foreground]\nColor=255,255,255\n" +
			"[Color1]\nColor=" + red + "\n[Color1Intense]\nColor=255,128,128\n[Color4]\nColor=" + blue + "\n[Color2Intense]\nColor=" + brightGreen + "\n")
	}
	const pureBlue = "0,0,255"
	for _, tc := range []struct{ red, blue, want string }{
		{"160,90,90", pureBlue, "blue"},
		{"255,0,0", "100,100,140", "red"},
		{pureBlue, pureBlue, "red"},
	} {
		p, err := Importer{}.Import(scheme(tc.red, tc.blue, "0,255,0"))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, c := range p.Variants[0].Value.Colors {
			if slices.Contains(c.Value.Serves, "accent") {
				got = append(got, c.Key)
			}
		}
		if !slices.Equal(got, []string{tc.want}) {
			t.Errorf("red %s blue %s: accent served by %v, want %s", tc.red, tc.blue, got, tc.want)
		}
	}
}
