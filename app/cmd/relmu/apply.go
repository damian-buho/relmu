// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// Shells relmu env writes variables for.
const (
	shellSh   = "sh"
	shellFish = "fish"
)

// hookWaitDelay bounds how long a timed-out hook may keep its output pipes open.
const hookWaitDelay = 2 * time.Second

// engineDirs are the vocabulary file, rule pack and declared target directories a build reads; empty means the defaults.
type engineDirs struct {
	vocabulary, rules, targets string
}

// built is one palette resolved and checked, its host-config targets rendered.
type built struct {
	origin string
	p      *palette.Palette
	theme  *palette.Theme
	report *palette.Report
	outs   []rendered
}

// buildPalette reads the palette ref names, resolves and checks it, and renders its host-config targets when targets is set; variant narrows it to one variant and cfg nil reads the host config.
func (a *app) buildPalette(ctx context.Context, ref string, targets bool, variant string, d engineDirs, cfg *hostconfig.Config) (*built, error) {
	file, err := a.palettePath(ref)
	if err != nil {
		return nil, err
	}
	data, origin, err := a.readInput(file)
	if err != nil {
		return nil, err
	}
	p, err := a.parsePalette(data, origin)
	if err != nil {
		return nil, badInput(err)
	}
	only := ""
	if variant != "" {
		name, ok := p.VariantNamed(variant)
		if !ok {
			if variant == palette.KindDark || variant == palette.KindLight {
				return nil, badInput(fmt.Errorf("palette %s has no %s variant", p.Name, variant))
			}
			return nil, badInput(fmt.Errorf("palette %s has no variant %q (it has %s, or ask for dark or light)", p.Name, variant, strings.Join(p.VariantNames(), ", ")))
		}
		only = name
	}
	b := &built{origin: origin, p: p}
	err = a.work(ctx, i18n.Tf("building %s…", origin), func() error {
		opt, err := a.engine(d.vocabulary, d.rules)
		if err != nil {
			return err
		}
		a.log.Debug("build", "palette", origin, "vocabulary", d.vocabulary, "packs", opt.Rules.Names())
		theme, themes, themeIn, err := a.resolve(p, opt, origin)
		if err != nil {
			return err
		}
		b.theme = theme
		if targets {
			cfgPath := hostconfig.DefaultPath(a.getenv)
			if cfg == nil {
				if cfg, cfgPath, err = a.hostConfig(); err != nil {
					return err
				}
			}
			if b.outs, err = a.renderConfig(cfg, cfgPath, origin, d.targets, only, p, themeIn); err != nil {
				return err
			}
		}
		b.report, err = a.check(theme, themes, origin, only)
		return err
	})
	return b, err
}

func (a *app) applyCmd() *cobra.Command {
	var d engineDirs
	var dryRun, force, noHooks bool
	var hookTimeout time.Duration
	cmd := &cobra.Command{
		Use:   "apply",
		Short: i18n.T("Build every palette of the host config and write all its targets"),
		Long: i18n.T("Build every palette of the host config and write all its targets.") + "\n\n" +
			i18n.T("apply builds each palette the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists with targets, renders every target, then writes them all. Nothing is written when any palette has text below its tier, when two targets would write the same file or the same marker region, or when a file relmu did not write would be replaced without --force.") + "\n\n" +
			i18n.T("After writing, apply runs the hooks of each target whose file changed, in config order. A hook sees every tag of the target’s variant as RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), plus RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET and RELMU_OUTPUT. Exits 8 when a hook fails or runs past --hook-timeout; the other hooks still run."),
		Example: exampleLines(
			i18n.T("theme every app the host config lists"), "relmu apply",
			i18n.T("say which files would change and which hooks would run, write nothing"), "relmu apply --dry-run",
			i18n.T("replace app files relmu did not write, without asking"), "relmu apply --force",
			i18n.T("write the files but run no hook"), "relmu apply --no-hooks",
			i18n.T("give slow hooks a minute each"), "relmu apply --hook-timeout 1m",
			i18n.T("with your own rule packs, targets and vocabulary"), "relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if hookTimeout <= 0 {
				return usageErr("--hook-timeout must be above zero, not %s.", hookTimeout)
			}
			cfg, cfgPath, err := a.hostConfig()
			if err != nil {
				return err
			}
			names := map[string]bool{}
			for _, t := range cfg.Targets {
				names[t.Palette] = true
			}
			if len(names) == 0 {
				a.log.Info("no targets", "config", cfgPath)
				if !a.quiet {
					fmt.Fprintln(a.stderr, i18n.Tf("%s lists no targets, so there is nothing to apply; relmu use <palette> --for <app> adds one.", cfgPath))
				}
				return nil
			}
			builds := map[string]*built{}
			var outs []rendered
			failures := 0
			for _, n := range slices.Sorted(maps.Keys(names)) {
				if cmd.Context().Err() != nil {
					return interrupted()
				}
				ref := cfg.Palettes[n].Path
				b, err := a.buildPalette(cmd.Context(), ref, true, "", d, cfg)
				if err != nil {
					return fmt.Errorf("palette %s: %w", n, err)
				}
				a.log.Debug("palette built", "palette", n, "file", b.origin, "targets", len(b.outs), "failures", b.report.Failures)
				builds[n] = b
				outs = append(outs, b.outs...)
				if b.report.Failures > 0 {
					failures += b.report.Failures
					if !a.quiet {
						a.buildSummary(b.report, ref)
					}
				}
			}
			if failures > 0 {
				fmt.Fprintln(a.stderr, i18n.T("Nothing was written: fix the problems above, then run relmu apply again."))
				a.log.Info("targets not written", "targets", len(outs), "failures", failures)
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", failures)}
			}
			changed, err := a.writeTargets(cmd.Context(), outs, force, dryRun)
			if err != nil {
				return err
			}
			if noHooks {
				a.log.Debug("hooks skipped", "changed", len(changed))
				return nil
			}
			return a.runHooks(cmd.Context(), cfg, builds, changed, hookTimeout, dryRun)
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("render the targets and say which files would change and which hooks would run, without writing"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace target files relmu did not write, without asking"))
	cmd.Flags().BoolVar(&noHooks, "no-hooks", false, i18n.T("write the targets but run none of their hooks"))
	cmd.Flags().DurationVar(&hookTimeout, "hook-timeout", 30*time.Second, i18n.T("stop a hook still running after this `duration`"))
	cmd.Flags().StringVar(&d.vocabulary, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&d.rules, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&d.targets, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	return explains(common(cmd, "dry-run"), "tag", "variant", "tier", "host config", "target", "hook", "rule pack", "vocabulary")
}

// runHooks runs the hooks of every target whose files changed, in config order, and fails with exitHook after all ran when any failed.
func (a *app) runHooks(ctx context.Context, cfg *hostconfig.Config, builds map[string]*built, changed map[string]bool, timeout time.Duration, dryRun bool) error {
	var failed []string
	for _, t := range cfg.Targets {
		if len(t.Hooks) == 0 {
			continue
		}
		if !changed[t.Name] {
			a.log.Debug("hooks not run, target unchanged", "target", t.Name, "hooks", len(t.Hooks))
			continue
		}
		b := builds[t.Palette]
		env, err := a.targetEnv(cfg, t, b)
		if err != nil {
			return badInput(fmt.Errorf("target %s: %w", t.Name, err))
		}
		for _, h := range t.Hooks {
			if ctx.Err() != nil {
				return interrupted()
			}
			line := strings.Join(h, " ")
			if dryRun {
				if !a.quiet {
					fmt.Fprintln(a.stderr, i18n.Tf("%s: would run %s", t.Name, line))
				}
				continue
			}
			err := a.runHook(ctx, h, env, timeout)
			a.log.Info("hook", "target", t.Name, "hook", line, "error", err)
			if err != nil {
				failed = append(failed, t.Name)
				fmt.Fprintln(a.stderr, i18n.Tf("%s: hook %s failed: %v", t.Name, line, err))
				continue
			}
			if !a.quiet {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: ran %s", t.Name, line))
			}
		}
	}
	if len(failed) > 0 {
		return &exitError{code: exitHook, err: fmt.Errorf("hooks failed for %s", strings.Join(failed, ", "))}
	}
	return nil
}

// runHook runs one hook with env added, its output on stderr, stopped after timeout.
func (a *app) runHook(ctx context.Context, h, env []string, timeout time.Duration) error {
	hctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c := exec.CommandContext(hctx, h[0], h[1:]...) // #nosec G204 -- hooks are the user's own host config
	c.Env = append(os.Environ(), env...)
	c.Stdout = a.stderr
	c.Stderr = a.stderr
	c.WaitDelay = hookWaitDelay
	err := c.Run()
	if errors.Is(hctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("still running after %s", timeout)
	}
	return err
}

// targetEnv is the hook environment of target t: its first variant’s tags plus palette, variant, target and output.
func (a *app) targetEnv(cfg *hostconfig.Config, t hostconfig.Target, b *built) ([]string, error) {
	names, err := cfg.Variants(t, b.p)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("palette %s has no variant for this target", t.Palette)
	}
	v := themeVariant(b.theme, names[0])
	if v == nil {
		return nil, fmt.Errorf("palette %s has no variant %s", t.Palette, names[0])
	}
	env := []string{"RELMU_PALETTE=" + t.Palette, "RELMU_VARIANT=" + v.Name, "RELMU_TARGET=" + t.Name, "RELMU_OUTPUT=" + t.Output}
	vars := tagVars(v)
	for _, k := range slices.Sorted(maps.Keys(vars)) {
		env = append(env, k+"="+vars[k])
	}
	return env, nil
}

// themeVariant is the variant of theme named name, or nil.
func themeVariant(theme *palette.Theme, name string) *palette.Variant {
	for _, v := range theme.Variants {
		if v.Name == name {
			return v
		}
	}
	return nil
}

// tagVars maps every picked tag of v to RELMU_<TAG>_HEX, _R, _G and _B.
func tagVars(v *palette.Variant) map[string]string {
	out := map[string]string{}
	for _, tag := range v.Picked() {
		p, _ := v.Get(tag)
		key := "RELMU_" + envKey(tag)
		r, g, b := p.Color.RGB255()
		out[key+"_HEX"] = p.Color.Hex()
		out[key+"_R"] = strconv.Itoa(int(r))
		out[key+"_G"] = strconv.Itoa(int(g))
		out[key+"_B"] = strconv.Itoa(int(b))
	}
	return out
}

// envKey upper-cases tag and turns every character outside A–Z and 0–9 into _.
func envKey(tag string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r - 'a' + 'A'
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		}
		return '_'
	}, tag)
}

func (a *app) envCmd() *cobra.Command {
	var d engineDirs
	var variant, shell string
	cmd := &cobra.Command{
		Use:   "env <palette.yaml>",
		Short: i18n.T("Print every tag of a palette variant as shell variables"),
		Long: i18n.T("Print every tag of a palette variant as shell variables.") + "\n\n" +
			i18n.T("Each tag becomes RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), the tag upper-cased with every other character as _. --shell picks sh (export NAME=value) or fish (set -gx NAME value); --format json or yaml prints them as one object. Like build, env prints nothing and exits 4 when text stays below its tier. Use - to read the palette from stdin, example:<name> for an example palette."),
		Example: exampleLines(
			i18n.T("load the first variant into this shell"), "eval \"$(relmu env ember.yaml)\"",
			i18n.T("the light variant for fish, saved to source later"), "relmu env ember.yaml --variant light --shell fish > ember-light.fish",
			i18n.T("every variable as JSON"), "relmu env example:beacon --format json",
			i18n.T("with your own rule packs and vocabulary"), "relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if shell != shellSh && shell != shellFish {
				return usageErr("--shell takes sh or fish, not %q.", shell)
			}
			a.noProgress = true
			b, err := a.buildPalette(cmd.Context(), args[0], false, "", d, nil)
			if err != nil {
				return err
			}
			if b.report.Failures > 0 {
				if !a.quiet {
					a.buildSummary(b.report, args[0])
				}
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", b.report.Failures)}
			}
			name := b.p.Variants[0].Key
			if variant != "" {
				cfg, _, err := a.hostConfig()
				if err != nil {
					return err
				}
				paletteName, _ := cfg.PaletteNamed(b.origin)
				if name, err = cfg.VariantName(paletteName, variant, b.p); err != nil {
					return badInput(err)
				}
			}
			v := themeVariant(b.theme, name)
			if v == nil {
				return badInput(fmt.Errorf("%s has no variant %s", b.origin, name))
			}
			vars := tagVars(v)
			a.log.Debug("env", "palette", b.origin, "variant", name, "shell", shell, "variables", len(vars))
			if a.structured() {
				return a.printData(vars)
			}
			var sb strings.Builder
			for _, k := range slices.Sorted(maps.Keys(vars)) {
				if shell == shellFish {
					fmt.Fprintf(&sb, "set -gx %s '%s'\n", k, vars[k])
				} else {
					fmt.Fprintf(&sb, "export %s=%s\n", k, vars[k])
				}
			}
			_, err = a.rawOut.Write([]byte(sb.String()))
			return err
		},
	}
	cmd.Flags().StringVar(&variant, "variant", "", i18n.T("the `variant` to print: a name, dark or light (default the palette’s first)"))
	cmd.Flags().StringVar(&shell, "shell", shellSh, i18n.T("the `shell` syntax: sh or fish"))
	cmd.Flags().StringVar(&d.vocabulary, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&d.rules, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	return explains(common(cmd), "tag", "variant", "tier", "rule pack", "vocabulary")
}
