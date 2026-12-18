// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
)

// canPrompt holds when stdin and stderr are terminals and --no-input is off.
func (a *app) canPrompt() bool {
	return !a.noInput && a.terminal(a.stdin) && a.terminal(a.stderr.Forward)
}

// promptModel asks for one argument on stderr.
type promptModel struct {
	input     textinput.Model
	cancelled bool
}

func (m promptModel) Init() tea.Cmd { return textinput.Blink }

func (m promptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "enter":
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m promptModel) View() tea.View { return tea.NewView(m.input.View() + "\n") }

// prompt reads one missing argument from the terminal; Esc or Ctrl-C cancels with the usage exit code.
func (a *app) prompt(ctx context.Context, name string) (string, error) {
	in := textinput.New()
	in.Prompt = styleLabel.Render(name) + ": "
	in.Focus()
	p := tea.NewProgram(promptModel{input: in}, tea.WithInput(a.stdin), tea.WithOutput(a.stderr.Forward), tea.WithContext(ctx), tea.WithColorProfile(a.stderr.Profile))
	m, err := p.Run()
	if err != nil {
		return "", err
	}
	pm := m.(promptModel)
	v := strings.TrimSpace(pm.input.Value())
	if pm.cancelled || v == "" {
		return "", usageErr("No %s given; nothing to do.", name)
	}
	return v, nil
}

// confirm asks a yes/no question on the terminal; only y or yes, in any case, is a yes.
func (a *app) confirm(ctx context.Context, question string) (bool, error) {
	in := textinput.New()
	in.Prompt = styleLabel.Render(question) + " "
	in.Focus()
	p := tea.NewProgram(promptModel{input: in}, tea.WithInput(a.stdin), tea.WithOutput(a.stderr.Forward), tea.WithContext(ctx), tea.WithColorProfile(a.stderr.Profile))
	m, err := p.Run()
	if err != nil {
		return false, err
	}
	pm := m.(promptModel)
	answer := strings.ToLower(strings.TrimSpace(pm.input.Value()))
	a.log.Debug("confirm", "question", question, "answer", answer, "cancelled", pm.cancelled)
	return !pm.cancelled && (answer == "y" || answer == annotationOn || answer == strings.ToLower(i18n.T("yes"))), nil
}

// spinModel turns a spinner on stderr until its job sends done.
type spinModel struct {
	spin  spinner.Model
	label string
}

type spinDone struct{}

func (m spinModel) Init() tea.Cmd { return m.spin.Tick }

func (m spinModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(spinDone); ok {
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.spin, cmd = m.spin.Update(msg)
	return m, cmd
}

func (m spinModel) View() tea.View { return tea.NewView(m.spin.View() + " " + m.label) }

// spin runs job under a spinner when stderr is a terminal and output is neither quiet nor verbose, else plainly.
func (a *app) spin(ctx context.Context, label string, job func() error) error {
	if a.quiet || a.verbose || !isTTY(a.stderr.Forward) {
		return job()
	}
	p := tea.NewProgram(spinModel{spinner.New(spinner.WithSpinner(spinner.Dot)), label},
		tea.WithInput(nil), tea.WithOutput(a.stderr.Forward), tea.WithContext(ctx), tea.WithoutSignalHandler(), tea.WithColorProfile(a.stderr.Profile))
	done := make(chan error, 1)
	go func() {
		done <- job()
		p.Send(spinDone{})
	}()
	_, err := p.Run()
	if errors.Is(err, tea.ErrProgramKilled) {
		a.log.Debug("spinner stopped", "label", label, "error", err)
		err = nil
	}
	return errors.Join(<-done, err)
}

// work runs a long job under a spinner on a terminal, else after saying once on stderr what it does; noProgress runs it plainly.
func (a *app) work(ctx context.Context, label string, job func() error) error {
	if a.noProgress {
		return job()
	}
	if !a.quiet && !a.verbose && !isTTY(a.stderr.Forward) {
		fmt.Fprintln(a.stderr, styleDim.Render(label))
	}
	return a.spin(ctx, label, job)
}

// interrupted is the message of a run stopped by Ctrl-C.
func interrupted() error {
	return &exitError{code: exitInterrupted, err: errors.New(i18n.T("Stopped."))}
}

// pickModel is a multi-select list: up and down move, space and a toggle, enter accepts.
type pickModel struct {
	items       []format.App
	chosen      []bool
	getenv      func(string) string
	cursor      int
	cancelled   bool
	interrupted bool
}

func (m pickModel) Init() tea.Cmd { return nil }

func (m pickModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "up", "k":
		m.cursor = (m.cursor + len(m.items) - 1) % len(m.items)
	case "down", "j", "tab":
		m.cursor = (m.cursor + 1) % len(m.items)
	case "space", " ", "x":
		m.chosen[m.cursor] = !m.chosen[m.cursor]
	case "a":
		all := true
		for _, on := range m.chosen {
			all = all && on
		}
		for i := range m.chosen {
			m.chosen[i] = !all
		}
	case "enter":
		return m, tea.Quit
	case "ctrl+c":
		m.interrupted = true
		return m, tea.Quit
	case "esc", "q":
		m.cancelled = true
		return m, tea.Quit
	}
	return m, nil
}

func (m pickModel) View() tea.View {
	var b strings.Builder
	b.WriteString(styleLabel.Render(i18n.T("Theme which apps? space picks, a all, enter accepts")) + "\n")
	for i, app := range m.items {
		mark, pointer := "[ ]", "  "
		if m.chosen[i] {
			mark = "[x]"
		}
		if i == m.cursor {
			pointer = "> "
		}
		fmt.Fprintf(&b, "%s%s %s (%s)\n", pointer, mark, labelApp(app, m.getenv), app.Name)
	}
	return tea.NewView(b.String())
}

// errCancelled ends a picker cancelled on purpose; the command stops quietly.
var errCancelled = errors.New("cancelled")

// pickApps asks which of the found apps to theme, none picked to start; a cancel ends quietly, none picked on accept is the usage exit code.
func (a *app) pickApps(ctx context.Context, known, found []format.App) ([]format.App, error) {
	items := found
	if len(items) == 0 {
		items = known
	}
	chosen := make([]bool, len(items))
	p := tea.NewProgram(pickModel{items: items, chosen: chosen, getenv: a.getenv}, tea.WithInput(a.stdin), tea.WithOutput(a.stderr.Forward), tea.WithContext(ctx), tea.WithColorProfile(a.stderr.Profile))
	m, err := p.Run()
	if err != nil {
		return nil, err
	}
	out, err := pickedApps(m.(pickModel))
	a.log.Debug("apps picked", "offered", len(items), "picked", appNames(out), "error", err)
	return out, err
}

// pickedApps is the picker’s result: a cancel is quiet, an interrupt keeps Ctrl-C’s code, and accepting nothing is a usage error.
func pickedApps(m pickModel) ([]format.App, error) {
	switch {
	case m.interrupted:
		return nil, interrupted()
	case m.cancelled:
		return nil, errCancelled
	}
	var out []format.App
	for i, app := range m.items {
		if m.chosen[i] {
			out = append(out, app)
		}
	}
	if len(out) == 0 {
		return nil, usageErr("No app picked; nothing to do.")
	}
	return out, nil
}
