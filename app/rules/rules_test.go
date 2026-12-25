// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cel.dev/cel-go/common/types"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// Names the compile error tests share.
const (
	badPack    = "bad"
	alwaysTrue = "true"
)

func mustLoad(t *testing.T, dirs ...string) *Set {
	t.Helper()
	s, err := Load(dirs...)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func tierGate(t *testing.T, s *Set) *Gate {
	t.Helper()
	g := s.Gates(AppliesTiered)
	if len(g) != 1 || g[0].String() != "tiers/tier" {
		t.Fatalf("tiered gates = %v, want [tiers/tier]", g)
	}
	return g[0]
}

func TestLoad_Builtin(t *testing.T) {
	s := mustLoad(t, filepath.Join(t.TempDir(), "missing"))
	if got := strings.Join(s.Names(), ","); got != "distinctness,surfaces,tiers,vision" {
		t.Errorf("packs = %s", got)
	}
	tierGate(t, s)
	if h := s.Gates(AppliesHues); len(h) != 2 || h[0].Level != Soft || h[1].Level != Soft {
		t.Errorf("hue gates = %v, want two soft gates", h)
	}
	if st := s.Gates(AppliesStatus); len(st) != 1 || st[0].String() != "vision/status-apart" || st[0].Level != Hard {
		t.Errorf("status gates = %v, want [vision/status-apart] hard", st)
	}
	if got := strings.Join(s.Strings("surfaces", "tag"), ","); got != "bg,bg-line" {
		t.Errorf("surfaces = %s", got)
	}
}

// Every floor passes at its own value and fails just under it, on each axis alone.
func TestTierGate_FloorEdges(t *testing.T) {
	s := mustLoad(t, "")
	g := tierGate(t, s)
	want := map[string][2]float64{
		"body": {7, 75}, "text": {4.5, 60}, "dim": {3, 45}, "legible": {3, 30},
		"critical": {7, 75}, "structural": {5.5, 65}, "semantic": {4.5, 60}, "contextual": {3.5, 50}, "ambient": {3, 38},
	}
	floors := s.Floors()
	if len(floors) != len(want) {
		t.Fatalf("floors = %v", floors)
	}
	for name, w := range want {
		f := floors[name]
		if f["wcag"] != w[0] || f["apca"] != w[1] {
			t.Errorf("%s floor = %v, want %v", name, f, w)
		}
		cases := []struct {
			wcag, lc float64
			pass     bool
		}{
			{w[0], w[1], true},
			{w[0] - 0.01, w[1], false},
			{w[0], w[1] - 0.1, false},
			{w[0] + 0.01, w[1] + 0.1, true},
		}
		for _, c := range cases {
			pass, margin, err := g.EvalMetrics(map[string]float64{"wcag": c.wcag, "lc": c.lc}, f)
			if err != nil {
				t.Fatal(err)
			}
			if pass != c.pass || (margin >= 1) != c.pass {
				t.Errorf("%s at WCAG %v Lc %v: pass %v margin %v, want %v", name, c.wcag, c.lc, pass, margin, c.pass)
			}
		}
	}
}

func TestTierGate_Colours(t *testing.T) {
	s := mustLoad(t, "")
	g := tierGate(t, s)
	body := s.Floors()["body"]
	if pass, _, err := g.Eval(color.MustParse("#d9cca4"), color.MustParse("#0d0d0d"), body); err != nil || !pass {
		t.Errorf("gold on black body: pass %v err %v", pass, err)
	}
	if pass, m, err := g.Eval(color.MustParse("#403014"), color.MustParse("#0d0d0d"), body); err != nil || pass || m >= 1 {
		t.Errorf("brown on black body: pass %v margin %v err %v", pass, m, err)
	}
}

func TestDistinctGate_JND(t *testing.T) {
	g := mustLoad(t, "").Gates(AppliesHues)[0]
	for _, c := range []struct {
		de, de00 float64
		pass     bool
	}{{0.02, 1, true}, {0.0199, 1, false}, {0.02, 0.999, false}} {
		if pass, _, err := g.EvalMetrics(map[string]float64{"de": c.de, "de00": c.de00}, nil); err != nil || pass != c.pass {
			t.Errorf("ΔE %v, ΔE00 %v: pass %v err %v, want %v", c.de, c.de00, pass, err, c.pass)
		}
	}
	if g.Solve != SolveChroma {
		t.Errorf("distinct solve %q, want chroma", g.Solve)
	}
}

// `solve` takes only chroma, and only on a hues gate.
func TestLoad_SolveRefused(t *testing.T) {
	for name, gate := range map[string]string{"lightness": "applies: hues\n    solve: lightness", "tiered": "applies: tiered\n    solve: chroma"} {
		dir := t.TempDir()
		pack := "version: 1\nname: mine\nsource: {citation: c}\nmetrics: {de: 'deltaE(fg, bg)'}\ngates:\n  g:\n    level: soft\n    " + gate + "\n    pass: m.de >= 0.02\n"
		if err := os.WriteFile(filepath.Join(dir, "mine.yaml"), []byte(pack), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "expected chroma on a hues gate") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Every colour field and function type-checks and evaluates.
func TestEnv_FieldsAndFunctions(t *testing.T) {
	exprs := map[string]string{
		"l":     "fg.oklch.l + fg.oklab.a + fg.lab.b + fg.lch.c + fg.rgb.r + fg.y",
		"mix":   "mix(fg, bg, 0.5, 'srgb').oklch.l + mix(fg, bg, 0.5).oklch.l",
		"de":    "deltaE(fg, bg) + deltaE00(fg, bg) + apca(fg, bg) + wcag(fg, bg)",
		"gamut": "inGamut(fg, 'srgb') && size(fg.hex) == 7 ? 1.0 : 0.0",
		"cvd":   "cvd(fg, 'deutan', 0.5).oklch.l",
	}
	s, err := Compile(map[string]*Pack{"p": {Version: 1, Name: "p", Metrics: exprs, Gates: map[string]GateSpec{
		"g": {Level: Hard, Applies: AppliesTiered, Pass: "m.l > 0.0 && m.mix > 0.0 && m.de > 0.0 && m.gamut == 1.0 && m.cvd > 0.0"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	pass, _, err := s.Gates(AppliesTiered)[0].Eval(color.MustParse("gold"), color.MustParse("navy"), nil)
	if err != nil || !pass {
		t.Errorf("pass %v err %v", pass, err)
	}
}

// Compile errors name the pack, the rule and the position.
func TestCompile_Errors(t *testing.T) {
	gate := func(g GateSpec) map[string]*Pack {
		return map[string]*Pack{badPack: {Version: 1, Name: badPack, Gates: map[string]GateSpec{"g": g}}}
	}
	deep := strings.Repeat("(", NestingLimit+1) + "1.0" + strings.Repeat(")", NestingLimit+1)
	cases := []struct {
		name  string
		packs map[string]*Pack
		want  []string
	}{
		{"field", map[string]*Pack{badPack: {Version: 1, Name: badPack, Metrics: map[string]string{"x": "fg.oklch.x"}}}, []string{"rule pack bad, metric x", "1:"}},
		{"metric", gate(GateSpec{Level: Hard, Applies: AppliesTiered, Pass: "m.nope > 1.0"}), []string{"rule pack bad, gate g, pass", "m.nope"}},
		{"type", gate(GateSpec{Level: Hard, Applies: AppliesTiered, Pass: "1.0"}), []string{"gate g, pass", "expected bool"}},
		{"level", gate(GateSpec{Level: "firm", Applies: AppliesTiered, Pass: alwaysTrue}), []string{"level \"firm\""}},
		{"applies", gate(GateSpec{Level: Soft, Applies: "tags", Pass: alwaysTrue}), []string{"applies \"tags\""}},
		{"margin", gate(GateSpec{Level: Soft, Applies: AppliesHues, Pass: alwaysTrue, Margin: "'x'"}), []string{"gate g, margin"}},
		{"nesting", gate(GateSpec{Level: Soft, Applies: AppliesHues, Pass: alwaysTrue, Margin: deep}), []string{"gate g, margin", "recursion"}},
	}
	for _, c := range cases {
		_, err := Compile(c.packs)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %q lacks %q", c.name, err, w)
			}
		}
	}
}

func TestEval_CostLimit(t *testing.T) {
	list := "[" + strings.TrimSuffix(strings.Repeat("1,", 100), ",") + "]"
	expr := "double(size(" + list + ".map(a, " + list + ".map(b, " + list + ".map(c, a + b + c)))))"
	s, err := Compile(map[string]*Pack{"p": {Version: 1, Name: "p", Metrics: map[string]string{"x": expr}, Gates: map[string]GateSpec{
		"g": {Level: Soft, Applies: AppliesHues, Pass: "m.x > 0.0"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Gates(AppliesHues)[0].Eval(color.Color{}, color.Color{}, nil); err == nil || !strings.Contains(err.Error(), "cost") {
		t.Errorf("err = %v, want a cost limit error", err)
	}
}

func TestParsePack_Strict(t *testing.T) {
	cases := map[string]string{
		"version: 2\nname: x\nsource: {citation: c}\n":     "version 2",
		"version: 1\nname: x\nsource: {citation: c}\nx: 1": "field x not found",
		"version: 1\nname: x\n":                            "citation are required",
	}
	for in, want := range cases {
		if _, err := ParsePack([]byte(in), "t.yaml"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err %v, want %q", in, err, want)
		}
	}
}

// A user pack replaces the embedded pack of the same name.
func TestLoad_UserOverride(t *testing.T) {
	dir := t.TempDir()
	pack := "version: 1\nname: tiers\nsource: {citation: mine}\nmetrics: {wcag: 'wcag(fg, bg)'}\n" +
		"gates: {tier: {level: hard, applies: tiered, pass: 'm.wcag >= floor.wcag'}}\n" +
		"lookups: {floors: [{name: body, wcag: 8.0}]}\n"
	if err := os.WriteFile(filepath.Join(dir, "tiers.yaml"), []byte(pack), 0o600); err != nil {
		t.Fatal(err)
	}
	s := mustLoad(t, dir)
	if got := s.Packs["tiers"].Source.Citation; got != "mine" {
		t.Errorf("tiers citation = %q", got)
	}
	if f := s.Floors(); len(f) != 1 || f["body"]["wcag"] != 8 {
		t.Errorf("floors = %v", f)
	}
	if got, want := s.From["tiers"], filepath.Join(dir, "tiers.yaml"); got != want {
		t.Errorf("From[tiers] = %q, want %q", got, want)
	}
	for name, file := range s.From {
		if name != "tiers" && !strings.HasPrefix(file, "embedded:packs/") {
			t.Errorf("From[%s] = %q, want an embedded file", name, file)
		}
	}
}

// One name in two user directories is an error naming both; an empty directory argument is skipped.
func TestLoad_ClashAcrossDirs(t *testing.T) {
	pack := "version: 1\nname: mine\nsource: {citation: x}\nmetrics: {wcag: 'wcag(fg, bg)'}\n"
	a, b := t.TempDir(), t.TempDir()
	for _, d := range []string{a, b} {
		if err := os.WriteFile(filepath.Join(d, "mine.yaml"), []byte(pack), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if s := mustLoad(t, "", a); s.Packs["mine"] == nil {
		t.Error("pack in one dir not loaded")
	}
	_, err := Load(a, b)
	if err == nil || !strings.Contains(err.Error(), "rule pack mine is declared in both "+a) || !strings.Contains(err.Error(), b) {
		t.Errorf("clash: %v", err)
	}
}

// The published schema lists exactly the fields Pack decodes.
func TestSchema_MatchesPack(t *testing.T) {
	data, err := os.ReadFile("../../schema/rule-pack-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var got []string
	for k := range doc.Properties {
		got = append(got, k)
	}
	slices.Sort(got)
	want := yamlFields(reflect.TypeFor[Pack]())
	if !slices.Equal(got, want) {
		t.Errorf("schema properties %v, Pack fields %v", got, want)
	}
}

func yamlFields(t reflect.Type) []string {
	var out []string
	for f := range t.Fields() {
		out = append(out, strings.Split(f.Tag.Get("yaml"), ",")[0])
	}
	slices.Sort(out)
	return out
}

// The tiers pack and contrast.Tiers (used by `relmu contrast --tier`) hold the same floors.
func TestTiersPack_MatchesContrastTiers(t *testing.T) {
	floors := mustLoad(t, "").Floors()
	for _, tier := range contrast.Tiers {
		if f := floors[tier.Name]; f["wcag"] != tier.WCAG || f["apca"] != tier.APCA {
			t.Errorf("%s: pack %v, contrast %v/%v", tier.Name, f, tier.WCAG, tier.APCA)
		}
	}
}

// inGamut takes every gamut.Spaces name; Display P3 red lies just outside Rec.2020’s red–green edge.
func TestEnv_InGamutEverySpace(t *testing.T) {
	red := color.MustParse("color(display-p3 1 0 0)")
	for space, want := range map[string]bool{"srgb": false, "display-p3": true, "rec2020": false, "acescg": true} {
		s, err := Compile(map[string]*Pack{"p": {Version: 1, Name: "p", Metrics: map[string]string{"x": "inGamut(fg, '" + space + "') ? 1.0 : 0.0"}, Gates: map[string]GateSpec{
			"g": {Level: Soft, Applies: AppliesHues, Pass: "m.x == 1.0"},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if pass, _, err := s.Gates(AppliesHues)[0].Eval(red, red, nil); err != nil || pass != want {
			t.Errorf("inGamut(p3 red, %s) = %v, %v; want %v", space, pass, err, want)
		}
	}
}

// CEL colour functions fail evaluation, not silently, on a bad space or share.
func TestEnv_FunctionErrors(t *testing.T) {
	for _, expr := range []string{"mix(fg, bg, 2.0).oklch.l", "mix(fg, bg, 0.5, 'lab').oklch.l", "inGamut(fg, 'p3') ? 1.0 : 0.0", "cvd(fg, 'achromat').oklch.l", "cvd(fg, 'protan', 2.0).oklch.l"} {
		s, err := Compile(map[string]*Pack{"p": {Version: 1, Name: "p", Metrics: map[string]string{"x": expr}, Gates: map[string]GateSpec{
			"g": {Level: Soft, Applies: AppliesHues, Pass: "m.x > 0.0"},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.Gates(AppliesHues)[0].Eval(color.MustParse("gold"), color.MustParse("navy"), nil); err == nil {
			t.Errorf("%s: no error", expr)
		}
	}
	if c := color.MustParse("gold"); NewColour(c).Color() != c {
		t.Error("Colour.Color lost the colour")
	}
}

// The vision gate holds both just-noticeable differences: OKLab 0.02 binds on mid greys, CIEDE2000 1 on dark ones.
func TestVisionGate_Edges(t *testing.T) {
	g := mustLoad(t, "").Gates(AppliesStatus)[0]
	eval := func(a, b color.Color) bool {
		t.Helper()
		ok, _, err := g.Eval(a, b, nil)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	mid := color.OKLCH(0.5, 0, 0)
	if eval(mid, color.OKLCH(0.5198, 0, 0)) || !eval(mid, color.OKLCH(0.5202, 0, 0)) {
		t.Error("OKLab edge at 0.02")
	}
	dark := color.OKLCH(0.1, 0, 0)
	lo, hi := 0.0, 0.2
	for range 60 {
		if step := (lo + hi) / 2; contrast.DeltaE00(dark, color.OKLCH(0.1+step, 0, 0)) < 1 {
			lo = step
		} else {
			hi = step
		}
	}
	under, over := color.OKLCH(0.1+lo*0.99, 0, 0), color.OKLCH(0.1+lo*1.01, 0, 0)
	if contrast.DeltaEOK(dark, under) < 0.02 {
		t.Fatalf("OKLab binds too at ΔE00 1: %g", contrast.DeltaEOK(dark, under))
	}
	if eval(dark, under) || !eval(dark, over) {
		t.Errorf("CIEDE2000 edge at 1 (L step %g)", lo)
	}
}

type valueVal struct {
	types.Bool
	v any
}

func (v valueVal) Value() any { return v.v }

func TestColourOf_UnwrapsBothForms(t *testing.T) {
	c := color.MustParse("gold")
	if got := colourOf(valueVal{Bool: types.Bool(false), v: Colour{c: c}}); got != c {
		t.Errorf("Colour value = %v, want %v", got, c)
	}
	if got := colourOf(types.String("x")); got != (color.Color{}) {
		t.Errorf("non-colour = %v, want zero", got)
	}
}

func TestEval_RuntimeErrors(t *testing.T) {
	heavy := "[" + strings.TrimSuffix(strings.Repeat("1,", 100), ",") + "]"
	deep := "double(size(" + heavy + ".map(a, " + heavy + ".map(b, " + heavy + ".map(c, a + b + c)))))"
	s, err := Compile(map[string]*Pack{"p": {Version: 1, Name: "p", Gates: map[string]GateSpec{
		"pass":   {Level: Soft, Applies: AppliesHues, Pass: deep + " > 0.0"},
		"margin": {Level: Soft, Applies: AppliesHues, Pass: "true", Margin: deep},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range s.Gates(AppliesHues) {
		if _, _, err := g.Eval(color.Color{}, color.Color{}, nil); err == nil || !strings.Contains(err.Error(), "gate "+g.Name) {
			t.Errorf("%s error = %v", g.Name, err)
		}
	}
}

func TestNumber(t *testing.T) {
	if f, ok := number(3); !ok || f != 3 {
		t.Errorf("number(int) = %v, %v", f, ok)
	}
	if f, ok := number("3"); ok || f != 0 {
		t.Errorf("number(string) = %v, %v", f, ok)
	}
}

func TestLoad_BadUserPackAndStatError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte("version: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("broken pack loaded")
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(filepath.Join(file, "sub")); err == nil {
		t.Error("stat error ignored")
	}
}

func TestLoad_UnreadablePack(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "p.yaml")
	if err := os.WriteFile(file, []byte("version: 1\nname: p\nsource: {citation: x}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("unreadable pack accepted")
	}
}
