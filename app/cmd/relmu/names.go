// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/names"
)

type nameMatch struct {
	Set     string  `json:"set,omitempty"`
	Variant string  `json:"variant,omitempty"`
	Name    string  `json:"name"`
	Color   string  `json:"color"`
	Hex     string  `json:"hex"`
	DeltaE  float64 `json:"deltaE00"`
	Licence string  `json:"licence,omitempty"`
}

func (a *app) nameCmd() *cobra.Command {
	var setIDs []string
	var palettePath, variantName, vocabPath string
	cmd := &cobra.Command{
		Use:   "name <colour>",
		Short: i18n.T("Name a colour: hue name, wheel step, nearest entry of each named set and of a palette"),
		Long: i18n.T("Name a colour: hue name, wheel step, nearest entry of each named set and of a palette.") + "\n\n" +
			i18n.T("Each name says how close it is, from the same to the eye (ΔE00 under 1, CIEDE2000) to far off; --format json gives the numbers. Named sets are the built-in ones (CSS, X11, xkcd, ISCC–NBS, Tailwind …), *.tsv files in $XDG_DATA_HOME/relmu/names and every pack’s names directory. With --palette, the nearest tag of each variant: which role of your palette the colour is closest to."),
		Example: exampleLines(
			i18n.T("hue name, wheel step and the nearest name of every set"), "relmu name '#eab308'",
			i18n.T("only the xkcd and CSS names"), "relmu name gold --set xkcd --set css",
			i18n.T("the nearest tag of a palette, dark variant only"), "relmu name '#e0a030' --palette ember.yaml --variant dark",
			i18n.T("against an example palette"), "relmu name '#3b82f6' --palette example:dusk",
			i18n.T("with your own vocabulary of tags"), "relmu name teal --palette ember.yaml --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if variantName != "" && palettePath == "" {
				return usageErr("--variant needs --palette.")
			}
			c, err := a.parse(args[0])
			if err != nil {
				return err
			}
			all, err := a.namedSets()
			if err != nil {
				return err
			}
			sets := all
			if len(setIDs) > 0 {
				sets = nil
				for _, id := range setIDs {
					s, ok := names.Find(all, id)
					if !ok {
						ids := make([]string, len(all))
						for i, s := range all {
							ids[i] = s.ID
						}
						return usageErr("--set takes a named set (%s), not %q.", strings.Join(ids, ", "), id)
					}
					sets = append(sets, s)
				}
			}
			opt, err := a.engine(vocabPath, "")
			if err != nil {
				return err
			}
			out := struct {
				Input   string      `json:"input"`
				Color   string      `json:"color"`
				Hue     string      `json:"hue"`
				Wheel   string      `json:"wheel"`
				Sets    []nameMatch `json:"sets"`
				Palette []nameMatch `json:"palette,omitempty"`
			}{Input: args[0], Color: c.String(), Hue: opt.Vocabulary.HueName(c), Wheel: opt.Vocabulary.WheelStep(c)}
			for _, s := range sets {
				m := s.Nearest(c)
				a.log.Debug("nearest name", "set", s.ID, "name", m.Name, "deltaE00", m.DeltaE)
				out.Sets = append(out.Sets, nameMatch{Set: s.ID, Name: m.Name, Color: m.Color.String(), Hex: m.Color.Hex(), DeltaE: round(m.DeltaE, 2), Licence: s.Licence})
			}
			if palettePath != "" {
				if out.Palette, err = a.nearestTags(c, palettePath, variantName, opt); err != nil {
					return err
				}
			}
			switch {
			case a.structured():
				return a.printData(out)
			case a.quiet:
				name := out.Hue
				if len(out.Sets) > 0 {
					closest := out.Sets[0]
					for _, m := range out.Sets[1:] {
						if m.DeltaE < closest.DeltaE {
							closest = m
						}
					}
					name = closest.Name
				}
				_, err := fmt.Fprintln(a.stdout, name)
				return err
			case a.format == formatMarkdown:
				hue := i18n.T("no hue: a grey")
				if out.Hue != "" {
					hue = i18n.Tf("hue %s, wheel step %s", out.Hue, out.Wheel)
				}
				titles := map[string]string{}
				for _, s := range sets {
					titles[s.ID] = s.Title
				}
				fmt.Fprintf(a.stdout, "# `%s`\n\n%s\n", args[0], hue)
				byCloseness := slices.Clone(out.Sets)
				slices.SortStableFunc(byCloseness, func(x, y nameMatch) int { return cmp.Compare(x.DeltaE, y.DeltaE) })
				fmt.Fprintln(a.stdout, "\n## "+i18n.T("Nearest names, closest first"))
				for _, m := range byCloseness {
					fmt.Fprintf(a.stdout, "\n- **%s** `%s`: %s, %s: %s", m.Name, m.Hex, closeness(m.DeltaE), m.Set, titles[m.Set])
				}
				if len(out.Palette) > 0 {
					fmt.Fprintln(a.stdout, "\n\n## "+i18n.T("Nearest tags of the palette"))
					for _, m := range out.Palette {
						fmt.Fprintf(a.stdout, "\n- **%s** `%s`: %s, %s", m.Name, m.Hex, closeness(m.DeltaE), i18n.Tf("variant %s", m.Variant))
					}
				}
				fmt.Fprintln(a.stdout)
				return nil
			}
			if a.tsv() {
				rows := [][]string{{"hue", out.Hue}, {"wheel", out.Wheel}}
				for _, m := range out.Sets {
					rows = append(rows, []string{"set", m.Set, m.Name, m.Hex, fmt.Sprintf("%.2f", m.DeltaE)})
				}
				for _, m := range out.Palette {
					rows = append(rows, []string{"palette", m.Variant, m.Name, m.Hex, fmt.Sprintf("%.2f", m.DeltaE)})
				}
				a.table(rows, labelled)
				return nil
			}
			hue := i18n.T("no hue: a grey")
			if out.Hue != "" {
				hue = i18n.Tf("hue %s, wheel step %s", out.Hue, out.Wheel)
			}
			fmt.Fprintln(a.stdout, a.swatch(c)+styleHeading.Render(args[0])+"  "+hue)
			titles := map[string]string{}
			for _, s := range sets {
				titles[s.ID] = s.Title
			}
			byCloseness := slices.Clone(out.Sets)
			slices.SortStableFunc(byCloseness, func(x, y nameMatch) int { return cmp.Compare(x.DeltaE, y.DeltaE) })
			rows := make([][]string, 0, len(byCloseness))
			for _, m := range byCloseness {
				rows = append(rows, []string{a.hexSwatch(m.Hex) + m.Name, closeness(m.DeltaE), m.Set + ": " + titles[m.Set]})
			}
			fmt.Fprintln(a.stdout, "\n"+styleHeading.Render(i18n.T("Nearest names, closest first")))
			a.table(rows, labelled)
			if len(out.Palette) > 0 {
				rows = rows[:0]
				for _, m := range out.Palette {
					rows = append(rows, []string{a.hexSwatch(m.Hex) + m.Name, closeness(m.DeltaE), i18n.Tf("variant %s", m.Variant)})
				}
				fmt.Fprintln(a.stdout, "\n"+styleHeading.Render(i18n.T("Nearest tags of the palette")))
				a.table(rows, labelled)
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&setIDs, "set", nil, i18n.T("only this named `set`; repeat for more"))
	cmd.Flags().StringVar(&palettePath, "palette", "", i18n.T("also the nearest tag of this palette `file`"))
	cmd.Flags().StringVar(&variantName, "variant", "", i18n.T("only this palette `variant`"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	return explains(withMarkdown(common(cmd, "set", "palette")), "hue", "hue wheel", "named set", "ΔE", "pack", "tag", "variant", "vocabulary")
}

// closeness says in words how far a ΔE00 distance is.
func closeness(d float64) string {
	switch {
	case d < 1:
		return i18n.T("the same to the eye")
	case d < 2:
		return i18n.T("almost the same")
	case d < 5:
		return i18n.T("close")
	case d < 10:
		return i18n.T("similar")
	}
	return i18n.T("far off")
}

// nearestTags resolves the palette and returns, per variant, the picked tag nearest c; tags sharing its colour join.
func (a *app) nearestTags(c color.Color, path, variant string, opt palette.Options) ([]nameMatch, error) {
	file, err := a.palettePath(path)
	if err != nil {
		return nil, err
	}
	data, origin, err := a.readInput(file)
	if err != nil {
		return nil, err
	}
	p, err := a.parsePalette(data, origin)
	if err != nil {
		return nil, badInput(err)
	}
	theme, err := palette.Resolve(p, opt)
	if err != nil {
		return nil, badInput(err)
	}
	var out []nameMatch
	for _, v := range theme.Variants {
		if variant != "" && v.Name != variant {
			continue
		}
		if err := v.PickAll(v.Tags()); err != nil {
			return nil, badInput(err)
		}
		var best nameMatch
		var tags []string
		for i, tag := range v.Picked() {
			got, _ := v.Get(tag)
			d := contrast.DeltaE00(c, got.Color)
			switch {
			case i == 0 || d < best.DeltaE:
				best, tags = nameMatch{Variant: v.Name, Color: got.Color.String(), Hex: got.Color.Hex(), DeltaE: d}, []string{tag}
			case d == best.DeltaE:
				tags = append(tags, tag)
			}
		}
		best.Name, best.DeltaE = strings.Join(tags, ", "), round(best.DeltaE, 2)
		a.log.Debug("nearest tag", "variant", v.Name, "tags", best.Name, "deltaE00", best.DeltaE)
		out = append(out, best)
	}
	if variant != "" && len(out) == 0 {
		return nil, usageErr("%s has no variant %q.", origin, variant)
	}
	return out, nil
}

// fileError keeps a file’s message but classifies it as a broken file, not the colour inside it.
type fileError struct{ error }

// namedSets returns the built-in sets, then those in $XDG_DATA_HOME/relmu/names and every pack’s names directory.
func (a *app) namedSets() ([]*names.Set, error) {
	found, err := a.packs()
	if err != nil {
		return nil, err
	}
	dirs := []string{filepath.Join(pack.DataHome(a.getenv), "relmu", pack.Names)}
	for _, p := range found {
		dirs = append(dirs, p.Sub(pack.Names))
	}
	from := map[string]string{}
	sets := slices.Clone(names.Builtin())
	for _, s := range sets {
		from[s.ID] = "built in"
	}
	for _, dir := range dirs {
		loaded, err := names.Load(dir)
		if err != nil {
			return nil, badInput(fileError{err})
		}
		for _, s := range loaded {
			where := filepath.Join(dir, s.ID+names.Ext)
			if prev, ok := from[s.ID]; ok {
				return nil, badInput(fmt.Errorf("named set %s is in %s and %s; rename one", s.ID, prev, where))
			}
			from[s.ID] = where
			a.log.Debug("named set loaded", "set", s.ID, "file", where, "entries", len(s.Entries))
			sets = append(sets, s)
		}
	}
	return sets, nil
}
