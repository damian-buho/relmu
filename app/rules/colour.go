// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package rules evaluates CEL rule packs (metrics and hard or soft gates) over colours.
package rules

import (
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// LCH is a lightness, chroma and hue triple.
type LCH struct {
	L float64 `json:"l"`
	C float64 `json:"c"`
	H float64 `json:"h"`
}

// Lab is a lightness and two opponent axes.
type Lab struct {
	L float64 `json:"l"`
	A float64 `json:"a"`
	B float64 `json:"b"`
}

// RGB is encoded sRGB, 0…1 per channel, unclamped.
type RGB struct {
	R float64 `json:"r"`
	G float64 `json:"g"`
	B float64 `json:"b"`
}

// Colour is the CEL view of a colour: every field a rule may read.
type Colour struct {
	OKLCH LCH         `json:"oklch"`
	OKLab Lab         `json:"oklab"`
	Lab   Lab         `json:"lab"`
	LCh   LCH         `json:"lch"`
	RGB   RGB         `json:"rgb"`
	Y     float64     `json:"y"`
	Hex   string      `json:"hex"`
	c     color.Color `json:"-"`
}

// NewColour fills every field of the CEL view from c.
func NewColour(c color.Color) *Colour {
	ol, oa, ob := c.OKLab()
	l, a, b := c.Lab()
	_, lc, lh := c.LCh()
	r, g, bl := c.SRGB()
	return &Colour{
		OKLCH: LCH{c.L, c.C, c.H},
		OKLab: Lab{ol, oa, ob},
		Lab:   Lab{l, a, b},
		LCh:   LCH{l, lc, lh},
		RGB:   RGB{r, g, bl},
		Y:     contrast.Luminance(c),
		Hex:   c.Hex(),
		c:     c,
	}
}

// Color returns the colour the view was built from.
func (c *Colour) Color() color.Color { return c.c }
