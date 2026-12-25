// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"math"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// Repeated literals the extra tests use.
const (
	apcaKey       = "apca"
	nameKey       = "name"
	wcagKey       = "wcag"
	dimTier       = "dim"
	nightKey      = "night"
	dayKey        = "day"
	nopeTag       = "nope"
	cyanTag       = "cyan"
	shortHexWhite = "#fff"
)

func errWhen(cond string) string {
	return "(" + cond + " ? ((1 / 0) == 1) : false)"
}

func compileProbe(t *testing.T, base *rules.Set, name, applies, level, pass string) *rules.Set {
	t.Helper()
	packs := map[string]*rules.Pack{}
	if base != nil {
		for k, v := range base.Packs {
			packs[k] = v
		}
	}
	spec := rules.GateSpec{Level: level, Applies: applies, Pass: pass}
	if applies == rules.AppliesHues {
		spec.Solve = rules.SolveChroma
	}
	packs[name] = &rules.Pack{
		Version: 1, Name: name, Source: rules.Source{Citation: "test"},
		Gates: map[string]rules.GateSpec{"gate": spec},
		Lookups: map[string][]map[string]any{"floors": {
			{nameKey: "body", wcagKey: 7.0, apcaKey: 75.0},
			{nameKey: GroupText, wcagKey: 4.5, apcaKey: 60.0},
			{nameKey: dimTier, wcagKey: 3.0, apcaKey: 45.0},
			{nameKey: "legible", wcagKey: 3.0, apcaKey: 30.0},
		}},
	}
	s, err := rules.Compile(packs)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func resolveTheme(t *testing.T, rs *rules.Set, vocabYAML, paletteYAML string, faithful bool, gamut *color.RGBSpace) (*Theme, error) {
	t.Helper()
	vocab, err := vocabulary.Parse([]byte(vocabYAML), "test-vocabulary")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse([]byte(paletteYAML), "test-palette")
	if err != nil {
		t.Fatal(err)
	}
	return Resolve(p, Options{Vocabulary: vocab, Rules: rs, Faithful: faithful, Gamut: gamut})
}

func TestPaletteVariantsAPI(t *testing.T) {
	p := &Palette{Variants: Ordered[VariantSpec]{
		{Key: nightKey, Value: VariantSpec{Kind: KindDark}},
		{Key: dayKey, Value: VariantSpec{Kind: KindLight}},
	}}
	if got := p.VariantNames(); !slices.Equal(got, []string{nightKey, dayKey}) {
		t.Errorf("VariantNames = %v", got)
	}
	for want, key := range map[string]string{nightKey: nightKey, KindLight: dayKey} {
		if got, ok := p.VariantNamed(want); !ok || got != key {
			t.Errorf("VariantNamed(%q) = %q, %v; want %q", want, got, ok, key)
		}
	}
	if _, ok := p.VariantNamed("missing"); ok {
		t.Error("VariantNamed accepted an unknown name")
	}
	onlyDark := &Palette{Variants: Ordered[VariantSpec]{{Key: nightKey, Value: VariantSpec{Kind: KindDark}}}}
	if _, ok := onlyDark.VariantNamed(KindLight); ok {
		t.Error("VariantNamed(light) accepted a dark-only palette")
	}
}

func TestResolve_PaletteOverrides(t *testing.T) {
	pal := `version: 1
name: t
colors: {s: '#808080'}
tiers: {fg: dim}
floors:
  dim: {wcag: 1, apca: 10}
surfaces: [bg]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#000000'}
      fg: {value: '#ffffff'}
`
	th, err := theme(t, bare, pal)
	if err != nil {
		t.Fatal(err)
	}
	if th.tiers["fg"] != dimTier || th.floors[dimTier][wcagKey] != 1 || !slices.Equal(th.surfaces, []string{"bg"}) {
		t.Errorf("overrides: tier %q floor %v surfaces %v", th.tiers["fg"], th.floors[dimTier], th.surfaces)
	}
	if v := th.Variants[0]; v.Tier("fg") != dimTier || len(th.Roles()) != 0 {
		t.Errorf("Tier %q roles %v", v.Tier("fg"), th.Roles())
	}
}

func TestResolve_ClipInWideGamut(t *testing.T) {
	vocab := bare + "tiers: {fg: body}\n"
	pal := `version: 1
name: t
colors: {s: '#808080'}
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#101010'}
      fg: {value: '#303030'}
`
	th, err := resolveTheme(t, mustRules(t), vocab, pal, false, color.DisplayP3)
	if err != nil {
		t.Fatal(err)
	}
	if th.Gamut() != color.DisplayP3 {
		t.Errorf("gamut = %v", th.Gamut())
	}
	v := th.Variants[0]
	if len(v.Adjustments) == 0 {
		t.Error("expected a contrast adjustment")
	}
	if ok, err := v.Meets(color.MustParse("#ffffff"), color.MustParse("#101010"), "body"); err != nil || !ok {
		t.Errorf("white on dark = %v, %v", ok, err)
	}
}

func TestResolve_LoadGateError(t *testing.T) {
	rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("true"))
	vocab := bare + "tiers: {fg: body}\n"
	pal := `version: 1
name: t
colors: {s: '#808080'}
surfaces: [bg]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#000000'}
      fg: {value: '#aaaaaa'}
`
	if _, err := resolveTheme(t, rs, vocab, pal, false, nil); err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Errorf("load gate error = %v", err)
	}
}

func TestResolve_SoftGateError(t *testing.T) {
	rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("bg.hex == '#000000'"))
	vocab := bare + "fallback: {x: [fg]}\npairs: [{fg: x, bg: bg, tier: body}]\n"
	pal := `version: 1
name: t
colors: {s: '#808080'}
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#000000'}
      fg: {value: '#aaaaaa'}
`
	th, err := resolveTheme(t, rs, vocab, pal, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := th.Variants[0].Pick("x"); err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Errorf("soft gate error = %v", err)
	}
}

func TestResolve_FixCandidateErrors(t *testing.T) {
	t.Run("hard", func(t *testing.T) {
		rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("fg.oklch.l > 0.5"))
		vocab := bare + "tiers: {fg: body}\n"
		pal := `version: 1
name: t
colors: {s: '#808080'}
surfaces: [bg]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#000000'}
      fg: {value: '#333333'}
`
		if _, err := resolveTheme(t, rs, vocab, pal, false, nil); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("candidate hard error = %v", err)
		}
	})
	t.Run("soft", func(t *testing.T) {
		rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("bg.hex == '#000000' && fg.oklch.l > 0.5"))
		vocab := bare + "fallback: {x: [fg]}\npairs: [{fg: x, bg: bg, tier: body}]\n"
		pal := `version: 1
name: t
colors: {s: '#808080'}
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#000000'}
      fg: {value: '#333333'}
`
		th, err := resolveTheme(t, rs, vocab, pal, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Variants[0].Pick("x"); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("candidate soft error = %v", err)
		}
	})
}

func TestResolve_SpreadErrors(t *testing.T) {
	pal := closePalette("      fg: {value: '#cccccc'}\n")
	t.Run("base", func(t *testing.T) {
		rs := compileProbe(t, mustRules(t), "aaa", rules.AppliesHues, rules.Hard, errWhen("true"))
		if _, err := resolveTheme(t, rs, closeHues, pal, false, nil); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("spread base error = %v", err)
		}
	})
	t.Run("loop", func(t *testing.T) {
		rs := compileProbe(t, mustRules(t), "aaa", rules.AppliesHues, rules.Hard, "(fg.oklch.c > 0.0305 ? ((1 / 0) == 1) : true)")
		if _, err := resolveTheme(t, rs, closeHues, pal, false, nil); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("spread loop error = %v", err)
		}
	})
	t.Run("fix", func(t *testing.T) {
		vocab := bare + "hues:\n  - {name: teal, centre: 180}\n  - {name: cyan, centre: 200}\ntiers: {teal: text, cyan: text}\n"
		rs := compileProbe(t, mustRules(t), "aaa", rules.AppliesTiered, rules.Hard, "(fg.oklch.c > 0.0305 ? ((1 / 0) == 1) : true)")
		withBG := closePalette("      bg: {value: '#000000'}\n      fg: {value: '#cccccc'}\n")
		if _, err := resolveTheme(t, rs, vocab, withBG, false, nil); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("spread fix error = %v", err)
		}
	})
}

func TestSpread_NoGrowthAndPairSideLog(t *testing.T) {
	vocab := bare + "hues:\n  - {name: teal, centre: 180}\n  - {name: cyan, centre: 180.01}\n"
	pal := `version: 1
name: t
colors: {s: 'oklch(70% 0.4 90)'}
pairs: [{fg: nope, bg: bg, tier: text}]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      bg: {value: '#101010'}
`
	th, err := theme(t, vocab, pal)
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	if len(v.Adjustments) != 0 {
		t.Errorf("unexpected adjustments: %v", v.Adjustments)
	}
}

func TestResolve_HardPairErrors(t *testing.T) {
	t.Run("cycle", func(t *testing.T) {
		pal := `version: 1
name: t
colors: {s: '#808080'}
pairs: [{fg: a, bg: b, tier: text}, {fg: b, bg: a, tier: text}]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      a: {value: '#111111'}
      b: {value: '#222222'}
`
		th, err := theme(t, bare, pal)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Variants[0].Pick("a"); err != nil {
			t.Errorf("cycle pair pick: %v", err)
		}
	})
	t.Run("bg pick error", func(t *testing.T) {
		rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, "true")
		vocab := bare + "pairs: [{fg: a, bg: nope, tier: text}]\n"
		pal := `version: 1
name: t
colors: {s: '#808080'}
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      a: {value: '#111111'}
`
		th, err := resolveTheme(t, rs, vocab, pal, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Variants[0].Pick("a"); err == nil || !strings.Contains(err.Error(), "nothing serves tag nope") {
			t.Errorf("bg pick error = %v", err)
		}
	})
}

func TestResolve_FixBehindAndNearestErrors(t *testing.T) {
	const vocab = "version: 1\nwheel: 0\nachromatic: 0.02\nfallback: {bg-selection: [bg]}\n"
	const pal = `version: 1
name: t
colors: {s: '#808080'}
pairs: [{fg: fg, bg: bg-selection, tier: body}]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      fg: {value: '#fbfaff'}
      bg: {value: '#000000'}
`
	t.Run("not found", func(t *testing.T) {
		rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, "false")
		th, err := resolveTheme(t, rs, vocab, pal, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Variants[0].Pick("fg"); err != nil {
			t.Errorf("pick fg: %v", err)
		}
	})
	t.Run("nearest error", func(t *testing.T) {
		rs := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("bg.oklch.l > 0.5"))
		th, err := resolveTheme(t, rs, vocab, pal, false, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Variants[0].Pick("fg"); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("nearest error = %v", err)
		}
	})
}

func TestSwappedAndChange(t *testing.T) {
	if !swapped("ab", "ba") || swapped("abcd", "abed") || swapped("ab", "abc") || swapped("ab", "ab") {
		t.Error("swapped edge results wrong")
	}
	from := color.OKLCH(0.5, 0.1, 30)
	if got := change(from, color.OKLCH(0.5, 0.05, 30)); got != ChangeLessColourful {
		t.Errorf("less colourful change = %q", got)
	}
	if got := change(from, color.OKLCH(0.5, 0.2, 30)); got != ChangeMoreColourful {
		t.Errorf("more colourful change = %q", got)
	}
}

func TestPickAllAndStatEdges(t *testing.T) {
	v := one(t, bare, "      fg: {value: '#cccccc'}\n")
	if err := v.PickAll([]string{"fg", nopeTag}); err == nil || !strings.Contains(err.Error(), "nothing serves tag nope") {
		t.Errorf("Variant.PickAll error = %v", err)
	}
	pal := "version: 1\nname: t\ncolors: {s: '#808080'}\npairs: [{fg: nope, bg: bg, tier: text}]\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n"
	th, err := theme(t, bare, pal)
	if err != nil {
		t.Fatal(err)
	}
	if err := th.PickAll(); err == nil || !strings.Contains(err.Error(), "nothing serves tag") {
		t.Errorf("Theme.PickAll error = %v", err)
	}
	dv := deusTheme(t).Variants[0]
	if _, err := dv.Pick(StatMostBright); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(dv.Picked(), StatMostBright) {
		t.Error("Picked lists the stat picker")
	}
	v2 := one(t, bare, "      fg: {value: '#cccccc'}\n")
	v2.palette = nil
	if _, err := v2.Pick(StatMostBright); err == nil || !strings.Contains(err.Error(), "needs a palette colour") {
		t.Errorf("stat resolve error = %v", err)
	}
}

func TestThemeGroupAndStricter(t *testing.T) {
	th := deusTheme(t)
	if got := th.group(th.Variants[0], "h045"); got != GroupTerminal {
		t.Errorf("wheel group = %q", got)
	}
	if got := th.group(th.Variants[0], "bg"); got != GroupBackground {
		t.Errorf("bg group = %q", got)
	}
	v := th.Variants[0]
	if !v.stricter(dimTier, "legible") || v.stricter("legible", dimTier) {
		t.Error("stricter did not order dim above legible by APCA")
	}
}

func TestReport_ErrorBranches(t *testing.T) {
	const barePal = "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      fg: {value: '#ffffff'}\n      bg: {value: '#000000'}\n"
	t.Run("tag pass", func(t *testing.T) {
		vocab := bare + "tiers: {fg: body}\n"
		pal := strings.Replace(barePal, "colors: {s: '#808080'}", "colors: {s: '#808080'}\nsurfaces: [bg]\ntiers: {fg: body}", 1)
		th, err := theme(t, vocab, pal)
		if err != nil {
			t.Fatal(err)
		}
		v := th.Variants[0]
		if _, err := v.Pick("fg"); err != nil {
			t.Fatal(err)
		}
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("true"))
		th.tiered = probe.Gates(rules.AppliesTiered)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("tag pass error = %v", err)
		}
	})
	t.Run("pair fg pick", func(t *testing.T) {
		pal := strings.Replace(barePal, "colors: {s: '#808080'}", "colors: {s: '#808080'}\npairs: [{fg: nope, bg: bg, tier: text}]", 1)
		th, err := theme(t, bare, pal)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag nope") {
			t.Errorf("pair fg pick error = %v", err)
		}
	})
	t.Run("pair bg pick", func(t *testing.T) {
		pal := strings.Replace(barePal, "colors: {s: '#808080'}", "colors: {s: '#808080'}\npairs: [{fg: fg, bg: nope, tier: text}]", 1)
		th, err := theme(t, bare, pal)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag nope") {
			t.Errorf("pair bg pick error = %v", err)
		}
	})
	t.Run("pair passes", func(t *testing.T) {
		pal := strings.Replace(barePal, "colors: {s: '#808080'}", "colors: {s: '#808080'}\npairs: [{fg: fg, bg: bg, tier: text}]", 1)
		th, err := theme(t, bare, pal)
		if err != nil {
			t.Fatal(err)
		}
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("true"))
		th.tiered = probe.Gates(rules.AppliesTiered)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("pair passes error = %v", err)
		}
	})
}

func TestReport_PairFixBranches(t *testing.T) {
	const pal = `version: 1
name: t
colors: {s: '#808080'}
pairs: [{fg: fg, bg: bg, tier: text}]
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      fg: {value: '%s'}
      bg: {value: '%s'}
`
	mk := func(t *testing.T, fg, bg string) *Theme {
		t.Helper()
		th, err := resolveTheme(t, mustRules(t), bare, strings.Replace(strings.Replace(pal, "%s", fg, 1), "%s", bg, 1), true, nil)
		if err != nil {
			t.Fatal(err)
		}
		return th
	}
	t.Run("fg nearest error", func(t *testing.T) {
		th := mk(t, "#333333", "#444444")
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("fg.oklch.l > 0.5"))
		th.tiered = probe.Gates(rules.AppliesTiered)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("fg nearest error = %v", err)
		}
	})
	t.Run("bg nearest error", func(t *testing.T) {
		th := mk(t, "#333333", "#222222")
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, errWhen("bg.oklch.l > 0.5"))
		th.tiered = probe.Gates(rules.AppliesTiered)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("bg nearest error = %v", err)
		}
	})
	t.Run("fg fix", func(t *testing.T) {
		th := mk(t, "#333333", "#444444")
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, "fg.oklch.l > 0.5")
		th.tiered = probe.Gates(rules.AppliesTiered)
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		p := r.Variants[0].TextOnBackground[0]
		if p.Fix == nil || p.Fix.Tag != "fg" || p.Fix.Change != ChangeLighter {
			t.Errorf("fix = %+v", p.Fix)
		}
	})
	t.Run("no fix", func(t *testing.T) {
		th := mk(t, "#333333", "#444444")
		probe := compileProbe(t, nil, "probe", rules.AppliesTiered, rules.Hard, "false")
		th.tiered = probe.Gates(rules.AppliesTiered)
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		if p := r.Variants[0].TextOnBackground[0]; p.Fix != nil || p.Pass {
			t.Errorf("pair = %+v", p)
		}
	})
}

func TestReport_ClosestBranches(t *testing.T) {
	pal := closePalette("      fg: {value: '#cccccc'}\n")
	t.Run("first pick", func(t *testing.T) {
		th, err := theme(t, closeHues, pal)
		if err != nil {
			t.Fatal(err)
		}
		delete(th.Variants[0].served, tealName)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag teal") {
			t.Errorf("closest first pick error = %v", err)
		}
	})
	t.Run("second pick", func(t *testing.T) {
		th, err := theme(t, closeHues, pal)
		if err != nil {
			t.Fatal(err)
		}
		delete(th.Variants[0].served, cyanTag)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag cyan") {
			t.Errorf("closest second pick error = %v", err)
		}
	})
	t.Run("gate", func(t *testing.T) {
		th, err := theme(t, closeHues, pal)
		if err != nil {
			t.Fatal(err)
		}
		probe := compileProbe(t, nil, "probe", rules.AppliesHues, rules.Hard, errWhen("true"))
		th.hues = probe.Gates(rules.AppliesHues)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("closest gate error = %v", err)
		}
	})
	t.Run("look alike", func(t *testing.T) {
		pal := closePalette("      teal: {value: 'oklch(80% 0.01 180)'}\n      cyan: {value: 'oklch(80% 0.01 180.5)'}\n")
		th, err := theme(t, closeHues, pal)
		if err != nil {
			t.Fatal(err)
		}
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		if r.Notes == 0 || !slices.ContainsFunc(r.Variants[0].Closest, func(h HuePair) bool { return h.LookAlike }) {
			t.Errorf("notes %d closest %+v", r.Notes, r.Variants[0].Closest)
		}
	})
}

func TestReport_VisionBranches(t *testing.T) {
	vocab := bare + "status: [[a, b]]\n"
	const pal = `version: 1
name: t
colors: {s: '#808080'}
variants:
  v:
    kind: dark
    tone: {normal: s, bright: s}
    colors:
      a: {value: '#ff0000'}
      b: {value: '#00ff00'}
`
	mk := func(t *testing.T) *Theme {
		t.Helper()
		th, err := theme(t, vocab, pal)
		if err != nil {
			t.Fatal(err)
		}
		return th
	}
	t.Run("first pick", func(t *testing.T) {
		th := mk(t)
		delete(th.Variants[0].served, "a")
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag a") {
			t.Errorf("vision first pick error = %v", err)
		}
	})
	t.Run("second pick", func(t *testing.T) {
		th := mk(t)
		delete(th.Variants[0].served, "b")
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "nothing serves tag b") {
			t.Errorf("vision second pick error = %v", err)
		}
	})
	t.Run("status gate error", func(t *testing.T) {
		th := mk(t)
		probe := compileProbe(t, nil, "probe", rules.AppliesStatus, rules.Hard, errWhen("true"))
		th.status = probe.Gates(rules.AppliesStatus)
		if _, err := th.Report(); err == nil || !strings.Contains(err.Error(), "division by zero") {
			t.Errorf("vision gate error = %v", err)
		}
	})
	t.Run("no margin", func(t *testing.T) {
		th := mk(t)
		th.status = nil
		r, err := th.Report()
		if err != nil {
			t.Fatal(err)
		}
		if vp := r.Variants[0].StatusColors[0]; vp.Margin != 0 || !vp.Pass {
			t.Errorf("no-margin pair = %+v", vp)
		}
	})
	for _, tc := range []struct {
		name, level string
		hard        bool
	}{
		{"hard fail", rules.Hard, true},
		{"soft fail", rules.Soft, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := mk(t)
			probe := compileProbe(t, nil, "probe", rules.AppliesStatus, tc.level, "false")
			th.status = probe.Gates(rules.AppliesStatus)
			r, err := th.Report()
			if err != nil {
				t.Fatal(err)
			}
			vp := r.Variants[0].StatusColors[0]
			if vp.Pass || vp.Hard != tc.hard {
				t.Errorf("vision pair = %+v", vp)
			}
			if tc.hard && r.Failures == 0 || !tc.hard && r.Notes == 0 {
				t.Errorf("counters: failures %d notes %d", r.Failures, r.Notes)
			}
		})
	}
}

func TestReport_MarkdownSections(t *testing.T) {
	yes, no := true, false
	r := &Report{
		Name: "t", Gamut: color.DisplayP3.Name,
		Base: []BaseColor{{Name: "paper", Hex: shortHexWhite}},
		Variants: []VariantReport{{
			Name: "dark",
			Tags: []TagReport{
				{Tag: "fg", Hex: shortHexWhite, Source: Source{Kind: SourceDeclared, Color: "fg", Value: shortHexWhite, Mix: parseMix("mix(a, b, 50)")}, WCAG: 15, APCA: 100, Tier: GroupText, Pass: &yes},
				{Tag: "bg", Hex: "#000", Source: Source{Kind: SourceGenerated, Tone: "s", Hue: new(0.0)}, WCAG: 15, APCA: 100, Tier: GroupText, Pass: &no},
			},
			TextOnBackground: []PairReport{
				{RulePair: RulePair{FG: "fg", BG: "bg", Tier: GroupText, Hard: true}, Pass: true},
				{RulePair: RulePair{FG: "fg", BG: "bg", Tier: GroupText, Hard: true}, Pass: false},
				{RulePair: RulePair{FG: "fg", BG: "bg", Tier: GroupText, Hard: false}, Pass: false},
			},
			Closest: []HuePair{{A: "teal", B: cyanTag, DeltaE: 0.02, Distinct: false}},
			StatusColors: []VisionPair{
				{A: "a", B: "b", Seen: map[string]VisionMeasure{"protan": {0.1, 2}, "deutan": {0.2, 3}, "tritan": {0.3, 4}}, Pass: true},
				{A: "a", B: "b", Seen: map[string]VisionMeasure{}, Pass: false, Hard: true},
				{A: "a", B: "b", Seen: map[string]VisionMeasure{}, Pass: false, Hard: false},
			},
			Adjustments: []AdjustmentReport{{Adjustment: Adjustment{Tag: "fg", From: color.MustParse("#111111"), To: color.MustParse("#eeeeee"), Tiers: []string{GroupText}}, Change: ChangeLighter}},
			Mapped:      []MappingReport{{Mapping: Mapping{Tag: "fg", From: color.MustParse("#111111"), To: color.MustParse("#222222"), DeltaE: 0.01}, FromOKLCH: "a", ToOKLCH: "b", FromHex: "#111111", ToHex: "#222222"}},
		}},
		Wider: []*Report{{Name: "wider", Gamut: color.DisplayP3.Name}},
	}
	md := r.Markdown()
	for _, want := range []string{
		"# t palette report in display-p3", "Base colours: `paper` #fff",
		"short, best effort", "(text: NO)", "(text: short, best effort)",
		VisionHeading, "(NO)", "(short, best effort)",
		"Adjustments:", "Mapped into display-p3", "# wider palette report in display-p3",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown missing %q:\n%s", want, md)
		}
	}
}

func TestReport_MarkdownTagAndWiderKeys(t *testing.T) {
	r := &Report{Name: "t", Gamut: color.SRGBSpace.Name, Variants: []VariantReport{{Name: "v"}}}
	if md := r.Markdown(); strings.Contains(md, " in ") || !strings.Contains(md, "# t palette report") {
		t.Errorf("Markdown = %s", md)
	}
}

func TestSpread_StatsAndSwapMath(t *testing.T) {
	v := one(t, bare, "      fg: {value: '#cccccc'}\n")
	if got := v.pickedColor("missing"); got != (color.Color{}) {
		t.Errorf("pickedColor(missing) = %v", got)
	}
	if math.Abs(hueGap(10, 370)-0) > 1e-12 || contrast.WCAG(color.MustParse("#000000"), color.MustParse("#ffffff")) <= 0 {
		t.Error("math helpers returned unexpected values")
	}
}
