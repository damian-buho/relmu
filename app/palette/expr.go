// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// DefaultMixSpace is the space `mix()` interpolates in when the expression names none.
const DefaultMixSpace = color.SpaceOKLab

var mixRe = regexp.MustCompile(`^mix\(\s*([^,\s()]+)\s*,\s*([^,\s()]+)\s*,\s*([0-9]+(?:\.[0-9]+)?)\s*%?\s*(?:,\s*([a-z]+)\s*)?\)$`)

// isMix reports whether s is a `mix(a, b, p[, space])` expression.
func isMix(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "mix(") }

// isLiteral reports whether s is a CSS colour written as hex or a function other than mix().
func isLiteral(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "#") || (strings.Contains(s, "(") && !isMix(s))
}

// evaluate reads a name, a CSS colour literal or `mix(a, b, p[, space])` with p the percent of b.
func evaluate(expr string, lookup func(string) (color.Color, error)) (color.Color, error) {
	s := strings.TrimSpace(expr)
	if isLiteral(s) {
		return color.Parse(s)
	}
	if !isMix(s) {
		return lookup(s)
	}
	m := mixRe.FindStringSubmatch(s)
	if m == nil {
		return color.Color{}, fmt.Errorf("can’t read %q: expected mix(a, b, percent[, srgb|oklab|oklch])", expr)
	}
	space := DefaultMixSpace
	if m[4] != "" {
		sp, err := color.ParseSpace(m[4])
		if err != nil {
			return color.Color{}, fmt.Errorf("%q: %w", expr, err)
		}
		space = sp
	}
	p, err := strconv.ParseFloat(m[3], 64)
	if err != nil {
		return color.Color{}, fmt.Errorf("%q: %w", expr, err)
	}
	a, err := lookup(m[1])
	if err != nil {
		return color.Color{}, err
	}
	b, err := lookup(m[2])
	if err != nil {
		return color.Color{}, err
	}
	out, err := color.Mix(a, b, p/100, space)
	if err != nil {
		return color.Color{}, fmt.Errorf("%q: %w", expr, err)
	}
	return out, nil
}
