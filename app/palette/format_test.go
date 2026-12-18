// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const unformatted = `# my palette
version: 1
name: t
colors:
  white: "#ffffff"  # paper
  amber: rgb(234 179 8)
  black: oklch(15.91% 0 0)
variants:
  dark:
    kind: dark
    tone: { normal: amber, bright: amber }
    colors:
      bg: { value: black }
      fg: { value: "#eab308", serves: [accent] }
      mid: { value: "mix(black, white, 50, srgb)" }
      hue: { value: "hue(black, amber)" }
      chroma: { value: "saturation(black, amber)" }
      nested: { value: "lightness(hue(black, amber), white)" }
`

func TestFormat_Canonical(t *testing.T) {
	out, changed, err := Format([]byte(unformatted), "t")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"# my palette", "# paper", `amber: "oklch(79.52% 0.1617 86.05)"`, `white: "oklch(100% 0 0)"`,
		`fg: {value: "oklch(79.52% 0.1617 86.05)", serves: [accent]}`, `value: "mix(black, white, 50, srgb)"`, `value: "hue(black, amber)"`, `value: "saturation(black, amber)"`, `value: "lightness(hue(black, amber), white)"`, "value: black",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if a, b, w := strings.Index(s, "amber:"), strings.Index(s, "black:"), strings.Index(s, "white:"); a >= b || b >= w {
		t.Errorf("colours not sorted:\n%s", s)
	}
	if strings.Index(s, "bg:") > strings.Index(s, "fg:") || strings.Index(s, "fg:") > strings.Index(s, "mid:") {
		t.Errorf("variant colours reordered:\n%s", s)
	}
	if changed != 3 {
		t.Errorf("changed = %d, want 3 (white, amber, fg)", changed)
	}
}

// A second run changes nothing, on a fresh file and on the Deus port.
func TestFormat_Idempotent(t *testing.T) {
	deus, err := os.ReadFile(deusFile)
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string][]byte{"inline": []byte(unformatted), "deus": deus} {
		once, _, err := Format(in, name)
		if err != nil {
			t.Fatal(err)
		}
		twice, changed, err := Format(once, name)
		if err != nil {
			t.Fatal(err)
		}
		if string(once) != string(twice) || changed != 0 {
			t.Errorf("%s: second run changed %d values:\n%s\n---\n%s", name, changed, once, twice)
		}
	}
}

func TestFormat_Errors(t *testing.T) {
	bad := strings.Replace(unformatted, "rgb(234 179 8)", "rgb(234 179)", 1)
	if _, _, err := Format([]byte(bad), "t"); err == nil || !strings.Contains(err.Error(), "colour amber") {
		t.Errorf("err = %v", err)
	}
	if _, _, err := Format([]byte("version: 2\n"), "t"); err == nil {
		t.Error("version 2 accepted")
	}
}

// Marshal keeps key order, so a palette survives Parse → Marshal → Parse unchanged.
func TestOrdered_MarshalRoundTrip(t *testing.T) {
	p, err := Parse([]byte(unformatted), "t")
	if err != nil {
		t.Fatal(err)
	}
	out, err := yaml.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	q, err := Parse(out, "t")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !reflect.DeepEqual(p, q) {
		t.Errorf("round trip differs:\n%s", out)
	}
	if !strings.Contains(string(out), "white: '#ffffff'\n    amber:") {
		t.Errorf("key order lost:\n%s", out)
	}
}

// Variant colours encode in flow style, and a value holding flow indicators survives the round trip.
func TestColorSpec_FlowStyle(t *testing.T) {
	in := Ordered[ColorSpec]{{"bg", ColorSpec{Value: "mix(ink, ash, 8)"}}, {"accent", ColorSpec{Value: "ember", Serves: []string{"orange", "h045"}}}}
	out, err := yaml.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	want := "bg: {value: 'mix(ink, ash, 8)'}\naccent: {value: ember, serves: [orange, h045]}\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	var back Ordered[ColorSpec]
	if err := yaml.Unmarshal(out, &back); err != nil || !reflect.DeepEqual(back, in) {
		t.Errorf("round trip %v, %v", back, err)
	}
}

// The old key soul still reads, as tone, with a warning; both keys in one variant are an error.
func TestParse_SoulIsDeprecatedTone(t *testing.T) {
	old := "version: 1\nname: x\ncolors: {s: '#808080'}\nvariants:\n  dark: {kind: dark, soul: {normal: s, bright: s}, colors: {}}\n"
	p, err := Parse([]byte(old), "old.yaml")
	if err != nil || p.Variants[0].Value.Tone != (Tone{Normal: "s", Bright: "s"}) || p.Variants[0].Value.Soul != nil || len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "soul is now called tone") {
		t.Fatalf("%+v %v", p, err)
	}
	both := strings.Replace(old, "soul: {normal: s, bright: s}", "tone: {normal: s, bright: s}, soul: {normal: s, bright: s}", 1)
	if _, err := Parse([]byte(both), "both.yaml"); err == nil || !strings.Contains(err.Error(), "both tone and soul") {
		t.Errorf("both keys: %v", err)
	}
	if p, err := Parse([]byte(strings.Replace(old, "soul:", "tone:", 1)), "new.yaml"); err != nil || len(p.Warnings) != 0 {
		t.Errorf("tone: %v %v", p.Warnings, err)
	}
}
