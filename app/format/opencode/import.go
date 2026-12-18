// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// Importer reads OpenCode themes: V1 (`defs`/`theme`) and V2 (`base` plus `dark`/`light` modes with hue ramps).
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return "opencode" }

// Extensions is the theme suffix.
func (Importer) Extensions() []string { return []string{".json"} }

// Sniff claims a JSON object with a V1 "theme" or a V2 "base".
func (Importer) Sniff(data []byte) bool {
	var doc map[string]json.RawMessage
	if json.Unmarshal(data, &doc) != nil {
		return false
	}
	_, v1 := doc["theme"]
	_, v2 := doc["base"]
	return v1 || v2
}

// Import reads both modes the theme defines; the palette takes the theme’s `name`, empty when it has none.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("opencode: %w", err)
	}
	name, _ := doc["name"].(string)
	var schemes []format.Scheme
	var err error
	switch {
	case doc["theme"] != nil:
		schemes, err = v1(doc, log)
	case doc["base"] != nil:
		schemes, err = v2(doc, log)
	default:
		err = fmt.Errorf("neither a V1 theme (no \"theme\") nor a V2 one (no \"base\")")
	}
	if err != nil {
		return nil, fmt.Errorf("opencode: %w", err)
	}
	p, err := format.NewPalette(name, schemes...)
	if err != nil {
		return nil, fmt.Errorf("opencode: %w", err)
	}
	return p, nil
}

// v1 reads one scheme per kind: table keys first, in table order, then the theme’s other keys sorted.
func v1(doc map[string]any, log *slog.Logger) ([]format.Scheme, error) {
	theme, ok := doc["theme"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("\"theme\" is not an object")
	}
	defs, _ := doc["defs"].(map[string]any)
	var order []string
	serves := map[string][]string{}
	for _, k := range keys {
		if _, ok := theme[k[0]]; ok && !slices.Contains(order, k[0]) {
			order = append(order, k[0])
		}
		serves[k[0]] = append(serves[k[0]], k[1])
	}
	for _, k := range slices.Sorted(maps.Keys(theme)) {
		if !slices.Contains(order, k) {
			order = append(order, k)
		}
	}
	var schemes []format.Scheme
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		s := format.Scheme{Kind: kind}
		for _, key := range order {
			v := theme[key]
			if m, ok := v.(map[string]any); ok {
				v = m[kind]
			}
			raw, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("theme.%s.%s is %v, not a colour", key, kind, v)
			}
			c, ok, err := v1Color(raw, kind, defs, theme, nil)
			if err != nil {
				return nil, fmt.Errorf("theme.%s.%s: %w", key, kind, err)
			}
			if !ok {
				log.Debug("opencode key uses the terminal’s colour, skipped", "key", key, "kind", kind)
				continue
			}
			s.Slots = append(s.Slots, format.Slot{Name: key, Color: c, Serves: serves[key]})
		}
		schemes = append(schemes, s)
	}
	log.Debug("opencode V1 theme read", "keys", len(order), "defs", len(defs))
	return schemes, nil
}

// v1Color reads a hex colour, a defs name or another theme key; "none" and "transparent" mean the terminal’s own, reported as absent.
func v1Color(raw, kind string, defs, theme map[string]any, seen []string) (color.Color, bool, error) {
	if raw == "none" || raw == "transparent" {
		return color.Color{}, false, nil
	}
	next, isDef := defs[raw]
	if !isDef {
		next = theme[raw]
		if m, ok := next.(map[string]any); ok {
			next = m[kind]
		}
	}
	if next == nil {
		c, err := color.Parse(raw)
		return c, err == nil, err
	}
	if slices.Contains(seen, raw) {
		return color.Color{}, false, fmt.Errorf("names refer to each other: %s", strings.Join(append(seen, raw), " → "))
	}
	s, ok := next.(string)
	if !ok {
		return color.Color{}, false, fmt.Errorf("%s is not a colour", raw)
	}
	return v1Color(s, kind, defs, theme, append(seen, raw))
}

// v2 reads one scheme per mode the document defines, each over the base layer.
func v2(doc map[string]any, log *slog.Logger) ([]format.Scheme, error) {
	base, ok := doc["base"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("\"base\" is not an object")
	}
	var schemes []format.Scheme
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		mode, ok := doc[kind].(map[string]any)
		if !ok {
			continue
		}
		r := &resolver{layers: []map[string]any{mode, base}}
		s := format.Scheme{Kind: kind}
		for _, row := range table.V2 {
			c, ok, err := r.color("$"+strings.TrimPrefix(row[0], "$"), nil)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", kind, row[0], err)
			}
			if !ok {
				log.Debug("opencode V2 token absent or transparent", "kind", kind, "token", row[0])
				continue
			}
			s.Slots = append(s.Slots, format.Slot{Name: pathName(row[0]), Color: c, Serves: row[1:]})
		}
		if err := dialog(r, &s, log); err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
		if err := categorical(r, &s, log); err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
		schemes = append(schemes, s)
		log.Debug("opencode V2 mode read", "kind", kind, "slots", len(s.Slots))
	}
	if len(schemes) == 0 {
		return nil, fmt.Errorf("a V2 theme needs a \"dark\" or \"light\" mode")
	}
	return schemes, nil
}

// pathName is a token path as a slot name: `background.action.primary.$hovered` → `background-action-primary-hovered`.
func pathName(path string) string {
	return strings.NewReplacer("$", "", ".", "-").Replace(path)
}

// dialog adds every colour @dialog overrides under a `dialog-` name; it is a contextual surface, so it serves no tag.
func dialog(r *resolver, s *format.Scheme, log *slog.Logger) error {
	seen := map[string]bool{}
	var paths []string
	for _, l := range r.layers {
		m, ok := l["@dialog"].(map[string]any)
		if !ok {
			continue
		}
		var found []string
		leaves(m, "", &found)
		for _, path := range found {
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	slices.Sort(paths)
	for _, path := range paths {
		c, ok, err := r.color("$@dialog."+path, nil)
		if err != nil {
			return fmt.Errorf("@dialog.%s: %w", path, err)
		}
		if !ok {
			log.Debug("opencode V2 dialog token absent or transparent", "token", "@dialog."+path)
			continue
		}
		s.Slots = append(s.Slots, format.Slot{Name: "dialog-" + pathName(path), Color: c})
	}
	return nil
}

// categorical adds the ordered hues for repeated items at step 400, the step the table reads.
func categorical(r *resolver, s *format.Scheme, log *slog.Logger) error {
	v, ok := r.get("categorical")
	if !ok {
		return nil
	}
	list, ok := v.([]any)
	if !ok {
		return fmt.Errorf("categorical is %T, not a list", v)
	}
	for i, e := range list {
		name, ok := e.(string)
		if !ok {
			return fmt.Errorf("categorical[%d] is %T, not a hue name", i, e)
		}
		c, ok, err := r.color("$hue."+name+".400", nil)
		if err != nil {
			return fmt.Errorf("categorical[%d] %s: %w", i, name, err)
		}
		if !ok {
			log.Debug("opencode V2 categorical hue absent", "hue", name)
			continue
		}
		s.Slots = append(s.Slots, format.Slot{Name: fmt.Sprintf("categorical-%d", i+1), Color: c})
	}
	return nil
}

// leaves collects the string leaf paths of m, dotted, `$` kept.
func leaves(m map[string]any, prefix string, out *[]string) {
	for k, v := range m {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		switch x := v.(type) {
		case map[string]any:
			leaves(x, path, out)
		case string:
			*out = append(*out, path)
		}
	}
}

// resolver looks tokens up through the mode layer, then the base layer.
type resolver struct {
	layers []map[string]any
}

// get is the value at a dotted path in the merged layers: objects merge deeper, a mode scalar replaces the base subtree.
func (r *resolver) get(path string) (any, bool) {
	keys, layers := strings.Split(path, "."), r.layers
	var cur any
	for i, k := range keys {
		var deeper []map[string]any
		found := false
		for _, l := range layers {
			v, ok := l[k]
			if !ok || v == nil {
				continue
			}
			if !found {
				cur, found = v, true
			}
			if m, ok := v.(map[string]any); ok {
				deeper = append(deeper, m)
			}
		}
		if !found {
			return r.fallback(path)
		}
		if i == len(keys)-1 {
			return cur, true
		}
		if _, ok := cur.(map[string]any); !ok {
			return r.fallback(path)
		}
		layers = deeper
	}
	return cur, true
}

// fallback is OpenCode’s derived text and selection tokens, or an unspecified state’s base.
func (r *resolver) fallback(path string) (any, bool) {
	derived := map[string]string{
		"text.muted": "$text.base", "text.faint": "$text.muted",
		"text.selection": "$text.action.primary.$focused", "background.selection": "$background.action.primary.$focused",
	}
	if d, ok := derived[path]; ok {
		return d, true
	}
	if i := strings.LastIndex(path, ".$"); i > 0 {
		return r.get(path[:i] + ".base")
	}
	return nil, false
}

// color resolves a hex colour, `transparent` (absent) or a `$` reference to a token or a hue step.
func (r *resolver) color(raw string, seen []string) (color.Color, bool, error) {
	if raw == "transparent" {
		return color.Color{}, false, nil
	}
	ref, ok := strings.CutPrefix(raw, "$")
	if !ok {
		c, err := color.Parse(raw)
		return c, err == nil, err
	}
	if slices.Contains(seen, ref) {
		return color.Color{}, false, fmt.Errorf("tokens refer to each other: %s", strings.Join(append(seen, ref), " → "))
	}
	seen = append(seen, ref)
	if hue, ok := strings.CutPrefix(ref, "hue."); ok {
		name, step, ok := strings.Cut(hue, ".")
		if !ok {
			return color.Color{}, false, fmt.Errorf("$%s names a whole hue, not a colour", ref)
		}
		scale, ok := r.get("hue." + name)
		if !ok {
			return color.Color{}, false, nil
		}
		if alias, ok := scale.(string); ok {
			return r.color(alias+"."+step, seen)
		}
		v, _ := scale.(map[string]any)[step].(string)
		if v == "" {
			return color.Color{}, false, fmt.Errorf("$%s: hue %s has no step %s", ref, name, step)
		}
		return r.color(v, seen)
	}
	v, ok := r.get(ref)
	if !ok {
		return color.Color{}, false, nil
	}
	s, ok := v.(string)
	if !ok {
		return color.Color{}, false, fmt.Errorf("$%s is not a colour", ref)
	}
	return r.color(s, seen)
}
