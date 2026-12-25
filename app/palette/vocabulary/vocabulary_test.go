// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vocabulary

import (
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/color"
)

const (
	eps      = 1e-9
	orange   = "orange"
	stepZero = "h000"
	stepOne  = "h015"
	pink     = "pink"
	red      = "red"
)

func mustDefault(t *testing.T) *Vocabulary {
	t.Helper()
	v, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDefault_Shape(t *testing.T) {
	v := mustDefault(t)
	var names []string
	for _, h := range v.Hues {
		names = append(names, h.Name)
	}
	if got := strings.Join(names, ","); got != "red,orange,brown,yellow,green,teal,cyan,blue,indigo,purple,magenta,pink" {
		t.Errorf("hues = %v", names)
	}
	if n := len(v.Roles); n < 25 || n > 35 {
		t.Errorf("%d syntax roles, want about 30", n)
	}
	tiers := map[string]bool{}
	for _, r := range v.Roles {
		tiers[r.Tier] = true
		if v.Tiers[r.Name] != r.Tier || !slices.Equal(v.Fallback[r.Name], r.Fallback) {
			t.Errorf("role %s not folded into tiers and fallback", r.Name)
		}
	}
	for _, tier := range []string{"critical", "structural", "semantic", "contextual", "ambient"} {
		if !tiers[tier] {
			t.Errorf("no role uses tier %s", tier)
		}
	}
	if v.Tiers["comment"] != "ambient" || v.Tiers["keyword"] != "structural" {
		t.Errorf("comment %s, keyword %s", v.Tiers["comment"], v.Tiers["keyword"])
	}
	if slices.Contains(v.Order, "bright-brown") || !slices.Contains(v.Order, "bright-pink") {
		t.Errorf("order generates brown or misses pink: %v", v.Order)
	}
}

// Wheel bins flip 7.5° either side of each step, including the wrap at 352.5°.
func TestWheelStep_BinEdges(t *testing.T) {
	v := mustDefault(t)
	cases := []struct {
		h    float64
		want string
	}{
		{0, stepZero},
		{7.5 - eps, stepZero},
		{7.5, stepOne},
		{22.5 - eps, stepOne},
		{22.5, "h030"},
		{352.5 - eps, "h345"},
		{352.5, stepZero},
		{359.999, stepZero},
		{180, "h180"},
	}
	for _, c := range cases {
		if got := v.WheelStep(color.OKLCH(0.6, 0.1, c.h)); got != c.want {
			t.Errorf("hue %v: %s, want %s", c.h, got, c.want)
		}
	}
}

// A hue name flips at the midpoint between neighbouring centres, both sides.
func TestHueName_Midpoints(t *testing.T) {
	v := mustDefault(t)
	cases := []struct {
		h    float64
		want string
	}{
		{41 - eps, red},
		{41 + eps, orange},
		{70.5 - eps, orange},
		{70.5 + eps, "yellow"},
		{165 - eps, "green"},
		{165 + eps, "teal"},
		{342.5 - eps, "magenta"},
		{342.5 + eps, pink},
		{11 - eps, pink},
		{11 + eps, red},
	}
	for _, c := range cases {
		if got := v.HueName(color.OKLCH(0.7, 0.1, c.h)); got != c.want {
			t.Errorf("hue %v: %s, want %s", c.h, got, c.want)
		}
	}
}

// Brown is orange’s hue under L 0.5; at 0.5 itself the colour is orange.
func TestHueName_BrownBelow(t *testing.T) {
	v := mustDefault(t)
	for _, c := range []struct {
		l    float64
		want string
	}{{0.5 - eps, "brown"}, {0.5, orange}} {
		if got := v.HueName(color.OKLCH(c.l, 0.1, 55)); got != c.want {
			t.Errorf("L %v: %s, want %s", c.l, got, c.want)
		}
	}
}

// Under 0.02 chroma a colour serves no hue name and no wheel step; at 0.02 it does.
func TestAchromatic_Edge(t *testing.T) {
	v := mustDefault(t)
	under := color.OKLCH(0.6, 0.02-eps, 250)
	if v.HueName(under) != "" || v.WheelStep(under) != "" {
		t.Errorf("chroma under 0.02 serves %q %q", v.HueName(under), v.WheelStep(under))
	}
	at := color.OKLCH(0.6, 0.02, 250)
	if v.HueName(at) != "blue" || v.WheelStep(at) != "h255" {
		t.Errorf("chroma 0.02 serves %q %q", v.HueName(at), v.WheelStep(at))
	}
}

func TestWheelHue(t *testing.T) {
	v := mustDefault(t)
	for tag, want := range map[string]bool{stepZero: true, "h345": true, stepOne: true, "h360": false, "h010": false, "hue1": false, "h00": false} {
		if _, ok := v.WheelHue(tag); ok != want {
			t.Errorf("%s: ok %v, want %v", tag, ok, want)
		}
	}
}

func TestHueCentre(t *testing.T) {
	v := mustDefault(t)
	for name, want := range map[string]struct {
		h  float64
		ok bool
	}{
		red:          {27, true},
		"bright-red": {27, true},
		"brown":      {55, true},
		"h030":       {30, true},
		"nope":       {0, false},
	} {
		h, ok := v.HueCentre(name)
		if ok != want.ok || (ok && h != want.h) {
			t.Errorf("%s = %v %v, want %v %v", name, h, ok, want.h, want.ok)
		}
	}
}

func TestParse_Errors(t *testing.T) {
	cases := map[string]string{
		"version: 2\n": "version 2",
		"version: [":   "vocabulary t.yaml",
		"version: 1\nfallback: {keyword: [accent]}\nroles: [{name: keyword, tier: text, fallback: [x]}]\n": "also has a fallback",
		"version: 1\ntiers: {keyword: text}\nroles: [{name: keyword, tier: text, fallback: [x]}]\n":        "also has a tiers",
		"version: 1\nstatus: [[only]]\n": "needs at least two tags",
		"version: 1\nnope: 1\n":          "field nope not found",
	}
	for in, want := range cases {
		if _, err := Parse([]byte(in), "t.yaml"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", in, err, want)
		}
	}
}

func TestLoad_File(t *testing.T) {
	v, err := Load("default.yaml")
	d, _ := Default()
	if err != nil || len(v.Hues) != len(d.Hues) || len(v.Roles) != len(d.Roles) {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err := Load("/nonexistent/v.yaml"); err == nil {
		t.Error("missing file loaded")
	}
}

func TestParse_MinimalInitialisesMaps(t *testing.T) {
	v, err := Parse([]byte("version: 1\n"), "t.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if v.Fallback == nil || v.Tiers == nil {
		t.Errorf("maps not initialised: fallback %v tiers %v", v.Fallback, v.Tiers)
	}
}

func TestOrder_EmptyDocument(t *testing.T) {
	if got := order(&yaml.Node{}, &Vocabulary{}); got != nil {
		t.Errorf("order of an empty document = %v, want nil", got)
	}
}
