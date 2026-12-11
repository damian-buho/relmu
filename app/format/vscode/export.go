// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format/editor"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// Exporter writes one VS Code colour theme per variant; Cursor, Windsurf and VSCodium read the same file.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "vscode" }

// Export renders workbench colours from the table, TextMate tokenColors and semanticTokenColors from the vocabulary’s roles.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	return editor.PerVariant("vscode", render)(t)
}

// render is one `<stem>-color-theme.json`.
func render(_ *palette.Theme, v editor.View) (string, string) {
	q := editor.Quote
	var b strings.Builder
	fmt.Fprintf(&b, "{\n  \"$schema\": \"vscode://schemas/color-theme\",\n  \"name\": %s,\n  \"type\": %s,\n  \"semanticHighlighting\": true,\n  \"colors\": {\n", q(v.Title), q(v.Kind))
	for i, c := range colors {
		fmt.Fprintf(&b, "    %s: %s%s\n", q(c[0]), q(v.P.Hex(c[1])), editor.Comma(i, len(colors)))
	}
	b.WriteString("  },\n  \"tokenColors\": [\n")
	roles := editor.TextMateRoles(v.Roles)
	for i, r := range roles {
		var scopes []string
		for _, s := range r.TextMate {
			scopes = append(scopes, q(s))
		}
		fmt.Fprintf(&b, "    {\"name\": %s, \"scope\": [%s], \"settings\": {\"foreground\": %s", q(r.Name), strings.Join(scopes, ", "), q(v.P.Hex(r.Name)))
		if s := editor.Style(r.Name); s != "" {
			fmt.Fprintf(&b, ", \"fontStyle\": %s", q(s))
		}
		fmt.Fprintf(&b, "}}%s\n", editor.Comma(i, len(roles)))
	}
	b.WriteString("  ],\n  \"semanticTokenColors\": {\n")
	var semantic []string
	for _, r := range v.Roles {
		for _, typ := range r.LSP {
			value := q(v.P.Hex(r.Name))
			if s := editor.Style(r.Name); s != "" {
				value = fmt.Sprintf("{\"foreground\": %s, %s: true}", value, q(s))
			}
			semantic = append(semantic, fmt.Sprintf("    %s: %s", q(typ), value))
		}
	}
	b.WriteString(strings.Join(semantic, ",\n"))
	b.WriteString("\n  }\n}\n")
	return v.Stem + "-color-theme.json", b.String()
}
