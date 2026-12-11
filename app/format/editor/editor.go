// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package editor writes Neovim, Vim, Helix, Zed and Sublime Text colour schemes, mapping the vocabulary’s syntax roles onto each editor’s groups.
package editor

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/template"
)

//go:embed table.json
var tableJSON []byte

// table holds the font style per tag, the 16 ANSI tags, and each editor’s keys with the tags they answer, in file order.
var table = format.MustTable[struct {
	Styles         map[string]string
	ANSI           []string
	Vim            [][3]string
	Helix          [][3]string
	HelixUnderline [][2]string `json:"helix-underline"`
	Zed            [][2]string
	ZedPlayers     [][2]string `json:"zed-players"`
	ZedSyntax      [][2]string `json:"zed-syntax"`
	Sublime        [][2]string
}](tableJSON)

// Style is the font style a tag is drawn in (`bold`, `italic`), empty for regular.
func Style(tag string) string { return table.Styles[tag] }

// Quote quotes s as JSON without HTML escaping; Lua and TOML basic strings read it too.
func Quote(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

// View is one variant being written: its display title, file stem, kind and a picker over its tags.
type View struct {
	Title, Stem, Kind string
	P                 *format.Picker
	Roles             []vocabulary.Role
}

// Views prepares every variant of t, titled `<Name> <Variant>` and stemmed `<slug>-<variant slug>`.
func Views(t *palette.Theme) []View {
	var out []View
	for _, v := range t.Variants {
		title := strings.ReplaceAll(t.Name+" "+template.Title(v.Name), "\n", " ")
		out = append(out, View{Title: title, Stem: template.Slug(t.Name) + "-" + template.Slug(v.Name), Kind: v.Kind, P: &format.Picker{V: v}, Roles: t.Roles()})
	}
	return out
}

// Exporter is one editor’s scheme format.
type Exporter struct {
	name   string
	export func(t *palette.Theme) (map[string][]byte, error)
}

// Exporters lists every editor format.
func Exporters() []Exporter {
	return []Exporter{
		{helixName, PerVariant(helixName, helix)},
		{"neovim", PerVariant("neovim", neovim)},
		{"sublime", PerVariant("sublime", sublime)},
		{vimName, PerVariant(vimName, vim)},
		{zedName, zed},
	}
}

// Name is the format name.
func (e Exporter) Name() string { return e.name }

// Export renders the theme’s files.
func (e Exporter) Export(t *palette.Theme) (map[string][]byte, error) { return e.export(t) }

// PerVariant renders one file per variant; a picker error or two variants on one file name is an error.
func PerVariant(name string, render func(t *palette.Theme, v View) (string, string)) func(t *palette.Theme) (map[string][]byte, error) {
	return func(t *palette.Theme) (map[string][]byte, error) {
		files := map[string][]byte{}
		for _, v := range Views(t) {
			file, body := render(t, v)
			if v.P.Err != nil {
				return nil, fmt.Errorf("%s: %w", name, v.P.Err)
			}
			if _, dup := files[file]; dup {
				return nil, fmt.Errorf("%s: two variants write %s", name, file)
			}
			files[file] = []byte(body)
		}
		return files, nil
	}
}

// neovim is a Lua colorscheme for `colors/`: legacy groups, Tree-sitter captures, LSP semantic types and the terminal colours.
func neovim(_ *palette.Theme, v View) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "-- %s, written by relmu: `:colorscheme %s`.\nvim.cmd.highlight(\"clear\")\nvim.o.background = %s\nvim.g.colors_name = %s\nlocal hl = vim.api.nvim_set_hl\n", v.Title, v.Stem, Quote(v.Kind), Quote(v.Stem))
	set := func(group, fg, bg, style string) {
		var attrs []string
		if fg != "" {
			attrs = append(attrs, "fg = "+Quote(v.P.Hex(fg)))
		}
		if bg != "" {
			attrs = append(attrs, "bg = "+Quote(v.P.Hex(bg)))
		}
		if style != "" {
			attrs = append(attrs, style+" = true")
		}
		fmt.Fprintf(&b, "hl(0, %s, { %s })\n", Quote(group), strings.Join(attrs, ", "))
	}
	for _, r := range table.Vim {
		set(r[0], r[1], r[2], Style(r[1]))
	}
	for _, r := range v.Roles {
		for _, c := range r.TreeSitter {
			set(c, r.Name, "", Style(r.Name))
		}
	}
	for _, r := range v.Roles {
		for _, typ := range r.LSP {
			set("@lsp.type."+typ, r.Name, "", Style(r.Name))
		}
	}
	for i, tag := range table.ANSI {
		fmt.Fprintf(&b, "vim.g.terminal_color_%d = %s\n", i, Quote(v.P.Hex(tag)))
	}
	return v.Stem + ".lua", b.String()
}

// vim is a Vim script colorscheme for `colors/`, with GUI hex and the nearest xterm-256 index for cterm.
func vim(_ *palette.Theme, v View) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "\" %s, written by relmu: `:colorscheme %s`.\nhi clear\nif exists('syntax_on')\n  syntax reset\nendif\nset background=%s\nlet g:colors_name = '%s'\n", v.Title, v.Stem, v.Kind, v.Stem)
	for _, r := range table.Vim {
		fmt.Fprintf(&b, "hi %s", r[0])
		if r[1] != "" {
			fmt.Fprintf(&b, " guifg=%s ctermfg=%d", v.P.Hex(r[1]), template.ANSI256(v.P.Pick(r[1])))
		}
		if r[2] != "" {
			fmt.Fprintf(&b, " guibg=%s ctermbg=%d", v.P.Hex(r[2]), template.ANSI256(v.P.Pick(r[2])))
		}
		style := Style(r[1])
		if style == "" {
			style = "NONE"
		}
		fmt.Fprintf(&b, " gui=%s cterm=%s\n", style, style)
	}
	var ansi []string
	for _, tag := range table.ANSI {
		ansi = append(ansi, "'"+v.P.Hex(tag)+"'")
	}
	fmt.Fprintf(&b, "let g:terminal_ansi_colors = [%s]\n", strings.Join(ansi, ", "))
	return v.Stem + ".vim", b.String()
}

// helix is a Helix theme for `themes/`; a key with only a foreground is a bare colour string.
func helix(_ *palette.Theme, v View) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s, written by relmu: `:theme %s`.\n", v.Title, v.Stem)
	for _, r := range table.Helix {
		style := Style(r[1])
		if r[2] == "" && style == "" {
			fmt.Fprintf(&b, "%s = %s\n", Quote(r[0]), Quote(v.P.Hex(r[1])))
			continue
		}
		var attrs []string
		if r[1] != "" {
			attrs = append(attrs, "fg = "+Quote(v.P.Hex(r[1])))
		}
		if r[2] != "" {
			attrs = append(attrs, "bg = "+Quote(v.P.Hex(r[2])))
		}
		if style != "" {
			attrs = append(attrs, "modifiers = ["+Quote(style)+"]")
		}
		fmt.Fprintf(&b, "%s = { %s }\n", Quote(r[0]), strings.Join(attrs, ", "))
	}
	for _, r := range table.HelixUnderline {
		fmt.Fprintf(&b, "%s = { underline = { color = %s, style = \"curl\" } }\n", Quote(r[0]), Quote(v.P.Hex(r[1])))
	}
	return v.Stem + ".toml", b.String()
}

// sublime is a Sublime Text `.sublime-color-scheme`: globals, then one rule per syntax role over its TextMate scopes.
func sublime(t *palette.Theme, v View) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "{\n  \"name\": %s,\n", Quote(v.Title))
	if t.Author != "" {
		fmt.Fprintf(&b, "  \"author\": %s,\n", Quote(t.Author))
	}
	b.WriteString("  \"globals\": {\n")
	for i, r := range table.Sublime {
		fmt.Fprintf(&b, "    %s: %s%s\n", Quote(r[0]), Quote(v.P.Hex(r[1])), Comma(i, len(table.Sublime)))
	}
	b.WriteString("  },\n  \"rules\": [\n")
	rules := TextMateRoles(v.Roles)
	for i, r := range rules {
		fmt.Fprintf(&b, "    {\"name\": %s, \"scope\": %s, \"foreground\": %s", Quote(r.Name), Quote(strings.Join(r.TextMate, ", ")), Quote(v.P.Hex(r.Name)))
		if s := Style(r.Name); s != "" {
			fmt.Fprintf(&b, ", \"font_style\": %s", Quote(s))
		}
		fmt.Fprintf(&b, "}%s\n", Comma(i, len(rules)))
	}
	b.WriteString("  ]\n}\n")
	return v.Stem + ".sublime-color-scheme", b.String()
}

// TextMateRoles are the roles that name TextMate scopes, in vocabulary order.
func TextMateRoles(roles []vocabulary.Role) []vocabulary.Role {
	var out []vocabulary.Role
	for _, r := range roles {
		if len(r.TextMate) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// Comma separates JSON items: a comma after every item but the last.
func Comma(i, n int) string {
	if i < n-1 {
		return ","
	}
	return ""
}
