// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/rules"
)

func theme(t *testing.T, vocabYAML, paletteYAML string) (*Theme, error) {
	t.Helper()
	vocab, err := vocabulary.Parse([]byte(vocabYAML), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse([]byte(paletteYAML), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	return Resolve(p, Options{Vocabulary: vocab, Rules: rs})
}

func one(t *testing.T, vocabYAML, colorsYAML string) *Variant {
	t.Helper()
	th, err := theme(t, vocabYAML, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n"+colorsYAML)
	if err != nil {
		t.Fatal(err)
	}
	return th.Variants[0]
}

const bare = "version: 1\nwheel: 0\nachromatic: 0.02\n"

// A chain skips links nothing serves and names the link that answered.
func TestResolve_FallbackChain(t *testing.T) {
	v := one(t, bare+"fallback: {info: [blue, cyan, accent], accent: [fg]}\n", "      fg: {value: '#cccccc'}\n")
	c, err := v.Pick("info")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := v.Get("info")
	if c.Hex() != "#cccccc" || p.Source != "via accent" {
		t.Errorf("info = %s from %q", c.Hex(), p.Source)
	}
}

func TestResolve_MixSpace(t *testing.T) {
	v := one(t, bare, "      d: {value: 'mix(red, blue, 50)'}\n      s: {value: 'mix(red, blue, 50, srgb)'}\n")
	red, blue := color.MustParse("red"), color.MustParse("blue")
	for tag, space := range map[string]color.Space{"d": color.SpaceOKLab, "s": color.SpaceSRGB} {
		want, _ := color.Mix(red, blue, 0.5, space)
		if got, _ := v.Pick(tag); got.Hex() != want.Hex() {
			t.Errorf("%s = %s, want %s in %s", tag, got.Hex(), want.Hex(), space)
		}
	}
	if d, _ := v.Pick("d"); d.Hex() == func() string { s, _ := v.Pick("s"); return s.Hex() }() {
		t.Error("default space equals srgb")
	}
}

func TestResolve_Errors(t *testing.T) {
	v := one(t, bare+"fallback: {a: [b], b: [a]}\n", "      fg: {value: '#cccccc'}\n")
	if _, err := v.Pick("a"); err == nil || !strings.Contains(err.Error(), "tag cycle a → b → a") {
		t.Errorf("cycle: %v", err)
	}
	if _, err := v.Pick("nope"); err == nil || !strings.Contains(err.Error(), "nothing serves tag nope") {
		t.Errorf("unknown: %v", err)
	}
	_, err := theme(t, bare, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n      x: {value: y}\n      y: {value: x}\n")
	if err == nil || !strings.Contains(err.Error(), "refer to each other") {
		t.Errorf("colour cycle: %v", err)
	}
	_, err = theme(t, bare, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: nope, bright: s}\n    colors: {}\n")
	if err == nil || !strings.Contains(err.Error(), "soul normal names \"nope\"") {
		t.Errorf("soul: %v", err)
	}
}

// A declared colour serving a hue name suppresses the generated one; others are generated from the soul.
func TestGenerator_Suppressed(t *testing.T) {
	th := labTheme(t)
	dark := th.Variants[0]
	for tag, want := range map[string]string{"yellow": "amber = amber", "red": "generated: amber L/C at 27°", "bright-red": "generated: gold L/C at 27°"} {
		if _, err := dark.Pick(tag); err != nil {
			t.Fatal(err)
		}
		if p, _ := dark.Get(tag); p.Source != want {
			t.Errorf("%s from %q, want %q", tag, p.Source, want)
		}
	}
}

// A borrowed colour is held to the borrowing tag’s gates: comment borrows fg-faint (dim) and must reach text.
func TestSolver_Borrowing(t *testing.T) {
	dark := labTheme(t).Variants[0]
	comment, err := dark.Pick("comment")
	if err != nil {
		t.Fatal(err)
	}
	faint, _ := dark.Pick("fg-faint")
	line, _ := dark.Pick("bg-line")
	p, _ := dark.Get("comment")
	if p.Source != "via fg-faint" || comment == faint || contrast.WCAG(comment, line) < 4.5 {
		t.Errorf("comment %s via %q, fg-faint %s, WCAG on bg-line %.2f", comment.Hex(), p.Source, faint.Hex(), contrast.WCAG(comment, line))
	}
}

// A third variant with stricter floors builds beside the other two.
func TestVariants_HighContrast(t *testing.T) {
	th := labTheme(t)
	p, err := Load(labDir + "deus.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dark, _ := p.Variants.Get("dark")
	dark.Floors = map[string]FloorSpec{"dim": {WCAG: 7, APCA: 75}}
	p.Variants = append(p.Variants, Entry[VariantSpec]{"dark-high-contrast", dark})
	th2, err := Resolve(p, Options{Vocabulary: th.vocab, Rules: mustRules(t)})
	if err != nil {
		t.Fatal(err)
	}
	if len(th2.Variants) != 3 {
		t.Fatalf("%d variants", len(th2.Variants))
	}
	normal, _ := th2.Variants[0].Pick("fg-faint")
	high, _ := th2.Variants[2].Pick("fg-faint")
	bg, _ := th2.Variants[2].Background()
	if contrast.WCAG(high, bg) < 7 || contrast.WCAG(normal, bg) >= 7 {
		t.Errorf("fg-faint WCAG: dark %.2f, high contrast %.2f", contrast.WCAG(normal, bg), contrast.WCAG(high, bg))
	}
}

func mustRules(t *testing.T) *rules.Set {
	t.Helper()
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// Body contrast on mid grey is unreachable: best effort, reported as a failure.
func TestSolver_Infeasible(t *testing.T) {
	th, err := theme(t, bare+"tiers: {fg: body}\n", "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n")
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	if _, err := v.Pick("fg"); err != nil {
		t.Fatal(err)
	}
	r, err := th.Report()
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Nudges) == 0 || !strings.Contains(v.Nudges[0].Note, "no lightness passes") || r.Failures == 0 {
		t.Errorf("nudges %v, failures %d", v.Nudges, r.Failures)
	}
	if !strings.Contains(r.Markdown(), "| fg |") || !strings.Contains(r.Markdown(), "| body | NO |") {
		t.Errorf("report lacks the failing row:\n%s", r.Markdown())
	}
}

// Faithful keeps a failing colour as declared, nudges nothing, and the report still counts the failure.
func TestResolve_Faithful(t *testing.T) {
	vocab, err := vocabulary.Parse([]byte(bare+"tiers: {fg: body}\n"), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse([]byte("version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#888888'}\n"), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	th, err := Resolve(p, Options{Vocabulary: vocab, Rules: mustRules(t), Faithful: true})
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	c, err := v.Pick("fg")
	if err != nil {
		t.Fatal(err)
	}
	r, err := th.Report()
	if err != nil {
		t.Fatal(err)
	}
	if c.Hex() != "#888888" || len(v.Nudges) != 0 || r.Failures != 1 {
		t.Errorf("fg %s, nudges %v, failures %d", c.Hex(), v.Nudges, r.Failures)
	}
	if !v.Serves("fg") || v.Serves("fg-muted") {
		t.Errorf("Serves(fg) %v, Serves(fg-muted) %v", v.Serves("fg"), v.Serves("fg-muted"))
	}
}

// A soft pair out of reach keeps the hard tier and the closest soft margin.
func TestSolver_SoftShort(t *testing.T) {
	v := one(t, bare+"tiers: {fg: legible}\npairs: [{fg: fg, bg: bg, tier: body}]\n", "      bg: {value: '#777777'}\n      fg: {value: '#999999'}\n")
	c, err := v.Pick("fg")
	if err != nil {
		t.Fatal(err)
	}
	bg, _ := v.Pick("bg")
	last := v.Nudges[len(v.Nudges)-1]
	if !strings.Contains(last.Note, "soft rules short") || contrast.WCAG(c, bg) < 3 {
		t.Errorf("nudge %v, WCAG %.2f", last, contrast.WCAG(c, bg))
	}
}

// A wheel step is served by a declared colour on it, else generated from the soul.
func TestResolve_Wheel(t *testing.T) {
	v := one(t, "version: 1\nwheel: 15\nachromatic: 0.02\n", "      amber: {value: 'oklch(70% 0.12 80)'}\n")
	if _, err := v.Pick("h075"); err != nil {
		t.Fatal(err)
	}
	if p, _ := v.Get("h075"); p.Source != "nearest wheel step of amber" {
		t.Errorf("h075 from %q", p.Source)
	}
	c, err := v.Pick("h240")
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := v.Get("h240"); p.Source != "generated: s L/C at 240°" || c.H != 240 {
		t.Errorf("h240 = %v from %q", c, p.Source)
	}
}

// A colour outside the theme’s gamut is mapped and recorded before the gate; one on its edge is kept.
func TestResolve_GamutMapping(t *testing.T) {
	src := "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    soul: {normal: s, bright: s}\n    colors:\n" +
		"      edge: {value: 'color(srgb 1 0 0)'}\n      past: {value: 'color(srgb 1.001 0 0)'}\n      p3: {value: 'color(display-p3 1 0 0)'}\n"
	vocab, err := vocabulary.Parse([]byte(bare), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse([]byte(src), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		space  *color.RGBSpace
		mapped []string
	}{{nil, []string{"past", "p3"}}, {color.DisplayP3, nil}} {
		th, err := Resolve(p, Options{Vocabulary: vocab, Rules: rs, Gamut: tc.space})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range th.Variants[0].Mappings {
			got = append(got, m.Tag)
			if m.DeltaE <= 0 {
				t.Errorf("%s: mapping %s has ΔE %v", th.Gamut().Name, m.Tag, m.DeltaE)
			}
		}
		if strings.Join(got, ",") != strings.Join(tc.mapped, ",") {
			t.Errorf("%s: mapped %v, want %v", th.Gamut().Name, got, tc.mapped)
		}
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		if md := r.Markdown(); strings.Contains(md, "Mapped into") != (len(tc.mapped) > 0) {
			t.Errorf("%s: report mapping section wrong:\n%s", th.Gamut().Name, md)
		}
	}
}
