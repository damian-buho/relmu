// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

// VisionHeading opens the report’s colour-vision section, which palette-lab’s report never had.
const VisionHeading = "Status pairs under colour-vision simulation (Machado 2009, severity 1; OKLab ΔE/ΔE00):"

// verdictYes is the report’s word for a passing tag, pair or vision pair, as palette-lab writes it.
const verdictYes = "yes"

// closestShown is how many closest hue pairs the report lists.
const closestShown = 4

// Report is the machine form of a build: every picked tag, pair, close hue pair and adjustment.
type Report struct {
	Name     string          `json:"name"`
	Gamut    string          `json:"gamut"`
	Base     []BaseColor     `json:"base,omitempty"`
	Variants []VariantReport `json:"variants"`
	Failures int             `json:"failures"`
	Notes    int             `json:"notes"`
	Wider    []*Report       `json:"wider,omitempty"`
}

// BaseColor is one of the palette’s own colours: a named input every variant resolves from.
type BaseColor struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

// VariantReport is one variant of a Report.
type VariantReport struct {
	Name             string               `json:"name"`
	Kind             string               `json:"kind"`
	Tags             []TagReport          `json:"tags"`
	TextOnBackground []PairReport         `json:"textOnBackground"`
	Closest          []HuePair            `json:"closest"`
	StatusColors     []VisionPair         `json:"statusColors"`
	Adjustments      []AdjustmentReport   `json:"adjustments"`
	Mapped           []MappingReport      `json:"mapped"`
	Floors           map[string]FloorSpec `json:"floors"`
}

// MappingReport is a Mapping with its colours spelled out.
type MappingReport struct {
	Mapping
	FromOKLCH string `json:"fromOKLCH"`
	FromHex   string `json:"fromHex"`
	ToOKLCH   string `json:"toOKLCH"`
	ToHex     string `json:"toHex"`
}

// TagReport is one picked tag measured on the variant background; a background tag measures the main text on it instead.
type TagReport struct {
	Tag    string  `json:"tag"`
	Group  string  `json:"group"`
	Hex    string  `json:"hex"`
	Before string  `json:"before,omitempty"`
	OKLCH  string  `json:"oklch"`
	Source Source  `json:"source"`
	WCAG   float64 `json:"wcag"`
	APCA   float64 `json:"apca"`
	Tier   string  `json:"tier,omitempty"`
	Pass   *bool   `json:"pass,omitempty"`
	Hue    string  `json:"hue,omitempty"`
	Wheel  string  `json:"wheel,omitempty"`
}

// PairReport is one contrast pair and its verdict.
type PairReport struct {
	RulePair
	FGHex string  `json:"fgHex"`
	BGHex string  `json:"bgHex"`
	WCAG  float64 `json:"wcag"`
	APCA  float64 `json:"apca"`
	Pass  bool    `json:"pass"`
	// Fix is the smallest lightness change that makes a failing hard pair pass: which side, to what colour.
	Fix *PairFix `json:"fix,omitempty"`
}

// PairFix names the side of a pair to change and a colour that works, lightness moved, hue and chroma kept.
type PairFix struct {
	Tag    string `json:"tag"`
	Hex    string `json:"hex"`
	Change string `json:"change"`
}

// HuePair is two different hue names and their OKLab distance, with the soft distinctness verdict.
type HuePair struct {
	A        string  `json:"a"`
	B        string  `json:"b"`
	DeltaE   float64 `json:"deltaE"`
	Distinct bool    `json:"distinct"`
	// LookAlike is set when a gate build solves (solve: chroma) still fails: the two look almost the same to anyone.
	LookAlike bool `json:"lookAlike"`
}

// VisionPair is two status tags measured under each simulated colour-vision deficiency, with the gate verdict.
type VisionPair struct {
	A      string                   `json:"a"`
	B      string                   `json:"b"`
	Seen   map[string]VisionMeasure `json:"seen"`
	Pass   bool                     `json:"pass"`
	Hard   bool                     `json:"hard"`
	Margin float64                  `json:"margin"`
}

// VisionMeasure is the distance of a simulated pair in OKLab and CIEDE2000.
type VisionMeasure struct {
	DeltaE   float64 `json:"deltaE"`
	DeltaE00 float64 `json:"deltaE00"`
}

// Adjustment directions.
const (
	ChangeLighter       = "lighter"
	ChangeDarker        = "darker"
	ChangeMoreColourful = "more-colorful"
	ChangeLessColourful = "less-colorful"
)

// Tag groups, in the order the report shows them.
const (
	GroupBackground = "background"
	GroupText       = "text"
	GroupStatus     = "status"
	GroupSyntax     = "syntax"
	GroupTerminal   = "terminal"
	GroupFramework  = "framework"
)

// Groups lists every tag group in report order.
var Groups = []string{GroupBackground, GroupText, GroupStatus, GroupSyntax, GroupTerminal, GroupFramework}

// AdjustmentReport is an Adjustment with its colours spelled out and the way it moved.
type AdjustmentReport struct {
	Adjustment
	Change  string  `json:"change"`
	FromL   float64 `json:"fromL"`
	ToL     float64 `json:"toL"`
	FromHex string  `json:"fromHex"`
	ToHex   string  `json:"toHex"`
}

// Report measures every picked tag and pair; a failure is a tiered tag or hard pair below its tier.
func (t *Theme) Report() (*Report, error) {
	r := &Report{Name: t.Name, Gamut: t.space.Name}
	if len(t.Variants) > 0 {
		for _, e := range t.Variants[0].palette {
			r.Base = append(r.Base, BaseColor{Name: e.Key, Hex: e.Value.Hex()})
		}
	}
	for _, v := range t.Variants {
		vr := VariantReport{Name: v.Name, Kind: v.Kind}
		vr.Floors = map[string]FloorSpec{}
		for name, f := range v.floors {
			vr.Floors[name] = FloorSpec{WCAG: f["wcag"], APCA: f["apca"]}
		}
		bg, _ := v.Background()
		fg, _ := v.Pick("fg")
		for _, tag := range v.Picked() {
			p := v.picked[tag]
			// a background is a surface, so it is measured with the main text on it, not against itself.
			fgc, bgc := p.Color, bg
			g := t.group(v, tag)
			if g == GroupBackground {
				fgc, bgc = fg, p.Color
			}
			tr := TagReport{
				Tag: tag, Group: g, Hex: p.Color.Hex(), OKLCH: p.Color.String(), Source: p.Source,
				WCAG: contrast.WCAG(fgc, bgc), APCA: math.Abs(contrast.APCA(fgc, bgc)),
				Hue: t.vocab.HueName(p.Color), Wheel: t.vocab.WheelStep(p.Color),
			}
			if b := p.Before.Hex(); b != tr.Hex {
				tr.Before = b
			}
			if tier, ok := v.tiers[tag]; ok {
				pass, err := t.passes(p.Color, bg, v.floors[tier])
				if err != nil {
					return nil, err
				}
				tr.Tier, tr.Pass = tier, &pass
				if !pass {
					r.Failures++
				}
			}
			vr.Tags = append(vr.Tags, tr)
		}
		for _, rp := range t.Pairs {
			a, err := v.Pick(rp.FG)
			if err != nil {
				return nil, err
			}
			b, err := v.Pick(rp.BG)
			if err != nil {
				return nil, err
			}
			pass, err := t.passes(a, b, v.floors[rp.Tier])
			if err != nil {
				return nil, err
			}
			pr := PairReport{RulePair: rp, FGHex: a.Hex(), BGHex: b.Hex(), WCAG: contrast.WCAG(a, b), APCA: math.Abs(contrast.APCA(a, b)), Pass: pass}
			switch {
			case rp.Hard && !pass:
				r.Failures++
				if pr.Fix, err = v.pairFix(rp, a, b); err != nil {
					return nil, err
				}
			case !pass:
				r.Notes++
			}
			vr.TextOnBackground = append(vr.TextOnBackground, pr)
		}
		closest, err := t.closest(v)
		if err != nil {
			return nil, err
		}
		vr.Closest = closest
		for _, h := range closest {
			if h.LookAlike {
				r.Notes++
			}
		}
		if vr.StatusColors, err = t.vision(v); err != nil {
			return nil, err
		}
		for _, vp := range vr.StatusColors {
			switch {
			case vp.Hard && !vp.Pass:
				r.Failures++
			case !vp.Pass:
				r.Notes++
			}
		}
		for _, n := range v.Adjustments {
			if n.From.Hex() == n.To.Hex() {
				t.log.Debug("adjustment left no trace", "variant", v.Name, "tag", n.Tag, "hex", n.To.Hex())
				continue
			}
			vr.Adjustments = append(vr.Adjustments, AdjustmentReport{n, change(n.From, n.To), n.From.L, n.To.L, n.From.Hex(), n.To.Hex()})
		}
		for _, m := range v.Mappings {
			vr.Mapped = append(vr.Mapped, MappingReport{m, m.From.String(), m.From.Hex(), m.To.String(), m.To.Hex()})
		}
		r.Variants = append(r.Variants, vr)
	}
	return r, nil
}

// pairFix finds the side of a failing pair whose lightness needs the smaller move, and the colour that passes.
func (v *Variant) pairFix(p RulePair, fg, bg color.Color) (*PairFix, error) {
	floor := v.floors[p.Tier]
	f, okF, err := v.nearest(fg, func(c color.Color) (bool, error) { return v.theme.passes(c, bg, floor) })
	if err != nil {
		return nil, err
	}
	b, okB, err := v.nearest(bg, func(c color.Color) (bool, error) { return v.theme.passes(fg, c, floor) })
	if err != nil {
		return nil, err
	}
	switch {
	case okB && (!okF || math.Abs(b.L-bg.L) <= math.Abs(f.L-fg.L)):
		return &PairFix{Tag: p.BG, Hex: b.Hex(), Change: change(bg, b)}, nil
	case okF:
		return &PairFix{Tag: p.FG, Hex: f.Hex(), Change: change(fg, f)}, nil
	}
	return nil, nil
}

// change names how an adjustment moved a colour: lightness first, then chroma.
func change(from, to color.Color) string {
	switch {
	case to.L-from.L > lightnessEps:
		return ChangeLighter
	case from.L-to.L > lightnessEps:
		return ChangeDarker
	case to.C > from.C:
		return ChangeMoreColourful
	}
	return ChangeLessColourful
}

// lightnessEps is the OKLCH lightness change under which an adjustment counts as a chroma move.
const lightnessEps = 1e-4

// group sorts a tag into the report’s groups by what the vocabulary says of it.
func (t *Theme) group(v *Variant, tag string) string {
	for _, r := range t.vocab.Roles {
		if r.Name == tag {
			return GroupSyntax
		}
	}
	for _, g := range t.vocab.Status {
		if slices.Contains(g, tag) {
			return GroupStatus
		}
	}
	if strings.HasPrefix(tag, "ansi-") {
		return GroupTerminal
	}
	if _, ok := t.vocab.WheelHue(tag); ok {
		return GroupTerminal
	}
	for _, h := range t.vocab.Hues {
		if tag == h.Name || tag == "bright-"+h.Name {
			return GroupTerminal
		}
	}
	if _, ok := v.tiers[tag]; ok {
		return GroupText
	}
	if _, ok := CSSProperty(tag); ok {
		return GroupFramework
	}
	return GroupBackground
}

// passes evaluates every tiered gate at floor on fg over bg; soft gates never fail it.
// Meets says whether fg on bg passes every hard tier gate at the variant’s floor for tier.
func (v *Variant) Meets(fg, bg color.Color, tier string) (bool, error) {
	floor, ok := v.floors[tier]
	if !ok {
		return false, fmt.Errorf("variant %s: unknown tier %q", v.Name, tier)
	}
	return v.theme.passes(fg, bg, floor)
}

func (t *Theme) passes(fg, bg color.Color, floor map[string]float64) (bool, error) {
	for _, g := range t.tiered {
		ok, _, err := g.Eval(fg, bg, floor)
		if err != nil {
			return false, err
		}
		if !ok && g.Level != rules.Soft {
			return false, nil
		}
	}
	return true, nil
}

// closest lists every pair of different generated hue names, nearest first.
func (t *Theme) closest(v *Variant) ([]HuePair, error) {
	var out []HuePair
	for _, p := range t.huePairs() {
		a, b := p[0], p[1]
		ca, err := v.Pick(a)
		if err != nil {
			return nil, err
		}
		cb, err := v.Pick(b)
		if err != nil {
			return nil, err
		}
		hp := HuePair{A: a, B: b, DeltaE: gamut.DeltaEOK(ca, cb), Distinct: true}
		for _, g := range t.hues {
			ok, _, err := g.Eval(ca, cb, nil)
			if err != nil {
				return nil, err
			}
			hp.Distinct = hp.Distinct && ok
			hp.LookAlike = hp.LookAlike || (!ok && g.Solve != "")
		}
		out = append(out, hp)
	}
	slices.SortStableFunc(out, func(x, y HuePair) int {
		if math.Abs(x.DeltaE-y.DeltaE) > tieDeltaE {
			return cmpFloat(x.DeltaE, y.DeltaE)
		}
		return 0
	})
	return out, nil
}

// vision measures every two tags of each status group under each simulated deficiency and runs the status gates.
func (t *Theme) vision(v *Variant) ([]VisionPair, error) {
	var out []VisionPair
	for _, g := range t.vocab.Status {
		for i, a := range g {
			for _, b := range g[i+1:] {
				ca, err := v.Pick(a)
				if err != nil {
					return nil, err
				}
				cb, err := v.Pick(b)
				if err != nil {
					return nil, err
				}
				vp := VisionPair{A: a, B: b, Seen: map[string]VisionMeasure{}, Pass: true, Margin: math.Inf(1)}
				for _, d := range contrast.Deficiencies {
					sa, _ := contrast.Simulate(ca, d, 1)
					sb, _ := contrast.Simulate(cb, d, 1)
					vp.Seen[d] = VisionMeasure{DeltaE: gamut.DeltaEOK(sa, sb), DeltaE00: contrast.DeltaE00(sa, sb)}
				}
				for _, gate := range t.status {
					ok, margin, err := gate.Eval(ca, cb, nil)
					if err != nil {
						return nil, err
					}
					hard := gate.Level != rules.Soft
					vp.Pass, vp.Hard, vp.Margin = vp.Pass && ok, vp.Hard || hard, math.Min(vp.Margin, margin)
				}
				if math.IsInf(vp.Margin, 1) {
					vp.Margin = 0
				}
				t.log.Debug("vision pair", "variant", v.Name, "a", a, "b", b, "pass", vp.Pass, "margin", vp.Margin)
				out = append(out, vp)
			}
		}
	}
	return out, nil
}

// tieDeltaE is the distance under which two hue pairs count as equally close and keep wheel order.
const tieDeltaE = 1e-12

func cmpFloat(a, b float64) int {
	if a < b {
		return -1
	}
	return 1
}

// Markdown renders the report as palette-lab does.
func (r *Report) Markdown() string {
	title := fmt.Sprintf("# %s palette report", r.Name)
	if r.Gamut != color.SRGBSpace.Name {
		title += " in " + r.Gamut
	}
	lines := []string{title, ""}
	if len(r.Base) > 0 {
		parts := make([]string, len(r.Base))
		for i, c := range r.Base {
			parts[i] = fmt.Sprintf("`%s` %s", c.Name, c.Hex)
		}
		lines = append(lines, "Base colours: "+strings.Join(parts, ", "), "")
	}
	for _, v := range r.Variants {
		lines = append(lines, "## "+v.Name, "", "| tag | colour | source | WCAG | APCA Lc | tier | ok |", "|---|---|---|---|---|---|---|")
		for _, tr := range v.Tags {
			ok := ""
			if tr.Pass != nil {
				ok = map[bool]string{true: verdictYes, false: "NO"}[*tr.Pass]
			}
			lines = append(lines, fmt.Sprintf("| %s | `%s` | %s | %.2f | %.0f | %s | %s |", tr.Tag, tr.Hex, tr.Source, tr.WCAG, tr.APCA, tr.Tier, ok))
		}
		lines = append(lines, "", "Pairs:", "")
		for _, p := range v.TextOnBackground {
			verdict := verdictYes
			switch {
			case !p.Pass && p.Hard:
				verdict = "NO"
			case !p.Pass:
				verdict = "short, best effort"
			}
			lines = append(lines, fmt.Sprintf("- %s on %s: WCAG %.2f, APCA %.0f (%s: %s)", p.FG, p.BG, p.WCAG, p.APCA, p.Tier, verdict))
		}
		lines = append(lines, "", "Closest distinct hues (OKLab ΔE, 0.02 is barely visible):", "")
		for _, h := range v.Closest[:min(closestShown, len(v.Closest))] {
			flag := ""
			if !h.Distinct {
				flag = " (too close, best effort)"
			}
			lines = append(lines, fmt.Sprintf("- %s / %s: %.3f%s", h.A, h.B, h.DeltaE, flag))
		}
		if len(v.StatusColors) > 0 {
			lines = append(lines, "", VisionHeading, "")
			for _, vp := range v.StatusColors {
				seen := make([]string, 0, len(contrast.Deficiencies))
				for _, d := range contrast.Deficiencies {
					seen = append(seen, fmt.Sprintf("%s %.3f/%.1f", d, vp.Seen[d].DeltaE, vp.Seen[d].DeltaE00))
				}
				verdict := verdictYes
				if !vp.Pass {
					verdict = map[bool]string{true: "NO", false: "short, best effort"}[vp.Hard]
				}
				lines = append(lines, fmt.Sprintf("- %s / %s: %s (%s)", vp.A, vp.B, strings.Join(seen, ", "), verdict))
			}
		}
		lines = append(lines, "", "Adjustments:", "")
		for _, n := range v.Adjustments {
			lines = append(lines, "- "+n.String())
		}
		if len(v.Mapped) > 0 {
			lines = append(lines, "", fmt.Sprintf("Mapped into %s before the contrast gate (OKLab ΔE):", r.Gamut), "")
			for _, m := range v.Mapped {
				lines = append(lines, fmt.Sprintf("- %s: %s → %s (`%s`), %.3f", m.Tag, m.FromOKLCH, m.ToOKLCH, m.ToHex, m.DeltaE))
			}
		}
		lines = append(lines, "")
	}
	for _, w := range r.Wider {
		lines = append(lines, w.Markdown())
	}
	return strings.Join(lines, "\n")
}
