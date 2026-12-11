// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package vscode reads VS Code colour themes: workbench `colors`, `tokenColors` and `semanticTokenColors`.
package vscode

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
)

//go:embed table.json
var tableJSON []byte

// colors maps workbench colour keys to the tags they serve, in claim order.
var colors = format.MustTable[struct{ Colors [][2]string }](tableJSON).Colors

// theme is a VS Code colour theme file.
type theme struct {
	Name           string            `json:"name"`
	Type           string            `json:"type"`
	Include        string            `json:"include"`
	Colors         map[string]string `json:"colors"`
	TokenColors    []rule            `json:"tokenColors"`
	SemanticTokens map[string]any    `json:"semanticTokenColors"`
}

// rule is one tokenColors entry; Scope is a string (comma-separated) or a list.
type rule struct {
	Scope    any `json:"scope"`
	Settings struct {
		Foreground string `json:"foreground"`
		Background string `json:"background"`
	} `json:"settings"`
}

// Importer reads a VS Code theme, JSON with comments and trailing commas.
type Importer struct {
	Log   *slog.Logger
	Vocab *vocabulary.Vocabulary
	// Dir is the theme file’s directory, where `include` is followed; empty means include is not followed.
	Dir string
}

// maxInclude bounds an include chain, so a cycle stops.
const maxInclude = 8

// WithDir follows `include` from dir, the theme file’s directory.
func (im Importer) WithDir(dir string) format.Importer {
	im.Dir = dir
	return im
}

// WithVocabulary maps roles through v.
func (im Importer) WithVocabulary(v *vocabulary.Vocabulary) format.Importer {
	im.Vocab = v
	return im
}

// Name is the format name.
func (Importer) Name() string { return "vscode" }

// Extensions are the theme suffixes; VS Code extensions name theirs `-color-theme.json`.
func (Importer) Extensions() []string { return []string{"-color-theme.json", ".json"} }

// Sniff claims a JSON file holding tokenColors or workbench colors.
func (Importer) Sniff(data []byte) bool {
	var th theme
	return json.Unmarshal(format.StripJSONC(data), &th) == nil && (th.TokenColors != nil || th.Colors != nil)
}

// Import reads workbench colours, the legacy global token colours, then token scopes and semantic token types onto syntax roles; `include` is followed from Dir.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	th, err := im.load(data, im.Dir, 0, log)
	if err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}
	textmate, lsp, err := format.Roles(im.Vocab)
	if err != nil {
		return nil, err
	}
	var s format.Scheme
	switch th.Type {
	case "dark", "hc-dark", "vs-dark", "hc-black":
		s.Kind = palette.KindDark
	case "light", "hc-light", "vs":
		s.Kind = palette.KindLight
	}
	add := func(src, raw string, serves ...string) error {
		if raw == "" {
			return nil
		}
		c, err := color.Parse(raw)
		if err != nil {
			return fmt.Errorf("vscode: %s: %w", src, err)
		}
		name := strings.ReplaceAll(strings.TrimPrefix(src, "colors."), ".", "-")
		s.Slots = append(s.Slots, format.Slot{Name: name, Color: c, Serves: serves})
		return nil
	}
	for _, c := range colors {
		if err := add("colors."+c[0], th.Colors[c[0]], c[1]); err != nil {
			return nil, err
		}
	}
	for _, r := range th.TokenColors {
		if r.Scope == nil {
			if err := errors.Join(add("global-bg", r.Settings.Background, "bg"), add("global-fg", r.Settings.Foreground, "fg")); err != nil {
				return nil, err
			}
		}
	}
	claimed := map[string]bool{}
	for _, r := range th.TokenColors {
		for _, sc := range scopes(r.Scope) {
			role, ok := textmate[sc]
			if !ok || claimed[role] || r.Settings.Foreground == "" {
				continue
			}
			claimed[role] = true
			if err := add("token-"+role, r.Settings.Foreground, role); err != nil {
				return nil, err
			}
		}
	}
	for _, typ := range slices.Sorted(maps.Keys(th.SemanticTokens)) {
		role, ok := lsp[typ]
		if !ok || claimed[role] {
			continue
		}
		fg, _ := th.SemanticTokens[typ].(string)
		if m, ok := th.SemanticTokens[typ].(map[string]any); ok {
			fg, _ = m["foreground"].(string)
		}
		if fg == "" {
			continue
		}
		claimed[role] = true
		if err := add("semantic-"+role, fg, role); err != nil {
			return nil, err
		}
	}
	log.Debug("vscode theme read", "name", th.Name, "type", th.Type, "colors", len(th.Colors), "tokenColors", len(th.TokenColors), "roles", len(claimed))
	p, err := format.NewPalette(th.Name, s)
	if err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}
	p.Name = format.BaseName(th.Name, p.Variants[0].Key)
	return p, nil
}

// load parses a theme and merges its include chain under it: own colours and semantic types win, own token rules claim first.
func (im Importer) load(data []byte, dir string, depth int, log *slog.Logger) (theme, error) {
	var th theme
	if err := json.Unmarshal(format.StripJSONC(data), &th); err != nil {
		return th, err
	}
	if th.Include == "" {
		return th, nil
	}
	if dir == "" {
		log.Info("theme includes another file, not followed without its directory", "include", th.Include)
		return th, nil
	}
	rel := filepath.FromSlash(th.Include)
	if !filepath.IsLocal(rel) {
		return th, fmt.Errorf("include %q leaves the theme’s directory", th.Include)
	}
	if depth >= maxInclude {
		return th, fmt.Errorf("include %q: chain deeper than %d", th.Include, maxInclude)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return th, fmt.Errorf("include: %w", err)
	}
	defer root.Close()
	path := filepath.Join(dir, rel)
	inc, err := root.ReadFile(rel)
	if err != nil {
		return th, fmt.Errorf("include %s: %w", path, err)
	}
	base, err := im.load(inc, filepath.Dir(path), depth+1, log)
	if err != nil {
		return th, fmt.Errorf("%s: %w", th.Include, err)
	}
	log.Debug("include followed", "include", path, "depth", depth+1, "colors", len(base.Colors), "tokenColors", len(base.TokenColors))
	th.Name, th.Type = cmp.Or(th.Name, base.Name), cmp.Or(th.Type, base.Type)
	th.Colors = merged(base.Colors, th.Colors)
	th.SemanticTokens = merged(base.SemanticTokens, th.SemanticTokens)
	th.TokenColors = append(th.TokenColors, base.TokenColors...)
	return th, nil
}

// merged is base with over’s keys on top.
func merged[V any](base, over map[string]V) map[string]V {
	out := maps.Clone(base)
	if out == nil {
		out = map[string]V{}
	}
	maps.Copy(out, over)
	return out
}

// scopes splits a rule’s scope selector list; a descendant selector (`a b`) is skipped, only plain scopes map.
func scopes(v any) []string {
	var raw []string
	switch s := v.(type) {
	case string:
		raw = strings.Split(s, ",")
	case []any:
		for _, x := range s {
			if str, ok := x.(string); ok {
				raw = append(raw, str)
			}
		}
	}
	var out []string
	for _, r := range raw {
		if r = strings.TrimSpace(r); r != "" && !strings.Contains(r, " ") {
			out = append(out, r)
		}
	}
	return out
}
