// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package spectral holds the CIE 1931 2° observer and what follows from it: photon units, the spectral locus,
// dominant wavelength and purity, correlated colour temperature, Pointer’s gamut and a displayable rainbow.
package spectral

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// MinNM and MaxNM bound the CIE table, in nanometres.
const (
	MinNM = 360
	MaxNM = 830
)

//go:embed cie-xyz-1931-2deg.csv
var cmfCSV string

// cmf holds x̄ ȳ z̄ at every whole nanometre from MinNM.
var cmf = parseCMF(cmfCSV)

func parseCMF(src string) [][3]float64 {
	var out [][3]float64
	for i, line := range strings.Split(strings.TrimSpace(src), "\n") {
		f := strings.Split(strings.TrimSpace(line), ",")
		if len(f) != 4 {
			panic(fmt.Sprintf("spectral: CMF line %d has %d fields", i+1, len(f)))
		}
		var v [4]float64
		for j, s := range f {
			x, err := strconv.ParseFloat(s, 64)
			if err != nil {
				panic(fmt.Sprintf("spectral: CMF line %d: %v", i+1, err))
			}
			v[j] = x
		}
		if v[0] != float64(MinNM+i) {
			panic(fmt.Sprintf("spectral: CMF line %d is %v nm, want %d", i+1, v[0], MinNM+i))
		}
		out = append(out, [3]float64{v[1], v[2], v[3]})
	}
	if len(out) != MaxNM-MinNM+1 {
		panic(fmt.Sprintf("spectral: CMF has %d rows", len(out)))
	}
	return out
}

// CMF returns the CIE 1931 2° colour-matching functions at nm, linear between whole nanometres, and false outside
// MinNM…MaxNM.
func CMF(nm float64) (x, y, z float64, ok bool) {
	if !(nm >= MinNM && nm <= MaxNM) {
		return 0, 0, 0, false
	}
	i := int(math.Floor(nm)) - MinNM
	if i == len(cmf)-1 {
		return cmf[i][0], cmf[i][1], cmf[i][2], true
	}
	t := nm - math.Floor(nm)
	a, b := cmf[i], cmf[i+1]
	return a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1]), a[2] + t*(b[2]-a[2]), true
}
