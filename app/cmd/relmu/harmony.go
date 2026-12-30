// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/harmony"
	namedsets "kiota.ch/damian-buho/relmu/names"
)

const (
	wheelFlag  = "wheel"
	schemeFlag = "scheme"
)

func (a *app) harmonyCmd() *cobra.Command {
	var wheelName, schemeName string
	cmd := &cobra.Command{
		Use:   "harmony <colour>",
		Short: i18n.T("Build a colour wheel or a harmonic scheme from one colour"),
		Long: i18n.T("Build a colour wheel or a harmonic scheme from one colour.") + "\n\n" +
			i18n.T("OKLCH is the default wheel, with perceptually even hue steps. RYB follows the painter’s wheel, where red’s complement is green. Munsell is offered only when a named set called munsell is installed in your user names or a pack; its entries must be ordered around the hue circle. Omit --scheme to print 24 steps of 15 degrees; choose a scheme to print its colours."),
		Example: exampleLines(
			i18n.T("24 OKLCH hues around gold"), "relmu harmony gold",
			i18n.T("a painter’s triadic scheme"), "relmu harmony red --wheel ryb --scheme triadic",
			i18n.T("24 painter hues around red"), "relmu harmony red --wheel ryb"),
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := a.parse(args[0])
			if err != nil {
				return err
			}
			munsell, err := a.munsellColours()
			if err != nil {
				return err
			}
			w, err := harmony.ParseWheel(wheelName, munsell)
			if err != nil {
				return usageErr("--wheel takes %s, not %q.", harmonyWheelNames(munsell), wheelName)
			}
			var steps []harmony.Step
			if schemeName == "" {
				steps, err = harmony.WheelColors(w, c, munsell)
			} else {
				var scheme harmony.Scheme
				scheme, err = harmony.ParseScheme(schemeName)
				if err != nil {
					return usageErr("--scheme takes %s, not %q.", harmonySchemeNames(), schemeName)
				}
				steps, err = harmony.Generate(w, c, scheme, munsell)
			}
			if err != nil {
				return err
			}
			labels := make([]string, len(steps))
			colours := make([]color.Color, len(steps))
			for i, step := range steps {
				labels[i], colours[i] = step.Name, step.Color
			}
			scheme := schemeName
			if scheme == "" {
				scheme = wheelFlag
			}
			a.log.Debug("harmony colours", wheelFlag, w, schemeFlag, scheme, "count", len(steps))
			return a.printColors(labels, colours)
		},
	}
	cmd.Flags().StringVar(&wheelName, wheelFlag, string(harmony.OKLCH), i18n.T("colour `wheel`: oklch (default), ryb, or munsell when its named set is installed"))
	argName(cmd.Flags(), wheelFlag, "oklch|ryb|munsell")
	cmd.Flags().StringVar(&schemeName, schemeFlag, "", i18n.T("harmonic `scheme`; omit to print the 24-step wheel"))
	argName(cmd.Flags(), schemeFlag, "complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic")
	return explains(common(cmd, wheelFlag, schemeFlag), "OKLCH", "named set", "hue wheel", "pack")
}

// munsellColours returns the installed munsell named set in its published hue order.
func (a *app) munsellColours() ([]color.Color, error) {
	sets, err := a.namedSets()
	if err != nil {
		return nil, err
	}
	set, ok := namedsets.Find(sets, "munsell")
	if !ok {
		return nil, nil
	}
	out := make([]color.Color, len(set.Entries))
	for i, entry := range set.Entries {
		out[i] = entry.Color
	}
	return out, nil
}

func harmonyWheelNames(munsell []color.Color) string {
	wheels := harmony.Wheels(munsell)
	names := make([]string, len(wheels))
	for i, wheel := range wheels {
		names[i] = string(wheel)
	}
	return strings.Join(names, ", ")
}

func harmonySchemeNames() string {
	names := make([]string, len(harmony.Schemes))
	for i, scheme := range harmony.Schemes {
		names[i] = string(scheme)
	}
	return strings.Join(names, ", ")
}
