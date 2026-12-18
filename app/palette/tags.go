// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// frameworkPrefix starts a framework variable tag: css--pico-primary is the CSS custom property --pico-primary.
const frameworkPrefix = "css--"

// CSSProperty is the CSS custom property a framework tag names, and whether tag is one: css--bs-body-bg is --bs-body-bg.
func CSSProperty(tag string) (string, bool) {
	rest, ok := strings.CutPrefix(tag, frameworkPrefix)
	if !ok || !cssIdent(rest) {
		return "", false
	}
	return "--" + rest, true
}

// knownTags is every tag a variant may serve without a framework prefix: the theme’s,
// the palette’s base colours and the variant’s own colours.
func (t *Theme) knownTags(base map[string]color.Color, declared Ordered[ColorSpec]) map[string]bool {
	known := map[string]bool{}
	for _, tag := range t.Tags() {
		known[tag] = true
	}
	for name := range base {
		known[name] = true
	}
	for _, e := range declared {
		known[e.Key] = true
	}
	return known
}

// knownTag reports whether a palette may serve tag: one knownTags holds, a wheel step, its faint- twin, or a css-- framework variable.
func (t *Theme) knownTag(known map[string]bool, tag string) bool {
	if known[tag] {
		return true
	}
	if _, ok := t.vocab.WheelHue(tag); ok {
		return true
	}
	if _, ok := CSSProperty(tag); ok {
		return true
	}
	rest, ok := strings.CutPrefix(tag, "faint-")
	return ok && known[rest]
}

// cssIdent reports whether s is a CSS identifier, as a custom property name needs one after its --.
func cssIdent(s string) bool {
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_', r == '-':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return s != ""
}
