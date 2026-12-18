// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package names holds named colour sets, the embedded open ones and the user’s own, and finds a colour’s nearest name
// in a set by CIEDE2000.
package names

import (
	"bufio"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// Ext is the file extension of a named set.
const Ext = ".tsv"

// Entry is one named colour of a set.
type Entry struct {
	Name  string
	Color color.Color
}

// Set is a named colour set: id, title, source, SPDX licence and entries in published order.
type Set struct {
	ID, Title, Source, Licence string
	Entries                    []Entry
}

// Match is a set entry and its CIEDE2000 distance from the colour asked about.
type Match struct {
	Entry
	DeltaE float64
}

// Parse reads a named set: `# key: value` header lines (title, source, SPDX-License-Identifier), then `name<TAB>colour`.
func Parse(id string, r io.Reader) (*Set, error) {
	s := &Set{ID: id}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "#"); ok {
			key, value, _ := strings.Cut(strings.TrimSpace(rest), ":")
			switch strings.TrimSpace(key) {
			case "title":
				s.Title = strings.TrimSpace(value)
			case "source":
				s.Source = strings.TrimSpace(value)
			case "SPDX-License-Identifier":
				s.Licence = strings.TrimSpace(value)
			}
			continue
		}
		name, value, ok := strings.Cut(line, "\t")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("named set %s line %d: want name<TAB>colour", id, n)
		}
		c, err := color.Parse(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("named set %s line %d (%s): %w", id, n, name, err)
		}
		s.Entries = append(s.Entries, Entry{Name: strings.TrimSpace(name), Color: c})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("named set %s: %w", id, err)
	}
	if len(s.Entries) == 0 {
		return nil, fmt.Errorf("named set %s has no entries", id)
	}
	if s.Title == "" {
		s.Title = id
	}
	return s, nil
}

// Nearest returns the entry closest to c by CIEDE2000; a fully transparent colour matches a transparent entry,
// and on a tie the entry with the same opacity wins, then the first in published order.
func (s *Set) Nearest(c color.Color) Match {
	best := Match{DeltaE: math.Inf(1)}
	for _, e := range s.Entries {
		d := contrast.DeltaE00(c, e.Color)
		if c.Alpha() == 0 && e.Color.Alpha() == 0 {
			d = 0 // nothing shows at full transparency, whatever the channels hold
		}
		switch {
		case d < best.DeltaE:
		case d == best.DeltaE && e.Color.Alpha() == c.Alpha() && best.Color.Alpha() != c.Alpha():
		default:
			continue
		}
		best = Match{Entry: e, DeltaE: d}
	}
	return best
}

//go:embed sets/*.tsv
var embedded embed.FS

var builtin = sync.OnceValues(loadBuiltin)

func loadBuiltin() ([]*Set, error) {
	sets, err := loadFS(embedded, "sets")
	if err != nil {
		return nil, err
	}
	css := &Set{ID: "css", Title: "CSS Color 4 named colours", Source: "https://www.w3.org/TR/css-color-4/#named-colors", Licence: "LicenseRef-Facts"}
	for _, n := range slices.Sorted(maps.Keys(color.Named)) {
		css.Entries = append(css.Entries, Entry{Name: n, Color: color.MustParse(n)})
	}
	css.Entries = append(css.Entries, Entry{Name: "transparent", Color: color.MustParse("transparent")})
	sort.Slice(css.Entries, func(i, j int) bool { return css.Entries[i].Name < css.Entries[j].Name })
	return sortSets(append(sets, css)), nil
}

// Builtin returns the embedded sets sorted by id.
func Builtin() []*Set {
	sets, err := builtin()
	if err != nil {
		panic(err)
	}
	return sets
}

// Load reads every `*.tsv` in dir as a set named after its file; a missing dir holds no sets.
func Load(dir string) ([]*Set, error) {
	fset := os.DirFS(dir)
	files, err := fs.Glob(fset, "*"+Ext)
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(fset, "."); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	var sets []*Set
	for _, f := range files {
		s, err := loadSet(fset, f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, f), err)
		}
		sets = append(sets, s)
	}
	return sortSets(sets), nil
}

func loadFS(fsys fs.FS, dir string) ([]*Set, error) {
	files, err := fs.Glob(fsys, filepath.ToSlash(filepath.Join(dir, "*"+Ext)))
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(fsys, dir); err != nil {
		return nil, err
	}
	var sets []*Set
	for _, f := range files {
		s, err := loadSet(fsys, f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		sets = append(sets, s)
	}
	return sortSets(sets), nil
}

// loadSet reads one set file as a set named after its file.
func loadSet(fsys fs.FS, f string) (*Set, error) {
	r, err := fsys.Open(f)
	if err != nil {
		return nil, err
	}
	s, err := Parse(strings.TrimSuffix(filepath.Base(f), Ext), r)
	_ = r.Close()
	return s, err
}

func sortSets(sets []*Set) []*Set {
	sort.Slice(sets, func(i, j int) bool { return sets[i].ID < sets[j].ID })
	return sets
}

// Find returns the set with id among sets.
func Find(sets []*Set, id string) (*Set, bool) {
	for _, s := range sets {
		if s.ID == id {
			return s, true
		}
	}
	return nil, false
}
