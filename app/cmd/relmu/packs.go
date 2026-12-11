// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// packs finds every pack in the search roots; RELMU_NO_PACKS turns them all off.
func (a *app) packs() ([]pack.Pack, error) {
	if a.getenv("RELMU_NO_PACKS") != "" {
		a.log.Debug("packs off", "env", "RELMU_NO_PACKS")
		return nil, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	found, err := pack.Find(pack.Roots(a.getenv, wd), a.log)
	if err != nil {
		return nil, badInput(err)
	}
	return found, nil
}

func (a *app) packCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pack",
		Short: i18n.T("List and check the packs relmu finds"),
		Long: i18n.T("List and check the packs relmu finds.") + "\n\n" +
			i18n.T("A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.") + "\n\n" +
			i18n.T("A pack is a directory with a pack.yaml; its targets and rules subdirectories join build and convert, its names subdirectory adds named sets (*.tsv) to relmu name, and a palette in its palettes subdirectory builds as pack:<pack>/<palette>. Packs are searched in $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs and .relmu/packs of the nearest directory up holding .relmu; a name found twice is an error. RELMU_NO_PACKS=1 turns packs off."),
		Example: exampleLines(
			i18n.T("which packs relmu finds, and where"), "relmu pack list",
			i18n.T("load everything they hold, failing on the first broken file"), "relmu pack check"),
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				_, err := fmt.Fprint(a.stdout, a.helpText(cmd, true))
				return err
			}
			a.log.Debug("unknown command", "command", cmd.CommandPath(), "argument", args[0])
			if near := cmd.SuggestionsFor(args[0]); len(near) > 0 {
				return usageErr("%s has no command %q. Did you mean %s?\nRun %s --help to see every command.", cmd.CommandPath(), args[0], strings.Join(near, ", "), cmd.CommandPath())
			}
			return usageErr("%s has no command %q.\nRun %s --help to see every command.", cmd.CommandPath(), args[0], cmd.CommandPath())
		},
	}
	cmd.SuggestionsMinimumDistance = 2
	cmd.AddCommand(a.packListCmd(), a.packCheckCmd())
	return explains(cmd, "pack", "target", "rule pack", "named set", "palette")
}

func (a *app) packListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: i18n.T("List the packs relmu finds and where each comes from"),
		Example: exampleLines(
			i18n.T("every pack with its version, licence and contents"), "relmu pack list",
			i18n.T("the same as JSON, for scripts"), "relmu pack list --format json",
			i18n.T("pack names only"), "relmu pack list --quiet"),
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			found, err := a.packs()
			if err != nil {
				return err
			}
			return a.listPacks(found)
		},
	}
}

func (a *app) packCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: i18n.T("Load every target, rule pack and palette of every pack, failing on the first broken one"),
		Example: exampleLines(
			i18n.T("load every pack’s targets, rule packs, named sets and palettes"), "relmu pack check",
			i18n.T("log each file as it is read"), "relmu pack check --verbose"),
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			found, err := a.packs()
			if err != nil {
				return err
			}
			if err := a.checkPacks(found); err != nil {
				return err
			}
			return a.listPacks(found)
		},
	}
}

// listPacks prints each pack with its version, licence, contents and directory, or where relmu searched when there is none.
func (a *app) listPacks(found []pack.Pack) error {
	type listed struct {
		pack.Pack
		Contents map[string]int `json:"contents"`
	}
	out := make([]listed, 0, len(found))
	for _, p := range found {
		out = append(out, listed{p, p.Count()})
		a.log.Debug("pack listed", "pack", p.Name, "dir", p.Dir, "contents", out[len(out)-1].Contents)
	}
	switch {
	case a.structured():
		return a.printData(out)
	case len(out) == 0 && !a.quiet:
		wd, _ := os.Getwd()
		fmt.Fprintln(a.stdout, i18n.T("No packs found. relmu searches:"))
		for _, root := range pack.Roots(a.getenv, wd) {
			fmt.Fprintln(a.stdout, "  "+root)
		}
		fmt.Fprintln(a.stdout, i18n.T("To add one, make a directory with a pack.yaml in any of them; see relmu pack --help."))
		return nil
	}
	for _, p := range out {
		if a.quiet {
			fmt.Fprintln(a.stdout, p.Name)
			continue
		}
		counts := make([]string, 0, len(pack.Kinds))
		for _, k := range pack.Kinds {
			counts = append(counts, fmt.Sprintf("%s %d", k, p.Contents[k]))
		}
		fmt.Fprintf(a.stdout, "%s %s (%s)  %s\n  %s\n", p.Name, p.Version, p.Licence, strings.Join(counts, ", "), p.Dir)
	}
	return nil
}

// checkPacks loads every declared target, rule pack and named set, then parses and resolves every pack palette.
func (a *app) checkPacks(found []pack.Pack) error {
	if _, err := a.registry(""); err != nil {
		return err
	}
	if _, err := a.namedSets(); err != nil {
		return err
	}
	opt, err := a.engine("", "")
	if err != nil {
		return err
	}
	for _, p := range found {
		files, err := filepath.Glob(filepath.Join(p.Sub(pack.Palettes), "*.yaml"))
		if err != nil {
			return err
		}
		for _, f := range files {
			data, err := os.ReadFile(filepath.Clean(f))
			if err != nil {
				return err
			}
			pal, err := a.parsePalette(data, f)
			if err != nil {
				return badInput(err)
			}
			if _, err := palette.Resolve(pal, opt); err != nil {
				return badInput(fmt.Errorf("%s: %w", f, err))
			}
			a.log.Debug("pack palette checked", "pack", p.Name, "file", f)
		}
	}
	return nil
}
