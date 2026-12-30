// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	cmdHarmony = "harmony"
	greenHex   = "#00ff00"
	yellowHex  = "#ffff00"
	blueHex    = "#0000ff"
)

type harmonyColour struct {
	Name  string `json:"name"`
	Hex   string `json:"hex"`
	OKLCH string `json:"oklch"`
}

func harmonyJSON(t *testing.T, getenv func(string) string, args ...string) []harmonyColour {
	t.Helper()
	code, out, errb := runCLI(t, getenv, append([]string{cmdHarmony, flagFormat, formatJSON}, args...)...)
	if code != exitOK {
		t.Fatalf("%v: %d %s", args, code, errb)
	}
	var got []harmonyColour
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestHarmony_WheelAndEveryScheme(t *testing.T) {
	wheel := harmonyJSON(t, env(), redName)
	if len(wheel) != 24 || wheel[0].Name != "h000" || wheel[23].Name != "h345" || wheel[0].Hex != redHex {
		t.Fatalf("default wheel: %+v", wheel)
	}
	wantLengths := map[string]int{
		"complementary": 2, "split-complementary": 3, "analogous": 3, "triadic": 3,
		"square": 4, "rectangle": 4, "monochromatic": 9,
	}
	for scheme, want := range wantLengths {
		t.Run(scheme, func(t *testing.T) {
			got := harmonyJSON(t, env(), redName, "--scheme", scheme)
			if len(got) != want {
				t.Fatalf("got %d colours, want %d", len(got), want)
			}
			if scheme != "monochromatic" && got[0].Name != "base" {
				t.Errorf("first name = %q, want base", got[0].Name)
			}
		})
	}
}

func TestHarmony_RYBPainterComplement(t *testing.T) {
	got := harmonyJSON(t, env(), redName, "--wheel", "ryb", "--scheme", "complementary")
	if len(got) != 2 || got[1].Hex != greenHex {
		t.Fatalf("RYB complementary red: %+v", got)
	}
	got = harmonyJSON(t, env(), redName, "--wheel", "ryb", "--scheme", "triadic")
	if len(got) != 3 || got[1].Hex != yellowHex || got[2].Hex != blueHex {
		t.Fatalf("RYB triadic red: %+v", got)
	}
}

func TestHarmony_MunsellOnlyWithInstalledData(t *testing.T) {
	code, _, errb := runCLI(t, env(), cmdHarmony, redName, "--wheel", "munsell")
	if code != exitUsage || !strings.Contains(errb, "oklch, ryb") {
		t.Fatalf("without data: %d %q", code, errb)
	}
	data := t.TempDir()
	putFile(t, data, "relmu/names/munsell.tsv", "# SPDX-"+"License-Identifier: LicenseRef-Facts\nred\t#ff0000\nyellow\t#ffff00\ngreen\t#00ff00\nblue\t#0000ff\n")
	getenv := env("XDG_DATA_HOME", data)
	got := harmonyJSON(t, getenv, redName, "--wheel", "munsell", "--scheme", "complementary")
	if len(got) != 2 || got[1].Hex != greenHex {
		t.Fatalf("installed Munsell complementary red: %+v", got)
	}
	if wheel := harmonyJSON(t, getenv, redName, "--wheel", "munsell"); len(wheel) != 24 {
		t.Fatalf("installed Munsell wheel has %d colours", len(wheel))
	}
}

func TestHarmony_RefusesUnknownWheelAndScheme(t *testing.T) {
	for _, args := range [][]string{
		{cmdHarmony, redName, "--wheel", "rgb"},
		{cmdHarmony, redName, "--scheme", "bogus"},
	} {
		if code, _, errb := runCLI(t, env(), args...); code != exitUsage {
			t.Errorf("%v: %d %q", args, code, errb)
		}
	}
}
