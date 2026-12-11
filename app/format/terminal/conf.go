// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/app/palette"
)

// kitty is a kitty theme file per variant with kitty-themes `## name:` metadata, for `include` or `kitten themes`.
var kitty = syntax{
	name: "kitty",
	exts: []string{".conf"},
	write: func(d doc) (map[string][]byte, error) {
		return perVariant(d, false, ".conf", func(v variant) string {
			var b strings.Builder
			fmt.Fprintf(&b, "## name: %s\n", v.Title)
			if d.Author != "" {
				fmt.Fprintf(&b, "## author: %s\n", d.Author)
			}
			if d.Description != "" {
				fmt.Fprintf(&b, "## blurb: %s\n", d.Description)
			}
			b.WriteByte('\n')
			for _, e := range v.Entries {
				fmt.Fprintf(&b, "%s %s\n", e.Path, e.Hex)
			}
			return b.String()
		})
	},
	read: func(data []byte) (meta, []raw, error) {
		var m meta
		values, err := lines(data, func(line string) (string, string, bool) {
			k, v, _ := strings.Cut(strings.Join(strings.Fields(line), " "), " ")
			return k, v, true
		}, func(text string) {
			for prefix, field := range map[string]*string{"## name:": &m.Name, "## author:": &m.Author, "## blurb:": &m.Description} {
				if v, ok := strings.CutPrefix(text, prefix); ok {
					*field = strings.TrimSpace(v)
				}
			}
		})
		return m, []raw{{Values: values}}, err
	},
}

// ghostty is a Ghostty theme file per variant, named by title for `theme = light:…,dark:…`; it has no suffix.
var ghostty = syntax{
	name: "ghostty",
	write: func(d doc) (map[string][]byte, error) {
		return perVariant(d, true, "", func(v variant) string {
			var b strings.Builder
			for _, e := range v.Entries {
				if n, ok := strings.CutPrefix(e.Path, "palette."); ok {
					fmt.Fprintf(&b, "palette = %s=%s\n", n, e.Hex)
				} else {
					fmt.Fprintf(&b, "%s = %s\n", e.Path, e.Hex)
				}
			}
			return b.String()
		})
	},
	read: func(data []byte) (meta, []raw, error) {
		values, err := lines(data, func(line string) (string, string, bool) {
			k, v, ok := equals(line)
			if strings.TrimSpace(k) != "palette" {
				return k, v, ok
			}
			n, c, ok := strings.Cut(strings.TrimSpace(v), "=")
			i, err := strconv.ParseInt(strings.TrimSpace(n), 0, 16)
			return "palette." + strconv.FormatInt(i, 10), c, ok && err == nil
		}, nil)
		return meta{}, []raw{{Values: values}}, err
	},
}

// foot is a foot 1.22+ include file holding `[colors-dark]` and `[colors-light]`, the first variant of each kind.
var foot = syntax{
	name: "foot",
	exts: []string{".ini"},
	write: func(d doc) (map[string][]byte, error) {
		vs := byKind(d)
		var b strings.Builder
		if vs[0].Kind == palette.KindLight {
			b.WriteString("initial-color-theme=light\n\n")
		}
		for i, v := range vs {
			if i > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "[colors-%s]\n", v.Kind)
			for _, e := range v.Entries {
				switch e.Path {
				case "cursor.0":
				case "cursor.1":
					text := v.hex("cursor.0")
					if text == "" {
						text = v.hex("background")
					}
					fmt.Fprintf(&b, "cursor=%s %s\n", text[1:], e.Hex[1:])
				default:
					fmt.Fprintf(&b, "%s=%s\n", e.Path, e.Hex[1:])
				}
			}
		}
		return map[string][]byte{d.Slug + ".ini": []byte(b.String())}, nil
	},
	read: readFoot,
}

// readFoot reads `[colors-dark]`, `[colors-light]` and the older `[colors]` (dark); other sections are skipped.
func readFoot(data []byte) (meta, []raw, error) {
	kinds := map[string]string{"colors": palette.KindDark, "colors-dark": palette.KindDark, "colors-light": palette.KindLight}
	found := map[string]map[string]string{}
	var cur map[string]string
	for n, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, " #"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]"):
			cur = nil
			if kind, ok := kinds[line[1:len(line)-1]]; ok {
				if found[kind] == nil {
					found[kind] = map[string]string{}
				}
				cur = found[kind]
			}
		default:
			k, v, ok := equals(line)
			if !ok {
				return meta{}, nil, fmt.Errorf("line %d: %q is not key=value", n+1, line)
			}
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			if cur == nil {
				continue
			}
			if k == "cursor" {
				f := strings.Fields(v)
				if len(f) != 2 {
					return meta{}, nil, fmt.Errorf("line %d: cursor needs a text and a cursor colour, got %q", n+1, v)
				}
				cur["cursor.0"], cur["cursor.1"] = f[0], f[1]
				continue
			}
			cur[k] = v
		}
	}
	var out []raw
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		if found[kind] != nil {
			out = append(out, raw{Kind: kind, Values: found[kind]})
		}
	}
	return meta{}, out, nil
}
