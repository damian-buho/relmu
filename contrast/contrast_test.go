// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast

import (
	"math"
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

// Signed Lc printed by apca-w3 0.1.9 APCAcontrast(sRGBtoY(text), sRGBtoY(bg)), used as a black box only.
func TestAPCA_W3Reference(t *testing.T) {
	rows := []struct {
		text, bg string
		lc       float64
	}{
		{"#888888", hexWhite, 63.056469930209424},
		{hexWhite, "#888888", -68.54146436644962},
		{hexBlack, "#aaaaaa", 58.146262578561334},
		{"#aaaaaa", hexBlack, -56.24113336839742},
		{hexNavy, "#ddeeff", 91.66830811481631},
		{"#ddeeff", hexNavy, -93.06770049484275},
		{hexNavy, "#223344", 0},
		{"#223344", hexNavy, 0},
		{hexBlack, hexWhite, 106.04067321268862},
		{hexWhite, hexBlack, -107.88473318309848},
		{"#d5c8a0", "#0d0d0d", -73.26545081089539},
		{"#7a5c21", "#fcf9f0", 77.26093251237218},
		{"#0d0d0d", "#0e0e0e", 0},
	}
	for _, r := range rows {
		if got := APCA(color.MustParse(r.text), color.MustParse(r.bg)); math.Abs(got-r.lc) > 1e-9 {
			t.Errorf("APCA(%s on %s) = %v, apca-w3 %v", r.text, r.bg, got, r.lc)
		}
	}
}

// Alpha is composited before measuring: half black on white is grey, fully transparent is the background.
func TestContrast_CompositesAlpha(t *testing.T) {
	white, black := color.MustParse("white"), color.MustParse("black")
	grey := black.WithAlpha(0.5).Over(white)
	if got, want := WCAG(black.WithAlpha(0.5), white), WCAG(grey, white); got != want || got >= 21 {
		t.Errorf("half black on white = %v, want %v below 21", got, want)
	}
	if got := WCAG(black.WithAlpha(0), white); got != 1 {
		t.Errorf("transparent on white = %v, want 1", got)
	}
	if got, want := WCAG(black.WithAlpha(0.5), white), WCAG(white, black.WithAlpha(0.5)); got != want {
		t.Errorf("alpha broke symmetry: %v vs %v", got, want)
	}
	if got, want := APCA(black.WithAlpha(0.5), white), APCA(grey, white); got != want {
		t.Errorf("half black APCA = %v, want %v", got, want)
	}
	if got := APCA(black.WithAlpha(0), white); got != 0 {
		t.Errorf("transparent APCA = %v, want 0", got)
	}
}

func TestAPCAY_ClipEdges(t *testing.T) {
	if got := APCAY(0.5, 0.5+apcaDeltaYMin*0.99); got != 0 {
		t.Errorf("ΔY under the minimum gave %v", got)
	}
	if got := APCAY(0.5, 0.5+apcaDeltaYMin*1.01); got != 0 {
		t.Errorf("tiny ΔY above the minimum but under the low clip gave %v", got)
	}
	if got := APCAY(0, 1); got <= 0 {
		t.Errorf("black on white gave %v, want positive", got)
	}
	if got := APCAY(1, 0); got >= 0 {
		t.Errorf("white on black gave %v, want negative", got)
	}
}

func TestWCAG_BlackWhite(t *testing.T) {
	b, w := color.MustParse("#000"), color.MustParse("#fff")
	if got := WCAG(b, w); math.Abs(got-21) > 1e-12 || WCAG(w, b) != got {
		t.Fatalf("WCAG(black, white) = %v, want 21 both ways", got)
	}
	if got := WCAG(w, w); got != 1 {
		t.Fatalf("WCAG(white, white) = %v", got)
	}
}

func TestTiers_EdgeBothSides(t *testing.T) {
	for _, tier := range Tiers {
		if !tier.Meets(tier.WCAG, tier.APCA) || !tier.Meets(tier.WCAG, -tier.APCA) {
			t.Errorf("%s: exact floor %v/%v refused", tier.Name, tier.WCAG, tier.APCA)
		}
		if tier.Meets(tier.WCAG-0.01, tier.APCA) {
			t.Errorf("%s: WCAG %v accepted", tier.Name, tier.WCAG-0.01)
		}
		if tier.Meets(tier.WCAG, tier.APCA-0.1) || tier.Meets(tier.WCAG, -(tier.APCA-0.1)) {
			t.Errorf("%s: Lc %v accepted", tier.Name, tier.APCA-0.1)
		}
	}
	text, _ := TierByName("text")
	if !text.Meets(4.50, 60.0) || text.Meets(4.49, 60.0) || text.Meets(4.50, 59.9) {
		t.Error("text tier edges 4.49/4.50 and Lc 59.9/60.0 wrong")
	}
	if _, err := TierByName("loud"); err == nil {
		t.Error("unknown tier accepted")
	}
}

func TestStrictest(t *testing.T) {
	if tier, ok := Strictest(color.MustParse("#000"), color.MustParse("#fff")); !ok || tier.Name != "body" {
		t.Errorf("black on white: %v %v", tier, ok)
	}
	if _, ok := Strictest(color.MustParse("#777"), color.MustParse("#888")); ok {
		t.Error("grey on grey reached a tier")
	}
}
