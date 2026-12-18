// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"slices"
	"strings"
	"testing"
)

// picoTag is a framework variable the tests serve.
const picoTag = "css--pico-primary"

const frameworkPalette = `version: 1
name: t
colors: {ink: '#101010', paper: '#f0f0f0'}
variants:
  v:
    kind: dark
    tone: {normal: paper, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: ink}
      fg: {value: paper}
      accent: {value: paper, serves: [css--pico-primary]}
`

// A css-- framework variable is a tag like any other: served, listed by its variant and measured in the report.
func TestFrameworkTag_Resolves(t *testing.T) {
	th, err := theme(t, bare, frameworkPalette)
	if err != nil {
		t.Fatal(err)
	}
	v := th.Variants[0]
	if !slices.Contains(v.Tags(), picoTag) {
		t.Errorf("%s missing from %v", picoTag, v.Tags())
	}
	if c, err := v.Pick(picoTag); err != nil || c.Hex() != "#f0f0f0" {
		t.Errorf("pick = %s, %v", c.Hex(), err)
	}
	if err := v.PickAll(v.Tags()); err != nil {
		t.Fatal(err)
	}
	r, err := th.Report()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(r.Variants[0].Tags, func(tr TagReport) bool { return tr.Tag == picoTag }) {
		t.Errorf("report tags %v", r.Variants[0].Tags)
	}
}

// A framework variable only one variant serves is asked of that variant alone.
func TestFrameworkTag_PerVariant(t *testing.T) {
	th, err := theme(t, bare, `version: 1
name: t
colors: {ink: '#101010', paper: '#f0f0f0'}
variants:
  dark:
    kind: dark
    tone: {normal: paper, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: ink}
      accent: {value: paper, serves: [css--pico-primary]}
  light:
    kind: light
    tone: {normal: ink, bright: ink}
    colors:
      bg: {value: paper}
      bg-line: {value: paper}
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range th.Variants {
		if err := v.PickAll(v.Tags()); err != nil {
			t.Errorf("%s: %v", v.Name, err)
		}
	}
	if slices.Contains(th.Variants[1].Tags(), picoTag) {
		t.Error("light lists the framework variable it does not serve")
	}
}

// A framework tag names a CSS custom property; anything malformed is not one.
func TestCSSProperty(t *testing.T) {
	for tag, want := range map[string]string{picoTag: "--pico-primary", "css--bs-body-bg": "--bs-body-bg", "css---x": "---x", "css--a_b-2": "--a_b-2"} {
		if got, ok := CSSProperty(tag); !ok || got != want {
			t.Errorf("%s = %q, %v, want %q", tag, got, ok, want)
		}
	}
	for _, tag := range []string{"css--", "css-pico", "css--1x", "css--a b", "--pico", "pico--x", "css--é"} {
		if got, ok := CSSProperty(tag); ok {
			t.Errorf("%s = %q, want none", tag, got)
		}
	}
}

// Serves takes a vocabulary tag, a colour the variant declares or a css-- variable; any other name is an error.
func TestServes_Strict(t *testing.T) {
	for serve, want := range map[string]string{
		"bg":         "",
		"ink":        "",
		"faint-bg":   "",
		picoTag:      "",
		"bg-panle":   `serves "bg-panle"`,
		"faint-nope": `serves "faint-nope"`,
		"css--":      `serves "css--"`,
	} {
		_, err := theme(t, bare, strings.Replace(frameworkPalette, "serves: ["+picoTag+"]", "serves: ["+serve+"]", 1))
		if want == "" && err != nil {
			t.Errorf("%s: %v", serve, err)
		}
		if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v, want %q", serve, err, want)
		}
	}
}
