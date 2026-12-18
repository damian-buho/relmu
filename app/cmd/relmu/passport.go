// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/passport"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
)

// passport describes c against every named set and the embedded vocabulary.
func (a *app) passport(c color.Color) (passport.Passport, error) {
	sets, err := a.namedSets()
	if err != nil {
		return passport.Passport{}, err
	}
	vocab, err := vocabulary.Default()
	if err != nil {
		return passport.Passport{}, err
	}
	p := passport.For(c, passport.Options{Sets: sets, Vocabulary: vocab})
	a.log.Debug("passport", "colour", p.Color, "smallest", p.Gamut.Smallest, "sets", len(sets))
	return p, nil
}

// passportFacts are the labelled rows `relmu color` prints under the models.
func (a *app) passportFacts(p passport.Passport) [][]string {
	var leaves []string
	srgb := i18n.T("inside sRGB")
	for _, f := range p.Gamut.Spaces {
		if f.Inside {
			continue
		}
		leaves = append(leaves, fmt.Sprintf("%s ΔE %.4f", f.Space, f.DeltaE))
		if f.Space == color.SRGBSpace.Name {
			srgb = i18n.Tf("outside sRGB; CSS gamut mapping gives %s (%s), ΔE %.4f", f.Mapped, f.Hex, f.DeltaE)
		}
	}
	smallest := p.Gamut.Smallest
	if smallest == "" {
		smallest = i18n.T("none of the checked gamuts")
	}
	rows := [][]string{{i18n.T("gamut"), srgb}, {i18n.T("smallest gamut"), smallest}}
	if len(leaves) > 0 {
		rows = append(rows, []string{i18n.T("leaves"), strings.Join(leaves, ", ")})
	}
	rows = append(rows, []string{i18n.T("light"), lightText(p.Physical)})
	if t := p.Physical.CCT; t != nil {
		rows = append(rows, []string{i18n.T("temperature"), fmt.Sprintf("%.0f K, Duv %.4f", t.Kelvin, t.Duv)})
	}
	rows = append(rows,
		[]string{i18n.T("on black"), i18n.Tf("WCAG 2 %s, APCA %s", ratio(p.Perception.OnBlack.WCAG), lc(p.Perception.OnBlack.APCA))},
		[]string{i18n.T("on white"), i18n.Tf("WCAG 2 %s, APCA %s", ratio(p.Perception.OnWhite.WCAG), lc(p.Perception.OnWhite.APCA))})
	seen := make([]string, 0, len(contrast.Deficiencies))
	for _, d := range contrast.Deficiencies {
		seen = append(seen, d+" "+a.hexSwatch(p.Perception.Vision[d])+p.Perception.Vision[d])
	}
	rows = append(rows, []string{i18n.T("colour vision"), strings.Join(seen, ", ")})
	if p.Names.Hue != "" {
		rows = append(rows, []string{i18n.T("hue name"), p.Names.Hue + ", " + p.Names.Wheel})
	}
	if len(p.Names.Nearest) > 0 {
		best := p.Names.Nearest[0]
		for _, m := range p.Names.Nearest[1:] {
			if m.DeltaE00 < best.DeltaE00 {
				best = m
			}
		}
		rows = append(rows, []string{i18n.T("nearest name"), i18n.Tf("%s (%s), %s", best.Name, best.Set, closeness(best.DeltaE00))})
	}
	return rows
}

// lightText says where the colour sits as light: real or not, its wavelength, and Pointer’s surface gamut.
func lightText(ph passport.Physical) string {
	var parts []string
	switch w := ph.Wavelength; {
	case w == nil:
		parts = append(parts, i18n.T("no single wavelength (achromatic)"))
	case w.Complementary:
		parts = append(parts, i18n.Tf("no single wavelength; complementary %.1f nm, purity %.2f", w.NM, w.Purity))
	default:
		parts = append(parts, i18n.Tf("dominant %.1f nm (%.2f THz, %.3f eV), purity %.2f", w.NM, w.THz, w.EV, w.Purity))
	}
	switch {
	case !ph.Real:
		parts = append(parts, i18n.T("outside the spectral locus, no real light"))
	case !ph.Pointer:
		parts = append(parts, i18n.T("brighter or purer than any real surface (Pointer)"))
	}
	return strings.Join(parts, "; ")
}

func (a *app) inspectCmd() *cobra.Command {
	var vocabPath, rulesDir string
	cmd := &cobra.Command{
		Use:   "inspect <palette.yaml>",
		Short: i18n.T("Describe every colour of a palette and sum up each variant"),
		Long: i18n.T("Describe every colour of a palette and sum up each variant.") + "\n\n" +
			i18n.T("Each declared colour gets its passport, the facts relmu color prints (in full with --format json). Each variant then shows the widest gamut its tags need, its two closest hue names and whether its status tags (error, warning, success) stay apart under colour-vision simulation."),
		Example: exampleLines(
			i18n.T("every colour’s passport and a summary per variant"), "relmu inspect ember.yaml",
			i18n.T("an example palette, no file needed"), "relmu inspect example:meadow",
			i18n.T("the full passports as JSON"), "relmu inspect ember.yaml --format json",
			i18n.T("with your own rule packs and vocabulary"), "relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			file, err := a.palettePath(args[0])
			if err != nil {
				return err
			}
			data, origin, err := a.readInput(file)
			if err != nil {
				return err
			}
			p, err := a.parsePalette(data, origin)
			if err != nil {
				return badInput(err)
			}
			opt, err := a.engine(vocabPath, rulesDir)
			if err != nil {
				return err
			}
			theme, err := palette.Resolve(p, opt)
			if err != nil {
				return badInput(err)
			}
			for _, v := range theme.Variants {
				if err := v.PickAll(v.Tags()); err != nil {
					return badInput(err)
				}
			}
			report, err := theme.Report()
			if err != nil {
				return err
			}
			type named struct {
				Name string `json:"name"`
				passport.Passport
			}
			type closest struct {
				A      string  `json:"a"`
				B      string  `json:"b"`
				DeltaE float64 `json:"deltaE"`
			}
			type summary struct {
				Name          string   `json:"name"`
				WidestGamut   string   `json:"widestGamut"`
				ClosestHues   *closest `json:"closestHues,omitempty"`
				VisionPairs   int      `json:"visionPairs"`
				VisionFailing int      `json:"visionFailing"`
			}
			out := struct {
				Colors   []named   `json:"colors"`
				Variants []summary `json:"variants"`
			}{}
			for _, e := range p.Colors {
				c, err := a.parse(e.Value)
				if err != nil {
					return err
				}
				pp, err := a.passport(c)
				if err != nil {
					return err
				}
				out.Colors = append(out.Colors, named{e.Key, pp})
			}
			for i, v := range theme.Variants {
				vr := report.Variants[i]
				s := summary{Name: v.Name, WidestGamut: widestGamut(v)}
				if len(vr.Closest) > 0 {
					s.ClosestHues = &closest{vr.Closest[0].A, vr.Closest[0].B, round(vr.Closest[0].DeltaE, 4)}
				}
				for _, vp := range vr.StatusColors {
					s.VisionPairs++
					if !vp.Pass {
						s.VisionFailing++
					}
				}
				a.log.Debug("variant inspected", "variant", v.Name, "widest", s.WidestGamut, "visionFailing", s.VisionFailing)
				out.Variants = append(out.Variants, s)
			}
			if a.structured() {
				return a.printData(out)
			}
			type colourRow struct{ name, hex, shown, smallest, best string }
			var colours []colourRow
			for _, c := range out.Colors {
				best := ""
				if len(c.Names.Nearest) > 0 {
					m := c.Names.Nearest[0]
					for _, n := range c.Names.Nearest[1:] {
						if n.DeltaE00 < m.DeltaE00 {
							m = n
						}
					}
					best = i18n.Tf("looks like %s (%s)", m.Name, m.Set)
				}
				smallest := i18n.Tf("fits %s", gamutTitle(c.Gamut.Smallest))
				if c.Gamut.Smallest == "" {
					smallest = i18n.T("fits none of the checked gamuts")
				}
				colours = append(colours, colourRow{c.Name, c.Hex, c.Perception.Shown, smallest, best})
			}
			type variantRow struct{ name, widest, hues, vision string }
			var variants []variantRow
			for _, s := range out.Variants {
				hues := i18n.T("No generated hues.")
				if s.ClosestHues != nil {
					hues = i18n.Tf("%s and %s are the most alike (ΔE %.4f).", s.ClosestHues.A, s.ClosestHues.B, s.ClosestHues.DeltaE)
				}
				vision := i18n.T("Status colours stay apart in every kind of colour blindness.")
				if s.VisionFailing > 0 {
					vision = i18n.Tf("%d of %d pairs of status colours look alike in some kind of colour blindness.", s.VisionFailing, s.VisionPairs)
				}
				variants = append(variants, variantRow{s.Name, i18n.Tf("Every colour fits %s.", gamutTitle(s.WidestGamut)), hues, vision})
			}
			if a.format == formatMarkdown {
				fmt.Fprintf(a.stdout, "# %s\n\n", i18n.Tf("%s colours", theme.Name))
				for _, c := range colours {
					line := fmt.Sprintf("- **%s** `%s`: %s", c.name, c.hex, c.smallest)
					if c.best != "" {
						line += ", " + c.best
					}
					fmt.Fprintln(a.stdout, line)
				}
				fmt.Fprintln(a.stdout, "\n## "+i18n.T("Variants"))
				for _, s := range variants {
					fmt.Fprintf(a.stdout, "\n- **%s**: %s %s %s\n", s.name, s.widest, s.hues, s.vision)
				}
				return nil
			}
			if !a.quiet {
				fmt.Fprintln(a.stdout, styleHeading.Render(i18n.Tf("%s colours", theme.Name)))
			}
			var rows [][]string
			for _, c := range colours {
				rows = append(rows, []string{c.name, a.hexSwatch(c.shown) + c.hex, c.smallest, c.best})
			}
			a.table(rows, labelled)
			rows = nil
			for _, s := range variants {
				rows = append(rows, []string{s.name, s.widest + " " + s.hues + " " + s.vision})
			}
			if !a.quiet {
				fmt.Fprintln(a.stdout, styleHeading.Render(i18n.T("Variants")))
			}
			a.table(rows, labelled)
			return nil
		},
	}
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	return explains(withMarkdown(cmd), "gamut", "hue", "tag", "variant", "colour-vision deficiency", "rule pack", "vocabulary")
}

// gamutTitle is a gamut’s usual name: sRGB, Display P3 …
func gamutTitle(name string) string {
	switch name {
	case "srgb":
		return "sRGB"
	case "display-p3":
		return "Display P3"
	case "dci-p3":
		return "DCI-P3"
	case "a98-rgb":
		return "Adobe RGB (1998)"
	case "prophoto-rgb":
		return "ProPhoto RGB"
	case "rec2020":
		return "Rec. 2020"
	case "acescg":
		return "ACEScg"
	}
	return name
}

// widestGamut is the widest of the checked gamuts any picked tag of v needs, by xy area.
func widestGamut(v *palette.Variant) string {
	widest := -1
	for _, tag := range v.Picked() {
		got, _ := v.Get(tag)
		s := gamut.Smallest(got.Color)
		if s == nil {
			return i18n.T("more than any checked gamut")
		}
		widest = max(widest, slices.Index(gamut.Spaces, s))
	}
	if widest < 0 {
		return color.SRGBSpace.Name
	}
	return gamut.Spaces[widest].Name
}
