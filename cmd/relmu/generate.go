// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/generate"
	"kiota.ch/damian-buho/relmu/internal/i18n"
	"kiota.ch/damian-buho/relmu/palette"
)

func (a *app) generateCmd() *cobra.Command {
	var fromColor, fromImage, style, name, outDir, vocabPath, rulesDir string
	var force bool
	cmd := &cobra.Command{
		Use:   "generate (--from-color <colour> | --from-image <file>)",
		Short: i18n.T("Make a dark and light palette from a seed colour or an image"),
		Long: i18n.T("Make a dark and light palette from a seed colour or an image.") + "\n\n" +
			i18n.T("Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the souls every missing hue is generated from, and warning and success picked so every status pair stays apart under colour-vision simulation. The palette goes to stdout, or into --output as <name>.yaml. Exits 4 and writes nothing when a tag or pair stays below its tier. Images are PNG, JPEG or GIF; - reads stdin.") + "\n\n" +
			i18n.Tf("Styles: %s.", strings.Join(generate.Styles(), ", ")),
		Example: "  relmu generate --from-color '#eab308'\n  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml\n  relmu generate --from-image wallpaper.png --output palettes/",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if (fromColor == "") == (fromImage == "") {
				return usageErr("Name exactly one of --from-color and --from-image.")
			}
			seed, origin, err := a.seed(fromColor, fromImage)
			if err != nil {
				return err
			}
			if name == "" && fromImage != "" && fromImage != "-" {
				name = strings.TrimSuffix(filepath.Base(fromImage), filepath.Ext(fromImage))
			}
			var out []byte
			var report *palette.Report
			err = a.work(cmd.Context(), i18n.Tf("generating from %s…", origin), func() error {
				opt, err := a.engine(vocabPath, rulesDir)
				if err != nil {
					return err
				}
				p, err := generate.FromColor(seed, generate.Options{Name: name, Style: style, Engine: opt})
				if err != nil {
					return &exitError{code: exitUsage, err: err}
				}
				var buf bytes.Buffer
				enc := yaml.NewEncoder(&buf)
				enc.SetIndent(2)
				if err := errors.Join(enc.Encode(p), enc.Close()); err != nil {
					return err
				}
				out = buf.Bytes()
				back, err := palette.Parse(out, "generated")
				if err != nil {
					return err
				}
				theme, err := palette.Resolve(back, opt)
				if err != nil {
					return err
				}
				if err := theme.PickAll(); err != nil {
					return err
				}
				report, err = theme.Report()
				a.log.Debug("generated", "seed", seed.Hex(), "origin", origin, "style", style, "name", back.Name)
				return err
			})
			if err != nil {
				return err
			}
			if !a.quiet {
				fmt.Fprintln(a.stderr, i18n.Tf("seed %s from %s", seed.Hex(), origin))
			}
			if report.Failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or pairs stay below their tier.", report.Name, report.Failures))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			return a.writeConverted(map[string][]byte{report.Name + ".yaml": out}, outDir, force)
		},
	}
	cmd.Flags().StringVar(&fromColor, "from-color", "", i18n.T("seed `colour`, any CSS colour"))
	cmd.Flags().StringVar(&fromImage, "from-image", "", i18n.T("seed `image` (PNG, JPEG or GIF); - reads stdin"))
	cmd.Flags().StringVar(&style, "style", generate.DefaultStyle, i18n.T("Material scheme `style`"))
	cmd.Flags().StringVar(&name, "name", "", i18n.T("palette `name` (default: the image file name, else Seed and the seed’s hex digits)"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	return common(cmd, "from-color", "from-image", "output")
}

// seed parses the seed colour, or decodes the image and asks Material’s scorer for its seed.
func (a *app) seed(fromColor, fromImage string) (color.Color, string, error) {
	if fromColor != "" {
		c, err := a.parse(fromColor)
		if err != nil {
			return color.Color{}, "", &exitError{code: exitBadColour, err: err}
		}
		return c, fromColor, nil
	}
	data, origin, err := a.readInput(fromImage)
	if err != nil {
		return color.Color{}, "", err
	}
	img, kind, err := image.Decode(bytes.NewReader(data))
	a.log.Debug("image decoded", "file", origin, "format", kind, "error", err)
	if err != nil {
		return color.Color{}, "", badInput(fmt.Errorf("%s: %w", origin, err))
	}
	c, err := generate.Seed(img)
	if err != nil {
		return color.Color{}, "", badInput(fmt.Errorf("%s: %w", origin, err))
	}
	return c, origin, nil
}
