// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
)

// writtenFile is the state file mapping each file relmu wrote whole to the digest of what it wrote.
const writtenFile = "written.json"

// stateDir is $XDG_STATE_HOME/relmu, defaulting to ~/.local/state/relmu.
func (a *app) stateDir() string {
	state := a.getenv("XDG_STATE_HOME")
	if state == "" {
		state = filepath.Join(a.getenv("HOME"), ".local", "state")
	}
	return filepath.Join(state, "relmu")
}

// digest is the sha256 of data as recorded in the state file.
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// guard holds relmu’s own last writes and the foreign files the user approved for this run.
type guard struct {
	written  map[string]string
	approved map[string]string
}

// loadGuard reads the state file; a missing one records nothing.
func (a *app) loadGuard() (*guard, error) {
	g := &guard{written: map[string]string{}, approved: map[string]string{}}
	file := filepath.Join(a.stateDir(), writtenFile)
	data, err := os.ReadFile(filepath.Clean(file))
	a.log.Debug("written state read", "file", file, "bytes", len(data), "error", err)
	if errors.Is(err, fs.ErrNotExist) {
		return g, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &g.written); err != nil {
		return nil, badInput(fmt.Errorf("%s: %w; delete it and relmu asks again before replacing each file", file, err))
	}
	return g, nil
}

// foreign is the content digest of path when it exists, differs from next and was not written by relmu, else "".
func (g *guard) foreign(path string, next []byte) (string, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if d := digest(data); d != g.written[absolute(path)] && d != digest(next) {
		return d, nil
	}
	return "", nil
}

// allows holds when relmu may replace old at path with next.
func (g *guard) allows(path string, old, next []byte) bool {
	d := digest(old)
	abs := absolute(path)
	return len(old) == 0 || d == digest(next) || d == g.written[abs] || d == g.approved[abs]
}

// replace is next when the guard allows replacing old at path, else an error naming the file changed under relmu.
func (g *guard) replace(path string, old, next []byte) ([]byte, error) {
	if !g.allows(path, old, next) {
		return nil, &exitError{code: exitForeign, err: errors.New(i18n.Tf("%s changed while relmu ran; run the command again.", path))}
	}
	return next, nil
}

// absolute is path made absolute, or path itself if the working directory is gone.
func absolute(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return abs
}

// approve checks every whole-file write first: files relmu did not write need a yes on a terminal or --force.
func (a *app) approve(ctx context.Context, g *guard, files map[string][]byte, force, dryRun bool) error {
	var foreign []string
	for path, next := range files {
		d, err := g.foreign(path, next)
		if err != nil {
			return err
		}
		a.log.Debug("overwrite check", "file", path, "foreign", d != "")
		if d != "" {
			foreign = append(foreign, path)
			g.approved[absolute(path)] = d
		}
	}
	if len(foreign) == 0 || force || dryRun {
		return nil
	}
	slices.Sort(foreign)
	list := "  " + strings.Join(foreign, "\n  ")
	if !a.canPrompt() {
		return &exitError{code: exitForeign, err: errors.New(i18n.Tf("relmu did not write these files, so it leaves them alone:\n%s\nMove them aside, or pass --force to replace them.", list))}
	}
	fmt.Fprintln(a.stderr, i18n.Tf("relmu did not write these files:\n%s", list))
	yes, err := a.confirm(ctx, i18n.T("Replace them? (yes/no)"))
	if err != nil {
		return err
	}
	if !yes {
		return &exitError{code: exitForeign, err: errors.New(i18n.T("Nothing written."))}
	}
	return nil
}

// record stores the digest of each file relmu just wrote whole, under the state file’s lock.
func (a *app) record(files map[string][]byte) error {
	if len(files) == 0 {
		return nil
	}
	file := filepath.Join(a.stateDir(), writtenFile)
	_, err := updateFile(file, true, false, func(old []byte) ([]byte, error) {
		written := map[string]string{}
		if len(old) > 0 {
			if err := json.Unmarshal(old, &written); err != nil {
				a.log.Debug("written state unreadable, starting over", "file", file, "error", err)
				written = map[string]string{}
			}
		}
		for path, data := range files {
			written[absolute(path)] = digest(data)
		}
		out, err := json.MarshalIndent(written, "", "  ")
		return append(out, '\n'), err
	})
	a.log.Debug("written state updated", "file", file, "files", len(files), "error", err)
	return err
}
