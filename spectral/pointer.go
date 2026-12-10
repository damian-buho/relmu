// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// IlluminantC is the CIE 015 chromaticity of illuminant C, 2° observer, under which Pointer measured.
var IlluminantC = [2]float64{0.31006, 0.31616}

// Pointer grid: lightness 15…90 in steps of 5, hue 0…350 in steps of 10.
const (
	pointerMinL  = 15
	pointerMaxL  = 90
	pointerStepL = 5
	pointerStepH = 10
	pointerHues  = 360 / pointerStepH
)

//go:embed pointer-1980.csv
var pointerCSV string

// pointer holds the maximum CIE C*ab of real surface colours by lightness row and hue column.
var pointer = parsePointer(pointerCSV)

func parsePointer(src string) [][pointerHues]float64 {
	rows := make([][pointerHues]float64, (pointerMaxL-pointerMinL)/pointerStepL+1)
	seen := 0
	for n, line := range strings.Split(strings.TrimSpace(src), "\n") {
		f := strings.Split(strings.TrimSpace(line), ",")
		if len(f) != 3 {
			panic(fmt.Sprintf("spectral: Pointer line %d: %q", n+1, line))
		}
		var v [3]float64
		for j := range v {
			x, err := strconv.ParseFloat(f[j], 64)
			if err != nil {
				panic(fmt.Sprintf("spectral: Pointer line %d: %q", n+1, line))
			}
			v[j] = x
		}
		r, h := (int(v[0])-pointerMinL)/pointerStepL, int(v[2])/pointerStepH
		rows[r][h] = v[1]
		seen++
	}
	if seen != len(rows)*pointerHues {
		panic(fmt.Sprintf("spectral: Pointer table has %d entries", seen))
	}
	return rows
}

// PointerChroma is the largest CIE C*ab (illuminant C) a real surface reaches at lightness l and hue h, bilinear
// between the table’s points; l is clamped to 15…90, the measured range.
func PointerChroma(l, h float64) float64 {
	l = math.Min(math.Max(l, pointerMinL), pointerMaxL)
	rf := (l - pointerMinL) / pointerStepL
	r0 := int(math.Floor(rf))
	r1 := min(r0+1, len(pointer)-1)
	hf := math.Mod(math.Mod(h, 360)+360, 360) / pointerStepH
	h0 := int(math.Floor(hf)) % pointerHues
	h1 := (h0 + 1) % pointerHues
	tr, th := rf-float64(r0), hf-math.Floor(hf)
	lo := pointer[r0][h0] + th*(pointer[r0][h1]-pointer[r0][h0])
	hi := pointer[r1][h0] + th*(pointer[r1][h1]-pointer[r1][h0])
	return lo + tr*(hi-lo)
}

// InPointer reports whether c lies inside Pointer’s gamut of real surface colours (1980).
func InPointer(c color.Color) bool {
	l, ch, h := c.LChUnder(IlluminantC)
	return ch <= PointerChroma(l, h)
}
