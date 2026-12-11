// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/spectral"
)

func (a *app) spectrumCmd() *cobra.Command {
	var from, to, step float64
	cmd := &cobra.Command{
		Use:   "spectrum",
		Short: i18n.T("Print the visible spectrum: each wavelength’s colour, frequency and photon energy"),
		Long: i18n.T("Print the visible spectrum: each wavelength’s colour, frequency and photon energy.") + "\n\n" +
			i18n.T("A screen cannot show pure spectral light; each colour is the most saturated sRGB colour of the light’s hue."),
		Example: exampleLines(
			i18n.T("every 50 nm across the visible range"), "relmu spectrum --step 50",
			i18n.T("only the greens, every 5 nm"), "relmu spectrum --from 495 --to 570 --step 5",
			i18n.T("every 10 nm as JSON"), "relmu spectrum --format json"),
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			lo, hi := float64(spectral.VisibleMinNM), float64(spectral.VisibleMaxNM)
			if !(from >= lo && to <= hi && from <= to) {
				return usageErr("--from and --to take wavelengths from %v to %v nm, --from not above --to.", lo, hi)
			}
			if !(step > 0) {
				return usageErr("--step takes a positive number of nanometres, not %v.", step)
			}
			type row struct {
				NM    float64        `json:"nm"`
				THz   float64        `json:"thz"`
				EV    float64        `json:"ev"`
				Color map[string]any `json:"color"`
			}
			var out []row
			var rows [][]string
			for i := 0; ; i++ {
				nm := from + float64(i)*step
				if nm > to {
					break
				}
				c, _ := spectral.Display(nm)
				r := row{NM: nm, THz: round(spectral.Frequency(nm)/1e12, 2), EV: round(spectral.PhotonEnergy(nm), 3), Color: notate(c)}
				a.log.Debug("wavelength", "nm", nm, "colour", c.String())
				out = append(out, r)
				switch {
				case a.structured():
				case a.quiet:
					fmt.Fprintln(a.stdout, c.String())
				case a.tsv():
					rows = append(rows, []string{fmt.Sprintf("%g nm", nm), c.String(), c.Hex(), fmt.Sprintf("%.2f THz", r.THz), fmt.Sprintf("%.3f eV", r.EV)})
				default:
					rows = append(rows, []string{fmt.Sprintf("%g nm", nm), a.swatch(c) + c.String(), c.Hex(), fmt.Sprintf("%.2f THz", r.THz), fmt.Sprintf("%.3f eV", r.EV)})
				}
			}
			if a.structured() {
				return a.printData(out)
			}
			if !a.quiet {
				a.table(rows, labelled)
			}
			return nil
		},
	}
	cmd.Flags().Float64Var(&from, "from", spectral.VisibleMinNM, i18n.T("first wavelength in `nm`"))
	cmd.Flags().Float64Var(&to, "to", spectral.VisibleMaxNM, i18n.T("last wavelength in `nm`"))
	cmd.Flags().Float64Var(&step, "step", 10, i18n.T("distance between wavelengths in `nm`"))
	return explains(common(cmd, "step"), "sRGB")
}
