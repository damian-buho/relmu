// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package editor

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
)

// zedSchema is the theme schema the file declares, checked 2026-12-10.
const zedSchema = "https://zed.dev/schema/themes/v0.2.0.json"

// zed is one Zed theme family file for `~/.config/zed/themes/`, every variant a theme in it.
func zed(t *palette.Theme) (map[string][]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "{\n  \"$schema\": %s,\n  \"name\": %s,\n  \"author\": %s,\n  \"themes\": [\n", Quote(zedSchema), Quote(t.Name), Quote(t.Author))
	views := Views(t)
	for i, v := range views {
		fmt.Fprintf(&b, "    {\n      \"name\": %s,\n      \"appearance\": %s,\n      \"style\": {\n", Quote(v.Title), Quote(v.Kind))
		for _, r := range table.Zed {
			fmt.Fprintf(&b, "        %s: %s,\n", Quote(r[0]), Quote(v.P.Hex(r[1])))
		}
		var player []string
		for _, r := range table.ZedPlayers {
			player = append(player, Quote(r[0])+": "+Quote(v.P.Hex(r[1])))
		}
		fmt.Fprintf(&b, "        \"players\": [{%s}],\n        \"syntax\": {\n", strings.Join(player, ", "))
		for j, r := range table.ZedSyntax {
			fmt.Fprintf(&b, "          %s: {\"color\": %s", Quote(r[0]), Quote(v.P.Hex(r[1])))
			switch Style(r[1]) {
			case "bold":
				b.WriteString(", \"font_weight\": 700")
			case "italic":
				b.WriteString(", \"font_style\": \"italic\"")
			}
			fmt.Fprintf(&b, "}%s\n", Comma(j, len(table.ZedSyntax)))
		}
		fmt.Fprintf(&b, "        }\n      }\n    }%s\n", Comma(i, len(views)))
		if v.P.Err != nil {
			return nil, fmt.Errorf("zed: %w", v.P.Err)
		}
	}
	b.WriteString("  ]\n}\n")
	return map[string][]byte{template.Slug(t.Name) + ".json": []byte(b.String())}, nil
}
