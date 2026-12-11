// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package css

import (
	"cmp"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// maxVarDepth bounds var() chains, so a cycle is an error, not a hang.
const maxVarDepth = 16

var (
	themeSel  = regexp.MustCompile(`^(?::root|html)?\[data-theme=["']?([^"'\]]+)["']?\]$`)
	schemeAt  = regexp.MustCompile(`^@media\s*\(\s*prefers-color-scheme\s*:\s*(dark|light)\s*\)$`)
	varRef    = regexp.MustCompile(`^var\(\s*(--[\w-]+)\s*(?:,\s*(.+))?\)$`)
	headerKey = regexp.MustCompile(`^\s*\*?\s*(name|author|description):\s*(.*?)\s*$`)
)

// Importer reads custom properties: [data-theme] blocks as variants, else :root and its prefers-color-scheme twin.
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return formatName }

// Extensions is the CSS suffix.
func (Importer) Extensions() []string { return []string{".css"} }

// rule is one style rule with the at-rule preludes around it.
type rule struct {
	at       []string
	selector string
	decls    [][2]string
}

// Import reads every variant block; a property is a slot when its name, less the prefix, is a tag and its value a colour.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	head, text := readHeader(string(data))
	rules, err := parse(text, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", formatName, err)
	}
	var base *rule
	type named struct {
		kind   string
		r      *rule
		themed bool
	}
	var themed, schemed []named
	for i := range rules {
		r := &rules[i]
		switch {
		case len(r.at) == 0 && themeSel.MatchString(r.selector):
			themed = append(themed, named{themeSel.FindStringSubmatch(r.selector)[1], r, true})
		case len(r.at) == 0 && (r.selector == root || r.selector == "html") && base == nil:
			base = r
		case len(r.at) == 1 && r.selector == root && schemeAt.MatchString(r.at[0]):
			schemed = append(schemed, named{schemeAt.FindStringSubmatch(r.at[0])[1], r, false})
		default:
			log.Debug("css rule skipped", "selector", r.selector, "at", r.at)
		}
	}
	blocks := themed
	if len(blocks) == 0 {
		if base == nil {
			return nil, fmt.Errorf("%s: no :root or [data-theme] block", formatName)
		}
		blocks = append([]named{{"", base, false}}, schemed...)
	}
	prefix, ok := findPrefix(blocks[0].r.decls)
	if !ok {
		return nil, fmt.Errorf("%s: no --<prefix>-bg and --<prefix>-fg pair names the properties", formatName)
	}
	var schemes []format.Scheme
	for _, b := range blocks {
		s, err := scheme(b.r, base, prefix, log)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", formatName, b.r.selector, err)
		}
		switch {
		case b.themed:
			s.Name = b.kind
			if s.Kind == "" && (b.kind == palette.KindDark || b.kind == palette.KindLight) {
				s.Kind = b.kind
			}
		case s.Kind == "" && b.kind != "":
			s.Kind = b.kind
		}
		schemes = append(schemes, s)
	}
	if len(schemes) > 1 {
		for i := range schemes {
			if schemes[i].Kind == "" {
				schemes[i].Kind = kindOf(schemes[i])
			}
		}
	}
	log.Debug("css read", "name", head["name"], "prefix", prefix, "variants", len(schemes))
	p, err := format.NewPalette(head["name"], schemes...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", formatName, err)
	}
	p.Author, p.Description = head["author"], head["description"]
	return p, nil
}

// scheme reads one block’s colour properties, resolving var() in the block, then in :root.
func scheme(r, base *rule, prefix string, log *slog.Logger) (format.Scheme, error) {
	var s format.Scheme
	for _, d := range r.decls {
		if d[0] == "color-scheme" {
			if d[1] == palette.KindDark || d[1] == palette.KindLight {
				s.Kind = d[1]
			}
			continue
		}
		tag, ok := strings.CutPrefix(d[0], "--"+prefix)
		if !ok || tag == "" {
			log.Debug("css property skipped", "property", d[0], "prefix", prefix)
			continue
		}
		value, err := resolve(d[1], r, base, 0)
		if err != nil {
			return s, fmt.Errorf("%s: %w", d[0], err)
		}
		c, err := color.Parse(value)
		if err != nil {
			log.Debug("css property is no colour", "property", d[0], "value", value)
			continue
		}
		s.Slots = append(s.Slots, format.Slot{Name: tag, Color: c})
	}
	return s, nil
}

// kindOf is light when bg is, else dark.
func kindOf(s format.Scheme) string {
	for _, sl := range s.Slots {
		if sl.Name == "bg" && sl.Color.L >= 0.5 {
			return palette.KindLight
		}
	}
	return palette.KindDark
}

// resolve follows var() through the block, then :root, then the fallback.
func resolve(value string, r, base *rule, depth int) (string, error) {
	m := varRef.FindStringSubmatch(value)
	if m == nil {
		return value, nil
	}
	if depth >= maxVarDepth {
		return "", fmt.Errorf("var() chain deeper than %d at %s", maxVarDepth, m[1])
	}
	for _, in := range []*rule{r, base} {
		if in == nil {
			continue
		}
		if i := slices.IndexFunc(in.decls, func(d [2]string) bool { return d[0] == m[1] }); i >= 0 {
			return resolve(in.decls[i][1], r, base, depth+1)
		}
	}
	if m[2] != "" {
		return resolve(strings.TrimSpace(m[2]), r, base, depth+1)
	}
	return "", fmt.Errorf("%s is not declared", m[1])
}

// findPrefix is the shortest p with both --<p>bg and --<p>fg, p empty or ending in a dash.
func findPrefix(decls [][2]string) (string, bool) {
	names := map[string]bool{}
	for _, d := range decls {
		names[d[0]] = true
	}
	var found []string
	for n := range names {
		p, ok := strings.CutSuffix(strings.TrimPrefix(n, "--"), "bg")
		if ok && strings.HasPrefix(n, "--") && (p == "" || strings.HasSuffix(p, "-")) && names["--"+p+"fg"] {
			found = append(found, p)
		}
	}
	if len(found) == 0 {
		return "", false
	}
	slices.SortFunc(found, func(a, b string) int { return cmp.Or(len(a)-len(b), strings.Compare(a, b)) })
	return found[0], true
}

// readHeader reads name, author and description from the leading comment and strips every comment.
func readHeader(s string) (map[string]string, string) {
	head := map[string]string{}
	trimmed := strings.TrimSpace(s)
	if strings.HasPrefix(trimmed, "/*") {
		if end := strings.Index(trimmed, "*/"); end >= 0 {
			for line := range strings.SplitSeq(trimmed[2:end], "\n") {
				if m := headerKey.FindStringSubmatch(line); m != nil {
					head[m[1]] = m[2]
				}
			}
		}
	}
	var b strings.Builder
	for {
		start := strings.Index(s, "/*")
		if start < 0 {
			b.WriteString(s)
			return head, b.String()
		}
		b.WriteString(s[:start])
		end := strings.Index(s[start+2:], "*/")
		if end < 0 {
			return head, b.String()
		}
		s = s[start+2+end+2:]
	}
}

// parse splits a stylesheet into style rules, descending into at-rule blocks; at holds the enclosing preludes.
func parse(s string, at []string) ([]rule, error) {
	var out []rule
	for {
		s = strings.TrimSpace(s)
		if s == "" {
			return out, nil
		}
		open := strings.IndexAny(s, "{;}")
		if open < 0 {
			return out, nil
		}
		switch s[open] {
		case ';':
			s = s[open+1:]
			continue
		case '}':
			return nil, fmt.Errorf("unbalanced } near %q", trunc(s[:open+1]))
		}
		prelude := strings.Join(strings.Fields(s[:open]), " ")
		end, err := closing(s, open)
		if err != nil {
			return nil, err
		}
		body := s[open+1 : end]
		s = s[end+1:]
		if strings.HasPrefix(prelude, "@") {
			inner, err := parse(body, append(slices.Clone(at), prelude))
			if err != nil {
				return nil, err
			}
			out = append(out, inner...)
			continue
		}
		r := rule{at: at, selector: prelude}
		for decl := range strings.SplitSeq(body, ";") {
			name, value, ok := strings.Cut(decl, ":")
			if ok {
				r.decls = append(r.decls, [2]string{strings.TrimSpace(name), strings.TrimSpace(value)})
			}
		}
		out = append(out, r)
	}
}

// closing is the index of the brace closing the one at open, skipping quoted strings.
func closing(s string, open int) (int, error) {
	depth, quote := 0, byte(0)
	for i := open; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i, nil
			}
		}
	}
	return 0, fmt.Errorf("unclosed { after %q", trunc(s[:open]))
}

// trunc keeps an error’s quoted context short.
func trunc(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > 40 {
		return "…" + string(r[len(r)-40:])
	}
	return string(r)
}
