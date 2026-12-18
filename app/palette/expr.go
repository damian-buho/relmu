// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// DefaultMixSpace is the space `mix()` interpolates in when the expression names none.
const DefaultMixSpace = color.SpaceOKLab

// expressionNames are the functions a palette value reads instead of a CSS colour.
var expressionNames = [...]string{SourceMix, "hue", "lightness", "chroma", "saturation", "alpha", "darken"}

// isExpressionName reports whether name is one of relmu’s palette expressions.
func isExpressionName(name string) bool {
	for _, n := range expressionNames {
		if n == name {
			return true
		}
	}
	return false
}

// call splits `name(args)` at its top-level commas; ok is false when s is not one call.
func call(s string) (name string, args []string, ok bool) {
	s = strings.TrimSpace(s)
	open := strings.IndexByte(s, '(')
	if open <= 0 || !strings.HasSuffix(s, ")") {
		return "", nil, false
	}
	name = strings.TrimSpace(s[:open])
	if name == "" || strings.ContainsAny(name, " \t\r\n") {
		return "", nil, false
	}
	depth, start := 0, open+1
	for i := open; i < len(s)-1; i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 || (depth == 0 && i != len(s)-1) {
				return "", nil, false
			}
		case ',':
			if depth == 1 {
				args = append(args, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if depth != 1 {
		return "", nil, false
	}
	return name, append(args, strings.TrimSpace(s[start:len(s)-1])), true
}

// isExpression reports whether s is one of relmu’s palette expressions.
func isExpression(s string) bool {
	name, _, ok := call(s)
	return ok && isExpressionName(name)
}

// isMix reports whether s is a mix() expression.
func isMix(s string) bool {
	name, _, ok := call(s)
	return ok && name == "mix"
}

// isLiteral reports whether s is a CSS colour: hex, or a function relmu does not read as an expression.
func isLiteral(s string) bool {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		return true
	}
	if !strings.Contains(s, "(") {
		return false
	}
	name, _, ok := call(s)
	return !ok || !isExpressionName(name)
}

// evaluate reads a name, a CSS colour literal or a nested palette expression; hueOf answers hue names.
func evaluate(expr string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	s := strings.TrimSpace(expr)
	if isLiteral(s) {
		return color.Parse(s)
	}
	name, args, ok := call(s)
	if !ok || !isExpressionName(name) {
		return lookup(s)
	}
	switch name {
	case "mix":
		return evaluateMix(s, args, lookup, hueOf)
	case "hue":
		return evaluateHue(s, args, lookup, hueOf)
	case "darken":
		return evaluateDarken(s, args, lookup, hueOf)
	default:
		return evaluateComponent(name, s, args, lookup, hueOf)
	}
}

// evaluateMix reads `mix(a, b, p[, space])`: p percent of b in a, spaces srgb, oklab or oklch.
func evaluateMix(expr string, args []string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	if len(args) < 3 || len(args) > 4 {
		return color.Color{}, fmt.Errorf("can’t read %q: expected mix(a, b, percent[, srgb|oklab|oklch])", expr)
	}
	space := DefaultMixSpace
	if len(args) == 4 {
		sp, err := color.ParseSpace(args[3])
		if err != nil {
			return color.Color{}, fmt.Errorf("%q: %w", expr, err)
		}
		space = sp
	}
	p, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(args[2]), "%")), 64)
	if err != nil {
		return color.Color{}, fmt.Errorf("%q: %w", expr, err)
	}
	a, err := evaluate(args[0], lookup, hueOf)
	if err != nil {
		return color.Color{}, err
	}
	b, err := evaluate(args[1], lookup, hueOf)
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
func evaluateHue(expr string, args []string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	if len(args) != 2 {
		return color.Color{}, fmt.Errorf("can’t read %q: expected hue(a, b)", expr)
	}
	a, err := evaluate(args[0], lookup, hueOf)
	if err != nil {
		return color.Color{}, err
	}
	h := a.H
	centre, named := 0.0, false
	if hueOf != nil {
		centre, named = hueOf(args[1])
	}
	if named {
		h = centre
	} else {
		b, err := evaluate(args[1], lookup, hueOf)
		if err != nil {
			return color.Color{}, err
		}
		if b.C > color.Achromatic {
			h = b.H
		}
	}
	return color.OKLCH(a.L, a.C, h).WithAlpha(a.Alpha()), nil
}

// evaluateDarken reads `darken(a, points)`: a’s OKLCH lightness lowered by points (0–100), never below 0, chroma, hue and alpha kept.
func evaluateDarken(expr string, args []string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	if len(args) != 2 {
		return color.Color{}, fmt.Errorf("can’t read %q: expected darken(a, points)", expr)
	}
	a, err := evaluate(args[0], lookup, hueOf)
	if err != nil {
		return color.Color{}, err
	}
	points, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(args[1]), "%"), 64)
	if err != nil {
		return color.Color{}, fmt.Errorf("%q: %w", expr, err)
	}
	return color.OKLCH(max(a.L-points/100, 0), a.C, a.H).WithAlpha(a.Alpha()), nil
}

// evaluateComponent reads `lightness(a, b)`, `chroma(a, b)` (`saturation` too) or `alpha(a, b)`: a with that part of b.
func evaluateComponent(name, expr string, args []string, lookup func(string) (color.Color, error), hueOf func(string) (float64, bool)) (color.Color, error) {
	if len(args) != 2 {
		return color.Color{}, fmt.Errorf("can’t read %q: expected lightness(a, b), chroma(a, b) or alpha(a, b)", expr)
	}
	a, err := evaluate(args[0], lookup, hueOf)
	if err != nil {
		return color.Color{}, err
	}
	b, err := evaluate(args[1], lookup, hueOf)
	if err != nil {
		return color.Color{}, err
	}
	switch name {
	case "lightness":
		a.L = b.L
	case "chroma", "saturation":
		a.C = b.C
	case "alpha":
		a = a.WithAlpha(b.Alpha())
	}
	return a, nil
}
