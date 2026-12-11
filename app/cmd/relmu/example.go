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
	"kiota.ch/damian-buho/relmu/app/palette/examples"
)

func (a *app) exampleCmd() *cobra.Command {
	return explains(&cobra.Command{
		Use:   "example [name]",
		Short: i18n.T("List the example palettes relmu ships, or print one to start your own from"),
		Long: i18n.T("List the example palettes relmu ships, or print one to start your own from.") + "\n\n" +
			i18n.T("Every palette command takes example:<name> wherever it takes a palette file, so the examples work with no file at hand. Dusk explains every key of the palette format in a comment; Beacon shows a high-contrast variant with raised floors."),
		Example: exampleLines(
			i18n.T("list the examples with their descriptions"), "relmu example",
			i18n.T("copy one to edit as your own palette"), "relmu example dusk > my-palette.yaml",
			i18n.T("check an example without saving it"), "relmu build example:beacon",
			i18n.T("names only, one per line"), "relmu example --quiet"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 1 {
				if !slices.Contains(examples.Names(), args[0]) {
					return usageErr("relmu has no example palette %q. Examples: %s.", args[0], strings.Join(examples.Names(), ", "))
				}
				data, err := examples.Read(args[0])
				a.log.Debug("example", "name", args[0], "bytes", len(data), "error", err)
				if err != nil {
					return err
				}
				_, err = a.rawOut.Write(examples.Unlicensed(data))
				return err
			}
			type listed struct {
				Name        string `json:"name"`
				Ref         string `json:"ref"`
				Description string `json:"description"`
			}
			var out []listed
			for _, n := range examples.Names() {
				data, _ := examples.Read(n)
				p, err := palette.Parse(data, examples.Scheme+n)
				if err != nil {
					return err
				}
				a.log.Debug("example listed", "name", n, "variants", len(p.Variants))
				out = append(out, listed{Name: n, Ref: examples.Scheme + n, Description: p.Description})
			}
			if a.structured() {
				return a.printData(out)
			}
			rows := make([][]string, len(out))
			for i, e := range out {
				rows[i] = []string{e.Name, e.Description}
				if a.quiet {
					rows[i] = rows[i][:1]
				}
			}
			a.table(rows, labelled)
			if !a.quiet && !a.tsv() {
				fmt.Fprintln(a.stdout, "\n"+i18n.T("Print one with relmu example <name>; build one with relmu build example:<name>."))
				if hint := a.useHint(examples.Scheme+"dusk", i18n.T("Put one to work in %s:")); hint != nil {
					fmt.Fprintln(a.stdout, strings.Join(hint, "\n"))
				}
			}
			return nil
		},
	}, "palette", "variant", "floor")
}
