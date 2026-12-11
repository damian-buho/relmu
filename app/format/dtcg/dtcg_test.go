// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dtcg

import (
	"bytes"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/internal/labtest"
)

var update = flag.Bool("update", false, "rewrite testdata/dtcg/ from the exporter")

const (
	deusDark     = "deus-dark.tokens.json"
	deusLight    = "deus-light.tokens.json"
	deusResolver = "deus.resolver.json"
)

// Deus renders one tokens file per variant and a resolver switching them; every file is valid JSON and golden.
func TestExport_Deus(t *testing.T) {
	files, err := Exporter{}.Export(labtest.EmbeddedTheme(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, []string{deusDark, deusLight, deusResolver}) {
		t.Fatalf("files %v", got)
	}
	for name, data := range files {
		if *update {
			if err := os.WriteFile(filepath.Join("..", "..", "testdata", "dtcg", name), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if !json.Valid(data) {
			t.Errorf("%s is not JSON", name)
		}
		if !bytes.Equal(data, importtest.Fixture(t, "dtcg", name)) {
			t.Errorf("%s differs; rerun with -update and review the diff", name)
		}
	}
	var resolver struct {
		Version   string `json:"version"`
		Modifiers map[string]struct {
			Contexts map[string][]map[string]string `json:"contexts"`
			Default  string                         `json:"default"`
		} `json:"modifiers"`
		ResolutionOrder []map[string]string `json:"resolutionOrder"`
	}
	if err := json.Unmarshal(files[deusResolver], &resolver); err != nil {
		t.Fatal(err)
	}
	m := resolver.Modifiers[modifier]
	if resolver.Version != "2025.10" || m.Default != "dark" || m.Contexts["light"][0]["$ref"] != deusLight || resolver.ResolutionOrder[0]["$ref"] != "#/modifiers/theme" {
		t.Errorf("resolver %+v", resolver)
	}
	if !bytes.Contains(files[deusDark], []byte(`"bg": {
    "$type": "color",
    "$value": {
      "colorSpace": "oklch",
      "components": [
        0.1591,
        0,
        0
      ],
      "hex": "#0d0d0d"
    }
  }`)) {
		t.Error("bg token shape")
	}
}

// Each variant file imports back and re-exports byte for byte.
func TestImport_RoundTrip(t *testing.T) {
	for _, name := range []string{deusDark, deusLight} {
		data := importtest.Fixture(t, "dtcg", name)
		p, err := Importer{}.Import(data)
		if err != nil {
			t.Fatal(err)
		}
		if p.Name != "Deus" || p.Description != "Black and gold, white and amber." {
			t.Errorf("%s: %q %q", name, p.Name, p.Description)
		}
		files, err := Exporter{}.Export(importtest.Resolve(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(files[name], data) {
			t.Errorf("%s round trip:\n%s", name, files[name])
		}
	}
}

// The spec’s Example 11 token, aliases, group $type, shared groups, other spaces and the hex fallback.
func TestImport_Shapes(t *testing.T) {
	doc := `{
  "color": {
    "$type": "color",
    "bg": {"$value": {"colorSpace": "srgb", "components": [0, 0, 0]}},
    "fg": {"$value": {"colorSpace": "oklch", "components": [0.7016, 0.3225, 328.363], "alpha": 1, "hex": "#ff00ff"}},
    "accent": {"$value": "{color.fg}"},
    "link": {"$value": {"colorSpace": "hsl", "components": [120, 100, 25]}},
    "info": {"$value": {"colorSpace": "rec2020", "components": [0, 0, 1], "hex": "#0000ff"}},
    "cursor": {"$value": {"colorSpace": "oklab", "components": [1, 0, 0]}},
    "border": {"$value": {"colorSpace": "srgb-linear", "components": [1, 0, 0]}},
    "warning": {"$value": "#ffff00"},
    "space": {"$type": "dimension", "$value": {"value": 4, "unit": "px"}}
  }
}`
	p, err := Importer{}.Import([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	th := importtest.Resolve(t, p)
	importtest.Expect(t, th, "dark", map[string]string{
		"bg": "#000000", "fg": "#ff00ff", "accent": "#ff00ff", "link": "hsl(120 100% 25%)",
		"info": "#0000ff", "cursor": "#ffffff", "border": "#ff0000", "warning": "#ffff00",
	})
}

// Broken documents name what is wrong.
func TestImport_Errors(t *testing.T) {
	for doc, want := range map[string]string{
		`[]`: "not an object",
		`{"a": {"$type": "dimension", "$value": 1}}`:                                               "no color token",
		`{"bg": {"$type": "color", "$value": "{fg}"}, "fg": {"$type": "color", "$value": "{bg}"}}`: "alias chain deeper than 16",
		`{"bg": {"$type": "color", "$value": "{nope}"}}`:                                           "alias {nope} names no color token",
		`{"bg": {"$type": "color", "$value": {"colorSpace": "rec2020", "components": [0, 0, 0]}}}`: `colorSpace "rec2020" is not read yet`,
		`{"bg": {"$type": "color", "$value": {"colorSpace": "srgb", "components": [0, 0]}}}`:       "needs 3 components, got 2",
		`{"bg": {"$type": "color", "$value": {"colorSpace": "srgb", "components": [0, "x", 0]}}}`:  `component "x"`,
		`{"bg": {"$type": "color", "$value": 7}}`:                                                  "neither a colour object nor a string",
		`{"x": {"$type": "color", "$value": "#000"}}`:                                              "no colour for bg",
	} {
		_, err := Importer{}.Import([]byte(doc))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", doc, err, want)
		}
	}
}
