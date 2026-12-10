// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package gamut

import (
	"math"
	"sort"

	"kiota.ch/damian-buho/relmu/color"
)

// Spaces are the RGB gamuts relmu checks, narrowest first by CIE 1931 xy triangle area.
var Spaces = byArea(color.SRGBSpace, color.DisplayP3, color.DCIP3, color.A98RGB, color.Rec2020, color.ProPhotoRGB, color.ACEScg)

// In reports whether every encoded channel of c in space s lies within 0…1 widened by eps.
func In(c color.Color, s *color.RGBSpace, eps float64) bool {
	r, g, b := c.In(s)
	for _, x := range [3]float64{r, g, b} {
		if x < -eps || x > 1+eps {
			return false
		}
	}
	return true
}

// Smallest is the narrowest of Spaces holding c within Eps, or nil when none does.
func Smallest(c color.Color) *color.RGBSpace {
	for _, s := range Spaces {
		if In(c, s, Eps) {
			return s
		}
	}
	return nil
}

// Lookup returns the space of Spaces with that name, or nil.
func Lookup(name string) *color.RGBSpace {
	for _, s := range Spaces {
		if s.Name == name {
			return s
		}
	}
	return nil
}

// Area is the CIE 1931 xy area of the triangle spanned by the space’s primaries.
func Area(s *color.RGBSpace) float64 {
	return math.Abs(s.R[0]*(s.G[1]-s.B[1])+s.G[0]*(s.B[1]-s.R[1])+s.B[0]*(s.R[1]-s.G[1])) / 2
}

func byArea(spaces ...*color.RGBSpace) []*color.RGBSpace {
	sort.SliceStable(spaces, func(i, j int) bool { return Area(spaces[i]) < Area(spaces[j]) })
	return spaces
}
