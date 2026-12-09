// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package scale builds lightness ramps, contrast-targeted ramps and gradients at a colour’s hue and chroma.
package scale

import (
	"fmt"
	"math"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

// Step is one named stop of a ramp.
type Step struct {
	Name  string      `json:"name"`
	Color color.Color `json:"-"`
}

// RampTop and RampBottom are the OKLCH lightness of steps 100 and 900; the steps between are evenly spaced.
const (
	RampTop    = 0.95
	RampBottom = 0.25
)

// lightnessSteps is the resolution ToContrast scans the lightness axis at.
const lightnessSteps = 1000

// Ramp returns steps 100…900 at the colour’s hue and chroma, lightness falling evenly, chroma clipped into sRGB.
func Ramp(c color.Color) []Step {
	out := make([]Step, 9)
	for i := range out {
		l := RampTop - float64(i)*(RampTop-RampBottom)/8
		out[i] = Step{Name: fmt.Sprintf("%d", (i+1)*100), Color: gamut.ClipChroma(color.OKLCH(l, c.C, c.H))}
	}
	return out
}

// ToContrast returns the lightness nearest the colour’s own whose WCAG ratio on bg reaches ratio; hue kept, chroma clipped.
func ToContrast(c, bg color.Color, ratio float64) (color.Color, error) {
	if own := gamut.ClipChroma(c); contrast.WCAG(own, bg) >= ratio {
		return own, nil
	}
	best, found := color.Color{}, false
	for i := 0; i <= lightnessSteps; i++ {
		cand := gamut.ClipChroma(color.OKLCH(float64(i)/lightnessSteps, c.C, c.H))
		if contrast.WCAG(cand, bg) < ratio {
			continue
		}
		if !found || math.Abs(cand.L-c.L) < math.Abs(best.L-c.L) {
			best, found = cand, true
		}
	}
	if !found {
		return color.Color{}, fmt.Errorf("no lightness of %s reaches WCAG %v on %s", c, ratio, bg)
	}
	return best, nil
}

// ContrastRamp returns one colour per target ratio on bg, each from ToContrast.
func ContrastRamp(c, bg color.Color, ratios []float64) ([]color.Color, error) {
	out := make([]color.Color, len(ratios))
	for i, r := range ratios {
		var err error
		if out[i], err = ToContrast(c, bg, r); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Gradient returns n ≥ 2 evenly spaced stops from a to b, mixed in space.
func Gradient(a, b color.Color, n int, space color.Space) ([]color.Color, error) {
	if n < 2 {
		return nil, fmt.Errorf("a gradient needs at least 2 stops, got %d", n)
	}
	out := make([]color.Color, n)
	for i := range out {
		var err error
		if out[i], err = color.Mix(a, b, float64(i)/float64(n-1), space); err != nil {
			return nil, err
		}
	}
	return out, nil
}
