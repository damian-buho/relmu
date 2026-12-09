// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
)

// Tier is a named contrast floor: a pair passes when both its WCAG ratio and its |Lc| reach the floor.
type Tier struct {
	Name string  `json:"name"`
	WCAG float64 `json:"wcag"`
	APCA float64 `json:"apca"`
}

// Tiers are the default floors, strictest first.
var Tiers = []Tier{
	{Name: "body", WCAG: 7, APCA: 75},
	{Name: "text", WCAG: 4.5, APCA: 60},
	{Name: "dim", WCAG: 3, APCA: 45},
	{Name: "legible", WCAG: 3, APCA: 30},
}

// TierByName finds a default tier.
func TierByName(name string) (Tier, error) {
	for _, t := range Tiers {
		if t.Name == name {
			return t, nil
		}
	}
	return Tier{}, fmt.Errorf("unknown tier %q, expected body, text, dim or legible", name)
}

// Meets reports whether a measured WCAG ratio and signed Lc reach the tier.
func (t Tier) Meets(ratio, lc float64) bool { return ratio >= t.WCAG && Abs(lc) >= t.APCA }

// Passes measures fg on bg and reports whether the pair reaches the tier.
func (t Tier) Passes(fg, bg color.Color) bool { return t.Meets(WCAG(fg, bg), APCA(fg, bg)) }

// Strictest returns the strictest default tier the pair reaches, and false when it reaches none.
func Strictest(fg, bg color.Color) (Tier, bool) {
	ratio, lc := WCAG(fg, bg), APCA(fg, bg)
	for _, t := range Tiers {
		if t.Meets(ratio, lc) {
			return t, true
		}
	}
	return Tier{}, false
}
