// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package importtest resolves imported palettes faithfully and checks the colour each tag answers.
package importtest

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// Fixture reads testdata/<dir>/<name> from the module root.
func Fixture(t *testing.T, dir, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	data, err := os.ReadFile(filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "testdata", dir, name)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Resolve resolves p with the embedded vocabulary and rule packs, keeping every colour as declared.
func Resolve(t *testing.T, p *palette.Palette) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs, Faithful: true})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// Expect checks that each tag of the variant answers its colour within ΔE 0.001.
func Expect(t *testing.T, th *palette.Theme, variant string, want map[string]string) {
	t.Helper()
	for _, v := range th.Variants {
		if v.Name != variant {
			continue
		}
		for tag, hex := range want {
			got, err := v.Pick(tag)
			if err != nil {
				t.Errorf("%s %s: %v", variant, tag, err)
				continue
			}
			want := color.MustParse(hex)
			if d := contrast.DeltaEOK(got, want); d >= 0.001 || math.Abs(got.Alpha()-want.Alpha()) > 0.001 {
				t.Errorf("%s %s = %s (alpha %.3f), want %s (alpha %.3f, ΔE %.4f)", variant, tag, got.Hex(), got.Alpha(), hex, want.Alpha(), d)
			}
		}
		return
	}
	t.Errorf("no variant %s", variant)
}
