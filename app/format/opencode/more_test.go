// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import (
	"strings"
	"testing"
)

func TestExporter_Apps(t *testing.T) {
	apps := (Exporter{}).Apps()
	if len(apps) != 1 || apps[0].Name != "opencode" || apps[0].Format != "opencode" {
		t.Errorf("apps = %+v", apps)
	}
}

func TestImport_MoreErrors(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{`not json`, "opencode:"},
		{`{"theme": 1}`, "is not an object"},
		{`{"defs": {"a": 1}, "theme": {"text": "a"}}`, "is not a colour"},
		{`{"base": 1}`, "is not an object"},
		{`{"base": {"@dialog": {"x": "bogus"}}, "dark": {}}`, "@dialog.x"},
		{`{"base": {"categorical": [1]}, "dark": {}}`, "categorical[0]"},
		{`{"base": {"categorical": ["zebra"]}, "dark": {"hue": {"zebra": {"400": "bogus"}}}}`, "categorical[0] zebra"},
		{`{"base": {"background": {"base": "$bad"}, "text": {"base": "#fff"}, "bad": 1}, "dark": {}}`, "is not a colour"},
	} {
		if _, err := (Importer{}).Import([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.in, err, tc.want)
		}
	}
}

func TestImport_MoreValid(t *testing.T) {
	v1 := `{"name": "Extra", "theme": {"background": "#000000", "text": "#ffffff", "extra": "none", "transparentThing": "transparent"}}`
	p, err := (Importer{}).Import([]byte(v1))
	if err != nil || p.Name != "Extra" || len(p.Variants) != 2 {
		t.Errorf("v1 extras: %+v, %v", p, err)
	}
	for _, doc := range []string{
		`{"base": {"background": {"base": "#000"}, "text": {"base": "#fff"}, "@dialog": {"gone": "transparent"}}, "dark": {}}`,
		`{"base": {"background": {"base": "#000"}, "text": {"base": "#fff"}, "categorical": ["missing"]}, "dark": {}}`,
	} {
		if _, err := (Importer{}).Import([]byte(doc)); err != nil {
			t.Errorf("%s: %v", doc, err)
		}
	}
}
