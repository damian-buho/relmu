// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
)

func (a *app) fixCmd() *cobra.Command {
	var from, to, outDir, vocabPath, rulesDir, targetsDir string
	var options map[string]string
	var force bool
	cmd := &cobra.Command{
		Use:   "fix <theme-file>",
		Short: i18n.T("Make an app’s theme meet every contrast tier, in its own format"),
		Long: i18n.T("Make an app’s theme meet every contrast tier, in its own format.") + "\n\n" +
			i18n.T("For a theme you did not make, such as one downloaded for your terminal, whose text is hard to read on its background.") + "\n\n" +
			i18n.T("Imports the file as convert does, moves each colour below its tier to the nearest lightness that passes (chroma and hue stay), prints every move to stderr and writes the theme back in its own format, or in --to. One output file goes to stdout, several need --output. Exits 4 and writes nothing when a tag or pair cannot reach its tier. Use - with --from to read stdin."),
		Example: exampleLines(
			i18n.T("make a Konsole scheme readable, same format"), "relmu fix ember-dark.colorscheme > ember-fixed.colorscheme",
			i18n.T("fix it and write a kitty theme"), "relmu fix ember-dark.colorscheme --to kitty",
			i18n.T("from a pipe, naming the input format"), "relmu fix --from konsole - < ember-dark.colorscheme",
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
			var moved []palette.Nudge
			err = a.work(cmd.Context(), i18n.Tf("fixing %s…", origin), func() error {
				opt, err := a.engine(vocabPath, rulesDir)
				if err != nil {
					return err
				}
				if theme, err = palette.Resolve(p, opt); err != nil {
					return badInput(fmt.Errorf("%s: %w", origin, err))
				}
				if files, err = a.convertTo(reg, to, "", options, p, theme); err != nil {
					return err
				}
				for _, v := range theme.Variants {
					seen := map[string]bool{}
					for _, n := range v.Nudges {
						if _, ok := v.Get(n.Tag); ok && !seen[n.Tag] {
							seen[n.Tag] = true
							n.Tag = v.Name + ": " + n.Tag
							moved = append(moved, n)
						}
					}
				}
				return theme.PickAll()
			})
			if err != nil {
				return err
			}
			report, err := theme.Report()
			if err != nil {
				return err
			}
			a.log.Debug("fixed", "input", origin, "from", source, "to", to, "files", len(files), "failures", report.Failures)
			switch {
			case a.quiet:
			case a.json:
				enc := json.NewEncoder(a.stderr)
				enc.SetIndent("", "  ")
				if err := enc.Encode(report); err != nil {
					return err
				}
			default:
				for _, n := range moved {
					fmt.Fprintln(a.stderr, n)
				}
				fmt.Fprintln(a.stderr, i18n.Tf("Colours moved to meet their tier: %d.", len(moved)))
			}
			if report.Failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or pairs stay below their tier.", origin, report.Failures))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			return a.writeConverted(files, outDir, force)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", i18n.T("input `format` (default: the one claiming the file suffix)"))
	cmd.Flags().StringVar(&to, "to", "", i18n.T("output `format` (default: the input format)"))
	cmd.Flags().StringToStringVar(&options, "option", nil, i18n.T("format option as `key=value`, such as prefix=ember for css (repeatable)"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&targetsDir, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	return explains(common(cmd, "from", "to", "output"), "tier", "tag", "pair", "lightness", "chroma", "hue", "target", "rule pack", "vocabulary")
}
