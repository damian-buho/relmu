// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
)

// commandTimeout bounds each switcher command.
const commandTimeout = 10 * time.Second

// useOpts are the flags of relmu use.
type useOpts struct {
	apps         []string
	variant      string
	yes, dryRun  bool
	force        bool
	vocab, rules string
	targetsDir   string
}

func (a *app) useCmd() *cobra.Command {
	var o useOpts
	cmd := &cobra.Command{
		Use:   "use <palette>",
		Short: i18n.T("Theme your apps with a palette and switch them to it"),
		Long: i18n.T("Theme your apps with a palette and switch them to it.") + "\n\n" +
			i18n.T("use writes every variant of the palette as each app’s theme files, in the place the app reads them, and adds the palette and those targets to the host config, so a later relmu build rewrites them. Every target the host config already lists for the palette is rewritten too, keeping all its apps on the same theme; --for picks the apps added and switched. An example or pack palette is first copied to $XDG_CONFIG_HOME/relmu/palettes/ for you to edit; your own file stays where it is.") + "\n\n" +
			i18n.T("Then it switches each app to the first variant, or to --variant; apps that follow the system’s light or dark setting get both. Switching edits the app’s own config, so use asks once on a terminal; --yes switches without asking, --dry-run shows every change and makes none. Without --for, use offers the apps it finds on this machine, in table order (terminals, editors, graphics, shells), marking the ones with no config directory yet."),
		Example: exampleLines(
			i18n.T("theme kitty and Zed with your palette"), "relmu use ember.yaml --for kitty,zed --yes",
			i18n.T("theme every app found here"), "relmu use example:dusk --for all --yes",
			i18n.T("start from an example: copied to edit, then used"), "relmu use example:dusk --for ghostty --yes",
			i18n.T("switch to the light variant"), "relmu use ember.yaml --for kitty --variant light --yes",
			i18n.T("show what would change, change nothing"), "relmu use ember.yaml --for kitty,zed --dry-run",
			i18n.T("replace theme files relmu did not write"), "relmu use ember.yaml --for kitty --yes --force",
			i18n.T("with your own rule packs, targets and vocabulary"), "relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.use(cmd.Context(), args[0], o)
		},
	}
	cmd.Flags().StringSliceVar(&o.apps, "for", nil, i18n.T("the `apps` to add and switch, comma-separated, or all for every app found here (default: ask among the apps found)"))
	cmd.Flags().StringVar(&o.variant, "variant", "", i18n.T("the `variant` apps switch to (default: the first)"))
	cmd.Flags().BoolVarP(&o.yes, "yes", "y", false, i18n.T("switch the apps without asking"))
	cmd.Flags().BoolVarP(&o.dryRun, "dry-run", "n", false, i18n.T("say what would be written and switched, change nothing"))
	cmd.Flags().BoolVarP(&o.force, "force", "f", false, i18n.T("replace theme files relmu did not write, without asking"))
	cmd.Flags().StringVar(&o.vocab, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&o.rules, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&o.targetsDir, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	return textOnly(explains(common(cmd, "dry-run"), "palette", "variant", "pack", "host config", "target", "rule pack", "vocabulary"))
}

// use themes the chosen apps with the palette at ref and switches them to it.
func (a *app) use(ctx context.Context, ref string, o useOpts) error {
	reg, err := a.registry(o.targetsDir)
	if err != nil {
		return err
	}
	apps, err := a.chooseApps(ctx, format.AppsOf(reg), o.apps)
	if errors.Is(err, errCancelled) {
		return nil
	}
	if err != nil {
		return err
	}
	name, dest, data, copied, err := a.usePalette(ref)
	if err != nil {
		return err
	}
	p, err := a.parsePalette(data, dest)
	if err != nil {
		return badInput(err)
	}
	active, err := activeVariant(p, o.variant)
	if err != nil {
		return err
	}
	opt, err := a.engine(o.vocab, o.rules)
	if err != nil {
		return err
	}
	theme, themes, themeIn, err := a.resolve(p, opt, dest)
	if err != nil {
		return err
	}
	var targets []hostconfig.Target
	plans := map[string]switchPlan{}
	for _, app := range apps {
		t, plan, err := a.planApp(reg, app, name, theme.Name, themeIn, active)
		if err != nil {
			return err
		}
		targets = append(targets, t)
		plans[app.Name] = plan
	}
	cfgPath := hostconfig.DefaultPath(a.getenv)
	old, err := os.ReadFile(filepath.Clean(cfgPath))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return badInput(err)
	}
	add := func(old []byte) ([]byte, error) {
		return hostconfig.Add(old, name, hostconfig.PaletteRef{Path: tilde(dest, a.getenv("HOME"))}, targets)
	}
	next, err := add(old)
	if err != nil {
		return badInput(fmt.Errorf("%s: %w", cfgPath, err))
	}
	cfg, err := hostconfig.Parse(next, cfgPath, a.getenv)
	if err != nil {
		return badInput(err)
	}
	outs, err := a.renderConfig(cfg, cfgPath, dest, o.targetsDir, "", p, themeIn)
	if err != nil {
		return err
	}
	report, err := a.check(theme, themes, dest, "")
	if err != nil {
		return err
	}
	if report.Failures > 0 {
		a.buildSummary(report, ref)
		fmt.Fprintln(a.stderr, i18n.Tf("Nothing was written: fix the problems above in %s, then run relmu use again.", dest))
		return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
	}
	if copied != nil {
		if err := a.copyPalette(dest, copied, o.dryRun); err != nil {
			return err
		}
	}
	changed, err := updateFile(cfgPath, true, o.dryRun, add)
	a.log.Debug("host config", "file", cfgPath, "palette", name, "targets", len(targets), "changed", changed, "error", err)
	if err != nil {
		return err
	}
	if !a.quiet {
		say := i18n.Tf("added %s and its apps to %s", name, cfgPath)
		switch {
		case !changed:
			say = i18n.Tf("%s already lists %s and its apps", cfgPath, name)
		case o.dryRun:
			say = i18n.Tf("would add %s and its apps to %s", name, cfgPath)
		}
		fmt.Fprintln(a.stderr, say)
	}
	changedTargets, err := a.writeTargets(ctx, outs, o.force, o.dryRun)
	if err != nil {
		return err
	}
	if !a.quiet {
		var others []string
		for _, t := range cfg.ForPalette(name) {
			if changedTargets[t.Name] && !slices.ContainsFunc(targets, func(x hostconfig.Target) bool { return x.Name == t.Name }) {
				others = append(others, t.Name)
			}
		}
		if len(others) > 0 {
			if o.dryRun {
				fmt.Fprintln(a.stderr, i18n.Tf("would also rewrite the other targets of %s: %s", name, strings.Join(others, ", ")))
			} else {
				fmt.Fprintln(a.stderr, i18n.Tf("also rewrote the other targets of %s: %s", name, strings.Join(others, ", ")))
			}
		}
	}
	return a.switchApps(ctx, apps, plans, active, o)
}

// allApps is the --for value that picks every app found here.
const allApps = "all"

// chooseApps resolves --for, or asks among the apps found here on a terminal; off one it is a usage error listing them.
func (a *app) chooseApps(ctx context.Context, known []format.App, names []string) ([]format.App, error) {
	byName := map[string]format.App{}
	for _, app := range known {
		byName[app.Name] = app
	}
	found := foundApps(known, a.getenv)
	a.log.Debug("apps", "known", len(known), "found", appNames(found), "asked", names)
	if slices.ContainsFunc(names, func(n string) bool { return strings.TrimSpace(n) == allApps }) {
		if len(found) == 0 {
			return nil, usageErr("Name the apps to theme with --for; relmu found none of %s here.", strings.Join(slices.Sorted(maps.Keys(byName)), ", "))
		}
		names = append(appNames(found), slices.DeleteFunc(slices.Clone(names), func(n string) bool { return strings.TrimSpace(n) == allApps })...)
		a.log.Debug("apps expanded", "all", len(found), "asked", names)
	}
	if len(names) == 0 {
		if !a.canPrompt() {
			if len(found) == 0 {
				return nil, usageErr("Name the apps to theme with --for; relmu found none of %s here.", strings.Join(slices.Sorted(maps.Keys(byName)), ", "))
			}
			return nil, usageErr("Name the apps to theme with --for. Found here: %s.", strings.Join(appLabels(found, a.getenv), ", "))
		}
		return a.pickApps(ctx, known, found)
	}
	var out []format.App
	for _, n := range names {
		app, ok := byName[strings.TrimSpace(n)]
		if !ok {
			return nil, usageErr("relmu themes no app %q. Apps: %s.", n, strings.Join(slices.Sorted(maps.Keys(byName)), ", "))
		}
		if !slices.ContainsFunc(out, func(e format.App) bool { return e.Name == app.Name }) {
			out = append(out, app)
		}
	}
	return out, nil
}

// foundApps are the known apps installed here, in table order.
func foundApps(known []format.App, getenv func(string) string) []format.App {
	var out []format.App
	for _, app := range known {
		if app.Found(getenv) {
			out = append(out, app)
		}
	}
	return out
}

// appLabels are the apps’ names, each marked when it is installed but not configured yet.
func appLabels(apps []format.App, getenv func(string) string) []string {
	out := make([]string, len(apps))
	for i, app := range apps {
		out[i] = app.Name
		if !app.Configured(getenv) {
			out[i] += " (" + i18n.T("no config yet") + ")"
		}
	}
	return out
}

// appNames are the apps’ names.
func appNames(apps []format.App) []string {
	out := make([]string, len(apps))
	for i, app := range apps {
		out[i] = app.Name
	}
	return out
}

// usePalette locates the palette: an example or pack palette is copied under the config directory (copied holds the bytes to write), a user file is used where it is.
func (a *app) usePalette(ref string) (name, dest string, data, copied []byte, err error) {
	if ref == "-" {
		return "", "", nil, nil, usageErr("relmu use needs a palette file to list in the host config, not stdin.")
	}
	file, err := a.palettePath(ref)
	if err != nil {
		return "", "", nil, nil, err
	}
	example, isExample := strings.CutPrefix(ref, examples.Scheme)
	if !isExample && !strings.HasPrefix(ref, pack.Scheme) {
		data, _, err := a.readInput(file)
		if err != nil {
			return "", "", nil, nil, badInput(err)
		}
		abs, err := filepath.Abs(file)
		return template.Slug(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))), abs, data, nil, err
	}
	src, _, err := a.readInput(file)
	if err != nil {
		return "", "", nil, nil, badInput(err)
	}
	name = example
	if !isExample {
		name = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}
	name = template.Slug(name)
	dest = filepath.Join(filepath.Dir(hostconfig.DefaultPath(a.getenv)), "palettes", name+".yaml")
	if mine, err := os.ReadFile(filepath.Clean(dest)); err == nil {
		a.log.Debug("palette copy exists, kept", "ref", ref, "file", dest)
		if !a.quiet {
			fmt.Fprintln(a.stderr, i18n.Tf("using your copy %s", dest))
		}
		return name, dest, mine, nil, nil
	}
	out := examples.Unlicensed(src)
	return name, dest, out, out, nil
}

// copyPalette writes the palette copy the user will edit.
func (a *app) copyPalette(dest string, data []byte, dryRun bool) error {
	_, err := updateFile(dest, true, dryRun, func([]byte) ([]byte, error) { return data, nil })
	a.log.Debug("palette copied", "file", dest, "dryRun", dryRun, "error", err)
	switch {
	case err != nil:
		return err
	case a.quiet:
	case dryRun:
		fmt.Fprintln(a.stderr, i18n.Tf("would copy the palette to %s", dest))
	default:
		fmt.Fprintln(a.stderr, i18n.Tf("copied the palette to %s; edit it there", dest))
	}
	return nil
}

// activeVariant is the variant named by want, else the palette’s first.
func activeVariant(p *palette.Palette, want string) (string, error) {
	if want == "" {
		return p.Variants[0].Key, nil
	}
	if _, ok := p.Variants.Get(want); !ok {
		names := make([]string, len(p.Variants))
		for i, v := range p.Variants {
			names[i] = v.Key
		}
		return "", usageErr("The palette has no variant %q; it has %s.", want, strings.Join(names, ", "))
	}
	return want, nil
}

// switchPlan is what switching one app to a variant needs: each variant’s theme name and file.
type switchPlan struct {
	titles, files map[string]string
	kinds         map[string]string
	output        string
	order         []string
}

// planApp is the host-config target writing every variant for app, and where each variant’s theme lands.
func (a *app) planApp(reg *format.Registry, app format.App, name, title string, themeIn func(*color.RGBSpace) (*palette.Theme, error), active string) (hostconfig.Target, switchPlan, error) {
	e, err := reg.Exporter(app.Format)
	if err != nil {
		return hostconfig.Target{}, switchPlan{}, err
	}
	theme, err := themeIn(format.GamutOf(e))
	if err != nil {
		return hostconfig.Target{}, switchPlan{}, err
	}
	files, err := e.Export(theme)
	if err != nil {
		return hostconfig.Target{}, switchPlan{}, badInput(fmt.Errorf("%s: %w", app.Name, err))
	}
	dir := format.Expand(app.Themes, a.getenv)
	output := dir
	if len(files) == 1 {
		output = filepath.Join(dir, filepath.FromSlash(slices.Collect(maps.Keys(files))[0]))
	}
	plan := switchPlan{titles: map[string]string{}, files: map[string]string{}, kinds: map[string]string{}, output: output}
	for _, v := range theme.Variants {
		sub := *theme
		sub.Variants = []*palette.Variant{v}
		one, err := e.Export(&sub)
		if err != nil {
			return hostconfig.Target{}, switchPlan{}, badInput(fmt.Errorf("%s: %w", app.Name, err))
		}
		file := output
		if len(files) > 1 && len(one) > 0 {
			file = filepath.Join(dir, filepath.FromSlash(slices.Sorted(maps.Keys(one))[0]))
		}
		plan.titles[v.Name] = strings.ReplaceAll(title+" "+template.Title(v.Name), "\n", " ")
		plan.files[v.Name], plan.kinds[v.Name] = file, v.Kind
		plan.order = append(plan.order, v.Name)
	}
	a.log.Debug("app planned", "app", app.Name, "format", app.Format, "output", output, "files", len(files), "active", active)
	t := hostconfig.Target{Name: name + "-" + app.Name, Palette: name, Variant: hostconfig.AllVariants, Format: app.Format, Output: tilde(output, a.getenv("HOME"))}
	return t, plan, nil
}

// pairFor is the dark and the light variant an auto-switching app wires: active for its kind, the first of the other kind.
func (s switchPlan) pairFor(active string) (dark, light string) {
	for _, v := range s.order {
		switch {
		case s.kinds[v] == palette.KindDark && dark == "":
			dark = v
		case s.kinds[v] == palette.KindLight && light == "":
			light = v
		}
	}
	if s.kinds[active] == palette.KindDark {
		dark = active
	} else {
		light = active
	}
	return dark, light
}

// tilde writes path under home as ~/…
func tilde(path, home string) string {
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok && home != "" {
		return "~/" + filepath.ToSlash(rest)
	}
	return path
}

// switchChange is one edit that switches an app: a line in a file, a JSON key or a command.
type switchChange struct {
	app  format.App
	what string
	done string
	do   func(dryRun bool) (bool, error)
}

// switchApps asks once, then switches every app relmu knows how to; for the others it prints the step.
func (a *app) switchApps(ctx context.Context, apps []format.App, plans map[string]switchPlan, active string, o useOpts) error {
	var changes []switchChange
	var manual []string
	for _, app := range apps {
		plan := plans[app.Name]
		c := a.switcher(app, plan, active)
		a.log.Debug("switch", "app", app.Name, "auto", app.Auto, "switcher", c != nil)
		if c == nil {
			manual = append(manual, i18n.Tf("to switch %s: %s", app.Title, app.SwitchStep(plan.titles[active], plan.files[active])))
			continue
		}
		changes = append(changes, *c)
	}
	ok := o.yes || o.dryRun
	if !ok && len(changes) > 0 && a.canPrompt() {
		var err error
		if ok, err = a.confirm(ctx, i18n.Tf("Switch %s to %s now? [y/N]", joinAnd(changeTitles(changes)), active)); err != nil {
			return err
		}
	}
	for _, c := range changes {
		if !ok {
			manual = append(manual, i18n.Tf("to switch %s: %s", c.app.Title, c.what))
			continue
		}
		changed, err := c.do(o.dryRun)
		if err != nil {
			return fmt.Errorf("%s: %w", c.app.Name, err)
		}
		a.log.Debug("switched", "app", c.app.Name, "changed", changed, "dryRun", o.dryRun)
		switch {
		case a.quiet:
		case !changed:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: already switched", c.app.Name))
		case o.dryRun:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: would %s", c.app.Name, c.what))
		default:
			fmt.Fprintln(a.stderr, c.app.Name+": "+c.done)
		}
	}
	if !ok && len(changes) > 0 && !a.quiet {
		fmt.Fprintln(a.stderr, i18n.T("Not switched: run again with --yes, or switch by hand:"))
	}
	if !a.quiet {
		for _, m := range manual {
			fmt.Fprintln(a.stderr, "  "+m)
		}
	}
	if !ok && len(changes) > 0 {
		return &exitError{code: exitUsage, err: errors.New(i18n.T("switching apps needs --yes off a terminal"))}
	}
	return nil
}

// changeTitles are the apps’ titles.
func changeTitles(cs []switchChange) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.app.Title
	}
	return out
}

// switcher is how relmu switches app itself, or nil when it only prints the step.
func (a *app) switcher(app format.App, plan switchPlan, active string) *switchChange {
	cfg := func(p string) string { return format.Expand(p, a.getenv) }
	title, file := plan.titles[active], plan.files[active]
	dark, light := plan.pairFor(active)
	both := app.Auto && dark != "" && light != ""
	switch app.Name {
	case "kitty":
		return a.lineChange(app, cfg("$XDG_CONFIG_HOME/kitty/kitty.conf"), "include "+file)
	case "ghostty":
		line := "theme = " + title
		if both {
			line = "theme = light:" + plan.titles[light] + ",dark:" + plan.titles[dark]
		}
		conf := cfg("$XDG_CONFIG_HOME/ghostty/config.ghostty")
		if _, err := os.Stat(conf); err != nil {
			conf = cfg("$XDG_CONFIG_HOME/ghostty/config")
		}
		return a.lineChange(app, conf, line)
	case "dircolors":
		rc := shellRC(a.getenv)
		if rc == "" {
			return nil
		}
		return a.lineChange(app, rc, `eval "$(dircolors `+shellQuote(file)+`)"`)
	case "zed":
		value, _ := json.Marshal(title)
		if both {
			value, _ = json.Marshal(map[string]string{"mode": "system", "light": plan.titles[light], "dark": plan.titles[dark]})
		}
		return a.jsonChange(app, cfg("$XDG_CONFIG_HOME/zed/settings.json"), string(value))
	case "opencode":
		value, _ := json.Marshal(strings.TrimSuffix(filepath.Base(plan.output), filepath.Ext(plan.output)))
		conf := cfg("$XDG_CONFIG_HOME/opencode/opencode.jsonc")
		if _, err := os.Stat(conf); err != nil {
			conf = cfg("$XDG_CONFIG_HOME/opencode/opencode.json")
		}
		return a.jsonChange(app, conf, string(value))
	case "konsole":
		return a.konsoleChange(app, title)
	}
	return nil
}

// konsoleKey is the Konsole profile key naming its colour scheme.
const konsoleKey = "ColorScheme"

// useMarker heads the line relmu use owns in an app’s config.
const useMarker = "# relmu use: "

// lineChange keeps one marked line in conf: the line after the app’s marker, appended with it when missing.
func (a *app) lineChange(app format.App, conf, line string) *switchChange {
	return &switchChange{app: app, what: i18n.Tf("add %s to %s", line, conf), done: i18n.Tf("switched: added %s to %s", line, conf), do: func(dryRun bool) (bool, error) {
		return updateFile(conf, true, dryRun, func(old []byte) ([]byte, error) { return markLine(old, useMarker+app.Name, line), nil })
	}}
}

// markLine replaces the line after marker, or appends marker and line.
func markLine(old []byte, marker, line string) []byte {
	lines := strings.Split(string(old), "\n")
	if i := slices.Index(lines, marker); i >= 0 && i+1 < len(lines) {
		lines[i+1] = line
		return []byte(strings.Join(lines, "\n"))
	}
	out := bytes.TrimRight(old, "\n")
	if len(out) > 0 {
		out = append(out, '\n', '\n')
	}
	return append(out, []byte(marker+"\n"+line+"\n")...)
}

// jsonChange sets the top-level theme key of a JSONC settings file.
func (a *app) jsonChange(app format.App, conf, value string) *switchChange {
	return &switchChange{app: app, what: i18n.Tf("set \"theme\": %s in %s", value, conf), done: i18n.Tf("switched: \"theme\": %s in %s", value, conf), do: func(dryRun bool) (bool, error) {
		return updateFile(conf, true, dryRun, func(old []byte) ([]byte, error) { return format.SetJSONCKey(old, "theme", value) })
	}}
}

// konsoleChange sets the default profile’s colour scheme through kwriteconfig6, or is nil when KDE’s tools or a default profile are missing.
func (a *app) konsoleChange(app format.App, title string) *switchChange {
	_, errR := exec.LookPath("kreadconfig6")
	_, errW := exec.LookPath("kwriteconfig6")
	if errR != nil || errW != nil {
		a.log.Debug("konsole switch unavailable", "kreadconfig6", errR, "kwriteconfig6", errW)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "kreadconfig6", "--file", "konsolerc", "--group", "Desktop Entry", "--key", "DefaultProfile").Output()
	profile := strings.TrimSpace(string(out))
	a.log.Debug("konsole profile", "profile", profile, "error", err)
	if err != nil || profile == "" || !filepath.IsLocal(profile) {
		return nil
	}
	file := filepath.Join(format.Expand("$XDG_DATA_HOME/konsole", a.getenv), profile)
	return &switchChange{app: app, what: i18n.Tf("set %s=%s in %s", konsoleKey, title, file), done: i18n.Tf("switched: %s=%s in %s", konsoleKey, title, file), do: func(dryRun bool) (bool, error) {
		if dryRun {
			return true, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		defer cancel()
		out, err := exec.CommandContext(ctx, "kwriteconfig6", "--file", file, "--group", "Appearance", "--key", konsoleKey, title).CombinedOutput() // #nosec G204 -- argv without a shell: the profile file and the scheme relmu wrote
		a.log.Debug("kwriteconfig6", "file", file, "scheme", title, "output", string(out), "error", err)
		return err == nil, err
	}}
}

// Shell names as $SHELL and completion take them.
const (
	shellBash = "bash"
	shellZsh  = "zsh"
)

// annotationOn marks a cobra annotation set, and is the English yes a prompt takes.
const annotationOn = "yes"

// shellRC is the rc file of the user’s shell for zsh or bash, else empty.
func shellRC(getenv func(string) string) string {
	home := getenv("HOME")
	switch filepath.Base(getenv("SHELL")) {
	case shellZsh:
		if z := getenv("ZDOTDIR"); z != "" {
			return filepath.Join(z, ".zshrc")
		}
		return filepath.Join(home, ".zshrc")
	case shellBash:
		return filepath.Join(home, ".bashrc")
	}
	return ""
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// useHint is the translated header (one %s, the app) naming the first app found here, the relmu use line theming it with ref and the other apps found; nil when none is found.
func (a *app) useHint(ref, header string) []string {
	reg, err := a.registry("")
	if err != nil {
		a.log.Debug("use hint skipped", "palette", ref, "error", err)
		return nil
	}
	found := foundApps(format.AppsOf(reg), a.getenv)
	a.log.Debug("use hint", "palette", ref, "found", appNames(found))
	if len(found) == 0 {
		return nil
	}
	if strings.ContainsAny(ref, " '\"$\\`*?;&|<>()") {
		ref = shellQuote(ref)
	}
	lines := []string{fmt.Sprintf(header, labelApp(found[0], a.getenv)), "  relmu use " + ref + " --for " + found[0].Name}
	if len(found) > 1 {
		lines = append(lines, i18n.Tf("Also found: %s.", strings.Join(appLabels(found[1:], a.getenv), ", ")))
	}
	return lines
}

// labelApp is an app’s title, marked when it is installed but not configured yet.
func labelApp(app format.App, getenv func(string) string) string {
	if getenv == nil || app.Configured(getenv) {
		return app.Title
	}
	return app.Title + " (" + i18n.T("no config yet") + ")"
}
