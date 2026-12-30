// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package harmony builds colour wheels and harmonic schemes on OKLCH, RYB and user-supplied Munsell wheels.
package harmony

import (
	"fmt"
	"math"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/scale"
)

// Wheel is one colour-wheel model.
type Wheel string

// Wheel models: OKLCH, RYB and optional user-supplied Munsell.
const (
	OKLCH   Wheel = "oklch"
	RYB     Wheel = "ryb"
	Munsell Wheel = "munsell"
)

// Scheme is one harmonic relationship to the input colour.
type Scheme string

// Harmonic schemes, in help order.
const (
	Complementary      Scheme = "complementary"
	SplitComplementary Scheme = "split-complementary"
	Analogous          Scheme = "analogous"
	Triadic            Scheme = "triadic"
	Square             Scheme = "square"
	Rectangle          Scheme = "rectangle"
	Monochromatic      Scheme = "monochromatic"
)

// Schemes lists every harmonic scheme.
var Schemes = []Scheme{Complementary, SplitComplementary, Analogous, Triadic, Square, Rectangle, Monochromatic}

// Step is one named colour of a wheel or scheme.
type Step struct {
	Name  string
	Color color.Color
}

// Wheels lists OKLCH and RYB, adding Munsell only when at least two ordered user colours are installed.
func Wheels(munsell []color.Color) []Wheel {
	out := []Wheel{OKLCH, RYB}
	if len(munsell) >= 2 {
		out = append(out, Munsell)
	}
	return out
}

// ParseWheel reads a wheel name, refusing Munsell until its user data is installed.
func ParseWheel(s string, munsell []color.Color) (Wheel, error) {
	for _, w := range Wheels(munsell) {
		if w == Wheel(s) {
			return w, nil
		}
	}
	return "", fmt.Errorf("unknown or unavailable harmony wheel %q", s)
}

// ParseScheme reads a harmonic scheme name.
func ParseScheme(s string) (Scheme, error) {
	for _, scheme := range Schemes {
		if scheme == Scheme(s) {
			return scheme, nil
		}
	}
	return "", fmt.Errorf("unknown harmony scheme %q", s)
}

type schemeStep struct {
	name   string
	offset float64
}

const baseStepName = "base"

var schemeSteps = map[Scheme][]schemeStep{
	Complementary:      {{name: baseStepName, offset: 0}, {name: "complement", offset: 180}},
	SplitComplementary: {{name: baseStepName, offset: 0}, {name: "split-complement-1", offset: 150}, {name: "split-complement-2", offset: 210}},
	Analogous:          {{name: baseStepName, offset: 0}, {name: "analogous-next", offset: 30}, {name: "analogous-previous", offset: -30}},
	Triadic:            {{name: baseStepName, offset: 0}, {name: "triadic-1", offset: 120}, {name: "triadic-2", offset: 240}},
	Square:             {{name: baseStepName, offset: 0}, {name: "square-1", offset: 90}, {name: "square-2", offset: 180}, {name: "square-3", offset: 270}},
	Rectangle:          {{name: baseStepName, offset: 0}, {name: "rectangle-1", offset: 60}, {name: "rectangle-2", offset: 180}, {name: "rectangle-3", offset: 240}},
}

// Generate returns the colours of one scheme; monochromatic uses relmu’s nine-step OKLCH ramp on every wheel.
func Generate(w Wheel, c color.Color, scheme Scheme, munsell []color.Color) ([]Step, error) {
	if err := checkWheel(w, munsell); err != nil {
		return nil, err
	}
	if scheme == Monochromatic {
		return monochrome(c), nil
	}
	steps, ok := schemeSteps[scheme]
	if !ok {
		return nil, fmt.Errorf("unknown harmony scheme %q", scheme)
	}
	out := make([]Step, len(steps))
	for i, step := range steps {
		col, err := at(w, c, step.offset, munsell)
		if err != nil {
			return nil, err
		}
		out[i] = Step{Name: step.name, Color: col}
	}
	return out, nil
}

// WheelColors returns 24 colours at 15° steps around the input colour.
func WheelColors(w Wheel, c color.Color, munsell []color.Color) ([]Step, error) {
	if err := checkWheel(w, munsell); err != nil {
		return nil, err
	}
	out := make([]Step, 24)
	for i := range out {
		offset := float64(i * 15)
		col, err := at(w, c, offset, munsell)
		if err != nil {
			return nil, err
		}
		out[i] = Step{Name: fmt.Sprintf("h%03d", i*15), Color: col}
	}
	return out, nil
}

func checkWheel(w Wheel, munsell []color.Color) error {
	switch w {
	case OKLCH, RYB:
		return nil
	case Munsell:
		if len(munsell) < 2 {
			return fmt.Errorf("munsell wheel needs at least two installed colours")
		}
		return nil
	default:
		return fmt.Errorf("unknown harmony wheel %q", w)
	}
}

func at(w Wheel, c color.Color, offset float64, munsell []color.Color) (color.Color, error) {
	if offset == 0 {
		return c, nil
	}
	switch w {
	case OKLCH:
		return oklchAt(c, offset), nil
	case RYB:
		return rybAt(c, offset), nil
	case Munsell:
		return munsellAt(c, munsell, offset)
	default:
		return color.Color{}, fmt.Errorf("unknown harmony wheel %q", w)
	}
}

func oklchAt(c color.Color, offset float64) color.Color {
	if c.C <= color.Achromatic {
		return c
	}
	return color.OKLCH(c.L, c.C, normalizeHue(c.H+offset)).WithAlpha(c.Alpha())
}

var rybAnchors = [6][3]float64{
	{1, 0, 0}, // red
	{1, 1, 0}, // orange
	{0, 1, 0}, // yellow
	{0, 1, 1}, // green
	{0, 0, 1}, // blue
	{1, 0, 1}, // purple
}

type rybSurface struct {
	black, chroma float64
	angle         float64
}

// decomposeRYB separates black and chroma, then angles the chromatic hexagon with red at zero.
func decomposeRYB(c color.Color) (rybSurface, bool) {
	r, y, b := c.RYB()
	r, y, b = clamp01(r), clamp01(y), clamp01(b)
	lo, hi := math.Min(r, math.Min(y, b)), math.Max(r, math.Max(y, b))
	chroma := hi - lo
	if chroma <= 1e-9 {
		return rybSurface{}, false
	}
	s := [3]float64{(r - lo) / chroma, (y - lo) / chroma, (b - lo) / chroma}
	v := [3]float64{s[0] - 0.5, s[1] - 0.5, s[2] - 0.5}
	mean := (v[0] + v[1] + v[2]) / 3
	p := [3]float64{v[0] - mean, v[1] - mean, v[2] - mean}
	x := (p[0] - p[1]) / math.Sqrt2
	y2 := (p[0] + p[1] - 2*p[2]) / math.Sqrt(6)
	angle := normalizeHue(math.Atan2(y2, x)*180/math.Pi - 30)
	return rybSurface{black: lo, chroma: chroma, angle: angle}, true
}

// rybAt rotates within Sugita–Takahashi’s RYB cube, whose six anchors put red opposite green.
func rybAt(c color.Color, offset float64) color.Color {
	surface, ok := decomposeRYB(c)
	if !ok {
		return c
	}
	target := normalizeHue(surface.angle + offset)
	segment := int(math.Floor(target/60)) % len(rybAnchors)
	fraction := (target - float64(segment)*60) / 60
	next := (segment + 1) % len(rybAnchors)
	var rgb [3]float64
	for i := range 3 {
		value := rybAnchors[segment][i] + (rybAnchors[next][i]-rybAnchors[segment][i])*fraction
		rgb[i] = clamp01(surface.black + surface.chroma*value)
	}
	return color.FromRYB(rgb[0], rgb[1], rgb[2]).WithAlpha(c.Alpha())
}

// munsellAt interpolates between ordered user anchors, starting at the anchor nearest the input.
func munsellAt(c color.Color, anchors []color.Color, offset float64) (color.Color, error) {
	if len(anchors) < 2 {
		return color.Color{}, fmt.Errorf("munsell wheel needs at least two installed colours")
	}
	base, best := 0, math.Inf(1)
	for i, anchor := range anchors {
		if d := contrast.DeltaE00(c, anchor); d < best {
			base, best = i, d
		}
	}
	n := float64(len(anchors))
	pos := math.Mod(float64(base)+offset/360*n, n)
	if pos < 0 {
		pos += n
	}
	i := int(math.Floor(pos))
	fraction := pos - float64(i)
	next := (i + 1) % len(anchors)
	if fraction <= 1e-9 {
		return anchors[i].WithAlpha(c.Alpha()), nil
	}
	mixed, err := color.Mix(anchors[i], anchors[next], fraction, color.SpaceOKLCH)
	if err != nil {
		return color.Color{}, err
	}
	return mixed.WithAlpha(c.Alpha()), nil
}

func monochrome(c color.Color) []Step {
	ramp := scale.Ramp(c)
	out := make([]Step, len(ramp))
	for i, step := range ramp {
		out[i] = Step{Name: step.Name, Color: step.Color.WithAlpha(c.Alpha())}
	}
	return out
}

func normalizeHue(h float64) float64 {
	return math.Mod(math.Mod(h, 360)+360, 360)
}

func clamp01(v float64) float64 {
	return math.Min(math.Max(v, 0), 1)
}
