// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
)

func (a *app) fixCmd() *cobra.Command {
	var from, to, outDir, vocabPath, rulesDir, targetsDir string
	var options map[string]string
	var force, dryRun, checkOnly bool
	cmd := &cobra.Command{
		Use:   "fix <theme-file>",
		Short: i18n.T("Make an app’s theme meet every contrast tier, in its own format"),
		Long: i18n.T("Make an app’s theme meet every contrast tier, in its own format.") + "\n\n" +
			i18n.T("For a theme you did not make, such as one downloaded for your terminal, whose text is hard to read on its background.") + "\n\n" +
			i18n.T("Imports the file as convert does, moves each colour below its tier to the nearest lightness that passes (chroma and hue stay), prints every move to stderr and writes the theme back in its own format, or in --to. One output file goes to stdout, several need --output. --format json or yaml prints the report instead: on stderr beside the theme, or on stdout when --output writes the theme to files. Exits 4 and writes nothing when a tag or a text on its background cannot reach its tier. Use - with --from to read stdin.") + "\n\n" +
			i18n.T("--dry-run writes nothing and says which colours would move and which tags of the written file would stay below their tier; --check also exits 4 when anything would move, for CI."),
		Example: exampleLines(
			i18n.T("make a Konsole scheme readable, same format"), "relmu fix ember-dark.colorscheme > ember-fixed.colorscheme",
			i18n.T("fix it and write a kitty theme"), "relmu fix ember-dark.colorscheme --to kitty",
			i18n.T("from a pipe, naming the input format"), "relmu fix --from konsole - < ember-dark.colorscheme",
			i18n.T("say which colours would move, write nothing"), "relmu fix ember-dark.colorscheme --dry-run",
			i18n.T("fail when the theme needs a fix, for CI"), "relmu fix ember-dark.colorscheme --check",
			i18n.T("into a directory, replacing files from an earlier run"), "relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force",
			i18n.T("with your own targets, rule packs and vocabulary"), "relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := a.registry(targetsDir)
			if err != nil {
				return err
			}
			if to == relmuFormat {
				return usageErr("fix writes app formats; relmu build checks a relmu palette.")
			}
			writable := func(name string) error {
				if _, err := reg.Exporter(name); err != nil && to == "" {
					return usageErr("relmu reads %s but does not write it; name a format with --to.", name)
				}
				return nil
			}
			if _, known := reg.Importer(from); known == nil {
				if err := writable(from); err != nil {
					return err
				}
			}
			source, p, origin, err := a.importFile(reg, args[0], from, vocabPath)
			if err != nil {
				return err
			}
			if source == relmuFormat {
				return usageErr("fix writes app formats; relmu build checks a relmu palette.")
			}
			if err := writable(source); err != nil {
				return err
			}
			if to == "" {
				to = source
			}
			var theme *palette.Theme
			var files map[string][]byte
			err = a.work(cmd.Context(), i18n.Tf("fixing %s…", origin), func() error {
				opt, err := a.engine(vocabPath, rulesDir)
				if err != nil {
					return err
				}
				if theme, err = palette.Resolve(p, opt); err != nil {
					return badInput(fmt.Errorf("%s: %w", origin, err))
				}
				if err := theme.PickAll(); err != nil {
					return err
				}
				files, err = a.convertTo(reg, to, "", options, p, theme)
				return err
			})
			if err != nil {
				return a.belowTierReason(err)
			}
			check, err := a.checkWritten(reg, to, files, vocabPath, rulesDir)
			if err != nil {
				return err
			}
			for _, v := range theme.Variants {
				v.Adjustments = slices.DeleteFunc(v.Adjustments, func(n palette.Adjustment) bool {
					return n.From.Hex() == n.To.Hex() || (check != nil && !check.held[n.Tag])
				})
			}
			var moved []palette.Adjustment
			seen := map[string]bool{}
			for _, v := range theme.Variants {
				for _, n := range v.Adjustments {
					key := v.Name + "\x00" + n.Tag
					if seen[key] {
						continue
					}
					seen[key] = true
					n.Tag = v.Name + ": " + n.Tag
					moved = append(moved, n)
				}
			}
			report, err := theme.Report()
			if err != nil {
				return err
			}
			a.log.Debug("fixed", "input", origin, "from", source, "to", to, "files", len(files), "failures", report.Failures)
			switch {
			case a.quiet:
			case a.structured():
				w := a.stderr
				if !toStdout(outDir) {
					w = a.stdout
				}
				if err := a.encode(w, report); err != nil {
					return err
				}
			default:
				for _, n := range moved {
					fmt.Fprintln(a.stderr, n)
				}
				if dryRun || checkOnly {
					fmt.Fprintln(a.stderr, i18n.Tf("Colours that would move to meet their tier: %d.", len(moved)))
				} else {
					fmt.Fprintln(a.stderr, i18n.Tf("Colours moved to meet their tier: %d.", len(moved)))
				}
			}
			if report.Failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or texts on their background stay below their tier.", origin, report.Failures))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			if check != nil && check.failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or texts on their background stay below their tier in the written file: %s.", origin, check.failures, joinAnd(check.names)))
				fmt.Fprintln(a.stderr, i18n.T("Nothing was written; edit the palette or name another format with --to."))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", check.failures)}
			}
			if dryRun || checkOnly {
				if checkOnly && len(moved) > 0 {
					fmt.Fprintln(a.stderr, i18n.T("Nothing was written; run relmu fix without --check to write the moves."))
					return &exitError{code: exitBelowTier, err: fmt.Errorf("%d colours would move", len(moved))}
				}
				return nil
			}
			return a.writeConverted(files, outDir, force)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", i18n.T("input `format` (default: the one claiming the file suffix)"))
	cmd.Flags().Var(&onceString{value: &to}, "to", i18n.T("output `format` (default: the input format)"))
	cmd.Flags().StringToStringVar(&options, "option", nil, i18n.T("format option as `key=value`, such as prefix=ember for css (repeatable)"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("say which colours would move and which tags would stay below their tier, without writing"))
	cmd.Flags().BoolVar(&checkOnly, "check", false, i18n.T("like --dry-run, but exit 4 when any colour would move"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&targetsDir, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	return explains(common(cmd, "from", "to", "output", "dry-run", "check"), "tier", "tag", "text on background", "lightness", "chroma", "hue", "target", "rule pack", "vocabulary")
}

// written is what a rendered file set holds and which of its tiers it misses.
type written struct {
	held     map[string]bool
	failures int
	names    []string
}

// checkWritten reads rendered files back through their format’s importer and judges only the tags,
// pairs and status colours the file itself holds: a fallback the format never writes is the theme’s,
// not the file’s. It returns nil when relmu cannot read the format back.
func (a *app) checkWritten(reg *format.Registry, to string, files map[string][]byte, vocabPath, rulesDir string) (*written, error) {
	im, _ := reg.Importer(to)
	if im == nil {
		return nil, nil
	}
	opt, err := a.engine(vocabPath, rulesDir)
	if err != nil {
		return nil, err
	}
	opt.Faithful = true
	w := &written{held: map[string]bool{}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		p, err := im.Import(files[name])
		if err != nil {
			return nil, badInput(fmt.Errorf("%s: %w", name, err))
		}
		fileHeld := map[string]bool{}
		heldTags(fileHeld, p)
		maps.Copy(w.held, fileHeld)
		th, err := palette.Resolve(p, opt)
		if err != nil {
			return nil, badInput(fmt.Errorf("%s: %w", name, err))
		}
		if err := th.PickAll(); err != nil {
			return nil, err
		}
		r, err := th.Report()
		if err != nil {
			return nil, err
		}
		names := missed(fileHeld, r)
		w.failures += len(names)
		w.names = append(w.names, names...)
	}
	slices.Sort(w.names)
	w.names = slices.Compact(w.names)
	return w, nil
}

// missed lists the failing tags, pairs and status colours that a tag the file holds takes part in.
func missed(held map[string]bool, r *palette.Report) []string {
	var names []string
	for _, vr := range r.Variants {
		for _, tag := range vr.Tags {
			if tag.Pass != nil && !*tag.Pass && tag.Tier != "" && held[tag.Tag] {
				names = append(names, tag.Tag)
			}
		}
		for _, pair := range vr.TextOnBackground {
			if !pair.Pass && (held[pair.FG] || held[pair.BG]) {
				names = append(names, pair.FG+" on "+pair.BG)
			}
		}
		for _, vp := range vr.StatusColors {
			if vp.Hard && !vp.Pass && held[vp.A] && held[vp.B] {
				names = append(names, vp.A+" and "+vp.B)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// heldTags adds every tag a palette’s variant colours name or serve, the tags its file actually holds.
func heldTags(into map[string]bool, p *palette.Palette) {
	for _, e := range p.Colors {
		into[e.Key] = true
	}
	for _, v := range p.Variants {
		for _, e := range v.Value.Colors {
			into[e.Key] = true
			for _, tag := range e.Value.Serves {
				into[tag] = true
			}
		}
	}
}
