// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseError names the input, the 1-based byte position and what was expected there.
type ParseError struct {
	Input string
	Pos   int
	Msg   string
	// Format and Args build Msg, so a caller can translate Format.
	Format string
	Args   []any
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("invalid colour %q at position %d: %s", e.Input, e.Pos, e.Msg)
}

// Parse reads a CSS colour: hex, a named colour, rgb(), hsl(), oklch() or oklab().
func Parse(s string) (Color, error) {
	p := parser{in: s}
	return p.parse()
}

// MustParse is Parse for literals known to be valid; it panics otherwise.
func MustParse(s string) Color {
	c, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return c
}

type parser struct {
	in string
}

type token struct {
	text string
	pos  int
}

func (p *parser) fail(pos int, format string, a ...any) error {
	return &ParseError{Input: p.in, Pos: pos + 1, Msg: fmt.Sprintf(format, a...), Format: format, Args: a}
}

func (p *parser) parse() (Color, error) {
	s := strings.TrimRight(p.in, " \t\n")
	start := len(s) - len(strings.TrimLeft(s, " \t\n"))
	body := s[start:]
	if body == "" {
		return Color{}, p.fail(start, "empty input, expected a colour")
	}
	if body[0] == '#' {
		return p.hex(body[1:], start+1)
	}
	open := strings.IndexByte(body, '(')
	if open < 0 {
		return p.named(body, start)
	}
	name := strings.ToLower(body[:open])
	if !strings.HasSuffix(body, ")") {
		return Color{}, p.fail(start+len(body), "missing “)”")
	}
	args, alpha, err := p.args(body[open+1:len(body)-1], start+open+1)
	if err != nil {
		return Color{}, err
	}
	var c Color
	switch name {
	case "rgb", "rgba":
		c, err = p.rgb(args)
	case "hsl", "hsla":
		c, err = p.hsl(args)
	case "oklch":
		c, err = p.oklch(args)
	case "oklab":
		c, err = p.oklab(args)
	default:
		return Color{}, p.fail(start, "unknown function %q, expected rgb, hsl, oklch or oklab", name)
	}
	if err != nil || alpha == nil {
		return c, err
	}
	a, err := p.number(*alpha, 1)
	return c.WithAlpha(a), err
}

func (p *parser) hex(h string, pos int) (Color, error) {
	for i, r := range h {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return Color{}, p.fail(pos+i, "%q is not a hex digit", r)
		}
	}
	if len(h) == 3 || len(h) == 4 {
		var b strings.Builder
		for _, r := range h {
			b.WriteString(strings.Repeat(string(r), 2))
		}
		h = b.String()
	}
	if len(h) != 6 && len(h) != 8 {
		return Color{}, p.fail(pos, "hex needs 3, 4, 6 or 8 digits, got %d", len(h))
	}
	v, _ := strconv.ParseUint(h, 16, 32)
	ch := func(shift uint) float64 { return float64(v>>shift&0xff) / 255 }
	if len(h) == 6 {
		return FromSRGB(ch(16), ch(8), ch(0)), nil
	}
	return FromSRGB(ch(24), ch(16), ch(8)).WithAlpha(ch(0)), nil
}

func (p *parser) named(n string, pos int) (Color, error) {
	key := strings.ToLower(n)
	if key == "transparent" {
		return Color{}.WithAlpha(0), nil
	}
	rgb, ok := Named[key]
	if !ok {
		return Color{}, p.fail(pos, "unknown colour name %q", n)
	}
	return FromSRGB(float64(rgb[0])/255, float64(rgb[1])/255, float64(rgb[2])/255), nil
}

// args splits on commas or spaces and returns the alpha after `/` or a fourth comma value.
func (p *parser) args(body string, pos int) ([]token, *token, error) {
	var toks []token
	var alpha *token
	slash, i := false, 0
	for i < len(body) {
		switch body[i] {
		case ' ', '\t', '\n', ',':
			i++
		case '/':
			if slash {
				return nil, nil, p.fail(pos+i, "a second “/”")
			}
			slash = true
			i++
		default:
			j := i
			for j < len(body) && !strings.ContainsRune(" \t\n,/", rune(body[j])) {
				j++
			}
			t := token{text: body[i:j], pos: pos + i}
			if slash {
				if alpha != nil {
					return nil, nil, p.fail(t.pos, "unexpected %q after alpha", t.text)
				}
				alpha = &t
			} else {
				toks = append(toks, t)
			}
			i = j
		}
	}
	if len(toks) == 4 && alpha == nil {
		alpha, toks = &toks[3], toks[:3]
	}
	if len(toks) != 3 {
		return nil, nil, p.fail(pos, "expected 3 values, got %d", len(toks))
	}
	return toks, alpha, nil
}

// number reads a plain number or a percentage of pct; `none` reads as 0.
func (p *parser) number(t token, pct float64) (float64, error) {
	if t.text == "none" {
		return 0, nil
	}
	s, scale := t.text, 1.0
	if strings.HasSuffix(s, "%") {
		s, scale = s[:len(s)-1], pct/100
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, p.fail(t.pos, "%q is not a number", t.text)
	}
	return v * scale, nil
}

// hue reads degrees, or an angle in deg, rad, grad or turn.
func (p *parser) hue(t token) (float64, error) {
	units := map[string]float64{"deg": 1, "grad": 0.9, "rad": 180 / math.Pi, "turn": 360}
	for _, u := range []string{"grad", "turn", "deg", "rad"} {
		if strings.HasSuffix(t.text, u) {
			v, err := p.number(token{text: strings.TrimSuffix(t.text, u), pos: t.pos}, math.NaN())
			return v * units[u], err
		}
	}
	if strings.HasSuffix(t.text, "%") {
		return 0, p.fail(t.pos, "a hue takes degrees or an angle, not %q", t.text)
	}
	return p.number(t, math.NaN())
}

func (p *parser) rgb(a []token) (Color, error) {
	var v [3]float64
	for i, t := range a {
		n, err := p.number(t, 255)
		if err != nil {
			return Color{}, err
		}
		v[i] = n / 255
	}
	return FromSRGB(v[0], v[1], v[2]), nil
}

func (p *parser) hsl(a []token) (Color, error) {
	h, err := p.hue(a[0])
	if err != nil {
		return Color{}, err
	}
	s, err := p.number(a[1], 100)
	if err != nil {
		return Color{}, err
	}
	l, err := p.number(a[2], 100)
	return FromHSL(h, s/100, l/100), err
}

func (p *parser) oklch(a []token) (Color, error) {
	l, err := p.number(a[0], 1)
	if err != nil {
		return Color{}, err
	}
	c, err := p.number(a[1], 0.4)
	if err != nil {
		return Color{}, err
	}
	h, err := p.hue(a[2])
	return OKLCH(l, math.Max(c, 0), math.Mod(math.Mod(h, 360)+360, 360)), err
}

func (p *parser) oklab(a []token) (Color, error) {
	var v [3]float64
	for i, t := range a {
		pct := 0.4
		if i == 0 {
			pct = 1
		}
		n, err := p.number(t, pct)
		if err != nil {
			return Color{}, err
		}
		v[i] = n
	}
	return FromOKLab(v[0], v[1], v[2]), nil
}
