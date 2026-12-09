// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
	"kiota.ch/damian-buho/relmu/rules"
)

// closestShown is how many closest hue pairs the report lists.
const closestShown = 4

// Report is the machine form of a build: every picked tag, pair, close hue pair and nudge.
type Report struct {
	Name     string          `json:"name"`
	Variants []VariantReport `json:"variants"`
	Failures int             `json:"failures"`
}

// VariantReport is one variant of a Report.
type VariantReport struct {
	Name    string        `json:"name"`
	Kind    string        `json:"kind"`
	Tags    []TagReport   `json:"tags"`
	Pairs   []PairReport  `json:"pairs"`
	Closest []HuePair     `json:"closest"`
	Nudges  []NudgeReport `json:"nudges"`
}

// TagReport is one picked tag measured on the variant background.
type TagReport struct {
	Tag    string  `json:"tag"`
	Hex    string  `json:"hex"`
	OKLCH  string  `json:"oklch"`
	Source string  `json:"source"`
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
	WCAG float64 `json:"wcag"`
	APCA float64 `json:"apca"`
	Pass bool    `json:"pass"`
}

// HuePair is two different hue names and their OKLab distance, with the soft distinctness verdict.
type HuePair struct {
	A        string  `json:"a"`
	B        string  `json:"b"`
	DeltaE   float64 `json:"deltaE"`
	Distinct bool    `json:"distinct"`
}

// NudgeReport is a Nudge with its colours spelled out.
type NudgeReport struct {
	Nudge
	FromL   float64 `json:"fromL"`
	ToL     float64 `json:"toL"`
	FromHex string  `json:"fromHex"`
	ToHex   string  `json:"toHex"`
}

// Report measures every picked tag and pair; a failure is a tiered tag or hard pair below its tier.
func (t *Theme) Report() (*Report, error) {
	r := &Report{Name: t.Name}
	for _, v := range t.Variants {
		vr := VariantReport{Name: v.Name, Kind: v.Kind}
		bg, _ := v.Background()
		for _, tag := range v.Picked() {
			p := v.picked[tag]
			tr := TagReport{
				Tag: tag, Hex: p.Color.Hex(), OKLCH: p.Color.String(), Source: p.Source,
				WCAG: contrast.WCAG(p.Color, bg), APCA: math.Abs(contrast.APCA(p.Color, bg)),
				Hue: t.vocab.HueName(p.Color), Wheel: t.vocab.WheelStep(p.Color),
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
			if rp.Hard && !pass {
				r.Failures++
			}
			vr.Pairs = append(vr.Pairs, PairReport{rp, contrast.WCAG(a, b), math.Abs(contrast.APCA(a, b)), pass})
		}
		closest, err := t.closest(v)
		if err != nil {
			return nil, err
		}
		vr.Closest = closest
		for _, n := range v.Nudges {
			vr.Nudges = append(vr.Nudges, NudgeReport{n, n.From.L, n.To.L, n.From.Hex(), n.To.Hex()})
		}
		r.Variants = append(r.Variants, vr)
	}
	return r, nil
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
	var hues []string
	for _, pre := range []string{"", "bright-"} {
		for _, h := range t.vocab.Hues {
			if h.Generated() {
				hues = append(hues, pre+h.Name)
			}
		}
	}
	var out []HuePair
	for i, a := range hues {
		for _, b := range hues[i+1:] {
			if strings.TrimPrefix(a, "bright-") == strings.TrimPrefix(b, "bright-") {
				continue
			}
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
			}
			out = append(out, hp)
		}
	}
	slices.SortStableFunc(out, func(x, y HuePair) int {
		if math.Abs(x.DeltaE-y.DeltaE) > tieDeltaE {
			return cmpFloat(x.DeltaE, y.DeltaE)
		}
		return 0
	})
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
	lines := []string{fmt.Sprintf("# %s palette report", r.Name), ""}
	for _, v := range r.Variants {
		lines = append(lines, "## "+v.Name, "", "| tag | colour | source | WCAG | APCA Lc | tier | ok |", "|---|---|---|---|---|---|---|")
		for _, tr := range v.Tags {
			ok := ""
			if tr.Pass != nil {
				ok = map[bool]string{true: "yes", false: "NO"}[*tr.Pass]
			}
			lines = append(lines, fmt.Sprintf("| %s | `%s` | %s | %.2f | %.0f | %s | %s |", tr.Tag, tr.Hex, tr.Source, tr.WCAG, tr.APCA, tr.Tier, ok))
		}
		lines = append(lines, "", "Pairs:", "")
		for _, p := range v.Pairs {
			verdict := "yes"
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
			lines = append(lines, fmt.Sprintf("- %s / %s: %.3f", h.A, h.B, h.DeltaE))
		}
		lines = append(lines, "", "Lightness nudges:", "")
		for _, n := range v.Nudges {
			lines = append(lines, "- "+n.String())
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}
