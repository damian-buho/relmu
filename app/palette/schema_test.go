// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The published schema lists exactly the fields Palette and VariantSpec decode.
func TestSchema_MatchesPalette(t *testing.T) {
	data, err := os.ReadFile("../../schema/palette-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]struct {
			AdditionalProperties struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"additionalProperties"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	check := func(what string, props []string, typ reflect.Type) {
		slices.Sort(props)
		if want := yamlFields(typ); !slices.Equal(props, want) {
			t.Errorf("%s: schema %v, Go %v", what, props, want)
		}
	}
	var top, variant []string
	for k := range doc.Properties {
		top = append(top, k)
	}
	for k := range doc.Properties["variants"].AdditionalProperties.Properties {
		variant = append(variant, k)
	}
	check("palette", top, reflect.TypeFor[Palette]())
	check("variant", variant, reflect.TypeFor[VariantSpec]())
}

func yamlFields(t reflect.Type) []string {
	var out []string
	for f := range t.Fields() {
		if name, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); name != "-" {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
