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
	msg  = "Details: %s"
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
		if got := Init(env(r.env)); got != r.want || Lang() != r.want {
			t.Errorf("Init(%v) = %s (Lang %s), want %s", r.env, got, Lang(), r.want)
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
	if got := Tf(msg, "x"); got != "Details: x" {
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
	if len(m.Messages) != 1 || m.Messages["ab"] != "cd" {
		t.Errorf("parsePO = %v, want only ab → cd", m.Messages)
	}
	for _, bad := range []string{"\"stray\"\n", "msgid \"a\nmsgstr \"b\"\n", "msgid \"x\"\nmsgstr[0 \"y\"\n", "msgid \"x\"\nmsgstr[-1] \"y\"\n", "msgid \"x\"\nmsgstr[z] \"y\"\n"} {
		if _, err := parsePO(openPO(t, bad)); err == nil {
			t.Errorf("parsePO(%q) accepted", bad)
		}
	}
}

// A plural entry keeps every msgstr[N] under its singular msgid; empty forms are left out with the entry.
func TestParsePO_Plural(t *testing.T) {
	m, err := parsePO(openPO(t, "msgid \"%d theme\"\nmsgid_plural \"%d themes\"\nmsgstr[0] \"%d tema\"\nmsgstr[1] \"%d temas\"\nmsgstr[2] \"%d temas\"\n\nmsgid \"%d note\"\nmsgid_plural \"%d notes\"\nmsgstr[0] \"\"\nmsgstr[1] \"\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(m.Plurals["%d theme"], "|"); got != "%d tema|%d temas|%d temas" {
		t.Errorf("plural forms = %q", got)
	}
	if _, ok := m.Plurals["%d note"]; ok {
		t.Errorf("an untranslated plural was kept: %v", m.Plurals)
	}
}

// Ukrainian picks one, few or many (CLDR), Spanish one or other, and English falls back the same way.
func TestPluralForm(t *testing.T) {
	uk := map[int]int{1: 0, 21: 0, 2: 1, 4: 1, 22: 1, 0: 2, 5: 2, 11: 2, 12: 2, 25: 2, 111: 2}
	for n, want := range uk {
		if got := pluralForm("uk", n); got != want {
			t.Errorf("uk %d = %d, want %d", n, got, want)
		}
	}
	for n, want := range map[int]int{1: 0, 0: 1, 2: 1, 21: 1} {
		if got := pluralForm("es", n); got != want {
			t.Errorf("es %d = %d, want %d", n, got, want)
		}
	}
}

// Tn translates a counted message through the active catalog's plural forms, else picks English one or many.
func TestTn(t *testing.T) {
	Init(env(map[string]string{lang: "uk_UA.UTF-8"}))
	one, many := "%d theme", "%d themes"
	for n, want := range map[int]string{1: "1 тема", 3: "3 теми", 5: "5 тем"} {
		if got := Tn(n, one, many); got != want {
			t.Errorf("uk Tn(%d) = %q, want %q", n, got, want)
		}
	}
	Init(env(map[string]string{}))
	if got := Tn(1, one, many); got != "1 theme" {
		t.Errorf("en Tn(1) = %q", got)
	}
	if got := Tn(2, one, many); got != "2 themes" {
		t.Errorf("en Tn(2) = %q", got)
	}
}
