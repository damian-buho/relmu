// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package generate

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

func parseAll(t *testing.T, ss ...string) []color.Color {
	t.Helper()
	out := make([]color.Color, len(ss))
	for i, s := range ss {
		out[i] = color.MustParse(s)
	}
	return out
}

// tags lists a variant’s declared tags with the palette colour each takes, as "tag=colour".
func tags(t *testing.T, p *palette.Palette, kind string) []string {
	t.Helper()
	v, ok := p.Variants.Get(kind)
	if !ok {
		t.Fatalf("no %s variant", kind)
	}
	var out []string
	for _, e := range v.Colors {
		out = append(out, e.Key+"="+e.Value.Value)
	}
	return out
}

func TestSplitColors(t *testing.T) {
	got := SplitColors("#000, rgb(1, 2, 3)\n oklch(68% 0.16 45)\t\tred,,")
	want := []string{"#000", "rgb(1, 2, 3)", "oklch(68% 0.16 45)", "red"}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// Ember’s four colours build a palette that keeps them exactly, swaps bg and fg for light, and passes the gate.
func TestFromColors_Ember(t *testing.T) {
	p, err := FromColors(parseAll(t, "#1b1b1f", "#f7f3ea", "#8a8178", "oklch(68% 0.16 45)"), Options{Name: "Ember", Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"grey-22", "#1b1b1f"}, {"grey-96", "#f7f3ea"}, {"grey-61", "#8a8178"}, {"orange-68", "oklch(68% 0.16 45)"}} {
		if v, ok := p.Colors.Get(kv[0]); !ok || v != kv[1] {
			t.Errorf("colour %s = %q, want %q", kv[0], v, kv[1])
		}
	}
	dark, light := tags(t, p, palette.KindDark), tags(t, p, palette.KindLight)
	for _, want := range []string{"bg=grey-22", "fg=grey-96", "fg-muted=grey-61", "orange=orange-68"} {
		if !slices.Contains(dark, want) {
			t.Errorf("dark %q lacks %s", dark, want)
		}
	}
	for _, want := range []string{"bg=grey-96", "fg=grey-22", "fg-muted=grey-61"} {
		if !slices.Contains(light, want) {
			t.Errorf("light %q lacks %s", light, want)
		}
	}
	if r := resolve(t, p); r.Failures != 0 {
		t.Errorf("%d failures", r.Failures)
	}
}

// A neutral at exactly surfaceWindow from bg is a surface; a hair further it is text.
func TestFromColors_SurfaceWindowEdge(t *testing.T) {
	for _, tc := range []struct {
		l    float64
		want string
	}{{0.2 + surfaceWindow, "bg-line"}, {0.2 + surfaceWindow + 1e-3, "fg-muted"}} {
		cs := []color.Color{color.OKLCH(0.2, 0, 0), color.OKLCH(0.95, 0, 0), color.OKLCH(tc.l, 0, 0)}
		p, err := FromColors(cs, Options{Engine: engine(t)})
		if err != nil {
			t.Fatal(err)
		}
		v, _ := p.Variants.Get(palette.KindDark)
		if _, ok := v.Colors.Get(tc.want); !ok {
			t.Errorf("L %.3f: %q, want %s", tc.l, tags(t, p, palette.KindDark), tc.want)
		}
	}
}

// The most chromatic colour is the accent and tone; a second colour of the same hue serves nothing.
func TestFromColors_AccentAndSameHue(t *testing.T) {
	p, err := FromColors(parseAll(t, "#101010", "#f0f0f0", "oklch(60% 0.08 250)", "oklch(60% 0.18 250)"), Options{Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	v, _ := p.Variants.Get(palette.KindDark)
	if b, ok := v.Colors.Get("blue"); !ok || b.Value != "blue-60-2" || !slices.Contains(b.Serves, "accent") || v.Tone.Normal != "blue-60-2" {
		t.Errorf("%q tone %v", tags(t, p, palette.KindDark), v.Tone)
	}
}

// A light colour named after a hue another colour serves stays fg: palette names never shadow tags.
func TestFromColors_NamesNeverShadowTags(t *testing.T) {
	p, err := FromColors(parseAll(t, "#282828", "#ebdbb2", "#cc241d", "#98971a", "#d79921", "#458588"), Options{Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	dark := tags(t, p, palette.KindDark)
	if !slices.Contains(dark, "fg=yellow-89") || !slices.Contains(dark, "yellow=yellow-73") {
		t.Errorf("%q", dark)
	}
	if r := resolve(t, p); r.Failures != 0 {
		t.Errorf("%d failures", r.Failures)
	}
}

// Given yellow and green, no status colour is searched; without them warning and success are.
func TestFromColors_StatusSearch(t *testing.T) {
	base := []string{"#101010", "#f0f0f0", "oklch(65% 0.2 27)"}
	for _, tc := range []struct {
		extra  []string
		search bool
	}{{nil, true}, {[]string{"oklch(80% 0.16 86)"}, true}, {[]string{"oklch(80% 0.16 86)", "oklch(75% 0.17 150)"}, false}} {
		p, err := FromColors(parseAll(t, append(slices.Clone(base), tc.extra...)...), Options{Engine: engine(t)})
		if err != nil {
			t.Fatal(err)
		}
		v, _ := p.Variants.Get(palette.KindDark)
		if _, ok := v.Colors.Get("warning"); ok != tc.search {
			t.Errorf("%v: warning declared %v, want %v", tc.extra, ok, tc.search)
		}
	}
}

// Duplicates collapse; fewer than 2 distinct colours is an error.
func TestFromColors_TooFew(t *testing.T) {
	if _, err := FromColors(parseAll(t, "#123456", "#123456"), Options{Engine: engine(t)}); err == nil {
		t.Error("one distinct colour accepted")
	}
	p, err := FromColors(parseAll(t, "#000000", "#ffffff", "#000000"), Options{Engine: engine(t)})
	if err != nil || len(p.Colors) != 4 {
		t.Errorf("%v %v", p.Colors, err)
	}
}

func TestFromColors_NoVocabulary(t *testing.T) {
	if _, err := FromColors(parseAll(t, "#000000", "#ffffff"), Options{}); err == nil || !strings.Contains(err.Error(), "no vocabulary") {
		t.Errorf("no vocabulary: %v", err)
	}
}

func TestFromColors_GivenNamesShorterThanColours(t *testing.T) {
	cs := parseAll(t, "#000000", "#ffffff", "#808080", "oklch(68% 0.16 45)")
	p, err := FromColors(cs, Options{Names: []string{"brand-one", "paper"}, Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"brand-one": "#000000", "paper": "#ffffff"} {
		if v, ok := p.Colors.Get(key); !ok || v != want {
			t.Errorf("colour %s = %q, want %q", key, v, want)
		}
	}
	found := false
	for _, e := range p.Colors {
		found = found || (strings.HasPrefix(e.Key, "grey-") && e.Value == "#808080")
	}
	if !found {
		t.Errorf("unnamed grey lost its generated name: %+v", p.Colors)
	}
}

func TestFromColors_ManyNeutralsAreSortedNearestFirst(t *testing.T) {
	cs := parseAll(t, "oklch(0% 0 0)", "oklch(5% 0 0)", "oklch(12% 0 0)", "oklch(50% 0 0)", "oklch(88% 0 0)", "oklch(97% 0 0)", "oklch(68% 0.16 45)")
	p, err := FromColors(cs, Options{Name: "Greys", Engine: engine(t)})
	if err != nil {
		t.Fatal(err)
	}
	dark := tags(t, p, palette.KindDark)
	for _, want := range []string{"bg-line=grey-5", "bg-selection=grey-12"} {
		if !slices.Contains(dark, want) {
			t.Errorf("dark %q lacks %s", dark, want)
		}
	}
}

// statusEngine is the embedded engine with its rule packs replaced.
func statusEngine(t *testing.T, packs map[string]*rules.Pack) palette.Options {
	t.Helper()
	opt := engine(t)
	rs, err := rules.Compile(packs)
	if err != nil {
		t.Fatal(err)
	}
	opt.Rules = rs
	return opt
}

func TestFromColors_StatusSearchFails(t *testing.T) {
	opt := statusEngine(t, map[string]*rules.Pack{})
	cs := parseAll(t, "#000000", "#ffffff", "oklch(68% 0.16 45)")
	if _, err := FromColors(cs, Options{Engine: opt}); err == nil || !strings.Contains(err.Error(), "tier") {
		t.Errorf("status search without floors: %v", err)
	}
}

func TestFromColors_NoStatusCandidate(t *testing.T) {
	opt := engine(t)
	packs := maps.Clone(opt.Rules.Packs)
	packs["never"] = &rules.Pack{Version: 1, Name: "never", Source: rules.Source{Citation: "test"}, Gates: map[string]rules.GateSpec{
		"never": {Level: rules.Hard, Applies: rules.AppliesStatus, Pass: "false"},
	}}
	opt = statusEngine(t, packs)
	cs := parseAll(t, "#1b1b1f", "#f7f3ea", "#8a8178", "oklch(68% 0.16 45)")
	p, err := FromColors(cs, Options{Name: "Ember", Engine: opt})
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range tags(t, p, palette.KindDark) {
		if strings.HasPrefix(kv, "warning=") || strings.HasPrefix(kv, "success=") {
			t.Errorf("dark %q gained a status colour no gate passed", kv)
		}
	}
}

func TestFromColors_NoErrorTag(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "error")
	delete(vocab.Tiers, "error")
	vocab.Order = slices.DeleteFunc(vocab.Order, func(s string) bool { return s == "error" })
	opt := engine(t)
	opt.Vocabulary = vocab
	cs := parseAll(t, "#000000", "#ffffff", "oklch(68% 0.16 45)")
	if _, err := FromColors(cs, Options{Engine: opt}); err == nil {
		t.Error("status search without an error tag succeeded")
	}
}
