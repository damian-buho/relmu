// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package editor

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"kiota.ch/damian-buho/relmu/app/internal/labtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// helixF is the Helix format name.
const helixF = "helix"

var update = flag.Bool("update", false, "rewrite testdata/editor from the exporters")

// golden is testdata/editor/<format>, found from this file.
func golden(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "editor", name)
}

// exportAll runs every editor format on Deus under the embedded vocabulary.
func exportAll(t *testing.T) map[string]map[string][]byte {
	t.Helper()
	theme := labtest.EmbeddedTheme(t)
	out := map[string]map[string][]byte{}
	for _, e := range Exporters() {
		files, err := e.Export(theme)
		if err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		out[e.Name()] = files
	}
	return out
}

// Deus under the embedded vocabulary, every format, file for file.
func TestExport_Deus(t *testing.T) {
	for name, files := range exportAll(t) {
		dir := golden(name)
		if *update {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			for file, data := range files {
				if err := os.WriteFile(filepath.Join(dir, file), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		for file, got := range files {
			want, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s/%s differs (%v); rerun with -update and review the diff", name, file, err)
			}
		}
	}
}

// Zed and Sublime files are JSON, Helix files TOML, and every file is named as its editor loads it.
func TestExport_Parses(t *testing.T) {
	suffix := map[string]string{helixF: ".toml", "neovim": ".lua", "sublime": ".sublime-color-scheme", "vim": ".vim", "zed": ".json"}
	for name, files := range exportAll(t) {
		for file, data := range files {
			if !strings.HasSuffix(file, suffix[name]) {
				t.Errorf("%s: file %s", name, file)
			}
			var v any
			var err error
			switch filepath.Ext(file) {
			case ".json", ".sublime-color-scheme":
				err = json.Unmarshal(data, &v)
			case ".toml":
				err = toml.Unmarshal(data, &v)
			}
			if err != nil {
				t.Errorf("%s/%s: %v", name, file, err)
			}
		}
	}
}

// Every Tree-sitter capture and LSP type of every role gets a Neovim group, and the colours follow the variant.
func TestNeovim_EveryRoleGroup(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	files, err := PerVariant("neovim", neovim)(theme)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range theme.Variants {
		lua := string(files["deus-"+v.Name+".lua"])
		for _, r := range theme.Roles() {
			c, err := v.Pick(r.Name)
			if err != nil {
				t.Fatal(err)
			}
			for _, g := range append(slices.Clone(r.TreeSitter), lsp(r.LSP)...) {
				if !strings.Contains(lua, `hl(0, "`+g+`", { fg = "`+c.Hex()+`"`) {
					t.Errorf("%s: no %s in %s", v.Name, g, r.Name)
				}
			}
		}
	}
}

// lsp prefixes LSP semantic types as Neovim names their groups.
func lsp(types []string) []string {
	var out []string
	for _, typ := range types {
		out = append(out, "@lsp.type."+typ)
	}
	return out
}

// Font styles: keywords bold, comments italic, a role without a style regular, in every syntax.
func TestStyles(t *testing.T) {
	if Style("keyword") != "bold" || Style("comment") != "italic" || Style("string") != "" {
		t.Error(table.Styles)
	}
	all := exportAll(t)
	for name, want := range map[string]string{
		"neovim":  `hl(0, "Keyword", { fg = "`,
		"vim":     "hi Comment guifg=",
		helixF:    `"keyword" = { fg = "`,
		"sublime": `{"name": "keyword", "scope": "keyword, storage.type", "foreground": "`,
		"zed":     `"keyword": {"color": "`,
	} {
		var body string
		for _, data := range all[name] {
			body = string(data)
			break
		}
		if !strings.Contains(body, want) {
			t.Errorf("%s: no %q", name, want)
		}
	}
	vim := string(all["vim"]["deus-dark.vim"])
	if !strings.Contains(vim, "gui=italic cterm=italic\nhi SpecialComment") || !strings.Contains(vim, "hi Normal guifg=") || !strings.Contains(vim, "gui=NONE cterm=NONE\n") {
		t.Error("vim styles")
	}
}

// Quote keeps <, > and & as they are and escapes quotes and newlines.
func TestQuote(t *testing.T) {
	for in, want := range map[string]string{`a<b>&c`: `"a<b>&c"`, `say "hi"`: `"say \"hi\""`, "a\nb": `"a\nb"`, "": `""`} {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %s, want %s", in, got, want)
		}
	}
}

// A comma after every item but the last: n-2 has one, n-1 none.
func TestComma(t *testing.T) {
	if Comma(1, 3) != "," || Comma(2, 3) != "" || Comma(0, 1) != "" {
		t.Error("Comma")
	}
}

// Two variants slugging to one name collide; a tag nothing answers is an error naming the editor.
func TestPerVariant_Errors(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	same := func(_ *palette.Theme, _ View) (string, string) { return "one.lua", "" }
	if _, err := PerVariant("neovim", same)(theme); err == nil || !strings.Contains(err.Error(), "two variants write one.lua") {
		t.Errorf("collision: %v", err)
	}
	missing := func(_ *palette.Theme, v View) (string, string) { return v.Stem, v.P.Hex("no-such-tag") }
	if _, err := PerVariant(helixF, missing)(theme); err == nil || !strings.HasPrefix(err.Error(), "helix: ") {
		t.Errorf("missing tag: %v", err)
	}
}

// A newline in the theme name stays out of the one-line file comment.
func TestViews_TitleOneLine(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	theme.Name = "Deus\nTwo"
	for _, v := range Views(theme) {
		if strings.Contains(v.Title, "\n") || !strings.HasPrefix(v.Stem, "deustwo-") {
			t.Errorf("%q %q", v.Title, v.Stem)
		}
	}
}
