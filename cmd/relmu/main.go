// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command relmu converts, mixes, scales and checks the contrast of colours.
package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime/debug"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/internal/i18n"
)

// version is set by -ldflags at release; go install falls back to the module version.
var version = ""

// Exit codes, one per failure mode.
const (
	exitOK         = 0
	exitInternal   = 1
	exitUsage      = 2
	exitBadColour  = 3
	exitBelowTier  = 4
	exitNetworkErr = 5
)

const (
	docsURL   = "https://kiota.ch/damian-buho/relmu"
	issuesURL = "https://github.com/damian-buho/relmu/issues"
)

// exitError carries the exit code a failure maps to.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) int {
	lang := i18n.Init(getenv)
	app := newApp(stdin, stdout, stderr, getenv)
	root := app.root()
	root.SetArgs(args)
	err := root.Execute()
	app.log.Debug("finished", "lang", lang, "error", err)
	if err == nil {
		return exitOK
	}
	var ee *exitError
	var pe *color.ParseError
	switch {
	case errors.As(err, &ee):
		if ee.code != exitBelowTier {
			fmt.Fprintln(stderr, err)
		}
		return ee.code
	case errors.As(err, &pe):
		fmt.Fprintln(stderr, i18n.Tf("Can’t read %q as a colour at position %d: %s.", pe.Input, pe.Pos, pe.Msg))
		fmt.Fprintln(stderr, i18n.T("Write it as hex (#eab308), a CSS name (gold) or a CSS function (oklch(79.5% 0.16 86)), then run the command again."))
		return exitBadColour
	default:
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, i18n.Tf("Run “relmu --help” for usage. Report bugs at %s", issuesURL))
		return exitUsage
	}
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}

func newLogger(w io.Writer, verbose bool) *slog.Logger {
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}
