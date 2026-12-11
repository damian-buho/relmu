// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package ansi16 reads the 16-colour terminal schemes of pywal (`colors.json`) and terminal.sexy (JSON export).
package ansi16

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// tags are the 16 ANSI colours’ tags, colour 0 to 15.
var tags = []string{
	"ansi-black", "red", "green", "yellow", "blue", "magenta", "cyan", "ansi-white",
	"ansi-bright-black", "bright-red", "bright-green", "bright-yellow", "bright-blue", "bright-magenta", "bright-cyan", "ansi-bright-white",
}

// Pywal reads pywal’s `colors.json`.
type Pywal struct {
	Log *slog.Logger
}

// Name is the format name.
func (Pywal) Name() string { return "pywal" }

// Extensions is the JSON suffix pywal’s cache file has.
func (Pywal) Extensions() []string { return []string{".json"} }

// pywal is the colors.json shape.
type pywal struct {
	Wallpaper string            `json:"wallpaper"`
	Special   map[string]string `json:"special"`
	Colors    map[string]string `json:"colors"`
}

// Sniff claims JSON with `special` and `colors.color0`.
func (Pywal) Sniff(data []byte) bool {
	var w pywal
	return json.Unmarshal(data, &w) == nil && w.Special != nil && w.Colors["color0"] != ""
}

// Import reads background, foreground and cursor, then color0…color15; the palette carries no name.
func (im Pywal) Import(data []byte) (*palette.Palette, error) {
	var w pywal
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("pywal: %w", err)
	}
	s := format.Scheme{}
	for _, sp := range [][2]string{{"background", "bg"}, {"foreground", "fg"}, {"cursor", "cursor"}} {
		if err := add(&s, "pywal", sp[0], w.Special[sp[0]], sp[1]); err != nil {
			return nil, err
		}
	}
	for i, tag := range tags {
		key := fmt.Sprintf("color%d", i)
		if err := add(&s, "pywal", key, w.Colors[key], tag); err != nil {
			return nil, err
		}
	}
	logger(im.Log).Debug("pywal scheme read", "wallpaper", w.Wallpaper, "slots", len(s.Slots))
	return newPalette("pywal", "", s)
}

// TerminalSexy reads a terminal.sexy JSON export.
type TerminalSexy struct {
	Log *slog.Logger
}

// Name is the format name.
func (TerminalSexy) Name() string { return "terminal-sexy" }

// Extensions is the export suffix.
func (TerminalSexy) Extensions() []string { return []string{".json"} }

// sexy is the terminal.sexy export shape.
type sexy struct {
	Name       string   `json:"name"`
	Author     string   `json:"author"`
	Color      []string `json:"color"`
	Foreground string   `json:"foreground"`
	Background string   `json:"background"`
}

// Sniff claims JSON with a `color` list and a background.
func (TerminalSexy) Sniff(data []byte) bool {
	var x sexy
	return json.Unmarshal(data, &x) == nil && x.Color != nil && x.Background != ""
}

// Import reads background and foreground, then the 16 colours in order.
func (im TerminalSexy) Import(data []byte) (*palette.Palette, error) {
	var x sexy
	if err := json.Unmarshal(data, &x); err != nil {
		return nil, fmt.Errorf("terminal-sexy: %w", err)
	}
	if len(x.Color) != len(tags) {
		return nil, fmt.Errorf("terminal-sexy: %d colours, want %d", len(x.Color), len(tags))
	}
	s := format.Scheme{}
	for _, sp := range [][3]string{{"background", x.Background, "bg"}, {"foreground", x.Foreground, "fg"}} {
		if err := add(&s, "terminal-sexy", sp[0], sp[1], sp[2]); err != nil {
			return nil, err
		}
	}
	for i, tag := range tags {
		if err := add(&s, "terminal-sexy", fmt.Sprintf("color%d", i), x.Color[i], tag); err != nil {
			return nil, err
		}
	}
	logger(im.Log).Debug("terminal.sexy scheme read", "name", x.Name, "author", x.Author, "slots", len(s.Slots))
	return newPalette("terminal-sexy", x.Name, s)
}

func add(s *format.Scheme, fmtName, slot, raw, tag string) error {
	if raw == "" {
		return nil
	}
	c, err := color.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s: %s: %w", fmtName, slot, err)
	}
	s.Slots = append(s.Slots, format.Slot{Name: slot, Color: c, Serves: []string{tag}})
	return nil
}

func newPalette(fmtName, name string, s format.Scheme) (*palette.Palette, error) {
	p, err := format.NewPalette(name, s)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fmtName, err)
	}
	return p, nil
}

func logger(l *slog.Logger) *slog.Logger {
	if l == nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return l
}
