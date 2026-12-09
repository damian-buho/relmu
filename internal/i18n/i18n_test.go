// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package i18n

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func env(kv map[string]string) func(string) string { return func(k string) string { return kv[k] } }

const (
	msg  = "Documentation: %s"
	lang = "LANG"
	esES = "es_ES.UTF-8"
)

func TestInit_PicksFirstUsableLanguage(t *testing.T) {
	rows := []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{}, "en"},
		{map[string]string{lang: "C.UTF-8"}, "en"},
		{map[string]string{lang: "POSIX"}, "en"},
		{map[string]string{lang: esES}, "es"},
		{map[string]string{"LC_ALL": "uk_UA.UTF-8", lang: esES}, "uk"},
		{map[string]string{"LANGUAGE": "fr:uk", lang: esES}, "uk"},
		{map[string]string{"LANGUAGE": "en_GB", lang: esES}, "en"},
		{map[string]string{"LC_MESSAGES": "xx_YY"}, "en"},
	}
	for _, r := range rows {
		if got := Init(env(r.env)); got != r.want {
			t.Errorf("Init(%v) = %s, want %s", r.env, got, r.want)
		}
	}
}

func TestT_TranslatesAndFallsBack(t *testing.T) {
	Init(env(map[string]string{lang: esES}))
	if got := T(msg); got == msg || !strings.Contains(got, "%s") {
		t.Errorf("es T(%q) = %q", msg, got)
	}
	if got := T("never in a catalog"); got != "never in a catalog" {
		t.Errorf("unknown msgid = %q", got)
	}
	Init(env(map[string]string{}))
	if got := Tf(msg, "x"); got != "Documentation: x" {
		t.Errorf("en Tf = %q", got)
	}
}

func TestLoad_UnknownLanguage(t *testing.T) {
	if _, err := Load("xx"); err == nil {
		t.Error("missing catalog loaded")
	}
}

func TestLanguages(t *testing.T) {
	if got := strings.Join(Languages(), ","); got != "es,uk" {
		t.Errorf("Languages() = %s", got)
	}
}

func openPO(t *testing.T, body string) fs.File {
	t.Helper()
	f, err := fstest.MapFS{"x.po": {Data: []byte(body)}}.Open("x.po")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestParsePO(t *testing.T) {
	m, err := parsePO(openPO(t, "# header\nmsgid \"\"\nmsgstr \"\"\n\"Language: es\\n\"\n\nmsgid \"a\"\n\"b\"\nmsgstr \"c\"\n\"d\"\n\nmsgid \"empty\"\nmsgstr \"\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 1 || m["ab"] != "cd" {
		t.Errorf("parsePO = %v, want only ab → cd", m)
	}
	for _, bad := range []string{"\"stray\"\n", "msgid \"a\nmsgstr \"b\"\n"} {
		if _, err := parsePO(openPO(t, bad)); err == nil {
			t.Errorf("parsePO(%q) accepted", bad)
		}
	}
}
