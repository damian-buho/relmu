// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package i18n translates CLI messages from embedded gettext catalogs, English being the msgid.
package i18n

import (
	"bufio"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

//go:embed locale/*.po
var catalogs embed.FS

// Catalog is one language’s messages: singulars by msgid, plural forms by their singular msgid.
type Catalog struct {
	Messages map[string]string
	Plurals  map[string][]string
}

var active *Catalog

var current = "en"

// Lang is the language Init picked.
func Lang() string { return current }

// Init picks the catalog from the first of LANGUAGE, LC_ALL, LC_MESSAGES, LANG that names one; getenv is os.Getenv.
func Init(getenv func(string) string) string {
	active = nil
	current = pick(getenv)
	return current
}

func pick(getenv func(string) string) string {
	for _, key := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		for _, tag := range strings.Split(getenv(key), ":") {
			code := strings.ToLower(strings.SplitN(strings.SplitN(tag, ".", 2)[0], "_", 2)[0])
			if code == "" || code == "c" || code == "posix" {
				continue
			}
			if code == "en" {
				return "en"
			}
			if m, err := Load(code); err == nil {
				active = m
				return code
			}
		}
	}
	return "en"
}

// Load reads one embedded catalog, keyed by msgid; empty translations are left out.
func Load(lang string) (*Catalog, error) {
	f, err := catalogs.Open("locale/" + lang + ".po")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parsePO(f)
}

// Languages lists the embedded catalogs.
func Languages() []string {
	names, _ := fs.Glob(catalogs, "locale/*.po")
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = strings.TrimSuffix(strings.TrimPrefix(n, "locale/"), ".po")
	}
	return out
}

// T translates msgid into the active language, falling back to the English msgid.
func T(msgid string) string {
	if active != nil {
		if s, ok := active.Messages[msgid]; ok {
			return s
		}
	}
	return msgid
}

// Tf translates format, then formats it with a.
func Tf(format string, a ...any) string { return fmt.Sprintf(T(format), a...) }

// Tn translates a message counted by n: the catalog’s plural form of one when it has them, else one or many in English.
func Tn(n int, one, many string) string {
	if active != nil {
		if forms, ok := active.Plurals[one]; ok {
			if i := pluralForm(current, n); i < len(forms) && forms[i] != "" {
				return fmt.Sprintf(forms[i], n)
			}
		}
	}
	if n == 1 {
		return fmt.Sprintf(T(one), n)
	}
	return fmt.Sprintf(T(many), n)
}

// pluralForm picks the catalog form of n: Spanish is one/other, Ukrainian one/few/many (CLDR). A new language adds its rule.
func pluralForm(lang string, n int) int {
	if lang == "uk" {
		switch {
		case n%10 == 1 && n%100 != 11:
			return 0
		case n%10 >= 2 && n%10 <= 4 && (n%100 < 10 || n%100 >= 20):
			return 1
		}
		return 2
	}
	if n == 1 {
		return 0
	}
	return 1
}

func parsePO(r fs.File) (*Catalog, error) {
	out := &Catalog{Messages: map[string]string{}, Plurals: map[string][]string{}}
	var id, plural strings.Builder
	var str strings.Builder
	var forms []*strings.Builder
	var cur *strings.Builder
	var pluralSeen bool
	flush := func() {
		switch {
		case id.Len() == 0:
		case pluralSeen:
			translated := make([]string, len(forms))
			for i, b := range forms {
				translated[i] = b.String()
			}
			if strings.Join(translated, "") != "" {
				out.Plurals[id.String()] = translated
			}
		case str.Len() > 0:
			out.Messages[id.String()] = str.String()
		}
		id.Reset()
		plural.Reset()
		str.Reset()
		forms = nil
		cur = nil
		pluralSeen = false
	}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		rest := line
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "msgid_plural "):
			pluralSeen = true
			cur, rest = &plural, strings.TrimPrefix(line, "msgid_plural ")
		case strings.HasPrefix(line, "msgid "):
			flush()
			cur, rest = &id, strings.TrimPrefix(line, "msgid ")
		case strings.HasPrefix(line, "msgstr["):
			end := strings.IndexByte(line, ']')
			if end < 0 {
				return nil, fmt.Errorf("line %d: %q needs a ]", n, line)
			}
			i, err := strconv.Atoi(line[len("msgstr["):end])
			if err != nil || i < 0 {
				return nil, fmt.Errorf("line %d: bad plural index in %q", n, line)
			}
			for len(forms) <= i {
				forms = append(forms, &strings.Builder{})
			}
			cur, rest = forms[i], strings.TrimSpace(line[end+1:])
		case strings.HasPrefix(line, "msgstr "):
			cur, rest = &str, strings.TrimPrefix(line, "msgstr ")
		case cur == nil:
			return nil, fmt.Errorf("line %d: %q outside msgid or msgstr", n, line)
		}
		s, err := strconv.Unquote(rest)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		cur.WriteString(s)
	}
	flush()
	return out, sc.Err()
}
