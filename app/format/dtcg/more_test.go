// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dtcg

import (
	"encoding/json"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/color"
)

const (
	colorSpaceKey = "colorSpace"
	componentsKey = "components"
	srgbKey       = "srgb"
)

func TestExporter_MoreBranches(t *testing.T) {
	if (Exporter{}).Name() != formatName || (Exporter{}).Gamut() != color.DisplayP3 {
		t.Error("name or gamut")
	}
	th := deustest.Theme(t)
	th.Author = "Someone"
	if _, err := (Exporter{}).Export(th); err != nil {
		t.Errorf("author export: %v", err)
	}
	dup := deustest.Theme(t)
	dup.Variants = append(dup.Variants, dup.Variants[0])
	if _, err := (Exporter{}).Export(dup); err == nil || !strings.Contains(err.Error(), "two variants write") {
		t.Errorf("duplicate variants: %v", err)
	}
	v := value(color.MustParse("rgba(10, 20, 30, 0.5)"))
	if _, ok := lookup(v, "alpha"); !ok {
		t.Error("translucent colour has no alpha")
	}
	if _, err := (object{{"k", make(chan int)}}).MarshalJSON(); err == nil {
		t.Error("object channel marshal succeeded")
	}
	if _, err := indent(object{{"k", make(chan int)}}); err == nil {
		t.Error("indent channel succeeded")
	}
	if _, err := marshal(make(chan int), ""); err == nil {
		t.Error("marshal channel succeeded")
	}
}

func TestImport_MoreBranches(t *testing.T) {
	if (Importer{}).Name() != formatName || len((Importer{}).Extensions()) != 2 {
		t.Error("name or extensions")
	}
	for _, doc := range []string{"", "{", "]", `{"a":`, `{"a":1,"b"`, `[1,`, `{"a":}`} {
		if _, err := (Importer{}).Import([]byte(doc)); err == nil {
			t.Errorf("%q: no error", doc)
		}
	}
	if _, err := colorValue(object{{colorSpaceKey, srgbKey}, {componentsKey, []any{json.Number("bad")}}}); err == nil {
		t.Error("bad number accepted")
	}
	if _, err := colorValue(object{{colorSpaceKey, srgbKey}, {componentsKey, []any{true, json.Number("0"), json.Number("0")}}}); err == nil {
		t.Error("boolean component accepted")
	}
	if _, err := colorValue(object{
		{colorSpaceKey, srgbKey},
		{componentsKey, []any{json.Number("0"), json.Number("0"), json.Number("0")}},
		{"alpha", json.Number("bad")},
	}); err == nil {
		t.Error("bad alpha accepted")
	}
	if _, err := colorValue(object{
		{colorSpaceKey, "rec2020"},
		{componentsKey, []any{json.Number("0"), json.Number("0"), json.Number("0")}},
		{"hex", "zzz"},
	}); err == nil {
		t.Error("bad hex fallback accepted")
	}
	split := `{"a": {"bg": {"$type": "color", "$value": "#000"}}, "b": {"fg": {"$type": "color", "$value": "#fff"}}}`
	if _, err := (Importer{}).Import([]byte(split)); err == nil {
		t.Error("non-shared group names accepted")
	}
}
