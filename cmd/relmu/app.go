// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/internal/i18n"
)

// colourGroup is the help group of the colour commands and the British alias of color.
const colourGroup = "colour"

type app struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	getenv         func(string) string
	log            *slog.Logger
	json           bool
	colorMode      string
	quiet, verbose bool
}

func newApp(stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) *app {
	return &app{stdin: stdin, stdout: stdout, stderr: stderr, getenv: getenv, log: newLogger(stderr, false)}
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:   "relmu",
		Short: i18n.T("Convert, mix, scale and check the contrast of colours"),
		Long: i18n.T("Convert, mix, scale and check the contrast of colours.") + "\n\n" +
			i18n.T("Examples:") + "\n" +
			"  relmu color '#eab308'\n" +
			"  relmu contrast '#7a5c21' '#fcf9f0' --tier text\n\n" +
			i18n.Tf("Documentation: %s", docsURL) + "\n" +
			i18n.Tf("Bug reports: %s", issuesURL),
		Version:       buildVersion(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			a.log = newLogger(a.stderr, a.verbose)
			a.log.Debug("flags", "command", cmd.Name(), "json", a.json, "color", a.colorMode, "quiet", a.quiet)
			switch a.colorMode {
			case "auto", "always", "never":
				return nil
			}
			return fmt.Errorf("%s", i18n.Tf("--color takes auto, always or never, not %q.", a.colorMode))
		},
	}
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)
	root.SetVersionTemplate("relmu {{.Version}}\n")
	root.Flags().BoolP("version", "V", false, i18n.T("print the version and exit"))
	pf := root.PersistentFlags()
	pf.BoolVar(&a.json, "json", false, i18n.T("print indented JSON instead of text"))
	pf.StringVar(&a.colorMode, "color", "auto", i18n.T("colour swatches: auto, always or never"))
	pf.BoolVarP(&a.quiet, "quiet", "q", false, i18n.T("print only the essential result"))
	pf.BoolVarP(&a.verbose, "verbose", "v", false, i18n.T("log each decision to stderr"))
	root.MarkFlagsMutuallyExclusive("quiet", "verbose")
	root.AddGroup(&cobra.Group{ID: colourGroup, Title: i18n.T("Colour commands:")})
	for _, c := range []*cobra.Command{a.colorCmd(), a.contrastCmd(), a.gradientCmd(), a.mixCmd(), a.scaleCmd()} {
		c.GroupID = colourGroup
		root.AddCommand(c)
	}
	root.AddGroup(&cobra.Group{ID: paletteGroup, Title: i18n.T("Palette commands:")})
	for _, c := range []*cobra.Command{a.buildCmd(), a.convertCmd(), a.fmtCmd(), a.packsCmd()} {
		c.GroupID = paletteGroup
		root.AddCommand(c)
	}
	root.AddCommand(a.checkUpdatesCmd())
	return root
}

// swatches reports whether to print truecolour swatches on stdout.
func (a *app) swatches() bool {
	switch {
	case a.colorMode == "never" || a.json:
		return false
	case a.colorMode == "always":
		return true
	case a.getenv("NO_COLOR") != "" || a.getenv("RELMU_NO_COLOR") != "" || a.getenv("TERM") == "dumb":
		return false
	case a.getenv("FORCE_COLOR") != "":
		return true
	}
	f, ok := a.stdout.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func (a *app) swatch(c color.Color) string {
	if !a.swatches() {
		return ""
	}
	r, g, b := c.RGB255()
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm    \x1b[0m ", r, g, b)
}

func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func (a *app) parse(s string) (color.Color, error) {
	c, err := color.Parse(s)
	a.log.Debug("parsed", "input", s, "oklch", c.String(), "error", err)
	return c, err
}

func usageErr(format string, args ...any) error {
	return &exitError{code: exitUsage, err: fmt.Errorf("%s", i18n.Tf(format, args...))}
}
