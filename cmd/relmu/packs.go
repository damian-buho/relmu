// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/internal/i18n"
	"kiota.ch/damian-buho/relmu/pack"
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

func (a *app) packsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "packs",
		Short: i18n.T("List the packs relmu finds and where each comes from"),
		Long: i18n.T("List the packs relmu finds and where each comes from.") + "\n\n" +
			i18n.T("A pack is a directory with a pack.yaml; its targets, rules, names and palettes subdirectories join build and convert. Packs are searched in $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs and .relmu/packs in the current directory; a name found twice is an error. RELMU_NO_PACKS=1 turns packs off."),
		Example: "  relmu packs\n  relmu packs --json",
		Args:    cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			found, err := a.packs()
			if err != nil {
				return err
			}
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
			case a.json:
				return a.printJSON(out)
			case len(out) == 0 && !a.quiet:
				fmt.Fprintln(a.stderr, i18n.T("No packs found."))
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
		},
	}
}
