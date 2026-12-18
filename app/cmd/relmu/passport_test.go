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

// relmu inspect gives each declared colour its passport and each variant its widest gamut, closest hues and vision verdict.
func TestInspect_Ember(t *testing.T) {
	ember := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	code, out, errb := runCLI(t, env(), "inspect", ember, "--format", "json")
	if code != exitOK {
		t.Fatalf("%d %s", code, errb)
	}
	var got struct {
		Colors []struct {
			Name  string `json:"name"`
			Hex   string `json:"hex"`
			Gamut struct {
				Smallest string `json:"smallest"`
			} `json:"gamut"`
		} `json:"colors"`
		Variants []struct {
			Name          string `json:"name"`
			WidestGamut   string `json:"widestGamut"`
			VisionPairs   int    `json:"visionPairs"`
			VisionFailing int    `json:"visionFailing"`
			ClosestHues   *struct {
				DeltaE float64 `json:"deltaE"`
			} `json:"closestHues"`
		} `json:"variants"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Colors) != 4 || got.Colors[0].Name != "ink" || got.Colors[0].Hex != "#1b1b1f" || got.Colors[0].Gamut.Smallest != "srgb" {
		t.Errorf("colours %+v", got.Colors)
	}
	if len(got.Variants) != 2 {
		t.Fatalf("variants %+v", got.Variants)
	}
	for _, v := range got.Variants {
		if v.WidestGamut != "srgb" || v.VisionPairs != 4 || v.VisionFailing != 0 || v.ClosestHues == nil || v.ClosestHues.DeltaE <= 0 {
			t.Errorf("%s: %+v", v.Name, v)
		}
	}
	if code, _, _ := runCLI(t, env(), "inspect", filepath.Join(t.TempDir(), "missing.yaml")); code != exitFile {
		t.Errorf("missing palette: %d", code)
	}
	code, out, _ = runCLI(t, env(), "inspect", ember, "--format", "markdown")
	if code != exitOK || !strings.HasPrefix(out, "# Ember colours\n\n- **ink** `#1b1b1f`: fits sRGB") || !strings.Contains(out, "\n## Variants\n") || !strings.Contains(out, "- **dark**: Every colour fits sRGB.") {
		t.Errorf("markdown: %d %q", code, out)
	}
}
