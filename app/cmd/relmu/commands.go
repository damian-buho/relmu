// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
	"kiota.ch/damian-buho/relmu/scale"
)

// notate is c in every model relmu knows, keyed by model name, plus whether it lies inside sRGB.
func notate(c color.Color) map[string]any {
	out := map[string]any{"inSRGB": gamut.InSRGB(c, gamut.Eps)}
	for _, m := range color.Models {
		v, _ := gamut.ForModel(m, c)
		out[m.Name] = m.String(v)
	}
	return out
}

// familyTitle is a model family’s heading in the user’s language.
func familyTitle(f color.Family) string {
	switch f {
	case color.FamilyRGB:
		return i18n.T("RGB")
	case color.FamilyCylindrical:
		return i18n.T("Cylindrical")
	case color.FamilySubtractive:
		return i18n.T("Subtractive")
	case color.FamilyCIE:
		return i18n.T("CIE")
	case color.FamilyPerceptual:
		return i18n.T("Perceptual")
	case color.FamilyVideo:
		return i18n.T("Video")
	}
	return i18n.T("Terminal")
}

// modelNames lists every model name, comma-separated, for help and errors.
func modelNames() string {
	names := make([]string, len(color.Models))
	for i, m := range color.Models {
		names[i] = m.Name
	}
	return strings.Join(names, ", ")
}

type measure struct {
	WCAG float64 `json:"wcag"`
	APCA float64 `json:"apca"`
}

func measured(fg, bg color.Color) measure {
	return measure{WCAG: round(contrast.WCAG(fg, bg), 2), APCA: round(contrast.APCA(fg, bg), 1)}
}

func round(x float64, prec int) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', prec, 64), 64)
	return v
}

func (a *app) colorCmd() *cobra.Command {
	var to string
	cmd := &cobra.Command{
		Use:     "color <colour>",
		Aliases: []string{colourGroup},
		Short:   i18n.T("Show a colour in every colour model, its gamut and its contrast on black and white"),
		Long: i18n.T("Show a colour in every colour model, its gamut and its contrast on black and white.") + "\n\n" +
			i18n.T("A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.") + "\n\n" +
			i18n.Tf("Every notation printed reads back as input. Models: %s.", modelNames()),
		Example: exampleLines(
			i18n.T("a hex code in every notation"), "relmu color '#eab308'",
			i18n.T("a CSS name, only its OKLCH notation"), "relmu color gold --to oklch",
			i18n.T("a wide-gamut red in Material’s HCT"), "relmu color 'color(display-p3 1 0 0)' --to hct",
			i18n.T("everything as JSON, for scripts"), "relmu color 'oklch(70% 0.3 150)' --format json",
			i18n.T("one notation per line, tab-separated"), "relmu color teal --format tsv"),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			var model color.Model
			if to != "" {
				m, ok := color.ModelByName(strings.ToLower(to))
				if !ok {
					return usageErr("--to takes a colour model (%s), not %q.", modelNames(), to)
				}
				model = m
			}
			c, err := a.parse(args[0])
			if err != nil {
				return err
			}
			if to != "" {
				a.log.Debug("one model", "model", model.Name, "input", args[0])
				v, mapped := gamut.ForModel(model, c)
				a.log.Debug("one model", "model", model.Name, "mapped", mapped)
				if a.structured() {
					return a.printData(map[string]string{"model": model.Name, "value": model.String(v)})
				}
				_, err := fmt.Fprintln(a.stdout, model.String(v))
				return err
			}
			pp, err := a.passport(c)
			if err != nil {
				return err
			}
			if a.structured() {
				return a.printData(pp)
			}
			if a.quiet {
				_, err := fmt.Fprintln(a.stdout, c.String())
				return err
			}
			shown := color.MustParse(pp.Perception.Shown)
			facts := a.passportFacts(pp)
			if a.tsv() {
				for _, n := range pp.Notations {
					fmt.Fprintln(a.stdout, n.Model+"\t"+n.Value)
				}
				a.table(facts, labelled)
				return nil
			}
			fmt.Fprintln(a.stdout, a.swatch(shown)+styleHeading.Render(args[0]))
			rows := make([][]string, len(color.Models))
			for i, m := range color.Models {
				family := ""
				if i == 0 || color.Models[i-1].Family != m.Family {
					family = familyTitle(m.Family)
				}
				rows[i] = []string{family, m.Name, pp.Notations[i].Value}
			}
			a.log.Debug("colour models", "count", len(rows), "smallest", pp.Gamut.Smallest)
			a.table(rows, func(row, col int) lipgloss.Style {
				switch {
				case col == 0 && rows[row][0] != "":
					return styleHeading
				case col == 1:
					return styleLabel
				}
				return lipgloss.NewStyle()
			})
			fmt.Fprintln(a.stdout)
			a.table(facts, labelled)
			return nil
		},
	}
	cmd.Flags().Var(&onceString{value: &to}, "to", i18n.T("print only this colour `model`, e.g. hct or display-p3"))
	return explains(common(cmd, "to"), "colour model", "gamut", "OKLCH", "sRGB")
}

func (a *app) contrastCmd() *cobra.Command {
	var tierName string
	cmd := &cobra.Command{
		Use:   "contrast <foreground> <background>",
		Short: i18n.T("Measure WCAG 2 and APCA contrast of a colour on a background"),
		Long: i18n.T("Measure WCAG 2 and APCA contrast of a colour on a background.") + "\n\n" +
			i18n.T("Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. contrast then says what the pair suits and, for every use it is too faint for, the closest colour of the same hue that would do with the numbers it reaches, the closest background instead, and the closest readable pair.") + "\n\n" +
			i18n.T("Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, contrast checks that one tier: a pair below it exits 4 and shows the colours that reach it."),
		Example: exampleLines(
			i18n.T("how readable is brown text on cream?"), "relmu contrast '#7a5c21' '#fcf9f0'",
			i18n.T("exit 4 unless gold on black suits body text"), "relmu contrast gold black --tier body",
			i18n.T("the numbers alone, tab-separated, for scripts"), "relmu contrast white '#3b82f6' --format tsv"),
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			tiers, err := a.tiers()
			if err != nil {
				return err
			}
			var want *contrast.Tier
			if tierName != "" {
				i := slices.IndexFunc(tiers, func(t contrast.Tier) bool { return t.Name == tierName })
				if i < 0 {
					names := make([]string, len(tiers))
					for j, t := range tiers {
						names[j] = t.Name
					}
					return usageErr("--tier takes one of %s, not %q.", strings.Join(names, ", "), tierName)
				}
				want = &tiers[i]
			}
			fg, err := a.parse(args[0])
			if err != nil {
				return err
			}
			bg, err := a.parse(args[1])
			if err != nil {
				return err
			}
			m := measured(fg, bg)
			i := slices.IndexFunc(tiers, func(t contrast.Tier) bool { return t.Passes(fg, bg) })
			ok := i >= 0
			type pair struct {
				Foreground string  `json:"foreground"`
				Background string  `json:"background"`
				WCAG       float64 `json:"wcag"`
				APCA       float64 `json:"apca"`
			}
			out := struct {
				Foreground        string             `json:"foreground"`
				Background        string             `json:"background"`
				WCAG              float64            `json:"wcag"`
				APCA              float64            `json:"apca"`
				Strictest         string             `json:"strictest"`
				Required          string             `json:"required,omitempty"`
				Pass              *bool              `json:"pass,omitempty"`
				Nearest           map[string]*string `json:"nearest"`
				NearestBackground map[string]*string `json:"nearestBackground"`
				ClosestPair       *pair              `json:"closestPair,omitempty"`
			}{Foreground: fg.String(), Background: bg.String(), WCAG: m.WCAG, APCA: m.APCA, Nearest: map[string]*string{}, NearestBackground: map[string]*string{}}
			var nearRows [][]string
			for _, t := range tiers {
				c, reached := contrast.Nearest(fg, bg, t)
				a.log.Debug("nearest", "tier", t.Name, "reached", reached, "colour", c.String())
				if !reached {
					out.Nearest[t.Name] = nil
					nearRows = append(nearRows, []string{t.Name, "unreachable"})
				} else {
					s := c.String()
					out.Nearest[t.Name] = &s
					if !t.Passes(fg, bg) {
						nearRows = append(nearRows, []string{t.Name, c.Hex()})
					}
				}
				if b, reached := contrast.NearestBg(fg, bg, t); reached && !t.Passes(fg, bg) {
					s := b.String()
					out.NearestBackground[t.Name] = &s
				} else {
					out.NearestBackground[t.Name] = nil
				}
			}
			if ok {
				out.Strictest = tiers[i].Name
			}
			pass := true
			if want != nil {
				pass = want.Passes(fg, bg)
				out.Required, out.Pass = want.Name, &pass
			}
			target := want
			if target == nil && !ok {
				if j := slices.IndexFunc(tiers, func(t contrast.Tier) bool { return !t.Passes(fg, bg) }); j >= 0 {
					target = &tiers[j]
				}
			}
			if target != nil && !target.Passes(fg, bg) {
				if pf, pb, reached := contrast.NearestPair(fg, bg, *target); reached {
					pm := measured(pf, pb)
					out.ClosestPair = &pair{Foreground: pf.String(), Background: pb.String(), WCAG: pm.WCAG, APCA: pm.APCA}
				}
			}
			a.log.Debug("contrast", "wcag", out.WCAG, "apca", out.APCA, "strictest", out.Strictest, "required", out.Required, "pass", pass)
			switch {
			case a.structured():
				if err := a.printData(out); err != nil {
					return err
				}
			case a.quiet:
				fmt.Fprintf(a.stdout, "%.2f %.1f\n", out.WCAG, out.APCA)
			case a.format == formatMarkdown:
				a.contrastMarkdown(args, fg, bg, m, tiers, want, pass)
			case a.tsv():
				rows := [][]string{{"wcag", fmt.Sprintf("%.2f", out.WCAG)}, {"apca", fmt.Sprintf("%.1f", out.APCA)}, {"strictest", out.Strictest}}
				var nearest, background [][2]string
				for _, r := range nearRows {
					nearest = append(nearest, [2]string{r[0], r[1]})
				}
				for _, t := range tiers {
					if s := out.NearestBackground[t.Name]; s != nil {
						background = append(background, [2]string{t.Name, color.MustParse(*s).Hex()})
					}
				}
				rows = append(rows, group("nearest", nearest)...)
				rows = append(rows, group("nearest-background", background)...)
				if p := out.ClosestPair; p != nil {
					rows = append(rows, []string{"closest-pair", p.Foreground, p.Background})
				}
				a.table(rows, labelled)
			default:
				a.contrastHuman(args, fg, bg, m, tiers, want, pass)
			}
			if !pass {
				return &exitError{code: exitBelowTier, err: fmt.Errorf("below tier %s", want.Name)}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&tierName, "tier", "", i18n.T("exit 4 unless the pair reaches this `tier`: body, text, dim, legible, critical, structural, semantic, contextual or ambient"))
	return explains(withMarkdown(common(cmd, "tier")), "contrast ratio", apcaWord, "tier", "floor", "rule pack")
}

// contrastHuman prints the pair as typed with swatches and a sample, both measures, one verdict and the colours that fix it: one for --tier, else one per failing group of tiers.
func (a *app) contrastHuman(args []string, fg, bg color.Color, m measure, tiers []contrast.Tier, want *contrast.Tier, pass bool) {
	head := a.swatch(fg) + styleHeading.Render(args[0]) + " " + i18n.T("on") + " " + a.swatch(bg) + styleHeading.Render(args[1])
	if s := a.chip(i18n.T("Sample text 123"), fg.Hex(), bg.Hex()); a.stdout.Profile > colorprofile.ASCII {
		head += "   " + s
	}
	fmt.Fprintln(a.stdout, head)
	fmt.Fprintln(a.stdout, "  "+i18n.Tf("WCAG 2 %s, APCA %s", ratio(m.WCAG), lc(m.APCA)))
	label := func(t contrast.Tier) string { return tierLabel(t.Name) }
	if want != nil {
		needs := i18n.Tf("needs %s:1 and Lc %s", num(want.WCAG), num(want.APCA))
		if pass {
			fmt.Fprintln(a.stdout, "  "+i18n.Tf("Readable as %s (%s).", label(*want), needs))
			return
		}
		fmt.Fprintln(a.stdout, "  "+styleFail.Render(i18n.Tf("Too faint for %s", label(*want)))+" "+i18n.Tf("(%s).", needs))
		a.contrastFixes(fg, bg, []contrast.Tier{*want})
		return
	}
	var ok, fail []string
	var failing []contrast.Tier
	for _, t := range tiers {
		if t.Passes(fg, bg) {
			ok = append(ok, label(t))
		} else {
			fail = append(fail, label(t))
			failing = append(failing, t)
		}
	}
	switch {
	case len(fail) == 0:
		fmt.Fprintln(a.stdout, "  "+i18n.T("Readable for every use, body text included."))
		return
	case len(ok) == 0:
		fmt.Fprintln(a.stdout, "  "+i18n.Tf("Too faint for any use, even %s.", fail[len(fail)-1]))
	default:
		fmt.Fprintln(a.stdout, "  "+i18n.Tf("Readable as %s and anything fainter; too faint for %s.", ok[0], joinAnd(fail)))
	}
	a.contrastFixes(fg, bg, failing)
}

// contrastMarkdown is the Markdown form of contrastHuman: a heading, the measures, one verdict and the fixing colours.
func (a *app) contrastMarkdown(args []string, fg, bg color.Color, m measure, tiers []contrast.Tier, want *contrast.Tier, pass bool) {
	fmt.Fprintf(a.stdout, "# `%s` %s `%s`\n\n%s\n", args[0], i18n.T("on"), args[1], i18n.Tf("WCAG 2 %s, APCA %s", ratio(m.WCAG), lc(m.APCA)))
	label := func(t contrast.Tier) string { return tierLabel(t.Name) }
	if want != nil {
		needs := i18n.Tf("needs %s:1 and Lc %s", num(want.WCAG), num(want.APCA))
		if pass {
			fmt.Fprintf(a.stdout, "\n%s\n", i18n.Tf("Readable as %s (%s).", label(*want), needs))
			return
		}
		fmt.Fprintf(a.stdout, "\n%s %s\n", i18n.Tf("Too faint for %s", label(*want)), i18n.Tf("(%s).", needs))
		a.contrastFixesMarkdown(fg, bg, []contrast.Tier{*want})
		return
	}
	var ok, fail []string
	var failing []contrast.Tier
	for _, t := range tiers {
		if t.Passes(fg, bg) {
			ok = append(ok, label(t))
		} else {
			fail = append(fail, label(t))
			failing = append(failing, t)
		}
	}
	switch {
	case len(fail) == 0:
		fmt.Fprintf(a.stdout, "\n%s\n", i18n.T("Readable for every use, body text included."))
		return
	case len(ok) == 0:
		fmt.Fprintf(a.stdout, "\n%s\n", i18n.Tf("Too faint for any use, even %s.", fail[len(fail)-1]))
	default:
		fmt.Fprintf(a.stdout, "\n%s\n", i18n.Tf("Readable as %s and anything fainter; too faint for %s.", ok[0], joinAnd(fail)))
	}
	a.contrastFixesMarkdown(fg, bg, failing)
}

// pairMeasures is a pair’s two measures in words.
func pairMeasures(f, b color.Color) string {
	m := measured(f, b)
	return i18n.Tf("WCAG 2 %s, APCA %s", ratio(m.WCAG), lc(m.APCA))
}

// fixGroups groups failing tiers by the nearest foreground that serves them, strictest first.
func fixGroups(failing []contrast.Tier, fg, bg color.Color) (hexes []string, groups [][]string) {
	for _, t := range failing {
		hex := "unreachable"
		if c, reached := contrast.Nearest(fg, bg, t); reached {
			hex = c.Hex()
		}
		if i := slices.Index(hexes, hex); i >= 0 {
			groups[i] = append(groups[i], tierLabel(t.Name))
			continue
		}
		hexes, groups = append(hexes, hex), append(groups, []string{tierLabel(t.Name)})
	}
	return hexes, groups
}

// contrastFixesMarkdown lists the nearest readable colours as Markdown, then the background and pair for the strictest tier.
func (a *app) contrastFixesMarkdown(fg, bg color.Color, failing []contrast.Tier) {
	if len(failing) == 0 {
		return
	}
	hexes, groups := fixGroups(failing, fg, bg)
	fmt.Fprintln(a.stdout, "\n## "+i18n.T("Closest colours that are readable enough"))
	for i, g := range groups {
		shown, nums := i18n.T("no colour of this hue"), i18n.T("unreachable")
		if c, err := color.Parse(hexes[i]); err == nil {
			shown, nums = "`"+hexes[i]+"`", pairMeasures(c, bg)
		}
		fmt.Fprintf(a.stdout, "\n- %s: %s, %s", shown, nums, i18n.Tf("for %s", joinAnd(g)))
	}
	strictest := failing[0]
	if b, reached := contrast.NearestBg(fg, bg, strictest); reached {
		fmt.Fprintln(a.stdout, "\n- "+i18n.Tf("or %s as the background, %s, for %s.", "`"+b.Hex()+"`", pairMeasures(fg, b), tierLabel(strictest.Name)))
	}
	if f, b, reached := contrast.NearestPair(fg, bg, strictest); reached && f.Hex() != fg.Hex() && b.Hex() != bg.Hex() {
		fmt.Fprintln(a.stdout, "\n- "+i18n.Tf("closest readable pair: %s on %s, %s, for %s.", "`"+f.Hex()+"`", "`"+b.Hex()+"`", pairMeasures(f, b), tierLabel(strictest.Name)))
	}
	fmt.Fprintln(a.stdout)
}

// contrastFixes prints the nearest foreground per group of failing tiers with its measures, then the background and the closest pair for the strictest one.
func (a *app) contrastFixes(fg, bg color.Color, failing []contrast.Tier) {
	if len(failing) == 0 {
		return
	}
	hexes, groups := fixGroups(failing, fg, bg)
	fmt.Fprintln(a.stdout, "\n"+styleHeading.Render(i18n.T("Closest colours that are readable enough")))
	rows := make([][]string, len(groups))
	for i, g := range groups {
		shown, nums := i18n.T("no colour of this hue"), i18n.T("unreachable")
		if c, err := color.Parse(hexes[i]); err == nil {
			shown, nums = a.swatch(c)+hexes[i], pairMeasures(c, bg)
		}
		rows[i] = []string{shown, nums, i18n.Tf("for %s", joinAnd(g))}
	}
	a.table(rows, func(int, int) lipgloss.Style { return lipgloss.NewStyle() })
	strictest := failing[0]
	if b, reached := contrast.NearestBg(fg, bg, strictest); reached {
		fmt.Fprintln(a.stdout, "  "+i18n.Tf("or %s as the background, %s, for %s.", a.swatch(b)+b.Hex(), pairMeasures(fg, b), tierLabel(strictest.Name)))
	}
	if f, b, reached := contrast.NearestPair(fg, bg, strictest); reached && f.Hex() != fg.Hex() && b.Hex() != bg.Hex() {
		fmt.Fprintln(a.stdout, "  "+i18n.Tf("closest readable pair: %s on %s, %s, for %s.", a.swatch(f)+f.Hex(), a.swatch(b)+b.Hex(), pairMeasures(f, b), tierLabel(strictest.Name)))
	}
}

// tiers are the floors of every loaded rule pack, strictest first: WCAG, then APCA, then name.
func (a *app) tiers() ([]contrast.Tier, error) {
	opt, err := a.engine("", "")
	if err != nil {
		return nil, err
	}
	var out []contrast.Tier
	for name, f := range opt.Rules.Floors() {
		out = append(out, contrast.Tier{Name: name, WCAG: f["wcag"], APCA: f["apca"]})
	}
	slices.SortFunc(out, func(x, y contrast.Tier) int {
		return cmp.Or(cmp.Compare(y.WCAG, x.WCAG), cmp.Compare(y.APCA, x.APCA), strings.Compare(x.Name, y.Name))
	})
	a.log.Debug("tiers", "count", len(out))
	return out, nil
}

// group joins rows sharing a value, names comma-separated: tiers with equal floors reach one colour.
func group(kind string, pairs [][2]string) [][]string {
	var out [][]string
	at := map[string]int{}
	for _, p := range pairs {
		if i, ok := at[p[1]]; ok {
			out[i][1] += ", " + p[0]
			continue
		}
		at[p[1]] = len(out)
		out = append(out, []string{kind, p[0], p[1]})
	}
	return out
}

func (a *app) mixCmd() *cobra.Command {
	var amount float64
	var space string
	cmd := &cobra.Command{
		Use:   "mix <colour> <colour>",
		Short: i18n.T("Mix two colours like CSS color-mix()"),
		Long: i18n.T("Mix two colours like CSS color-mix().") + "\n\n" +
			i18n.T("--amount is the share of the second colour. --space picks the path between them: oklab (default) looks even to the eye, oklch keeps the colourfulness by turning round the hue circle, srgb mixes the raw red, green and blue numbers as old CSS did and dulls the middle."),
		Example: exampleLines(
			i18n.T("60 % white into gold: a pastel gold"), "relmu mix gold white --amount 60",
			i18n.T("red and blue the way old CSS mixed them"), "relmu mix red blue --space srgb",
			i18n.T("keep the colourfulness through the middle"), "relmu mix red blue --space oklch"),
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			sp, err := color.ParseSpace(space)
			if err != nil {
				return usageErr("--space takes srgb, oklab or oklch, not %q.", space)
			}
			if amount < 0 || amount > 100 {
				return usageErr("--amount takes 0 to 100, not %v.", amount)
			}
			x, err := a.parse(args[0])
			if err != nil {
				return err
			}
			y, err := a.parse(args[1])
			if err != nil {
				return err
			}
			m, err := color.Mix(x, y, amount/100, sp)
			if err != nil {
				return err
			}
			a.log.Debug("mixed", "space", sp, "amount", amount, "result", m.String())
			return a.printColors([]string{"mix"}, []color.Color{m})
		},
	}
	cmd.Flags().Float64Var(&amount, "amount", 50, i18n.T("`percent` of the second colour, 0 to 100"))
	cmd.Flags().StringVar(&space, "space", string(color.SpaceOKLab), i18n.T("interpolation `space`: srgb, oklab or oklch"))
	return explains(common(cmd, "amount", "space"), "mix", "OKLCH", "sRGB")
}

func (a *app) scaleCmd() *cobra.Command {
	var on string
	var ratios []float64
	cmd := &cobra.Command{
		Use:   "scale <colour>",
		Short: i18n.T("Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background"),
		Long: i18n.T("Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background.") + "\n\n" +
			i18n.T("The ramp is nine shades of one colour, 100 the lightest and 900 the darkest, as design systems such as Tailwind name them; the hue stays, and chroma shrinks where a screen cannot show the shade. With --on, relmu finds instead the shade that reaches each contrast ratio on that background, for text that must stay readable."),
		Example: exampleLines(
			i18n.T("nine shades of orange"), "relmu scale orange",
			i18n.T("the blues readable on white at 3, 4.5 and 7 to 1"), "relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7",
			i18n.T("the default ratios on a dark background"), "relmu scale teal --on '#0c0e12'"),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := a.parse(args[0])
			if err != nil {
				return err
			}
			if on == "" {
				if len(ratios) > 0 {
					return usageErr("--ratio needs --on <background>.")
				}
				var names []string
				var cols []color.Color
				for _, s := range scale.Ramp(c) {
					names, cols = append(names, s.Name), append(cols, s.Color)
				}
				return a.printColors(names, cols)
			}
			for _, r := range ratios {
				if !(r >= 1) {
					return usageErr("--ratio takes 1 or more, not %v.", r)
				}
			}
			bg, err := a.parse(on)
			if err != nil {
				return err
			}
			if len(ratios) == 0 {
				ratios = []float64{3, 4.5, 7}
			}
			var names []string
			var cols []color.Color
			var unreached []string
			for _, r := range ratios {
				col, err := scale.ToContrast(c, bg, r)
				if err != nil {
					unreached = append(unreached, strconv.FormatFloat(r, 'f', -1, 64)+":1")
					continue
				}
				names = append(names, strconv.FormatFloat(r, 'f', -1, 64)+":1")
				cols = append(cols, col)
			}
			if len(cols) > 0 {
				if err := a.printColors(names, cols); err != nil {
					return err
				}
			}
			if len(unreached) > 0 {
				msg := i18n.Tf("no shade of %s reaches %s on %s", args[0], strings.Join(unreached, ", "), on)
				a.diagnose(labelError(), msg)
				return &exitError{code: exitBelowTier, err: errors.New(msg)}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&on, "on", "", i18n.T("`background` colour the steps must contrast with"))
	cmd.Flags().Float64SliceVar(&ratios, "ratio", nil, i18n.T("WCAG `ratio` a step must reach on --on (repeatable; default 3, 4.5, 7)"))
	return explains(common(cmd, "on", "ratio"), "lightness", "hue", "chroma", "contrast ratio")
}

func (a *app) gradientCmd() *cobra.Command {
	var steps int
	var space string
	cmd := &cobra.Command{
		Use:   "gradient <from> <to>",
		Short: i18n.T("Print evenly spaced stops between two colours"),
		Long: i18n.T("Print evenly spaced stops between two colours.") + "\n\n" +
			i18n.T("Both ends are included. --space picks the path: oklch (default) keeps the colourfulness by turning round the hue circle, oklab goes straight and may pass near grey, srgb blends the raw numbers as old CSS gradients did."),
		Example: exampleLines(
			i18n.T("five stops from black to gold"), "relmu gradient black gold --steps 5",
			i18n.T("a straight path, no turn round the hue circle"), "relmu gradient red cyan --space oklab",
			i18n.T("only the colours, one per line"), "relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet"),
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			sp, err := color.ParseSpace(space)
			if err != nil {
				return usageErr("--space takes srgb, oklab or oklch, not %q.", space)
			}
			x, err := a.parse(args[0])
			if err != nil {
				return err
			}
			y, err := a.parse(args[1])
			if err != nil {
				return err
			}
			cols, err := scale.Gradient(x, y, steps, sp)
			if err != nil {
				return usageErr("--steps takes 2 or more, not %d.", steps)
			}
			names := make([]string, len(cols))
			for i := range cols {
				names[i] = strconv.Itoa(i + 1)
			}
			return a.printColors(names, cols)
		},
	}
	cmd.Flags().IntVar(&steps, "steps", 5, i18n.T("number of stops, 2 or more"))
	cmd.Flags().StringVar(&space, "space", string(color.SpaceOKLCH), i18n.T("interpolation `space`: srgb, oklab or oklch"))
	return explains(common(cmd, "steps"), "OKLCH", "sRGB")
}

func (a *app) printColors(names []string, cols []color.Color) error {
	if a.structured() {
		out := make([]map[string]any, len(cols))
		for i, c := range cols {
			out[i] = notate(c)
			out[i]["name"] = names[i]
		}
		return a.printData(out)
	}
	rows := make([][]string, len(cols))
	for i, c := range cols {
		if a.quiet {
			fmt.Fprintln(a.stdout, c.String())
			continue
		}
		rows[i] = []string{names[i], a.swatch(c) + c.String(), c.Hex()}
		if a.tsv() {
			rows[i][1] = c.String()
		}
	}
	if !a.quiet {
		a.table(rows, labelled)
	}
	return nil
}
