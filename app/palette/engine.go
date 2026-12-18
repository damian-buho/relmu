// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// lightnessSteps is how finely the solver scans the lightness axis, as palette-lab does.
const lightnessSteps = 400

// Options are what a palette is resolved against.
type Options struct {
	Vocabulary *vocabulary.Vocabulary
	Rules      *rules.Set
	Log        *slog.Logger
	// Faithful keeps every colour as declared: nothing is adjusted, the report still measures.
	Faithful bool
	// Gamut is the space every colour is mapped into before the contrast gate; nil is sRGB.
	Gamut *color.RGBSpace
	// Warn receives a sentence about a name that looks like a typo of a vocabulary tag; nil drops it.
	Warn func(string)
}

// Theme is a resolved palette: every variant, ready to answer tags.
type Theme struct {
	Name, Description string
	Author            string
	Variants          []*Variant
	Pairs             []RulePair
	vocab             *vocabulary.Vocabulary
	floors            map[string]map[string]float64
	tiers             map[string]string
	surfaces          []string
	tiered, hues      []*rules.Gate
	status            []*rules.Gate
	log               *slog.Logger
	faithful          bool
	space             *color.RGBSpace
	warn              func(string)
}

// RulePair is a contrast pair; vocabulary pairs are soft, palette pairs hard.
type RulePair struct {
	FG   string `json:"fg"`
	BG   string `json:"bg"`
	Tier string `json:"tier"`
	Hard bool   `json:"hard"`
}

// Adjustment records one lightness move by the solver.
type Adjustment struct {
	Tag   string      `json:"tag"`
	From  color.Color `json:"-"`
	To    color.Color `json:"-"`
	Tiers []string    `json:"tiers"`
	Gates []string    `json:"gates"`
	Note  string      `json:"note,omitempty"`
}

// String is the adjustment as the Markdown report prints it.
func (n Adjustment) String() string {
	return fmt.Sprintf("%s: L %.1f%% → %.1f%% for %s%s", n.Tag, n.From.L*100, n.To.L*100, strings.Join(n.Tiers, ", "), n.Note)
}

// Mapping records one colour moved into the theme’s gamut before the contrast gate.
type Mapping struct {
	Tag    string      `json:"tag"`
	From   color.Color `json:"-"`
	To     color.Color `json:"-"`
	DeltaE float64     `json:"deltaE"`
}

// Variant resolves tags for one variant.
type Variant struct {
	Name, Kind  string
	Adjustments []Adjustment
	Mappings    []Mapping
	names       []string
	palette     []Entry[color.Color]
	colors      map[string]color.Color
	origin      map[string]Source
	before      map[string]color.Color
	served      map[string]string
	tagsOf      map[string][]string
	picked      map[string]Picked
	tone        map[string]color.Color
	toneRef     map[string]string
	tiers       map[string]string
	floors      map[string]map[string]float64
	theme       *Theme
}

// Picked is a tag’s final colour, where it came from and the colour it had before any adjustment.
type Picked struct {
	Color  color.Color
	Source Source
	Before color.Color
}

type rule struct {
	bg   color.Color
	tier string
}

// Resolve loads every variant of p: declared colours, generated hues, each colour held to its strictest tier.
func Resolve(p *Palette, opt Options) (*Theme, error) {
	log := opt.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	t := &Theme{
		Name: p.Name, Description: p.Description, Author: p.Author, vocab: opt.Vocabulary, log: log, faithful: opt.Faithful,
		tiered: opt.Rules.Gates(rules.AppliesTiered), hues: opt.Rules.Gates(rules.AppliesHues),
		status: opt.Rules.Gates(rules.AppliesStatus), space: opt.Gamut, warn: opt.Warn,
	}
	if t.space == nil {
		t.space = color.SRGBSpace
	}
	t.floors = opt.Rules.Floors()
	for name, f := range p.Floors {
		t.floors[name] = map[string]float64{"wcag": f.WCAG, "apca": f.APCA}
	}
	t.tiers = map[string]string{}
	for k, v := range opt.Vocabulary.Tiers {
		t.tiers[k] = v
	}
	for k, v := range p.Tiers {
		t.tiers[k] = v
	}
	t.surfaces = opt.Rules.Strings("surfaces", "tag")
	if p.Surfaces != nil {
		t.surfaces = p.Surfaces
	}
	for _, vp := range opt.Vocabulary.Pairs {
		t.Pairs = append(t.Pairs, RulePair{vp.FG, vp.BG, vp.Tier, false})
	}
	for _, pp := range p.Pairs {
		t.Pairs = append(t.Pairs, RulePair{pp.FG, pp.BG, pp.Tier, true})
	}
	base := map[string]color.Color{}
	var named []Entry[color.Color]
	for _, e := range p.Colors {
		t.warnTypo("", e.Key)
		c, err := color.Parse(e.Value)
		if err != nil {
			return nil, fmt.Errorf("palette %s: colour %s: %w", p.Name, e.Key, err)
		}
		base[e.Key] = c
		named = append(named, Entry[color.Color]{Key: e.Key, Value: c})
	}
	for _, e := range p.Variants {
		v, err := t.loadVariant(e.Key, e.Value, base, named)
		if err != nil {
			return nil, err
		}
		t.Variants = append(t.Variants, v)
	}
	return t, nil
}

func (t *Theme) loadVariant(name string, spec VariantSpec, base map[string]color.Color, named []Entry[color.Color]) (*Variant, error) {
	v := &Variant{
		Name: name, Kind: spec.Kind, theme: t, palette: named, colors: map[string]color.Color{}, origin: map[string]Source{}, before: map[string]color.Color{},
		served: map[string]string{}, tagsOf: map[string][]string{}, picked: map[string]Picked{}, tone: map[string]color.Color{}, toneRef: map[string]string{},
		tiers: maps.Clone(t.tiers), floors: maps.Clone(t.floors),
	}
	maps.Copy(v.tiers, spec.Tiers)
	for n, f := range spec.Floors {
		v.floors[n] = map[string]float64{"wcag": f.WCAG, "apca": f.APCA}
	}
	if err := v.checkTiers(); err != nil {
		return nil, err
	}
	declared := spec.Colors
	known := t.knownTags(base, declared)
	for _, e := range declared {
		t.warnTypo(name, e.Key)
		for _, tag := range e.Value.Serves {
			if !t.knownTag(known, tag) {
				return nil, fmt.Errorf("variant %s, colour %s: serves %q, which is not a vocabulary tag, a colour this variant declares, or a css-- framework variable", name, e.Key, tag)
			}
		}
	}
	var lookup func(ref, own string, seen []string) (color.Color, error)
	lookup = func(ref, own string, seen []string) (color.Color, error) {
		if ref != own {
			if d, ok := declared.Get(ref); ok {
				if slices.Contains(seen, ref) {
					return color.Color{}, fmt.Errorf("variant %s: colours refer to each other: %s", name, strings.Join(append(seen, ref), " → "))
				}
				return evaluate(d.Value, func(r string) (color.Color, error) { return lookup(r, ref, append(seen, ref)) }, t.vocab.HueCentre)
			}
		}
		if c, ok := base[ref]; ok {
			return c, nil
		}
		if c, err := color.Parse(ref); err == nil {
			return c, nil
		}
		if isStat(ref) {
			c, _, err := v.stat(ref)
			return c, err
		}
		return color.Color{}, fmt.Errorf("variant %s: colour %s names unknown %q", name, own, ref)
	}
	for _, e := range declared {
		c, err := evaluate(e.Value.Value, func(r string) (color.Color, error) { return lookup(r, e.Key, []string{e.Key}) }, t.vocab.HueCentre)
		if err != nil {
			return nil, fmt.Errorf("variant %s, colour %s: %w", name, e.Key, err)
		}
		v.add(e.Key, c, declaredSource(e.Key, e.Value.Value, e.Key), append([]string{e.Key}, e.Value.Serves...))
	}
	for _, rr := range [][2]string{{"normal", spec.Tone.Normal}, {"bright", spec.Tone.Bright}} {
		role, ref := rr[0], rr[1]
		c, ok := base[ref]
		if !ok {
			return nil, fmt.Errorf("variant %s: tone %s names %q, not a palette colour", name, role, ref)
		}
		v.tone[role], v.toneRef[role] = c, ref
	}
	for _, h := range t.vocab.Hues {
		if !h.Generated() {
			continue
		}
		for _, pr := range [][2]string{{"", "normal"}, {"bright-", "bright"}} {
			tag := pr[0] + h.Name
			if by, ok := v.served[tag]; ok {
				t.log.Info("hue served, not generated", "variant", name, "tag", tag, "by", by)
				continue
			}
			c := v.generate(pr[1], h.Centre)
			v.add(tag, c, generatedSource(v.toneRef[pr[1]], h.Centre), []string{tag})
			t.log.Info("hue generated", "variant", name, "tag", tag, "hue", h.Centre, "hex", c.Hex())
		}
	}
	for _, cn := range v.names {
		c, err := v.fix(cn, v.colors[cn], v.onSurfaces(v.strictest(v.tagsOf[cn])), nil)
		if err != nil {
			return nil, err
		}
		v.colors[cn] = c
	}
	if err := v.spread(); err != nil {
		return nil, err
	}
	return v, nil
}

// warnTypo reports a colour name one adjacent swap away from a vocabulary tag, likely a typo.
func (t *Theme) warnTypo(variant, name string) {
	if t.warn == nil {
		return
	}
	for _, tag := range t.vocab.Order {
		if !swapped(name, tag) {
			continue
		}
		if variant == "" {
			t.warn(fmt.Sprintf("palette %s: colour %s looks like the tag %s; is it a typo?", t.Name, name, tag))
		} else {
			t.warn(fmt.Sprintf("palette %s: variant %s: colour %s looks like the tag %s; is it a typo?", t.Name, variant, name, tag))
		}
		return
	}
}

// swapped reports whether a and b differ only by two adjacent letters in the other order.
func swapped(a, b string) bool {
	x, y := []rune(a), []rune(b)
	if len(x) != len(y) || a == b {
		return false
	}
	i := 0
	for i < len(x) && x[i] == y[i] {
		i++
	}
	if i+1 >= len(x) || x[i] != y[i+1] || x[i+1] != y[i] {
		return false
	}
	return string(x[i+2:]) == string(y[i+2:])
}

// checkTiers fails on a tag or pair whose tier no rule pack or floors entry defines.
func (v *Variant) checkTiers() error {
	for _, tag := range slices.Sorted(maps.Keys(v.tiers)) {
		if _, ok := v.floors[v.tiers[tag]]; !ok {
			return fmt.Errorf("variant %s: tag %s has tier %q, which no rule pack or floors entry defines", v.Name, tag, v.tiers[tag])
		}
	}
	for _, rp := range v.theme.Pairs {
		if _, ok := v.floors[rp.Tier]; !ok {
			return fmt.Errorf("variant %s: pair %s on %s has unknown tier %q", v.Name, rp.FG, rp.BG, rp.Tier)
		}
	}
	return nil
}

// add declares a colour; the first colour to claim a tag owns it.
func (v *Variant) add(name string, c color.Color, origin Source, tags []string) {
	v.names = append(v.names, name)
	v.colors[name], v.origin[name], v.tagsOf[name], v.before[name] = c, origin, tags, c
	for _, tag := range tags {
		if _, ok := v.served[tag]; !ok {
			v.served[tag] = name
		}
	}
}

// generate takes the tone’s lightness and chroma at hue h, chroma clipped into sRGB.
func (v *Variant) generate(role string, h float64) color.Color {
	s := v.tone[role]
	return gamut.ClipChroma(color.OKLCH(s.L, s.C, h))
}

// Serves says whether a variant colour serves tag explicitly, with no fallback or generation.
func (v *Variant) Serves(tag string) bool {
	_, ok := v.served[tag]
	return ok
}

// Tier is the contrast tier the variant holds tag to, or "" when the tag is not checked on its own.
func (v *Variant) Tier(tag string) string { return v.tiers[tag] }

// Background is the colour serving `bg` after the load-time fix.
func (v *Variant) Background() (color.Color, bool) {
	c, ok := v.served["bg"]
	return v.colors[c], ok
}

// onSurfaces holds a tier on every surface the variant serves.
func (v *Variant) onSurfaces(tier string) []rule {
	if tier == "" {
		return nil
	}
	var out []rule
	for _, s := range v.theme.surfaces {
		if c, ok := v.served[s]; ok {
			out = append(out, rule{v.colors[c], tier})
		}
	}
	return out
}

// strictest is the strictest tier among tags: highest WCAG floor, then highest APCA floor, then name.
func (v *Variant) strictest(tags []string) string {
	best := ""
	for _, tag := range tags {
		tier, ok := v.tiers[tag]
		if !ok {
			continue
		}
		if best == "" || v.stricter(tier, best) {
			best = tier
		}
	}
	return best
}

func (v *Variant) stricter(a, b string) bool {
	fa, fb := v.floors[a], v.floors[b]
	if fa["wcag"] != fb["wcag"] {
		return fa["wcag"] > fb["wcag"]
	}
	if fa["apca"] != fb["apca"] {
		return fa["apca"] > fb["apca"]
	}
	return a < b
}

// verdict is whether c passes every rule on every tiered gate, and its smallest margin.
func (v *Variant) verdict(c color.Color, rs []rule) (bool, float64, error) {
	pass, margin := true, math.Inf(1)
	for _, r := range rs {
		for _, g := range v.theme.tiered {
			ok, m, err := g.Eval(c, r.bg, v.floors[r.tier])
			if err != nil {
				return false, 0, err
			}
			pass = pass && (ok || g.Level == rules.Soft)
			margin = math.Min(margin, m)
		}
	}
	return pass, margin, nil
}

// fix returns the nearest lightness passing every hard rule, then every soft rule it can; chroma and hue stay.
func (v *Variant) fix(label string, col color.Color, hard, soft []rule) (color.Color, error) {
	if v.theme.faithful {
		return col, nil
	}
	col = v.mapInto(label, col)
	hp, _, err := v.verdict(col, hard)
	if err != nil {
		return col, err
	}
	sp, _, err := v.verdict(col, soft)
	if err != nil {
		return col, err
	}
	if hp && sp {
		return col, nil
	}
	type cand struct {
		c                  color.Color
		hard, soft         bool
		softMargin, margin float64
	}
	cands := make([]cand, 0, lightnessSteps-1)
	for i := 1; i < lightnessSteps; i++ {
		c := v.theme.clip(color.OKLCH(float64(i)/lightnessSteps, col.C, col.H))
		h, hm, err := v.verdict(c, hard)
		if err != nil {
			return col, err
		}
		s, sm, err := v.verdict(c, soft)
		if err != nil {
			return col, err
		}
		cands = append(cands, cand{c, h, s, sm, math.Min(hm, sm)})
	}
	var best *cand
	note := ""
	for i := range cands {
		if c := &cands[i]; c.hard && c.soft && (best == nil || math.Abs(c.c.L-col.L) < math.Abs(best.c.L-col.L)) {
			best = c
		}
	}
	if best == nil {
		note = " (soft rules short, closest kept)"
		for i := range cands {
			if c := &cands[i]; c.hard && (best == nil || c.softMargin > best.softMargin) {
				best = c
			}
		}
	}
	if best == nil {
		note = " (no lightness passes, best effort)"
		for i := range cands {
			if c := &cands[i]; best == nil || c.margin > best.margin {
				best = c
			}
		}
	}
	tierSet := map[string]bool{}
	for _, r := range append(slices.Clone(hard), soft...) {
		tierSet[r.tier] = true
	}
	n := Adjustment{Tag: label, From: col, To: best.c, Note: note}
	for tier := range tierSet {
		n.Tiers = append(n.Tiers, tier)
	}
	slices.Sort(n.Tiers)
	for _, g := range v.theme.tiered {
		n.Gates = append(n.Gates, g.String())
	}
	v.Adjustments = append(v.Adjustments, n)
	v.theme.log.Info("adjusted", "variant", v.Name, "tag", label, "from", col.Hex(), "to", best.c.Hex(), "tiers", strings.Join(n.Tiers, ","), "note", strings.TrimSpace(note))
	return best.c, nil
}

// mapInto moves a colour outside the theme’s gamut into it (CSS Color 4 mapping) and records the move.
func (v *Variant) mapInto(label string, c color.Color) color.Color {
	if gamut.In(c, v.theme.space, gamut.Eps) {
		return c
	}
	m := gamut.MapInto(c, v.theme.space)
	d := gamut.DeltaEOK(c, m)
	v.Mappings = append(v.Mappings, Mapping{Tag: label, From: c, To: m, DeltaE: d})
	v.theme.log.Info("mapped into gamut", "variant", v.Name, "tag", label, "gamut", v.theme.space.Name, "from", c.String(), "to", m.String(), "deltaE", d)
	return m
}

// clip brings a solver candidate into the theme’s gamut: palette-lab’s chroma clip for sRGB, CSS mapping otherwise.
func (t *Theme) clip(c color.Color) color.Color {
	if t.space == color.SRGBSpace {
		return gamut.ClipChroma(c)
	}
	return gamut.MapInto(c, t.space)
}

// Gamut is the space the theme maps every colour into before its contrast gate.
func (t *Theme) Gamut() *color.RGBSpace { return t.space }

// Pick answers a tag: an explicit server first, then the vocabulary fallback chain, held to the tag’s own tier and pairs.
func (v *Variant) Pick(tag string) (color.Color, error) { return v.pick(tag, nil) }

func (v *Variant) pick(tag string, chain []string) (color.Color, error) {
	if p, ok := v.picked[tag]; ok {
		return p.Color, nil
	}
	raw, src, err := v.resolve(tag, chain)
	if err != nil {
		return color.Color{}, err
	}
	before := raw
	if c, ok := v.served[tag]; ok {
		before = v.before[c]
	}
	if isStat(tag) {
		v.picked[tag] = Picked{raw, src, before}
		return raw, nil
	}
	// Cache first: a pair background may be derived from this very tag.
	v.picked[tag] = Picked{raw, src, before}
	next := append(slices.Clone(chain), tag)
	hard := v.onSurfaces(v.tiers[tag])
	var soft []rule
	var behind []RulePair
	for _, p := range v.theme.Pairs {
		if p.FG != tag {
			continue
		}
		if slices.Contains(chain, p.BG) {
			v.theme.log.Debug("pair background in progress, raw value lent", "variant", v.Name, "tag", tag, "bg", p.BG)
			delete(v.picked, tag)
			return raw, nil
		}
		bg, err := v.pick(p.BG, next)
		if err != nil {
			return color.Color{}, err
		}
		switch {
		case v.declared(tag):
			v.theme.log.Debug("declared text kept, background may move", "variant", v.Name, "tag", tag, "bg", p.BG, "hard", p.Hard)
			if p.Hard {
				behind = append(behind, p)
			}
		case p.Hard:
			hard = append(hard, rule{bg, p.Tier})
		default:
			soft = append(soft, rule{bg, p.Tier})
		}
	}
	col, err := v.fix(tag, raw, hard, soft)
	if err != nil {
		return color.Color{}, err
	}
	v.picked[tag] = Picked{col, src, before}
	for _, p := range behind {
		if err := v.fixBehind(p, col); err != nil {
			return color.Color{}, err
		}
	}
	return col, nil
}

// declared says whether a colour the palette declares serves tag; no text-on-background pair moves such a colour.
func (v *Variant) declared(tag string) bool {
	c, ok := v.served[tag]
	return ok && v.origin[c].Kind == SourceDeclared
}

// fixBehind moves the background of a failing pair to the nearest lightness that holds fg, unless the palette declares it.
func (v *Variant) fixBehind(p RulePair, fg color.Color) error {
	held := v.picked[p.BG]
	ok, err := v.theme.passes(fg, held.Color, v.floors[p.Tier])
	if err != nil || ok {
		return err
	}
	if v.declared(p.BG) || v.theme.faithful {
		v.theme.log.Info("pair fails, both sides declared", "variant", v.Name, "fg", p.FG, "bg", p.BG, "tier", p.Tier)
		return nil
	}
	c, found, err := v.nearest(held.Color, func(c color.Color) (bool, error) { return v.theme.passes(fg, c, v.floors[p.Tier]) })
	if err != nil || !found {
		v.theme.log.Info("pair background has no lightness that passes", "variant", v.Name, "fg", p.FG, "bg", p.BG, "error", err)
		return err
	}
	v.Adjustments = append(v.Adjustments, Adjustment{Tag: p.BG, From: held.Color, To: c, Tiers: []string{p.Tier}})
	v.theme.log.Info("pair background moved", "variant", v.Name, "bg", p.BG, "behind", p.FG, "from", held.Color.Hex(), "to", c.Hex())
	held.Color = c
	v.picked[p.BG] = held
	return nil
}

// nearest is the colour of col’s hue and chroma at the lightness closest to col’s that passes, scanning 1/400 steps.
func (v *Variant) nearest(col color.Color, pass func(color.Color) (bool, error)) (color.Color, bool, error) {
	var best color.Color
	found := false
	for i := 1; i < lightnessSteps; i++ {
		c := v.theme.clip(color.OKLCH(float64(i)/lightnessSteps, col.C, col.H))
		ok, err := pass(c)
		if err != nil {
			return col, false, err
		}
		if ok && (!found || math.Abs(c.L-col.L) < math.Abs(best.L-col.L)) {
			best, found = c, true
		}
	}
	return best, found, nil
}

func (v *Variant) resolve(tag string, chain []string) (color.Color, Source, error) {
	if c, ok := v.served[tag]; ok {
		src := v.origin[c]
		if src.Kind == SourceDeclared && c != tag {
			src.Kind = SourceServedBy
		}
		return v.colors[c], src, nil
	}
	path := strings.Join(append(slices.Clone(chain), tag), " → ")
	if slices.Contains(chain, tag) {
		return color.Color{}, Source{}, fmt.Errorf("variant %s: tag cycle %s", v.Name, path)
	}
	if isStat(tag) {
		c, picked, err := v.stat(tag)
		if err != nil {
			return color.Color{}, Source{}, err
		}
		return c, Source{Kind: SourceStat, Tag: tag, Color: picked}, nil
	}
	if h, ok := v.theme.vocab.WheelHue(tag); ok {
		return v.wheel(tag, h)
	}
	items, ok := v.theme.vocab.Fallback[tag]
	if !ok {
		return color.Color{}, Source{}, fmt.Errorf("variant %s: nothing serves tag %s (chain %s)", v.Name, tag, path)
	}
	next := append(slices.Clone(chain), tag)
	var errs []error
	for _, item := range items {
		var (
			c   color.Color
			src Source
			err error
		)
		if isExpression(item) {
			c, err = evaluate(item, func(t string) (color.Color, error) { return v.pick(t, next) }, v.theme.vocab.HueCentre)
			if isMix(item) {
				src = Source{Kind: SourceMix, Mix: parseMix(item)}
			} else {
				src = Source{Kind: SourceFallback, Tag: item}
			}
		} else {
			c, err = v.pick(item, next)
			src = Source{Kind: SourceFallback, Tag: item}
		}
		if err == nil {
			return c, src, nil
		}
		v.theme.log.Info("fallback unresolved", "variant", v.Name, "tag", tag, "item", item, "error", err)
		errs = append(errs, err)
	}
	return color.Color{}, Source{}, fmt.Errorf("variant %s: no fallback of %s resolves: %w", v.Name, tag, errors.Join(errs...))
}

// wheel answers a wheel tag with the first declared colour on that step, else a colour generated from the tone.
func (v *Variant) wheel(tag string, h float64) (color.Color, Source, error) {
	for _, n := range v.names {
		if v.theme.vocab.WheelStep(v.colors[n]) == tag {
			v.theme.log.Info("wheel step served", "variant", v.Name, "tag", tag, "by", n)
			return v.colors[n], Source{Kind: SourceServedBy, Color: n, Value: v.origin[n].Value, Wheel: true}, nil
		}
	}
	c := v.generate("normal", h)
	v.theme.log.Info("wheel step generated", "variant", v.Name, "tag", tag, "hex", c.Hex())
	return c, generatedSource(v.toneRef["normal"], h), nil
}

// Tags lists every tag v answers: the theme’s tags, then each tag its colours serve beyond them, in declaration order.
func (v *Variant) Tags() []string {
	out := v.theme.Tags()
	seen := make(map[string]bool, len(out))
	for _, tag := range out {
		seen[tag] = true
	}
	for _, name := range v.names {
		for _, tag := range v.tagsOf[name][1:] {
			if !seen[tag] {
				seen[tag] = true
				out = append(out, tag)
			}
		}
	}
	return out
}

// PickAll picks tags in order and returns the first error.
func (v *Variant) PickAll(tags []string) error {
	for _, tag := range tags {
		if _, err := v.Pick(tag); err != nil {
			return err
		}
	}
	return nil
}

// Picked returns every picked tag, sorted; stat pickers are helpers, not tags.
func (v *Variant) Picked() []string {
	out := make([]string, 0, len(v.picked))
	for k := range v.picked {
		if isStat(k) {
			continue
		}
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Get returns a picked tag’s colour and source.
func (v *Variant) Get(tag string) (Picked, bool) {
	p, ok := v.picked[tag]
	return p, ok
}

// PickAll picks every tag each variant resolves (Variant.Tags) and returns the first error.
func (t *Theme) PickAll() error {
	for _, v := range t.Variants {
		if err := v.PickAll(v.Tags()); err != nil {
			return err
		}
	}
	return nil
}

// Roles are the syntax roles of the theme’s vocabulary, in vocabulary order.
func (t *Theme) Roles() []vocabulary.Role { return t.vocab.Roles }

// HueNames lists the vocabulary’s generated hue names in declaration order, dark siblings (brown) left out.
func (t *Theme) HueNames() []string {
	var out []string
	for _, h := range t.vocab.Hues {
		if h.Generated() && h.Below == 0 {
			out = append(out, h.Name)
		}
	}
	return out
}

// Tags lists every tag `build` resolves when no target asks: the vocabulary’s, the surfaces and every pair’s.
func (t *Theme) Tags() []string {
	seen := map[string]bool{}
	var out []string
	for _, tag := range t.vocab.Order {
		if !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	for _, tag := range t.surfaces {
		if !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	for _, p := range t.Pairs {
		for _, tag := range []string{p.FG, p.BG} {
			if !seen[tag] {
				seen[tag] = true
				out = append(out, tag)
			}
		}
	}
	return out
}
