// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"path/filepath"
	"slices"

	"kiota.ch/damian-buho/relmu/names"
	"kiota.ch/damian-buho/relmu/pack"
)

// namedSets returns the built-in sets, then those in $XDG_DATA_HOME/relmu/names and every pack’s names directory.
func (a *app) namedSets() ([]*names.Set, error) {
	found, err := a.packs()
	if err != nil {
		return nil, err
	}
	dirs := []string{filepath.Join(pack.DataHome(a.getenv), "relmu", pack.Names)}
	for _, p := range found {
		dirs = append(dirs, p.Sub(pack.Names))
	}
	from := map[string]string{}
	sets := slices.Clone(names.Builtin())
	for _, s := range sets {
		from[s.ID] = "built in"
	}
	for _, dir := range dirs {
		loaded, err := names.Load(dir)
		if err != nil {
			return nil, badInput(err)
		}
		for _, s := range loaded {
			where := filepath.Join(dir, s.ID+names.Ext)
			if prev, ok := from[s.ID]; ok {
				return nil, badInput(fmt.Errorf("named set %s is in %s and %s; rename one", s.ID, prev, where))
			}
			from[s.ID] = where
			a.log.Debug("named set loaded", "set", s.ID, "file", where, "entries", len(s.Entries))
			sets = append(sets, s)
		}
	}
	return sets, nil
}
