// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	// notProse is code, a link target, a URL or a comment, where the code spelling color belongs.
	notProse = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`|\\]\\([^)]*\\)|https?://\\S+|<!--.*?-->")
	// americanSpelling is the American spelling, unless a flag, a CSS function, the relmu color command or a proper name.
	americanSpelling = regexp.MustCompile(`(?i)(relmu |-|css |adobe |open )?\bcolor(\w*)([(-]?)`)
)

// americanColor returns each prose “color” in text, skipping glossary aliases (lines opening “Also:”).
func americanColor(text string) []string {
	var found []string
	for line := range strings.Lines(notProse.ReplaceAllString(text, "")) {
		if strings.HasPrefix(line, "Also:") {
			continue
		}
		for _, m := range americanSpelling.FindAllStringSubmatch(line, -1) {
			if m[1] == "" && m[3] == "" {
				found = append(found, strings.TrimSpace(line))
			}
		}
	}
	return found
}

// Prose spells colour; code, flags, CSS functions and proper names keep color.
func TestProse_SpellsColour(t *testing.T) {
	files, err := filepath.Glob("../../../docs/how-to/*.md")
	if err != nil {
		t.Fatal(err)
	}
	usage, err := filepath.Glob("../../../docs/usage.d/[1-8]*.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(append(files, usage...), "../../internal/i18n/locale/relmu.pot", "../../../projectfile.yaml")
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.HasSuffix(f, ".pot") || strings.HasSuffix(f, ".yaml") {
			text = englishLines(text)
		}
		for _, line := range americanColor(text) {
			t.Errorf("%s: write colour in prose: %q", filepath.Base(f), line)
		}
	}
}

// englishLines keeps the English strings of a catalog (msgid) or projectfile (en:).
func englishLines(text string) string {
	var b strings.Builder
	for line := range strings.Lines(text) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "msgid "); ok {
			b.WriteString(rest + "\n")
		} else if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "en: "); ok {
			b.WriteString(rest + "\n")
		}
	}
	return b.String()
}

// The lint flags prose and passes code, flags, functions and names.
func TestAmericanColor_Edges(t *testing.T) {
	for text, want := range map[string]int{
		"Pick a color.":                                      1,
		"Colors and a colorful theme.":                       2,
		"Pick a colour, `color.Parse` it.":                   0,
		"relmu color prints it; --color never.":              0,
		"CSS Color 4 and color-mix() and color(srgb 1 0 0).": 0,
		"Adobe Color Swatch and Open Color.":                 0,
		"Also: color names.":                                 0,
		"See [it](docs/color.md).":                           0,
	} {
		if got := len(americanColor(text)); got != want {
			t.Errorf("%q: %d findings, want %d", text, got, want)
		}
	}
}
