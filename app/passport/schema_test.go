// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package passport

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The published schema lists exactly the JSON fields of Passport and each type under it.
func TestSchema_MatchesPassport(t *testing.T) {
	data, err := os.ReadFile("../../schema/passport-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	type object struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	var doc struct {
		object
		Defs map[string]object `json:"$defs"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	types := map[string]reflect.Type{
		"": reflect.TypeFor[Passport](), "notation": reflect.TypeFor[Notation](), "gamut": reflect.TypeFor[Gamut](),
		"fit": reflect.TypeFor[Fit](), "physical": reflect.TypeFor[Physical](), "wavelength": reflect.TypeFor[Wavelength](),
		"temperature": reflect.TypeFor[Temperature](), "perception": reflect.TypeFor[Perception](),
		"measure": reflect.TypeFor[Measure](), "names": reflect.TypeFor[Names](), "match": reflect.TypeFor[Match](),
	}
	if len(doc.Defs)+1 != len(types) {
		t.Errorf("schema defines %d objects, Go %d", len(doc.Defs)+1, len(types))
	}
	for name, typ := range types {
		obj := doc.object
		if name != "" {
			obj = doc.Defs[name]
		}
		got := slices.Sorted(maps.Keys(obj.Properties))
		var want []string
		for f := range typ.Fields() {
			want = append(want, strings.Split(f.Tag.Get("json"), ",")[0])
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q: schema %v, Go %v", name, got, want)
		}
	}
}
