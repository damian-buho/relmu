// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
)

var update = flag.Bool("update", false, "rewrite internal/i18n/locale/relmu.pot from the source")

const potPath = "../../internal/i18n/locale/relmu.pot"

const potHeader = `# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT OR Apache-2.0
msgid ""
msgstr ""
"Content-Type: text/plain; charset=UTF-8\n"
`

// catalogEntry is one catalog message: a singular, or the singular and plural English forms of a counted one.
type catalogEntry struct {
	msgid  string
	plural string
}

// literal is a string literal’s value, or "" for anything else.
func literal(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, _ := strconv.Unquote(lit.Value)
	return s
}

// entries returns every literal passed to i18n.T, i18n.Tf, usageErr or count in this package, count’s two forms as a plural.
func entries(t *testing.T) []catalogEntry {
	t.Helper()
	fset := token.NewFileSet()
	files, _ := filepath.Glob("*.go")
	seen := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			name := ""
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			case *ast.Ident:
				name = fn.Name
			}
			switch {
			case name == "count" && len(call.Args) == 3:
				if one, many := literal(call.Args[1]), literal(call.Args[2]); one != "" && many != "" {
					seen[one] = many
				}
			case name == "T" || name == "Tf" || name == "usageErr":
				if s := literal(call.Args[0]); s != "" {
					seen[s] = ""
				}
			}
			return true
		})
	}
	out := make([]catalogEntry, 0, len(seen))
	for id, plural := range seen {
		out = append(out, catalogEntry{id, plural})
	}
	slices.SortFunc(out, func(x, y catalogEntry) int { return strings.Compare(x.msgid, y.msgid) })
	return out
}

func TestCatalog_PotMatchesSource(t *testing.T) {
	var b strings.Builder
	b.WriteString(potHeader)
	for _, e := range entries(t) {
		b.WriteString("\nmsgid " + strconv.Quote(e.msgid) + "\n")
		if e.plural == "" {
			b.WriteString("msgstr \"\"\n")
			continue
		}
		b.WriteString("msgid_plural " + strconv.Quote(e.plural) + "\nmsgstr[0] \"\"\nmsgstr[1] \"\"\n")
	}
	if *update {
		if err := os.WriteFile(potPath, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(potPath)
	if err != nil || string(got) != b.String() {
		t.Fatalf("relmu.pot is stale; run go test ./cmd/relmu -run TestCatalog_PotMatchesSource -update (%v)", err)
	}
}

// forms is how many plural forms a language’s catalog holds: Spanish has one/other, Ukrainian one/few/many (CLDR).
func forms(lang string) int {
	if lang == "uk" {
		return 3
	}
	return 2
}

func checkPlaceholders(t *testing.T, lang, id, source, tr string) {
	t.Helper()
	if strings.Count(tr, "%") != strings.Count(source, "%") {
		t.Errorf("%s: placeholders differ in %q → %q", lang, id, tr)
	}
}

func TestCatalog_EveryLanguageComplete(t *testing.T) {
	es := entries(t)
	for _, lang := range i18n.Languages() {
		m, err := i18n.Load(lang)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		for _, e := range es {
			if e.plural == "" {
				tr, ok := m.Messages[e.msgid]
				if !ok {
					t.Errorf("%s: untranslated %q", lang, e.msgid)
					continue
				}
				checkPlaceholders(t, lang, e.msgid, e.msgid, tr)
				continue
			}
			found, ok := m.Plurals[e.msgid]
			if !ok {
				t.Errorf("%s: untranslated plural %q", lang, e.msgid)
				continue
			}
			if len(found) != forms(lang) {
				t.Errorf("%s: %q has %d plural forms, want %d", lang, e.msgid, len(found), forms(lang))
			}
			for i, tr := range found {
				src := e.plural
				if i == 0 {
					src = e.msgid
				}
				if tr == "" {
					t.Errorf("%s: %q form %d is empty", lang, e.msgid, i)
					continue
				}
				checkPlaceholders(t, lang, e.msgid, src, tr)
			}
		}
		for id := range m.Messages {
			if !slices.ContainsFunc(es, func(e catalogEntry) bool { return e.msgid == id && e.plural == "" }) {
				t.Errorf("%s: stale catalogEntry %q", lang, id)
			}
		}
		for id := range m.Plurals {
			if !slices.ContainsFunc(es, func(e catalogEntry) bool { return e.msgid == id && e.plural != "" }) {
				t.Errorf("%s: stale plural %q", lang, id)
			}
		}
	}
	if len(i18n.Languages()) < 2 {
		t.Errorf("languages %v, want es and uk", i18n.Languages())
	}
}
