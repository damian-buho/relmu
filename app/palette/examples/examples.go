// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package examples holds the example palettes relmu ships, read as `example:<name>`.
package examples

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Scheme prefixes an example palette reference: `example:<name>`.
const Scheme = "example:"

//go:embed *.yaml
var files embed.FS

// Names lists the example palettes, sorted.
func Names() []string {
	entries, _ := fs.ReadDir(files, ".")
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, strings.TrimSuffix(e.Name(), ".yaml"))
	}
	slices.Sort(out)
	return out
}

// Read returns the YAML of the example palette called name.
func Read(name string) ([]byte, error) {
	if !slices.Contains(Names(), name) {
		return nil, fmt.Errorf("relmu has no example palette %q; examples: %s", name, strings.Join(Names(), ", "))
	}
	return files.ReadFile(name + ".yaml")
}

// Ref reads a reference: the example's YAML when ref is `example:<name>`, ok false for any other ref.
func Ref(ref string) (data []byte, ok bool, err error) {
	name, ok := strings.CutPrefix(ref, Scheme)
	if !ok {
		return nil, false, nil
	}
	data, err = Read(name)
	return data, true, err
}

// Unlicensed is a palette’s YAML without its leading SPDX comment block, for a copy the user owns.
func Unlicensed(data []byte) []byte {
	rest := data
	for {
		line, after, _ := bytes.Cut(rest, []byte("\n"))
		t := bytes.TrimSpace(line)
		header := bytes.Equal(t, []byte("#")) || bytes.HasPrefix(t, []byte("# SPDX-")) || len(t) == 0 && len(rest) < len(data)
		if len(rest) == 0 || !header {
			return rest
		}
		rest = after
	}
}
