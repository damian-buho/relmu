// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// alacritty is an Alacritty 0.13+ TOML colour file per variant, for `general.import`.
var alacritty = syntax{
	name: "alacritty",
	exts: []string{".toml"},
	write: func(d doc) (map[string][]byte, error) {
		return perVariant(d, false, ".toml", func(v variant) string {
			var b strings.Builder
			writeTOML(&b, v.Entries)
			return b.String()
		})
	},
	read: func(data []byte) (meta, []raw, error) {
		flat, err := readTOML(data)
		return meta{}, []raw{{Values: flat}}, err
	},
	sniff: func(data []byte) bool { return tomlHas(data, "colors.primary.", "colors.normal.") },
}

// wezterm is a WezTerm colour scheme file per variant, for `~/.config/wezterm/colors`.
var wezterm = syntax{
	name: "wezterm",
	exts: []string{".toml"},
	write: func(d doc) (map[string][]byte, error) {
		return perVariant(d, false, ".toml", func(v variant) string {
			var b strings.Builder
			writeTOML(&b, v.Entries)
			b.WriteString("\n[metadata]\n")
			if d.Author != "" {
				fmt.Fprintf(&b, "author = %s\n", strconv.Quote(d.Author))
			}
			fmt.Fprintf(&b, "name = %s\n", strconv.Quote(v.Title))
			return b.String()
		})
	},
	read: func(data []byte) (meta, []raw, error) {
		flat, err := readTOML(data)
		return meta{Name: flat["metadata.name"], Author: flat["metadata.author"]}, []raw{{Values: flat}}, err
	},
	sniff: func(data []byte) bool { return tomlHas(data, "colors.ansi.", "colors.background", "metadata.name") },
}

// writeTOML renders entries as tables in first-seen order; a numeric last path segment collects into an array.
func writeTOML(b *strings.Builder, entries []entry) {
	type item struct {
		key   string
		vals  []string
		array bool
	}
	var tables []string
	items := map[string][]*item{}
	for _, e := range entries {
		segs := strings.Split(e.Path, ".")
		array := false
		if _, err := strconv.Atoi(segs[len(segs)-1]); err == nil {
			segs, array = segs[:len(segs)-1], true
		}
		tbl, key := strings.Join(segs[:len(segs)-1], "."), segs[len(segs)-1]
		list, seen := items[tbl]
		if !seen {
			tables = append(tables, tbl)
		}
		if n := len(list); array && n > 0 && list[n-1].key == key {
			list[n-1].vals = append(list[n-1].vals, strconv.Quote(e.Hex))
			continue
		}
		items[tbl] = append(list, &item{key, []string{strconv.Quote(e.Hex)}, array})
	}
	for i, tbl := range tables {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(b, "[%s]\n", tbl)
		for _, it := range items[tbl] {
			if it.array {
				fmt.Fprintf(b, "%s = [%s]\n", it.key, strings.Join(it.vals, ", "))
			} else {
				fmt.Fprintf(b, "%s = %s\n", it.key, it.vals[0])
			}
		}
	}
}

// readTOML decodes a TOML document into dotted key paths.
func readTOML(data []byte) (map[string]string, error) {
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	flat := map[string]string{}
	flatten("", doc, flat)
	return flat, nil
}

// tomlHas is true when the TOML document has a key path starting with any prefix.
func tomlHas(data []byte, prefixes ...string) bool {
	flat, err := readTOML(data)
	if err != nil {
		return false
	}
	for k := range flat {
		for _, p := range prefixes {
			if strings.HasPrefix(k, p) {
				return true
			}
		}
	}
	return false
}
