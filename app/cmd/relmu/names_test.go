// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// Literals the name tests share.
const (
	nameCmd = "name"
	gold    = "gold"
	blueHue = "blue"
)

type nameOut struct {
	Hue, Wheel string
	Sets       []nameMatch
	Palette    []nameMatch
}

func nameJSON(t *testing.T, getenv func(string) string, args ...string) nameOut {
	t.Helper()
	code, out, errb := runCLI(t, getenv, append([]string{nameCmd, "--format", "json"}, args...)...)
	if code != exitOK {
		t.Fatalf("%v: %d %s", args, code, errb)
	}
	var got nameOut
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// relmu name gives the hue name, wheel step and each chosen set’s nearest entry; an exact entry is ΔE00 0.
func TestName_SetsHueAndWheel(t *testing.T) {
	got := nameJSON(t, env(), "#acc2d9", "--set", "xkcd", "--set", "css")
	if got.Hue != blueHue || got.Wheel != "h255" || len(got.Sets) != 2 {
		t.Fatalf("got %+v", got)
	}
	if m := got.Sets[0]; m.Set != "xkcd" || m.Name != "cloudy blue" || m.DeltaE != 0 || m.Licence != "CC0-1.0" {
		t.Errorf("xkcd: %+v", m)
	}
	if got := nameJSON(t, env(), "#808080", "--set", "css"); got.Hue != "" || got.Wheel != "" || got.Sets[0].Name != "gray" {
		t.Errorf("achromatic: %+v", got)
	}
}

// A user set in the data home joins the built-in ones.
func TestName_UserSet(t *testing.T) {
	data := t.TempDir()
	putFile(t, data, "relmu/names/inks.tsv", "# SPDX-"+"License-Identifier: MIT\nmy ink\t#112233\n")
	got := nameJSON(t, env("XDG_DATA_HOME", data), "#112234", "--set", "inks")
	if m := got.Sets[0]; m.Name != "my ink" || m.DeltaE <= 0 || m.DeltaE >= 1 || m.Licence != "MIT" {
		t.Errorf("got %+v", m)
	}
}

// With --palette, each variant’s nearest tag, tags sharing its colour joined; --variant keeps one.
func TestName_Palette(t *testing.T) {
	ember := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	got := nameJSON(t, env(), "#1b1b1f", "--set", "css", "--palette", ember)
	if len(got.Palette) != 2 || got.Palette[0].Variant != "dark" || got.Palette[0].DeltaE != 0 || !strings.Contains(got.Palette[0].Name, "bg") {
		t.Fatalf("got %+v", got.Palette)
	}
	if got := nameJSON(t, env(), "#1b1b1f", "--set", "css", "--palette", ember, "--variant", "light"); len(got.Palette) != 1 || got.Palette[0].Variant != "light" {
		t.Errorf("--variant: %+v", got.Palette)
	}
}

func TestName_Refuses(t *testing.T) {
	ember := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	for want, args := range map[string][]string{
		`not "ghost"`:               {nameCmd, gold, "--set", "ghost"},
		"--variant needs --palette": {nameCmd, gold, "--variant", "dark"},
		`no variant "dim"`:          {nameCmd, gold, "--palette", ember, "--variant", "dim"},
	} {
		if code, _, errb := runCLI(t, env(), args...); code != exitUsage || !strings.Contains(errb, want) {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
	if code, _, _ := runCLI(t, env(), nameCmd, "not-a-colour"); code != exitBadColour {
		t.Errorf("bad colour: %d", code)
	}
}
