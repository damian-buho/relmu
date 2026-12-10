// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// Deficiencies are the colour-vision types Simulate takes, in report order.
var Deficiencies = []string{"protan", "deutan", "tritan"}

// machadoSteps is how many severities the table holds per type: 0.0, 0.1 … 1.0.
const machadoSteps = 11

//go:embed machado-2009.csv
var machadoCSV string

var machado = parseMachado(machadoCSV)

func parseMachado(src string) map[string][machadoSteps][9]float64 {
	out := map[string][machadoSteps][9]float64{}
	lines := strings.Split(strings.TrimSpace(src), "\n")
	for n, line := range lines[1:] {
		f := strings.Split(line, ",")
		if len(f) != 11 {
			panic(fmt.Sprintf("contrast: Machado line %d has %d fields", n+2, len(f)))
		}
		sev, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			panic(fmt.Sprintf("contrast: Machado line %d: %v", n+2, err))
		}
		rows := out[f[0]]
		step := int(sev*10 + 0.5)
		for i, s := range f[2:] {
			if rows[step][i], err = strconv.ParseFloat(s, 64); err != nil {
				panic(fmt.Sprintf("contrast: Machado line %d: %v", n+2, err))
			}
		}
		out[f[0]] = rows
	}
	return out
}

// Simulate shows c as seen with a colour-vision deficiency (protan, deutan or tritan) at severity 0…1, by Machado,
// Oliveira and Fernandes (2009) on linear sRGB; severities between the published tenths interpolate linearly.
func Simulate(c color.Color, deficiency string, severity float64) (color.Color, error) {
	rows, ok := machado[deficiency]
	if !ok {
		return color.Color{}, fmt.Errorf("colour-vision type %q is not one of %s", deficiency, strings.Join(Deficiencies, ", "))
	}
	if severity < 0 || severity > 1 {
		return color.Color{}, fmt.Errorf("severity %g is outside 0…1", severity)
	}
	lo := min(int(severity*10), machadoSteps-2)
	t := severity*10 - float64(lo)
	var m [9]float64
	for i := range m {
		m[i] = rows[lo][i]*(1-t) + rows[lo+1][i]*t
	}
	r, g, b := c.LinearSRGB()
	return color.FromLinearSRGB(m[0]*r+m[1]*g+m[2]*b, m[3]*r+m[4]*g+m[5]*b, m[6]*r+m[7]*g+m[8]*b), nil
}
