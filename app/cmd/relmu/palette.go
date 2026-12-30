// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/format/builtin"
	"kiota.ch/damian-buho/relmu/app/format/declarative"
	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// paletteGroup is the help group of the palette commands.
const paletteGroup = "palette"

// lockTries bounds how often fmt re-locks a file replaced under it.
const lockTries = 5

func (a *app) buildCmd() *cobra.Command {
	var vocabPath, rulesDir, targetsDir, variant string
	var dryRun, all, force bool
	cmd := &cobra.Command{
		Use:   "build <palette.yaml>",
		Short: i18n.T("Resolve every tag of a palette, hold each to its contrast tier and report"),
		Long: i18n.T("Resolve every tag of a palette, hold each to its contrast tier and report.") + "\n\n" +
			i18n.T("For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the tone. It then checks that every text tag stays readable on each background it sits on, adjusting lightness where it falls short.") + "\n\n" +
			i18n.T("Prints a summary with every tag and text on background below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette’s text on background stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.") + "\n\n" +
			i18n.T("When the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists the palette file, build then writes every target of it, a whole file or the region between its markers; nothing is written while anything stays below its tier."),
		Example: exampleLines(
			i18n.T("is every text of this palette readable?"), "relmu build ember.yaml",
			i18n.T("try an example palette, no file needed"), "relmu build example:beacon",
			i18n.T("one variant only, dark or light"), "relmu build ember.yaml --variant dark",
			i18n.T("the full report: every tag, text on background and adjustment"), "relmu build ember.yaml --all",
			i18n.T("say which app files would change, write nothing"), "relmu build ember.yaml --dry-run",
			i18n.T("replace app files relmu did not write, without asking"), "relmu build ember.yaml --force",
			i18n.T("the report as JSON, for scripts"), "relmu build ember.yaml --format json",
			i18n.T("read the palette from a pipe"), "relmu build - < ember.yaml",
			i18n.T("with your own rule packs, targets and vocabulary"), "relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := a.buildPalette(cmd.Context(), args[0], args[0] != "-", variant, engineDirs{vocabPath, rulesDir, targetsDir}, nil)
			if err != nil {
				return err
			}
			origin, outs, report := b.origin, b.outs, b.report
			if report.Failures == 0 {
				if err := checkTargets(outs, a.log); err != nil {
					return err
				}
			}
			switch {
			case a.structured():
				if err := a.printData(report); err != nil {
					return err
				}
			case a.quiet:
			case a.format == formatMarkdown:
				if err := a.page(report.Markdown()); err != nil {
					return err
				}
			case all || a.verbose:
				if err := a.paged(func() { a.buildReport(report) }); err != nil {
					return err
				}
			default:
				a.buildSummary(report, args[0])
			}
			if report.Failures > 0 {
				switch {
				case a.quiet:
					fmt.Fprintln(a.stderr, origin+": "+count(report.Failures, "%d problem; run without --quiet to see it.", "%d problems; run without --quiet to see them."))
				case args[0] == "-":
					fmt.Fprintln(a.stderr, i18n.T("Nothing was written: fix the problems above, then build again."))
				default:
					fmt.Fprintln(a.stderr, i18n.Tf("Nothing was written: fix the problems above in %s, then run relmu build %s again.", origin, args[0]))
				}
				a.log.Info("targets not written", "palette", origin, "targets", len(outs), "failures", report.Failures)
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			if _, err := a.writeTargets(cmd.Context(), outs, force, dryRun); err != nil {
				return err
			}
			if len(outs) == 0 && args[0] != "-" && !a.quiet && !a.structured() {
				hint := a.useHint(args[0], i18n.T("Wrote nothing: no app uses this palette yet. Theme %s with it:"))
				if hint == nil {
					hint = []string{i18n.Tf("Wrote nothing: no app uses this palette yet; relmu use %s --for <app> themes one.", args[0])}
				}
				fmt.Fprintln(a.stderr, strings.Join(hint, "\n"))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("render the targets and say which files would change, without writing"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace target files relmu did not write, without asking"))
	cmd.Flags().BoolVarP(&all, "all", "a", false, i18n.T("print the full report: every tag, text on background, look-alike colour and adjustment"))
	cmd.Flags().StringVar(&variant, "variant", "", i18n.T("the `variant` to build: a name, dark or light (default every variant)"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&targetsDir, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	return explains(withMarkdown(common(cmd, "all", "dry-run", "variant")), "tag", "variant", "serves", "fallback", "tone", "tier", "adjustment", "text on background", "rule pack", "host config", "target", "vocabulary")
}

// onlyVariant is t with just the variant named name, for a report narrowed by --variant.
func onlyVariant(t *palette.Theme, name string) *palette.Theme {
	sub := *t
	sub.Variants = nil
	for _, v := range t.Variants {
		if v.Name == name {
			sub.Variants = append(sub.Variants, v)
		}
	}
	return &sub
}

// check picks every tag of theme and reports it, each wider gamut in themes appended with its failures counted; only narrows it to one variant.
func (a *app) check(theme *palette.Theme, themes map[*color.RGBSpace]*palette.Theme, origin, only string) (*palette.Report, error) {
	main := theme
	if only != "" {
		theme = onlyVariant(theme, only)
	}
	for _, v := range theme.Variants {
		if err := v.PickAll(v.Tags()); err != nil {
			return nil, badInput(err)
		}
		a.log.Debug("variant resolved", "variant", v.Name, "kind", v.Kind, "tags", len(v.Picked()), "adjustments", len(v.Adjustments))
	}
	report, err := theme.Report()
	if err != nil {
		return nil, err
	}
	for _, s := range gamut.Spaces {
		wide, ok := themes[s]
		if !ok || wide == main {
			continue
		}
		if only != "" {
			wide = onlyVariant(wide, only)
		}
		if err := wide.PickAll(); err != nil {
			return nil, badInput(err)
		}
		r, err := wide.Report()
		if err != nil {
			return nil, err
		}
		a.log.Debug("gamut report", "gamut", s.Name, "failures", r.Failures)
		if r.Failures > 0 {
			fmt.Fprintln(a.stderr, i18n.Tf("%s: %d problems in %s, listed below.", origin, r.Failures, s.Name))
		}
		report.Failures += r.Failures
		report.Wider = append(report.Wider, r)
	}
	return report, nil
}

// resolve resolves p in sRGB and returns a lookup resolving it once more per other gamut asked, every theme kept in themes.
func (a *app) resolve(p *palette.Palette, opt palette.Options, origin string) (*palette.Theme, map[*color.RGBSpace]*palette.Theme, func(*color.RGBSpace) (*palette.Theme, error), error) {
	theme, err := palette.Resolve(p, opt)
	if err != nil {
		return nil, nil, nil, badInput(err)
	}
	themes := map[*color.RGBSpace]*palette.Theme{theme.Gamut(): theme}
	themeIn := func(s *color.RGBSpace) (*palette.Theme, error) {
		if th, ok := themes[s]; ok {
			return th, nil
		}
		o := opt
		o.Gamut = s
		th, err := palette.Resolve(p, o)
		if err != nil {
			return nil, badInput(err)
		}
		a.log.Debug("theme resolved", "palette", origin, "gamut", s.Name)
		themes[s] = th
		return th, nil
	}
	return theme, themes, themeIn, nil
}

// engine loads the vocabulary and rule packs build and convert resolve with; empty paths mean the embedded vocabulary and the host rules directory.
func (a *app) engine(vocabPath, rulesDir string) (palette.Options, error) {
	vocab, err := vocabulary.Default()
	if vocabPath != "" {
		vocab, err = vocabulary.Load(vocabPath)
	}
	if err != nil {
		return palette.Options{}, badInput(err)
	}
	if rulesDir == "" {
		rulesDir = filepath.Join(filepath.Dir(hostconfig.DefaultPath(a.getenv)), "rules")
	}
	found, err := a.packs()
	if err != nil {
		return palette.Options{}, err
	}
	dirs := []string{rulesDir}
	for _, p := range found {
		dirs = append(dirs, p.Sub(pack.Rules))
	}
	rs, err := rules.Load(dirs...)
	if err != nil {
		return palette.Options{}, badInput(err)
	}
	for _, name := range rs.Names() {
		a.log.Debug("rule pack", "pack", name, "file", rs.From[name])
	}
	a.log.Debug("engine", "vocabulary", vocabPath, "rules", dirs)
	warned := map[string]bool{}
	warn := func(msg string) {
		if a.quiet || warned[msg] {
			return
		}
		warned[msg] = true
		a.diagnose(labelWarning(), msg)
	}
	return palette.Options{Vocabulary: vocab, Rules: rs, Log: a.log, Warn: warn}, nil
}

// registry is every built-in format plus the targets declared in targetsDir (default $XDG_CONFIG_HOME/relmu/targets) and in every pack.
func (a *app) registry(targetsDir string) (*format.Registry, error) {
	if targetsDir == "" {
		targetsDir = filepath.Join(filepath.Dir(hostconfig.DefaultPath(a.getenv)), "targets")
	}
	found, err := a.packs()
	if err != nil {
		return nil, err
	}
	dirs := []declarative.Dir{{Name: targetsDir, FS: os.DirFS(targetsDir)}}
	for _, p := range found {
		dirs = append(dirs, declarative.Dir{Name: p.Sub(pack.Targets), FS: os.DirFS(p.Sub(pack.Targets))})
	}
	declared, err := declarative.LoadDirs(a.log, dirs...)
	if err != nil {
		return nil, badInput(err)
	}
	plain, err := builtin.Registry(a.log)
	if err != nil {
		return nil, err
	}
	extra := make([]format.Exporter, 0, len(declared))
	for _, e := range declared {
		if _, err := plain.Exporter(e.Name()); err == nil || e.Name() == relmuFormat {
			return nil, badInput(fmt.Errorf("%s: target name %s is reserved for a built-in format", e.Origin(), e.Name()))
		}
		extra = append(extra, e)
	}
	a.log.Debug("declared targets", "dirs", len(dirs), "targets", len(extra))
	reg, err := builtin.Registry(a.log, extra...)
	if err != nil {
		return nil, err
	}
	return reg, nil
}

// rendered is one file of a target, ready to write at path.
type rendered struct {
	target hostconfig.Target
	path   string
	data   []byte
}

// hostConfig reads the host config at its default path.
func (a *app) hostConfig() (*hostconfig.Config, string, error) {
	cfgPath := hostconfig.DefaultPath(a.getenv)
	cfg, err := hostconfig.Load(cfgPath, a.getenv)
	a.log.Debug("host config read", "file", cfgPath, "error", err)
	if err != nil {
		return nil, cfgPath, badInput(err)
	}
	return cfg, cfgPath, nil
}

// renderConfig exports every target cfg lists for the palette at origin, narrowed to one variant when only is set.
func (a *app) renderConfig(cfg *hostconfig.Config, cfgPath, origin, targetsDir, only string, p *palette.Palette, themeIn func(*color.RGBSpace) (*palette.Theme, error)) ([]rendered, error) {
	var err error
	for n, ref := range cfg.Palettes {
		if ref.Path, err = a.palettePath(ref.Path); err != nil {
			return nil, fmt.Errorf("%s: palette %s: %w", cfgPath, n, err)
		}
		cfg.Palettes[n] = ref
	}
	name, ok := cfg.PaletteNamed(origin)
	if !ok {
		a.log.Debug("palette not in host config, no targets", "palette", origin, "config", cfgPath)
		return nil, nil
	}
	reg, err := a.registry(targetsDir)
	if err != nil {
		return nil, err
	}
	var outs []rendered
	for _, t := range cfg.ForPalette(name) {
		e, err := reg.Exporter(t.Format)
		if err == nil {
			e, err = format.Configure(e, t.Options)
		}
		if err != nil {
			return nil, badInput(fmt.Errorf("target %s: %w", t.Name, err))
		}
		names, err := cfg.Variants(t, p)
		if err != nil {
			return nil, badInput(fmt.Errorf("target %s: %w", t.Name, err))
		}
		if only != "" {
			names = slices.DeleteFunc(names, func(n string) bool { return n != only })
			if len(names) == 0 {
				a.log.Debug("target skipped, other variant", "target", t.Name, "variant", only)
				continue
			}
		}
		theme, err := themeIn(format.GamutOf(e))
		if err != nil {
			return nil, fmt.Errorf("target %s: %w", t.Name, err)
		}
		sub := *theme
		sub.Variants = nil
		for _, v := range theme.Variants {
			if slices.Contains(names, v.Name) {
				sub.Variants = append(sub.Variants, v)
			}
		}
		files, err := e.Export(&sub)
		if errors.Is(err, format.ErrBelowTier) {
			return nil, &exitError{code: exitBelowTier, err: fmt.Errorf("target %s: %w", t.Name, err)}
		}
		if ue, ok := errors.AsType[format.UsageError](err); ok {
			return nil, &exitError{code: exitUsage, err: fmt.Errorf("target %s: %w", t.Name, ue)}
		}
		if err != nil {
			return nil, fmt.Errorf("target %s: %w", t.Name, err)
		}
		if len(files) == 0 {
			return nil, badInput(fmt.Errorf("target %s: format %s renders no file for variants %s", t.Name, t.Format, strings.Join(names, ", ")))
		}
		if len(files) == 1 {
			for _, data := range files {
				outs = append(outs, rendered{t, t.Output, data})
			}
		} else {
			if t.Markers != nil {
				return nil, badInput(fmt.Errorf("target %s: format %s renders %d files, so output is a directory and markers cannot apply", t.Name, t.Format, len(files)))
			}
			for _, name := range slices.Sorted(maps.Keys(files)) {
				if !filepath.IsLocal(filepath.FromSlash(name)) {
					return nil, fmt.Errorf("target %s: format %s renders %q, outside the output directory", t.Name, t.Format, name)
				}
				outs = append(outs, rendered{t, filepath.Join(t.Output, filepath.FromSlash(name)), files[name]})
			}
		}
		a.log.Debug("target rendered", "target", t.Name, "format", t.Format, "gamut", theme.Gamut().Name, "variants", names, "output", t.Output)
	}
	return outs, nil
}

// checkTargets refuses two targets writing one path unless both hold different marker regions.
func checkTargets(outs []rendered, log *slog.Logger) error {
	owners := map[string][]hostconfig.Target{}
	for _, r := range outs {
		abs := absolute(r.path)
		for _, other := range owners[abs] {
			if other.Markers == nil || r.target.Markers == nil || other.Markers.Start == r.target.Markers.Start {
				log.Debug("path collision", "path", abs, "targets", []string{other.Name, r.target.Name})
				return badInput(fmt.Errorf("targets %s and %s both write %s; nothing was written", other.Name, r.target.Name, r.path))
			}
		}
		owners[abs] = append(owners[abs], r.target)
	}
	return nil
}

// writeTargets writes each rendered target, whole or into its marker region, and returns the names of the targets whose files changed; a whole file relmu did not write needs approval, and two targets writing one path write nothing.
func (a *app) writeTargets(ctx context.Context, outs []rendered, force, dryRun bool) (map[string]bool, error) {
	if err := checkTargets(outs, a.log); err != nil {
		return nil, err
	}
	whole := map[string][]byte{}
	for _, r := range outs {
		if r.target.Markers == nil {
			whole[r.path] = r.data
		}
	}
	g, err := a.loadGuard()
	if err != nil {
		return nil, err
	}
	if err := a.approve(ctx, g, whole, force, dryRun); err != nil {
		return nil, err
	}
	changedTargets := map[string]bool{}
	for _, r := range outs {
		if ctx.Err() != nil {
			return changedTargets, interrupted()
		}
		changed, err := updateFile(r.path, true, dryRun, func(old []byte) ([]byte, error) {
			if m := r.target.Markers; m != nil {
				return format.WriteRegion(old, m.Start, m.End, r.data)
			}
			return g.replace(r.path, old, r.data)
		})
		if err != nil {
			return changedTargets, fmt.Errorf("target %s: %w", r.target.Name, err)
		}
		if changed {
			changedTargets[r.target.Name] = true
		}
		a.log.Debug("target", "target", r.target.Name, "path", r.path, "changed", changed, "dryRun", dryRun)
		_, foreign := g.approved[absolute(r.path)]
		switch {
		case a.quiet:
		case !changed && dryRun:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: %s would stay as it is", r.target.Name, r.path))
		case !changed:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: %s already up to date", r.target.Name, r.path))
		case dryRun && foreign:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: would replace %s, which relmu did not write (needs --force)", r.target.Name, r.path))
		case dryRun:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: would write %s", r.target.Name, r.path))
		default:
			fmt.Fprintln(a.stderr, i18n.Tf("%s: wrote %s", r.target.Name, r.path))
		}
	}
	if dryRun {
		return changedTargets, nil
	}
	return changedTargets, a.record(whole)
}

func (a *app) fmtCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "fmt <palette.yaml>...",
		Short: i18n.T("Rewrite every colour of a palette as canonical oklch()"),
		Long: i18n.T("Rewrite every colour of a palette as canonical oklch().") + "\n\n" +
			i18n.T("Rewrites each file in place and keeps comments. Palette colours are sorted by name; variant colours keep their order, because the first colour to claim a tag owns it. Use - to read stdin and write stdout."),
		Example: exampleLines(
			i18n.T("rewrite every colour as oklch(), in place"), "relmu fmt ember.yaml",
			i18n.T("which files would change, writing nothing"), "relmu fmt --dry-run palettes/*.yaml",
			i18n.T("from a pipe to stdout"), "relmu fmt - < ember.yaml",
			i18n.T("start your own palette from an example, then tidy it"), "relmu example paper > paper.yaml && relmu fmt paper.yaml"),
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var errs []error
			for _, path := range args {
				if cmd.Context().Err() != nil {
					return interrupted()
				}
				if path == "-" {
					data, err := io.ReadAll(a.stdin)
					if err != nil {
						errs = append(errs, err)
						continue
					}
					out, _, err := palette.Format(data, "stdin")
					if err != nil {
						errs = append(errs, badInput(paletteError("stdin", err)))
						continue
					}
					if _, err := a.rawOut.Write(out); err != nil {
						errs = append(errs, err)
					}
					continue
				}
				rewritten, colours, err := formatFile(path, dryRun)
				if err != nil {
					errs = append(errs, err)
					continue
				}
				a.log.Debug("fmt", "file", path, "rewritten", rewritten, "colours", colours, "dryRun", dryRun)
				switch {
				case a.quiet:
				case !rewritten:
					fmt.Fprintln(a.stdout, i18n.Tf("%s: already canonical", path))
				case dryRun:
					fmt.Fprintln(a.stdout, i18n.Tf("%s: would rewrite (%d colours)", path, colours))
				default:
					fmt.Fprintln(a.stdout, i18n.Tf("%s: rewritten (%d colours)", path, colours))
				}
			}
			return errors.Join(errs...)
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("report which files would change, write nothing"))
	return textOnly(explains(common(cmd, "dry-run"), "OKLCH", "tag", "variant"))
}

// palettePath is the file a `pack:<pack>/<palette>` reference names, or ref itself.
func (a *app) palettePath(ref string) (string, error) {
	if !strings.HasPrefix(ref, pack.Scheme) {
		return ref, nil
	}
	found, err := a.packs()
	if err != nil {
		return "", err
	}
	file, _, err := pack.PalettePath(found, ref)
	if err != nil {
		return "", badInput(err)
	}
	a.log.Debug("pack palette", "ref", ref, "file", file)
	return file, nil
}

// readInput reads a file, an `example:<name>` palette, or stdin for "-".
func (a *app) readInput(path string) ([]byte, string, error) {
	if data, ok, err := examples.Ref(path); ok {
		a.log.Debug("example palette", "ref", path, "bytes", len(data), "error", err)
		if err != nil {
			err = badInput(err)
		}
		return data, path, err
	}
	if path == "-" {
		data, err := io.ReadAll(a.stdin)
		return data, "stdin", err
	}
	data, err := os.ReadFile(filepath.Clean(path))
	a.log.Debug("read", "file", path, "bytes", len(data), "error", err)
	return data, path, err
}

// formatFile rewrites a palette as canonical oklch() in place.
func formatFile(path string, dryRun bool) (rewritten bool, colours int, err error) {
	rewritten, err = updateFile(path, false, dryRun, func(data []byte) ([]byte, error) {
		out, n, err := palette.Format(data, path)
		colours = n
		if err != nil {
			return nil, badInput(paletteError(path, err))
		}
		return out, nil
	})
	return rewritten, colours, err
}

// updateFile replaces path with transform of its content, atomically under an exclusive lock, re-locking if another writer replaced it first; create makes a missing file and its directories.
func updateFile(path string, create, dryRun bool, transform func([]byte) ([]byte, error)) (bool, error) {
	path = filepath.Clean(path)
	for range lockTries {
		flag := os.O_RDONLY
		_, statErr := os.Stat(path)
		if create && !dryRun {
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				return false, err
			}
			flag = os.O_RDWR | os.O_CREATE
		}
		f, err := os.OpenFile(path, flag, 0o600)
		if create && dryRun && errors.Is(err, fs.ErrNotExist) {
			_, err = transform(nil)
			return true, err
		}
		if err != nil {
			return false, err
		}
		done, changed, err := updateLocked(f, path, dryRun, transform)
		err = errors.Join(err, f.Close())
		if err != nil && errors.Is(statErr, fs.ErrNotExist) {
			err = errors.Join(err, os.Remove(path))
		}
		if done || err != nil {
			return changed, err
		}
	}
	return false, fmt.Errorf("%s: replaced by another writer %d times, giving up", path, lockTries)
}

func updateLocked(f *os.File, path string, dryRun bool, transform func([]byte) ([]byte, error)) (done, changed bool, err error) {
	unlock, err := lockFile(f)
	if err != nil {
		return false, false, err
	}
	defer unlock()
	held, err := f.Stat()
	if err != nil {
		return false, false, err
	}
	now, err := os.Stat(path)
	if err != nil {
		return false, false, err
	}
	if !os.SameFile(held, now) {
		return false, false, nil
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return false, false, err
	}
	out, err := transform(data)
	if err != nil {
		return false, false, err
	}
	if bytes.Equal(out, data) || dryRun {
		return true, !bytes.Equal(out, data), nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return false, false, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(out); err != nil {
		return false, false, errors.Join(err, tmp.Close())
	}
	if err := tmp.Chmod(held.Mode().Perm()); err != nil {
		return false, false, errors.Join(err, tmp.Close())
	}
	if err := tmp.Close(); err != nil {
		return false, false, err
	}
	return true, true, os.Rename(tmp.Name(), path)
}

// badInput maps a broken palette, vocabulary, rule pack, pack or config to the file exit code.
func badInput(err error) error { return &exitError{code: exitFile, err: err} }
