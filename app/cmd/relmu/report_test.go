// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// reportApp builds an app writing to buffers with colour forced on or off.
func reportApp(colorOn bool) (*app, *bytes.Buffer, *bytes.Buffer) {
	var out, errb bytes.Buffer
	getenv := env()
	if colorOn {
		getenv = env("FORCE_COLOR", "3")
	}
	a := newApp(strings.NewReader(""), &out, &errb, getenv)
	return a, &out, &errb
}

// sampleReport is a synthetic report holding every rendering branch.
func sampleReport() *palette.Report {
	yes, no := true, false
	hue := 120.0
	mix := &palette.MixSource{A: inkName, B: "paper", Percent: 25, Space: "oklab"}
	failing := func(hard bool, fix *palette.PairFix) palette.PairReport {
		return palette.PairReport{
			RulePair: palette.RulePair{FG: "fg", BG: "bg", Tier: tierBody, Hard: hard},
			FGHex:    hexWhite, BGHex: hexBlack, WCAG: 1.5, APCA: 10, Pass: false, Fix: fix,
		}
	}
	seen := map[string]palette.VisionMeasure{
		"protan": {DeltaE: 0.01, DeltaE00: 1},
		"deutan": {DeltaE: 0.02, DeltaE00: 2},
		"tritan": {DeltaE: 0.03, DeltaE00: 3},
	}
	return &palette.Report{
		Name: "demo", Gamut: color.DisplayP3.Name, Failures: 3, Notes: 2,
		Base: []palette.BaseColor{{Name: inkName, Hex: hexBlack}},
		Variants: []palette.VariantReport{{
			Name: darkName, Kind: palette.KindDark,
			Floors: map[string]palette.FloorSpec{
				tierBody: {WCAG: 7, APCA: 75}, tierText: {WCAG: 4.5, APCA: 60},
				"custom": {WCAG: 3, APCA: 30}, "aaa": {WCAG: 2, APCA: 20},
			},
			Tags: []palette.TagReport{
				{Tag: "bg", Group: palette.GroupBackground, Hex: hexBlack, Source: palette.Source{Kind: palette.SourceDeclared, Value: "bg"}, WCAG: 21, APCA: 100, Tier: tierBody, Pass: &yes},
				{Tag: "fg", Group: palette.GroupText, Hex: hexWhite, Before: hexEEE, Source: palette.Source{Kind: palette.SourceDeclared, Mix: mix}, WCAG: 21, APCA: 100, Tier: tierBody, Pass: &yes},
				{Tag: "bad", Group: palette.GroupText, Hex: "#333333", Source: palette.Source{Kind: palette.SourceServedBy, Wheel: true, Color: accentTag, Value: accentTag}, WCAG: 1.2, APCA: 10, Tier: tierBody, Pass: &no},
				{Tag: "fb", Group: palette.GroupFramework, Hex: "#444444", Source: palette.Source{Kind: palette.SourceFallback, Tag: "fg"}, WCAG: 2, APCA: 20, Tier: tierBody, Pass: &no},
				{Tag: "weird", Group: palette.GroupFramework, Hex: "#555555", Source: palette.Source{Kind: "mystery"}, WCAG: 3, APCA: 30, Tier: "custom"},
				{Tag: "html", Group: palette.GroupFramework, Hex: "#666666", Source: palette.Source{Kind: palette.SourceFallback, Tag: "body (synthetic)"}, WCAG: 3, APCA: 30},
				{Tag: "served", Group: palette.GroupFramework, Hex: "#888888", Source: palette.Source{Kind: palette.SourceServedBy, Color: accentTag, Value: accentTag}, WCAG: 3, APCA: 30},
				{Tag: "served2", Group: palette.GroupFramework, Hex: "#898989", Source: palette.Source{Kind: palette.SourceServedBy, Color: accentTag, Value: otherName}, WCAG: 3, APCA: 30},
				{Tag: cmdMix, Group: palette.GroupFramework, Hex: "#8a8a8a", Source: palette.Source{Kind: palette.SourceMix, Mix: mix}, WCAG: 3, APCA: 30},
				{Tag: "gen", Group: palette.GroupFramework, Hex: "#8b8b8b", Source: palette.Source{Kind: palette.SourceGenerated, Tone: inkName, Hue: &hue}, WCAG: 3, APCA: 30},
				{Tag: "a", Group: palette.GroupStatus, Hex: redHex, Source: palette.Source{Kind: palette.SourceDeclared, Value: redName}, WCAG: 4, APCA: 50, Tier: tierText, Pass: &yes},
				{Tag: "b", Group: palette.GroupStatus, Hex: "#00ff00", Source: palette.Source{Kind: palette.SourceDeclared, Value: "green"}, WCAG: 4, APCA: 50, Tier: tierText, Pass: &yes},
			},
			TextOnBackground: []palette.PairReport{
				failing(true, &palette.PairFix{Tag: "fg", Hex: hexEEE, Change: palette.ChangeLighter}),
				failing(true, &palette.PairFix{Tag: "bg", Hex: "#111111", Change: palette.ChangeDarker}),
				{RulePair: palette.RulePair{FG: "fg", BG: "bg", Tier: tierBody}, FGHex: hexWhite, BGHex: hexBlack, WCAG: 5, APCA: 40, Pass: false},
				{RulePair: palette.RulePair{FG: "fg", BG: "bg", Tier: tierBody}, FGHex: hexWhite, BGHex: hexBlack, WCAG: 21, APCA: 100, Pass: true},
				{RulePair: palette.RulePair{FG: "fg", BG: "bg-element", Tier: tierText}, FGHex: hexWhite, BGHex: hexBlack, WCAG: 21, APCA: 100, Pass: true},
			},
			Closest: []palette.HuePair{{A: "a", B: "b", DeltaE: 0.01, LookAlike: true}},
			StatusColors: []palette.VisionPair{
				{A: "a", B: "b", Seen: seen, Pass: false, Hard: true},
				{A: "a", B: "b", Seen: seen, Pass: false, Hard: false},
			},
			Adjustments: []palette.AdjustmentReport{
				{Adjustment: palette.Adjustment{Tag: "fg", Tiers: []string{tierBody}}, Change: palette.ChangeLighter, FromHex: hexEEE, ToHex: hexWhite},
				{Adjustment: palette.Adjustment{Tag: "fg", Tiers: []string{tierBody}}, Change: palette.ChangeDarker, FromHex: hexEEE, ToHex: hexDDD},
				{Adjustment: palette.Adjustment{Tag: "fg", Tiers: []string{tierBody}}, Change: palette.ChangeMoreColourful, FromHex: hexEEE, ToHex: hexDDD},
				{Adjustment: palette.Adjustment{Tag: "fg", Tiers: []string{"distinct from a"}, Note: "no lightness passes, best effort"}, Change: palette.ChangeLessColourful, FromHex: hexEEE, ToHex: hexDDD},
			},
			Mapped: []palette.MappingReport{{Mapping: palette.Mapping{Tag: "fg", DeltaE: 0.012}, FromOKLCH: "oklch(1 0 0)", ToOKLCH: "oklch(1 0 0)", FromHex: hexWhite, ToHex: "#fefefe"}},
		}},
		Wider: []*palette.Report{{
			Name: "demo", Gamut: color.SRGBSpace.Name,
			Variants: []palette.VariantReport{{
				Name: darkName, Kind: palette.KindDark,
				Floors: map[string]palette.FloorSpec{tierBody: {WCAG: 7, APCA: 75}},
				Tags: []palette.TagReport{
					{Tag: "bg", Group: palette.GroupBackground, Hex: hexBlack, WCAG: 21, APCA: 100, Pass: &yes},
					{Tag: "fg", Group: palette.GroupText, Hex: "#333333", WCAG: 1.2, APCA: 10, Tier: tierBody, Pass: &no},
				},
			}},
		}},
	}
}

func TestReport_RenderingBranches(t *testing.T) {
	for _, colorOn := range []bool{true, false} {
		a, out, _ := reportApp(colorOn)
		rep := sampleReport()
		a.report(rep, true)
		got := out.String()
		for _, want := range []string{"demo in display-p3", "Base colours", "dark theme", "Colours moved into", hexWhite} {
			if !strings.Contains(got, want) {
				t.Errorf("color %v: report lacks %q", colorOn, want)
			}
		}
	}
}

func TestReport_SummaryAndTSV(t *testing.T) {
	a, out, errb := reportApp(false)
	rep := sampleReport()
	a.buildSummary(rep, "demo.yaml")
	got := out.String()
	if !strings.Contains(got, "Problems") || !strings.Contains(got, "Notes") || !strings.Contains(strings.ToLower(errb.String()), "--all") {
		t.Errorf("summary missing sections:\n%s\n%s", got, errb)
	}

	a, out, _ = reportApp(false)
	a.format = formatTSV
	a.applyColor()
	a.buildSummary(rep, "demo.yaml")
	got = out.String()
	if !strings.Contains(got, "tag\tdisplay-p3\tdark\tbad\t") || !strings.Contains(got, "text\tdisplay-p3\tdark\tfg\tbg") || !strings.Contains(got, "status\tdisplay-p3\tdark\ta\tb") {
		t.Errorf("summary TSV missing records:\n%s", got)
	}

	a, out, _ = reportApp(false)
	a.format = formatTSV
	a.applyColor()
	a.buildReport(rep)
	got = out.String()
	for _, want := range []string{"tag\tdisplay-p3\tdark\tfg\t", "text\tdisplay-p3\tdark\tfg\tbg\t#ffffff\t#000000", "adjustment\tdisplay-p3\tdark\tfg", "variant\tsrgb\t"} {
		if !strings.Contains(got, want) {
			t.Errorf("full TSV lacks %q:\n%s", want, got)
		}
	}
}

func TestReport_Helpers(t *testing.T) {
	if tierLabel("custom-tier") != "custom-tier" || deficiencyLabel(otherName) != otherName || groupLabel(palette.GroupFramework) == "" {
		t.Error("fallback labels wrong")
	}
	for _, tag := range []string{"bg", "bg-selection", "bg-line", "bg-panel", "bg-element", "ansi-black", "search-bg", otherName} {
		_ = place(tag)
	}
	if place(otherName) != "" || place("bg") == "" {
		t.Error("place unknown or bg wrong")
	}
	sources := []palette.Source{
		{Kind: palette.SourceDeclared, Value: "fg"},
		{Kind: palette.SourceDeclared, Mix: &palette.MixSource{A: "a", B: "b", Percent: 50}},
		{Kind: palette.SourceServedBy, Wheel: true, Color: accentTag, Value: accentTag},
		{Kind: palette.SourceServedBy, Color: accentTag, Value: accentTag},
		{Kind: palette.SourceServedBy, Color: accentTag, Value: otherName},
		{Kind: palette.SourceFallback, Tag: "fg"},
		{Kind: palette.SourceFallback, Tag: "thing (x)"},
		{Kind: palette.SourceGenerated, Tone: inkName, Hue: new(10.0)},
		{Kind: palette.SourceMix, Mix: &palette.MixSource{A: "a", B: "b", Percent: 50}},
		{Kind: "unknown"},
	}
	for _, s := range sources {
		if sourceWords(s) == "" {
			t.Errorf("sourceWords(%+v) empty", s)
		}
	}
	cyc := shown{tags: map[string]palette.TagReport{
		"a": {Tag: "a", Source: palette.Source{Kind: palette.SourceFallback, Tag: "b"}},
		"b": {Tag: "b", Source: palette.Source{Kind: palette.SourceFallback, Tag: "a"}},
	}}
	if cyc.root("a") == "" || cyc.hex("missing") != hexBlack {
		t.Error("shown root/hex fallback wrong")
	}
	rep := sampleReport()
	if got := variantLabel(rep, rep.Variants[0]); !strings.Contains(got, "display-p3") {
		t.Errorf("variantLabel = %q", got)
	}
	a, _, _ := reportApp(true)
	if a.chip("x", hexShortWhite, hexShortBlack) == "x" || a.tight("x", hexShortWhite, hexShortBlack) == "" || a.sample(hexShortWhite, hexShortBlack) == "" {
		t.Error("coloured chips missing")
	}
	if got := floorList(map[string]palette.FloorSpec{"zzz": {}, tierBody: {}, "aaa": {}}); strings.Join(got, ",") != "body,aaa,zzz" {
		t.Errorf("floorList = %v", got)
	}
	a.baseColours(nil)
	a.floorsLegend(shown{vr: palette.VariantReport{}})
	a.textOnBackground(shown{vr: palette.VariantReport{}})
	a.adjustments(shown{vr: palette.VariantReport{}})
	a.statusColours(shown{vr: palette.VariantReport{}})
	a.lookAlike(shown{vr: palette.VariantReport{}})
	_, _ = a.findings(&palette.Report{Wider: []*palette.Report{{Name: "w", Variants: []palette.VariantReport{{Name: "v", TextOnBackground: []palette.PairReport{{RulePair: palette.RulePair{FG: "fg", BG: "bg", Tier: tierBody, Hard: true}, Pass: false}}}}}}})
	if got := a.fixWords(sampleReport().Variants[0].TextOnBackground[0]); !strings.Contains(got, "make it lighter") {
		t.Errorf("fixWords = %q", got)
	}
}
