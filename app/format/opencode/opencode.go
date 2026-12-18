// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package opencode writes an OpenCode theme (dark/light pairs, the V1 shape OpenCode 2.x loads), for ~/.config/opencode/themes/.
package opencode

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

// keys maps each OpenCode theme key to the tag that answers it, in file order.
var keys = table.Keys

// table holds the V1 keys in file order and the V2 token paths (or `$hue.<name>.<step>`) each tag is read from.
var table = format.MustTable[struct {
	Keys [][2]string
	V2   [][]string
}](tableJSON)

// Exporter is the OpenCode theme format.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "opencode" }

// Export renders one theme file holding the first dark and the first light variant, keyed by kind.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	var pickers []*format.Picker
	seen := map[string]bool{}
	for _, v := range t.Variants {
		if !seen[v.Kind] {
			seen[v.Kind] = true
			pickers = append(pickers, &format.Picker{V: v})
		}
	}
	var b strings.Builder
	b.WriteString("{\n  \"$schema\": \"https://opencode.ai/theme.json\",\n  \"theme\": {\n")
	for i, k := range keys {
		fmt.Fprintf(&b, "    %q: {\n", k[0])
		for j, p := range pickers {
			fmt.Fprintf(&b, "      %q: %q%s\n", p.V.Kind, p.Hex(k[1]), comma(j, len(pickers)))
		}
		fmt.Fprintf(&b, "    }%s\n", comma(i, len(keys)))
	}
	b.WriteString("  }\n}\n")
	for _, p := range pickers {
		if p.Err != nil {
			return nil, p.Err
		}
	}
	return map[string][]byte{template.Slug(t.Name) + ".json": []byte(b.String())}, nil
}

func comma(i, n int) string {
	if i < n-1 {
		return ","
	}
	return ""
}
