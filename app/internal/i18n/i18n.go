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

var active map[string]string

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
func Load(lang string) (map[string]string, error) {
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
	if s, ok := active[msgid]; ok {
		return s
	}
	return msgid
}

// Tf translates format, then formats it with a.
func Tf(format string, a ...any) string { return fmt.Sprintf(T(format), a...) }

func parsePO(r fs.File) (map[string]string, error) {
	out := map[string]string{}
	var id, str strings.Builder
	var cur *strings.Builder
	flush := func() {
		if id.Len() > 0 && str.Len() > 0 {
			out[id.String()] = str.String()
		}
		id.Reset()
		str.Reset()
		cur = nil
	}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		rest := line
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		case strings.HasPrefix(line, "msgid "):
			flush()
			cur, rest = &id, strings.TrimPrefix(line, "msgid ")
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
