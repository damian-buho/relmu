// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package generate

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// brightStep is how far the bright soul sits from the soul in OKLCH lightness, towards fg.
const brightStep = 0.1

// surfaceWindow is the OKLCH lightness distance from bg within which a neutral is a surface, not text.
const surfaceWindow = 0.15

// nearSurfaces and nearText are the tags neutrals serve, closest to bg (or fg) first.
var (
	nearSurfaces = []string{"bg-line", "bg-selection"}
	nearText     = []string{"fg-muted", "comment"}
)

// SplitColors splits a colour list on commas, spaces and newlines outside parentheses (`rgb(1, 2, 3)` stays whole).
func SplitColors(s string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth = max(0, depth-1)
		case depth == 0 && (r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'):
			flush()
			continue
		}
		cur.WriteRune(r)
	}
	flush()
	return out
}

// FromColors builds a dark and a light variant keeping every given colour exactly: the extremes of lightness are bg
// and fg, neutrals within surfaceWindow of bg serve the surface tags, other neutrals the text tags nearest fg, chromatic colours their nearest hue name, and the
// most chromatic one is the accent and the soul every missing hue is generated from. Without rule packs
// (Engine.Rules nil, as importers call it) warning and success are not searched.
func FromColors(cs []color.Color, opt Options) (*palette.Palette, error) {
	vocab, log := opt.Engine.Vocabulary, opt.Engine.Log
	if vocab == nil {
		return nil, errors.New("no vocabulary")
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	var uniq []color.Color
	var given []string
	for i, c := range cs {
		if !slices.ContainsFunc(uniq, func(u color.Color) bool { return u.Hex() == c.Hex() && gamut.DeltaEOK(u, c) < 1e-9 }) {
			uniq = append(uniq, c)
			given = append(given, template.Slug(at(opt.Names, i)))
		}
	}
	if len(uniq) < 2 {
		return nil, fmt.Errorf("a palette needs at least 2 distinct colours, got %d", len(uniq))
	}
	name := opt.Name
	if name == "" {
		vivid := slices.MaxFunc(uniq, func(x, y color.Color) int { return cmp.Compare(x.C, y.C) })
		name = DefaultName(vivid)
	}
	p := &palette.Palette{Version: 1, Name: name, Description: opt.Description}
	keys := make([]string, len(uniq))
	used := map[string]int{}
	for i, c := range uniq {
		hue := vocab.HueName(c)
		if hue == "" {
			hue = "grey"
		}
		base := fmt.Sprintf("%s-%.0f", hue, c.L*100)
		if g := given[i]; g != "" && !slices.Contains(vocab.Order, g) && !strings.HasPrefix(g, "soul-bright-") {
			base = g
		}
		log.Debug("colour named", "colour", c.Hex(), "given", given[i], "name", base)
		used[base]++
		keys[i] = base
		if used[base] > 1 {
			keys[i] = fmt.Sprintf("%s-%d", base, used[base])
		}
		p.Colors = append(p.Colors, palette.Entry[string]{Key: keys[i], Value: format.Spell(c)})
	}
	byL := make([]int, len(uniq))
	for i := range byL {
		byL[i] = i
	}
	slices.SortStableFunc(byL, func(a, b int) int { return cmp.Compare(uniq[a].L, uniq[b].L) })
	var chromatic []int
	for i, c := range uniq {
		if vocab.HueName(c) != "" {
			chromatic = append(chromatic, i)
		}
	}
	slices.SortStableFunc(chromatic, func(a, b int) int { return cmp.Compare(uniq[b].C, uniq[a].C) })
	served := map[string]bool{}
	for _, kind := range []string{palette.KindDark, palette.KindLight} {
		bg, fg := byL[0], byL[len(byL)-1]
		if kind == palette.KindLight {
			bg, fg = fg, bg
		}
		spec := palette.VariantSpec{Kind: kind}
		add := func(tag string, i int, serves ...string) {
			spec.Colors = append(spec.Colors, palette.Entry[palette.ColorSpec]{Key: tag, Value: palette.ColorSpec{Value: keys[i], Serves: serves}})
		}
		add("bg", bg)
		add("fg", fg)
		var surf, text []int
		for _, i := range byL {
			if i == bg || i == fg || vocab.HueName(uniq[i]) != "" {
				continue
			}
			if math.Abs(uniq[i].L-uniq[bg].L) <= surfaceWindow {
				surf = append(surf, i)
			} else {
				text = append(text, i)
			}
		}
		near := func(to int) func(a, b int) int {
			return func(a, b int) int { return cmp.Compare(math.Abs(uniq[a].L-uniq[to].L), math.Abs(uniq[b].L-uniq[to].L)) }
		}
		slices.SortStableFunc(surf, near(bg))
		slices.SortStableFunc(text, near(fg))
		for k, i := range surf[:min(len(surf), len(nearSurfaces))] {
			add(nearSurfaces[k], i)
		}
		for k, i := range text[:min(len(text), len(nearText))] {
			add(nearText[k], i)
		}
		hues := map[string]bool{}
		for k, i := range chromatic {
			if i == bg || i == fg {
				continue
			}
			hue := vocab.HueName(uniq[i])
			if hues[hue] {
				log.Debug("hue already served", "variant", kind, "hue", hue, "colour", keys[i])
				continue
			}
			hues[hue] = true
			if k == 0 {
				add(hue, i, "accent")
				continue
			}
			add(hue, i)
		}
		served["yellow"], served["green"] = hues["yellow"], hues["green"]
		log.Debug("variant tagged", "variant", kind, "bg", keys[bg], "fg", keys[fg], "surfaces", len(surf), "text", len(text), "hues", len(hues))
		soul := fg
		if len(chromatic) > 0 {
			soul = chromatic[0]
		}
		s := uniq[soul]
		toward := brightStep
		if kind == palette.KindLight {
			toward = -brightStep
		}
		brightKey := "soul-bright-" + kind
		p.Colors = append(p.Colors, palette.Entry[string]{Key: brightKey, Value: gamut.ClipChroma(color.OKLCH(min(1, max(0, s.L+toward)), s.C, s.H)).String()})
		spec.Soul = palette.Soul{Normal: keys[soul], Bright: brightKey}
		p.Variants = append(p.Variants, palette.Entry[palette.VariantSpec]{Key: kind, Value: spec})
	}
	if served["yellow"] && served["green"] || opt.Engine.Rules == nil {
		log.Debug("status hues given, no search", "palette", name)
		return p, nil
	}
	if err := statusApart(p, opt.Engine); err != nil {
		return nil, err
	}
	return p, nil
}

// at is names[i], or empty past its end.
func at(names []string, i int) string {
	if i < len(names) {
		return names[i]
	}
	return ""
}
