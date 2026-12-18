// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command relmu converts, mixes, scales and checks the contrast of colours.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

// version is set by -ldflags at release; go install falls back to the module version.
var version = ""

// Exit codes, one per failure mode.
const (
	exitOK          = 0
	exitInternal    = 1
	exitUsage       = 2
	exitBadColour   = 3
	exitBelowTier   = 4
	exitNetworkErr  = 5
	exitFile        = 6
	exitForeign     = 7
	exitHook        = 8
	exitInterrupted = 130
)

const issuesURL = "https://github.com/damian-buho/relmu/issues"

// stopGrace bounds how long relmu finishes the current file after Ctrl-C.
const stopGrace = 5 * time.Second

// exitError carries the exit code a failure maps to.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

func main() {
	ctx, stop := context.WithCancel(context.Background())
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Fprintln(os.Stderr, i18n.T("Stopping after the current file. Press Ctrl-C again to quit at once; a temporary file may stay behind."))
		stop()
		select {
		case <-sig:
		case <-time.After(stopGrace):
		}
		os.Exit(exitInterrupted)
	}()
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string) (code int) {
	lang := i18n.Init(getenv)
	app := newApp(stdin, stdout, stderr, getenv)
	app.ctx = ctx
	root := app.root()
	defer func() {
		if r := recover(); r != nil {
			code = app.crash(root, args, r)
		}
	}()
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	app.log.Debug("finished", "lang", lang, "error", err)
	return app.exitCode(ctx, root, args, err)
}

// labelError heads a failure of relmu’s own.
func labelError() string { return i18n.T("error:") }

// labelWarning heads a warning of relmu’s own.
func labelWarning() string { return i18n.T("warning:") }

// diagnose writes a message of relmu’s own to stderr headed by a bold error: or warning:; a message holding a help text prints as is.
func (a *app) diagnose(label, msg string) {
	if !strings.Contains(msg, "\n\n") {
		msg = styleHeading.Render(label) + " " + msg
	}
	fmt.Fprintln(a.stderr, msg)
}

// exitCode prints a failure for humans and maps it to its exit code.
func (a *app) exitCode(ctx context.Context, root *cobra.Command, args []string, err error) int {
	var ee *exitError
	var pe *color.ParseError
	var path *fs.PathError
	var link *os.LinkError
	switch {
	case err == nil:
		return exitOK
	case ctx.Err() != nil:
		fmt.Fprintln(a.stderr, i18n.T("Stopped."))
		return exitInterrupted
	case errors.As(err, &path):
		a.diagnose(labelError(), fileMessage(path))
		return exitFile
	case errors.As(err, &link):
		a.diagnose(labelError(), i18n.Tf("Can’t replace %s: %v.", link.New, link.Err))
		return exitFile
	case errors.As(err, &pe):
		a.diagnose(labelError(), i18n.Tf("Can’t read %q as a colour at position %d: %s.", pe.Input, pe.Pos, parseMessage(pe)))
		fmt.Fprintln(a.stderr, i18n.T("Write it as hex (#eab308), a CSS name (gold) or a CSS function (oklch(79.5% 0.16 86)), then run the command again."))
		return exitBadColour
	case errors.As(err, &ee):
		if ee.code != exitBelowTier {
			a.diagnose(labelError(), err.Error())
		}
		return ee.code
	}
	a.diagnose(labelError(), i18n.Tf("relmu failed unexpectedly: %v", err))
	fmt.Fprintln(a.stderr, i18n.Tf("This is a bug. Please report it: %s", bugURL(root, args, err.Error())))
	return exitInternal
}

// fileMessage words a file-system failure with its fix.
func fileMessage(pe *fs.PathError) string {
	reason, fix := pe.Err.Error(), ""
	switch {
	case errors.Is(pe.Err, fs.ErrNotExist):
		reason, fix = i18n.T("no such file"), i18n.T("Check the path, then run the command again.")
	case errors.Is(pe.Err, fs.ErrPermission):
		reason, fix = i18n.T("permission denied"), i18n.Tf("Check its permissions with ls -l %s.", pe.Path)
	case errors.Is(pe.Err, syscall.EISDIR):
		reason, fix = i18n.T("it is a directory"), i18n.T("Name a file instead.")
	}
	msg := i18n.Tf("Can’t open %s: %s.", pe.Path, reason)
	switch pe.Op {
	case "read":
		msg = i18n.Tf("Can’t read %s: %s.", pe.Path, reason)
	case "write", "mkdir", "rename", "remove", "chmod":
		msg = i18n.Tf("Can’t write %s: %s.", pe.Path, reason)
	}
	if fix == "" {
		return msg
	}
	return msg + "\n" + fix
}

// crash records a panic under $XDG_STATE_HOME/relmu and points to a pre-filled bug report.
func (a *app) crash(root *cobra.Command, args []string, r any) int {
	detail := fmt.Sprintf("relmu %s %s/%s\npanic: %v\n\n%s", buildVersion(), runtime.GOOS, runtime.GOARCH, r, debug.Stack())
	file := filepath.Join(a.stateDir(), "crash-"+time.Now().UTC().Format("20060102T150405.000000000")+".txt")
	err := os.MkdirAll(filepath.Dir(file), 0o700)
	if err == nil {
		err = os.WriteFile(file, []byte(detail), 0o600)
	}
	fmt.Fprintln(a.stderr, i18n.T("relmu hit a bug and stopped."))
	if err != nil {
		a.log.Debug("crash file not written", "file", file, "error", err)
		fmt.Fprintln(a.stderr, detail)
	} else {
		fmt.Fprintln(a.stderr, i18n.Tf("Details: %s", file))
	}
	fmt.Fprintln(a.stderr, i18n.Tf("Please report it and attach that file: %s", bugURL(root, args, fmt.Sprint(r))))
	return exitInternal
}

// bugURL opens a new issue pre-filled with version, platform and the command name, never its arguments.
func bugURL(root *cobra.Command, args []string, summary string) string {
	name := "relmu"
	if c, _, err := root.Find(args); err == nil {
		name = c.CommandPath()
	}
	body := fmt.Sprintf("Version: %s\nPlatform: %s/%s\nCommand: %s\n\nWhat I ran and what happened:\n", buildVersion(), runtime.GOOS, runtime.GOARCH, name)
	return issuesURL + "/new?" + url.Values{"title": {name + ": " + summary}, tierBody: {body}}.Encode()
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

// newLogger logs to w: warnings only by default, every decision with --verbose, as JSON lines with --format json.
func newLogger(w io.Writer, verbose, asJSON bool) *slog.Logger {
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelDebug
	}
	opts := &slog.HandlerOptions{Level: level, ReplaceAttr: dropTime}
	if asJSON {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

// dropTime leaves the timestamp out of log lines, which a person reading a terminal does not need.
func dropTime(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return attr
}

// paletteError words a decode failure: a YAML type mismatch means the file is not a relmu palette.
func paletteError(origin string, err error) error {
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		return errors.New(i18n.Tf("%s is not a relmu palette; convert it with relmu convert --to relmu.", origin))
	}
	return err
}

// parsePalette parses a palette and warns, once per finding, about what a later release will refuse.
func (a *app) parsePalette(data []byte, origin string) (*palette.Palette, error) {
	p, err := palette.Parse(data, origin)
	if err != nil {
		return nil, paletteError(origin, err)
	}
	for _, w := range p.Warnings {
		a.log.Debug("palette warning", "palette", origin, "warning", w)
		if !a.quiet {
			a.diagnose(labelWarning(), w)
		}
	}
	return p, nil
}
