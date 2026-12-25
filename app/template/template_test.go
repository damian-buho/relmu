// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package template

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"
	gotemplate "text/template"

	"kiota.ch/damian-buho/relmu/color"
)

// hexBlue, hexWhite and hexBlack are the test colours.
const (
	hexBlue  = "#7cafc2"
	hexWhite = "#ffffff"
	hexBlack = "#000000"
)

var blue = color.MustParse(hexBlue)

// call runs a filter through text/template, the way a user’s template does.
func call(t *testing.T, pipe string) (string, error) {
	t.Helper()
	return Go("t", "{{ "+pipe+" }}", map[string]any{"c": blue, "white": color.MustParse(hexWhite), "black": color.MustParse(hexBlack)})
}

// Every string filter on one colour, the numeric ones on both sides of their 0…1 bounds.
func TestFilters(t *testing.T) {
	for pipe, want := range map[string]string{
		".c | hex": hexBlue, ".c | hex_no_hash": "7cafc2", ".c | hex_upper": "#7CAFC2", ".c | rgb": "rgb(124, 175, 194)",
		".c | rgba 0.5": "rgba(124, 175, 194, 0.5)", ".c | rgba 0": "rgba(124, 175, 194, 0)", ".c | rgba 1": "rgba(124, 175, 194, 1)",
		".c | rgb_float": "0.48627451 0.68627451 0.76078431", ".black | rgb_float": "0.00000000 0.00000000 0.00000000",
		".white | rgb_float": "1.00000000 1.00000000 1.00000000", ".c | rgb_csv": "124,175,194", ".white | rgb_csv": "255,255,255", ".black | rgb_csv": "0,0,0", ".c | oklch": blue.String(),
		".c | alpha 0.5 | hex": "#7cafc280", ".c | alpha 1 | hex": hexBlue, ".c | alpha 0 | hex": "#7cafc200",
		".white | lighten 1 | hex": hexWhite, ".white | darken 1 | hex": hexBlack, ".black | lighten 1 | hex": hexWhite,
		".c | alpha 0.5 | lighten 0 | hex": "#7cafc280", ".c | ansi256": "109",
	} {
		if got, err := call(t, pipe); err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", pipe, got, err, want)
		}
	}
	for _, pipe := range []string{".c | rgba 1.0001", ".c | rgba -0.0001", ".c | alpha 1.0001", ".c | alpha -0.0001", ".c | lighten 1.0001", ".c | darken 1.0001", ".c | lighten -1.0001"} {
		if got, err := call(t, pipe); err == nil || !strings.Contains(err.Error(), "outside 0…1") {
			t.Errorf("%s = %q, %v; want outside 0…1", pipe, got, err)
		}
	}
	if _, err := call(t, ".missing | hex"); err == nil {
		t.Error("missing key rendered")
	}
}

// lighten and darken move OKLCH lightness only, by the given amount.
func TestFilters_LightnessOnly(t *testing.T) {
	got, err := shiftL("lighten", 0.1, blue)
	if err != nil || math.Abs(got.L-blue.L-0.1) > 1e-12 || got.C != blue.C || got.H != blue.H {
		t.Errorf("lighten 0.1: %+v %v", got, err)
	}
}

// Cube corners, an exact cube colour and both ends of the grey ramp; never 0…15.
func TestANSI256(t *testing.T) {
	for hex, want := range map[string]int{
		hexBlack: 16, hexWhite: 231, "#ff0000": 196, "#5f87af": 67, "#808080": 244, "#080808": 232, "#eeeeee": 255, hexBlue: 109,
	} {
		if got := ANSI256(color.MustParse(hex)); got != want {
			t.Errorf("ANSI256(%s) = %d, want %d", hex, got, want)
		}
	}
}

// Mustache sees every parameterless filter as a field; values are HTML-escaped unless tripled.
func TestMustache(t *testing.T) {
	f := Fields(blue)
	if _, ok := f["rgba"]; ok || len(f) != 8 {
		t.Errorf("fields %v", slices.Sorted(maps.Keys(f)))
	}
	got, err := Mustache("{{c.hex_no_hash}} {{c.ansi256}} {{n}} {{{n}}} {{missing}}.", map[string]any{"c": f, "n": "a&b"})
	if err != nil || got != "7cafc2 109 a&amp;b a&b ." {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := Mustache("{{> secrets}}", nil); err == nil || !strings.Contains(err.Error(), "cannot include files") {
		t.Errorf("partial: %v", err)
	}
	if _, err := Mustache("{{#open}}", nil); err == nil {
		t.Error("unclosed section rendered")
	}
}

// The filter table names stay sorted and complete.
func TestNames(t *testing.T) {
	want := []string{"alpha", "ansi256", "darken", "hex", "hex_no_hash", "hex_upper", "lighten", "oklch", "rgb", "rgb_csv", "rgb_float", "rgba"}
	if got := Names(); !slices.Equal(got, want) {
		t.Errorf("Names() = %v", got)
	}
}

// Strict Mustache fails on a variable that does not resolve; plain Mustache renders it empty, as the spec says.
func TestMustacheStrict(t *testing.T) {
	const bg = "#0d0d0d"
	ctx := map[string]any{"name": "Deus", "colors": map[string]any{"bg": map[string]any{"hex": bg}}, "list": []any{map[string]any{"x": 1}}}
	for text, want := range map[string]string{
		"{{name}} {{colors.bg.hex}}":                "Deus #0d0d0d",
		"{{#colors}}{{bg.hex}}{{/colors}}":          bg,
		"{{#list}}{{x}}{{.}}{{/list}}":              "1map[x:1]",
		"{{^missing}}{{colors.bg.hex}}{{/missing}}": bg,
	} {
		if got, err := MustacheStrict(text, ctx); err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", text, got, err, want)
		}
	}
	for _, text := range []string{"{{nam}}", "{{colors.bgg.hex}}", "{{colors.bg.hex.x}}", "{{#list}}{{colors.bgg.hex}}{{/list}}", "{{^list}}{{nope}}{{/list}}"} {
		if _, err := MustacheStrict(text, ctx); err == nil || !strings.Contains(err.Error(), "missing variable") {
			t.Errorf("%s: err = %v", text, err)
		}
		if got, err := Mustache("{{colors.bgg.hex}}", ctx); err != nil || got != "" {
			t.Errorf("plain: %q %v", got, err)
		}
	}
}

const deusDarkTitle = "Deus Dark"

// title capitalises each word as str.title does, non-ASCII included; a non-letter starts a word.
func TestTitle(t *testing.T) {
	for in, want := range map[string]string{"Deus dark": deusDarkTitle, "émber  LIGHT": "Émber  Light", "": "", "x": "X", "dark-high-contrast": "Dark-High-Contrast", "2nd": "2Nd"} {
		if got := Title(in); got != want {
			t.Errorf("Title(%q) = %q, want %q", in, got, want)
		}
	}
	out, err := Go("t", `{{title "deus dark"}}`, nil)
	if err != nil || out != deusDarkTitle {
		t.Errorf("Go title: %q %v", out, err)
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		deusDarkTitle:   "deus-dark",
		"Émber  LIGHT":  "ember--light",
		"a_b/c.d":       "abcd",
		"Café Ã©":       "cafe-a",
		"dark-high-2.0": "dark-high-20",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMustacheStrict_ParseError(t *testing.T) {
	if _, err := MustacheStrict("{{#open}}", map[string]any{}); err == nil || !strings.Contains(err.Error(), "mustache:") {
		t.Errorf("err = %v", err)
	}
}

func TestGo_ExtraFuncAndParseError(t *testing.T) {
	got, err := Go("t", `{{shout .}}`, "hi", gotemplate.FuncMap{"shout": func(s string) string { return strings.ToUpper(s) + "!" }})
	if err != nil || got != "HI!" {
		t.Errorf("Go with extra = %q, %v", got, err)
	}
	if _, err := Go("t", "{{", nil); err == nil {
		t.Error("Go parsed a broken template")
	}
}
