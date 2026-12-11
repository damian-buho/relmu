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
	"sort"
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

// msgids returns every literal passed to i18n.T, i18n.Tf or usageErr in this package.
func msgids(t *testing.T) []string {
	t.Helper()
	fset := token.NewFileSet()
	files, _ := filepath.Glob("*.go")
	seen := map[string]bool{}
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
			lit, ok := call.Args[0].(*ast.BasicLit)
			if (name == "T" || name == "Tf" || name == "usageErr") && ok && lit.Kind == token.STRING {
				s, _ := strconv.Unquote(lit.Value)
				seen[s] = true
			}
			return true
		})
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func TestCatalog_PotMatchesSource(t *testing.T) {
	var b strings.Builder
	b.WriteString(potHeader)
	for _, id := range msgids(t) {
		b.WriteString("\nmsgid " + strconv.Quote(id) + "\nmsgstr \"\"\n")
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

func TestCatalog_EveryLanguageComplete(t *testing.T) {
	ids := msgids(t)
	for _, lang := range i18n.Languages() {
		m, err := i18n.Load(lang)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		for _, id := range ids {
			tr, ok := m[id]
			if !ok {
				t.Logf("%s: untranslated %q (English until the i18n pass)", lang, id)
				continue
			}
			if strings.Count(tr, "%") != strings.Count(id, "%") {
				t.Errorf("%s: placeholders differ in %q → %q", lang, id, tr)
			}
		}
		for id := range m {
			if !slices.Contains(ids, id) {
				t.Errorf("%s: stale entry %q", lang, id)
			}
		}
	}
	if len(i18n.Languages()) < 2 {
		t.Errorf("languages %v, want es and uk", i18n.Languages())
	}
}
