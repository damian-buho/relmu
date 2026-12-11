// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package terminal reads and writes Alacritty, foot, Ghostty, kitty, Warp, WezTerm and Windows Terminal schemes from one tag table each.
package terminal

import (
	"cmp"
	_ "embed"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

//go:embed table.json
var tableJSON []byte

// table maps each terminal’s key paths to the tag they answer, in file order; a third field `optional` writes the key only when the variant serves the tag, `import` never writes it.
var table = format.MustTable[map[string][][]string](tableJSON)

// keywords are values terminals accept where a colour goes but that name none; import skips them.
var keywords = map[string]bool{
	"none": true, "background": true, "foreground": true, "cellforeground": true, "cellbackground": true,
	"cell-foreground": true, "cell-background": true,
}

// entry is one key path of a file and the hex colour written there.
type entry struct {
	Path, Hex string
}

// variant is one scheme to write: its display title, file stem, kind and entries in table order.
type variant struct {
	Title, Stem, Kind string
	Entries           []entry
}

// hex is the colour at path, empty when the variant left an optional key out.
func (v variant) hex(path string) string {
	for _, e := range v.Entries {
		if e.Path == path {
			return e.Hex
		}
	}
	return ""
}

// doc is what a writer renders: the theme’s metadata and its variants.
type doc struct {
	Name, Slug, Author, Description string
	Variants                        []variant
}

// meta is the theme metadata a file holds; terminals without a field leave it empty.
type meta struct {
	Name, Author, Description string
}

// raw is one scheme a reader found: its kind when the file says it, and colour text by key path.
type raw struct {
	Kind   string
	Name   string
	Values map[string]string
}

// syntax is what differs between terminals.
type syntax struct {
	name  string
	exts  []string
	write func(d doc) (map[string][]byte, error)
	read  func(data []byte) (meta, []raw, error)
	sniff func(data []byte) bool
}

// Format is one terminal’s scheme format, both exporter and importer.
type Format struct {
	s   syntax
	Log *slog.Logger
}

// Formats lists every terminal format, log receiving import diagnostics.
func Formats(log *slog.Logger) []Format {
	var out []Format
	for _, s := range []syntax{alacritty, foot, ghostty, kitty, warp, wezterm, windowsTerminal} {
		if _, ok := table[s.name]; !ok {
			panic("terminal table has no " + s.name)
		}
		out = append(out, Format{s: s, Log: log})
	}
	return out
}

// Name is the format name.
func (f Format) Name() string { return f.s.name }

// Extensions are the file suffixes the terminal uses; Ghostty themes have none, so they import with --from.
func (f Format) Extensions() []string { return f.s.exts }

// Sniff tells this terminal’s files from others sharing the suffix.
func (f Format) Sniff(data []byte) bool { return f.s.sniff == nil || f.s.sniff(data) }

// Export picks every table tag of every variant; an optional key is left out unless the variant serves its tag.
func (f Format) Export(t *palette.Theme) (map[string][]byte, error) {
	d := doc{Name: t.Name, Slug: template.Slug(t.Name), Author: t.Author, Description: t.Description}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		out := variant{Title: t.Name + " " + template.Title(v.Name), Stem: d.Slug + "-" + template.Slug(v.Name), Kind: v.Kind}
		for _, row := range table[f.s.name] {
			if len(row) > 2 && (row[2] == "import" || !v.Serves(row[1])) {
				continue
			}
			out.Entries = append(out.Entries, entry{row[0], p.Hex(row[1])})
		}
		if p.Err != nil {
			return nil, fmt.Errorf("%s: %w", f.s.name, p.Err)
		}
		d.Variants = append(d.Variants, out)
	}
	return f.s.write(d)
}

// Import reads every scheme of the file; a key path claims its tag unless an earlier one did, and keywords are skipped.
func (f Format) Import(data []byte) (*palette.Palette, error) {
	log := f.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	m, raws, err := f.s.read(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.s.name, err)
	}
	var schemes []format.Scheme
	for _, r := range raws {
		s := format.Scheme{Name: r.Name, Kind: r.Kind}
		claimed := map[string]bool{}
		for _, row := range table[f.s.name] {
			text, ok := r.Values[row[0]]
			if !ok || claimed[row[1]] {
				continue
			}
			text = strings.TrimSpace(text)
			if keywords[strings.ToLower(text)] {
				log.Debug("keyword, left to fallback", "format", f.s.name, "key", row[0], "value", text)
				continue
			}
			c, err := parse(text)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", f.s.name, row[0], err)
			}
			claimed[row[1]] = true
			s.Slots = append(s.Slots, format.Slot{Name: row[1], Color: c})
		}
		if s.Kind == "" && len(raws) > 1 {
			s.Kind = kindOf(s)
		}
		schemes = append(schemes, s)
	}
	if len(schemes) == 0 {
		return nil, fmt.Errorf("%s: no colour scheme in the file", f.s.name)
	}
	nameVariants(m.Name, schemes, log)
	p, err := format.NewPalette(m.Name, schemes...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f.s.name, err)
	}
	p.Name, p.Author, p.Description = format.BaseName(m.Name, p.Variants[0].Key), m.Author, m.Description
	log.Debug("terminal scheme read", "format", f.s.name, "name", p.Name, "variants", len(p.Variants), "colours", len(p.Colors))
	return p, nil
}

// nameVariants keys schemes by kind unless two share one; then each is named by its title less the palette name.
func nameVariants(title string, schemes []format.Scheme, log *slog.Logger) {
	kinds := map[string]int{}
	for _, s := range schemes {
		kinds[s.Kind]++
	}
	base := format.BaseName(title, schemes[0].Kind)
	for i, s := range schemes {
		name := ""
		if kinds[s.Kind] > 1 && s.Name != "" {
			name = template.Slug(cmp.Or(strings.TrimPrefix(s.Name, base+" "), s.Name))
		}
		log.Debug("variant named", "title", s.Name, "kind", s.Kind, "name", name)
		schemes[i].Name = name
	}
}

// parse reads a colour, taking Alacritty’s `0xrrggbb` and bare hex digits too.
func parse(text string) (color.Color, error) {
	if rest, ok := strings.CutPrefix(text, "0x"); ok {
		text = "#" + rest
	}
	return format.ParseHex(text)
}

// kindOf is light when the colour serving bg is, else dark (NewPalette’s rule, needed earlier when a file holds several schemes).
func kindOf(s format.Scheme) string {
	for _, sl := range s.Slots {
		if sl.Name == "bg" && sl.Color.L >= 0.5 {
			return palette.KindLight
		}
	}
	return palette.KindDark
}

// perVariant writes one file per variant, named by stem (or title) plus suffix; two variants on one name is an error.
func perVariant(d doc, byTitle bool, suffix string, render func(v variant) string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, v := range d.Variants {
		name := v.Stem + suffix
		if byTitle {
			name = v.Title + suffix
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("two variants write %s", name)
		}
		out[name] = []byte(render(v))
	}
	return out, nil
}

// byKind keeps the first variant of each kind, for files holding one dark and one light scheme.
func byKind(d doc) []variant {
	var out []variant
	seen := map[string]bool{}
	for _, v := range d.Variants {
		if !seen[v.Kind] {
			seen[v.Kind] = true
			out = append(out, v)
		}
	}
	return out
}

// flatten turns decoded TOML, YAML or JSON into dotted key paths, list items by index.
func flatten(prefix string, v any, out map[string]string) {
	join := func(k string) string {
		if prefix == "" {
			return k
		}
		return prefix + "." + k
	}
	switch x := v.(type) {
	case map[string]any:
		for k, item := range x {
			flatten(join(k), item, out)
		}
	case []any:
		for i, item := range x {
			flatten(join(strconv.Itoa(i)), item, out)
		}
	case string:
		out[prefix] = x
	default:
		out[prefix] = fmt.Sprint(x)
	}
}

// lines reads key/value lines split by sep, skipping blanks; comment, when set, receives each # comment line.
func lines(data []byte, sep func(line string) (string, string, bool), comment func(text string)) (map[string]string, error) {
	out := map[string]string{}
	for n, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case strings.HasPrefix(line, "#"):
			if comment != nil {
				comment(line)
			}
		default:
			k, v, ok := sep(line)
			if !ok {
				return nil, fmt.Errorf("line %d: %q is not a key and a value", n+1, line)
			}
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, nil
}

// equals splits `key = value` or `key=value`.
func equals(line string) (string, string, bool) { return strings.Cut(line, "=") }
