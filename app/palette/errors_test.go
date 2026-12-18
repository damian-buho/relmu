// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// With the embedded vocabulary, build resolves 82 tags, each once.
func TestTags_EveryTagOnce(t *testing.T) {
	th := deusTheme(t)
	tags := th.Tags()
	if len(tags) != 82 || tags[0] != "bg-darker" || !slices.Contains(tags, "bg") || !slices.Contains(tags, "diff-added-bg") {
		t.Errorf("%d tags: %v", len(tags), tags)
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		if seen[tag] {
			t.Errorf("%s listed twice", tag)
		}
		seen[tag] = true
	}
	for _, v := range th.Variants {
		if err := v.PickAll(tags); err != nil {
			t.Fatal(err)
		}
		if got := v.Picked(); !slices.Equal(got, slices.Sorted(slices.Values(tags))) {
			t.Errorf("%s picked %d tags", v.Name, len(got))
		}
	}
}

func TestParse_Errors(t *testing.T) {
	const ok = "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v: {kind: dark, tone: {normal: s, bright: s}, colors: {}}\n"
	cases := map[string]string{
		strings.Replace(ok, "version: 1", "version: 2", 1):                 "version 2",
		strings.Replace(ok, "name: t\n", "", 1):                            "name and at least one variant",
		strings.Replace(ok, "kind: dark", "kind: dim", 1):                  "kind \"dim\"",
		strings.Replace(ok, "colors: {}", "colors: [a]", 1):                "expected a mapping",
		strings.Replace(ok, "{s: '#808080'}", "{s: '#808080', s: red}", 1): "duplicate key",
		ok + "extra: 1\n": "field extra not found",
		strings.Replace(ok, "kind: dark,", "kind: dark, foo: 1,", 1):                  "field foo not found in type palette.VariantSpec",
		strings.Replace(ok, "colors: {}", "colors: {x: {value: s, serve: [red]}}", 1): "field serve not found in type palette.ColorSpec",
		strings.Replace(ok, "tone: {normal: s", "tone: {normall: s", 1):               "field normall not found in type palette.Tone",
		"# nothing\n": `empty, expected a palette`,
		strings.Replace(ok, "tone: {normal: s, bright: s}, ", "", 1): `tone needs normal and bright, got "" and ""`,
		strings.Replace(ok, "bright: s", "bright: ''", 1):            `tone needs normal and bright, got "s" and ""`,
	}
	for in, want := range cases {
		if _, err := Parse([]byte(in), "t"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", in, err, want)
		}
	}
	if _, err := Load("/nonexistent/p.yaml"); err == nil {
		t.Error("missing file loaded")
	}
}

// unknownNope is the message an unresolvable name gives.
const unknownNope = "unknown nope"

func TestEvaluate_Errors(t *testing.T) {
	cases := map[string]string{
		"mix(a, b)":                "expected mix(a, b, percent",
		"mix(a, b, 50, lab)":       "unknown mix space",
		"mix(a, b, 150)":           "outside 0…1",
		"mix(nope, b, 50)":         unknownNope,
		"mix(a, nope, 50)":         unknownNope,
		"hue(a)":                   "expected hue(a, b)",
		"hue(a, b, c)":             "expected hue(a, b)",
		"hue(nope, b)":             unknownNope,
		"hue(a, nope)":             unknownNope,
		"hue(a, mix(nope, b, 50))": unknownNope,
		"lightness(a)":             "expected lightness(a, b)",
		"lightness(a, b, c)":       "expected lightness(a, b)",
		"chroma(nope, b)":          unknownNope,
		"alpha(a, nope)":           unknownNope,
		"oklch(1 2":                "",
	}
	for expr, want := range cases {
		_, err := evaluate(expr, func(n string) (color.Color, error) {
			if n == "nope" {
				return color.Color{}, fmt.Errorf("unknown %s", n)
			}
			return color.MustParse("gold"), nil
		}, nil)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", expr, err, want)
		}
	}
}

// A tag or pair whose tier no pack or floors entry defines fails at load.
func TestResolve_UnknownTier(t *testing.T) {
	const pal = "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v: {kind: dark, tone: {normal: s, bright: s}, colors: {}}\n"
	if _, err := theme(t, bare+"tiers: {fg: shiny}\n", pal); err == nil || !strings.Contains(err.Error(), "tier \"shiny\"") {
		t.Errorf("tag tier: %v", err)
	}
	if _, err := theme(t, bare+"pairs: [{fg: fg, bg: bg, tier: shiny}]\n", pal); err == nil || !strings.Contains(err.Error(), "unknown tier \"shiny\"") {
		t.Errorf("pair tier: %v", err)
	}
	if _, err := theme(t, bare, strings.Replace(pal, "colors: {s: '#808080'}", "colors: {s: 'oklch(1 2'}", 1)); err == nil || !strings.Contains(err.Error(), "colour s") {
		t.Errorf("base colour: %v", err)
	}
	if _, err := theme(t, bare, strings.Replace(pal, "colors: {}", "colors: {x: {value: 'mix(s, nope, 5)'}}", 1)); err == nil || !strings.Contains(err.Error(), "names unknown \"nope\"") {
		t.Errorf("variant colour: %v", err)
	}
}
