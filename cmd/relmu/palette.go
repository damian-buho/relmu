// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/hostconfig"
	"kiota.ch/damian-buho/relmu/internal/i18n"
	"kiota.ch/damian-buho/relmu/palette"
	"kiota.ch/damian-buho/relmu/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/rules"
)

// paletteGroup is the help group of the palette commands.
const paletteGroup = "palette"

// lockTries bounds how often fmt re-locks a file replaced under it.
const lockTries = 5

func (a *app) buildCmd() *cobra.Command {
	var vocabPath, rulesDir string
	cmd := &cobra.Command{
		Use:   "build <palette.yaml>",
		Short: i18n.T("Resolve every tag of a palette, hold each to its contrast tier and report"),
		Long: i18n.T("Resolve every tag of a palette, hold each to its contrast tier and report.") + "\n\n" +
			i18n.T("Prints the report as Markdown, or as JSON with --json. Exits 4 when a tiered tag or a palette pair stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin."),
		Example: "  relmu build deus.yaml\n  relmu build deus.yaml --json\n  relmu build - < deus.yaml",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			data, origin, err := a.readInput(args[0])
			if err != nil {
				return err
			}
			p, err := palette.Parse(data, origin)
			if err != nil {
				return badInput(err)
			}
			vocab, err := vocabulary.Default()
			if vocabPath != "" {
				vocab, err = vocabulary.Load(vocabPath)
			}
			if err != nil {
				return badInput(err)
			}
			if rulesDir == "" {
				rulesDir = filepath.Join(filepath.Dir(hostconfig.DefaultPath(a.getenv)), "rules")
			}
			rs, err := rules.Load(rulesDir)
			if err != nil {
				return badInput(err)
			}
			a.log.Debug("build", "palette", origin, "vocabulary", vocabPath, "rules", rulesDir, "packs", rs.Names())
			theme, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs, Log: a.log})
			if err != nil {
				return err
			}
			for _, v := range theme.Variants {
				if err := v.PickAll(theme.Tags()); err != nil {
					return err
				}
				a.log.Debug("variant resolved", "variant", v.Name, "kind", v.Kind, "tags", len(v.Picked()), "nudges", len(v.Nudges))
			}
			report, err := theme.Report()
			if err != nil {
				return err
			}
			switch {
			case a.json:
				if err := a.printJSON(report); err != nil {
					return err
				}
			case a.quiet:
				fmt.Fprintln(a.stdout, report.Failures)
			default:
				fmt.Fprint(a.stdout, report.Markdown())
			}
			if report.Failures > 0 {
				fmt.Fprintln(a.stderr, i18n.Tf("%s: %d tags or pairs stay below their tier.", origin, report.Failures))
				return &exitError{code: exitBelowTier, err: fmt.Errorf("%d below tier", report.Failures)}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary file instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)"))
	return cmd
}

func (a *app) fmtCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "fmt <palette.yaml>...",
		Short: i18n.T("Rewrite every colour of a palette as canonical oklch()"),
		Long: i18n.T("Rewrite every colour of a palette as canonical oklch().") + "\n\n" +
			i18n.T("Rewrites each file in place and keeps comments. Palette colours are sorted by name; variant colours keep their order, because the first colour to claim a tag owns it. Use - to read stdin and write stdout."),
		Example: "  relmu fmt deus.yaml\n  relmu fmt --dry-run palettes/*.yaml\n  relmu fmt - < deus.yaml",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			for _, path := range args {
				if path == "-" {
					data, err := io.ReadAll(a.stdin)
					if err != nil {
						return err
					}
					out, _, err := palette.Format(data, "stdin")
					if err != nil {
						return badInput(err)
					}
					if _, err := a.stdout.Write(out); err != nil {
						return err
					}
					continue
				}
				rewritten, colours, err := formatFile(path, dryRun)
				if err != nil {
					return err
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
			return nil
		},
	}
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, i18n.T("report which files would change, write nothing"))
	return cmd
}

// readInput reads a file, or stdin for "-".
func (a *app) readInput(path string) ([]byte, string, error) {
	if path == "-" {
		data, err := io.ReadAll(a.stdin)
		return data, "stdin", err
	}
	data, err := os.ReadFile(filepath.Clean(path))
	return data, path, err
}

// formatFile rewrites a palette as canonical oklch() in place.
func formatFile(path string, dryRun bool) (rewritten bool, colours int, err error) {
	rewritten, err = updateFile(path, false, dryRun, func(data []byte) ([]byte, error) {
		out, n, err := palette.Format(data, path)
		colours = n
		if err != nil {
			return nil, badInput(err)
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
		f, err := os.OpenFile(path, flag, 0o644)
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

// badInput maps an unreadable palette, vocabulary or rule pack to the usage exit code.
func badInput(err error) error { return &exitError{code: exitUsage, err: err} }
