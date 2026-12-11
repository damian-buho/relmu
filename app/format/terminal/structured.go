// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// warp is a Warp theme file per variant, for Warp’s `themes` directory.
var warp = syntax{
	name: "warp",
	exts: []string{".yaml", ".yml"},
	write: func(d doc) (map[string][]byte, error) {
		return perVariant(d, false, ".yaml", func(v variant) string {
			var b strings.Builder
			details := "darker"
			if v.Kind == palette.KindLight {
				details = "lighter"
			}
			fmt.Fprintf(&b, "name: %s\ndetails: %s\n", jsonString(v.Title), details)
			var prev []string
			for _, e := range v.Entries {
				segs := strings.Split(e.Path, ".")
				same := 0
				for same < len(prev)-1 && same < len(segs)-1 && prev[same] == segs[same] {
					same++
				}
				for i := same; i < len(segs)-1; i++ {
					fmt.Fprintf(&b, "%s%s:\n", strings.Repeat("  ", i), segs[i])
				}
				fmt.Fprintf(&b, "%s%s: '%s'\n", strings.Repeat("  ", len(segs)-1), segs[len(segs)-1], e.Hex)
				prev = segs
			}
			return b.String()
		})
	},
	read: func(data []byte) (meta, []raw, error) {
		flat, err := readYAML(data)
		if err != nil {
			return meta{}, nil, err
		}
		kind := map[string]string{"darker": palette.KindDark, "lighter": palette.KindLight}[flat["details"]]
		return meta{Name: flat["name"]}, []raw{{Kind: kind, Values: flat}}, nil
	},
	sniff: func(data []byte) bool {
		flat, err := readYAML(data)
		return err == nil && flat["terminal_colors.normal.black"] != ""
	},
}

// windowsTerminal is a Windows Terminal JSON fragment holding every variant under `schemes`.
var windowsTerminal = syntax{
	name: "windows-terminal",
	exts: []string{".json"},
	write: func(d doc) (map[string][]byte, error) {
		var b strings.Builder
		b.WriteString("{\n  \"schemes\": [\n")
		for i, v := range d.Variants {
			fmt.Fprintf(&b, "    {\n      \"name\": %s", jsonString(v.Title))
			for _, e := range v.Entries {
				fmt.Fprintf(&b, ",\n      %q: %q", e.Path, e.Hex)
			}
			b.WriteString("\n    }")
			if i < len(d.Variants)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString("  ]\n}\n")
		return map[string][]byte{d.Slug + ".json": []byte(b.String())}, nil
	},
	read: func(data []byte) (meta, []raw, error) {
		schemes, err := wtSchemes(data)
		if err != nil {
			return meta{}, nil, err
		}
		var name string
		var out []raw
		for _, s := range schemes {
			flat := map[string]string{}
			flatten("", s, flat)
			if name == "" {
				name = flat["name"]
			}
			out = append(out, raw{Name: flat["name"], Values: flat})
		}
		return meta{Name: name}, out, nil
	},
	sniff: func(data []byte) bool {
		schemes, err := wtSchemes(data)
		return err == nil && len(schemes) > 0
	},
}

// wtSchemes reads the `schemes` of a fragment or settings.json (JSON with comments), or one bare scheme object.
func wtSchemes(data []byte) ([]map[string]any, error) {
	var doc struct {
		Schemes []map[string]any `json:"schemes"`
	}
	if err := json.Unmarshal(format.StripJSONC(data), &doc); err != nil {
		return nil, err
	}
	if doc.Schemes != nil {
		return doc.Schemes, nil
	}
	var one map[string]any
	if err := json.Unmarshal(format.StripJSONC(data), &one); err != nil {
		return nil, err
	}
	if _, ok := one["brightPurple"]; ok {
		return []map[string]any{one}, nil
	}
	return nil, nil
}

// readYAML decodes a YAML mapping into dotted key paths.
func readYAML(data []byte) (map[string]string, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	flat := map[string]string{}
	flatten("", doc, flat)
	return flat, nil
}

// jsonString quotes s as JSON, which YAML reads as a double-quoted scalar too.
func jsonString(s string) string {
	q, _ := json.Marshal(s)
	return string(q)
}
