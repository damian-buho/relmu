// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// modelRefsFile holds outside libraries’ outputs, one `model hex v1 v2 v3` row per line: culori 4.0.2, hsluv 1.0.1, material-color-utilities 0.3.0, color-convert 3.1.0, colorjs.io 0.6.1 (rec2020, lch) and colour-science 0.4.6.
const modelRefsFile = "testdata/model-refs.tsv"

type modelRef struct {
	model, hex string
	want       [3]float64
}

func modelRefs(t *testing.T) []modelRef {
	t.Helper()
	data, err := os.ReadFile(modelRefsFile)
	if err != nil {
		t.Fatal(err)
	}
	var out []modelRef
	for line := range strings.Lines(string(data)) {
		f := strings.Split(strings.TrimSpace(line), "\t")
		if len(f) != 5 {
			t.Fatalf("%s: %q has %d fields, want 5", modelRefsFile, line, len(f))
		}
		r := modelRef{model: f[0], hex: f[1]}
		for i := range 3 {
			if r.want[i], err = strconv.ParseFloat(f[2+i], 64); err != nil {
				t.Fatalf("%s: %q: %v", modelRefsFile, line, err)
			}
		}
		out = append(out, r)
	}
	return out
}

// modelTolerance is the absolute tolerance per model, sized by how far the reference’s own matrices sit from CSS Color 4’s.
var modelTolerance = map[string]float64{
	"lab": 1e-5, "lch": 1e-5,
	"dci-p3": 1e-4, "acescg": 1e-4, "xyy": 1e-4, "luv": 3e-4, "lchuv": 3e-4, "hunter-lab": 2e-4, "cam16-ucs": 1e-3,
	"hct": 1e-3, "okhsl": 1e-5, "okhsv": 1e-3, "jzazbz": 1e-3,
}

const (
	pastBlueCusp  = "the OKLab hue line leaves sRGB before reaching the blue primary, so S passes 1"
	materialWhite = "Material’s D65 white (95.047, 108.883) is not CSS’s, so its greys carry chroma"
)

// skipRefs are references that differ by definition, each with its reason.
var skipRefs = map[string]string{
	"okhsl #0000ff": pastBlueCusp,
	"okhsv #0000ff": pastBlueCusp,
	"hct #ffffff":   materialWhite,
	"hct #808080":   materialWhite,
}

func TestModels_MatchReferences(t *testing.T) {
	for _, r := range modelRefs(t) {
		m, ok := ModelByName(r.model)
		if !ok {
			t.Fatalf("no model %q", r.model)
		}
		c := MustParse(r.hex)
		got := m.To(c)
		tol, ok := modelTolerance[r.model]
		if !ok {
			tol = 1e-6
		}
		if _, skip := skipRefs[r.model+" "+r.hex]; skip {
			continue
		}
		grey := c.C <= Achromatic
		for i, want := range r.want {
			if grey && m.Components[i].Hue {
				continue
			}
			d := math.Abs(got[i] - want)
			if m.Components[i].Hue {
				d = math.Abs(math.Remainder(d, 360))
			}
			if d > tol*math.Max(1, math.Abs(want)) {
				t.Errorf("%s(%s)[%d] = %.10g, want %.10g (Δ %.2g)", r.model, r.hex, i, got[i], want, d)
			}
		}
	}
}
