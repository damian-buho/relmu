// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
	"kiota.ch/damian-buho/relmu/internal/i18n"
	"kiota.ch/damian-buho/relmu/scale"
)

// notation is one colour in every notation relmu writes.
type notation struct {
	OKLCH  string `json:"oklch"`
	OKLab  string `json:"oklab"`
	Hex    string `json:"hex"`
	RGB    string `json:"rgb"`
	HSL    string `json:"hsl"`
	InSRGB bool   `json:"inSRGB"`
}

func notate(c color.Color) notation {
	return notation{OKLCH: c.String(), OKLab: c.OKLabString(), Hex: c.Hex(), RGB: c.RGBString(), HSL: c.HSLString(), InSRGB: gamut.InSRGB(c, gamut.Eps)}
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
	return &cobra.Command{
		Use:     "color <colour>",
		Aliases: []string{colourGroup},
		Short:   i18n.T("Show a colour in every notation, its gamut and its contrast on black and white"),
		Example: "  relmu color '#eab308'\n  relmu color 'oklch(70% 0.3 150)' --json",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := a.parse(args[0])
			if err != nil {
				return err
			}
			out := struct {
				Input string `json:"input"`
				notation
				Mapped  *notation `json:"mapped,omitempty"`
				DeltaE  float64   `json:"mappedDeltaE,omitempty"`
				OnBlack measure   `json:"onBlack"`
				OnWhite measure   `json:"onWhite"`
			}{Input: args[0], notation: notate(c)}
			shown := c
			if !out.InSRGB {
				m := gamut.MapCSS(c)
				mn := notate(m)
				out.Mapped, out.DeltaE, shown = &mn, round(gamut.DeltaEOK(c, m), 4), m
				a.log.Debug("mapped into sRGB", "from", c.String(), "to", m.String(), "deltaE", out.DeltaE)
			}
			black, white := color.OKLCH(0, 0, 0), color.OKLCH(1, 0, 0)
			out.OnBlack, out.OnWhite = measured(shown, black), measured(shown, white)
			if a.json {
				return a.printJSON(out)
			}
			if a.quiet {
				_, err := fmt.Fprintln(a.stdout, out.OKLCH)
				return err
			}
			gamutText := i18n.T("inside sRGB")
			if out.Mapped != nil {
				gamutText = i18n.Tf("outside sRGB; CSS gamut mapping gives %s (%s), ΔE %.4f", out.Mapped.OKLCH, out.Mapped.Hex, out.DeltaE)
			}
			if !a.plain {
				fmt.Fprintln(a.stdout, a.swatch(shown)+styleHeading.Render(args[0]))
			}
			a.table([][]string{
				{"oklch", out.OKLCH},
				{"oklab", out.OKLab},
				{"hex", out.Hex},
				{"rgb", out.RGB},
				{"hsl", out.HSL},
				{i18n.T("gamut"), gamutText},
				{i18n.T("on black"), i18n.Tf("WCAG %.2f:1, APCA Lc %.1f", out.OnBlack.WCAG, out.OnBlack.APCA)},
				{i18n.T("on white"), i18n.Tf("WCAG %.2f:1, APCA Lc %.1f", out.OnWhite.WCAG, out.OnWhite.APCA)},
			}, labelled)
			return nil
		},
	}
}

func (a *app) contrastCmd() *cobra.Command {
	var tierName string
	cmd := &cobra.Command{
		Use:     "contrast <foreground> <background>",
		Short:   i18n.T("Measure WCAG 2 and APCA contrast of a colour on a background"),
		Long:    i18n.T("Measure WCAG 2 and APCA contrast of a colour on a background.") + "\n\n" + i18n.T("Tiers (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30. With --tier, a pair below it exits 4."),
		Example: "  relmu contrast '#7a5c21' '#fcf9f0'\n  relmu contrast gold black --tier body",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			var want *contrast.Tier
			if tierName != "" {
				t, err := contrast.TierByName(tierName)
				if err != nil {
					return usageErr("--tier takes body, text, dim or legible, not %q.", tierName)
				}
				want = &t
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
			best, ok := contrast.Strictest(fg, bg)
			out := struct {
				Foreground string  `json:"foreground"`
				Background string  `json:"background"`
				WCAG       float64 `json:"wcag"`
				APCA       float64 `json:"apca"`
				Strictest  string  `json:"strictest"`
				Required   string  `json:"required,omitempty"`
				Pass       *bool   `json:"pass,omitempty"`
			}{Foreground: fg.String(), Background: bg.String(), WCAG: m.WCAG, APCA: m.APCA}
			if ok {
				out.Strictest = best.Name
			}
			pass := true
			if want != nil {
				pass = want.Passes(fg, bg)
				out.Required, out.Pass = want.Name, &pass
			}
			a.log.Debug("contrast", "wcag", out.WCAG, "apca", out.APCA, "strictest", out.Strictest, "required", out.Required, "pass", pass)
			switch {
			case a.json:
				if err := a.printJSON(out); err != nil {
					return err
				}
			case a.quiet:
				fmt.Fprintf(a.stdout, "%.2f %.1f\n", out.WCAG, out.APCA)
			default:
				if !a.plain {
					fmt.Fprintln(a.stdout, a.swatch(fg)+styleHeading.Render(out.Foreground)+" "+i18n.T("on")+" "+a.swatch(bg)+styleHeading.Render(out.Background))
				}
				verdict := i18n.T("no tier")
				if ok {
					verdict = i18n.Tf("%s and every looser tier", out.Strictest)
				}
				rows := [][]string{
					{i18n.T("WCAG 2 ratio"), fmt.Sprintf("%.2f:1", out.WCAG)},
					{i18n.T("APCA Lc"), fmt.Sprintf("%.1f", out.APCA)},
					{i18n.T("passes"), verdict},
				}
				if want != nil && !pass {
					rows = append(rows, []string{i18n.T("FAILS"), i18n.Tf("%s (needs WCAG %v and Lc %v)", want.Name, want.WCAG, want.APCA)})
				}
				a.table(rows, func(row, col int) lipgloss.Style {
					if row == 3 && col == 0 {
						return styleFail
					}
					return labelled(row, col)
				})
			}
			if !pass {
				return &exitError{code: exitBelowTier, err: fmt.Errorf("below tier %s", want.Name)}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&tierName, "tier", "", i18n.T("exit 4 unless the pair reaches this `tier`: body, text, dim or legible"))
	return common(cmd, "tier")
}

func (a *app) mixCmd() *cobra.Command {
	var amount float64
	var space string
	cmd := &cobra.Command{
		Use:     "mix <colour> <colour>",
		Short:   i18n.T("Mix two colours like CSS color-mix()"),
		Example: "  relmu mix gold white --amount 60\n  relmu mix red blue --space srgb",
		Args:    cobra.ExactArgs(2),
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
	return common(cmd, "amount", "space")
}

func (a *app) scaleCmd() *cobra.Command {
	var on string
	var ratios []float64
	cmd := &cobra.Command{
		Use:     "scale <colour>",
		Short:   i18n.T("Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background"),
		Example: "  relmu scale orange\n  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7",
		Args:    cobra.ExactArgs(1),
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
			bg, err := a.parse(on)
			if err != nil {
				return err
			}
			if len(ratios) == 0 {
				ratios = []float64{3, 4.5, 7}
			}
			cols, err := scale.ContrastRamp(c, bg, ratios)
			if err != nil {
				return &exitError{code: exitBelowTier, err: err}
			}
			names := make([]string, len(ratios))
			for i, r := range ratios {
				names[i] = strconv.FormatFloat(r, 'f', -1, 64) + ":1"
			}
			return a.printColors(names, cols)
		},
	}
	cmd.Flags().StringVar(&on, "on", "", i18n.T("`background` colour the steps must contrast with"))
	cmd.Flags().Float64SliceVar(&ratios, "ratio", nil, i18n.T("WCAG `ratio` a step must reach on --on (repeatable; default 3, 4.5, 7)"))
	return common(cmd, "on", "ratio")
}

func (a *app) gradientCmd() *cobra.Command {
	var steps int
	var space string
	cmd := &cobra.Command{
		Use:     "gradient <from> <to>",
		Short:   i18n.T("Print evenly spaced stops between two colours"),
		Example: "  relmu gradient black gold --steps 5",
		Args:    cobra.ExactArgs(2),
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
	return common(cmd, "steps")
}

func (a *app) printColors(names []string, cols []color.Color) error {
	if a.json {
		type row struct {
			Name string `json:"name"`
			notation
		}
		out := make([]row, len(cols))
		for i, c := range cols {
			out[i] = row{Name: names[i], notation: notate(c)}
		}
		return a.printJSON(out)
	}
	rows := make([][]string, len(cols))
	for i, c := range cols {
		if a.quiet {
			fmt.Fprintln(a.stdout, c.String())
			continue
		}
		rows[i] = []string{names[i], a.swatch(c) + c.String(), c.Hex()}
		if a.plain {
			rows[i][1] = c.String()
		}
	}
	if !a.quiet {
		a.table(rows, labelled)
	}
	return nil
}
