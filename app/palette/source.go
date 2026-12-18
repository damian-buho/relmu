// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"strconv"
	"strings"
)

// Source kinds: where a tag’s colour comes from.
const (
	SourceDeclared  = "declared"
	SourceServedBy  = "served-by"
	SourceFallback  = "fallback"
	SourceGenerated = "generated"
	SourceMix       = "mix"
	SourceStat      = "stat"
)

// Source says where a tag’s colour comes from, as data a script can read.
type Source struct {
	// Kind is declared (a variant colour named as the tag), served-by (a colour serving it), fallback, generated or mix.
	Kind string `json:"kind"`
	// Color is the variant colour that declares or serves the tag.
	Color string `json:"color,omitempty"`
	// Value is the declared colour’s value as written: a colour name, a CSS colour or a mix().
	Value string `json:"value,omitempty"`
	// Wheel is set when a colour serves a wheel tag by sitting on its step.
	Wheel bool `json:"wheel,omitempty"`
	// Tag is the tag a fallback borrows.
	Tag string `json:"tag,omitempty"`
	// Tone is the palette colour a generated colour takes its lightness and chroma from.
	Tone string `json:"tone,omitempty"`
	// Hue is the hue angle of a generated colour, in degrees.
	Hue *float64 `json:"hue,omitempty"`
	// Mix holds the inputs of a mix() fallback or declared value.
	Mix *MixSource `json:"mix,omitempty"`
}

// MixSource is a mix(a, b, percent, space) expression: percent of b in a.
type MixSource struct {
	A       string  `json:"a"`
	B       string  `json:"b"`
	Percent float64 `json:"percent"`
	Space   string  `json:"space"`
}

// parseMix reads a mix() expression into its inputs, or nil when s is none.
func parseMix(s string) *MixSource {
	name, args, ok := call(s)
	if !ok || name != SourceMix || len(args) < 3 || len(args) > 4 {
		return nil
	}
	p, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(args[2]), "%")), 64)
	if err != nil {
		return nil
	}
	space := string(DefaultMixSpace)
	if len(args) == 4 && args[3] != "" {
		space = args[3]
	}
	return &MixSource{A: args[0], B: args[1], Percent: p, Space: space}
}

func declaredSource(name, value string, tag string) Source {
	kind := SourceDeclared
	if name != tag {
		kind = SourceServedBy
	}
	return Source{Kind: kind, Color: name, Value: value, Mix: parseMix(value)}
}

func generatedSource(tone string, hue float64) Source {
	return Source{Kind: SourceGenerated, Tone: tone, Hue: &hue}
}

// String is the source in the report’s words.
func (s Source) String() string {
	switch s.Kind {
	case SourceDeclared, SourceServedBy:
		if s.Wheel {
			return "nearest wheel step of " + s.Color
		}
		return s.Color + " = " + s.Value
	case SourceFallback:
		return "via " + s.Tag
	case SourceGenerated:
		return fmt.Sprintf("generated: %s L/C at %s°", s.Tone, strconv.FormatFloat(*s.Hue, 'f', -1, 64))
	case SourceMix:
		return fmt.Sprintf("mix(%s, %s, %s, %s)", s.Mix.A, s.Mix.B, strconv.FormatFloat(s.Mix.Percent, 'f', -1, 64), s.Mix.Space)
	case SourceStat:
		return s.Tag + ": " + s.Color
	}
	return s.Kind
}
