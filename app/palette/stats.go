// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"math"
	"slices"

	"kiota.ch/damian-buho/relmu/color"
)

// Stat names choose one of the palette’s colours by a property, for a fallback such as hue(most-saturated, red).
const (
	StatMostSaturated = "most-saturated"
	StatMostBright    = "most-bright"
	StatMostDark      = "most-dark"
	StatWarmest       = "warmest"
	StatCoolest       = "coolest"
)

// statNames is every stat, in the order the docs list them.
var statNames = []string{StatMostSaturated, StatMostBright, StatMostDark, StatWarmest, StatCoolest}

// isStat reports whether tag names a stat picker.
func isStat(tag string) bool { return slices.Contains(statNames, tag) }

// stat picks the palette colour with the highest score for name; ties keep declaration order.
func (v *Variant) stat(name string) (color.Color, string, error) {
	candidates := v.palette
	if len(candidates) == 0 {
		return color.Color{}, "", fmt.Errorf("variant %s: %s needs a palette colour to choose from", v.Name, name)
	}
	best := candidates[0]
	for _, e := range candidates[1:] {
		if statScore(name, e.Value) > statScore(name, best.Value) {
			best = e
		}
	}
	v.theme.log.Info("stat picked", "variant", v.Name, "stat", name, "colour", best.Key, "hex", best.Value.Hex())
	return best.Value, best.Key, nil
}

// statScore ranks c for a stat; higher wins.
func statScore(name string, c color.Color) float64 {
	switch name {
	case StatMostSaturated:
		return c.C
	case StatMostBright:
		return c.L
	case StatMostDark:
		return -c.L
	case StatWarmest:
		return -hueGap(c.H, 55)
	case StatCoolest:
		return -hueGap(c.H, 250)
	}
	return math.Inf(-1)
}

// hueGap is the shortest angle between two hues.
func hueGap(a, b float64) float64 {
	d := math.Abs(math.Mod(a-b, 360))
	return math.Min(d, 360-d)
}
