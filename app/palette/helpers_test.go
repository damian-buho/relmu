// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
)

type strictInner struct {
	Name string `yaml:"name"`
}

type strictShape struct {
	Inner      strictInner            `yaml:"inner"`
	Items      []strictInner          `yaml:"items"`
	Map        map[string]strictInner `yaml:"map"`
	Hidden     string                 `yaml:"-"`
	Plain      string
	unexported int
}

type failingYAML struct{}

func (failingYAML) MarshalYAML() (any, error) { return nil, errors.New("boom") }

func parseNode(t *testing.T, src string) *yaml.Node {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Content[0]
}

func TestOrdered_MarshalError(t *testing.T) {
	_, err := (Ordered[failingYAML]{{Key: "bad", Value: failingYAML{}}}).MarshalYAML()
	if err == nil || !strings.Contains(err.Error(), `key "bad": boom`) {
		t.Errorf("MarshalYAML error = %v", err)
	}
}

func TestFormat_Edges(t *testing.T) {
	if mapValue(nil, "x") != nil || mapValue(&yaml.Node{Kind: yaml.ScalarNode}, "x") != nil || mapValue(parseNode(t, "a: 1\n"), "b") != nil {
		t.Error("mapValue accepted nil, scalar or missing key")
	}
	const noColors = "version: 1\nname: t\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n"
	if _, _, err := Format([]byte(noColors), "t"); err != nil {
		t.Errorf("Format without variant colours: %v", err)
	}
	badLiteral := noColors + "    colors:\n      x: {value: '#zz'}\n"
	if _, _, err := Format([]byte(badLiteral), "t"); err == nil || !strings.Contains(err.Error(), "variant v, colour x") {
		t.Errorf("bad variant literal error = %v", err)
	}
}

func TestSourceAndMixEdges(t *testing.T) {
	if parseMix("mix(a, b, nope)") != nil {
		t.Error("parseMix accepted a bad percent")
	}
	if got := declaredSource("a", "v", "b").Kind; got != SourceServedBy {
		t.Errorf("declaredSource served kind = %q", got)
	}
	if got := (&Source{Kind: SourceMix, Mix: &MixSource{A: "a", B: "b", Percent: 25, Space: "srgb"}}).String(); got != "mix(a, b, 25, srgb)" {
		t.Errorf("mix string = %q", got)
	}
	if got := (&Source{Kind: "custom"}).String(); got != "custom" {
		t.Errorf("unknown source string = %q", got)
	}
}

func TestCallAndEvaluateEdges(t *testing.T) {
	for _, in := range []string{"f g(a)", "f(a)b", "f(a)g)", "f(a, (b)", "f(a"} {
		if _, _, ok := call(in); ok {
			t.Errorf("call(%q) accepted", in)
		}
	}
	lookup := func(n string) (color.Color, error) {
		if n == nopeTag {
			return color.Color{}, fmt.Errorf("unknown %s", n)
		}
		return color.MustParse("gold"), nil
	}
	for expr, want := range map[string]string{
		"mix(a, b, nope)": "invalid syntax",
		"darken(a)":       "expected darken(a, points)",
		"darken(nope, 5)": "unknown nope",
	} {
		if _, err := evaluate(expr, lookup, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", expr, err, want)
		}
	}
}

func TestStatsEdges(t *testing.T) {
	if _, _, err := (&Variant{Name: "v"}).stat(StatMostBright); err == nil || !strings.Contains(err.Error(), "needs a palette colour") {
		t.Errorf("empty palette stat error = %v", err)
	}
	if got := statScore("bogus", color.MustParse("red")); !math.IsInf(got, -1) {
		t.Errorf("unknown stat score = %v", got)
	}
}

func TestTagsKnownTagWheel(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	th := &Theme{vocab: vocab}
	if !th.knownTag(map[string]bool{}, "h000") || th.knownTag(map[string]bool{}, "h001") {
		t.Error("wheel tag acceptance wrong")
	}
}

func TestStrict(t *testing.T) {
	if err := strict(parseNode(t, "a: 1\n"), nil); err != nil {
		t.Errorf("nil type: %v", err)
	}
	inner := reflect.TypeFor[strictInner]()
	ok := parseNode(t, "name: ok\n")
	if err := strict(ok, inner); err != nil {
		t.Errorf("valid mapping: %v", err)
	}
	if err := strict(parseNode(t, "bad: 1\n"), inner); err == nil || !strings.Contains(err.Error(), "field bad not found") {
		t.Errorf("unknown struct field: %v", err)
	}
	mapType := reflect.TypeFor[map[string]strictInner]()
	if err := strict(parseNode(t, "a:\n  name: ok\n"), mapType); err != nil {
		t.Errorf("valid map: %v", err)
	}
	if err := strict(parseNode(t, "a:\n  bad: 1\n"), mapType); err == nil || !strings.Contains(err.Error(), "field bad not found") {
		t.Errorf("bad map value: %v", err)
	}
	seqType := reflect.TypeFor[[]strictInner]()
	if err := strict(parseNode(t, "- name: ok\n"), seqType); err != nil {
		t.Errorf("valid sequence: %v", err)
	}
	if err := strict(parseNode(t, "- bad: 1\n"), seqType); err == nil || !strings.Contains(err.Error(), "field bad not found") {
		t.Errorf("bad sequence item: %v", err)
	}
	if err := strict(parseNode(t, "<<:\n  name: ok\n"), inner); err != nil {
		t.Errorf("merge mapping: %v", err)
	}
	if err := strict(parseNode(t, "<<:\n  - name: ok\n  - name: also\n"), inner); err != nil {
		t.Errorf("merge sequence: %v", err)
	}
	if err := strict(parseNode(t, "<<:\n  - name: ok\n  - bad: 1\n"), inner); err == nil || !strings.Contains(err.Error(), "field bad not found") {
		t.Errorf("bad merge sequence: %v", err)
	}
	alias := parseNode(t, "a: &x {name: ok}\nb: *x\n").Content[3]
	if err := strict(alias, inner); err != nil {
		t.Errorf("alias: %v", err)
	}
	badAlias := parseNode(t, "a: &x {bad: 1}\nb: *x\n").Content[3]
	if err := strict(badAlias, inner); err == nil || !strings.Contains(err.Error(), "field bad not found") {
		t.Errorf("bad alias: %v", err)
	}
	fields := strictFields(reflect.TypeOf(strictShape{unexported: 7}))
	for _, name := range []string{"inner", "plain"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("strictFields missing %q: %v", name, fields)
		}
	}
	for _, name := range []string{"hidden", "unexported"} {
		if _, ok := fields[name]; ok {
			t.Errorf("strictFields kept %q", name)
		}
	}
}
