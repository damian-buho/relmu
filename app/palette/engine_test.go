// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"math"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// Names the engine tests repeat.
const (
	redName  = "red"
	tealName = "teal"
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
	th, err := theme(t, vocabYAML, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n"+colorsYAML)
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
	if c.Hex() != "#cccccc" || p.Source.String() != "via accent" {
		t.Errorf("info = %s from %q", c.Hex(), p.Source)
	}
}

func TestResolve_MixSpace(t *testing.T) {
	v := one(t, bare, "      d: {value: 'mix(red, blue, 50)'}\n      s: {value: 'mix(red, blue, 50, srgb)'}\n")
	red, blue := color.MustParse(redName), color.MustParse("blue")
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

// A hue expression takes the vocabulary’s hue by name, and expressions nest.
func TestResolve_HueExpression(t *testing.T) {
	v := one(t, bare+"hues: [{name: brand, centre: 123}]\n", "      d: {value: 'lightness(hue(s, brand), #fff)'}\n")
	c, err := v.Pick("d")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(c.L-1) > 1e-12 || math.Abs(c.H-123) > 1e-12 {
		t.Errorf("L %v hue %v, want 1 and 123", c.L, c.H)
	}
}

// A fallback may derive a colour with hue(), and the source names the expression it borrowed.
func TestResolve_HueFallback(t *testing.T) {
	v := one(t, bare+"hues: [{name: brand, centre: 123}]\nfallback: {x: ['hue(d, brand)']}\n", "      d: {value: s}\n")
	c, err := v.Pick("x")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := v.Get("x")
	if math.Abs(c.H-123) > 1e-12 || p.Source.String() != "via hue(d, brand)" {
		t.Errorf("x = %v from %q, want hue 123 via hue(d, brand)", c.H, p.Source)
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
	_, err := theme(t, bare, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      x: {value: y}\n      y: {value: x}\n")
	if err == nil || !strings.Contains(err.Error(), "refer to each other") {
		t.Errorf("colour cycle: %v", err)
	}
	_, err = theme(t, bare, "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: nope, bright: s}\n    colors: {}\n")
	if err == nil || !strings.Contains(err.Error(), "tone normal names \"nope\"") {
		t.Errorf("tone: %v", err)
	}
}

// A declared colour serving a hue name suppresses the generated one; others are generated from the tone.
func TestGenerator_Suppressed(t *testing.T) {
	th := deusTheme(t)
	dark := th.Variants[0]
	for tag, want := range map[string]string{"yellow": "amber = amber", redName: "generated: amber L/C at 27°", "bright-red": "generated: gold L/C at 27°"} {
		if _, err := dark.Pick(tag); err != nil {
			t.Fatal(err)
		}
		if p, _ := dark.Get(tag); p.Source.String() != want {
			t.Errorf("%s from %q, want %q", tag, p.Source, want)
		}
	}
}

// A borrowed colour is held to the borrowing tag’s gates: comment borrows fg-faint (dim) and must reach text.
func TestSolver_Borrowing(t *testing.T) {
	dark := deusTheme(t).Variants[0]
	comment, err := dark.Pick("comment")
	if err != nil {
		t.Fatal(err)
	}
	faint, _ := dark.Pick("fg-faint")
	line, _ := dark.Pick("bg-line")
	p, _ := dark.Get("comment")
	if p.Source.String() != "via fg-faint" || comment == faint || contrast.WCAG(comment, line) < 4.5 {
		t.Errorf("comment %s via %q, fg-faint %s, WCAG on bg-line %.2f", comment.Hex(), p.Source, faint.Hex(), contrast.WCAG(comment, line))
	}
}

// A third variant with stricter floors builds beside the other two.
func TestVariants_HighContrast(t *testing.T) {
	th := deusTheme(t)
	p, err := Load(deusFile)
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
	th, err := theme(t, bare+"tiers: {fg: body}\n", "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#ffffff'}\n")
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
	if len(v.Adjustments) == 0 || !strings.Contains(v.Adjustments[0].Note, "no lightness passes") || r.Failures == 0 {
		t.Errorf("nudges %v, failures %d", v.Adjustments, r.Failures)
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
	p, err := Parse([]byte("version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#777777'}\n      fg: {value: '#888888'}\n"), "test-palette")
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
	if c.Hex() != "#888888" || len(v.Adjustments) != 0 || r.Failures != 1 {
		t.Errorf("fg %s, nudges %v, failures %d", c.Hex(), v.Adjustments, r.Failures)
	}
	if !v.Serves("fg") || v.Serves("fg-muted") {
		t.Errorf("Serves(fg) %v, Serves(fg-muted) %v", v.Serves("fg"), v.Serves("fg-muted"))
	}
}

// A soft pair out of reach keeps the hard tier and the closest soft margin; the fallback side moves, not the declared one.
func TestSolver_SoftShort(t *testing.T) {
	v := one(t, bare+"fallback: {fg-muted: [fg]}\ntiers: {fg-muted: legible}\npairs: [{fg: fg-muted, bg: bg, tier: body}]\n", "      bg: {value: '#777777'}\n      fg: {value: '#999999'}\n")
	c, err := v.Pick("fg-muted")
	if err != nil {
		t.Fatal(err)
	}
	bg, _ := v.Pick("bg")
	last := v.Adjustments[len(v.Adjustments)-1]
	if !strings.Contains(last.Note, "soft rules short") || contrast.WCAG(c, bg) < 3 {
		t.Errorf("nudge %v, WCAG %.2f", last, contrast.WCAG(c, bg))
	}
}

// A wheel step is served by a declared colour on it, else generated from the tone.
func TestResolve_Wheel(t *testing.T) {
	v := one(t, "version: 1\nwheel: 15\nachromatic: 0.02\n", "      amber: {value: 'oklch(70% 0.12 80)'}\n")
	if _, err := v.Pick("h075"); err != nil {
		t.Fatal(err)
	}
	if p, _ := v.Get("h075"); p.Source.String() != "nearest wheel step of amber" {
		t.Errorf("h075 from %q", p.Source)
	}
	c, err := v.Pick("h240")
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := v.Get("h240"); p.Source.String() != "generated: s L/C at 240°" || c.H != 240 {
		t.Errorf("h240 = %v from %q", c, p.Source)
	}
}

// A colour name one adjacent swap from a vocabulary tag warns, naming both; a custom name stays quiet.
func TestResolve_TypoWarning(t *testing.T) {
	vocab, err := vocabulary.Parse([]byte(bare+"fallback: {bg-panel: [bg], bg-line: [bg]}\n"), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	src := "version: 1\nname: t\ncolors: {bg-panle: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: bg-panle, bright: bg-panle}\n    colors:\n      bg-lien: {value: bg-panle}\n      ink: {value: bg-panle}\n"
	p, err := Parse([]byte(src), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if _, err := Resolve(p, Options{Vocabulary: vocab, Rules: rs, Warn: func(msg string) { got = append(got, msg) }}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !strings.Contains(got[0], "bg-panle") || !strings.Contains(got[0], "bg-panel") || !strings.Contains(got[1], "bg-lien") || !strings.Contains(got[1], "bg-line") {
		t.Errorf("warnings: %q", got)
	}
}

// A colour outside the theme’s gamut is mapped and recorded before the gate; one on its edge is kept.
func TestResolve_GamutMapping(t *testing.T) {
	src := "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n" +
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

const closeHues = bare + "hues:\n  - {name: teal, centre: 180}\n  - {name: cyan, centre: 200}\n"

func closePalette(colors string) string {
	return "version: 1\nname: t\ncolors: {s: 'oklch(80% 0.03 90)'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n" + colors
}

// distinct reports whether the distinctness gate passes two colours.
func distinct(t *testing.T, th *Theme, a, b color.Color) bool {
	t.Helper()
	n, err := th.failing(a, b)
	if err != nil {
		t.Fatal(err)
	}
	return n == 0
}

// Generated hues closer than the JND gain the least chroma that parts them: one step less still fails.
func TestSpread_RaisesGeneratedChromaToTheEdge(t *testing.T) {
	th, err := theme(t, closeHues, closePalette("      fg: {value: '#cccccc'}\n"))
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	teal, cyan := v.colors[tealName], v.colors["cyan"]
	if teal.C <= 0.03 || teal.C != cyan.C || !distinct(t, th, teal, cyan) {
		t.Fatalf("teal %v, cyan %v", teal, cyan)
	}
	less := func(c color.Color) color.Color { return color.OKLCH(c.L, c.C-spreadStep, c.H) }
	if distinct(t, th, less(teal), less(cyan)) {
		t.Errorf("chroma %.4f also passes: not the least", teal.C-spreadStep)
	}
	if len(v.Adjustments) == 0 || !strings.Contains(v.Adjustments[0].String(), "distinct from") {
		t.Errorf("nudges %v", v.Adjustments)
	}
}

// Declared colours never move, and a faithful resolve spreads nothing.
func TestSpread_LeavesDeclaredAndFaithful(t *testing.T) {
	th, err := theme(t, closeHues, closePalette("      teal: {value: 'oklch(80% 0.03 180)'}\n      cyan: {value: 'oklch(80% 0.03 200)'}\n"))
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	for _, n := range v.Adjustments {
		if n.Tag == tealName || n.Tag == "cyan" {
			t.Errorf("declared %s nudged: %v", n.Tag, n)
		}
	}
	if v.colors[tealName].C != 0.03 || v.colors["cyan"].C != 0.03 {
		t.Errorf("declared teal %v, cyan %v", v.colors[tealName], v.colors["cyan"])
	}
	vocab, err := vocabulary.Parse([]byte(closeHues), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse([]byte(closePalette("      fg: {value: '#cccccc'}\n")), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	ft, err := Resolve(p, Options{Vocabulary: vocab, Rules: mustRules(t), Faithful: true})
	if err != nil {
		t.Fatal(err)
	}
	if v := ft.Variants[0]; math.Abs(v.colors[tealName].C-0.03) > 1e-9 || len(v.Adjustments) != 0 {
		t.Errorf("faithful teal %v, nudges %v", v.colors[tealName], v.Adjustments)
	}
}

// A spread writes through to the pick cache: a tag picked before the spread answers the new colour.
func TestSpread_WriteBackKeepsPicks(t *testing.T) {
	v := &Variant{
		colors: map[string]color.Color{tealName: color.MustParse("#111111")},
		served: map[string]string{tealName: tealName},
		picked: map[string]Picked{tealName: {Color: color.MustParse("#222222")}},
	}
	if got := v.pickedColor(tealName).Hex(); got != "#222222" {
		t.Errorf("pickedColor = %s, want the picked #222222", got)
	}
	v.setColor(tealName, color.MustParse("#333333"))
	if c, p := v.colors[tealName].Hex(), v.picked[tealName].Color.Hex(); c != "#333333" || p != "#333333" {
		t.Errorf("after setColor: colour %s, pick %s, want #333333", c, p)
	}
}

// The Markdown report marks a hue pair the distinctness gate fails, as --format json does, and leaves a passing one bare.
func TestReport_MarkdownFlagsIndistinctHues(t *testing.T) {
	r := &Report{Name: "t", Variants: []VariantReport{{Name: "dark", Closest: []HuePair{
		{A: tealName, B: "cyan", DeltaE: 0.0199, Distinct: false},
		{A: redName, B: "orange", DeltaE: 0.02, Distinct: true},
	}}}}
	md := r.Markdown()
	if !strings.Contains(md, "- teal / cyan: 0.020 (too close, best effort)\n") || !strings.Contains(md, "- red / orange: 0.020\n") {
		t.Errorf("report:\n%s", md)
	}
}

// HueNames lists the generated hue names in vocabulary order; brown (a dark sibling) and non-generated hues stay out.
func TestTheme_HueNames(t *testing.T) {
	th := &Theme{vocab: &vocabulary.Vocabulary{Hues: []vocabulary.Hue{
		{Name: "crimson", Centre: 27}, {Name: "brown", Centre: 55, Below: 0.5}, {Name: "olive", Centre: 100, Generate: new(false)}, {Name: "azure", Centre: 250},
	}}}
	if got := strings.Join(th.HueNames(), " "); got != "crimson azure" {
		t.Errorf("hue names %q", got)
	}
}

// Meets holds text on white at WCAG 4.5 / APCA Lc 60: #767676 passes (4.54, Lc 71), #777777 fails (4.48, Lc 71).
func TestVariant_MeetsTextFloor(t *testing.T) {
	v := deusTheme(t).Variants[0]
	white := color.MustParse("#ffffff")
	for hex, want := range map[string]bool{"#767676": true, "#777777": false} {
		got, err := v.Meets(color.MustParse(hex), white, "text")
		if err != nil || got != want {
			t.Errorf("Meets(%s on white, text) = %v, %v; want %v", hex, got, err, want)
		}
	}
	if _, err := v.Meets(white, white, "nope"); err == nil || !strings.Contains(err.Error(), `unknown tier "nope"`) {
		t.Errorf("unknown tier error = %v", err)
	}
}

// For every pair, a fresh theme picking the background first gives the colours of one picking the foreground first (diff-added-bg is a mix of diff-added).
func TestPick_PairOrderNeverChangesAColour(t *testing.T) {
	for _, p := range deusTheme(t).Pairs {
		fgFirst, bgFirst := deusTheme(t), deusTheme(t)
		for i := range fgFirst.Variants {
			fv, bv := fgFirst.Variants[i], bgFirst.Variants[i]
			if err := fv.PickAll([]string{p.FG, p.BG}); err != nil {
				t.Fatalf("%s %s→%s: %v", fv.Name, p.FG, p.BG, err)
			}
			if err := bv.PickAll([]string{p.BG, p.FG}); err != nil {
				t.Fatalf("%s %s→%s: %v", bv.Name, p.BG, p.FG, err)
			}
			for _, tag := range []string{p.FG, p.BG} {
				a, _ := fv.Pick(tag)
				b, _ := bv.Pick(tag)
				if a.Hex() != b.Hex() {
					t.Errorf("%s %s: fg first %s, bg first %s", fv.Name, tag, a.Hex(), b.Hex())
				}
			}
		}
	}
}

// deusFile is the Deus fixture every golden of relmu’s own is built from.
const deusFile = "../testdata/deus.yaml"

func deusTheme(t *testing.T) *Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	p, err := Load(deusFile)
	if err != nil {
		t.Fatal(err)
	}
	theme, err := Resolve(p, Options{Vocabulary: vocab, Rules: mustRules(t)})
	if err != nil {
		t.Fatal(err)
	}
	return theme
}

// The report lists only adjustments that changed a colour, each with the way it moved.
func TestReport_AdjustmentsChangeSomething(t *testing.T) {
	th := deusTheme(t)
	if err := th.PickAll(); err != nil {
		t.Fatal(err)
	}
	r, err := th.Report()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range r.Variants {
		for _, n := range v.Adjustments {
			if n.FromHex == n.ToHex || n.Change == "" {
				t.Errorf("%s %s: %s → %s (%q)", v.Name, n.Tag, n.FromHex, n.ToHex, n.Change)
			}
		}
	}
}

// A declared text keeps its colour on a failing pair: a fallback background moves instead, and a declared one is reported with a fix.
func TestPick_DeclaredTextNeverMovesForAPair(t *testing.T) {
	const head = "version: 1\nname: t\ncolors: {s: '#808080'}\npairs: [{fg: fg, bg: bg-selection, tier: text}]\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#d0d0d0'}\n      fg: {value: '#fbfaff'}\n"
	for _, c := range []struct {
		name, vocab, colors string
		moves               bool
	}{
		{"fallback background", bare + "fallback: {bg-selection: [bg]}\n", "", true},
		{"declared background", bare, "      bg-selection: {value: '#d0d0d0'}\n", false},
	} {
		th, err := theme(t, c.vocab, head+c.colors)
		if err != nil {
			t.Fatal(err)
		}
		v := th.Variants[0]
		if err := v.PickAll([]string{"bg", "fg", "bg-selection"}); err != nil {
			t.Fatal(err)
		}
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		p := r.Variants[0].TextOnBackground[0]
		if p.FGHex != "#fbfaff" || p.Pass != c.moves {
			t.Errorf("%s: fg %s on %s, pass %v", c.name, p.FGHex, p.BGHex, p.Pass)
		}
		if c.moves {
			continue
		}
		if p.Fix == nil || p.Fix.Tag != "bg-selection" || p.Fix.Change != ChangeDarker {
			t.Fatalf("%s: fix %+v", c.name, p.Fix)
		}
		if ok, _ := v.Meets(color.MustParse("#fbfaff"), color.MustParse(p.Fix.Hex), "text"); !ok {
			t.Errorf("%s: fix %s does not pass", c.name, p.Fix.Hex)
		}
	}
}
