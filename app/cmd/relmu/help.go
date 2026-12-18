// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
)

// helpName is the name of the help command and flag.
const helpName = "help"

// toolGroup is the help group of the commands about relmu itself.
const toolGroup = "tool"

// commonFlag marks a flag the concise help lists and the full help lists first.
const commonFlag = "relmu-common"

// docsBase is the public docs page the help links, one anchor per command.
const docsBase = "https://github.com/damian-buho/relmu/blob/main/docs/"

// argAnnotation names the value a flag takes in help, where pflag’s backquote convention would repeat it.
const argAnnotation = "relmu-arg"

// wordsAnnotation lists the glossary terms a command’s full help defines.
const wordsAnnotation = "relmu-words"

// explains makes the full help of c define each named glossary term.
func explains(c *cobra.Command, terms ...string) *cobra.Command {
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations[wordsAnnotation] = strings.Join(terms, ",")
	return c
}

// examples lays out help examples: a comment saying what each does, then the command.
func exampleLines(pairs ...string) string {
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("  # " + pairs[i] + "\n  " + pairs[i+1])
	}
	return b.String()
}

// firstSentence is a definition up to its first full stop.
func firstSentence(s string) string {
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}

// argName sets the value name the help shows after a flag.
func argName(fs *pflag.FlagSet, flag, name string) {
	_ = fs.SetAnnotation(flag, argAnnotation, []string{name})
}

// common marks the named flags of c as the ones worth knowing first.
func common(c *cobra.Command, names ...string) *cobra.Command {
	for _, n := range names {
		f := c.Flags().Lookup(n)
		if f == nil {
			f = c.PersistentFlags().Lookup(n)
		}
		if f.Annotations == nil {
			f.Annotations = map[string][]string{}
		}
		f.Annotations[commonFlag] = []string{annotationOn}
	}
	return c
}

// ownHelp replaces cobra’s English help, usage and flag errors on every command under root.
func (a *app) ownHelp(root *cobra.Command) {
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpFunc(func(c *cobra.Command, _ []string) {
		a.applyColor()
		fmt.Fprint(a.stdout, a.helpText(c, false))
	})
	root.SetUsageFunc(func(c *cobra.Command) error {
		fmt.Fprint(a.stderr, a.helpText(c, true))
		return nil
	})
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return usageErr("%s: %s.\nRun %s --help for every flag.", c.CommandPath(), flagMessage(err), c.CommandPath())
	})
	common(root, "format", "quiet")
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		c.Flags().BoolP(helpName, "h", false, i18n.T("show this help"))
		a.guard(c)
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}

// flagMessage words a pflag parse failure in the user’s language.
func flagMessage(err error) string {
	var missing *pflag.NotExistError
	var empty *pflag.ValueRequiredError
	var invalid *pflag.InvalidValueError
	var syntax *pflag.InvalidSyntaxError
	switch {
	case errors.As(err, &missing) && missing.GetSpecifiedShortnames() != "":
		return i18n.Tf("no flag -%s", missing.GetSpecifiedName())
	case errors.As(err, &missing):
		return i18n.Tf("no flag --%s", missing.GetSpecifiedName())
	case errors.As(err, &empty):
		return i18n.Tf("--%s needs a value", empty.GetFlag().Name)
	case errors.As(err, &invalid) && errors.Is(err, errFlagTwice):
		return i18n.Tf("--%s is given twice; pass it once", invalid.GetFlag().Name)
	case errors.As(err, &invalid):
		return i18n.Tf("--%s can’t take %q", invalid.GetFlag().Name, invalid.GetValue())
	case errors.As(err, &syntax):
		return i18n.Tf("can’t read %q as a flag", syntax.GetSpecifiedFlag())
	}
	return err.Error()
}

// errFlagTwice marks a flag the command line gives more than once.
var errFlagTwice = errors.New("flag given twice")

// onceString is a string flag that refuses a second value instead of letting the last win.
type onceString struct {
	value *string
	set   bool
}

func (o *onceString) String() string {
	if o.value == nil {
		return ""
	}
	return *o.value
}

func (o *onceString) Type() string { return "string" }

func (o *onceString) Set(s string) error {
	if o.set {
		return errFlagTwice
	}
	o.set = true
	*o.value = s
	return nil
}

// rootRun prints the concise help, or names the unknown command and the nearest ones.
func (a *app) rootRun(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		text := a.helpText(cmd, true)
		if hint := a.useHint(examples.Scheme+"dusk", i18n.T("relmu found %s here; try it with an example palette:")); hint != nil {
			text += "\n" + strings.Join(hint, "\n") + "\n"
		}
		_, err := fmt.Fprint(a.stdout, text)
		return err
	}
	a.log.Debug("unknown command", "command", args[0])
	if near := cmd.SuggestionsFor(args[0]); len(near) > 0 {
		return usageErr("relmu has no command %q. Did you mean %s?\nRun relmu --help to see every command.", args[0], strings.Join(near, ", "))
	}
	return usageErr("relmu has no command %q.\nRun relmu --help to see every command.", args[0])
}

// placeholders are the <argument> names of a command’s Use line.
func placeholders(c *cobra.Command) []string {
	var out []string
	for _, f := range strings.Fields(c.Use)[1:] {
		if strings.HasPrefix(f, "<") {
			out = append(out, strings.TrimSuffix(strings.Trim(f, "."), ">")[1:])
		}
	}
	return out
}

// guard turns an arity mistake into the command’s own help, or a prompt for what is missing when interactive.
func (a *app) guard(c *cobra.Command) {
	check, run := c.Args, c.RunE
	if check == nil || run == nil || !c.HasParent() {
		return
	}
	c.Args = func(cmd *cobra.Command, args []string) error {
		err := check(cmd, args)
		if err != nil && (!a.canPrompt() || len(args) >= len(placeholders(cmd))) {
			return a.arityErr(cmd, args)
		}
		return nil
	}
	c.RunE = func(cmd *cobra.Command, args []string) error {
		for check(cmd, args) != nil {
			names := placeholders(cmd)
			if !a.canPrompt() || len(args) >= len(names) {
				return a.arityErr(cmd, args)
			}
			v, err := a.prompt(cmd.Context(), names[len(args)])
			if err != nil {
				return err
			}
			a.log.Debug("prompted", "command", cmd.Name(), "argument", names[len(args)], "value", v)
			args = append(args, v)
		}
		return run(cmd, args)
	}
}

// arityErr is the concise help for no arguments at all, else what the command needs and how to see more.
func (a *app) arityErr(cmd *cobra.Command, args []string) error {
	path := cmd.CommandPath()
	shape := strings.TrimSpace(strings.TrimPrefix(cmd.Use, cmd.Name()))
	a.log.Debug("arity", "command", path, "want", shape, "got", len(args))
	if shape == "" {
		return usageErr("%s takes no arguments (got %d).\nRun %s --help for every flag.", path, len(args), path)
	}
	if len(args) == 0 {
		return &exitError{code: exitUsage, err: errors.New(a.helpText(cmd, true) + i18n.Tf("%s needs %s.", path, shape))}
	}
	return usageErr("%s needs %s (got %d).\nUsage: %s\nRun %s --help for every flag.", path, shape, len(args), cmd.UseLine(), path)
}

// helpText is a command’s help: description, examples, usage, commands, flags and links; concise keeps the first four parts short.
func (a *app) helpText(c *cobra.Command, concise bool) string {
	var b strings.Builder
	section := func(title string) { b.WriteString("\n" + styleHeading.Render(title) + "\n") }
	desc := c.Long
	if desc == "" || concise {
		desc = c.Short + "."
	}
	b.WriteString(desc + "\n")
	if words := c.Annotations[wordsAnnotation]; words != "" && !concise {
		section(i18n.T("Words used here:"))
		var rows [][2]string
		for _, w := range strings.Split(words, ",") {
			t, _ := lookup(w)
			rows = append(rows, [2]string{styleLabel.Render(t.Name), firstSentence(t.Definition)})
		}
		b.WriteString(aligned(rows))
		b.WriteString(i18n.T("relmu glossary <word> says more.") + "\n")
	}
	if c.Example != "" {
		section(i18n.T("Examples:"))
		lines := strings.Split(c.Example, "\n")
		if concise {
			lines = lines[:min(4, len(lines))]
		}
		b.WriteString(strings.Join(lines, "\n") + "\n")
	}
	section(i18n.T("Usage:"))
	if c.HasAvailableSubCommands() {
		b.WriteString("  " + c.CommandPath() + " <" + i18n.T("command") + "> [" + i18n.T("flags") + "]\n")
	} else {
		b.WriteString("  " + c.UseLine() + "\n")
	}
	if len(c.Aliases) > 0 {
		section(i18n.T("Aliases:"))
		b.WriteString("  " + strings.Join(c.Aliases, ", ") + "\n")
	}
	if !concise && c.HasAvailableSubCommands() {
		if len(c.Groups()) == 0 {
			section(i18n.T("Commands:"))
			b.WriteString(aligned(commandRows(c, "")))
		}
		for _, g := range c.Groups() {
			section(g.Title)
			b.WriteString(aligned(commandRows(c, g.ID)))
		}
	}
	hidden := ""
	if c.Annotations[textOnlyAnnotation] != "" {
		hidden = "format"
	}
	local, inherited := flagRows(c.LocalFlags(), concise, ""), flagRows(c.InheritedFlags(), concise, hidden)
	if concise {
		local = append(local, inherited...)
		if len(local) > 0 {
			section(i18n.T("Common flags:"))
			b.WriteString(aligned(local))
		}
		b.WriteString("\n" + i18n.Tf("Run %s --help for every flag.", c.CommandPath()) + "\n")
		return b.String()
	}
	if len(local) > 0 {
		section(i18n.T("Flags:"))
		b.WriteString(aligned(local))
	}
	if len(inherited) > 0 {
		section(i18n.T("Global flags:"))
		b.WriteString(aligned(inherited))
	}
	if c.Name() != helpName {
		section(i18n.T("Documentation:"))
		b.WriteString("  " + docsLink(c) + "\n")
	}
	section(i18n.T("Report a bug:"))
	b.WriteString("  " + issuesURL + "\n")
	if c.HasAvailableSubCommands() {
		b.WriteString("\n" + i18n.Tf("Run %s <command> --help for a command’s flags.", c.CommandPath()) + "\n")
	}
	return b.String()
}

// docsLink is the usage page in the active language, at the command’s own anchor.
func docsLink(c *cobra.Command) string {
	page := docsBase + "USAGE.md"
	if lang := i18n.Lang(); lang != "en" {
		page = docsBase + lang + "/USAGE.md"
	}
	if !c.HasParent() {
		return page
	}
	return page + "#" + strings.ReplaceAll(c.CommandPath(), " ", "-")
}

// commandRows lists the subcommands of c in group, with their one-line description.
func commandRows(c *cobra.Command, group string) [][2]string {
	var rows [][2]string
	for _, sub := range c.Commands() {
		if sub.GroupID == group && (sub.IsAvailableCommand() || sub.Name() == helpName) {
			rows = append(rows, [2]string{styleLabel.Render(sub.Name()), sub.Short})
		}
	}
	return rows
}

// flagRows lists flags as label and usage, common ones first; concise keeps only the common ones and skip omits one.
func flagRows(fs *pflag.FlagSet, concise bool, skip string) [][2]string {
	var first, rest [][2]string
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == skip {
			return
		}
		_, isCommon := f.Annotations[commonFlag]
		if concise && !isCommon {
			return
		}
		name, usage := pflag.UnquoteUsage(f)
		label := "    --" + f.Name
		if f.Shorthand != "" {
			label = "-" + f.Shorthand + ", --" + f.Name
		}
		if v, ok := f.Annotations[argAnnotation]; ok {
			name = v[0]
		}
		if name != "" {
			label += " " + name
		}
		if !slices.Contains([]string{"", "false", "0", "[]", "map[]", "0s"}, f.DefValue) {
			usage += " " + i18n.Tf("(default %s)", f.DefValue)
		}
		row := [2]string{styleLabel.Render(label), usage}
		if isCommon {
			first = append(first, row)
		} else {
			rest = append(rest, row)
		}
	})
	return append(first, rest...)
}

// aligned indents rows and pads the first column to its widest display width.
func aligned(rows [][2]string) string {
	width := 0
	for _, r := range rows {
		width = max(width, lipgloss.Width(r[0]))
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString("  " + r[0] + strings.Repeat(" ", width-lipgloss.Width(r[0])+2) + r[1] + "\n")
	}
	return b.String()
}

// helpCmd is `relmu help [command]`.
func (a *app) helpCmd(root *cobra.Command) *cobra.Command {
	return textOnly(&cobra.Command{
		Use:   "help [command|term]",
		Short: i18n.T("Show the help of relmu or of one command, or explain a word"),
		Example: exampleLines(
			i18n.T("every flag and example of build"), "relmu help build",
			i18n.T("what a word means, as relmu glossary says"), "relmu help tone"),
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, rest, err := root.Find(args)
			if err != nil || len(rest) > 0 {
				if t, ok := lookup(strings.Join(args, " ")); ok {
					a.log.Debug("help on a term", "term", t.Name)
					return a.printTerms([]entry{t})
				}
				return usageErr("relmu has no command or glossary entry %q.\nRun relmu --help to see every command, relmu glossary every word.", strings.Join(args, " "))
			}
			a.log.Debug("help", "command", c.CommandPath())
			return c.Help()
		},
	})
}

// completionCmd prints the bash, zsh or fish completion script.
func (a *app) completionCmd(root *cobra.Command) *cobra.Command {
	return textOnly(&cobra.Command{
		Use:   "completion <shell>",
		Short: i18n.T("Print the tab-completion script for bash, zsh or fish"),
		Long: i18n.T("Print the tab-completion script for bash, zsh or fish.") + "\n\n" +
			i18n.T("bash: add the line below to ~/.bashrc (needs the bash-completion package).") + "\n" +
			"  source <(relmu completion bash)\n\n" +
			i18n.T("zsh: add the line below to ~/.zshrc, after compinit.") + "\n" +
			"  source <(relmu completion zsh)\n\n" +
			i18n.T("fish: add the line below to ~/.config/fish/config.fish.") + "\n" +
			"  relmu completion fish | source",
		Example: exampleLines(
			i18n.T("install for bash, loaded in every new shell"), "relmu completion bash > ~/.local/share/bash-completion/completions/relmu",
			i18n.T("install for zsh, into the first directory of fpath"), "relmu completion zsh > \"${fpath[1]}/_relmu\"",
			i18n.T("install for fish, loaded in every new shell"), "relmu completion fish > ~/.config/fish/completions/relmu.fish"),
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{shellBash, shellZsh, shellFish},
		RunE: func(_ *cobra.Command, args []string) error {
			a.log.Debug("completion", "shell", args[0])
			switch args[0] {
			case shellBash:
				return root.GenBashCompletionV2(a.rawOut, true)
			case shellZsh:
				return root.GenZshCompletion(a.rawOut)
			case shellFish:
				return root.GenFishCompletion(a.rawOut, true)
			}
			return usageErr("relmu completes bash, zsh and fish, not %q.", args[0])
		},
	})
}
