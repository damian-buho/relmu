// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// styleNote marks a note: a finding that passes but is worth a look.
var styleNote = lipgloss.NewStyle().Foreground(lipgloss.Yellow)

// num prints a number with no trailing zeros: 7, 4.5.
func num(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }

// ratio is a WCAG ratio as the report prints it everywhere: 14.60:1.
func ratio(x float64) string { return fmt.Sprintf("%.2f:1", x) }

// lc is an APCA score as the report prints it everywhere: its size, Lc 61.
func lc(x float64) string { return fmt.Sprintf("Lc %.0f", max(x, -x)) }

// count picks the one or many form of a counted phrase; both take the count as %d.
func count(n int, one, many string) string { return i18n.Tn(n, one, many) }

// Tier names, as the rule packs spell them.
const (
	tierBody       = "body"
	tierText       = "text"
	tierDim        = "dim"
	tierLegible    = "legible"
	tierCritical   = "critical"
	tierStructural = "structural"
	tierSemantic   = "semantic"
	tierContextual = "contextual"
	tierAmbient    = "ambient"
)

// apcaWord names APCA in a column header and the glossary.
const apcaWord = "APCA"

// tierLabel is what a tier is for, in plain words; a tier relmu does not know keeps its name.
func tierLabel(tier string) string {
	switch tier {
	case tierBody:
		return i18n.T("body text")
	case tierText:
		return i18n.T("text")
	case tierDim:
		return i18n.T("faint text")
	case tierLegible:
		return i18n.T("just legible")
	case tierCritical:
		return i18n.T("code that must stand out")
	case tierStructural:
		return i18n.T("code structure")
	case tierSemantic:
		return i18n.T("code meaning")
	case tierContextual:
		return i18n.T("code context")
	case tierAmbient:
		return i18n.T("background detail")
	}
	return tier
}

// need says what a tier asks, both measures: needs 7:1 and Lc 75, body text.
func need(floors map[string]palette.FloorSpec, tier string) string {
	return i18n.Tf("needs %s:1 and Lc %s, %s", num(floors[tier].WCAG), num(floors[tier].APCA), tierLabel(tier))
}

// has says what a colour reaches, both measures: has 5.51:1 and Lc 39.
func has(wcag, apca float64) string {
	return i18n.Tf("has %s and %s", ratio(wcag), lc(apca))
}

// deficiencyLabel is a colour-vision deficiency in plain words.
func deficiencyLabel(d string) string {
	switch d {
	case "protan":
		return i18n.T("red-weak (protan)")
	case "deutan":
		return i18n.T("green-weak (deutan)")
	case "tritan":
		return i18n.T("blue-weak (tritan)")
	}
	return d
}

// groupLabel is a tag group’s heading.
func groupLabel(g string) string {
	switch g {
	case palette.GroupBackground:
		return i18n.T("Backgrounds and lines")
	case palette.GroupText:
		return i18n.T("Text")
	case palette.GroupStatus:
		return i18n.T("Status")
	case palette.GroupSyntax:
		return i18n.T("Code")
	case palette.GroupFramework:
		return i18n.T("Framework variables")
	}
	return i18n.T("Terminal colours")
}

// place says where a background tag shows, or "" for one relmu has no words for.
func place(tag string) string {
	switch tag {
	case "bg":
		return i18n.T("the main background")
	case "bg-selection":
		return i18n.T("selected text")
	case "bg-line":
		return i18n.T("the current line")
	case "bg-panel":
		return i18n.T("side panels")
	case "bg-element":
		return i18n.T("buttons and fields")
	case "ansi-black":
		return i18n.T("terminal black, a common background")
	case "search-bg":
		return i18n.T("search matches")
	}
	return ""
}

// sourceWords says where a tag’s colour comes from, in plain words.
func sourceWords(s palette.Source) string {
	switch s.Kind {
	case palette.SourceDeclared:
		if s.Mix != nil {
			return mixWords(*s.Mix)
		}
		return i18n.Tf("your %s", named(s.Value))
	case palette.SourceServedBy:
		if s.Wheel {
			return i18n.Tf("your %s, the nearest to its hue", named(s.Color))
		}
		if s.Color == s.Value {
			return i18n.Tf("your %s", named(s.Color))
		}
		return i18n.Tf("your %s (%s)", named(s.Color), named(s.Value))
	case palette.SourceFallback:
		if strings.Contains(s.Tag, "(") {
			return s.Tag
		}
		return i18n.Tf("same as %s", named(s.Tag))
	case palette.SourceGenerated:
		return i18n.Tf("from %s, hue %s°", named(s.Tone), num(*s.Hue))
	case palette.SourceMix:
		return mixWords(*s.Mix)
	}
	return s.Kind
}

func mixWords(m palette.MixSource) string {
	return i18n.Tf("%s %% of %s in %s", num(m.Percent), named(m.B), named(m.A))
}

// named quotes a bare colour or tag name so it reads as a name, not a word; an expression or literal stays as written.
func named(s string) string {
	if s == "" || strings.ContainsAny(s, "(),#% ") {
		return s
	}
	return `"` + s + `"`
}

// joinAnd lists words as English prose does: a, b and c.
func joinAnd(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return i18n.Tf("%s and %s", strings.Join(words[:len(words)-1], ", "), words[len(words)-1])
}

// chip is text in fg on bg, so a tag reads as a tag and a sample shows as it looks; plain text without colour.
func (a *app) chip(text, fg, bg string) string {
	if a.stdout.Profile <= colorprofile.ASCII {
		return text
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(bg)).Render(nbsp + text + nbsp)
}

// shown is one variant’s tags by name, for chips and samples.
type shown struct {
	vr   palette.VariantReport
	tags map[string]palette.TagReport
}

func newShown(vr palette.VariantReport) shown {
	s := shown{vr: vr, tags: map[string]palette.TagReport{}}
	for _, t := range vr.Tags {
		s.tags[t.Tag] = t
	}
	return s
}

// root follows a fallback chain to the tag or expression it ends at, bounded against a cycle.
func (s shown) root(tag string) string {
	for range s.tags {
		t, ok := s.tags[tag]
		if !ok || t.Source.Kind != palette.SourceFallback || t.Source.Tag == "" {
			return tag
		}
		tag = t.Source.Tag
	}
	return tag
}

// hex is a tag’s colour, black when the variant lacks it.
func (s shown) hex(tag string) string {
	if t, ok := s.tags[tag]; ok {
		return t.Hex
	}
	return "#000000"
}

// tag is a tag’s swatch and name chip: text tags in their colour on bg, backgrounds behind fg.
func (a *app) tag(s shown, tag string) string {
	t := s.tags[tag]
	if t.Group == palette.GroupBackground {
		return a.hexSwatch(t.Hex) + a.chip(tag, s.hex("fg"), t.Hex)
	}
	return a.hexSwatch(t.Hex) + a.chip(tag, t.Hex, s.hex("bg"))
}

// tight is text in fg on bg with no padding, for a strip of samples.
func (a *app) tight(text, fg, bg string) string {
	if a.stdout.Profile <= colorprofile.ASCII {
		return ""
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Background(lipgloss.Color(bg)).Render(text + nbsp)
}

// sample is “Aa” in fg on bg, the pair as it looks; nothing without colour.
func (a *app) sample(fg, bg string) string {
	if a.stdout.Profile <= colorprofile.ASCII {
		return ""
	}
	return a.chip("Aa", fg, bg) + " "
}

// changed is a colour’s move as before and after swatches: #7f838d → #9297a1.
func (a *app) changed(from, to string) string {
	return a.hexSwatch(from) + from + " → " + a.hexSwatch(to) + to
}

// variantLabel names a variant, with the gamut of a wider report.
func variantLabel(r *palette.Report, v palette.VariantReport) string {
	if r.Gamut != color.SRGBSpace.Name {
		return v.Name + ", " + r.Gamut
	}
	return v.Name
}

// finding is one line of the summary: a failure or a note, already rendered.
type finding struct {
	variant, what, verdict string
}

// How many names of a long list the summary keeps before counting the rest.
const (
	shownTags  = 3
	shownAlike = 4
)

// capped joins items with sep, at most n of them, then says how many are left.
func capped(items []string, n int, sep string) string {
	if len(items) <= n {
		return strings.Join(items, sep)
	}
	return strings.Join(items[:n], sep) + sep + i18n.Tf("and %d more", len(items)-n)
}

// tagFailures folds tags failing the same verdict into one finding, naming at most shownTags of them.
func (a *app) tagFailures(s shown, v palette.VariantReport, label string) []finding {
	var order []string
	tags := map[string][]string{}
	for _, t := range v.Tags {
		if t.Pass == nil || *t.Pass {
			continue
		}
		verdict := i18n.Tf("hard to read on bg: %s, %s", has(t.WCAG, t.APCA), need(v.Floors, t.Tier))
		if _, ok := tags[verdict]; !ok {
			order = append(order, verdict)
		}
		tags[verdict] = append(tags[verdict], a.tag(s, t.Tag))
	}
	out := make([]finding, len(order))
	for i, verdict := range order {
		out[i] = finding{label, capped(tags[verdict], shownTags, ", "), verdict}
	}
	return out
}

// findings lists the report’s failures and notes, wider gamuts included.
func (a *app) findings(r *palette.Report) (fails, notes []finding) {
	for _, v := range r.Variants {
		s, label := newShown(v), variantLabel(r, v)
		fails = append(fails, a.tagFailures(s, v, label)...)
		soft := map[string][]palette.PairReport{}
		var softOrder []string
		for _, p := range v.TextOnBackground {
			switch {
			case p.Pass:
			case p.Hard:
				verdict := i18n.Tf("hard to read: %s, %s", has(p.WCAG, p.APCA), need(v.Floors, p.Tier))
				if p.Fix != nil {
					verdict += "\n" + a.fixWords(p)
				}
				fails = append(fails, finding{label, a.sample(p.FGHex, p.BGHex) + i18n.Tf("%s on %s", p.FG, p.BG), verdict})
			default:
				if _, ok := soft[p.BG]; !ok {
					softOrder = append(softOrder, p.BG)
				}
				soft[p.BG] = append(soft[p.BG], p)
			}
		}
		for _, bg := range softOrder {
			ps := soft[bg]
			low, samples := ps[0], ""
			for _, p := range ps {
				samples += a.tight("Aa", p.FGHex, p.BGHex)
				if p.APCA < low.APCA {
					low = p
				}
			}
			what := samples + i18n.Tf("%s on %s", low.FG, bg)
			if len(ps) > 1 {
				what = samples + i18n.Tf("%d texts on %s", len(ps), bg)
			}
			notes = append(notes, finding{label, what, i18n.Tf("a little hard to read: the faintest %s, aims for %s", has(low.WCAG, low.APCA), strings.TrimPrefix(need(v.Floors, low.Tier), i18n.T("needs ")))})
		}
		for _, p := range v.StatusColors {
			if p.Pass {
				continue
			}
			worst := contrast.Deficiencies[0]
			for _, d := range contrast.Deficiencies {
				if p.Seen[d].DeltaE < p.Seen[worst].DeltaE {
					worst = d
				}
			}
			what := a.hexSwatch(s.hex(p.A)) + a.hexSwatch(s.hex(p.B)) + i18n.Tf("%s and %s", p.A, p.B)
			f := finding{label, what, i18n.Tf("look alike to people who are %s", deficiencyLabel(worst))}
			if p.Hard {
				fails = append(fails, f)
			} else {
				notes = append(notes, f)
			}
		}
		var alike []string
		for _, h := range v.Closest {
			if h.LookAlike {
				alike = append(alike, a.hexSwatch(s.hex(h.A))+a.hexSwatch(s.hex(h.B))+i18n.Tf("%s and %s", h.A, h.B))
			}
		}
		if len(alike) > 0 {
			notes = append(notes, finding{label, capped(alike, shownAlike, "\n"), i18n.T("look almost the same; relmu parted them as far as it could without changing your colours")})
		}
	}
	for _, w := range r.Wider {
		f, n := a.findings(w)
		fails, notes = append(fails, f...), append(notes, n...)
	}
	return fails, notes
}

// fixWords names the cause of a failing pair and a colour that works: bg-selection is too light for fg; make it darker, for example #747474.
func (a *app) fixWords(p palette.PairReport) string {
	other, dir := p.FG, i18n.T("too light")
	if p.Fix.Tag == p.FG {
		other = p.BG
	}
	if p.Fix.Change == palette.ChangeLighter {
		dir = i18n.T("too dark")
	}
	verb := i18n.T("make it darker")
	if p.Fix.Change == palette.ChangeLighter {
		verb = i18n.T("make it lighter")
	}
	return i18n.Tf("%s is %s for %s; %s, for example %s.", p.Fix.Tag, dir, other, verb, a.hexSwatch(p.Fix.Hex)+p.Fix.Hex)
}

// buildSummary says in sentences what build checked and adjusted, then lists failures and notes.
func (a *app) buildSummary(r *palette.Report, input string) {
	if a.tsv() {
		a.reportTSV(r, false)
		return
	}
	adjusted, names := 0, make([]string, 0, len(r.Variants))
	for _, v := range r.Variants {
		adjusted += len(v.Adjustments)
		names = append(names, v.Name)
	}
	fails, notes := a.findings(r)
	a.log.Debug("summary", "palette", r.Name, "failures", len(fails), "notes", len(notes), "adjusted", adjusted)
	fmt.Fprintln(a.stdout, styleHeading.Render(r.Name))
	tags := 0
	if len(r.Variants) > 0 {
		tags = len(r.Variants[0].Tags)
	}
	fmt.Fprintln(a.stdout, i18n.Tf("Checked %d colours in each of %s (%s) for readability.", tags, count(len(r.Variants), "%d theme", "%d themes"), strings.Join(names, ", ")))
	switch {
	case len(fails) > 0:
		fmt.Fprintln(a.stdout, styleFail.Render(count(len(fails), "%d problem, listed below.", "%d problems, listed below.")))
	case len(notes) > 0:
		fmt.Fprintln(a.stdout, stylePass.Render(i18n.T("All readable."))+" "+count(len(notes), "%d note, listed below.", "%d notes, listed below."))
	default:
		fmt.Fprintln(a.stdout, stylePass.Render(i18n.T("All readable.")))
	}
	if adjusted > 0 {
		fmt.Fprintln(a.stdout, count(adjusted, "Adjusted %d colour so text stays readable.", "Adjusted %d colours so text stays readable."))
	}
	a.findingTable(i18n.T("Problems"), styleFail, i18n.T("problem"), fails)
	a.findingTable(i18n.T("Notes"), styleNote, i18n.T("note"), notes)
	fmt.Fprintln(a.stderr, styleDim.Render(i18n.Tf("Every colour, before and after: relmu build %s --all", input)))
}

// findingTable prints findings under a heading, each marked by its kind.
func (a *app) findingTable(heading string, mark lipgloss.Style, kind string, fs []finding) {
	if len(fs) == 0 {
		return
	}
	fmt.Fprintln(a.stdout)
	fmt.Fprintln(a.stdout, styleHeading.Render(heading))
	rows := make([][]string, len(fs))
	for i, f := range fs {
		rows[i] = []string{kind, f.variant, f.what, f.verdict}
	}
	a.table(rows, func(_, col int) lipgloss.Style {
		switch col {
		case 0:
			return mark
		case 1:
			return styleLabel
		}
		return lipgloss.NewStyle()
	})
}

// right right-aligns the given columns; numbers printed to fixed decimals then line up on the point.
func right(cols ...int) func(row, col int) lipgloss.Style {
	return func(_, col int) lipgloss.Style {
		if slices.Contains(cols, col) {
			return lipgloss.NewStyle().Align(lipgloss.Right)
		}
		return lipgloss.NewStyle()
	}
}

// buildReport prints the full report: every colour by group, then each question the report answers.
func (a *app) buildReport(r *palette.Report) {
	if a.tsv() {
		a.reportTSV(r, true)
		return
	}
	a.report(r, true)
}

// report prints one report, base colours only for the palette’s own gamut (a wider report repeats them).
func (a *app) report(r *palette.Report, base bool) {
	title := r.Name
	if r.Gamut != color.SRGBSpace.Name {
		title = i18n.Tf("%s in %s", r.Name, r.Gamut)
	}
	fmt.Fprintln(a.stdout, styleHeading.Render(title))
	if base {
		a.baseColours(r.Base)
	}
	for _, v := range r.Variants {
		s := newShown(v)
		fmt.Fprintln(a.stdout)
		fmt.Fprintln(a.stdout, styleHeading.Render(i18n.Tf("%s theme", v.Name)))
		a.colourTables(s)
		a.textOnBackground(s)
		a.adjustments(s)
		a.lookAlike(s)
		a.statusColours(s)
		if len(v.Mapped) > 0 {
			a.heading(i18n.Tf("Colours moved into %s, the colours this app can show", r.Gamut))
			rows := make([][]string, len(v.Mapped))
			for i, m := range v.Mapped {
				rows[i] = []string{m.Tag, a.hexSwatch(m.FromHex) + m.FromOKLCH + " → " + a.hexSwatch(m.ToHex) + m.ToHex, fmt.Sprintf("ΔE %.3f", m.DeltaE)}
			}
			a.table(rows, right(2))
		}
	}
	for _, w := range r.Wider {
		fmt.Fprintln(a.stdout)
		a.report(w, false)
	}
}

// baseColours lists the palette’s own colours: the named inputs every variant resolves from.
func (a *app) baseColours(base []palette.BaseColor) {
	if len(base) == 0 {
		return
	}
	a.heading(i18n.T("Base colours"))
	rows := make([][]string, len(base))
	for i, c := range base {
		rows[i] = []string{c.Name, a.hexSwatch(c.Hex) + c.Hex}
	}
	a.table(rows, labelled)
}

// heading prints a section heading after a blank line.
func (a *app) heading(text string) {
	fmt.Fprintln(a.stdout)
	fmt.Fprintln(a.stdout, styleHeading.Render(text))
}

// tierOrder is the order tiers print in: the rule pack’s, strictest first.
var tierOrder = []string{tierBody, tierText, tierDim, tierLegible, tierCritical, tierStructural, tierSemantic, tierContextual, tierAmbient}

// floorList lists the tiers of floors in print order, unknown ones last, alphabetically.
func floorList(floors map[string]palette.FloorSpec) []string {
	names := make([]string, 0, len(floors))
	for name := range floors {
		names = append(names, name)
	}
	slices.SortStableFunc(names, func(a, b string) int {
		ia, ib := slices.Index(tierOrder, a), slices.Index(tierOrder, b)
		switch {
		case ia >= 0 && ib >= 0:
			return ia - ib
		case ia >= 0:
			return -1
		case ib >= 0:
			return 1
		}
		return strings.Compare(a, b)
	})
	return names
}

// floorsLegend says once what each tier needs, so a row names its tier instead of repeating its floors.
func (a *app) floorsLegend(s shown) {
	if len(s.vr.Floors) == 0 {
		return
	}
	parts := make([]string, 0, len(s.vr.Floors))
	for _, name := range floorList(s.vr.Floors) {
		f := s.vr.Floors[name]
		parts = append(parts, i18n.Tf("%s %s:1, Lc %s", tierLabel(name), num(f.WCAG), num(f.APCA)))
	}
	fmt.Fprintln(a.stdout, styleLabel.Render(i18n.T("needs"))+": "+strings.Join(parts, " · "))
}

// colourTables prints every tag by group: swatch and name, hex, contrast, tier and source.
func (a *app) colourTables(s shown) {
	a.floorsLegend(s)
	bg := s.hex("bg")
	for _, g := range palette.Groups {
		var header []string
		if g == palette.GroupBackground {
			header = []string{"", i18n.T("colour"), i18n.T("text"), apcaWord, i18n.T("comes from")}
		} else {
			header = []string{"", i18n.T("colour"), i18n.T("on") + " " + bg, apcaWord, i18n.T("needs"), i18n.T("comes from")}
		}
		rows := a.tagRows(s, g)
		if len(rows) == 0 {
			continue
		}
		a.heading(groupLabel(g))
		a.table(append([][]string{header}, rows...), func(row, col int) lipgloss.Style {
			st := lipgloss.NewStyle()
			if row == 0 {
				st = styleDim
			}
			if col >= 1 && col <= 3 {
				st = st.Align(lipgloss.Right)
			}
			return st
		})
	}
}

// tagRows prints one tag per row: its colour (before and after when adjusted), contrast on bg, tier and source.
func (a *app) tagRows(s shown, g string) [][]string {
	var rows [][]string
	for _, t := range s.vr.Tags {
		if t.Group != g {
			continue
		}
		hex := t.Hex
		if t.Before != "" {
			hex = a.hexSwatch(t.Before) + t.Before + " → " + a.hexSwatch(t.Hex) + t.Hex
		}
		needs := ""
		if t.Pass != nil {
			if *t.Pass {
				needs = tierLabel(t.Tier) + " " + stylePass.Render("✓")
			} else {
				needs = styleFail.Render(tierLabel(t.Tier) + " ✗")
			}
		}
		src := t.Source
		if src.Kind == palette.SourceFallback {
			src.Tag = s.root(t.Tag)
		}
		rows = append(rows, []string{a.tag(s, t.Tag), hex, ratio(t.WCAG), lc(t.APCA), needs, sourceWords(src)})
	}
	return rows
}

// textOnBackground answers whether each text reads on its background; texts sharing one that all pass share a line.
func (a *app) textOnBackground(s shown) {
	if len(s.vr.TextOnBackground) == 0 {
		return
	}
	a.heading(i18n.T("Can you read text on these backgrounds?"))
	var order []string
	byBG := map[string][]palette.PairReport{}
	for _, p := range s.vr.TextOnBackground {
		if _, ok := byBG[p.BG]; !ok {
			order = append(order, p.BG)
		}
		byBG[p.BG] = append(byBG[p.BG], p)
	}
	var rows [][]string
	for _, bg := range order {
		ps := byBG[bg]
		where := bg
		if w := place(bg); w != "" {
			where = i18n.Tf("%s (%s)", bg, w)
		}
		lowest, all := ps[0], true
		for _, p := range ps {
			all = all && p.Pass
			if p.WCAG < lowest.WCAG {
				lowest = p
			}
		}
		if len(ps) > 1 && all {
			var samples strings.Builder
			for _, p := range ps {
				samples.WriteString(a.tight("Aa", p.FGHex, p.BGHex))
			}
			rows = append(rows, []string{samples.String(), i18n.Tf("%d texts on %s", len(ps), where), i18n.T("readable"), i18n.Tf("lowest %s", ratio(lowest.WCAG)), need(s.vr.Floors, lowest.Tier)})
			continue
		}
		for _, p := range ps {
			verdict := i18n.T("readable")
			switch {
			case !p.Pass && p.Hard:
				verdict = styleFail.Render(i18n.T("hard to read"))
			case !p.Pass:
				verdict = styleNote.Render(i18n.T("a little hard to read (note)"))
			}
			rows = append(rows, []string{a.sample(p.FGHex, p.BGHex), i18n.Tf("%s on %s", p.FG, where), verdict, ratio(p.WCAG), need(s.vr.Floors, p.Tier)})
		}
	}
	a.table(rows, right(3))
}

// adjustments lists every colour build moved, before and after, and which way.
func (a *app) adjustments(s shown) {
	a.heading(i18n.T("Colours relmu adjusted so text stays readable"))
	if len(s.vr.Adjustments) == 0 {
		fmt.Fprintln(a.stdout, "  "+i18n.T("None: every colour was readable as you declared it."))
		return
	}
	rows := make([][]string, len(s.vr.Adjustments))
	for i, n := range s.vr.Adjustments {
		why := ""
		switch n.Change {
		case palette.ChangeLighter:
			why = i18n.T("made lighter")
		case palette.ChangeDarker:
			why = i18n.T("made darker")
		case palette.ChangeMoreColourful:
			why = i18n.T("made more colourful")
		default:
			why = i18n.T("made less colourful")
		}
		var tiers, apart []string
		for _, t := range n.Tiers {
			if other, ok := strings.CutPrefix(t, "distinct from "); ok {
				apart = append(apart, other)
			} else {
				tiers = append(tiers, tierLabel(t))
			}
		}
		switch {
		case len(apart) > 0:
			why = i18n.Tf("%s, to tell it from %s", why, strings.Join(apart, ", "))
		case len(tiers) > 0:
			why = i18n.Tf("%s, to read as %s", why, strings.Join(tiers, ", "))
		}
		if strings.Contains(n.Note, "best effort") {
			why += "; " + styleFail.Render(i18n.T("no lightness reaches its tier"))
		}
		rows[i] = []string{n.Tag, a.changed(n.FromHex, n.ToHex), why}
	}
	a.table(rows, labelled)
}

// lookAlike lists the generated hues that stay closer than one just-noticeable difference.
func (a *app) lookAlike(s shown) {
	a.heading(i18n.T("Colours that look almost the same"))
	var rows [][]string
	for _, h := range s.vr.Closest {
		if h.LookAlike {
			rows = append(rows, []string{styleNote.Render(i18n.T("note")), a.hexSwatch(s.hex(h.A)) + a.hexSwatch(s.hex(h.B)) + i18n.Tf("%s and %s", h.A, h.B), i18n.T("hard to tell apart; relmu parted them as far as it could without changing your colours. To fix: move one of them, or ignore this.")})
		}
	}
	if len(rows) == 0 {
		fmt.Fprintln(a.stdout, "  "+i18n.T("None: every colour is easy to tell from the others."))
		return
	}
	a.table(rows, nil)
}

// statusColours shows each status group as each colour-vision deficiency sees it, and whether it stays apart.
func (a *app) statusColours(s shown) {
	if len(s.vr.StatusColors) == 0 {
		return
	}
	var groups [][]string
	for _, p := range s.vr.StatusColors {
		i := slices.IndexFunc(groups, func(g []string) bool { return slices.Contains(g, p.A) })
		switch {
		case i < 0:
			groups = append(groups, []string{p.A, p.B})
		case !slices.Contains(groups[i], p.B):
			groups[i] = append(groups[i], p.B)
		}
	}
	for _, g := range groups {
		a.heading(i18n.Tf("Can people with colour blindness tell %s apart?", joinAnd(g)))
		var rows [][]string
		for _, d := range contrast.Deficiencies {
			cells := []string{deficiencyLabel(d)}
			apart := true
			for _, tag := range g {
				seen, _ := contrast.Simulate(color.MustParse(s.hex(tag)), d, 1)
				cells = append(cells, a.hexSwatch(seen.Hex())+tag)
			}
			for _, p := range s.vr.StatusColors {
				if slices.Contains(g, p.A) && !p.Pass {
					apart = false
				}
			}
			verdict := stylePass.Render(i18n.T("yes"))
			if !apart {
				verdict = styleFail.Render(i18n.T("no"))
			}
			rows = append(rows, append(cells, verdict))
		}
		a.table(rows, labelled)
	}
}

// reportTSV prints one record per line, every value in its own field: variants and findings, or every record with full.
func (a *app) reportTSV(r *palette.Report, full bool) {
	line := func(fields ...string) { fmt.Fprintln(a.stdout, strings.Join(fields, "\t")) }
	f2 := func(x float64) string { return strconv.FormatFloat(x, 'f', 2, 64) }
	for _, v := range r.Variants {
		line("variant", r.Gamut, v.Name, v.Kind, strconv.Itoa(len(v.Tags)), strconv.Itoa(len(v.TextOnBackground)), strconv.Itoa(len(v.Adjustments)))
		for _, t := range v.Tags {
			pass := ""
			if t.Pass != nil {
				pass = strconv.FormatBool(*t.Pass)
			}
			if full || pass == "false" {
				line("tag", r.Gamut, v.Name, t.Tag, t.Group, t.Hex, t.Before, f2(t.WCAG), f2(t.APCA), t.Tier, pass, t.Source.Kind)
			}
		}
		for _, p := range v.TextOnBackground {
			if full || !p.Pass {
				line("text", r.Gamut, v.Name, p.FG, p.BG, p.FGHex, p.BGHex, f2(p.WCAG), f2(p.APCA), p.Tier, strconv.FormatBool(p.Hard), strconv.FormatBool(p.Pass))
			}
		}
		for _, h := range v.Closest {
			if full || h.LookAlike {
				line("lookalike", r.Gamut, v.Name, h.A, h.B, strconv.FormatFloat(h.DeltaE, 'f', 4, 64), strconv.FormatBool(h.LookAlike))
			}
		}
		for _, p := range v.StatusColors {
			if full || !p.Pass {
				for _, d := range contrast.Deficiencies {
					line("status", r.Gamut, v.Name, p.A, p.B, d, strconv.FormatFloat(p.Seen[d].DeltaE, 'f', 4, 64), strconv.FormatFloat(p.Seen[d].DeltaE00, 'f', 2, 64), strconv.FormatBool(p.Pass))
				}
			}
		}
		if full {
			for _, n := range v.Adjustments {
				line("adjustment", r.Gamut, v.Name, n.Tag, n.FromHex, n.ToHex, n.Change)
			}
		}
	}
	for _, w := range r.Wider {
		a.reportTSV(w, full)
	}
}
