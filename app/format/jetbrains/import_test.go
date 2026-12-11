// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import (
	"bytes"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// palette-lab’s schemes survive import → export byte for byte.
func TestImport_RoundTrip(t *testing.T) {
	for _, name := range []string{"Deus Dark", "Deus Light"} {
		in := importtest.Fixture(t, "palette-lab/dist", name+".icls")
		p, err := Importer{}.Import(in)
		if err != nil {
			t.Fatal(err)
		}
		if p.Name != "Deus" {
			t.Errorf("name %q", p.Name)
		}
		files, err := Exporter{}.Export(importtest.Resolve(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if out := files[name+".icls"]; !bytes.Equal(out, in) {
			t.Errorf("%s: round trip differs:\n%s", name, out)
		}
	}
}

// A user scheme holding one override takes the rest from the dark parent, then the light one; baseAttributes and short hex resolve.
func TestImport_Parents(t *testing.T) {
	icls := `<scheme name="Mine" version="142" parent_scheme="_@user_` + table.Parents[palette.KindDark] + `">
  <colors><option name="CARET_COLOR" value="ff" /></colors>
  <attributes>
    <option name="TEXT"><value><option name="FOREGROUND" value="0" /><option name="BACKGROUND" value="fffffe" /></value></option>
    <option name="DEFAULT_STRING" baseAttributes="DEFAULT_KEYWORD" />
  </attributes>
</scheme>`
	p, err := Importer{}.Import([]byte(icls))
	if err != nil {
		t.Fatal(err)
	}
	if p.Variants[0].Key != palette.KindDark {
		t.Errorf("kind %s, want dark from the dark parent", p.Variants[0].Key)
	}
	importtest.Expect(t, importtest.Resolve(t, p), palette.KindDark, map[string]string{
		"cursor": "#0000ff", "fg": "#000000", "bg": "#fffffe", "keyword": "#cc7832", "string": "#cc7832",
	})
}

func TestImport_Errors(t *testing.T) {
	if (Importer{}).Name() != (Exporter{}).Name() || (Importer{}).Extensions()[0] != ".icls" {
		t.Error("name or suffix")
	}
	for _, tc := range []struct{ in, want string }{
		{`<scheme name="x"><colors><option name="CARET_COLOR" value="1234567" /></colors></scheme>`, "not a 6-digit"},
		{`<scheme name="x"><colors><option name="CARET_COLOR" value="zz" /></colors></scheme>`, "CARET_COLOR"},
		{`<scheme name="x">`, "EOF"},
		{`<scheme name="x" parent_scheme="Nope"></scheme>`, "no colour for bg"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
}
