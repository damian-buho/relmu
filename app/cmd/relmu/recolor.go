// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/recolor"
)

func (a *app) recolorCmd() *cobra.Command {
	var palettePath, variant, method, outDir, vocabPath, rulesDir string
	var sigma float64
	var hald int
	var keepLightness, force bool
	cmd := &cobra.Command{
		Use:   "recolor --palette <palette.yaml> (<image> | --hald <level>)",
		Short: i18n.T("Recolour an image to a palette, or write the mapping as a Hald CLUT"),
		Long: i18n.T("Recolour an image to a palette, or write the mapping as a Hald CLUT.") + "\n\n" +
			i18n.T("Every colour of the palette variant is a destination. The gaussian method gives each pixel the OKLab mean of the destinations weighted by exp(−(ΔE/sigma)²), a soft blend; nearest snaps it to the closest destination, for hard flat colours. --keep-lightness keeps each pixel’s lightness, so shading survives. --hald writes the same mapping as a Hald CLUT PNG (level n: n² steps per channel) that GIMP, darktable, ImageMagick and ffmpeg apply. Images are PNG, JPEG, GIF, WebP or TIFF; the result is a PNG on stdout, or in --output as <image>-<palette>-<variant>.png."),
		Example: exampleLines(
			i18n.T("recolour a wallpaper to a palette"), "relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png",
			i18n.T("flat colours: each pixel snaps to the nearest one of the light variant"), "relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/",
			i18n.T("keep the shading, change only the colours"), "relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png",
			i18n.T("a softer blend, replacing an earlier result"), "relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force",
			i18n.T("the same mapping as a Hald CLUT for GIMP, darktable or ffmpeg"), "relmu recolor --palette ember.yaml --hald 8 --output luts/",
			i18n.T("with your own rule packs and vocabulary"), "relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch {
			case palettePath == "":
				return usageErr("Name the palette with --palette <palette.yaml>.")
			case (len(args) == 1) == (hald != 0):
				return usageErr("Name exactly one of an image and --hald <level>.")
			case !(sigma > 0):
				return usageErr("--sigma takes a positive OKLab distance, not %v.", sigma)
			}
			if hald != 0 {
				if err := recolor.CheckLevel(hald); err != nil {
					return &exitError{code: exitUsage, err: err}
				}
			}
			file, err := a.palettePath(palettePath)
			if err != nil {
				return err
			}
			data, _, err := a.readInput(file)
			if err != nil {
				return badInput(err)
			}
			p, err := a.parsePalette(data, file)
			if err != nil {
				return badInput(err)
			}
			var targets []color.Color
			var vname string
			err = a.work(cmd.Context(), i18n.Tf("resolving %s…", file), func() error {
				opt, err := a.engine(vocabPath, rulesDir)
				if err != nil {
					return err
				}
				theme, err := palette.Resolve(p, opt)
				if err != nil {
					return badInput(err)
				}
				targets, vname, err = variantColours(theme, variant)
				return err
			})
			if err != nil {
				return err
			}
			m, err := recolor.New(targets, method, sigma, keepLightness)
			if err != nil {
				return &exitError{code: exitUsage, err: err}
			}
			a.log.Debug("recolor", "palette", file, "variant", vname, "targets", len(targets), "method", method, "sigma", m.Sigma, "keepLightness", keepLightness, "hald", hald)
			var out image.Image
			name := template.Slug(p.Name) + "-" + template.Slug(vname)
			if hald != 0 {
				name += fmt.Sprintf("-hald%d.png", hald)
				err = a.work(cmd.Context(), i18n.Tf("rendering a level %d Hald CLUT…", hald), func() (err error) {
					out, err = m.Hald(hald)
					return err
				})
			} else {
				data, origin, rerr := a.readInput(args[0])
				if rerr != nil {
					return rerr
				}
				img, kind, derr := image.Decode(bytes.NewReader(data))
				a.log.Debug("image decoded", "file", origin, "format", kind, "error", derr)
				if derr != nil {
					return badInput(fmt.Errorf("%s: %w", origin, derr))
				}
				base := "stdin"
				if args[0] != "-" {
					base = strings.TrimSuffix(filepath.Base(origin), filepath.Ext(origin))
				}
				name = base + "-" + name + ".png"
				err = a.work(cmd.Context(), i18n.Tf("recolouring %s…", origin), func() error {
					out = m.Image(img)
					return nil
				})
			}
			if err != nil {
				return err
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, out); err != nil {
				return err
			}
			return a.writeConverted(map[string][]byte{name: buf.Bytes()}, outDir, force)
		},
	}
	cmd.Flags().StringVarP(&palettePath, "palette", "p", "", i18n.T("palette `file` whose colours the image takes"))
	cmd.Flags().StringVar(&variant, "variant", "", i18n.T("palette `variant` (default: the first)"))
	cmd.Flags().StringVar(&method, "method", recolor.Gaussian, i18n.T("`method`: gaussian or nearest"))
	cmd.Flags().Float64Var(&sigma, "sigma", recolor.DefaultSigma, i18n.T("gaussian width as an OKLab `distance`"))
	cmd.Flags().BoolVar(&keepLightness, "keep-lightness", false, i18n.T("keep each pixel’s lightness and map only its hue and chroma"))
	cmd.Flags().IntVar(&hald, "hald", 0, i18n.T("write a Hald CLUT of this `level` (2…16) instead of recolouring an image"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	return explains(common(cmd, "palette", "hald", "output"), "palette", "variant", "Hald CLUT", "OKLCH", "ΔE", "lightness", "hue", "chroma", "rule pack", "vocabulary")
}

// variantColours resolves every tag of the named variant (default: the first) and returns its distinct colours.
func variantColours(theme *palette.Theme, name string) ([]color.Color, string, error) {
	var names []string
	for _, v := range theme.Variants {
		names = append(names, v.Name)
		if name != "" && v.Name != name {
			continue
		}
		if err := v.PickAll(v.Tags()); err != nil {
			return nil, "", badInput(err)
		}
		seen := map[string]bool{}
		var out []color.Color
		for _, tag := range v.Picked() {
			p, _ := v.Get(tag)
			if hex := p.Color.Hex(); !seen[hex] {
				seen[hex] = true
				out = append(out, p.Color)
			}
		}
		return out, v.Name, nil
	}
	return nil, "", usageErr("The palette has no variant %s; it has %s.", name, strings.Join(names, ", "))
}
