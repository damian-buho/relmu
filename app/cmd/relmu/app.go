// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/color"
)

// colourGroup is the help group of the colour commands and the British alias of color.
const colourGroup = "colour"

type app struct {
	ctx            context.Context
	stdin          io.Reader
	rawOut         io.Writer
	stdout, stderr *colorprofile.Writer
	outWhy, errWhy string
	getenv         func(string) string
	log            *slog.Logger
	format         string
	noInput        bool
	colorMode      string
	quiet, verbose bool
	noProgress     bool
	width          int
	terminal       func(any) bool
}

func newApp(stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) *app {
	a := &app{
		ctx: context.Background(), stdin: stdin, rawOut: stdout, getenv: getenv, colorMode: "auto", format: formatHuman, terminal: isTTY,
		stdout: &colorprofile.Writer{Forward: stdout, Profile: colorprofile.NoTTY},
		stderr: &colorprofile.Writer{Forward: stderr, Profile: colorprofile.NoTTY},
	}
	a.log = newLogger(a.stderr, false, false)
	a.applyColor()
	return a
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:   "relmu",
		Short: i18n.T("One palette for every app’s theme, every text readable"),
		Long: i18n.T("One palette for every app’s theme, every text readable.") + "\n\n" +
			i18n.T("Keep your colours in one palette file that says what each colour is for (background, text, accent, error …). build checks every text stays readable on its background; use writes each app’s theme from the palette and switches the app to it. Single colours have their own commands: relmu color, contrast, mix, scale and more.") + "\n\n" +
			i18n.T("New here? relmu example lists palettes to try, relmu glossary explains every colour word."),
		Example: exampleLines(
			i18n.T("is every text of an example palette readable?"), "relmu build example:dusk",
			i18n.T("theme kitty with it and switch kitty to it"), "relmu use example:dusk --for kitty --yes",
			i18n.T("make your own palette from one colour"), "relmu generate '#eab308' > mine.yaml",
			i18n.T("is this text readable on this background, and if not, what is?"), "relmu contrast '#999' white"),
		Version:       installedVersion(),
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          a.rootRun,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			quiet, verbose := a.quiet, a.verbose
			if quiet && verbose {
				return usageErr("--quiet and --verbose cancel each other; pass one.")
			}
			a.log = newLogger(a.stderr, a.verbose, a.format == formatJSON)
			if err := a.applyDefaults(cmd); err != nil {
				return err
			}
			switch {
			case !quiet && !verbose && a.quiet && a.verbose:
				return usageErr("--quiet and --verbose cancel each other; pass one.")
			case quiet:
				a.verbose = false
			case verbose:
				a.quiet = false
			}
			a.log = newLogger(a.stderr, a.verbose, a.format == formatJSON)
			a.log.Debug("flags", "command", cmd.Name(), "format", a.format, "color", a.colorMode, "quiet", a.quiet, "noInput", a.noInput)
			if err := checkFormat(cmd, a.format); err != nil {
				return err
			}
			switch a.colorMode {
			case "auto", "always", "never":
				a.applyColor()
				return nil
			}
			return usageErr("--color takes auto, always or never, not %q.", a.colorMode)
		},
	}
	root.SuggestionsMinimumDistance = 2
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)
	root.SetVersionTemplate("relmu {{.Version}}\n")
	root.Flags().BoolP("version", "V", false, i18n.T("print the version and exit"))
	pf := root.PersistentFlags()
	pf.StringVar(&a.colorMode, "color", "auto", i18n.T("when to colour the output"))
	argName(pf, "color", "auto|always|never")
	pf.StringVar(&a.format, "format", formatHuman, i18n.T("output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line"))
	argName(pf, "format", strings.Join(outputFormats, "|"))
	pf.BoolVar(&a.noInput, "no-input", false, i18n.T("never prompt; fail instead when an argument is missing"))
	pf.BoolVarP(&a.quiet, "quiet", "q", false, i18n.T("print only the essential result"))
	pf.BoolVarP(&a.verbose, "verbose", "v", false, i18n.T("log each decision and every file read to stderr"))
	root.AddGroup(&cobra.Group{ID: colourGroup, Title: i18n.T("Colour commands:")})
	for _, c := range []*cobra.Command{a.colorCmd(), a.contrastCmd(), a.gradientCmd(), a.harmonyCmd(), a.mixCmd(), a.nameCmd(), a.scaleCmd(), a.spectrumCmd()} {
		c.GroupID = colourGroup
		root.AddCommand(c)
	}
	root.AddGroup(&cobra.Group{ID: paletteGroup, Title: i18n.T("Palette commands:")})
	for _, c := range []*cobra.Command{a.buildCmd(), a.applyCmd(), a.envCmd(), a.useCmd(), a.convertCmd(), a.fixCmd(), a.fmtCmd(), a.generateCmd(), a.recolorCmd(), a.inspectCmd(), a.exampleCmd(), a.packCmd()} {
		c.GroupID = paletteGroup
		root.AddCommand(c)
	}
	root.AddGroup(&cobra.Group{ID: toolGroup, Title: i18n.T("Tool commands:")})
	help := a.helpCmd(root)
	for _, c := range []*cobra.Command{a.checkUpdatesCmd(), a.completionCmd(root), a.noticesCmd(), a.glossaryCmd(), help} {
		c.GroupID = toolGroup
		root.AddCommand(c)
	}
	root.SetHelpCommand(help)
	a.ownHelp(root)
	return root
}

func (a *app) parse(s string) (color.Color, error) {
	c, err := color.Parse(s)
	a.log.Debug("parsed", "input", s, "oklch", c.String(), "error", err)
	return c, err
}

// isTTY reports whether r or w is a terminal.
func isTTY(f any) bool {
	file, ok := f.(*os.File)
	if !ok {
		return false
	}
	st, err := file.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func usageErr(format string, args ...any) error {
	return &exitError{code: exitUsage, err: fmt.Errorf("%s", i18n.Tf(format, args...))}
}
