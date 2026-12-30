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
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"kiota.ch/damian-buho/relmu/app/generate"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

func (a *app) generateCmd() *cobra.Command {
	var fromColor, fromColors, fromImage, style, chroma, name, outDir, vocabPath, rulesDir string
	var force bool
	cmd := &cobra.Command{
		Use:   "generate [<colour> | <colours> | <image>]",
		Short: i18n.T("Make a dark and light palette from a seed colour, a set of colours or an image"),
		Long: i18n.T("Make a dark and light palette from a seed colour, a set of colours or an image.") + "\n\n" +
			i18n.T("Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the tones every missing hue is generated from, and warning and success picked so the status colours stay apart under colour-vision simulation. The argument is a colour, a list of colours or an image file; --from-color, --from-colors and --from-image say which outright. On a terminal generate shows the palette’s colours per variant; piped, with --format yaml or into --output (as <name>.yaml) it writes the palette. Exits 4 and writes nothing when a tag or a text on its background stays below its tier. Images are PNG, JPEG, GIF, WebP or TIFF; - reads stdin.") + "\n\n" +
			i18n.T("--from-colors keeps every given colour exactly instead: the darkest and lightest are bg and fg (swapped in the light variant), neutrals close to bg serve the surface tags and the others the text tags, each chromatic colour its nearest hue name, and the most chromatic one is the accent and the tone every missing hue is generated from. The list is CSS colours split by commas, spaces or newlines; - reads it from stdin. --style and --chroma do not apply.") + "\n\n" +
			i18n.Tf("Styles: %s.", strings.Join(generate.Styles(), ", ")) + "\n" +
			i18n.Tf("Chroma presets, least chroma first: %s.", strings.Join(generate.ChromaPresets(), ", ")),
		Example: exampleLines(
			i18n.T("a whole palette from one colour: see it, then save it"), "relmu generate '#eab308' > mine.yaml",
			i18n.T("from your wallpaper"), "relmu generate wallpaper.png",
			i18n.T("say outright that the argument is a colour"), "relmu generate --from-color '#eab308'",
			i18n.T("a livelier scheme with its own name"), "relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml",
			i18n.T("from your wallpaper, toned down, into a directory"), "relmu generate --from-image wallpaper.png --chroma muted --output palettes/",
			i18n.T("keep exactly the colours you already have"), "relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember",
			i18n.T("the colour list from a pipe"), "printf '#1b1b1f\\n#f7f3ea\\n#e07a3f\\n' | relmu generate --from-colors - --name Ember",
			i18n.T("replace an earlier palette, with your own rule packs and vocabulary"), "relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := countSet(fromColor, fromColors, fromImage)
			switch {
			case len(args) == 1 && n > 0:
				return usageErr("Give the colour, colours or image once: as the argument or with a --from flag, not both.")
			case len(args) == 1:
				fromColor, fromColors, fromImage = sniffSeed(args[0])
				a.log.Debug("seed argument", "arg", args[0], "color", fromColor != "", "colors", fromColors != "", "image", fromImage != "")
			case n == 0:
				return usageErr("Give a colour, a list of colours or an image: relmu generate '#eab308'.")
			case n > 1:
				return usageErr("Name exactly one of --from-color, --from-colors and --from-image.")
			}
			if fromColors != "" && (cmd.Flags().Changed("style") || cmd.Flags().Changed("chroma")) {
				return usageErr("--style and --chroma do not apply to --from-colors.")
			}
			set, err := a.colorSet(fromColors)
			if err != nil {
				return err
			}
			seed, origin, err := a.seed(fromColor, fromImage, set)
			if err != nil {
				return err
			}
			desc := ""
			if seed.Region != "" {
				desc = fmt.Sprintf("Generated from %s, seed %s at its %s.", origin, seed.Color.Hex(), seed.Region)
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
				gopt := generate.Options{Name: name, Description: desc, Style: style, Chroma: chroma, Engine: opt}
				var p *palette.Palette
				if set != nil {
					p, err = generate.FromColors(set, gopt)
				} else {
					p, err = generate.FromColor(seed.Color, gopt)
				}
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
				a.log.Debug("generated", "seed", seed.Color.Hex(), "region", seed.Region, "origin", origin, "style", style, "name", back.Name)
				return err
			})
			if err != nil {
				return err
			}
			if !a.quiet && seed.Region != "" {
				fmt.Fprintln(a.stderr, i18n.Tf("picked %s from the %s of %s", seed.Color.Hex(), seed.Region, origin))
			}
			if report.Failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or texts on their background stay below their tier.", report.Name, report.Failures))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			if toStdout(outDir) && a.format == formatHuman && a.terminal(a.stdout.Forward) {
				a.showGenerated(report)
				return nil
			}
			return a.writeConverted(map[string][]byte{template.Slug(report.Name) + ".yaml": out}, outDir, force)
		},
	}
	cmd.Flags().StringVar(&fromColor, "from-color", "", i18n.T("seed `colour`, any CSS colour"))
	cmd.Flags().StringVar(&fromColors, "from-colors", "", i18n.T("`list` of CSS colours kept as given; - reads stdin"))
	cmd.Flags().StringVar(&fromImage, "from-image", "", i18n.T("seed `image` (PNG, JPEG, GIF, WebP or TIFF); - reads stdin"))
	cmd.Flags().StringVar(&style, "style", generate.DefaultStyle, i18n.T("Material scheme `style`"))
	cmd.Flags().StringVar(&chroma, "chroma", generate.DefaultChroma, i18n.T("chroma `preset` every generated hue takes from the tones"))
	cmd.Flags().StringVar(&name, "name", "", i18n.T("palette `name` (default: the image file name, else the nearest colour name)"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	return explains(common(cmd, "from-color", "from-colors", "from-image", "output"), "seed colour", "Material", "tone", "chroma", "tag", "serves", "hue", "tier", "text on background", "status colours", "variant", "colour-vision deficiency", "rule pack", "vocabulary")
}

// sniffSeed sorts the argument: an existing file or an image suffix is an image, two or more colours a list, anything else a colour.
func sniffSeed(arg string) (fromColor, fromColors, fromImage string) {
	if st, err := os.Stat(arg); err == nil && !st.IsDir() {
		return "", "", arg
	}
	switch strings.ToLower(filepath.Ext(arg)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".tif", ".tiff":
		return "", "", arg
	}
	if len(generate.SplitColors(arg)) > 1 {
		return "", arg, ""
	}
	return arg, "", ""
}

// showGenerated prints each variant’s colours as tag names in their own colour on the variant’s background, then how to save and use the palette.
func (a *app) showGenerated(report *palette.Report) {
	fmt.Fprintln(a.stdout, styleHeading.Render(report.Name))
	for _, v := range report.Variants {
		tags := map[string]palette.TagReport{}
		for _, t := range v.Tags {
			tags[t.Tag] = t
		}
		bg := tags["bg"].Hex
		var line strings.Builder
		line.WriteString("  " + styleLabel.Render(fmt.Sprintf("%-6s", v.Name)) + " ")
		for _, tag := range []string{"fg", "fg-muted", "accent", "error", "warning", "success", "red", "orange", "yellow", "green", "cyan", "blue", "purple"} {
			if t, ok := tags[tag]; ok {
				line.WriteString(a.chip(tag, t.Hex, bg))
			}
		}
		fmt.Fprintln(a.stdout, line.String())
	}
	fmt.Fprintln(a.stdout, "\n"+i18n.T("Save it: run the same command with > mine.yaml, then relmu use mine.yaml."))
}

// seed parses the seed colour, or decodes the image and asks Material’s scorer for its seed and where it sits.
func (a *app) seed(fromColor, fromImage string, set []color.Color) (generate.Seed, string, error) {
	if set != nil {
		return generate.Seed{Color: set[0]}, i18n.Tf("%d colours", len(set)), nil
	}
	if fromColor != "" {
		c, err := a.parse(fromColor)
		if err != nil {
			return generate.Seed{}, "", &exitError{code: exitBadColour, err: err}
		}
		return generate.Seed{Color: c}, fromColor, nil
	}
	data, origin, err := a.readInput(fromImage)
	if err != nil {
		return generate.Seed{}, "", err
	}
	img, kind, err := image.Decode(bytes.NewReader(data))
	a.log.Debug("image decoded", "file", origin, "format", kind, "error", err)
	if err != nil {
		return generate.Seed{}, "", badInput(fmt.Errorf("%s: %w", origin, err))
	}
	s, err := generate.FromImage(img)
	if err != nil {
		return generate.Seed{}, "", badInput(fmt.Errorf("%s: %w", origin, err))
	}
	return s, origin, nil
}

// countSet is how many of the values are non-empty.
func countSet(values ...string) int {
	n := 0
	for _, v := range values {
		if v != "" {
			n++
		}
	}
	return n
}

// colorSet parses the --from-colors list (stdin for -); nil when the flag is unset.
func (a *app) colorSet(list string) ([]color.Color, error) {
	if list == "" {
		return nil, nil
	}
	if list == "-" {
		data, _, err := a.readInput(list)
		if err != nil {
			return nil, err
		}
		list = string(data)
	}
	var out []color.Color
	for _, s := range generate.SplitColors(list) {
		c, err := a.parse(s)
		if err != nil {
			return nil, &exitError{code: exitBadColour, err: err}
		}
		out = append(out, c)
	}
	a.log.Debug("colour set read", "colours", len(out))
	if len(out) < 2 {
		return nil, usageErr("--from-colors needs at least 2 colours.")
	}
	return out, nil
}
