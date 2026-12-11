// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"

	"kiota.ch/damian-buho/relmu/color"
)

// forceColor is the variable that turns colour on past the terminal check.
const forceColor = "FORCE_COLOR"

// colorEnv lists the variables colorprofile reads to detect a terminal’s colours.
var colorEnv = []string{"TERM", "COLORTERM", "CLICOLOR", "CLICOLOR_FORCE", "TTY_FORCE", "TMUX", "WT_SESSION"}

// Styles use the terminal’s own 16 colours, so the palette relmu sets is the one it prints in.
var (
	styleHeading = lipgloss.NewStyle().Bold(true)
	styleLabel   = lipgloss.NewStyle().Foreground(lipgloss.Blue)
	styleFail    = lipgloss.NewStyle().Foreground(lipgloss.Red).Bold(true)
	stylePass    = lipgloss.NewStyle().Foreground(lipgloss.Green)
	styleDim     = lipgloss.NewStyle().Faint(true)
)

// profile picks one stream’s colour profile: --color, then RELMU_NO_COLOR, NO_COLOR, FORCE_COLOR, then the terminal.
func (a *app) profile(w io.Writer) (colorprofile.Profile, string) {
	var environ []string
	for _, k := range colorEnv {
		if v := a.getenv(k); v != "" {
			environ = append(environ, k+"="+v)
		}
	}
	detected := colorprofile.Detect(w, environ)
	switch {
	case a.colorMode == "never":
		return min(detected, colorprofile.ASCII), "--color never"
	case a.colorMode == "always":
		return max(colorprofile.Env(environ), colorprofile.ANSI), "--color always"
	case a.getenv("RELMU_NO_COLOR") != "":
		return min(detected, colorprofile.ASCII), "RELMU_NO_COLOR"
	case a.getenv("NO_COLOR") != "":
		return min(detected, colorprofile.ASCII), "NO_COLOR"
	}
	switch force := a.getenv(forceColor); force {
	case "":
		return detected, "terminal"
	case "2":
		return colorprofile.ANSI256, forceColor
	case "3":
		return colorprofile.TrueColor, forceColor
	default:
		return max(colorprofile.Env(environ), colorprofile.ANSI), forceColor
	}
}

// applyColor sets the profile of stdout and stderr separately; --format other than human strips stdout.
func (a *app) applyColor() {
	a.stdout.Profile, a.outWhy = a.profile(a.stdout.Forward)
	a.stderr.Profile, a.errWhy = a.profile(a.stderr.Forward)
	if a.structured() || a.tsv() {
		a.stdout.Profile, a.outWhy = colorprofile.NoTTY, "--format "+a.format
	}
	a.log.Debug("colour profiles", "stdout", a.stdout.Profile, "stdoutReason", a.outWhy, "stderr", a.stderr.Profile, "stderrReason", a.errWhy)
}

// nbsp and nbsp4 pad swatches and chips with spaces word-wrapping never breaks at.
const (
	nbsp  = "\u00a0"
	nbsp4 = nbsp + nbsp + nbsp + nbsp
)

// swatch is a block of c for stdout, downsampled by its profile; empty where stdout shows no colour.
func (a *app) swatch(c color.Color) string {
	if a.stdout.Profile <= colorprofile.ASCII {
		return ""
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(c.Hex())).Render(nbsp4) + nbsp
}

// table prints rows aligned by display width, word-wrapping the widest column past the terminal width, or tab-separated with --format tsv.
func (a *app) table(rows [][]string, style func(row, col int) lipgloss.Style) {
	if a.tsv() {
		for _, r := range rows {
			fmt.Fprintln(a.stdout, strings.Join(r, "\t"))
		}
		return
	}
	render := func(rows [][]string) string {
		return table.New().Rows(rows...).BorderTop(false).BorderBottom(false).BorderLeft(false).
			BorderRight(false).BorderColumn(false).BorderHeader(false).BorderRow(false).
			StyleFunc(func(row, col int) lipgloss.Style {
				s := lipgloss.NewStyle().PaddingLeft(2)
				if style != nil {
					s = style(row, col).PaddingLeft(2)
				}
				return s
			}).Render()
	}
	out := render(rows)
	if cols := a.columns(); cols > 0 && lipgloss.Width(out) > cols {
		rows = wrapWidest(rows, lipgloss.Width(out)-cols)
		a.log.Debug("table wraps", "width", lipgloss.Width(out), "columns", cols)
		out = render(rows)
	}
	for line := range strings.Lines(out) {
		fmt.Fprintln(a.stdout, strings.TrimRight(line, " \n"))
	}
}

// minWrap is the narrowest a wrapped column gets; a word longer than it still stays whole.
const minWrap = 12

// wrapWidest word-wraps the last column, then the widest others, until the table shrinks by over display cells; a word stays whole.
func wrapWidest(rows [][]string, over int) [][]string {
	widths := map[int]int{}
	last := 0
	for _, r := range rows {
		last = max(last, len(r)-1)
		for i, c := range r {
			widths[i] = max(widths[i], lipgloss.Width(c))
		}
	}
	out := make([][]string, len(rows))
	for i, r := range rows {
		out[i] = slices.Clone(r)
	}
	for over > 0 {
		col := last
		if widths[last] <= minWrap {
			for i, w := range widths {
				if w > widths[col] {
					col = i
				}
			}
		}
		if widths[col] <= minWrap {
			return out
		}
		limit := max(widths[col]-over, minWrap)
		over -= widths[col] - limit
		widths[col] = limit
		for _, r := range out {
			if col < len(r) {
				r[col] = ansi.Wordwrap(r[col], limit, "")
			}
		}
	}
	return out
}

// columns is the width tables wrap to: COLUMNS, else the stdout terminal’s width, else 0 for no wrapping.
func (a *app) columns() int {
	if a.width > 0 {
		return a.width
	}
	if n, err := strconv.Atoi(a.getenv("COLUMNS")); err == nil && n > 0 {
		return n
	}
	if f, ok := a.stdout.Forward.(*os.File); ok && isTTY(f) {
		if w, _, err := term.GetSize(f.Fd()); err == nil {
			return w
		}
	}
	return 0
}

// labelled styles the first column of a table as labels.
func labelled(_, col int) lipgloss.Style {
	if col == 0 {
		return styleLabel
	}
	return lipgloss.NewStyle()
}
