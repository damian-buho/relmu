// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package vscode reads VS Code colour themes: workbench `colors`, `tokenColors` and `semanticTokenColors`.
package vscode

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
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
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return "vscode" }

// Extensions are the theme suffixes; VS Code extensions name theirs `-color-theme.json`.
func (Importer) Extensions() []string { return []string{"-color-theme.json", ".json"} }

// Sniff claims a JSON file holding tokenColors or workbench colors.
func (Importer) Sniff(data []byte) bool {
	var th theme
	return json.Unmarshal(StripJSONC(data), &th) == nil && (th.TokenColors != nil || th.Colors != nil)
}

// Import reads workbench colours, the legacy global token colours, then token scopes and semantic token types onto syntax roles; `include` is not followed.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	var th theme
	if err := json.Unmarshal(StripJSONC(data), &th); err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}
	if th.Include != "" {
		log.Info("theme includes another file, not followed", "include", th.Include)
	}
	textmate, lsp, err := format.Roles()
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

// StripJSONC drops // and /* */ comments and trailing commas outside strings, so encoding/json reads JSONC.
func StripJSONC(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case inString:
			out = append(out, c)
			if c == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			i--
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			end := strings.Index(string(data[i+2:]), "*/")
			if end < 0 {
				return out
			}
			i += end + 3
		case c == ']' || c == '}':
			j := len(out) - 1
			for j >= 0 && strings.ContainsRune(" \t\r\n", rune(out[j])) {
				j--
			}
			if j >= 0 && out[j] == ',' {
				out = append(out[:j], out[j+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}
