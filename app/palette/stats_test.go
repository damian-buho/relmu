// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

const statPalette = `version: 1
name: t
colors:
  vivid: '#ff0000'
  ember: '#804000'
  sky: '#004080'
  snow: '#f0f0f0'
  ink: '#101010'
variants:
  v:
    kind: dark
    tone: {normal: snow, bright: snow}
    colors: {}
`

// Each stat picks the palette colour that wins its property, and records which one.
func TestStat_PicksByProperty(t *testing.T) {
	th, err := theme(t, bare, statPalette)
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	for stat, want := range map[string]string{
		StatMostSaturated: "vivid",
		StatMostBright:    "snow",
		StatMostDark:      "ink",
		StatWarmest:       "ember",
		StatCoolest:       "sky",
	} {
		c, err := v.Pick(stat)
		if err != nil {
			t.Fatalf("%s: %v", stat, err)
		}
		p, _ := v.Get(stat)
		if p.Source.Kind != SourceStat || p.Source.Color != want || p.Source.String() != stat+": "+want {
			t.Errorf("%s picked %q from %q, want %s", stat, p.Source.Color, p.Source, want)
		}
		if c.C < 0 {
			t.Errorf("%s = %v", stat, c)
		}
	}
}

// A palette colour named like a stat wins over the stat, as any served tag does.
func TestStat_ADeclaredTagWins(t *testing.T) {
	th, err := theme(t, bare, `version: 1
name: t
colors:
  most-bright: '#123456'
  snow: '#f0f0f0'
variants:
  v:
    kind: dark
    tone: {normal: snow, bright: snow}
    colors:
      most-bright: {value: most-bright}
`)
	if err != nil {
		t.Fatal(err)
	}
	c, err := th.Variants[0].Pick(StatMostBright)
	if err != nil {
		t.Fatal(err)
	}
	if c.Hex() != "#123456" {
		t.Errorf("most-bright = %s, want the declared #123456", c.Hex())
	}
}

// A stat works inside a fallback expression and inside a declared value.
func TestStat_InsideExpressions(t *testing.T) {
	vivid := color.MustParse("#7a8a7a")
	vocab := bare + "hues: [{name: brand, centre: 123}]\nfallback: {x: ['hue(most-saturated, brand)']}\n"
	for name, c := range map[string]struct{ tag, colors string }{
		"fallback": {"x", "      d: {value: snow}\n"},
		"declared": {"d", "      d: {value: 'hue(most-saturated, brand)'}\n"},
	} {
		th, err := theme(t, vocab, `version: 1
name: t
colors: {vivid: '#7a8a7a', snow: '#f0f0f0'}
variants:
  v:
    kind: dark
    tone: {normal: snow, bright: snow}
    colors:
`+c.colors)
		if err != nil {
			t.Fatal(err)
		}
		got, err := th.Variants[0].Pick(c.tag)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if math.Abs(got.H-123) > 1e-12 || math.Abs(got.C-vivid.C) > 1e-12 {
			t.Errorf("%s: hue %v chroma %v, want 123 and %v", name, got.H, got.C, vivid.C)
		}
	}
}

// Equal scores keep the palette’s declaration order.
func TestStat_TieKeepsDeclarationOrder(t *testing.T) {
	th, err := theme(t, bare, `version: 1
name: t
colors:
  a: '#808080'
  b: '#808080'
variants:
  v:
    kind: dark
    tone: {normal: a, bright: a}
    colors: {}
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := th.Variants[0].Pick(StatMostBright); err != nil {
		t.Fatal(err)
	}
	p, _ := th.Variants[0].Get(StatMostBright)
	if p.Source.Color != "a" {
		t.Errorf("tie picked %q, want a", p.Source.Color)
	}
}
