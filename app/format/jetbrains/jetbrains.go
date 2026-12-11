// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package jetbrains writes JetBrains editor schemes (`.icls`), one per variant, for Settings → Editor → Color Scheme → Import Scheme.
package jetbrains

import (
	_ "embed"
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
)

//go:embed table.json
var tableJSON []byte

// table holds the parent scheme per kind, colour options, attributes (fg, bg, font type) and effect underlines, in file order.
var table = format.MustTable[struct {
	Parents    map[string]string
	Colors     [][2]string
	Attributes [][4]string
	Effects    [][2]string
}](tableJSON)

// Exporter is the JetBrains `.icls` format.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "jetbrains" }

// Export renders one scheme per variant, inheriting the parent scheme the table names for its kind.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		hx := func(tag string) string { return p.Hex(tag)[1:] }
		name := t.Name + " " + template.Title(v.Name)
		parent := table.Parents[v.Kind]
		var b strings.Builder
		fmt.Fprintf(&b, "<scheme name=%s version=\"142\" parent_scheme=\"%s\">\n  <colors>\n", quoteAttr(name), parent)
		for _, c := range table.Colors {
			fmt.Fprintf(&b, "    <option name=\"%s\" value=\"%s\" />\n", c[0], hx(c[1]))
		}
		b.WriteString("  </colors>\n  <attributes>\n")
		for _, a := range table.Attributes {
			fmt.Fprintf(&b, "    <option name=\"%s\">\n      <value>\n", a[0])
			if a[1] != "" {
				fmt.Fprintf(&b, "        <option name=\"FOREGROUND\" value=\"%s\" />\n", hx(a[1]))
			}
			if a[2] != "" {
				fmt.Fprintf(&b, "        <option name=\"BACKGROUND\" value=\"%s\" />\n", hx(a[2]))
			}
			if a[3] != "0" {
				fmt.Fprintf(&b, "        <option name=\"FONT_TYPE\" value=\"%s\" />\n", a[3])
			}
			b.WriteString("      </value>\n    </option>\n")
		}
		for _, e := range table.Effects {
			fmt.Fprintf(&b, "    <option name=\"%s\">\n      <value>\n        <option name=\"EFFECT_COLOR\" value=\"%s\" />\n        <option name=\"EFFECT_TYPE\" value=\"2\" />\n      </value>\n    </option>\n", e[0], hx(e[1]))
		}
		b.WriteString("  </attributes>\n</scheme>\n")
		if p.Err != nil {
			return nil, p.Err
		}
		files[name+".icls"] = []byte(b.String())
	}
	return files, nil
}

// quoteAttr quotes an XML attribute value as Python’s xml.sax.saxutils.quoteattr does.
func quoteAttr(s string) string {
	s = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\n", "&#10;", "\r", "&#13;", "\t", "&#9;").Replace(s)
	switch {
	case !strings.Contains(s, `"`):
		return `"` + s + `"`
	case !strings.Contains(s, "'"):
		return "'" + s + "'"
	}
	return `"` + strings.ReplaceAll(s, `"`, "&quot;") + `"`
}
