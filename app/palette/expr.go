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

var (
	mixRe = regexp.MustCompile(`^mix\(\s*([^,\s()]+)\s*,\s*([^,\s()]+)\s*,\s*([0-9]+(?:\.[0-9]+)?)\s*%?\s*(?:,\s*([a-z]+)\s*)?\)$`)
	hueRe = regexp.MustCompile(`^hue\(\s*([^,\s()]+)\s*,\s*([^,\s()]+)\s*\)$`)
)

// isMix reports whether s is a `mix(a, b, p[, space])` expression.
func isMix(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "mix(") }

// isHue reports whether s is a `hue(a, b)` expression.
func isHue(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "hue(") }

// isExpression reports whether s is a mix() or hue() expression.
func isExpression(s string) bool { return isMix(s) || isHue(s) }

// isLiteral reports whether s is a CSS colour written as hex or a function other than mix() or hue().
func isLiteral(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "#") || (strings.Contains(s, "(") && !isExpression(s))
}

// evaluate reads a name, a CSS colour literal, `mix(a, b, p[, space])` or `hue(a, b)`; hueOf answers hue names.
func evaluate(expr string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	s := strings.TrimSpace(expr)
	if isLiteral(s) {
		return color.Parse(s)
	}
	if isHue(s) {
		return evaluateHue(s, lookup, hueOf)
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

// evaluateHue reads `hue(a, b)`: a’s lightness, chroma and alpha at b’s hue; a grey b leaves a’s hue.
func evaluateHue(expr string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	m := hueRe.FindStringSubmatch(strings.TrimSpace(expr))
	if m == nil {
		return color.Color{}, fmt.Errorf("can’t read %q: expected hue(a, b)", expr)
	}
	a, err := lookup(m[1])
	if err != nil {
		return color.Color{}, err
	}
	h := a.H
	centre, named := 0.0, false
	if hueOf != nil {
		centre, named = hueOf(m[2])
	}
	if named {
		h = centre
	} else {
		b, err := lookup(m[2])
		if err != nil {
			return color.Color{}, err
		}
		if b.C > color.Achromatic {
			h = b.H
		}
	}
	return color.OKLCH(a.L, a.C, h).WithAlpha(a.Alpha()), nil
}
